package pflege

// Variante ist die Art der Ersatzpflegeperson. Sie entscheidet, wie viel
// erstattet werden kann (§ 39 Abs. 2 und 3 SGB XI).
type Variante int

const (
	// Fremd: nicht bis zum zweiten Grad verwandt oder verschwägert und nicht
	// im Haushalt lebend – die volle Höhe des Jahresbetrags ist möglich.
	Fremd Variante = iota
	// AngehoerigErwerb: verwandt/verschwägert oder im Haushalt, aber
	// erwerbsmäßig – ebenfalls die volle Höhe.
	AngehoerigErwerb
	// AngehoerigPrivat: verwandt/verschwägert oder im Haushalt, nicht
	// erwerbsmäßig – regelmäßig begrenzt auf das Pflegegeld für zwei Monate;
	// nachgewiesene notwendige Aufwendungen darüber hinaus sind möglich,
	// zusammen höchstens bis zum Jahresbetrag (§ 39 Abs. 3 S. 2 bis 4).
	AngehoerigPrivat
)

// String ist der Name für die Oberfläche.
func (v Variante) String() string {
	switch v {
	case AngehoerigErwerb:
		return "Angehörige oder Haushalt, erwerbsmäßig"
	case AngehoerigPrivat:
		return "Angehörige oder Haushalt, nicht erwerbsmäßig"
	default:
		return "nicht verwandt und nicht im Haushalt"
	}
}

// ErwerbsmaessigKriterien sind die Faustregeln der Rechtsprechung zum
// erwerbsmäßigen Ausüben.
var ErwerbsmaessigKriterien = []string{
	"eine andere pflegebedürftige Person in den letzten 12 Monaten mindestens 8 Tage gepflegt, oder",
	"die Ersatzpflege länger als 4 Wochen (28 Tage) am Stück.",
}
