// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// leidoRTF es lo que saca de un RTF un lector que sabe lo justo.
type leidoRTF struct {
	texto    string // el del documento, sin sus cabeceras ni sus pies
	parrafos int
}

// sinTextoRTF son los grupos cuyo contenido no es texto del documento.
var sinTextoRTF = []string{
	"fonttbl", "colortbl", "stylesheet", "info", "listtable", "listoverridetable", "listtext", "pict", "sp", "fldinst", "bkmkstart", "bkmkend",
	"nesttableprops", "nonesttables", "header", "headerl", "headerr", "headerf", "footer", "footerl", "footerr", "footerf",
}

var piezaDeRTF = regexp.MustCompile(`^(?:\\u(-?\d+)\?|\\([a-zA-Z]+)(-?\d+)? ?|\\'([0-9a-f]{2})|\\(.)|([{}])|([^\\{}]+))`)

// leerRTF falla si el fichero no está bien hecho: llaves sin pareja, algo que no sea ASCII o un grupo que
// un lector antiguo no se sabría saltar.
func leerRTF(t *testing.T, s string) leidoRTF {
	t.Helper()
	type grupo struct{ callado, primero bool }
	var (
		out   leidoRTF
		texto []uint16
		pila  []grupo
	)
	if i := strings.IndexFunc(s, func(r rune) bool { return r > '~' || r < ' ' && r != '\n' }); i >= 0 {
		t.Fatalf("lleva algo que no es ASCII: %q", s[i:min(len(s), i+20)])
	}
	for resto := strings.ReplaceAll(s, "\n", ""); resto != ""; {
		m := piezaDeRTF.FindStringSubmatch(resto)
		if m == nil {
			t.Fatalf("no se entiende %.60q", resto)
		}
		resto = resto[len(m[0]):]
		if len(pila) == 0 && m[6] != "{" {
			t.Fatalf("hay algo fuera: %.60q", m[0]+resto)
		}
		if m[6] == "{" {
			g := grupo{primero: true}
			if len(pila) > 0 {
				g.callado = pila[len(pila)-1].callado
			}
			pila = append(pila, g)
			continue
		}
		g := &pila[len(pila)-1]
		primero := g.primero
		g.primero = false
		switch {
		case m[6] == "}":
			pila = pila[:len(pila)-1]
		case primero && m[5] == "*":
			g.primero = true
		case primero && slices.Contains(sinTextoRTF, m[2]):
			g.callado = true
		case g.callado:
		case m[1] != "":
			n, err := strconv.ParseInt(m[1], 10, 16)
			if err != nil {
				t.Fatal(err)
			}
			texto = append(texto, uint16(n)) //nolint:gosec // va con signo en el fichero
		case slices.Contains([]string{"par", "cell", "nestcell", "sect"}, m[2]):
			out.parrafos++
		case m[2] == "tab":
			texto = append(texto, '\t')
		case m[2] == "line":
			texto = append(texto, '\n')
		case m[5] != "":
			signo := map[string]uint16{"~": 0xA0, "_": 0x2011, "-": 0xAD, `\`: '\\', "{": '{', "}": '}'}[m[5]]
			if signo == 0 {
				t.Fatalf("no se entiende %q", m[0])
			}
			texto = append(texto, signo)
		case m[7] != "":
			texto = append(texto, utf16.Encode([]rune(m[7]))...)
		}
	}
	if len(pila) != 0 {
		t.Fatalf("quedan %d grupos sin cerrar", len(pila))
	}
	out.texto = string(utf16.Decode(texto))
	return out
}

// comoElDeWord comprueba que el RTF de un documento dice lo mismo que su DOCX.
func comoElDeWord(t *testing.T, d Documento, op Opciones) {
	t.Helper()
	raiz, err := leerNodos([]byte(enWord(t, d, op)["word/document.xml"]))
	if err != nil {
		t.Fatal(err)
	}
	var quiero leidoRTF
	var b strings.Builder
	var anda func(n *etiqueta)
	anda = func(n *etiqueta) {
		switch n.nombre {
		case "w:p":
			quiero.parrafos++
		case "w:t":
			b.WriteString(n.texto)
		case "w:tab":
			if n.val() == "" {
				b.WriteByte('\t')
			}
		case "w:softHyphen":
			b.WriteRune('\u00AD')
		case "w:br":
			if n.attrs["w:type"] == "" {
				b.WriteByte('\n')
			}
		}
		for _, h := range n.hijos {
			anda(h)
		}
	}
	anda(raiz)
	quiero.texto = b.String()
	s := enRTF(t, d, op)
	hay := leerRTF(t, s)
	hay.parrafos -= strings.Count(s, `\par\sect`) + strings.Count(s, `\pagebb\par`) // los que se añaden para que la sección tenga su página
	if hay != quiero {
		t.Errorf("el RTF dice %q en %d párrafos, y el DOCX %q en %d", hay.texto, hay.parrafos, quiero.texto, quiero.parrafos)
	}
}

func enRTF(t *testing.T, d Documento, op Opciones) string {
	t.Helper()
	op.Formato = RTF
	b, err := Escribir(d, op)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type casoDeRTF struct {
	nombre string
	doc    Documento
	op     Opciones
	quiero string
}

// pasarCasosDeRTF compara desde la primera sección, sin el paréntesis final.
func pasarCasosDeRTF(t *testing.T, casos []casoDeRTF) {
	t.Helper()
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := enRTF(t, c.doc, c.op)
			_, hay, _ := strings.Cut(s, `\sectd`)
			hay = `\sectd` + strings.TrimSuffix(hay, "}\n")
			if hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

func TestRTFElPrincipio(t *testing.T) {
	d := hojaDe(cambiada(parrafoDe(60, 3, "Hola"), func(p *Pieza) {
		p.Tramos = append(p.Tramos, Tramo{Texto: "k", Letra: Letra{Familia: "Courier New", Genero: Fija, Tam: 10, Color: "ff8001"}})
	}))
	d.Titulo, d.Autor, d.Idioma = `Año {1} \ 2`, "Łucja 😀", "es-ES"
	s := enRTF(t, d, Opciones{})
	quiero := `{\rtf1\ansi\ansicpg1252\uc1\deff0\deflang3082
{\fonttbl{\f0\fnil\fcharset0 ;}{\f1\fmodern\fcharset0 Courier New;}}
{\colortbl;\red255\green128\blue1;}
{\stylesheet{\s0\sb0\sa0 Normal;}{\s1\outlinelevel0\sb0\sa0 heading 1;}{\s2\outlinelevel1\sb0\sa0 heading 2;}{\s3\outlinelevel2\sb0\sa0 heading 3;}{\s4\outlinelevel3\sb0\sa0 heading 4;}{\s5\outlinelevel4\sb0\sa0 heading 5;}{\s6\outlinelevel5\sb0\sa0 heading 6;}{\s7\sb0\sa0 List Paragraph;}{\s8\sb0\sa0 toc 1;}{\s9\sb0\sa0 header;}{\s10\sb0\sa0 footer;}}
{\info{\title A\u241?o \{1\} \\ 2}{\author \u321?ucja \u-10179?\u-8704?}}
\viewkind1\deftab720\widowctrl\paperw12000\paperh16000\margl1000\margr1000\margt1040\margb760`
	if hay, _, _ := strings.Cut(s, "\n\\sectd"); hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
	d = hojaDe(cambiada(parrafoDe(60, 3, "Hola"), func(p *Pieza) { p.Tramos[0].Letra = Letra{Familia: "Garamond", Genero: ConRemate, Tam: 10} }))
	d.Idioma = "xx"
	if s := enRTF(t, d, Opciones{}); !strings.Contains(s, `\deff0`+"\n"+`{\fonttbl{\f0\froman\fcharset0 Garamond{\*\falt Times New Roman};}}`) {
		t.Errorf("con otra letra y un idioma sin código empieza por %.300s", s)
	}
	if !strings.HasSuffix(s, "\\par}\n") {
		t.Errorf("acaba en %q", s[len(s)-20:])
	}
}

func TestRTFLosParrafos(t *testing.T) {
	uno := func(f func(p *Pieza)) Documento { return hojaDe(cambiada(parrafoDe(60, 3, "Hola"), f)) }
	pasarCasosDeRTF(t, []casoDeRTF{
		{nombre: "seguido", doc: uno(func(*Pieza) {}), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "centrado", doc: uno(func(p *Pieza) { p.Alinear, p.Caja[0], p.Caja[2] = Centro, 200, 400 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\qc\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "a la derecha, con sangria", doc: uno(func(p *Pieza) { p.Alinear, p.Caja[2] = Derecha, 530 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\qr\fi0\li0\ri400\lin0\rin400\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "justificado con la primera hacia dentro", doc: uno(func(p *Pieza) { p.Alinear, p.Primera = Justificado, 20 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\qj\fi400\li0\ri0\lin0\rin0\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "con la primera hacia fuera", doc: uno(func(p *Pieza) { p.Primera, p.Caja[0] = -15, 50 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\fi-300\li300\ri0\lin300\rin0\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "de derecha a izquierda", doc: uno(func(p *Pieza) { p.Tramos[0].Texto, p.Alinear, p.Caja[2] = "שלום", Derecha, 500 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\rtlpar\qr\fi0\li0\ri1000\lin1000\rin0\sb0\sl240\slmult0\f0\fs20 {\plain\ltrch\af0\afs20\rtlch\f0\fs20 \u1513?\u1500?\u1493?\u1501?}\par`},
		{nombre: "de derecha a izquierda, al otro lado", doc: uno(func(p *Pieza) { p.Tramos[0].Texto, p.Alinear = "שלום", Izquierda }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\rtlpar\ql\sb0\sl240\slmult0\f0\fs20 {\plain\ltrch\af0\afs20\rtlch\f0\fs20 \u1513?\u1500?\u1493?\u1501?}\par`},
		{nombre: "sobre un color", doc: uno(func(p *Pieza) { p.Relleno = "ffff00" }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\cbpat1\f0\fs20 {\plain\f0\fs20 Hola}\par`},
		{nombre: "titulos", doc: hojaDe(cambiada(linea(50, 200, 60, "Uno"), func(p *Pieza) { p.Clase, p.Nivel, p.Tramos[0].Letra.Tam = Titulo, 1, 20 }), parrafoDe(100, 2, "Sigue.")), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s1\keepn\outlinelevel0\ql\f0\fs40 {\plain\f0\fs40 Uno}\par
\pard\widctlpar\plain\s0\ql\sb560\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Sigue.}\par`},
		{nombre: "tabuladores", doc: hojaDe(linea(50, 90, 60, "Nombre"), linea(200, 260, 60, "Ana"), linea(500, 550, 60, "12"), parrafoDe(100, 3, "Fin.")), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\tx3000\tqr\tx10000\f0\fs20 {\plain\f0\fs20 Nombre\tab }{\plain\f0\fs20 Ana\tab }{\plain\f0\fs20 12}\par
\pard\widctlpar\plain\s0\ql\sb560\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Fin.}\par`},
		{nombre: "renglones justos", doc: uno(func(p *Pieza) { p.Interlineado = 8 }), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl-160\slmult0\f0\fs20 {\plain\f0\fs20 Hola}\par`},
	})
}

func TestRTFLaLetra(t *testing.T) {
	doc := func(ts ...Tramo) Documento {
		return hojaDe(cambiada(parrafoDe(60, 3, ""), func(p *Pieza) { p.Tramos = ts }))
	}
	de := func(texto string, f func(l *Letra)) Tramo {
		t := Tramo{Texto: texto, Letra: Letra{Familia: "Arial", Genero: SinRemate, Tam: 10}}
		f(&t.Letra)
		return t
	}
	liso := de("Lo que mas sale en este documento ", func(*Letra) {})
	pasarCasosDeRTF(t, []casoDeRTF{
		{nombre: "cada cosa", doc: doc(liso, de("n", func(l *Letra) { l.Negrita = true }), de("c", func(l *Letra) { l.Cursiva = true }), de("s", func(l *Letra) { l.Subrayada = true }),
			de("t", func(l *Letra) { l.Tachada = true }), de("2", func(l *Letra) { l.Sube = 1 }), de("3", func(l *Letra) { l.Sube = -1 }), de("r", func(l *Letra) { l.Resaltado = "ffff00" }),
			de("k", func(l *Letra) { l.Color, l.Tam = "ff0000", 12.4 }), de("m", func(l *Letra) { l.Familia, l.Genero = "Courier New", Fija })), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Lo que mas sale en este documento }{\plain\f0\fs20\b n}{\plain\f0\fs20\i c}{\plain\f0\fs20\ul s}{\plain\f0\fs20\strike t}{\plain\f0\fs20\super 2}{\plain\f0\fs20\sub 3}{\plain\f0\fs20\chshdng0\chcbpat1\cb1 r}{\plain\f0\fs25\cf2 k}{\plain\f1\fs20 m}\par`},
		{nombre: "lo que un RTF no admite tal cual", doc: doc(de("uno\ndos\ttres\u00ADcuatro {5} \\6 a\u00A0b\u2011c ñ€漢😀", func(*Letra) {})), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 uno\line dos\tab tres\-cuatro \{5\} \\6 a\~b\_c \u241?\u8364?\u28450?\u-10179?\u-8704?}\par`},
		{nombre: "escrituras que se componen", doc: doc(liso, de("ไทย", func(l *Letra) { l.Negrita = true }), de("नम", func(l *Letra) { l.Cursiva = true }), de("سلام", func(l *Letra) { l.Negrita, l.Cursiva = true, true })), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Lo que mas sale en este documento }{\plain\rtlch\af0\afs20\ab\ltrch\f0\fs20\b \u3652?\u3607?\u3618?}{\plain\rtlch\af0\afs20\ai\ltrch\f0\fs20\i \u2344?\u2350?}{\plain\ltrch\af0\afs20\ab\ai\rtlch\f0\fs20\b\i \u1587?\u1604?\u1575?\u1605?}\par`},
		{nombre: "enlaces", doc: doc(liso, Tramo{Texto: "web", Letra: liso.Letra, URL: "https://sytue.eu/a?b=1&c=2"}, Tramo{Texto: "aqui", Letra: liso.Letra, Pagina: 1}), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\*\bkmkstart pagina1}{\*\bkmkend pagina1}{\plain\f0\fs20 Lo que mas sale en este documento }{\field{\*\fldinst{HYPERLINK "https://sytue.eu/a?b=1&c=2"}}{\fldrslt{{\plain\f0\fs20 web}}}}{\field{\*\fldinst{HYPERLINK \\l "pagina1"}}{\fldrslt{{\plain\f0\fs20 aqui}}}}\par`},
	})
}

func TestRTFLasListas(t *testing.T) {
	lista := func(signos ...string) Documento {
		ps := make([]Pieza, len(signos))
		for i, s := range signos {
			nivel := len(s) - len(strings.TrimLeft(s, " "))
			s = s[nivel:]
			ps[i] = cambiada(linea(70+20*float64(nivel), 300, 60+14*float64(i), "Dice"), func(p *Pieza) { p.Clase, p.Nivel, p.Signo, p.Primera = Elemento, nivel, s, -14 })
		}
		return hojaDe(ps...)
	}
	pasarCasosDeRTF(t, []casoDeRTF{{nombre: "de dos niveles", doc: lista("1.", " (b)", " (c)", "2.", "•"), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1400\margrsxn1400\margtsxn1040\margbsxn760\headery720\footery720
{\listtext\pard\plain\f0\fs20 1.\tab}\pard\widctlpar\plain\s7\ls1\ilvl0\ql\fi-280\li680\ri0\lin680\rin0\f0\fs20 {\plain\f0\fs20 Dice}\par
{\listtext\pard\plain\f0\fs20 (b)\tab}\pard\widctlpar\plain\s7\ls2\ilvl1\ql\fi-280\li1080\ri0\lin1080\rin0\sb46\f0\fs20 {\plain\f0\fs20 Dice}\par
{\listtext\pard\plain\f0\fs20 (c)\tab}\pard\widctlpar\plain\s7\ls2\ilvl1\ql\fi-280\li1080\ri0\lin1080\rin0\sb46\f0\fs20 {\plain\f0\fs20 Dice}\par
{\listtext\pard\plain\f0\fs20 2.\tab}\pard\widctlpar\plain\s7\ls1\ilvl0\ql\fi-280\li680\ri0\lin680\rin0\sb46\f0\fs20 {\plain\f0\fs20 Dice}\par
{\listtext\pard\plain\f0\fs20 \u8226?\tab}\pard\widctlpar\plain\s7\ls3\ilvl0\ql\fi-280\li680\ri0\lin680\rin0\sb46\f0\fs20 {\plain\f0\fs20 Dice}\par`}})
	s := enRTF(t, lista("1.", " (b)", " (c)", "2.", "•", "IV."), Opciones{})
	quiero := `{\*\listtable{\list\listtemplateid1\listhybrid{\listlevel\levelnfc0\leveljc0\levelfollow0\levelstartat1{\leveltext\'02\'00.;}{\levelnumbers\'01;}\fi-360\li720}--------{\listname ;}\listid1}{\list\listtemplateid2\listhybrid-{\listlevel\levelnfc4\leveljc0\levelfollow0\levelstartat2{\leveltext\'03(\'01);}{\levelnumbers\'02;}\fi-360\li1440}-------{\listname ;}\listid2}{\list\listtemplateid3\listhybrid{\listlevel\levelnfc23\leveljc0\levelfollow0\levelstartat1{\leveltext\'01\u8226?;}{\levelnumbers;}\fi-360\li720}--------{\listname ;}\listid3}{\list\listtemplateid4\listhybrid{\listlevel\levelnfc1\leveljc0\levelfollow0\levelstartat4{\leveltext\'02\'00.;}{\levelnumbers\'01;}\fi-360\li720}--------{\listname ;}\listid4}}
{\*\listoverridetable{\listoverride\listid1\listoverridecount0\ls1}{\listoverride\listid2\listoverridecount0\ls2}{\listoverride\listid3\listoverridecount0\ls3}{\listoverride\listid4\listoverridecount0\ls4}}
`
	desde, hasta := strings.Index(s, `{\*\listtable`), strings.Index(s, `{\info`)
	if hay := strings.ReplaceAll(s[desde:hasta], `{\listlevel\levelnfc255\leveljc0\levelfollow0\levelstartat1{\leveltext\'00;}{\levelnumbers;}}`, "-"); hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
	for _, c := range []struct {
		signos []string
		hay    string
	}{
		{[]string{"iv)", "v)", "vi)"}, "iv) v) vi)"},
		{[]string{"IX.", "X.", "XI."}, "IX. X. XI."},
		{[]string{"A.", "B.", "C."}, "A. B. C."},
		{[]string{"y)", "z)"}, "y) z)"},
		{[]string{"7", "8"}, "7 8"},
		{[]string{"–", "–"}, `\u8211? \u8211?`},
	} {
		var hay []string
		for _, m := range regexp.MustCompile(`\{\\listtext\\pard\\plain\\f\d+\\fs\d+ (.*?)\\tab\}`).FindAllStringSubmatch(enRTF(t, lista(c.signos...), Opciones{}), -1) {
			hay = append(hay, m[1])
		}
		if s := strings.Join(hay, " "); s != c.hay {
			t.Errorf("%v se lee %q, y no %q", c.signos, s, c.hay)
		}
	}
}

func TestRTFLasTablas(t *testing.T) {
	raya := Borde{Grosor: 0.5, Color: "ff0000"}
	celda := func(columna int, x0, x1, y float64, s string, f func(c *Celda)) Celda {
		c := Celda{Columna: columna, Filas: 1, Columnas: 1, Caja: Caja{x0, y, x1, y + 20}, Piezas: []Pieza{cambiada(renglon(x0+5, x0+45, y+14, s), func(p *Pieza) { p.Columna = [2]float64{x0, x1} })}}
		if f != nil {
			f(&c)
		}
		return c
	}
	tabla := func(x0 float64, filas ...Fila) Pieza {
		return Pieza{Clase: Tabla, Caja: Caja{x0, 100, x0 + 300, 160}, Columna: [2]float64{50, 550}, Anchos: []float64{100, 120, 80}, Filas: filas}
	}
	prosa := parrafoDe(60, 2, prosaDeWord)
	dentro := Pieza{Clase: Tabla, Caja: Caja{155, 122, 255, 138}, Columna: [2]float64{150, 270}, Anchos: []float64{50, 50}, Filas: []Fila{{Alto: 16, Celdas: []Celda{celda(0, 155, 205, 120, "a", nil), celda(1, 205, 255, 120, "b", nil)}}}}
	pasarCasosDeRTF(t, []casoDeRTF{
		{nombre: "con su cabecera, bordes y fondo", doc: hojaDe(prosa, tabla(50,
			Fila{Alto: 20, Titulo: true, Celdas: []Celda{celda(0, 50, 150, 100, "Que", func(c *Celda) {
				c.Bordes, c.Fondo, c.Vertical = [4]Borde{raya, {}, {Grosor: 2}, raya}, "eeeeee", Centro
			}), celda(1, 150, 270, 100, "Cuanto", func(c *Celda) { c.Vertical = Derecha }), celda(2, 270, 350, 100, "Cual", nil)}},
			Fila{Alto: 20, Celdas: []Celda{celda(0, 50, 150, 120, "Pan", nil), celda(1, 150, 270, 120, "2", nil), celda(2, 270, 350, 120, "A", nil)}})), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb500\sl-20\slmult0\f0\fs20 \par
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trrh400\trkeep\trhdr\clvertalc\clbrdrt\brdrs\brdrw10\brdrcf1\clbrdrl\brdrs\brdrw10\brdrcf1\clbrdrb\brdrs\brdrw40\brdrcf0\clcbpat2\clftsWidth3\clwWidth2000\cellx2000\clvertalb\clftsWidth3\clwWidth2400\cellx4400\clvertalt\clftsWidth3\clwWidth1600\cellx6000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Que}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Cuanto}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Cual}\cell
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trrh400\trkeep\trhdr\clvertalc\clbrdrt\brdrs\brdrw10\brdrcf1\clbrdrl\brdrs\brdrw10\brdrcf1\clbrdrb\brdrs\brdrw40\brdrcf0\clcbpat2\clftsWidth3\clwWidth2000\cellx2000\clvertalb\clftsWidth3\clwWidth2400\cellx4400\clvertalt\clftsWidth3\clwWidth1600\cellx6000\row
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trrh400\clvertalt\clftsWidth3\clwWidth2000\cellx2000\clvertalt\clftsWidth3\clwWidth2400\cellx4400\clvertalt\clftsWidth3\clwWidth1600\cellx6000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Pan}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 2}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 A}\cell\row`},
		{nombre: "combinada y centrada", doc: hojaDe(prosa, tabla(150, Fila{Alto: 20, Celdas: []Celda{celda(0, 150, 250, 100, "Alta", func(c *Celda) { c.Filas = 2 }), celda(1, 250, 450, 100, "Ancha", func(c *Celda) { c.Columnas = 2 })}},
			Fila{Alto: 20, Celdas: []Celda{celda(2, 370, 450, 120, "Sola", nil)}})), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb500\sl-20\slmult0\f0\fs20 \par
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trqc\trrh400\clvmgf\clvertalt\clftsWidth3\clwWidth2000\cellx2000\clvertalt\clftsWidth3\clwWidth4000\cellx6000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Alta}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Ancha}\cell\row
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trqc\trrh400\clvmrg\clvertalt\clftsWidth3\clwWidth2000\cellx2000\clvertalt\clftsWidth3\clwWidth2400\cellx4400\clvertalt\clftsWidth3\clwWidth1600\cellx6000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 \cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 \cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Sola}\cell\row`},
		{nombre: "una dentro de otra", doc: hojaDe(prosa, tabla(50, Fila{Alto: 20, Celdas: []Celda{celda(0, 50, 150, 100, "Fuera", nil), celda(1, 150, 270, 100, "Antes", func(c *Celda) { c.Piezas = append(c.Piezas, dentro) })}})), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb500\sl-20\slmult0\f0\fs20 \par
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth6000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\trrh400\clvertalt\clftsWidth3\clwWidth2000\cellx2000\clvertalt\clftsWidth3\clwWidth2400\cellx4400\clvertalt\clftsWidth3\clwWidth1600\cellx6000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Fuera}\cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Antes}\par
\pard\widctlpar\plain\s0\intbl\itap1\ql\sb100\sl-20\slmult0\f0\fs20 \par
\pard\widctlpar\plain\s0\intbl\itap2\ql\f0\fs20 {\plain\f0\fs20 a}\nestcell{\nonesttables\par}
\pard\widctlpar\plain\s0\intbl\itap2\ql\f0\fs20 {\plain\f0\fs20 b}\nestcell{\nonesttables\par}
{\*\nesttableprops\trowd\trgaph0\trleft0\trftsWidth3\trwWidth2000\trpaddl100\trpaddfl3\trpaddr100\trpaddfr3\trrh320\clvertalt\clftsWidth3\clwWidth1000\cellx1000\clvertalt\clftsWidth3\clwWidth1000\cellx2000\nestrow}{\nonesttables\par}
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 \cell
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 \cell\row`},
	})
}

func TestRTFLasSecciones(t *testing.T) {
	enColumna := func(x0, x1, y float64, renglones int, s string) Pieza {
		return cambiada(parrafoDe(y, renglones, s), func(p *Pieza) { p.Caja[0], p.Caja[2], p.Columna = x0, x1, [2]float64{x0, x1} })
	}
	de := func(papel Papel, y float64, s string) Pieza {
		return cambiada(linea(50, 150, y, s), func(p *Pieza) { p.Papel = papel })
	}
	con := func(h Hoja, ps ...Pieza) Hoja {
		h.Piezas = append(h.Piezas, ps...)
		return h
	}
	numeradas := Documento{Hojas: []Hoja{con(llena(5), de(Cabecera, 30, "Informe"), de(Pie, 775, "Pagina 5")), con(llena(6), de(Cabecera, 30, "Informe"), de(Pie, 775, "Pagina 6"))}}
	deLibro := Documento{Hojas: []Hoja{con(llena(1), de(Cabecera, 30, "Un libro")), con(llena(2), de(Cabecera, 30, "Capitulo")), con(llena(3), de(Cabecera, 30, "Un libro")), con(llena(4), de(Cabecera, 30, "Capitulo"))}}
	conPortada := Documento{Hojas: []Hoja{llena(1), con(llena(2), de(Cabecera, 30, "Informe")), con(llena(3), de(Cabecera, 30, "Informe"))}}
	indice := Documento{Hojas: []Hoja{
		{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{cambiada(linea(50, 550, 60, "Uno\t3"), func(p *Pieza) { p.Clase = Entrada })}},
		{Numero: 2, Ancho: 600, Alto: 800, Piezas: []Pieza{parrafoDe(60, 1, "Otra.")}},
	}}
	pasarCasosDeRTF(t, []casoDeRTF{
		{nombre: "apaisada", doc: Documento{Hojas: []Hoja{llena(1), {Numero: 2, Ancho: 800, Alto: 600, Piezas: []Pieza{parrafoDe(60, 3, "Ancha.")}}}}, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \sect
\sectd\sbkpage\pgwsxn16000\pghsxn12000\marglsxn1000\margrsxn5000\margtsxn1040\margbsxn760\headery720\footery720\lndscpsxn
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Ancha.}\par`},
		{nombre: "a dos columnas a medias", doc: hojaDe(parrafoDe(60, 2, "A lo ancho."), enColumna(50, 290, 100, 5, "La primera."), enColumna(310, 550, 100, 5, "La segunda."), parrafoDe(738, 2, "Abajo.")), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 A lo ancho.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \sect
\sectd\sbknone\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery720\footery720\cols2\colno1\colw4800\colsr400\colno2\colw4800
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 La primera.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 \column }{\plain\f0\fs20 La segunda.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \sect
\sectd\sbknone\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Abajo.}\par`},
		{nombre: "un indice en su pagina", doc: indice, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s8\ql\tqr\tldot\tx10000\f0\fs20 {\plain\f0\fs20 Uno\tab 3}\par
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \sect
\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Otra.}\par`},
		{nombre: "de derecha a izquierda", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, RTL: true, Piezas: []Pieza{cambiada(parrafoDe(60, 3, "שלום"), func(p *Pieza) { p.Alinear = Derecha })}}}}, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720\rtlsect
\pard\widctlpar\plain\s0\rtlpar\qr\sb0\sl240\slmult0\f0\fs20 {\plain\ltrch\af0\afs20\rtlch\f0\fs20 \u1513?\u1500?\u1493?\u1501?}\par`},
		{nombre: "numeradas", doc: numeradas, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery440\footery460\pgnstarts5\pgnrestart
{\header 
\pard\widctlpar\plain\s9\ql\f0\fs20 {\plain\f0\fs20 Informe}\par}
{\footer 
\pard\widctlpar\plain\s10\ql\f0\fs20 {\plain\f0\fs20 Pagina }{\field{\*\fldinst{ PAGE }}{\fldrslt{{\plain\f0\fs20 1}}}}\par}
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par`},
		{nombre: "de libro", doc: deLibro, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery440\footery720
{\headerr 
\pard\widctlpar\plain\s9\ql\f0\fs20 {\plain\f0\fs20 Un libro}\par}
{\footerr 
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par}
{\headerl 
\pard\widctlpar\plain\s9\ql\f0\fs20 {\plain\f0\fs20 Capitulo}\par}
{\footerl 
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par}
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par`},
		{nombre: "con portada", doc: conPortada, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn680\headery440\footery720\titlepg
{\header 
\pard\widctlpar\plain\s9\ql\f0\fs20 {\plain\f0\fs20 Informe}\par}
{\footer 
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par}
{\headerf 
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par}
{\footerf 
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par}
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par
\pard\widctlpar\plain\s0\ql\sb9600\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Esto llena la hoja.}\par`},
	})
	for _, c := range []struct {
		nombre string
		doc    Documento
		lleva  bool
	}{{"de libro", deLibro, true}, {"numeradas", numeradas, false}} {
		if s := enRTF(t, c.doc, Opciones{}); strings.Contains(s, `\facingp`) != c.lleva {
			t.Errorf("%s: distinguir las pares de las impares: %v", c.nombre, !c.lleva)
		}
	}
	apaisada := enRTF(t, Documento{Hojas: []Hoja{{Numero: 1, Ancho: 800, Alto: 600, Piezas: []Pieza{parrafoDe(60, 3, "Ancha.")}}}}, Opciones{})
	if !strings.Contains(apaisada, `\paperw16000\paperh12000\margl1000\margr5000\margt1040\margb760\landscape`+"\n") {
		t.Error("el documento apaisado no lo dice de primeras")
	}
}

func TestRTFComoLaHoja(t *testing.T) {
	foto := func(tipo, alt string) Pieza {
		return Pieza{Clase: Figura, Alt: alt, Caja: Caja{50, 10, 100, 40}, Imagen: &Imagen{Datos: []byte(tipo), Tipo: tipo, Ancho: 2, Alto: 2}}
	}
	girado := func(g float64) Pieza {
		return cambiada(renglon(50, 250, 60, fmt.Sprint("A ", g)), func(p *Pieza) { p.Giro = g })
	}
	caja := Pieza{Clase: Recuadro, Caja: Caja{50, 300, 200, 350}, Relleno: "112233", Borde: Borde{Grosor: 2, Color: "ff0000"}}
	tabla := Pieza{Clase: Tabla, Caja: Caja{60, 100, 160, 120}, Anchos: []float64{100}, Filas: []Fila{{Alto: 20, Celdas: []Celda{{Filas: 1, Columnas: 1, Caja: Caja{60, 100, 160, 120}, Piezas: []Pieza{renglon(65, 100, 114, "Celda")}}}}}}
	enHoja := Opciones{ComoLaHoja: true}
	pasarCasosDeRTF(t, []casoDeRTF{
		{nombre: "cada hoja en la suya", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{linea(50, 200, 60, "Una")}}, {Numero: 2, Ancho: 600, Alto: 800, Piezas: []Pieza{linea(50, 200, 60, "Dos")}}}}, op: enHoja, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn720\margrsxn720\margtsxn720\margbsxn720\headery0\footery0
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 {\plain\f0\fs20 {\shp{\*\shpinst\shpleft1000\shptop1013\shpright4090\shpbottom1247\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz1\shplid1025{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 202}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 0}}{\sp{\sn dyTextTop}{\sv 0}}{\sp{\sn dxTextRight}{\sv 0}}{\sp{\sn dyTextBottom}{\sv 0}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\sb0\sl-234\slmult0\f0\fs20 {\plain\f0\fs20 Una}\par}}}}\par\sect
\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn720\margrsxn720\margtsxn720\margbsxn720\headery0\footery0
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 {\plain\f0\fs20 {\shp{\*\shpinst\shpleft1000\shptop1013\shpright4090\shpbottom1247\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz2\shplid1026{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 202}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 0}}{\sp{\sn dyTextTop}{\sv 0}}{\sp{\sn dxTextRight}{\sv 0}}{\sp{\sn dyTextBottom}{\sv 0}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\sb0\sl-234\slmult0\f0\fs20 {\plain\f0\fs20 Dos}\par}}}}\par`},
		{nombre: "de lado", doc: hojaDe(girado(90), girado(180), girado(-90), girado(-60)), op: enHoja, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn720\margrsxn720\margtsxn720\margbsxn720\headery0\footery0
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 {\plain\f0\fs20 {\shp{\*\shpinst\shpleft1000\shptop1040\shpright5000\shpbottom1240\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz1\shplid1025{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 202}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 0}}{\sp{\sn dyTextTop}{\sv 0}}{\sp{\sn dxTextRight}{\sv 0}}{\sp{\sn dyTextBottom}{\sv 0}}{\sp{\sn txflTextFlow}{\sv 3}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\f0\fs20 {\plain\f0\fs20 A 90}\par}}}{\shp{\*\shpinst\shpleft1000\shptop-860\shpright5000\shpbottom3140\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz2\shplid1026{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn rotation}{\sv 11796480}}{\sp{\sn fRotateText}{\sv 1}}{\sp{\sn shapeType}{\sv 1}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 0}}{\sp{\sn dyTextTop}{\sv 1206500}}{\sp{\sn dxTextRight}{\sv 0}}{\sp{\sn dyTextBottom}{\sv 1206500}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\f0\fs20 {\plain\f0\fs20 A 180}\par}}}{\shp{\*\shpinst\shpleft1000\shptop1040\shpright5000\shpbottom1240\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz3\shplid1027{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 202}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 0}}{\sp{\sn dyTextTop}{\sv 0}}{\sp{\sn dxTextRight}{\sv 0}}{\sp{\sn dyTextBottom}{\sv 0}}{\sp{\sn txflTextFlow}{\sv 2}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\f0\fs20 {\plain\f0\fs20 A -90}\par}}}{\shp{\*\shpinst\shpleft-364\shptop-2224\shpright6364\shpbottom4504\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt1\shpz4\shplid1028{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn rotation}{\sv 19660800}}{\sp{\sn fRotateText}{\sv 1}}{\sp{\sn shapeType}{\sv 1}}{\sp{\sn fFilled}{\sv 0}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn dxTextLeft}{\sv 2129790}}{\sp{\sn dyTextTop}{\sv 0}}{\sp{\sn dxTextRight}{\sv 2129790}}{\sp{\sn dyTextBottom}{\sv 0}}{\sp{\sn WrapText}{\sv 2}}{\shptxt 
\pard\widctlpar\plain\s0\ql\f0\fs20 {\plain\f0\fs20 A -60}\par}}}}\par`},
		{nombre: "una tabla", doc: hojaDe(tabla), op: enHoja, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn720\margrsxn720\margtsxn720\margbsxn720\headery0\footery0
\trowd\trgaph0\trleft0\trftsWidth3\trwWidth2000\trpaddl100\trpaddfl3\trpaddr160\trpaddfr3\tphpg\tpvpg\tposx1200\tposy2000\trrh400\clvertalt\clftsWidth3\clwWidth2000\cellx2000
\pard\widctlpar\plain\s0\intbl\itap1\ql\f0\fs20 {\plain\f0\fs20 Celda}\cell\row
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs20 \par`},
		{nombre: "un recuadro y una imagen", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, Fondo: []Pieza{caja}, Piezas: []Pieza{foto("jpg", "Un {gato}")}}}}, op: enHoja, quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn720\margrsxn720\margtsxn720\margbsxn720\headery0\footery0
\pard\widctlpar\plain\s0\ql\sb0\sl-20\slmult0\f0\fs22 {\plain\f0\fs22 {\shp{\*\shpinst\shpleft1000\shptop6000\shpright4000\shpbottom7000\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt1\shpz1\shplid1025{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 1}}{\sp{\sn fFilled}{\sv 1}}{\sp{\sn fillColor}{\sv 3351057}}{\sp{\sn fLine}{\sv 1}}{\sp{\sn lineColor}{\sv 255}}{\sp{\sn lineWidth}{\sv 25400}}}}{\shp{\*\shpinst\shpleft1000\shptop200\shpright2000\shpbottom800\shpfhdr0\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt0\shpz2\shplid1026{\sp{\sn posrelh}{\sv 1}}{\sp{\sn posrelv}{\sv 1}}{\sp{\sn shapeType}{\sv 75}}{\sp{\sn pib}{\sv {\pict\picscalex100\picscaley100\picw1763\pich1058\picwgoal1000\pichgoal600\jpegblip
6a7067}}}{\sp{\sn fLine}{\sv 0}}{\sp{\sn wzDescription}{\sv Un \{gato\}}}}}}\par`},
		{nombre: "imagen en su renglon", doc: hojaDe(parrafoDe(60, 3, "Antes."), cambiada(foto("png", "Un {perro}"), func(p *Pieza) { p.Caja = Caja{50, 120, 550, 400}; p.Columna = [2]float64{50, 550} })), quiero: `\sectd\sbkpage\pgwsxn12000\pghsxn16000\marglsxn1000\margrsxn1000\margtsxn1040\margbsxn760\headery720\footery720
\pard\widctlpar\plain\s0\ql\sb0\sl240\slmult0\f0\fs20 {\plain\f0\fs20 Antes.}\par
\pard\widctlpar\plain\s0\qc\sb680\f0\fs20 {\plain\f0\fs20 {\pict{\*\picprop{\sp{\sn wzDescription}{\sv Un \{perro\}}}}\picscalex100\picscaley100\picw17638\pich9877\picwgoal10000\pichgoal5600\pngblip
706e67}}\par`},
	})
}

// LibreOffice pinta las imágenes encima del texto que va después y debajo de los recuadros, y amontona en
// una las hojas que empiezan por una tabla.
func TestRTFComoLaHojaEnLibreOffice(t *testing.T) {
	foto := Pieza{Clase: Figura, Caja: Caja{50, 40, 100, 70}, Imagen: &Imagen{Datos: []byte("png"), Tipo: "png", Ancho: 2, Alto: 2}}
	lejos := cambiada(foto, func(p *Pieza) { p.Caja = Caja{50, 400, 100, 430} })
	caja := Pieza{Clase: Recuadro, Caja: Caja{40, 30, 90, 45}, Relleno: "112233"}
	texto := linea(50, 200, 60, "Una")
	hoja := func(fondo []Pieza, ps ...Pieza) Hoja {
		return Hoja{Numero: 1, Ancho: 600, Alto: 800, Fondo: fondo, Piezas: ps}
	}
	for _, c := range []struct {
		dice, quiero string
		hoja         Hoja
	}{
		{"con texto encima, detrás; sin él, donde estaba", "100", hoja(nil, foto, lejos, texto)},
		{"con un recuadro debajo, donde estaba", "100", hoja([]Pieza{caja}, foto, texto)},
		{"con el recuadro en otro sitio, detrás", "1100", hoja([]Pieza{cambiada(caja, func(p *Pieza) { p.Caja = Caja{40, 420, 90, 440} })}, foto, lejos, texto)},
		{"con el texto a la derecha, donde estaba", "00", hoja(nil, cambiada(foto, func(p *Pieza) { p.Caja = Caja{10, 40, 50, 70} }), texto)},
		{"con el texto a la izquierda, donde estaba", "00", hoja(nil, cambiada(foto, func(p *Pieza) { p.Caja = Caja{210, 40, 260, 70} }), texto)},
		{"con el texto debajo, donde estaba", "00", hoja(nil, cambiada(foto, func(p *Pieza) { p.Caja = Caja{50, 10, 100, 40} }), texto)},
		{"dos fotos una sobre otra, las dos detrás", "110", hoja(nil, foto, foto, texto)},
		{"con el texto girado encima, detrás", "10", hoja(nil, foto, cambiada(texto, func(p *Pieza) { p.Giro = 90 }))},
	} {
		s := enRTF(t, Documento{Hojas: []Hoja{c.hoja}}, Opciones{ComoLaHoja: true})
		hay := ""
		for _, m := range regexp.MustCompile(`\\shpfblwtxt(\d)`).FindAllStringSubmatch(s, -1) {
			hay += m[1]
		}
		if hay != c.quiero {
			t.Errorf("%s: %s; quiero %s", c.dice, hay, c.quiero)
		}
	}
	d := Documento{Hojas: []Hoja{hoja(nil, texto), hoja(nil, foto, tablaDe(60, 300, []float64{100}, 0, "Celda"))}}
	const vacio = `\pagebb\par`
	if s := enRTF(t, d, Opciones{ComoLaHoja: true}); strings.Count(s, vacio) != 1 || !strings.Contains(s, vacio+"\n\\trowd") {
		t.Errorf("no hay un renglón, y solo uno, delante de la tabla: %s", s)
	}
	comoElDeWord(t, d, Opciones{ComoLaHoja: true})
	d.Hojas = d.Hojas[1:]
	if s := enRTF(t, d, Opciones{ComoLaHoja: true}); strings.Contains(s, vacio) {
		t.Errorf("la primera hoja empieza por un renglón vacío: %s", s)
	}
}

// Lo que en el DOCX va en la cabecera va también en la del RTF, y sus enlaces no se mezclan con los del
// documento.
func TestRTFLosDibujosDeLaCabecera(t *testing.T) {
	logo := Pieza{Clase: Figura, Papel: Cabecera, Caja: Caja{50, 10, 100, 40}, Imagen: &Imagen{Datos: []byte("logo"), Tipo: "png", Ancho: 2, Alto: 2}}
	h := llena(1, cambiada(parrafoDe(300, 1, "web"), func(p *Pieza) { p.Tramos[0].URL = "https://sytue.eu/" }))
	h.Fondo = []Pieza{logo}
	s := enRTF(t, Documento{Hojas: []Hoja{h}}, Opciones{})
	_, cabecera, _ := strings.Cut(s, `{\header `)
	cabecera, cuerpo, _ := strings.Cut(cabecera, "Esto llena")
	if !strings.Contains(cabecera, `\shpfhdr1\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt1`) || !strings.Contains(cabecera, hex.EncodeToString([]byte("logo"))) || strings.Contains(cabecera, "wzDescription") {
		t.Errorf("la cabecera es %s", cabecera)
	}
	if !strings.Contains(cuerpo, `HYPERLINK "https://sytue.eu/"`) || strings.Contains(cuerpo, `\shp`) {
		t.Errorf("el cuerpo es %s", cuerpo)
	}
}

// Un texto blanco solo se deja así donde también está lo que tiene detrás.
func TestRTFElTextoClaro(t *testing.T) {
	d := hojaDe(cambiada(parrafoDe(60, 1, "Claro"), func(p *Pieza) { p.Tramos[0].Letra.Color = "ffffff" }))
	for _, hoja := range []bool{false, true} {
		if hay := strings.Contains(enRTF(t, d, Opciones{ComoLaHoja: hoja}), `\red255\green255\blue255`); hay != hoja {
			t.Errorf("como la hoja %v: blanco %v", hoja, hay)
		}
	}
}

func TestRTFSinSignosDeControl(t *testing.T) {
	if hay := deRTF("a\x07b\nc"); hay != "abc" {
		t.Errorf("se lee %q", hay)
	}
}

// Un renglón suelto no se parte aunque la letra de quien lo abre sea más ancha; un párrafo sí.
func TestRTFLosCuadrosDeUnRenglon(t *testing.T) {
	for _, c := range []struct {
		pieza  Pieza
		quiero bool
	}{{linea(50, 200, 60, "Una"), true}, {parrafoDe(60, 3, "Unas cuantas"), false}} {
		if hay := strings.Contains(enRTF(t, hojaDe(c.pieza), Opciones{ComoLaHoja: true}), `{\sn WrapText}{\sv 2}`); hay != c.quiero {
			t.Errorf("%s: sin partir %v", c.pieza.Tramos[0].Texto, hay)
		}
	}
}

func TestRTFUnaImagenGrande(t *testing.T) {
	datos := []byte(strings.Repeat("0123456789", 20))
	d := hojaDe(parrafoDe(60, 3, "Antes."), Pieza{Clase: Figura, Caja: Caja{50, 120, 550, 400}, Columna: [2]float64{50, 550}, Imagen: &Imagen{Datos: datos, Tipo: "png", Ancho: 2, Alto: 2}})
	s := enRTF(t, d, Opciones{})
	_, s, _ = strings.Cut(s, `\pngblip`)
	s, _, _ = strings.Cut(s, "}")
	for _, r := range strings.Split(strings.TrimPrefix(s, "\n"), "\n") {
		if len(r) > 128 {
			t.Errorf("hay un renglón de %d", len(r))
		}
	}
	if hay, err := hex.DecodeString(strings.ReplaceAll(s, "\n", "")); err != nil || !slices.Equal(hay, datos) {
		t.Errorf("la imagen sale cambiada: %q, %v", hay, err)
	}
}

// Para LibreOffice: las filas de encabezado llevan \trkeep\trhdr repetido junto a \row
// (RTF 1.9.1), y los cuadros girados usan shapeType 1 (rectángulo) en lugar de 202 (TextFrame).
func TestRTFLibreOfficeCabeceraYCuadroGirado(t *testing.T) {
	celda := func(col int, x0, x1, y float64, texto string) Celda {
		return Celda{Columna: col, Filas: 1, Columnas: 1, Caja: Caja{x0, y, x1, y + 20}, Piezas: []Pieza{renglon(x0+5, x1-5, y+14, texto)}}
	}
	tbl := Pieza{
		Clase: Tabla, Caja: Caja{50, 100, 350, 140}, Columna: [2]float64{50, 550}, Anchos: []float64{150, 150},
		Filas: []Fila{
			{Alto: 20, Titulo: true, Celdas: []Celda{celda(0, 50, 200, 100, "Col A"), celda(1, 200, 350, 100, "Col B")}},
			{Alto: 20, Celdas: []Celda{celda(0, 50, 200, 120, "Uno"), celda(1, 200, 350, 120, "Dos")}},
		},
	}
	s := enRTF(t, hojaDe(parrafoDe(60, 2, prosaDeWord), tbl), Opciones{})
	if n := strings.Count(s, `\trkeep\trhdr`); n != 2 {
		t.Errorf("la fila de cabecera debe llevar \\trkeep\\trhdr al inicio y antes de \\row, hay %d", n)
	}
	if !strings.Contains(s, `\cellx6000\row`) {
		t.Error("falta la definición de fila repetida justo antes de \\row")
	}

	girado := cambiada(renglon(100, 220, 200, "Marca de agua"), func(p *Pieza) { p.Giro = -45; p.Caja = Caja{100, 150, 220, 270} })
	recto := linea(50, 200, 60, "Normal")
	h := enRTF(t, hojaDe(recto, girado), Opciones{ComoLaHoja: true})
	if !strings.Contains(h, `{\sn fRotateText}{\sv 1}}{\sp{\sn shapeType}{\sv 1}}`) {
		t.Errorf("el cuadro girado no usa shapeType 1 (rectángulo girable en LibreOffice):\n%s", h)
	}
	if !strings.Contains(h, `{\sn shapeType}{\sv 202}`) {
		t.Errorf("el cuadro sin giro debía conservar shapeType 202:\n%s", h)
	}
}
