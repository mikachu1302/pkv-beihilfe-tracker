package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Der Nachweis braucht Stammdaten, sonst gibt es einen klaren Hinweis.
func TestPflegeNachweisOhneStammdaten(t *testing.T) {
	s := newTestService(t)
	fall := pflegeFall("600")
	if _, err := s.PflegeFallSpeichern(fall); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PflegeNachweis(2026, 4); err == nil || !strings.Contains(err.Error(), "Stammdaten") {
		t.Errorf("%v", err)
	}
}

// Aus den Fällen des Monats entsteht ein Vordruck mit beiden Tabellen und den
// Summen; Fälle anderer Monate bleiben draußen.
func TestPflegeNachweisSchreiben(t *testing.T) {
	s := newTestService(t)
	stamm := PflegeStammDTO{BeihilfeName: "Quartier", BeihilfeVorname: "Jan", Personalnummer: "4711",
		PflegeName: "Quartier", PflegeVorname: "Marta", ErsatzName: "Kirstin Quartier",
		ErsatzAnschrift: "Spitalstr. 94, 79539 Lörrach", ErsatzGeburt: "01.02.1985"}
	set, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	set.Pflege = true
	set.PflegeStamm = stamm
	if _, err := s.SaveSettings(set, nil); err != nil {
		t.Fatal(err)
	}

	stunden := pflegeFall("60")
	stunden.Von, stunden.Bis, stunden.Minuten = "2026-04-02", "2026-04-02", 270
	if _, err := s.PflegeFallSpeichern(stunden); err != nil {
		t.Fatal(err)
	}
	tag := pflegeFall("200")
	tag.Von, tag.Bis, tag.Ganztag = "2026-04-10", "2026-04-12", true
	if _, err := s.PflegeFallSpeichern(tag); err != nil {
		t.Fatal(err)
	}
	// Anderer Monat, darf nicht im Nachweis landen.
	fremd := pflegeFall("100")
	fremd.Von, fremd.Bis = "2026-05-04", "2026-05-05"
	if _, err := s.PflegeFallSpeichern(fremd); err != nil {
		t.Fatal(err)
	}

	namen, err := s.PflegeNachweis(2026, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(namen) != 1 || !strings.Contains(namen[0], "2026-04") {
		t.Fatalf("%v", namen)
	}
	pfad := filepath.Join(s.PflegeNachweisPfad(), namen[0])
	info, err := os.Stat(pfad)
	if err != nil || info.Size() < 10000 {
		t.Fatalf("%v, %d Bytes", err, info.Size())
	}

	// Zweiter Aufruf überschreibt, statt zu häufen.
	if _, err := s.PflegeNachweis(2026, 4); err != nil {
		t.Fatal(err)
	}
	eintraege, _ := os.ReadDir(s.PflegeNachweisPfad())
	if len(eintraege) != 1 {
		t.Errorf("%d Dateien", len(eintraege))
	}
}

// Ohne Fälle im Monat gibt es keinen Vordruck.
func TestPflegeNachweisLeererMonat(t *testing.T) {
	s := newTestService(t)
	if _, err := s.PflegeNachweis(2026, 7); err == nil {
		t.Error("leerer Monat muss scheitern")
	}
}

// Der Text für das DKV-Dashboard listet Datum, Stunden und Betrag, mit Summe.
func TestPflegeMonatsText(t *testing.T) {
	s := newTestService(t)
	a := pflegeFall("60")
	a.Von, a.Bis, a.Minuten, a.Person = "2026-04-02", "2026-04-02", 270, "Marta Quartier"
	if _, err := s.PflegeFallSpeichern(a); err != nil {
		t.Fatal(err)
	}
	b := pflegeFall("200")
	b.Von, b.Bis, b.Ganztag, b.Person = "2026-04-10", "2026-04-12", true, "Marta Quartier"
	if _, err := s.PflegeFallSpeichern(b); err != nil {
		t.Fatal(err)
	}

	text, err := s.PflegeMonatsText(2026, 4, "Marta Quartier")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(text, "2026-04-02") > strings.Index(text, "2026-04-10") {
		t.Errorf("nicht nach Datum sortiert: %q", text)
	}
	if !strings.Contains(text, "2026-04-02\t4,50 h\t60.00 €") || !strings.Contains(text, "ganztägig") ||
		!strings.Contains(text, "Summe\t4,50 h\t260.00 €") {
		t.Errorf("%q", text)
	}
	// Andere Person blendet die Fälle aus.
	if _, err := s.PflegeMonatsText(2026, 4, "Andere"); err == nil {
		t.Error("andere Person muss leer sein")
	}
}
