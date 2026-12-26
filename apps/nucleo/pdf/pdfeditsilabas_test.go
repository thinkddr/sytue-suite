// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Escrituras de sílabas (pdfeditsilabas.go): devanagari y bengalí de LibreOffice
// (testdata/indico), que pinta cada sílaba de varios glifos en una marca con
// /ActualText y miente en la /ToUnicode.
package pdf

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
)

func leerIndico(t *testing.T) *PDFDoc {
	t.Helper()
	b, err := os.ReadFile("testdata/indico/indico.pdf")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// Cada sílaba va en su marca y con su `Tm`. El texto de la marca salía una vez
// y el resto de sus glifos no movía el final de la línea, así que la sílaba
// siguiente se veía lejos: «कि ता ब». pdftotext lee «किताब».
func TestTextoIndicoSinEspaciosEntreSilabas(t *testing.T) {
	const esperado = "किताब हिंदी समिति\nधर्म कार्य वर्षा क्षमा\nশিখি এসো কপিরাইট"
	if got := textoDePagina(t, leerIndico(t)); got != esperado {
		t.Errorf("se lee %q", got)
	}
}

// El cuadro de edición da cada sílaba con el texto de su marca: la /ToUnicode
// llamaba «कि» a la matra de «मि», y los glifos sin entrada salían como
// caracteres de control («कि\f»).
func TestEditarIndicoMuestraElTextoDeLaMarca(t *testing.T) {
	doc := leerIndico(t)
	a, err := doc.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	textos := make([]string, 0, len(a.Fragmentos))
	for _, f := range a.Fragmentos {
		textos = append(textos, f.Texto)
		if strings.IndexFunc(f.Texto, unicode.IsControl) >= 0 {
			t.Errorf("#%d %q lleva caracteres de control", f.ID, f.Texto)
		}
		if f.Texto == "हिं" && !slices.Equal(f.companeros, []int{4}) {
			t.Errorf("«हिं» se pinta con dos operadores (la anusvara va aparte): %v", f.companeros)
		}
	}
	for _, s := range []string{"कि", "ता", "हिं", "मि", "ति", "र्म", "र्षा", "শি", "খি"} {
		if !slices.Contains(textos, s) {
			t.Errorf("falta el fragmento %q en %q", s, textos)
		}
	}
}

func TestEditarIndicoReutilizaSilabas(t *testing.T) {
	doc := leerIndico(t)
	for _, c := range []struct {
		id              int
		nuevo, linea    string
		contiene, falta []string
	}{
		// La de «समिति»: la matra delante, con su desplazamiento, y la marca nueva;
		// es más estrecha que «कि», y lo que sobra queda detrás.
		{0, "मि", "मिताब हिंदी समिति", []string{"[<01> 33 <0c> -25] TJ", "/ActualText <FEFF092E093F>"}, nil},
		// Dos sílabas aprendidas seguidas.
		{0, "तामि", "तामिताब हिंदी समिति", []string{"<03> 25 <0401> 33 <0c>"}, nil},
		// «क्ष» es un glifo cuya /ToUnicode es la sílaba entera, fuera de marca.
		{0, "क्ष", "क्ष ताब हिंदी समिति", nil, nil},
		// «हिं» se pintaba con dos operadores: la anusvara se vacía.
		{3, "कि", "किताब किदी समिति", []string{"() Tj"}, []string{"<08>Tj"}},
	} {
		t.Run(c.nuevo, func(t *testing.T) {
			out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: c.id, Nuevo: c.nuevo}})
			if err != nil {
				t.Fatal(err)
			}
			editado, err := LeerPDF(out)
			if err != nil {
				t.Fatal(err)
			}
			if got, _, _ := strings.Cut(textoDePagina(t, editado), "\n"); got != c.linea {
				t.Errorf("se lee %q", got)
			}
			contenido := string(contenidoDeSalida(t, out))
			for _, s := range c.contiene {
				if !strings.Contains(contenido, s) {
					t.Errorf("falta %q en:\n%s", s, contenido)
				}
			}
			for _, s := range c.falta {
				if strings.Contains(contenido, s) {
					t.Errorf("sobra %q en:\n%s", s, contenido)
				}
			}
			if strings.Contains(contenido, " Tc") {
				t.Errorf("Tc separaría los signos de la sílaba:\n%s", contenido)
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
				if !strings.HasPrefix(string(ajeno), c.linea) {
					t.Errorf("pdftotext lee %q", ajeno)
				}
			}
		})
	}
}

// Lo que no se sabe dibujar se niega diciendo qué sílaba es, y lo que no
// cambia se pinta igual, píxel a píxel, aunque fueran dos operadores.
func TestEditarIndicoNiegaLoQueNoSabeDibujar(t *testing.T) {
	doc := leerIndico(t)
	_, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "त्र"}})
	if !errors.Is(err, ErrLetraSinSustituto) || !strings.Contains(fmt.Sprint(err), "«त्र»") {
		t.Errorf("«त्र» no está en la página y es una conjunta: %v", err)
	}
	antes, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := EditarTextoPDF(doc, []CambioDeTexto{{Pagina: 0, ID: 3, Nuevo: "हिं"}})
	if err != nil {
		t.Fatal(err)
	}
	igual, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	despues, err := igual.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(antes.Pix, despues.Pix) {
		t.Error("sin cambiar el texto, la página debía pintarse igual")
	}
}

// Con una /ToUnicode letra a letra y sin nada que aprender, lo que se pinta en
// orden se sigue escribiendo, y lo demás se niega: antes «कि» salía con la
// matra detrás de la consonante y «क्ष» con el virama a la vista.
func TestEditarIndicoLetraALetra(t *testing.T) {
	const cmap = "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"1 begincodespacerange <00> <FF> endcodespacerange\n" +
		"5 beginbfchar\n<01> <0915>\n<02> <093F>\n<03> <093E>\n<04> <094D>\n<05> <0937>\nendbfchar\n" +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /Prueba /FirstChar 1 /LastChar 5 ` +
		`/Widths [500 0 250 0 500] /ToUnicode 6 0 R >>`
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td <0103> Tj ET`, helvetica,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cmap), cmap)))
	if err != nil {
		t.Fatal(err)
	}
	if got := textosEditables(t, d); !slices.Equal(got, []string{"का"}) {
		t.Fatalf("cuadro %q", got)
	}
	for _, c := range []struct {
		nuevo string
		bien  bool
	}{
		{"क", true},
		{"काका", true},
		{"क्", true},
		{"कि", false},
		{"क्ष", false},
		{"का क्ष", false},
	} {
		_, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
		if c.bien && err != nil {
			t.Errorf("%q se pinta letra a letra: %v", c.nuevo, err)
		}
		if !c.bien && !errors.Is(err, ErrLetraSinSustituto) {
			t.Errorf("%q no se puede pintar letra a letra: %v", c.nuevo, err)
		}
	}
}

// Un glifo cuya /ToUnicode es una sílaba entera la dibuja él solo si el que
// sigue empieza otra; si el que sigue no tiene texto, es el resto de la misma
// (el primero es la matra de «कि» y el segundo la consonante), y reutilizar el
// primero solo pintaría la matra.
func TestEditarIndicoGlifoConLaSilabaEntera(t *testing.T) {
	const cmap = "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"1 begincodespacerange <00> <FF> endcodespacerange\n" +
		"2 beginbfchar\n<01> <0915093F>\n<03> <0915094D0937>\nendbfchar\n" +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /Prueba /FirstChar 1 /LastChar 3 ` +
		`/Widths [250 500 600] /ToUnicode 6 0 R >>`
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td <010203> Tj ET`, helvetica,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cmap), cmap)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "क्ष"}}); err != nil {
		t.Errorf("«क्ष» es un glifo, el último: %v", err)
	}
	if _, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "कि"}}); !errors.Is(err, ErrLetraSinSustituto) {
		t.Errorf("«कि» son dos glifos y solo uno lo dice: %v", err)
	}
}

func TestSilabas(t *testing.T) {
	partir := func(s string) []string {
		rs := []rune(s)
		inicios := iniciosDeSilaba(rs)
		var out []string
		for i := 0; i < len(rs); {
			j := i + 1
			for !inicios[j] {
				j++
			}
			out = append(out, string(rs[i:j]))
			i = j
		}
		return out
	}
	for s, esperado := range map[string][]string{
		"किताब":      {"कि", "ता", "ब"},
		"क्षमा":      {"क्ष", "मा"},
		"धर्म कार्य": {"ध", "र्म", " ", "का", "र्य"},
		"হিন্দি":     {"হি", "ন্দি"},
		"க்க":        {"க்", "க"}, // en tamil el pulli no junta…
		"க்ஷ":        {"க்ஷ"},     // …salvo en «க்ஷ»
		"क\u200dष":   {"क\u200dष"},
	} {
		if got := partir(s); !slices.Equal(got, esperado) {
			t.Errorf("%q: %q, no %q", s, got, esperado)
		}
	}
	for s, segura := range map[string]bool{
		"क": true, "का": true, "कं": true, "क्": true, "কা": true,
		"कि": false, "क्ष": false, "র্ম": false, "கெ": false, "ক\u200d": false,
		"ကာ": false, // birmano: sin tabla, toda sílaba de más de una letra se aprende
	} {
		if got := silabaSegura([]rune(s)); got != segura {
			t.Errorf("silabaSegura(%q) = %v", s, got)
		}
	}
}
