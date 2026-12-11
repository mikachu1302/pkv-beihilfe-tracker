package service

import "testing"

func pflegeFall(kosten string) PflegeFallDTO {
	return PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3, Von: "2026-04-01", Bis: "2026-04-05",
		Kosten: kosten, Angehoerig: true, Vorlauf: true}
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
		Von: "2026-01-01", Bis: "2026-01-20", Kosten: "3000", Vorlauf: true}); err != nil {
		t.Fatal(err)
	}
	// Der zweite Fall passt nur noch mit dem Rest.
	j, err := s.PflegeFallSpeichern(PflegeFallDTO{Art: "verhinderung", Pflegegrad: 3,
		Von: "2026-02-01", Bis: "2026-02-10", Kosten: "1000", Vorlauf: true})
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
