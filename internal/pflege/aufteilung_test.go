package pflege

import "testing"

// Der Rundungsrest darf nicht verschwinden: die Teile ergeben den Betrag.
func TestAufteilen(t *testing.T) {
	teile, err := Aufteilen(34700, []Anteil{{"Beihilfe", 70}, {"PKV", 30}})
	if err != nil {
		t.Fatal(err)
	}
	if len(teile) != 2 || teile[0].Betrag != 24290 || teile[1].Betrag != 10410 {
		t.Errorf("%+v", teile)
	}
	var summe int
	for _, teil := range teile {
		summe += teil.Betrag
	}
	if summe != 34700 {
		t.Errorf("Summe %d", summe)
	}
	// Ungerade Beträge: der Rest bleibt beim letzten Anteil.
	teile, err = Aufteilen(101, []Anteil{{"A", 70}, {"B", 30}})
	if err != nil {
		t.Fatal(err)
	}
	if teile[0].Betrag != 70 || teile[1].Betrag != 31 {
		t.Errorf("%+v", teile)
	}
	// Fehlerfälle.
	if _, err := Aufteilen(100, []Anteil{{"A", 50}}); err == nil {
		t.Error("50 % muss scheitern")
	}
	if _, err := Aufteilen(100, nil); err == nil {
		t.Error("keine Anteile muss scheitern")
	}
}
