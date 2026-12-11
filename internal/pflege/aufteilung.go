package pflege

import "fmt"

// Anteil ist ein Kostenträger mit seinem Prozentsatz (Beihilfe/PKV-Aufteilung).
type Anteil struct {
	Name    string
	Prozent int
}

// Teil ist ein Betrag, der auf einen Kostenträger entfällt.
type Teil struct {
	Name    string
	Prozent int
	Betrag  int
}

// Aufteilen verteilt einen Betrag nach Prozenten. Der Rundungsrest landet beim
// letzten Anteil, damit die Summe der Teile den Betrag ergibt.
func Aufteilen(betrag int, anteile []Anteil) ([]Teil, error) {
	summe := 0
	for _, a := range anteile {
		if a.Prozent < 0 || a.Name == "" {
			return nil, fmt.Errorf("Anteil %q mit %d %% unbrauchbar", a.Name, a.Prozent)
		}
		summe += a.Prozent
	}
	if len(anteile) == 0 || summe != 100 {
		return nil, fmt.Errorf("Anteile ergeben %d %%, erwartet 100", summe)
	}
	out := make([]Teil, 0, len(anteile))
	verteilt := 0
	for i, a := range anteile {
		t := betrag * a.Prozent / 100
		if i == len(anteile)-1 {
			t = betrag - verteilt
		}
		verteilt += t
		out = append(out, Teil{Name: a.Name, Prozent: a.Prozent, Betrag: t})
	}
	return out, nil
}
