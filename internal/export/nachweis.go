// Package export erzeugt Dateien: Excel, Sammel-PDFs und den
// Verhinderungspflege-Nachweis.
package export

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/civil"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/phpdave11/gofpdf"
)

// vordruck341a ist der amtliche Nachweis über die Verhinderungspflege des LBV
// Baden-Württemberg (LBV 341a, Stand 09/26) als ausfüllbares Formular.
//
//go:embed vordrucke/341a.pdf
var vordruck341a []byte

// NachweisZeile ist eine stundenweise Verhinderung.
type NachweisZeile struct {
	Datum   string // TT.MM.JJJJ
	Stunden string // z. B. "4,5"
}

// NachweisGanztag ist eine ganztägige Verhinderung (Urlaub, Krankheit).
type NachweisGanztag struct {
	Von  string
	Bis  string
	Tage string
}

// NachweisPerson sind Name und Anschrift der Ersatzpflegeperson.
type NachweisPerson struct {
	Name      string
	Anschrift string
	Geburt    string
}

// NachweisDaten füllt den Vordruck. Die beiden Tabellen fassen je fünf Zeilen;
// mehr Zeilen brauchen einen weiteren Vordruck.
type NachweisDaten struct {
	BeihilfeName    string
	BeihilfeVorname string
	Personalnummer  string
	PflegeName      string
	PflegeVorname   string
	Ersatz          NachweisPerson
	Stundenweise    []NachweisZeile
	Ganztag         []NachweisGanztag
	HonorarStunden  string
	HonorarGanztag  string
	Datum           string // für die Unterschriftszeilen
}

// ZeilenProVordruck ist die Zahl der Zeilen je Tabelle im Vordruck.
const ZeilenProVordruck = 5

// NachweisBlaetter schneidet die Zeilen in Vordrucke; jeder Vordruck hat
// höchstens fünf Zeilen je Tabelle.
func NachweisBlaetter(d NachweisDaten) []NachweisDaten {
	stunden, tag := d.Stundenweise, d.Ganztag
	n := max((len(stunden)+ZeilenProVordruck-1)/ZeilenProVordruck,
		(len(tag)+ZeilenProVordruck-1)/ZeilenProVordruck, 1)
	out := make([]NachweisDaten, 0, n)
	for i := 0; i < n; i++ {
		b := d
		b.Stundenweise = schneide(stunden, i)
		b.Ganztag = schneide(tag, i)
		out = append(out, b)
	}
	return out
}

func schneide[T any](alle []T, i int) []T {
	von := i * ZeilenProVordruck
	if von >= len(alle) {
		return nil
	}
	return alle[von:min(von+ZeilenProVordruck, len(alle))]
}

// Feld ist eine Position im Vordruck (PDF-Punkte, Ursprung unten links) und
// ihr Inhalt.
type Feld struct {
	Seite  int
	X, Y   float64
	Breite float64
	Text   string
	Kreuz  bool
}

// Felder bildet die Daten auf Positionen im Vordruck ab. Unbelegte Zeilen
// bleiben weg, damit keine Platzhalter im Ausdruck stehen.
func (d NachweisDaten) Felder() []Feld {
	var f []Feld
	setze := func(seite int, x, y, breite float64, text string) {
		if text != "" {
			f = append(f, Feld{Seite: seite, X: x, Y: y, Breite: breite, Text: text})
		}
	}
	setze(1, 60, 489, 203, d.BeihilfeName)
	setze(1, 271, 489, 105, d.BeihilfeVorname)
	setze(1, 382, 489, 150, d.Personalnummer)
	setze(1, 60, 448, 203, d.PflegeName)
	setze(1, 271, 448, 105, d.PflegeVorname)
	setze(1, 60, 380, 475, d.Ersatz.Name)
	setze(1, 60, 363, 475, joinNonEmpty(" · ", d.Ersatz.Anschrift, d.Ersatz.Geburt))
	setze(2, 305, 664, 95, d.HonorarStunden)
	setze(2, 305, 635, 95, d.HonorarGanztag)
	setze(2, 58, 586, 130, d.Datum)
	setze(2, 295, 586, 130, d.Datum)

	spaltenDatum := []float64{59, 58, 58, 59, 59}
	zeilenStunden := []float64{299, 282, 265, 247, 231}
	for i, z := range d.Stundenweise {
		setze(1, spaltenDatum[i], zeilenStunden[i], 235, z.Datum)
		setze(1, 300, zeilenStunden[i], 235, z.Stunden)
	}
	zeilenTag := []float64{167, 150, 133, 116, 99}
	for i, z := range d.Ganztag {
		setze(1, 58, zeilenTag[i], 158, z.Von)
		setze(1, 221, zeilenTag[i], 154, z.Bis)
		setze(1, 379, zeilenTag[i], 155, z.Tage)
	}
	if len(d.Stundenweise) > 0 {
		f = append(f, Feld{Seite: 1, X: 63, Y: 335, Kreuz: true})
	}
	if len(d.Ganztag) > 0 {
		f = append(f, Feld{Seite: 1, X: 63, Y: 203, Kreuz: true})
	}
	return f
}

// Nachweis341a schreibt die ausgefüllten Vordrucke als PDF in den Ordner ziel.
// Die Werte werden in die Felder des Vordrucks gesetzt und als Text auf die
// Seite gezeichnet, damit der Ausdruck sie zeigt.
func Nachweis341a(d NachweisDaten, ziel string, basis string) ([]string, error) {
	if err := os.MkdirAll(ziel, 0o755); err != nil {
		return nil, err
	}
	var namen []string
	for i, blatt := range NachweisBlaetter(d) {
		name := basis
		if i > 0 {
			name = fmt.Sprintf("%s-%d", basis, i+1)
		}
		pdf := filepath.Join(ziel, name+".pdf")
		if err := schreibeVordruck(blatt, pdf); err != nil {
			return nil, fmt.Errorf("Vordruck %s: %w", name, err)
		}
		namen = append(namen, filepath.Base(pdf))
	}
	return namen, nil
}

// schreibeVordruck leert die Formularfelder, damit die Kästchen frei sind, und
// druckt die Werte an ihre Stelle. Das Ergebnis ist ein druckfertiges PDF ohne
// interaktive Felder.
func schreibeVordruck(d NachweisDaten, ziel string) error {
	tmp := filepath.Dir(ziel)
	leer := filepath.Join(tmp, "."+filepath.Base(ziel)+"-leer.pdf")
	quelle := filepath.Join(tmp, "."+filepath.Base(ziel)+"-form.pdf")
	if err := os.WriteFile(quelle, vordruck341a, 0o644); err != nil {
		return err
	}
	defer os.Remove(quelle)
	defer os.Remove(leer)

	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	if err := api.RemoveFormFieldsFile(context.Background(), quelle, leer, nil, conf); err != nil {
		return err
	}

	// Je Seite ein eigener Stempel: eine Seite des Stempels auf eine Seite des
	// Vordrucks, damit die Zuordnung eindeutig bleibt.
	seiten := map[int]string{}
	for _, seite := range []int{1, 2} {
		stempelSeite := gofpdf.New("P", "pt", "A4", "")
		stempelSeite.AddPage()
		for _, feld := range d.Felder() {
			if feld.Seite != seite {
				continue
			}
			if feld.Kreuz {
				stempelSeite.SetFont("Helvetica", "B", 11)
				stempelSeite.SetXY(feld.X, 842-feld.Y-12)
				stempelSeite.Cell(10, 12, "X")
				continue
			}
			stempelSeite.SetFont("Helvetica", "", 9)
			stempelSeite.SetXY(feld.X, 842-feld.Y-8)
			stempelSeite.CellFormat(feld.Breite, 12, feld.Text, "", 0, "L", false, 0, "")
		}
		pfad := filepath.Join(tmp, fmt.Sprintf(".%s-text-%d.pdf", filepath.Base(ziel), seite))
		defer os.Remove(pfad)
		if err := stempelSeite.OutputFileAndClose(pfad); err != nil {
			return err
		}
		seiten[seite] = pfad
	}

	beschreibung := "pos:tl, off:0 0, scale:1 abs, rot:0"
	// Seite für Seite: die Seite aus dem leeren Vordruck holen, stempeln und
	// am Ende zusammenführen.
	fertig := make([]string, 0, 2)
	for _, seite := range []int{1, 2} {
		teil := filepath.Join(tmp, fmt.Sprintf(".%s-seite-%d-leer.pdf", filepath.Base(ziel), seite))
		defer os.Remove(teil)
		if err := api.CollectFile(context.Background(), leer, teil, []string{fmt.Sprint(seite)}, conf); err != nil {
			return err
		}
		stempel, err := os.Open(seiten[seite])
		if err != nil {
			return err
		}
		gestempelt := filepath.Join(tmp, fmt.Sprintf(".%s-seite-%d.pdf", filepath.Base(ziel), seite))
		err = api.AddPDFWatermarksForReadSeekerFile(context.Background(), teil, gestempelt, []string{"1"}, true,
			stempel, 0, beschreibung, conf)
		stempel.Close()
		if err != nil {
			return err
		}
		fertig = append(fertig, gestempelt)
		defer os.Remove(gestempelt)
	}
	return api.MergeCreateFile(context.Background(), fertig, ziel, false, conf)
}

// joinNonEmpty verbindet die Teile mit einem Trenner und lässt leere weg.
func joinNonEmpty(sep string, teile ...string) string {
	out := ""
	for _, t := range teile {
		if t == "" {
			continue
		}
		if out != "" {
			out += sep
		}
		out += t
	}
	return out
}

// StundenText schreibt Minuten als Stunden mit Komma ("4,5").
func StundenText(minuten int) string {
	return strings.Replace(fmt.Sprintf("%.2f", float64(minuten)/60), ".", ",", 1)
}

// TageZwischen zählt die Tage von..bis einschließlich.
func TageZwischen(von, bis civil.Date) int {
	if von.IsZero() || bis.IsZero() || bis.Before(von) {
		return 0
	}
	return von.DaysUntil(bis) + 1
}
