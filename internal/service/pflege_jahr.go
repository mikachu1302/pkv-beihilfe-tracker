package service

import (
	"fmt"
	"slices"
	"sort"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/civil"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/money"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/pflege"
)

// Jahresverlauf: gespeicherte Fälle mit dem, was abgerechnet und was offen
// ist. Das Budget und die Wochen zählen nur Fälle, die nicht abgelehnt sind.

// PflegeFallAnsichtDTO ist ein gespeicherter Fall für die Liste.
type PflegeFallAnsichtDTO struct {
	ID             string `json:"id"`
	Art            string `json:"art"`
	Pflegegrad     int    `json:"pflegegrad"`
	Von            string `json:"von"`
	Bis            string `json:"bis"`
	Kosten         string `json:"kosten"`
	Entgelt        string `json:"entgelt"`
	Aufwand        string `json:"aufwand"`
	Variante       string `json:"variante"`
	Minuten        int    `json:"minuten"`
	Ganztag        bool   `json:"ganztag"`
	Person         string `json:"person"`
	Erstattung     string `json:"erstattung"`
	Erstattet      string `json:"erstattet"`
	Offen          string `json:"offen"`
	Status         string `json:"status"`
	Angehoerig     bool   `json:"angehoerig"`
	Erwerbsmaessig bool   `json:"erwerbsmaessig"`
	Note           string `json:"note"`
}

// PflegeJahrDTO ist der Jahresstand.
type PflegeJahrDTO struct {
	Jahr        int                    `json:"jahr"`
	Faelle      []PflegeFallAnsichtDTO `json:"faelle"`
	Tage        int                    `json:"tage"`
	RestTage    int                    `json:"restTage"`
	Budget      string                 `json:"budget"`
	Abgerechnet string                 `json:"abgerechnet"`
	Offen       string                 `json:"offen"`
	RestBudget  string                 `json:"restBudget"`
	Hinweise    []string               `json:"hinweise"`
	Personen    []string               `json:"personen"`
}

// PflegeJahr liefert die Fälle eines Jahres und den Stand von Budget und
// Wochen.
func (s *Service) PflegeJahr(jahr int) (PflegeJahrDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pflegeJahr(jahr)
}

// pflegeJahr ist PflegeJahr ohne Sperre (für Aufrufe, die sie schon halten).
func (s *Service) pflegeJahr(jahr int) (PflegeJahrDTO, error) {
	z, err := pflege.Regeln(civil.New(jahr, 1, 2).Time())
	if err != nil {
		return PflegeJahrDTO{}, err
	}
	d := PflegeJahrDTO{Jahr: jahr, Faelle: []PflegeFallAnsichtDTO{}, Hinweise: []string{}, Personen: []string{},
		Budget: money.Cents(z.GemeinsamerJahresbetrag).String()}

	var abgerechnet, offen money.Cents
	var kurzzeit, verhinderung money.Cents
	for _, f := range s.data.Pflege {
		f.EntgeltUndAufwand()
		if f.Deleted || f.Von.Year() != jahr {
			continue
		}
		if f.Person != "" && !slices.Contains(d.Personen, f.Person) {
			d.Personen = append(d.Personen, f.Person)
		}
		d.Faelle = append(d.Faelle, PflegeFallAnsichtDTO{
			ID: f.ID, Art: string(f.Art), Pflegegrad: f.Pflegegrad, Von: f.Von.String(), Bis: f.Bis.String(),
			Kosten: f.Kosten.String(), Entgelt: f.Entgelt.String(), Aufwand: f.Aufwand.String(),
			Variante: f.Variante, Minuten: f.Minuten, Ganztag: f.Ganztag, Person: f.Person, Erstattung: f.Erstattung.String(), Erstattet: f.Erstattet.String(),
			Offen: f.OffenBetrag().String(), Status: string(f.Status), Angehoerig: f.Angehoerig,
			Erwerbsmaessig: f.Erwerbsmaessig, Note: f.Note,
		})
		if f.Abgerechnet() {
			abgerechnet += f.Erstattet
		}
		if f.Status != model.PflegeAbgelehnt {
			d.Tage += pflege.Tage(f.Von.Time(), f.Bis.Time())
			offen += f.OffenBetrag()
			if f.Art == model.PflegeKurzzeit {
				kurzzeit += f.Erstattet + f.OffenBetrag()
			} else {
				verhinderung += f.Erstattet + f.OffenBetrag()
			}
		}
	}
	sort.Slice(d.Faelle, func(i, j int) bool { return d.Faelle[i].Von < d.Faelle[j].Von })

	d.Abgerechnet = abgerechnet.String()
	d.Offen = offen.String()
	d.RestTage = max(pflege.WochnMax*7-d.Tage, 0)
	rest := z.GemeinsamerJahresbetrag + z.VerhinderungMax - int(kurzzeit) - int(verhinderung)
	if rest < 0 {
		rest = 0
	}
	d.RestBudget = money.Cents(rest).String()
	if d.Tage > pflege.WochnMax*7 {
		d.Hinweise = append(d.Hinweise, "Die acht Wochen des Jahres sind überschritten.")
	}
	if rest == 0 && (offen > 0 || abgerechnet > 0) {
		d.Hinweise = append(d.Hinweise, "Der Jahresbetrag ist aufgebraucht.")
	}
	return d, nil
}

// PflegeFallSpeichern rechnet einen Fall mit dem Stand des Jahres und legt ihn
// ab. Ohne ID entsteht ein neuer Fall.
func (s *Service) PflegeFallSpeichern(in PflegeFallDTO) (PflegeJahrDTO, error) {
	von, err := civil.Parse(in.Von)
	if err != nil {
		return PflegeJahrDTO{}, fmt.Errorf("Von: %w", err)
	}
	jahr, err := s.pflegeJahr(von.Year())
	if err != nil {
		return PflegeJahrDTO{}, err
	}

	// Den Bestand des Jahres als Ausgangslage mitgeben, damit Grenzen greifen.
	in.VerbrauchteTage = jahr.Tage
	kurz, verh := money.Cents(0), money.Cents(0)
	for _, f := range jahr.Faelle {
		if f.Art == string(model.PflegeKurzzeit) {
			kurz += mustCents(f.Erstattung)
		} else {
			verh += mustCents(f.Erstattung)
		}
	}
	// Der Verbrauch derselben Art deckelt den Fall, der der anderen Art geht
	// in das gemeinsame Budget.
	if in.Art == string(model.PflegeKurzzeit) {
		in.VerbrauchtCent, in.GegenCent = kurz.String(), verh.String()
	} else {
		in.VerbrauchtCent, in.GegenCent = verh.String(), kurz.String()
	}

	e, err := s.PflegeRechne(in)
	if err != nil {
		return PflegeJahrDTO{}, err
	}

	status := model.PflegeStatus(in.Status)
	if status == "" {
		status = model.PflegeOffen
	}
	if in.ID != "" {
		// Beim Ändern bleibt der Stand, wenn keiner mitgegeben wird.
		if alt, ok := s.pflegeFall(in.ID); ok && in.Status == "" {
			status = alt.Status
		}
	}
	fall := model.PflegeFall{
		Art: model.PflegeArt(in.Art), Pflegegrad: in.Pflegegrad, Von: von,
		Entgelt: mustCents(in.Entgelt), Aufwand: mustCents(in.Aufwand),
		Erstattung: mustCents(e.Summe), Variante: in.Variante, Vorlauf: in.Vorlauf,
		Status: status, Note: in.Note, Minuten: in.Minuten, Ganztag: in.Ganztag, Person: in.Person,
	}
	fall.Kosten = fall.Entgelt + fall.Aufwand
	fall.Angehoerig = in.Variante != "" && in.Variante != "fremd"
	fall.Erwerbsmaessig = in.Variante == "erwerb"
	if in.Bis != "" {
		bis, err := civil.Parse(in.Bis)
		if err != nil {
			return PflegeJahrDTO{}, fmt.Errorf("Bis: %w", err)
		}
		fall.Bis = bis
	}
	if in.ID != "" {
		alt, ok := s.pflegeFall(in.ID)
		if !ok {
			return PflegeJahrDTO{}, fmt.Errorf("Fall %q gibt es nicht", in.ID)
		}
		fall.ID = alt.ID
		fall.Erstattet = alt.Erstattet
	} else {
		fall.ID = s.newID()
	}
	if status == model.PflegeErstattet && fall.Erstattet == 0 {
		fall.Erstattet = fall.Erstattung
	}
	if status != model.PflegeErstattet {
		fall.Erstattet = 0
	}
	if _, err := s.st.SavePflegeFall(fall); err != nil {
		return PflegeJahrDTO{}, err
	}
	if err := s.open(s.st.Root()); err != nil {
		return PflegeJahrDTO{}, err
	}
	return s.pflegeJahr(von.Year())
}

// PflegeStatus setzt den Stand eines Falls und den tatsächlich erstatteten
// Betrag.
func (s *Service) PflegeStatusUpdate(id, status, erstattet string) (PflegeJahrDTO, error) {
	f, ok := s.pflegeFall(id)
	if !ok {
		return PflegeJahrDTO{}, fmt.Errorf("Fall %q gibt es nicht", id)
	}
	neu := model.PflegeStatus(status)
	switch neu {
	case model.PflegeOffen, model.PflegeEingereicht, model.PflegeErstattet, model.PflegeAbgelehnt:
	default:
		return PflegeJahrDTO{}, fmt.Errorf("Status %q unbekannt", status)
	}
	f.Status = neu
	f.Erstattet = 0
	if neu == model.PflegeErstattet {
		if erstattet == "" {
			f.Erstattet = f.Erstattung
		} else {
			c, err := money.Parse(erstattet)
			if err != nil {
				return PflegeJahrDTO{}, err
			}
			f.Erstattet = c
		}
	}
	if _, err := s.st.SavePflegeFall(f); err != nil {
		return PflegeJahrDTO{}, err
	}
	if err := s.open(s.st.Root()); err != nil {
		return PflegeJahrDTO{}, err
	}
	return s.pflegeJahr(f.Von.Year())
}

// PflegeFallLoeschen entfernt einen Fall (weich, damit die Sync-Schicht ihn
// weiterkennt).
func (s *Service) PflegeFallLoeschen(id string) (PflegeJahrDTO, error) {
	f, ok := s.pflegeFall(id)
	if !ok {
		return PflegeJahrDTO{}, fmt.Errorf("Fall %q gibt es nicht", id)
	}
	f.Deleted = true
	if _, err := s.st.SavePflegeFall(f); err != nil {
		return PflegeJahrDTO{}, err
	}
	if err := s.open(s.st.Root()); err != nil {
		return PflegeJahrDTO{}, err
	}
	return s.pflegeJahr(f.Von.Year())
}

// pflegeFall sucht einen Fall im geladenen Bestand.
func (s *Service) pflegeFall(id string) (model.PflegeFall, bool) {
	for _, f := range s.data.Pflege {
		if f.ID == id && !f.Deleted {
			return f, true
		}
	}
	return model.PflegeFall{}, false
}

// mustCents liest einen Eurobetrag; Fehler ergeben 0 (die Prüfung passiert
// vorher beim Rechnen).
func mustCents(s string) money.Cents {
	c, err := money.Parse(s)
	if err != nil {
		return 0
	}
	return c
}
