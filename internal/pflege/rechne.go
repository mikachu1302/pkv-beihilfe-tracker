package pflege

import (
	"errors"
	"fmt"
	"time"
)

// TageProWoche, TageImJahr und Monatstage bilden die gesetzlichen Fristen ab
// (§ 37 Abs. 2 S. 1 SGB XI: der Kalendermonat wird mit 30 Tagen angesetzt).
const (
	TageProWoche = 7
	TageImJahr   = 365
	Monatstage   = 30
)

var (
	// ErrPflegegrad heißt: Pflegegrad 1 hat keinen Anspruch auf Pflegegeld,
	// Verhinderungs- oder Kurzzeitpflege.
	ErrPflegegrad = errors.New("kein Anspruch bei Pflegegrad 1")
	// ErrZeitraum heißt: Von/Bis fehlen oder liegen verkehrt.
	ErrZeitraum = errors.New("Zeitraum unvollständig oder verkehrt")
	// ErrVorlauf heißt: die sechs Monate Pflege vor der ersten Verhinderung
	// sind nicht erfüllt (bis 30.06.2025).
	ErrVorlauf = errors.New("Verhinderungspflege erst nach sechs Monaten Pflege")
)

// Tage zählt die Tage von..bis einschließlich.
func Tage(von, bis time.Time) int {
	if von.IsZero() || bis.IsZero() || bis.Before(von) {
		return 0
	}
	return int(bis.Sub(von).Hours()/24) + 1
}

// Pflegegeld ist der Pflegegeldanspruch für einen Zeitraum, tageweise aus dem
// Monatsbetrag (30-Tage-Monat). Pflegegrad 1 ergibt 0.
func Pflegegeld(grad int, von, bis time.Time) (int, error) {
	if grad < Grad2 || grad > Grad5 {
		return 0, ErrPflegegrad
	}
	if von.IsZero() || bis.IsZero() || bis.Before(von) {
		return 0, ErrZeitraum
	}
	z, err := Regeln(von)
	if err != nil {
		return 0, err
	}
	return z.PflegegeldBetrag(grad) * Tage(von, bis) / Monatstage, nil
}

// HalbesPflegegeld ist der hälftige Pflegegeldanspruch für Tage einer
// Verhinderungs- oder Kurzzeitpflege (§ 37 Abs. 2 S. 2 SGB XI), höchstens für
// die verbleibenden Wochen des Kalenderjahres.
func HalbesPflegegeld(grad int, von, bis time.Time, restTage int) (int, error) {
	if grad < Grad2 || grad > Grad5 {
		return 0, ErrPflegegrad
	}
	if von.IsZero() || bis.IsZero() || bis.Before(von) {
		return 0, ErrZeitraum
	}
	z, err := Regeln(von)
	if err != nil {
		return 0, err
	}
	n := min(Tage(von, bis), max(restTage, 0))
	return z.PflegegeldBetrag(grad) * n / (Monatstage * 2), nil
}

// Ersatzpflege ist ein Verhinderungs- oder Kurzzeitpflegefall.
type Ersatzpflege struct {
	Von, Bis       time.Time
	Kosten         int  // nachgewiesene Kosten in Cent
	Angehoerig     bool // bis zum zweiten Grad verwandt/verschwägert oder im Haushalt lebend
	Erwerbsmaessig bool // Ersatzpflege wird erwerbsmäßig ausgeübt
}

// Ergebnis ist das, was die App anzeigen kann.
type Ergebnis struct {
	Tage       int
	Wochen     int
	Erstattung int
	Pflegegeld int // hälftiges Pflegegeld für die Tage
	Hinweise   []string
}

// VerhinderungsGrenze ist der Höchstbetrag, den die Pflegekasse bei
// nicht erwerbsmäßiger Ersatzpflege durch Angehörige übernimmt: das Pflegegeld
// für zwei Monate (§ 39 Abs. 3 S. 2 SGB XI).
func VerhinderungsGrenze(z Zeitraum, grad int) int {
	return z.PflegegeldBetrag(grad) * 2
}

// Verhinderung rechnet einen Verhinderungsfall: erstattungsfähiger Betrag,
// hälftiges Pflegegeld und die Grenzen, die dabei greifen. Die schon im Jahr
// verbrauchten Tage und Beträge sowie die Kurzzeitpflege werden abgezogen.
func Verhinderung(grad int, v Ersatzpflege, verbrauchteTage, verbrauchtCent, kurzzeitCent int, vorherMindestens6MonateGepflegt bool) (Ergebnis, error) {
	if grad < Grad2 || grad > Grad5 {
		return Ergebnis{}, ErrPflegegrad
	}
	if v.Von.IsZero() || v.Bis.IsZero() || v.Bis.Before(v.Von) {
		return Ergebnis{}, ErrZeitraum
	}
	z, err := Regeln(v.Von)
	if err != nil {
		return Ergebnis{}, err
	}
	if z.SechsMonateVorlauf && !vorherMindestens6MonateGepflegt {
		return Ergebnis{}, ErrVorlauf
	}

	var e Ergebnis
	e.Hinweise = append(e.Hinweise, "Grundlage: "+z.Quelle)

	tage := Tage(v.Von, v.Bis)
	restTage := max(WochnMax*TageProWoche-verbrauchteTage, 0)
	e.Tage = min(tage, restTage)
	e.Wochen = (e.Tage + TageProWoche - 1) / TageProWoche
	if tage > restTage {
		e.Hinweise = append(e.Hinweise, fmt.Sprintf(
			"Gekürzt auf die restlichen %d Tage des Jahres (Höchstdauer acht Wochen je Kalenderjahr, § 39 Abs. 1 SGB XI).",
			e.Tage))
	}

	budget := z.VerhinderungBudget(kurzzeitCent) - verbrauchtCent
	if budget < 0 {
		budget = 0
	}
	grenze := -1
	if v.Angehoerig && !v.Erwerbsmaessig {
		grenze = VerhinderungsGrenze(z, grad)
		budget = min(budget, grenze)
		e.Hinweise = append(e.Hinweise, fmt.Sprintf(
			"Angehörige Ersatzpflege: höchstens das Pflegegeld für zwei Monate (%s €, § 39 Abs. 3 S. 2 SGB XI).",
			euro(grenze)))
	} else if v.Angehoerig {
		e.Hinweise = append(e.Hinweise, "Erwerbsmäßige Ersatzpflege durch Angehörige: die volle Höhe ist möglich (§ 39 Abs. 3 S. 1 SGB XI).")
	}

	e.Erstattung = min(v.Kosten, budget)
	if v.Kosten > budget {
		e.Hinweise = append(e.Hinweise, fmt.Sprintf("Von %s € sind %s € erstattungsfähig; der Rest bleibt selbst zu tragen.",
			euro(v.Kosten), euro(e.Erstattung)))
	}

	pf, err := HalbesPflegegeld(grad, v.Von, v.Bis, restTage)
	if err != nil {
		return Ergebnis{}, err
	}
	e.Pflegegeld = pf
	if pf > 0 {
		e.Hinweise = append(e.Hinweise, "Während der Verhinderungspflege wird die Hälfte des Pflegegeldes weitergezahlt (§ 37 Abs. 2 S. 2 SGB XI).")
	}

	if frist := Antragsfrist(v.Bis, z); !frist.IsZero() {
		e.Hinweise = append(e.Hinweise, "Antrag bis "+frist.Format(time.DateOnly)+" stellen.")
	}
	return e, nil
}

// Kurzzeitpflege rechnet eine Kurzzeitpflege: erstattungsfähiger Betrag und
// hälftiges Pflegegeld.
func Kurzzeitpflege(grad int, v Ersatzpflege, verbrauchteTage, verbrauchtCent, verhinderungCent int) (Ergebnis, error) {
	if grad < Grad2 || grad > Grad5 {
		return Ergebnis{}, ErrPflegegrad
	}
	if v.Von.IsZero() || v.Bis.IsZero() || v.Bis.Before(v.Von) {
		return Ergebnis{}, ErrZeitraum
	}
	z, err := Regeln(v.Von)
	if err != nil {
		return Ergebnis{}, err
	}

	var e Ergebnis
	e.Hinweise = append(e.Hinweise, "Grundlage: "+z.Quelle)

	tage := Tage(v.Von, v.Bis)
	restTage := max(WochnMax*TageProWoche-verbrauchteTage, 0)
	e.Tage = min(tage, restTage)
	e.Wochen = (e.Tage + TageProWoche - 1) / TageProWoche
	if tage > restTage {
		e.Hinweise = append(e.Hinweise, fmt.Sprintf(
			"Gekürzt auf die restlichen %d Tage des Jahres (Höchstdauer acht Wochen je Kalenderjahr, § 42 Abs. 2 SGB XI).",
			e.Tage))
	}

	budget := z.KurzzeitBudget(verhinderungCent) - verbrauchtCent
	if budget < 0 {
		budget = 0
	}
	e.Erstattung = min(v.Kosten, budget)
	if v.Kosten > e.Erstattung {
		e.Hinweise = append(e.Hinweise, fmt.Sprintf("Von %s € sind %s € erstattungsfähig; der Rest bleibt selbst zu tragen.",
			euro(v.Kosten), euro(e.Erstattung)))
	}

	pf, err := HalbesPflegegeld(grad, v.Von, v.Bis, restTage)
	if err != nil {
		return Ergebnis{}, err
	}
	e.Pflegegeld = pf

	if frist := Antragsfrist(v.Bis, z); !frist.IsZero() {
		e.Hinweise = append(e.Hinweise, "Antrag bis "+frist.Format(time.DateOnly)+" stellen.")
	}
	return e, nil
}

// Antragsfrist ist der letzte Tag, an dem die Erstattung beantragt werden kann:
// ab 2026 das Ende des Folgejahres (§ 39 Abs. 1 S. 3 SGB XI in der Fassung des
// BEEP). Vorher gibt es keine besondere Frist – die regelmäßige Verjährung
// gilt; dafür wird das Ende des vierten Folgejahres zurückgegeben.
func Antragsfrist(bis time.Time, z Zeitraum) time.Time {
	if bis.IsZero() {
		return time.Time{}
	}
	jahr := bis.Year() + 1
	if !z.AntragNurFolgejahr {
		jahr = bis.Year() + 4
	}
	return time.Date(jahr, time.December, 31, 0, 0, 0, 0, time.UTC)
}

// Entlastungsbetrag ist der Anspruch eines Monats (§ 45b Abs. 1 S. 1 SGB XI),
// auch bei Pflegegrad 1.
func Entlastungsbetrag(am time.Time) (int, error) {
	z, err := Regeln(am)
	if err != nil {
		return 0, err
	}
	return z.Entlastungsbetrag, nil
}

// Pflegehilfsmittel ist der Monatsbetrag für zum Verbrauch bestimmte
// Pflegehilfsmittel (§ 40 Abs. 2 SGB XI).
func Pflegehilfsmittel(am time.Time) (int, error) {
	z, err := Regeln(am)
	if err != nil {
		return 0, err
	}
	return z.Pflegehilfsmittel, nil
}

// euro formatiert Cent als Euro-Betrag mit Komma.
func euro(cent int) string {
	return fmt.Sprintf("%d,%02d", cent/100, cent%100)
}
