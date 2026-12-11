package service

import (
	"strings"
	"testing"
)

// Die Beträge kommen aus dem Gesetz, die Aufteilung aus dem hinterlegten
// Versicherungsschutz (hier 70 % Beihilfe, 30 % PKV).
func TestPflegeWerte(t *testing.T) {
	s := newTestService(t)
	w, err := s.PflegeWerte(2026)
	if err != nil {
		t.Fatal(err)
	}
	if w.Pflegegeld["3"] != "599.00" || w.GemeinsamerJahresbetrag != "3539.00" ||
		w.Entlastungsbetrag != "131.00" || !w.AntragNurFolgejahr || w.Quelle == "" {
		t.Errorf("%+v", w)
	}
	alt, err := s.PflegeWerte(2024)
	if err != nil {
		t.Fatal(err)
	}
	if alt.VerhinderungMax != "1612.00" || alt.AntragNurFolgejahr || !alt.SechsMonateVorlauf {
		t.Errorf("2024: %+v", alt)
	}
}

func TestPflegeRechneAufteilung(t *testing.T) {
	s := newTestService(t)
	e, err := s.PflegeRechne(PflegeFallDTO{
		Art: "verhinderung", Pflegegrad: 3, Von: "2026-04-01", Bis: "2026-04-05",
		Entgelt: "600", Variante: "privat", Vorlauf: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.Tage != 5 || e.Summe != "600.00" || len(e.Erstattung) != 2 {
		t.Fatalf("%+v", e)
	}
	if e.Erstattung[0].Name != "Beihilfe Bund" || e.Erstattung[0].Prozent != 70 ||
		e.Erstattung[0].Betrag != "420.00" || e.Erstattung[1].Name != "Muster PKV" ||
		e.Erstattung[1].Betrag != "180.00" {
		t.Errorf("Aufteilung: %+v", e.Erstattung)
	}
	// Hälftiges Pflegegeld läuft mit, ebenfalls aufgeteilt.
	if len(e.Pflegegeld) != 2 || e.Pflegegeld[0].Betrag != "34.93" {
		t.Errorf("Pflegegeld: %+v", e.Pflegegeld)
	}
	if !strings.Contains(strings.Join(e.Hinweise, " "), "2027-12-31") {
		t.Errorf("Frist fehlt: %v", e.Hinweise)
	}
}

func TestPflegeRechneGrenzen(t *testing.T) {
	s := newTestService(t)
	// Angehörige ohne Erwerbsmäßigkeit: zwei Monatsbeträge.
	e, err := s.PflegeRechne(PflegeFallDTO{
		Art: "verhinderung", Pflegegrad: 3, Von: "2026-04-01", Bis: "2026-04-14",
		Entgelt: "2000", Variante: "privat", Vorlauf: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.Summe != "1198.00" {
		t.Errorf("Grenze: %s", e.Summe)
	}
	// Ohne Versicherungsschutz am Leistungstag kein Ergebnis.
	if _, err := s.PflegeRechne(PflegeFallDTO{
		Art: "kurzzeit", Pflegegrad: 3, Von: "2022-05-01", Bis: "2022-05-05", Entgelt: "500",
	}); err == nil {
		t.Error("2022 muss scheitern")
	}
	// Pflegegrad 1 hat keinen Anspruch.
	if _, err := s.PflegeRechne(PflegeFallDTO{
		Art: "kurzzeit", Pflegegrad: 1, Von: "2026-05-01", Bis: "2026-05-05", Entgelt: "500",
	}); err == nil {
		t.Error("Pflegegrad 1 muss scheitern")
	}
}
