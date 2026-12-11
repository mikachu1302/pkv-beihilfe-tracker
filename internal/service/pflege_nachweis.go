package service

import (
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/civil"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/export"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/money"
)

// PflegeNachweis erzeugt den Vordruck 341a für einen Monat: die Fälle des
// Monats, getrennt nach stundenweise und ganztägig, mit den Summen des
// Honorars. Zurück kommen die Dateinamen im Ordner "nachweise".
func (s *Service) PflegeNachweis(jahr, monat int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, data, err := s.ready(); err != nil {
		_ = data
		return nil, err
	}
	if monat < 1 || monat > 12 {
		return nil, fmt.Errorf("%d ist kein Monat", monat)
	}

	stamm := s.data.Settings.PflegeStamm
	if stamm.BeihilfeName == "" || stamm.ErsatzName == "" {
		return nil, fmt.Errorf("Für den Nachweis fehlen die Stammdaten in den Einstellungen")
	}

	faelle := make([]model.PflegeFall, 0)
	for _, f := range s.data.Pflege {
		if f.Deleted || f.Von.Year() != jahr || int(f.Von.Time().Month()) != monat {
			continue
		}
		f.EntgeltUndAufwand()
		faelle = append(faelle, f)
	}
	if len(faelle) == 0 {
		return nil, fmt.Errorf("Für %02d.%d ist nichts erfasst", monat, jahr)
	}
	sort.Slice(faelle, func(i, j int) bool { return faelle[i].Von.Before(faelle[j].Von) })

	d := export.NachweisDaten{
		BeihilfeName:    stamm.BeihilfeName,
		BeihilfeVorname: stamm.BeihilfeVorname,
		Personalnummer:  stamm.Personalnummer,
		PflegeName:      stamm.PflegeName,
		PflegeVorname:   stamm.PflegeVorname,
		Ersatz: export.NachweisPerson{Name: stamm.ErsatzName, Anschrift: stamm.ErsatzAnschrift,
			Geburt: stamm.ErsatzGeburt},
		Datum: s.today().DE(),
	}

	var stundenCent, tagCent money.Cents
	for _, f := range faelle {
		// Ohne Stundenangabe und über mehrere Tage gilt der Fall als ganztägig.
		if f.Ganztag || (f.Minuten == 0 && export.TageZwischen(f.Von, f.Bis) > 1) {
			d.Ganztag = append(d.Ganztag, export.NachweisGanztag{
				Von:  f.Von.String(),
				Bis:  f.Bis.String(),
				Tage: fmt.Sprint(export.TageZwischen(f.Von, f.Bis)),
			})
			tagCent += f.Entgelt
			continue
		}
		d.Stundenweise = append(d.Stundenweise, export.NachweisZeile{
			Datum:   f.Von.String(),
			Stunden: export.StundenText(f.Minuten),
		})
		stundenCent += f.Entgelt
	}
	d.HonorarStunden = euroText(stundenCent)
	d.HonorarGanztag = euroText(tagCent)

	ziel := filepath.Join(s.st.Root(), "nachweise")
	basis := fmt.Sprintf("verhinderungspflege-%d-%02d", jahr, monat)
	return export.Nachweis341a(d, ziel, basis)
}

// euroText schreibt Cent als Euro mit Komma.
func euroText(c money.Cents) string {
	if c == 0 {
		return ""
	}
	return money.Cents(c).String()
}

// PflegeNachweisPfad ist der Ordner der Nachweise im Datenordner.
func (s *Service) PflegeNachweisPfad() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st == nil {
		return ""
	}
	return filepath.Join(s.st.Root(), "nachweise")
}

var _ = civil.Date{}
var _ = time.Now
