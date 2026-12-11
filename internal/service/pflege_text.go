package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/export"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/money"
)

// PflegeMonatsText gibt einen Monat als Text zum Abtippen ins Pflegedashboard
// der DKV aus: je Zeile Datum, Stunden, Betrag, darunter die Summe.
func (s *Service) PflegeMonatsText(jahr, monat int, person string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, _, err := s.ready(); err != nil {
		return "", err
	}
	if monat < 1 || monat > 12 {
		return "", fmt.Errorf("%d ist kein Monat", monat)
	}

	var (
		zeilen  []string
		minSum  int
		centSum money.Cents
	)
	faelle := make([]model.PflegeFall, 0)
	for _, f := range s.data.Pflege {
		if f.Deleted || f.Von.Year() != jahr || int(f.Von.Time().Month()) != monat {
			continue
		}
		faelle = append(faelle, f)
	}
	sort.Slice(faelle, func(i, j int) bool { return faelle[i].Von.Before(faelle[j].Von) })

	for _, f := range faelle {
		if person != "" && f.Person != "" && f.Person != person {
			continue
		}
		f.EntgeltUndAufwand()
		zeile := fmt.Sprintf("%s\t%s h\t%s €", f.Von.String(), export.StundenText(f.Minuten), f.Entgelt.String())
		// Mehrere Tage ohne Stundenangabe gelten als ganztägig.
		if f.Ganztag || (f.Minuten == 0 && export.TageZwischen(f.Von, f.Bis) > 1) {
			zeile = fmt.Sprintf("%s\tganztägig\t%s €", f.Von.String(), f.Entgelt.String())
		}
		zeilen = append(zeilen, zeile)
		minSum += f.Minuten
		centSum += f.Entgelt
	}
	if len(zeilen) == 0 {
		return "", fmt.Errorf("Für %02d.%d ist nichts erfasst", monat, jahr)
	}

	kopf := fmt.Sprintf("Verhinderungspflege %02d/%d", monat, jahr)
	if person != "" {
		kopf += " – " + person
	}
	return kopf + "\n" + strings.Join(zeilen, "\n") +
		fmt.Sprintf("\nSumme\t%s h\t%s €\n", export.StundenText(minSum), centSum.String()), nil
}
