// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func leido(t *testing.T, aff, dic string) *hunspell {
	t.Helper()
	h, err := leerHunspell(strings.NewReader("SET UTF-8\n"+aff), strings.NewReader("9\n"+dic))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// sabeLas comprueba las buenas y, tras «|», las malas.
func sabeLas(t *testing.T, h *hunspell, palabras string) {
	t.Helper()
	buenas, malas, _ := strings.Cut(palabras, "|")
	for _, p := range strings.Fields(buenas) {
		if !h.Sabe(p) {
			t.Errorf("no sabe %q", p)
		}
	}
	for _, p := range strings.Fields(malas) {
		if h.Sabe(p) {
			t.Errorf("da por buena %q", p)
		}
	}
}

func TestLosAfijosYSusCondiciones(t *testing.T) {
	const aff = `
SFX S Y 3
SFX S 0 s [aeo]
SFX S 0 es [^aeoz]
SFX S z ces z
PFX R Y 1
PFX R 0 re .
SFX N N 1
SFX N ar ador ar
SFX D Y 1
SFX D ar ado/S ar
`
	h := leido(t, aff, "casa/S\npared/S\nluz/S\ncolocar/RND\nMadrid\n")
	sabeLas(t, h, `casa casas paredes luces recolocar colocador colocado colocados recolocado recolocados
		Casa CASAS Madrid MADRID | casaes pareds luzs recolocador recasa cASA madrid colocadors MaDrid`)
}

func TestLasDosFormasDeUnaRaiz(t *testing.T) {
	h := leido(t, "SFX A Y 1\nSFX A 0 a .\nSFX B Y 1\nSFX B 0 e .\n", "roj/A\nroj/B\nazul\n")
	sabeLas(t, h, "roja roje roj azul | roji azula")
}

func TestLoQueNoSeAdmite(t *testing.T) {
	const aff = `
FORBIDDENWORD X
NEEDAFFIX Y
KEEPCASE K
ONLYINCOMPOUND O
SFX S Y 1
SFX S 0 s .
`
	h := leido(t, aff, "gato/S\ngatos/X\nraiz/YS\nkg/K\nmedio/O\n")
	sabeLas(t, h, "gato raizs kg | gatos GATOS raiz Kg KG medio")
}

func TestLosCircunfijosVanJuntos(t *testing.T) {
	const aff = `
CIRCUMFIX X
PFX A Y 1
PFX A 0 leg/X .
SFX B Y 1
SFX B 0 obb/AX .
SFX C Y 1
SFX C 0 obb .
`
	sabeLas(t, leido(t, aff, "nagy/BC\n"), "nagy nagyobb legnagyobb | legnagy legnagyobbobb")
}

func TestLasCompuestas(t *testing.T) {
	const aff = `
COMPOUNDBEGIN B
COMPOUNDMIDDLE M
COMPOUNDEND E
COMPOUNDPERMITFLAG P
CHECKCOMPOUNDDUP
CHECKCOMPOUNDCASE
SFX S Y 1
SFX S 0 s/BP .
`
	h := leido(t, aff, "Arbeit/S\nplatz/E\nhaus/BME\nhof/M\n")
	sabeLas(t, h, "Arbeit Arbeits Arbeitsplatz hausplatz haushofplatz Haushofplatz | Arbeitplatz platzhaus hofplatz Arbeitshaushaus ArbeitsPlatz")
}

func TestLasCompuestasPorReglas(t *testing.T) {
	const aff = "COMPOUNDMIN 1\nONLYINCOMPOUND c\nCOMPOUNDRULE 2\nCOMPOUNDRULE n*1t\nCOMPOUNDRULE n*mp\n"
	h := leido(t, aff, "0/nm\n1/n1\n2/nm\n1th/tc\n2th/tc\n1st/p\n2nd/p\n")
	sabeLas(t, h, "1st 2nd 11th 12th 21st 122nd 212th | 1th 11st 12nd 21th 1stth")
}

func TestElJuegoDeLetras(t *testing.T) {
	c := func(s string) string {
		b, err := charmap.ISO8859_1.NewEncoder().String(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	h, err := leerHunspell(strings.NewReader(c("SET ISO8859-1\nTRY aeñ\nSFX Ñ Y 1\nSFX Ñ ón ones ón\n")), strings.NewReader(c("2\ncanción/Ñ\naño\n")))
	if err != nil {
		t.Fatal(err)
	}
	sabeLas(t, h, "canción canciones año AÑO | cancion ano")
}

func TestLoQueSeSustituyeYSeIgnora(t *testing.T) {
	h := leido(t, "ICONV 1\nICONV ’ '\nIGNORE \u00ad\nBREAK 2\nBREAK -\nBREAK ^-\n", "aujourd'hui\nbien\nvenu\n")
	sabeLas(t, h, "aujourd’hui aujourd'hui bien-venu -bien bi\u00aden | bien- bienvenu bien-mal")
}

func TestLasBanderasDeCadaModo(t *testing.T) {
	for modo, dic := range map[string]string{
		"FLAG long\nSFX aB Y 1\nSFX aB 0 s .\n":             "casa/xxaB\nmesa/Ba\n",
		"FLAG num\nSFX 1042 Y 1\nSFX 1042 0 s .\n":          "casa/7,1042\nmesa/104,2\n",
		"FLAG UTF-8\nSFX ñ Y 1\nSFX ñ 0 s .\n":              "casa/xñ\nmesa/n\n",
		"AF 2\nAF AB\nAF C\nSFX B Y 1\nSFX B 0 s .\n":       "casa/1\nmesa/2\n",
		"SFX B Y 1\nSFX B 0 s .\n":                          "casa/AB\t[N]\nmesa/A po:nombre\n",
		"FULLSTRIP\nSFX B Y 2\nSFX B 0 s .\nSFX B ir voy .": "casa/B\nir/B\nmesa\nvoya\n",
	} {
		sabeLas(t, leido(t, modo, dic), "casa casas mesa | mesas")
	}
}

func TestLasSugerencias(t *testing.T) {
	const aff = `
TRY aeiou
REP 2
REP ll y
REP ^aver$ a_ver
MAP 1
MAP uúü
NOSUGGEST !
OCONV 1
OCONV ' ’
SFX S Y 1
SFX S 0 s .
`
	h := leido(t, aff, "playa/S\ntelefono\nver\na\npingüino/S\nMadrid\nmierda/!\nd'ací\nadministracion\nordenar\npor\nfavor\n")
	for mal, primera := range map[string]string{
		"plalla":        "playa",
		"aver":          "a ver",
		"pinguinos":     "pingüinos",
		"telfeono":      "telefono",
		"telefon":       "telefono",
		"madrid":        "Madrid",
		"Plalla":        "Playa",
		"PLALLA":        "PLAYA",
		"d'aci":         "d’ací",
		"adminnistrcon": "administracion",
		"porfavor":      "por favor",
	} {
		if s := h.Sugiere(mal); len(s) == 0 || s[0] != primera {
			t.Errorf("%q: %q, se esperaba %q", mal, s, primera)
		}
	}
	if s := h.Sugiere("mierd"); slices.Contains(s, "mierda") {
		t.Errorf("sugiere lo que el diccionario pide callar: %q", s)
	}
	if s := h.Sugiere("xxxxxxxxxxxx"); len(s) != 0 {
		t.Errorf("sugiere %q", s)
	}
}

func TestElFicheroDelSistema(t *testing.T) {
	uno, dos := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", uno)
	t.Setenv("XDG_DATA_DIRS", "relativa:"+dos)
	pon := func(c, f string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(c, f)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(c, f), []byte("SET UTF-8\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"hunspell/es_MX", "hunspell/es_ES", "myspell/dicts/en_US", "hunspell/gl_AG", "hunspell/no_NO"} {
		pon(dos, f+".aff")
		pon(dos, f+".dic")
	}
	pon(uno, "hunspell/es_ES.aff")
	pon(uno, "hunspell/es_ES.dic")
	pon(uno, "hunspell/it_IT.aff") // sin su .dic
	for idioma, es := range map[string]string{
		"es": uno + "/hunspell/es_ES", "es-MX": dos + "/hunspell/es_MX", "es-AR": uno + "/hunspell/es_ES",
		"en": dos + "/myspell/dicts/en_US", "gl": dos + "/hunspell/gl_AG", "nb": dos + "/hunspell/no_NO", "it": "", "fr": "",
	} {
		if f := ficheroDe(idioma); f != es {
			t.Errorf("%s: %q, se esperaba %q", idioma, f, es)
		}
	}
	if !Hay([]string{"fr", "es"}) || Hay([]string{"fr", "it"}) || Hay(nil) {
		t.Error("Hay no dice lo que hay")
	}
}
