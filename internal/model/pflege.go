package model

import (
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/civil"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/money"
)

// PflegeArt ist die Leistung: Verhinderungs- oder Kurzzeitpflege.
type PflegeArt string

const (
	PflegeVerhinderung PflegeArt = "verhinderung"
	PflegeKurzzeit     PflegeArt = "kurzzeit"
)

// PflegeStatus ist der Stand der Abrechnung.
type PflegeStatus string

const (
	// PflegeOffen: durchgeführt oder geplant, noch nicht eingereicht.
	PflegeOffen PflegeStatus = "offen"
	// PflegeEingereicht: beim Kostenträger, Entscheidung steht aus.
	PflegeEingereicht PflegeStatus = "eingereicht"
	// PflegeErstattet: abgerechnet, Betrag ist geflossen.
	PflegeErstattet PflegeStatus = "erstattet"
	// PflegeAbgelehnt: abgerechnet, nichts geflossen.
	PflegeAbgelehnt PflegeStatus = "abgelehnt"
)

// PflegeFall ist eine Verhinderungs- oder Kurzzeitpflege im Jahresverlauf.
// Erstattungsfähig ist der gerechnete Betrag, Erstattet der tatsächlich
// geflossene – die Differenz zeigt, was offen ist.
type PflegeFall struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted,omitempty"`

	Art        PflegeArt   `json:"art"`
	Pflegegrad int         `json:"pflegegrad"`
	Von        civil.Date  `json:"von"`
	Bis        civil.Date  `json:"bis"`
	Kosten     money.Cents `json:"kosten,omitzero"`
	// Entgelt ist das Pflegeentgelt, Aufwand sind nachgewiesene notwendige
	// Aufwendungen (Fahrt, Reinigung). Kosten hält die Summe für alte Sätze.
	Entgelt money.Cents `json:"entgelt,omitzero"`
	Aufwand money.Cents `json:"aufwand,omitzero"`
	// Variante: fremd, erwerb oder privat (siehe pflege.Variante).
	Variante string `json:"variante,omitempty"`
	// Person ist die pflegebedürftige Person; leer heißt: die aus den
	// Stammdaten.
	Person string `json:"person,omitempty"`
	// Minuten ist die Dauer einer stundenweisen Verhinderung; Ganztag kennzeichnet
	// die ganztägige (Urlaub, Krankheit), für die nur Tage zählen.
	Minuten    int          `json:"minuten,omitempty"`
	Ganztag    bool         `json:"ganztag,omitempty"`
	Erstattung money.Cents  `json:"erstattung,omitzero"`
	Erstattet  money.Cents  `json:"erstattet,omitzero"`
	Status     PflegeStatus `json:"status"`

	Angehoerig     bool `json:"angehoerig,omitempty"`
	Erwerbsmaessig bool `json:"erwerbsmaessig,omitempty"`
	Vorlauf        bool `json:"vorlauf,omitempty"`

	Note string `json:"note,omitempty"`
}

// EntgeltUndAufwand füllt bei alten Sätzen Entgelt aus Kosten und leitet die
// Variante aus den früheren Häkchen ab.
func (f *PflegeFall) EntgeltUndAufwand() {
	if f.Entgelt == 0 && f.Aufwand == 0 {
		f.Entgelt = f.Kosten
	}
	if f.Variante == "" {
		switch {
		case f.Angehoerig && f.Erwerbsmaessig:
			f.Variante = "erwerb"
		case f.Angehoerig:
			f.Variante = "privat"
		default:
			f.Variante = "fremd"
		}
	}
}

// Abgerechnet heißt: der Fall ist entschieden (erstattet oder abgelehnt).
func (f PflegeFall) Abgerechnet() bool {
	return f.Status == PflegeErstattet || f.Status == PflegeAbgelehnt
}

// OffenBetrag ist der noch offene Erstattungsbetrag eines Falls.
func (f PflegeFall) OffenBetrag() money.Cents {
	if f.Abgerechnet() {
		return 0
	}
	return f.Erstattung
}

// PflegeStammdaten stehen im Nachweis über die Verhinderungspflege (LBV 341a).
type PflegeStammdaten struct {
	BeihilfeName    string `json:"beihilfeName,omitempty"`
	BeihilfeVorname string `json:"beihilfeVorname,omitempty"`
	Personalnummer  string `json:"personalnummer,omitempty"`
	PflegeName      string `json:"pflegeName,omitempty"`
	PflegeVorname   string `json:"pflegeVorname,omitempty"`
	ErsatzName      string `json:"ersatzName,omitempty"`
	ErsatzAnschrift string `json:"ersatzAnschrift,omitempty"`
	ErsatzGeburt    string `json:"ersatzGeburt,omitempty"`
}

// Leer prüft, ob noch nichts eingetragen ist.
func (s PflegeStammdaten) Leer() bool { return s == PflegeStammdaten{} }
