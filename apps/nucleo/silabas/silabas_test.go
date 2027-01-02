// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package silabas

import (
	"slices"
	"strings"
	"testing"
)

// partida escribe la palabra con sus cortes: «·» los que enseñan un guion y «|» los que no.
func partida(palabra, idioma string) string {
	rs := []rune(palabra)
	var b strings.Builder
	de := 0
	for _, c := range Cortes(rs, idioma) {
		b.WriteString(string(rs[de:c.En]))
		b.WriteString(map[bool]string{true: "·", false: "|"}[c.Guion])
		de = c.En
	}
	b.WriteString(string(rs[de:]))
	return strings.ReplaceAll(b.String(), string(GuionOpcional), "")
}

func TestSilabas(t *testing.T) {
	for idioma, palabras := range map[string]string{
		"es": "cons·truc·ción trans·por·te ca·rre·te·ra de·sa·rro·llo mu·cha·cho obs·tá·cu·lo ins·ti·tu·cio·nal cuan·do poe·ta ae·ro·puer·to ex·cep·ción mur·cié·la·go",
		"pt": "cons·tru·ção tra·ba·lho car·ro·ça ama·nhã de·sen·vol·vi·men·to",
		"it": "co·stru·zio·ne pas·seg·gia·ta mon·ta·gna que·stio·ne al·be·ro in·chio·stro",
		"fr": "cons·truc·tion mon·ta·gne ap·par·te·ment che·val pro·blè·me",
		"ro": "cons·truc·ție car·te pă·du·rea",
		"el": "άν·θρω·πος κα·τα·σκευή πέ·ντε αμπέ·λι εκ·στρα·τεία",
		"bg": "кни·жар·ни·ца уни·вер·си·тет",
		"hr": "knji·ga ses·tra raz·go·vor",
		"cs": "ses·tra uni·ver·zi·ta my·slet",
		"pl": "książ·ka uni·wer·sy·tet szko·ła",
		"lt": "uni·ver·si·te·tas kny·ga",
		"lv": "grā·ma·ta uni·ver·si·tā·te",
		"fi": "kir·jas·to yliopis·to Hel·sin·ki maail·ma",
		"et": "raa·ma·tu·ko·gu üli·kool",
		"en": "con·struc·tion bet·ter yel·low rolling move·ment hap·pi·ness under·stand inter·na·tional pic·ture problem coming",
		"de": "kom·men Lei·tung For·schung Freund·schaft mög·lich organi·sieren Frei·heit",
		"nl": "bak·ken moge·lijk rege·ling",
		"sv": "kom·mer tid·ning vän·skap tillägg",
		"da": "kom·mer reg·ning ven·skab",
		"nb": "kom·mer reg·ning venn·skap",
		"hu": "szabad·ság ret·teg rendőr",
		"ga": "Gaeltacht",
	} {
		for _, quiere := range strings.Fields(palabras) {
			if got := partida(strings.ReplaceAll(quiere, "·", ""), idioma); got != quiere {
				t.Errorf("%s: %s, y se esperaba %s", idioma, got, quiere)
			}
		}
	}
}

func TestLoQueNoSeDivide(t *testing.T) {
	for _, p := range []string{"casa", "UNESCO", "correo@ejemplo.eu", "www.sytue.eu/documentos", "ABC12345", "covid2019"} {
		if got := partida(p, "es"); got != p {
			t.Errorf("%s: %s", p, got)
		}
	}
	// Sin idioma, solo lo escrito; con un guion opcional, por ahí y por ningún otro sitio.
	for _, c := range [][3]string{
		{"franco-alemán", "", "franco-|alemán"},
		{"franco-alemán", "es", "fran·co-|ale·mán"},
		{"1914-1918", "", "1914-|1918"},
		{"-5", "", "-5"},
		{"-valor", "", "-valor"},
		{"construc\u00adción", "", "construc·ción"},
		{"construc\u00adción", "es", "construc·ción"},
		{"«construcción»,", "es-ES", "«cons·truc·ción»,"},
	} {
		if got := partida(c[0], c[1]); got != c[2] {
			t.Errorf("%q en %q: %s, y se esperaba %s", c[0], c[1], got, c[2])
		}
	}
}

// TestLosCortesVanEnOrdenYDentro, en todos los idiomas y con cualquier cosa.
func TestLosCortesVanEnOrdenYDentro(t *testing.T) {
	for idioma := range idiomas {
		for _, p := range []string{"", "a", "-", "\u00ad", "bcdfg", "aeiou", "ççççaçççç", "straßenbahn", "йога-йога", "a\u00ad\u00adb", "ungungung"} {
			rs := []rune(p)
			cs := Cortes(rs, idioma)
			if !slices.IsSortedFunc(cs, func(a, b Corte) int { return a.En - b.En }) {
				t.Errorf("%s %q: %v", idioma, p, cs)
			}
			for _, c := range cs {
				if c.En <= 0 || c.En >= len(rs) {
					t.Errorf("%s %q: %v se sale", idioma, p, c)
				}
			}
		}
	}
}
