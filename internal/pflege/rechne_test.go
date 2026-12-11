package pflege

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func tag(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

// Die Werte hängen am Datum, nicht an der Programmversion: der 30.06.2025 ist
// der letzte Tag der alten Einzelbeträge, der 01.07.2025 der erste des
// Gemeinsamen Jahresbetrags.
func TestWerteWechselnAmStichtag(t *testing.T) {
	alt, err := Regeln(tag("2025-06-30"))
	if err != nil {
		t.Fatal(err)
	}
	if alt.VerhinderungMax != 161200 || alt.KurzzeitMax != 177400 || alt.GemeinsamerJahresbetrag != 0 ||
		alt.UmwandlungMax != 88700 {
		t.Errorf("30.06.2025: %+v", alt)
	}
	if got := alt.VerhinderungBudget(0); got != 161200 {
		t.Errorf("Budget 30.06.2025: %d", got)
	}

	neu, err := Regeln(tag("2025-07-01"))
	if err != nil {
		t.Fatal(err)
	}
	if neu.GemeinsamerJahresbetrag != 353900 || neu.VerhinderungMax != 0 {
		t.Errorf("01.07.2025: %+v", neu)
	}
	if got := neu.VerhinderungBudget(100000); got != 253900 {
		t.Errorf("Budget nach Kurzzeitpflege: %d", got)
	}
	if got := neu.VerhinderungBudget(400000); got != 0 {
		t.Errorf("Budget überzogen: %d", got)
	}
}

func TestVorFrist(t *testing.T) {
	if _, err := Regeln(tag("2023-12-31")); !errors.Is(err, ErrZuFrueh) {
		t.Errorf("2023: %v", err)
	}
}

// Pflegegrad 1 hat keinen Anspruch, Pflegegrad 2 bis 5 den gesetzlichen Betrag.
func TestPflegegeld(t *testing.T) {
	von, bis := tag("2026-03-01"), tag("2026-03-30")
	if _, err := Pflegegeld(1, von, bis); !errors.Is(err, ErrPflegegrad) {
		t.Errorf("Grad 1: %v", err)
	}
	got, err := Pflegegeld(2, von, bis)
	if err != nil {
		t.Fatal(err)
	}
	// 347 € je Monat, Monat mit 30 Tagen, 30 Tage Laufzeit.
	if got != 34700 {
		t.Errorf("Grad 2, 30 Tage: %d Cent", got)
	}
	krumm, err := Pflegegeld(5, tag("2026-03-01"), tag("2026-03-10"))
	if err != nil {
		t.Fatal(err)
	}
	if want := 99000 * 10 / Monatstage; krumm != want {
		t.Errorf("Grad 5, 10 Tage: %d, want %d", krumm, want)
	}
}

func TestHalbesPflegegeld(t *testing.T) {
	got, err := HalbesPflegegeld(3, tag("2026-05-01"), tag("2026-05-10"), 56)
	if err != nil {
		t.Fatal(err)
	}
	if want := 59900 * 10 / (Monatstage * 2); got != want {
		t.Errorf("halbes Pflegegeld: %d, want %d", got, want)
	}
	// Nur die restlichen Tage des Jahres zählen.
	knapp, err := HalbesPflegegeld(3, tag("2026-05-01"), tag("2026-05-10"), 4)
	if err != nil {
		t.Fatal(err)
	}
	if want := 59900 * 4 / (Monatstage * 2); knapp != want {
		t.Errorf("restliche Tage: %d, want %d", knapp, want)
	}
}

func TestVerhinderungAngehoerige(t *testing.T) {
	// Angehörige ohne Erwerbsmäßigkeit: höchstens zwei Monatsbeträge.
	e, err := Verhinderung(3, Ersatzpflege{
		Von: tag("2026-04-01"), Bis: tag("2026-04-14"), Entgelt: 300000, Variante: AngehoerigPrivat,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := 59900 * 2; e.Erstattung != want || e.Grenze != want {
		t.Errorf("Grenze: %d/%d, want %d", e.Erstattung, e.Grenze, want)
	}
	// Erwerbsmäßig: der Gemeinsame Jahresbetrag.
	e, err = Verhinderung(3, Ersatzpflege{
		Von: tag("2026-04-01"), Bis: tag("2026-04-14"), Entgelt: 300000, Variante: AngehoerigErwerb,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.Erstattung != 300000 {
		t.Errorf("erwerbsmäßig: %d", e.Erstattung)
	}
}

func TestVerhinderungGrenzen(t *testing.T) {
	// Acht Wochen: der 57. Tag fällt weg.
	e, err := Verhinderung(2, Ersatzpflege{
		Von: tag("2026-01-01"), Bis: tag("2026-03-31"), Entgelt: 400000,
	}, 50, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.Tage != 6 || e.Wochen != 1 {
		t.Errorf("Kappung: %d Tage, %d Wochen", e.Tage, e.Wochen)
	}
	// Gemeinsamer Jahresbetrag durch die Kurzzeitpflege aufgebraucht.
	e, err = Verhinderung(4, Ersatzpflege{
		Von: tag("2026-02-01"), Bis: tag("2026-02-05"), Entgelt: 40000,
	}, 0, 0, 353900, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.Erstattung != 0 {
		t.Errorf("Budget aufgebraucht: %d", e.Erstattung)
	}
	// Sechs Monate Vorpflege: bis 30.06.2025 Pflicht.
	if _, err = Verhinderung(3, Ersatzpflege{
		Von: tag("2025-06-01"), Bis: tag("2025-06-10"), Entgelt: 10000,
	}, 0, 0, 0, false); !errors.Is(err, ErrVorlauf) {
		t.Errorf("Vorlauf: %v", err)
	}
	if _, err = Verhinderung(3, Ersatzpflege{
		Von: tag("2025-07-01"), Bis: tag("2025-07-10"), Entgelt: 10000,
	}, 0, 0, 0, false); err != nil {
		t.Errorf("Vorlauf ab 07/2025: %v", err)
	}
}

// Die Antragsfrist: ab 2026 nur bis zum Ende des Folgejahres.
func TestAntragsfrist(t *testing.T) {
	e, err := Verhinderung(2, Ersatzpflege{
		Von: tag("2026-08-01"), Bis: tag("2026-08-07"), Entgelt: 10000,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(e.Hinweise, " "), "2027-12-31") {
		t.Errorf("Frist fehlt: %v", e.Hinweise)
	}
	alt, _ := Regeln(tag("2025-01-01"))
	if got := Antragsfrist(tag("2025-08-01"), alt).Format(time.DateOnly); got != "2029-12-31" {
		t.Errorf("Frist vor 2026: %s", got)
	}
}

func TestKurzzeitUndWeitereBetraege(t *testing.T) {
	if _, err := Kurzzeitpflege(1, Ersatzpflege{Von: tag("2026-01-01"), Bis: tag("2026-01-05")}, 0, 0, 0); !errors.Is(err, ErrPflegegrad) {
		t.Errorf("Grad 1: %v", err)
	}
	if got, _ := Entlastungsbetrag(tag("2026-01-01")); got != 13100 {
		t.Errorf("Entlastungsbetrag: %d", got)
	}
	if got, _ := Pflegehilfsmittel(tag("2026-01-01")); got != 4200 {
		t.Errorf("Pflegehilfsmittel: %d", got)
	}
	z, _ := Regeln(tag("2026-01-01"))
	if z.GemeinschaftlichesWohnen != 45000 || z.Wohnumfeld != 418000 {
		t.Errorf("2026: %+v", z)
	}
}

// Aufwendungen gehen bei Angehörigen über die Monatsgrenze hinaus, aber nur
// bis zum Jahresbetrag (§ 39 Abs. 3 S. 3, 4 SGB XI).
func TestVerhinderungAufwandUeberGrenze(t *testing.T) {
	e, err := Verhinderung(3, Ersatzpflege{
		Von: tag("2026-04-01"), Bis: tag("2026-04-05"), Entgelt: 200000, Aufwand: 30000,
		Variante: AngehoerigPrivat,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	// Entgelt auf 1.198 € gekappt, Aufwand voll, zusammen 1.228 €.
	if want := 119800 + 30000; e.Erstattung != want {
		t.Errorf("Erstattung: %d, want %d", e.Erstattung, want)
	}
	// Zusammen nicht über den Jahresbetrag.
	e, err = Verhinderung(3, Ersatzpflege{
		Von: tag("2026-04-01"), Bis: tag("2026-04-05"), Entgelt: 300000, Aufwand: 250000,
		Variante: AngehoerigPrivat,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.Erstattung != 353900 {
		t.Errorf("Deckel: %d", e.Erstattung)
	}
	// Fremde Ersatzperson: kein Entgeltdeckel, nur das Jahresbudget.
	e, err = Verhinderung(3, Ersatzpflege{
		Von: tag("2026-04-01"), Bis: tag("2026-04-05"), Entgelt: 500000, Variante: Fremd,
	}, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.Erstattung != 353900 || e.Grenze != 0 {
		t.Errorf("fremd: %d / Grenze %d", e.Erstattung, e.Grenze)
	}
}
