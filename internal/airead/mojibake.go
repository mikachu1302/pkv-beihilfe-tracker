package airead

import (
	"strings"
	"unicode/utf8"
)

// fixMojibake reverses a double encoding: UTF-8 read as Windows-1252, which
// turns "Orthopädie" into "OrthopÃ¤die". Some backends do that to their own
// answer (measured with a vLLM/DeepSeek gateway, 2026-12-11); the text
// recognition of the app is not affected.
//
// Only pairs that really are one UTF-8 sequence are converted; everything
// else stays as it is – a text that is already right ("Müller") keeps its
// characters next to a broken one, and a lone "Ã" stays.
func fixMojibake(s string) string {
	if !strings.ContainsAny(s, "ÃÂ") {
		return s
	}
	rs := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if (r == 'Ã' || r == 'Â') && i+1 < len(rs) {
			if next, ok := cp1252(rs[i+1]); ok {
				pair := []byte{byte(r), next}
				if utf8.Valid(pair) {
					d, _ := utf8.DecodeRune(pair)
					b.WriteRune(d)
					i++
					continue
				}
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

// cp1252 translates the characters of the range 0x80–0x9F in Windows-1252
// back to their byte; for everything up to 0xFF the code point is the byte.
func cp1252(r rune) (byte, bool) {
	if b, ok := cp1252Special[r]; ok {
		return b, true
	}
	if r <= 0xFF {
		return byte(r), true
	}
	return 0, false
}

var cp1252Special = map[rune]byte{
	'€': 0x80, '‚': 0x82, 'ƒ': 0x83, '„': 0x84, '…': 0x85, '†': 0x86, '‡': 0x87,
	'ˆ': 0x88, '‰': 0x89, 'Š': 0x8A, '‹': 0x8B, 'Œ': 0x8C, 'Ž': 0x8E, '‘': 0x91,
	'’': 0x92, '“': 0x93, '”': 0x94, '•': 0x95, '–': 0x96, '—': 0x97, '˜': 0x98,
	'™': 0x99, 'š': 0x9A, '›': 0x9B, 'œ': 0x9C, 'ž': 0x9E, 'Ÿ': 0x9F,
}

// fix applies fixMojibake to every text field of the answer.
func (a *Answer) fix() {
	for _, p := range []*string{&a.Art, &a.Behandler, &a.Zahlungsempfaenger, &a.IBAN,
		&a.Rechnungsnummer, &a.Kategorie, &a.Rechnungsdatum, &a.BehandlungVon,
		&a.BehandlungBis, &a.Betrag, &a.FaelligAm} {
		*p = fixMojibake(*p)
	}
}
