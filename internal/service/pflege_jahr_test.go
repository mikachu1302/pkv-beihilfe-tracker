package service

import (
	"testing"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model"
)

func pflegeFall(kosten string) PflegeFallDTO {
	return PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3, Von: "2026-04-01", Bis: "2026-04-05",
		Entgelt: kosten, Variante: "privat", Vorlauf: true}
}

// Offen und abgerechnet werden getrennt geführt; erst der Status
// "erstattet" bucht Geld, ein abgelehnter Fall gibt Budget und Tage frei.
func TestPflegeJahrVerlauf(t *testing.T) {
	s := newTestService(t)

	j, err := s.PflegeFallSpeichern(pflegeFall("600"))
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Faelle) != 1 || j.Offen != "600.00" || j.Abgerechnet != "0.00" || j.Tage != 5 {
		t.Fatalf("%+v", j)
	}
	if j.RestTage != 56-5 || j.RestBudget != "2939.00" {
		t.Errorf("Rest: %d Tage, %s", j.RestTage, j.RestBudget)
	}

	id := j.Faelle[0].ID
	j, err = s.PflegeStatusUpdate(id, "erstattet", "600")
	if err != nil {
		t.Fatal(err)
	}
	if j.Abgerechnet != "600.00" || j.Offen != "0.00" || j.RestBudget != "2939.00" {
		t.Errorf("nach Erstattung: %+v", j)
	}

	// Ablehnung gibt Budget und Tage zurück.
	j, err = s.PflegeStatusUpdate(id, "abgelehnt", "")
	if err != nil {
		t.Fatal(err)
	}
	if j.Abgerechnet != "0.00" || j.Offen != "0.00" || j.Tage != 0 || j.RestBudget != "3539.00" {
		t.Errorf("nach Ablehnung: %+v", j)
	}

	// Eingereicht zählt wieder als offen, aber nicht als abgerechnet.
	j, _ = s.PflegeStatusUpdate(id, "eingereicht", "")
	if j.Offen != "600.00" || j.Abgerechnet != "0.00" {
		t.Errorf("nach Einreichung: %+v", j)
	}

	// Löschen entfernt den Fall aus dem Jahr.
	j, err = s.PflegeFallLoeschen(id)
	if err != nil || len(j.Faelle) != 0 || j.Tage != 0 {
		t.Errorf("nach Löschen: %+v, %v", j, err)
	}
}

// Gespeicherte Fälle begrenzen den nächsten: das Budget ist endlich.
func TestPflegeJahrGrenze(t *testing.T) {
	s := newTestService(t)
	if _, err := s.PflegeFallSpeichern(PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3,
		Von: "2026-01-01", Bis: "2026-01-20", Entgelt: "3000", Vorlauf: true}); err != nil {
		t.Fatal(err)
	}
	// Der zweite Fall passt nur noch mit dem Rest.
	j, err := s.PflegeFallSpeichern(PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3,
		Von: "2026-02-01", Bis: "2026-02-10", Entgelt: "1000", Vorlauf: true})
	if err != nil {
		t.Fatal(err)
	}
	if j.RestBudget != "0.00" || j.RestTage != 56-30 {
		t.Errorf("%+v", j)
	}
	// Der zweite Fall ist auf den Rest gedeckelt, nicht auf die vollen Kosten.
	if j.Faelle[1].Kosten != "1000.00" || j.Faelle[1].Erstattung != "539.00" {
		t.Errorf("Deckelung: %+v", j.Faelle[1])
	}
}

// Ändern hält den Stand; eine Teilerstattung bucht nur den geflossenen Betrag.
func TestPflegeJahrAendernUndTeilzahlung(t *testing.T) {
	s := newTestService(t)
	j, err := s.PflegeFallSpeichern(pflegeFall("600"))
	if err != nil {
		t.Fatal(err)
	}
	id := j.Faelle[0].ID

	// Ändern ohne Status: bleibt offen, Kosten werden neu gerechnet.
	aendern := pflegeFall("500")
	aendern.ID = id
	j, err = s.PflegeFallSpeichern(aendern)
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Faelle) != 1 || j.Faelle[0].Kosten != "500.00" || j.Faelle[0].Status != "offen" {
		t.Fatalf("ändern: %+v", j.Faelle)
	}
	if j.Offen != "500.00" {
		t.Errorf("offen: %s", j.Offen)
	}

	// Teilerstattung: 300 von 500.
	j, err = s.PflegeStatusUpdate(id, "erstattet", "300")
	if err != nil {
		t.Fatal(err)
	}
	if j.Abgerechnet != "300.00" || j.Faelle[0].Erstattet != "300.00" || j.Faelle[0].Offen != "0.00" {
		t.Errorf("Teilzahlung: %+v", j)
	}
	// Restbudget folgt dem erstatteten, nicht dem gerechneten Betrag.
	if j.RestBudget != "3239.00" {
		t.Errorf("Restbudget: %s", j.RestBudget)
	}
}

// Die Variante entscheidet die Grenze: fremd und erwerbsmäßig bis zum
// Jahresbetrag, privat nur zwei Monatsbeträge Entgelt plus Aufwendungen.
func TestPflegeVarianteGrenzen(t *testing.T) {
	s := newTestService(t)
	fall := PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3, Von: "2026-04-01", Bis: "2026-04-05",
		Entgelt: "4000", Vorlauf: true}

	fall.Variante = "fremd"
	j, err := s.PflegeFallSpeichern(fall)
	if err != nil {
		t.Fatal(err)
	}
	if j.Faelle[0].Erstattung != "3539.00" || j.Faelle[0].Variante != "fremd" {
		t.Errorf("fremd: %+v", j.Faelle[0])
	}
	if _, err := s.PflegeFallLoeschen(j.Faelle[0].ID); err != nil {
		t.Fatal(err)
	}

	// Privat: Entgelt auf 1.198 € gedeckelt, Rest selbst zu tragen.
	fall.Variante = "privat"
	j, err = s.PflegeFallSpeichern(fall)
	if err != nil {
		t.Fatal(err)
	}
	if j.Faelle[0].Erstattung != "1198.00" {
		t.Errorf("privat: %+v", j.Faelle[0])
	}
	if _, err := s.PflegeFallLoeschen(j.Faelle[0].ID); err != nil {
		t.Fatal(err)
	}

	// Erwerbsmäßig zählt trotz Verwandtschaft wie fremd.
	fall.Variante = "erwerb"
	j, err = s.PflegeFallSpeichern(fall)
	if err != nil {
		t.Fatal(err)
	}
	if j.Faelle[0].Erstattung != "3539.00" {
		t.Errorf("erwerb: %+v", j.Faelle[0])
	}
}

// Ein alter Satz ohne Variante gilt als fremd, sein Kostenbetrag als Entgelt.
func TestPflegeAlterSatz(t *testing.T) {
	var f model.PflegeFall
	f.Kosten = 25000
	f.EntgeltUndAufwand()
	if f.Entgelt != 25000 || f.Variante != "fremd" {
		t.Errorf("%+v", f)
	}
	f = model.PflegeFall{Kosten: 25000, Angehoerig: true}
	f.EntgeltUndAufwand()
	if f.Variante != "privat" {
		t.Errorf("%+v", f)
	}
}
