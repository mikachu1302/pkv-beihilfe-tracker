package service

import (
	"fmt"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/civil"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/money"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/pflege"
)

// Pflege: Pflegegeld, Verhinderungs- und Kurzzeitpflege nach SGB XI. Gerechnet
// wird mit den gesetzlichen Beträgen; die Aufteilung auf die Kostenträger
// kommt aus dem Versicherungsschutz am Leistungstag (z. B. 70 % Beihilfe und
// 30 % PKV).

// PflegeWerteDTO sind die gesetzlichen Werte eines Jahres, für die Anzeige.
type PflegeWerteDTO struct {
	Ab                      string            `json:"ab"`
	Pflegegeld              map[string]string `json:"pflegegeld"` // Pflegegrad -> Monatsbetrag
	VerhinderungMax         string            `json:"verhinderungMax"`
	KurzzeitMax             string            `json:"kurzzeitMax"`
	UmwandlungMax           string            `json:"umwandlungMax"`
	GemeinsamerJahresbetrag string            `json:"gemeinsamerJahresbetrag"`
	Entlastungsbetrag       string            `json:"entlastungsbetrag"`
	Pflegehilfsmittel       string            `json:"pflegehilfsmittel"`
	Wohnumfeld              string            `json:"wohnumfeld"`
	Gemeinschaftliches      string            `json:"gemeinschaftlichesWohnen"`
	SechsMonateVorlauf      bool              `json:"sechsMonateVorlauf"`
	AntragNurFolgejahr      bool              `json:"antragNurFolgejahr"`
	Quelle                  string            `json:"quelle"`
}

// PflegeFallDTO ist eine Verhinderungs- oder Kurzzeitpflege.
type PflegeFallDTO struct {
	Art             string `json:"art"` // "verhinderung" oder "kurzzeit"
	Pflegegrad      int    `json:"pflegegrad"`
	Von             string `json:"von"`
	Bis             string `json:"bis"`
	Entgelt         string `json:"entgelt"`
	Aufwand         string `json:"aufwand"`
	Variante        string `json:"variante"`
	Minuten         int    `json:"minuten"`
	Ganztag         bool   `json:"ganztag"`
	Person          string `json:"person,omitempty"`
	VerbrauchteTage int    `json:"verbrauchteTage"`
	VerbrauchtCent  string `json:"verbraucht"`
	GegenCent       string `json:"gegen"` // schon verbrauchte Kurzzeit- bzw. Verhinderungspflege
	Vorlauf         bool   `json:"vorlauf"`
	ID              string `json:"id,omitempty"`
	Status          string `json:"status,omitempty"`
	Note            string `json:"note,omitempty"`
}

// PflegeTeilDTO ist der Anteil eines Kostenträgers.
type PflegeTeilDTO struct {
	Name    string `json:"name"`
	Prozent int    `json:"prozent"`
	Betrag  string `json:"betrag"`
}

// PflegeErgebnisDTO ist das Ergebnis einer Rechnung.
type PflegeErgebnisDTO struct {
	Tage       int             `json:"tage"`
	Wochen     int             `json:"wochen"`
	Erstattung []PflegeTeilDTO `json:"erstattung"`
	Grenze     string          `json:"grenze"`
	Pflegegeld []PflegeTeilDTO `json:"pflegegeld"`
	Summe      string          `json:"summe"`
	Hinweise   []string        `json:"hinweise"`
}

// PflegeWerte liefert die gesetzlichen Werte des Jahres, in das der Stichtag
// fällt (1. Januar).
func (s *Service) PflegeWerte(jahr int) (PflegeWerteDTO, error) {
	if jahr < 1900 || jahr > 2200 {
		return PflegeWerteDTO{}, fmt.Errorf("%d ist kein Jahr", jahr)
	}
	z, err := pflege.Regeln(civil.New(jahr, 1, 2).Time())
	if err != nil {
		return PflegeWerteDTO{}, err
	}
	d := PflegeWerteDTO{
		Ab:                      z.Ab,
		Pflegegeld:              map[string]string{},
		VerhinderungMax:         money.Cents(z.VerhinderungMax).String(),
		KurzzeitMax:             money.Cents(z.KurzzeitMax).String(),
		UmwandlungMax:           money.Cents(z.UmwandlungMax).String(),
		GemeinsamerJahresbetrag: money.Cents(z.GemeinsamerJahresbetrag).String(),
		Entlastungsbetrag:       money.Cents(z.Entlastungsbetrag).String(),
		Pflegehilfsmittel:       money.Cents(z.Pflegehilfsmittel).String(),
		Wohnumfeld:              money.Cents(z.Wohnumfeld).String(),
		Gemeinschaftliches:      money.Cents(z.GemeinschaftlichesWohnen).String(),
		SechsMonateVorlauf:      z.SechsMonateVorlauf,
		AntragNurFolgejahr:      z.AntragNurFolgejahr,
		Quelle:                  z.Quelle,
	}
	for grad, cent := range z.Pflegegeld {
		d.Pflegegeld[fmt.Sprint(grad)] = money.Cents(cent).String()
	}
	return d, nil
}

// PflegeRechne rechnet einen Fall und teilt die Beträge nach dem
// Versicherungsschutz am Leistungstag auf.
func (s *Service) PflegeRechne(in PflegeFallDTO) (PflegeErgebnisDTO, error) {
	v, err := civil.Parse(in.Von)
	if err != nil {
		return PflegeErgebnisDTO{}, fmt.Errorf("Von: %w", err)
	}
	b, err := civil.Parse(in.Bis)
	if err != nil {
		return PflegeErgebnisDTO{}, fmt.Errorf("Bis: %w", err)
	}
	entgelt, err := money.Parse(in.Entgelt)
	if err != nil {
		return PflegeErgebnisDTO{}, fmt.Errorf("Entgelt: %w", err)
	}
	aufwand := money.Cents(0)
	if in.Aufwand != "" {
		if aufwand, err = money.Parse(in.Aufwand); err != nil {
			return PflegeErgebnisDTO{}, fmt.Errorf("Aufwand: %w", err)
		}
	}
	verbraucht := money.Cents(0)
	if in.VerbrauchtCent != "" {
		if verbraucht, err = money.Parse(in.VerbrauchtCent); err != nil {
			return PflegeErgebnisDTO{}, fmt.Errorf("Verbraucht: %w", err)
		}
	}
	gegen := money.Cents(0)
	if in.GegenCent != "" {
		if gegen, err = money.Parse(in.GegenCent); err != nil {
			return PflegeErgebnisDTO{}, fmt.Errorf("Gegenbetrag: %w", err)
		}
	}

	fall := pflege.Ersatzpflege{Von: v.Time(), Bis: b.Time(), Entgelt: int(entgelt), Aufwand: int(aufwand),
		Variante: variante(in.Variante)}

	var (
		e pflege.Ergebnis
	)
	switch in.Art {
	case "verhinderung":
		e, err = pflege.Verhinderung(in.Pflegegrad, fall, in.VerbrauchteTage, int(verbraucht), int(gegen), in.Vorlauf)
	case "kurzzeit":
		e, err = pflege.Kurzzeitpflege(in.Pflegegrad, fall, in.VerbrauchteTage, int(verbraucht), int(gegen))
	default:
		return PflegeErgebnisDTO{}, fmt.Errorf("Art %q unbekannt", in.Art)
	}
	if err != nil {
		return PflegeErgebnisDTO{}, err
	}

	anteile, err := s.anteileAt(v)
	if err != nil {
		return PflegeErgebnisDTO{}, err
	}
	erstattung, err := pflege.Aufteilen(e.Erstattung, anteile)
	if err != nil {
		return PflegeErgebnisDTO{}, err
	}
	pflegegeld, err := pflege.Aufteilen(e.Pflegegeld, anteile)
	if err != nil {
		return PflegeErgebnisDTO{}, err
	}

	out := PflegeErgebnisDTO{Tage: e.Tage, Wochen: e.Wochen, Hinweise: e.Hinweise,
		Summe: money.Cents(e.Erstattung).String()}
	if e.Grenze > 0 {
		out.Grenze = money.Cents(e.Grenze).String()
	}
	for _, t := range erstattung {
		out.Erstattung = append(out.Erstattung, PflegeTeilDTO{Name: t.Name, Prozent: t.Prozent,
			Betrag: money.Cents(t.Betrag).String()})
	}
	for _, t := range pflegegeld {
		out.Pflegegeld = append(out.Pflegegeld, PflegeTeilDTO{Name: t.Name, Prozent: t.Prozent,
			Betrag: money.Cents(t.Betrag).String()})
	}
	return out, nil
}

// anteileAt übersetzt den Versicherungsschutz eines Tages in Anteile mit
// Namen.
func (s *Service) anteileAt(d civil.Date) ([]pflege.Anteil, error) {
	shares := s.data.Settings.SharesAt(d)
	var out []pflege.Anteil
	for _, sh := range shares {
		name := sh.PayerID
		if p, ok := s.data.Settings.Payer(sh.PayerID); ok && p.Name != "" {
			name = p.Name
		}
		out = append(out, pflege.Anteil{Name: name, Prozent: int(sh.Rate) / 100})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("für den %s ist kein Versicherungsschutz hinterlegt", d.String())
	}
	return out, nil
}

// variante liest die Art der Ersatzperson; unbekannt oder leer gilt als fremd.
func variante(s string) pflege.Variante {
	switch s {
	case "erwerb":
		return pflege.AngehoerigErwerb
	case "privat":
		return pflege.AngehoerigPrivat
	default:
		return pflege.Fremd
	}
}
