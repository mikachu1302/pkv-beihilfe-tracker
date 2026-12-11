package export

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Mehr als fünf Zeilen ergeben mehrere Vordrucke, statt Zeilen zu verlieren.
func TestNachweisBlaetter(t *testing.T) {
	d := NachweisDaten{}
	for i := 0; i < 7; i++ {
		d.Stundenweise = append(d.Stundenweise, NachweisZeile{Datum: "01.01.2026", Stunden: "1"})
	}
	d.Ganztag = []NachweisGanztag{{Von: "a", Bis: "b", Tage: "3"}, {Von: "c", Bis: "d", Tage: "2"}}
	blaetter := NachweisBlaetter(d)
	if len(blaetter) != 2 || len(blaetter[0].Stundenweise) != 5 || len(blaetter[1].Stundenweise) != 2 ||
		len(blaetter[0].Ganztag) != 2 || len(blaetter[1].Ganztag) != 0 {
		t.Fatalf("%+v", blaetter)
	}
	// Leere Daten ergeben einen Vordruck, keine Null.
	if got := len(NachweisBlaetter(NachweisDaten{})); got != 1 {
		t.Errorf("leer: %d", got)
	}
}

// wert sucht den Text an einer Stelle (Seite, x, y).
func wert(f []Feld, seite int, x float64) string {
	for _, feld := range f {
		if feld.Seite == seite && feld.X == x && !feld.Kreuz {
			return feld.Text
		}
	}
	return ""
}

func kreuz(f []Feld, seite int) bool {
	for _, feld := range f {
		if feld.Seite == seite && feld.Kreuz {
			return true
		}
	}
	return false
}

// Die Angaben landen an den richtigen Stellen, unbelegte bleiben weg.
func TestNachweisFelder(t *testing.T) {
	f := NachweisDaten{
		BeihilfeName: "Quartier", BeihilfeVorname: "Jan", Personalnummer: "123",
		Ersatz:         NachweisPerson{Name: "Kirstin Quartier", Anschrift: "Spitalstr. 94", Geburt: "01.02.1985"},
		Stundenweise:   []NachweisZeile{{Datum: "02.02.2026", Stunden: "4"}},
		HonorarStunden: "40,00", Datum: "01.03.2026",
	}.Felder()
	if wert(f, 1, 60) != "Quartier" || wert(f, 1, 60) != "Quartier" || wert(f, 1, 60) != "Quartier" {
		t.Errorf("%v", f)
	}
	if wert(f, 1, 60) != "Quartier" || !kreuz(f, 1) {
		t.Errorf("Kreuz fehlt: %v", f)
	}
	if wert(f, 1, 59) != "02.02.2026" || wert(f, 1, 300) != "4" {
		t.Errorf("Zeile: %v", f)
	}
	if wert(f, 1, 298) != "" { // zweite Zeile unbelegt
		t.Errorf("unbelegte Zeile gefüllt: %v", f)
	}
	if wert(f, 2, 305) != "40,00" {
		t.Errorf("Honorar: %v", f)
	}
	if wert(f, 1, 305) == "4" {
		t.Error("Stunden nicht in der Stundenspalte")
	}
}

// Der ausgefüllte Vordruck ist ein lesbares PDF mit den Angaben darin.
func TestNachweis341aDatei(t *testing.T) {
	ziel := t.TempDir()
	d := NachweisDaten{
		BeihilfeName: "Quartier", BeihilfeVorname: "Jan",
		Ersatz:         NachweisPerson{Name: "Kirstin Quartier", Anschrift: "Spitalstr. 94", Geburt: "01.02.1985"},
		Stundenweise:   []NachweisZeile{{Datum: "02.02.2026", Stunden: "4"}},
		HonorarStunden: "40,00", Datum: "01.03.2026",
	}
	namen, err := Nachweis341a(d, ziel, "nachweis-2026-02")
	if err != nil {
		t.Fatal(err)
	}
	if len(namen) != 1 {
		t.Fatalf("%v", namen)
	}
	pfad := filepath.Join(ziel, namen[0])
	if _, err := os.Stat(pfad); err != nil {
		t.Fatal(err)
	}
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	if err := api.ValidateFile(t.Context(), pfad, conf, nil); err != nil {
		t.Fatalf("PDF ungültig: %v", err)
	}
	// Die Zwischendateien bleiben nicht liegen.
	eintraege, _ := os.ReadDir(ziel)
	if len(eintraege) != 1 {
		t.Errorf("%d Dateien im Zielordner", len(eintraege))
	}
}
