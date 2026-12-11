// Package pflege enthält die gesetzlichen Werte und Rechenregeln der sozialen
// Pflegeversicherung (SGB XI) für Pflegegeld, Verhinderungs- und Kurzzeitpflege
// – je Zeitraum, nicht je Programmversion.
//
// Quellen: §§ 37, 39, 40, 42, 42a, 45b SGB XI in der jeweils geltenden Fassung.
// Die Beträge sind in der Zeitreihe unten hinterlegt und mit Stand versehen;
// sie werden nicht berechnet, sondern nachgeschlagen. Die Reihe endet 2026 –
// die nächste Dynamisierung ist für den 1. Januar 2028 vorgesehen (§ 30 Abs. 1
// SGB XI), ein neuer Stand ist dann hier einzutragen.
//
// Das Paket rechnet nur; es speichert nichts und kennt keine Oberfläche.
package pflege

import (
	"errors"
	"fmt"
	"time"
)

// Pflegegrad 1 hat keinen Pflegegeldanspruch, ist aber beim Entlastungsbetrag
// und in gemeinschaftlichen Wohnformen berechtigt.
const (
	Grad1 = 1
	Grad2 = 2
	Grad5 = 5
)

// WochnMax ist die Höchstdauer der Verhinderungs- und Kurzzeitpflege je
// Kalenderjahr (§ 39 Abs. 1, § 42 Abs. 2 SGB XI) – in allen Zeiträumen gleich.
const WochnMax = 8

// Zeitraum ist eine Gültigkeitsperiode der Werte. Ab ist der erste Tag, an dem
// sie gilt.
type Zeitraum struct {
	Ab                       string      // JJJJ-MM-TT
	Pflegegeld               map[int]int // Pflegegrad -> Cent je Monat
	VerhinderungMax          int         // Cent je Kalenderjahr, 0 = über den Gemeinsamen Jahresbetrag
	KurzzeitMax              int         // Cent je Kalenderjahr, 0 = über den Gemeinsamen Jahresbetrag
	UmwandlungMax            int         // Cent, Kurzzeit- zu Verhinderungspflege umwandelbar
	GemeinsamerJahresbetrag  int         // Cent je Kalenderjahr, 0 = noch nicht eingeführt
	Entlastungsbetrag        int         // Cent je Monat
	Pflegehilfsmittel        int         // Cent je Monat
	Wohnumfeld               int         // Cent je Maßnahme
	GemeinschaftlichesWohnen int         // Cent je Monat, 0 = Leistung gibt es noch nicht
	SechsMonateVorlauf       bool        // Verhinderungspflege erst nach sechs Monaten Pflege
	AntragNurFolgejahr       bool        // Antrag nur bis zum Ende des Folgejahres
	Quelle                   string      // was in diesem Zeitraum gilt
}

// Zeitraeume ist die Zeitreihe, aufsteigend nach Ab. Die letzte passende Zeile
// gilt; ein Datum vor der ersten Zeile ist ein Fehler.
var Zeitraeume = []Zeitraum{
	{
		Ab:              "2024-01-01",
		Pflegegeld:      map[int]int{2: 34700, 3: 59900, 4: 80000, 5: 99000},
		VerhinderungMax: 161200, KurzzeitMax: 177400, UmwandlungMax: 80600,
		Entlastungsbetrag: 13100, Pflegehilfsmittel: 4200, Wohnumfeld: 418000,
		SechsMonateVorlauf: true,
		Quelle:             "§§ 37, 39, 40, 42, 45b SGB XI (Fassung bis 30.06.2025), § 30 Abs. 1 SGB XI: keine Erhöhung 2024",
	},
	{
		Ab:              "2025-01-01",
		Pflegegeld:      map[int]int{2: 34700, 3: 59900, 4: 80000, 5: 99000},
		VerhinderungMax: 161200, KurzzeitMax: 177400, UmwandlungMax: 88700,
		Entlastungsbetrag: 13100, Pflegehilfsmittel: 4200, Wohnumfeld: 418000,
		SechsMonateVorlauf: true,
		Quelle:             "§§ 37, 39, 42 SGB XI; Umwandlung ab 2025 auf 50 % des Kurzzeitpflegebetrags",
	},
	{
		Ab:                      "2025-07-01",
		Pflegegeld:              map[int]int{2: 34700, 3: 59900, 4: 80000, 5: 99000},
		GemeinsamerJahresbetrag: 353900,
		Entlastungsbetrag:       13100, Pflegehilfsmittel: 4200, Wohnumfeld: 418000,
		Quelle: "§ 42a SGB XI: Verhinderungs- und Kurzzeitpflege aus einem Gemeinsamen Jahresbetrag, " +
			"sechs Monate Vorpflege entfallen",
	},
	{
		Ab:                      "2026-01-01",
		Pflegegeld:              map[int]int{2: 34700, 3: 59900, 4: 80000, 5: 99000},
		GemeinsamerJahresbetrag: 353900,
		Entlastungsbetrag:       13100, Pflegehilfsmittel: 4200, Wohnumfeld: 418000,
		GemeinschaftlichesWohnen: 45000,
		AntragNurFolgejahr:       true,
		Quelle: "BEEP (BGBl. I Nr. 371, ab 01.01.2026): Antrag auf Verhinderungspflege nur bis zum Ende des " +
			"Folgejahres, § 45h SGB XI neu; Pflegegeld unverändert",
	},
}

// ErrZuFrueh heißt: das Datum liegt vor dem ersten bekannten Stand. Die Werte
// werden dann nicht geraten.
var ErrZuFrueh = errors.New("kein gesetzlicher Stand für diesen Zeitraum hinterlegt")

// Regeln liefert die Werte, die an einem Tag gelten.
func Regeln(am time.Time) (Zeitraum, error) {
	gefunden := false
	var treffer Zeitraum
	for _, z := range Zeitraeume {
		ab, err := time.Parse(time.DateOnly, z.Ab)
		if err != nil {
			return Zeitraum{}, fmt.Errorf("Zeitraum %s: %w", z.Ab, err)
		}
		if ab.After(am) {
			break
		}
		treffer, gefunden = z, true
	}
	if !gefunden {
		return Zeitraum{}, fmt.Errorf("%s: %w (erster Stand: %s)", am.Format(time.DateOnly), ErrZuFrueh, Zeitraeume[0].Ab)
	}
	return treffer, nil
}

// PflegegeldBetrag ist der Monatsbetrag des Pflegegeldes für einen Pflegegrad.
// Pflegegrad 1 ergibt 0.
func (z Zeitraum) PflegegeldBetrag(grad int) int {
	return z.Pflegegeld[grad]
}

// VerhinderungBudget ist der Jahresbetrag, der für Verhinderungspflege zur
// Verfügung steht – ohne den für Kurzzeitpflege schon verbrauchten Teil des
// Gemeinsamen Jahresbetrags.
func (z Zeitraum) VerhinderungBudget(kurzzeitVerbraucht int) int {
	if z.GemeinsamerJahresbetrag > 0 {
		rest := z.GemeinsamerJahresbetrag - kurzzeitVerbraucht
		if rest < 0 {
			return 0
		}
		return rest
	}
	return z.VerhinderungMax
}

// KurzzeitBudget ist der Jahresbetrag für Kurzzeitpflege.
func (z Zeitraum) KurzzeitBudget(verhinderungVerbraucht int) int {
	if z.GemeinsamerJahresbetrag > 0 {
		rest := z.GemeinsamerJahresbetrag - verhinderungVerbraucht
		if rest < 0 {
			return 0
		}
		return rest
	}
	return z.KurzzeitMax
}
