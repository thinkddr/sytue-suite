// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Escrituras de derecha a izquierda: hebreo y árabe de LibreOffice (testdata/rtl), un
// productor que modela con HarfBuzz y escribe los glifos en orden visual.

func leerRTL(t *testing.T, nombre string) *PDFDoc {
	t.Helper()
	b, err := os.ReadFile("testdata/rtl/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func textosEditables(t *testing.T, doc *PDFDoc) []string {
	t.Helper()
	a, err := doc.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(a.Fragmentos))
	for _, f := range a.Fragmentos {
		out = append(out, f.Texto)
	}
	return out
}

// El cuadro de edición da el texto en orden de lectura: antes daba el visual
// («הפי םלוע םולש»), y quien lo editaba escribía sobre una frase al revés. La
// ligadura lam-alef sale «لا» y no «ال», también al buscar (TextoPlano), donde
// pdftotext se equivoca.
func TestEdicionDeDerechaAIzquierdaEnOrdenDeLectura(t *testing.T) {
	heb := textosEditables(t, leerRTL(t, "hebreo.pdf"))
	if len(heb) < 2 || heb[0] != "שלום עולם יפה" || heb[1] != "חוזה מספר " {
		t.Errorf("hebreo: %q", heb)
	}
	arabe := leerRTL(t, "arabe.pdf")
	ar := textosEditables(t, arabe)
	if len(ar) != 2 || ar[0] != "مرحبا بالعالم" || ar[1] != "العقد السري لا يعلم به أحد" {
		t.Errorf("árabe: %q", ar)
	}
	plano, err := arabe.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plano, "السري لا يعلم") {
		t.Errorf("texto plano %q: la lam-alef sale al revés", plano)
	}
}

// Lo escrito en orden de lectura se pinta en orden visual, también con letras que la
// fuente del documento no traía (Liberation Sans tiene el hebreo), y lo que no cambia
// vuelve tal cual. Lo comprueba nuestro lector y, si está, pdftotext.
func TestEditarHebreo(t *testing.T) {
	doc := leerRTL(t, "hebreo.pdf")
	antes, err := doc.TextoDePagina(0)
	if err != nil || len(antes) == 0 {
		t.Fatalf("fragmentos %+v, %v", antes, err)
	}
	for _, c := range []struct {
		que, nuevo string
		corto      bool
	}{
		{"sin cambiar", "שלום עולם יפה", false},
		// ב y ק no están en el subconjunto que incrustó LibreOffice.
		{"con letras sustituidas", "שלום חבר יקר", false},
		// Un texto más corto se arrima a la derecha, donde empieza a leerse.
		{"más corto", "שלום", true},
		{"más corto y sustituido", "בק", true},
	} {
		t.Run(c.que, func(t *testing.T) {
			out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
			if err != nil {
				t.Fatal(err)
			}
			editado, err := LeerPDF(out)
			if err != nil {
				t.Fatal(err)
			}
			plano, err := editado.TextoPlano(0)
			if err != nil {
				t.Fatal(err)
			}
			if primera, _, _ := strings.Cut(plano, "\n"); primera != c.nuevo {
				t.Errorf("se lee %q, quería %q", primera, c.nuevo)
			}
			if despues, err := editado.TextoDePagina(0); c.corto && (err != nil || despues[0].X < antes[0].X+10) {
				t.Errorf("empieza en x=%.2f y el original en %.2f: quería el texto arrimado a la derecha (%v)", despues[0].X, antes[0].X, err)
			}
			if bin, err := exec.LookPath("pdftotext"); err == nil {
				ruta := filepath.Join(t.TempDir(), "editado.pdf")
				if err := os.WriteFile(ruta, out, 0o600); err != nil {
					t.Fatal(err)
				}
				ajeno, err := exec.Command(bin, ruta, "-").Output() //nolint:gosec // G204: pdftotext del entorno, ruta del test
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(ajeno), c.nuevo) {
					t.Errorf("pdftotext lee %q, quería %q", ajeno, c.nuevo)
				}
			}
		})
	}
}

// ordenLogico es su propia inversa, y cada letra viaja con sus marcas: un niqqud o
// una haraka que se quedara delante caería sobre otra letra.
func TestOrdenLogicoConMarcas(t *testing.T) {
	for _, logico := range []string{
		"שָׁלוֹם עוֹלָם",
		"بِسْمِ اللَّهِ",
		"חוזה (סודי) 42",
		"הסכם PDF חדש",
		"sin nada que invertir",
	} {
		visual := ordenLogico(logico)
		if vuelta := ordenLogico(visual); vuelta != logico {
			t.Errorf("%q → %q → %q", logico, visual, vuelta)
		}
		rs := []rune(visual)
		for i, r := range rs {
			if esMarca(r) && (i == 0 || !esMarca(rs[i-1]) && !unicode.IsLetter(rs[i-1])) {
				t.Errorf("%q en visual %q: la marca %U no va detrás de su letra", logico, visual, r)
			}
		}
	}
	// ש + punto de shin + qamats, ל, ו + holam, ם: en visual, ם primero y cada letra
	// con sus marcas detrás, en su orden.
	logico := "\u05E9\u05C1\u05B8\u05DC\u05D5\u05B9\u05DD"
	if got, quiero := ordenLogico(logico), "\u05DD\u05D5\u05B9\u05DC\u05E9\u05C1\u05B8"; got != quiero {
		t.Errorf("visual de %q = %+q, quería %+q", logico, got, quiero)
	}
}

// La tabla de formas es la de Unicode: cada carácter de presentación se descompone
// (NFKD) en su letra, y la lam-alef en lam y alef.
func TestFormasArabesSonLasDeUnicode(t *testing.T) {
	for letra, fs := range formasArabes {
		for forma, r := range fs {
			if r != 0 && norm.NFKD.String(string(r)) != norm.NFKD.String(string(letra)) {
				t.Errorf("%c en forma %s es %U, que no es esa letra", letra, nombreForma[forma], r)
			}
		}
	}
	for alef, fs := range lamAlef {
		for _, r := range fs {
			if norm.NFKD.String(string(r)) != norm.NFKD.String(string([]rune{letraLam, alef})) {
				t.Errorf("lam-alef %U no es lam con %c", r, alef)
			}
		}
	}
}

// La forma de cada letra depende de sus vecinas: se une a la anterior si esta se
// une por la izquierda, y a la siguiente si las dos se unen hacia ese lado.
func TestFormasDe(t *testing.T) {
	const ais, fin, ini, med, no = formaAislada, formaFinal, formaInicial, formaMedia, -1
	for _, c := range []struct {
		unidades []string
		quiero   []int
	}{
		// «سلام»: la lam-alef solo se une por la derecha, y la م queda suelta.
		{[]string{"س", "لا", "م"}, []int{ini, fin, ais}},
		// «دار»: ni la د ni la ا se unen a la siguiente.
		{[]string{"د", "ا", "ر"}, []int{ais, ais, ais}},
		// Las marcas no cortan la unión.
		{[]string{"ب", "\u0650", "س", "\u0652", "م", "\u0650"}, []int{ini, no, med, no, fin, no}},
		// El tatweel y el ZWJ unen; el ZWNJ y el espacio cortan.
		{[]string{"\u0640", "ب"}, []int{no, fin}},
		{[]string{"ب", "\u200d"}, []int{ini, no}},
		{[]string{"ب", "\u200c", "ب"}, []int{ais, no, ais}},
		{[]string{"ب", " ", "ب"}, []int{ais, no, ais}},
	} {
		if got := formasDe(c.unidades); !slices.Equal(got, c.quiero) {
			t.Errorf("%q: %v, quería %v", c.unidades, got, c.quiero)
		}
	}
}

// Editar árabe: cada letra con el glifo de la forma que le toca, aprendido de lo
// que la página ya pinta (LibreOffice escribe en /ToUnicode la letra, no la
// forma), y en orden visual. Se lee igual con nuestro lector y con pdftotext, y
// la página editada, vuelta a aprender, da los mismos glifos para cada forma que
// la original: ninguna letra quedó suelta donde iba unida, ni al revés. Se ajusta
// al hueco sin espaciado entre letras, que rompería las uniones.
func TestEditarArabe(t *testing.T) {
	doc := leerRTL(t, "arabe.pdf")
	original := formasDePagina(t, doc)
	for _, c := range []struct {
		que, linea0, linea1 string
		ajuste              string // lo que se escribe para caber
	}{
		{"cambiando el orden", "بالعالم مرحبا", "مرحبا بالعقد السري", "] TJ"},
		// Sin la lam-alef suelta, que pdftotext lee al revés («ال»).
		{"más largo", "مرحبا بالعالم العقد السري", "العقد السري يعلم به", " Tz"},
	} {
		t.Run(c.que, func(t *testing.T) {
			out, err := EditarTextoPDF(doc, []CambioDeTexto{
				{Pagina: 0, ID: 0, Nuevo: c.linea0}, {Pagina: 0, ID: 1, Nuevo: c.linea1},
			})
			if err != nil {
				t.Fatal(err)
			}
			editado, err := LeerPDF(out)
			if err != nil {
				t.Fatal(err)
			}
			if got := textosEditables(t, editado); !slices.Equal(got, []string{c.linea0, c.linea1}) {
				t.Errorf("se lee %q", got)
			}
			for k, codigos := range formasDePagina(t, editado) {
				if len(codigos) != 1 || original[k] == nil || original[k][0] != codigos[0] {
					t.Errorf("%s en forma %s: glifos %v, en el original %v", k.texto, nombreForma[k.forma], codigos, original[k])
				}
			}
			contenido := string(contenidoDeSalida(t, out))
			if strings.Contains(contenido, " Tc") || !strings.Contains(contenido, c.ajuste) {
				t.Errorf("el ajuste al hueco debía ser %q y sin Tc:\n%s", c.ajuste, contenido)
			}
			if bin, err := exec.LookPath("pdftotext"); err == nil {
				ruta := filepath.Join(t.TempDir(), "editado.pdf")
				if err := os.WriteFile(ruta, out, 0o600); err != nil {
					t.Fatal(err)
				}
				ajeno, err := exec.Command(bin, ruta, "-").Output() //nolint:gosec // G204: pdftotext del entorno, ruta del test
				if err != nil {
					t.Fatal(err)
				}
				// pdftotext envuelve cada línea en RLE…PDF (U+202B, U+202C).
				leido := strings.NewReplacer("\u202b", "", "\u202c", "").Replace(string(ajeno))
				if !strings.Contains(leido, c.linea0) || !strings.Contains(leido, c.linea1) {
					t.Errorf("pdftotext lee %q", leido)
				}
			}
		})
	}

	// Lo que no cambia se pinta igual, píxel a píxel.
	antes, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "مرحبا بالعالم"}})
	if err != nil {
		t.Fatal(err)
	}
	editado, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	despues, err := editado.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(antes.Pix, despues.Pix) {
		t.Error("reescribir el mismo texto árabe cambia cómo se pinta")
	}
}

// Una letra en una forma que la página no pinta, y que la fuente no da por su
// carácter de presentación, no se escribe en otra forma: se dice cuál falta.
func TestEditarArabeConFormaQueFalta(t *testing.T) {
	doc := leerRTL(t, "arabe.pdf")
	// La ك no está en el subconjunto; la ع sí, pero nunca al principio de palabra.
	for _, c := range []struct{ nuevo, letra string }{
		{"مرحبا بك", "«ك», en la forma final"},
		{"مرحبا يا عالم", "«ع», en la forma inicial"},
	} {
		_, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
		if !errors.Is(err, ErrLetraSinSustituto) || !strings.Contains(err.Error(), c.letra) {
			t.Errorf("%q: %v, quería %s", c.nuevo, err, c.letra)
		}
		if f := DescribeOperationError(err); f.Code != "pdf_letter_unavailable" {
			t.Errorf("%q: código %q", c.nuevo, f.Code)
		}
	}
}

// formasDePagina son los glifos que la página pinta para cada letra en cada forma.
func formasDePagina(t *testing.T, doc *PDFDoc) map[claveForma][]uint32 {
	t.Helper()
	p, err := doc.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := doc.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	recursos, _ := doc.resolver(p.dict["Resources"]).(pdfDict)
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}}
	out := map[claveForma][]uint32{}
	for _, porFuente := range l.aprenderFormas(contenido, recursos).votos {
		for k, codigos := range porFuente {
			for c := range codigos {
				out[k] = append(out[k], c)
			}
			slices.Sort(out[k])
		}
	}
	return out
}

// Un TJ que parte una palabra en varias cadenas, como el de pdf.js issue16880
// (persa, Vazirmatn): «سلام» acaba en `<0806>1<09>`, con su «س» inicial sola en
// la última cadena. Se aprende del TJ entero; cadena a cadena, esa «س» parecía
// aislada, y la línea no se podía reescribir por no tener la «س» inicial. Los
// códigos que se escriben son los de cada letra en su forma, y lo que no cambia se
// queda como estaba, con su kerning.
func TestEditarArabeConPalabraPartidaEnElTJ(t *testing.T) {
	tu := "begincmap 1 begincodespacerange <00> <FF> endcodespacerange 9 beginbfchar " +
		"<01> <0647> <02> <0644> <03> <06440627> <04> <0020> <05> <0633> <06> <06440627> " +
		"<07> <06A9> <08> <0645> <09> <0633> endbfchar endcmap"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Persa /FirstChar 1 /LastChar 9 ` +
		`/Widths [500 500 500 250 500 500 500 500 500] /ToUnicode 6 0 R >>`
	doc, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 375 695 Td [<0102030405060704>-1<0806>1<09>]TJ ET`, helvetica,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu)))
	if err != nil {
		t.Fatal(err)
	}
	if got := textosEditables(t, doc); !slices.Equal(got, []string{"سلام کلاس لاله"}) {
		t.Fatalf("se lee %q", got)
	}
	for _, c := range []struct{ nuevo, codigos string }{
		{"سلام کلاس لاله", "[<0102030405060704>-1<0806>1<09>]TJ"},
		{"لاله کلاس سلام", "<0806090405060704010203> Tj"},
	} {
		out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
		if err != nil {
			t.Fatalf("%q: %v", c.nuevo, err)
		}
		if contenido := string(contenidoDeSalida(t, out)); !strings.Contains(contenido, c.codigos) {
			t.Errorf("%q: quería %s en\n%s", c.nuevo, c.codigos, contenido)
		}
	}
}

// Una /ToUnicode con formas de presentación (FOP, PDFBox): el cuadro da letras, que
// es lo que se teclea. Y una palabra partida en dos operadores, «العربية» como
// «الع» y «ربية»: la «ع» del primero se une a la «ر» del segundo, y lo que se
// escriba en su lugar tiene que seguir unido, aunque en su fragmento sea la última.
func TestEditarArabeConFormasDePresentacionYBordes(t *testing.T) {
	tu := "begincmap 1 begincodespacerange <00> <FF> endcodespacerange 7 beginbfchar " +
		"<01> <FE8D> <02> <FEDF> <03> <FECC> <04> <FEAE> <05> <FE91> <06> <FEF4> <07> <FE94> endbfchar endcmap"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Arabe /FirstChar 1 /LastChar 7 ` +
		`/Widths [500 500 500 500 500 500 500] /ToUnicode 6 0 R >>`
	// En orden visual: «ربية» (ة ي ب ر) a la izquierda y «الع» (ع ل ا) a la derecha.
	doc, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 100 700 Td <07060504> Tj 48 0 Td <030201> Tj ET`, helvetica,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu)))
	if err != nil {
		t.Fatal(err)
	}
	if got := textosEditables(t, doc); !slices.Equal(got, []string{"ربية", "الع"}) {
		t.Fatalf("el cuadro da %q", got)
	}
	// «لع»: la «ل» inicial y la «ع» media, que sigue unida a la «ر» de al lado.
	out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 1, Nuevo: "لع"}})
	if err != nil {
		t.Fatal(err)
	}
	if contenido := string(contenidoDeSalida(t, out)); !strings.Contains(contenido, "<0302>") {
		t.Errorf("quería la «ع» media (03) y la «ل» inicial (02):\n%s", contenido)
	}
}

// Una ligadura opcional que la página pinta, como la lam con jah inicial de
// «الخطوط» («ﳋ», U+FCCB, en ArabicCIDTrueType de PDFBox): se vuelve a usar donde
// toca. Sin ella, la «ل» inicial y la «خ» media no están en la página.
func TestEditarArabeReusaLigaduras(t *testing.T) {
	tu := "begincmap 1 begincodespacerange <00> <FF> endcodespacerange 5 beginbfchar " +
		"<01> <FE8D> <02> <FCCB> <03> <FEC4> <04> <FEEE> <05> <FEC1> endbfchar endcmap"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Arabe /FirstChar 1 /LastChar 5 ` +
		`/Widths [500 500 500 500 500] /ToUnicode 6 0 R >>`
	doc, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 100 700 Td <0504030201> Tj ET`, helvetica,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu)))
	if err != nil {
		t.Fatal(err)
	}
	if got := textosEditables(t, doc); !slices.Equal(got, []string{"الخطوط"}) {
		t.Fatalf("el cuadro da %q", got)
	}
	out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "الخطو"}})
	if err != nil {
		t.Fatal(err)
	}
	if contenido := string(contenidoDeSalida(t, out)); !strings.Contains(contenido, "<04030201>") {
		t.Errorf("quería و final, ط media, la ligadura y ا:\n%s", contenido)
	}
}
