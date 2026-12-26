// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// analizarTextos son los textos de los fragmentos editables de la página 0.
func analizarTextos(t *testing.T, d *PDFDoc) ([]FragmentoEditable, []string) {
	t.Helper()
	a, err := d.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	textos := make([]string, len(a.Fragmentos))
	for i, f := range a.Fragmentos {
		textos[i] = f.Texto
	}
	return a.Fragmentos, textos
}

// Una línea escrita palabra a palabra, con un Td entre ellas, se edita entera:
// era un fragmento por palabra, y cambiar una frase obligaba a ir de una en una
// (pdfeditlineas.go). En Helvetica a 10 pt, «Broad» mide 26,68 y «Agency»
// 33,35: los Td dejan 3 pt, 0,3 em, entre palabras.
func TestEditarLineaEscritaATrozos(t *testing.T) {
	const linea = `BT /F1 10 Tf 72 700 Td (Broad) Tj 29.68 0 Td (Agency) Tj 36.35 0 Td (Announcement) Tj ` +
		`-66.03 -14 Td (Siguiente) Tj ET`
	d, err := LeerPDF(pdfConContenido(t, linea, helvetica, objHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	frags, textos := analizarTextos(t, d)
	if strings.Join(textos, "|") != "Broad Agency Announcement|Siguiente" {
		t.Fatalf("fragmentos = %q, quería la línea entera y la siguiente", textos)
	}
	if got := frags[0].AnchoDisponible; math.Abs(got-133.29) > 0.01 {
		t.Errorf("anchura de la línea = %.3f, quería 133,29: de «Broad» al final de «Announcement»", got)
	}

	for _, nuevo := range []string{"Broad Agency Notice", "Agency", "Broad Agency Announcement now"} {
		t.Run(nuevo, func(t *testing.T) {
			salida, _, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: frags[0].ID, Nuevo: nuevo}})
			if err != nil {
				t.Fatal(err)
			}
			leidos := fragmentosDeSalida(t, salida)
			var linea []string
			for _, f := range leidos {
				if f.Texto == "Siguiente" {
					// Lo de la línea de abajo no se mueve.
					if math.Abs(f.X-72) > 0.01 || math.Abs(f.Y-686) > 0.01 {
						t.Errorf("«Siguiente» en (%.2f, %.2f), quería (72, 686)", f.X, f.Y)
					}
					continue
				}
				linea = append(linea, f.Texto)
			}
			// Ni rastro de lo viejo: las palabras de los demás operadores se
			// vacían, no se quedan debajo de lo nuevo.
			if got := strings.Join(linea, ""); got != nuevo {
				t.Errorf("la línea se lee %q, quería %q", got, nuevo)
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			// Sigue siendo un fragmento, con huecos que se ven como espacios.
			if _, textos := analizarTextos(t, d2); textos[0] != nuevo {
				t.Errorf("fragmentos al releer = %q, quería %q primero", textos, nuevo)
			}
			if !strings.Contains(nuevo, " ") {
				return
			}
			// Al alargar, los huecos se aprietan hasta 0,2 em y no más
			// (repartoDeHuecos), como en una línea de LaTeX.
			for _, h := range huecosQueSeVen(t, d2, 10) {
				if h < 0.19 {
					t.Errorf("hueco entre palabras de %.3f em, quería al menos 0,2", h)
				}
			}
		})
	}
}

// Los trozos de una palabra partida por el kerning se juntan sin espacio.
func TestEditarPalabraPartidaPorElKerning(t *testing.T) {
	// «Ov» mide 12,78 y «er» 8,89: el primer Td se mete 0,3 pt, 0,03 em.
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 10 Tf 72 700 Td (Ov) Tj 12.48 0 Td (er) Tj 8.89 0 Td (view) Tj ET`, helvetica, objHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	frags, textos := analizarTextos(t, d)
	if len(textos) != 1 || textos[0] != "Overview" || frags[0].huecoPalabra != 0 {
		t.Fatalf("fragmentos = %q (hueco %.1f), quería «Overview» sin huecos", textos, frags[0].huecoPalabra)
	}
	salida, _, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: frags[0].ID, Nuevo: "Overlook"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "Overlook" {
		t.Errorf("se lee %q, quería «Overlook»", got)
	}
}

// Lo que no es una línea de texto corrido sigue en sus fragmentos: cada uno
// se edita sin mover al de al lado.
func TestEditarNoJuntaLoQueNoEsUnaLinea(t *testing.T) {
	// Una letra hebrea en «A» y otra en «B», de 600 milésimas.
	const hebrea = `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 65 /LastChar 66 /Widths [600 600] ` +
		`/Encoding << /Differences [65 /afii57664 /afii57665] >> >>`
	for _, c := range []struct{ que, contenido, quiero, fuente string }{
		// «Rank» mide 23,34: el Td deja 6,66 pt, 0,67 em, como entre dos celdas.
		{"celdas de una tabla", `(Rank) Tj 30 0 Td (Name) Tj`, "Rank|Name", ""},
		{"otro color", `(Broad) Tj 29.68 0 Td 1 0 0 rg (Agency) Tj`, "Broad|Agency", ""},
		{"otro tamaño", `(Broad) Tj 29.68 0 Td /F1 12 Tf (Agency) Tj`, "Broad|Agency", ""},
		{"otra línea", `(Broad) Tj 29.68 -2 Td (Agency) Tj`, "Broad|Agency", ""},
		{"otra subida", `(Broad) Tj 29.68 0 Td 3 Ts (Agency) Tj`, "Broad|Agency", ""},
		{"otra CTM", `(Broad) Tj ET q 1 0 0 1 0.5 0 cm BT /F1 10 Tf 101.68 700 Td (Agency) Tj ET Q BT`, "Broad|Agency", ""},
		// La negrita simulada repinta la palabra 0,3 pt a la derecha.
		{"negrita simulada", `(Broad) Tj 0.3 0 Td (Broad) Tj`, "Broad|Broad", ""},
		{"otro contenido marcado", `/Span <</Lang (en)>> BDC (Broad) Tj EMC 29.68 0 Td (Agency) Tj`, "Broad|Agency", ""},
		// Lo que sigue sin Td empezaría donde empezaba «Agency» vaciado, y no
		// donde acababa: la línea no se junta.
		{"lo que sigue sin colocarse", `(Broad) Tj 29.68 0 Td (Agency) Tj 0 0 1 rg (X) Tj`, "Broad|Agency|X", ""},
		// De derecha a izquierda, la primera palabra que se pinta es la última
		// que se lee: pegadas en ese orden se leerían al revés.
		{"hebreo", `(AB) Tj 15 0 Td (BA) Tj`, "בא|אב", hebrea},
	} {
		t.Run(c.que, func(t *testing.T) {
			fuente := objHelvetica
			if c.fuente != "" {
				fuente = c.fuente
			}
			d, err := LeerPDF(pdfConContenido(t, `BT /F1 10 Tf 72 700 Td `+c.contenido+` ET`, helvetica, fuente))
			if err != nil {
				t.Fatal(err)
			}
			if _, textos := analizarTextos(t, d); strings.Join(textos, "|") != c.quiero {
				t.Errorf("fragmentos = %q, quería %q", textos, c.quiero)
			}
		})
	}
}

// `'` y `"` saltan de línea antes de pintar, así que lo que pintan empieza al
// principio de la línea siguiente. Se tomaba la posición de antes del salto:
// cada línea quedaba detrás de la anterior, a un par de puntos del final, y
// cambiar «path» por «Zeta» apretaba la línea entera con «-4.6 Tc» hasta que
// PDFium leía «htps» (multiline_inferred_links.pdf de pdf.js).
func TestEditarLineasDeComilla(t *testing.T) {
	const contenido = `BT /F1 12 Tf 14 TL 50 750 Td (Primera linea) Tj (Segunda linea) ' ` +
		`1 0.5 (path https://example.org/after) " ET`
	d, err := LeerPDF(pdfConContenido(t, contenido, helvetica, objHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	lineas := []struct {
		texto string
		y     float64
	}{{"Primera linea", 750}, {"Segunda linea", 736}, {"path https://example.org/after", 722}}
	enSuLinea := func(t *testing.T, frags []FragmentoEditable, textos []string, cambiada int, nuevo string) {
		t.Helper()
		if len(frags) != len(lineas) {
			t.Fatalf("fragmentos = %q, quería uno por línea", textos)
		}
		for i, l := range lineas {
			quiero := l.texto
			if i == cambiada {
				quiero = nuevo
			}
			if f := frags[i]; f.Texto != quiero || math.Abs(f.X-50) > 0.01 || math.Abs(f.Y-l.y) > 0.01 {
				t.Errorf("línea %d: %q en (%.2f, %.2f), quería %q en (50, %g)", i, f.Texto, f.X, f.Y, quiero, l.y)
			}
		}
	}
	frags, textos := analizarTextos(t, d)
	enSuLinea(t, frags, textos, -1, "")
	// «Segunda linea» mide 6393 milésimas: 76,716 pt a cuerpo 12.
	if got := frags[1].AnchoDisponible; math.Abs(got-76.716) > 0.01 {
		t.Errorf("anchura de «Segunda linea» = %.3f, quería 76,716", got)
	}

	tc := regexp.MustCompile(`(-?[\d.]+) Tc`)
	for _, c := range []struct {
		linea int
		nuevo string
	}{{1, "Segunda Zeta"}, {2, "Zeta https://example.org/after"}} {
		t.Run(c.nuevo, func(t *testing.T) {
			salida, _, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: frags[c.linea].ID, Nuevo: c.nuevo}})
			if err != nil {
				t.Fatal(err)
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			frags2, textos2 := analizarTextos(t, d2)
			enSuLinea(t, frags2, textos2, c.linea, c.nuevo)
			if antes, ahora := frags[c.linea].AnchoDisponible, frags2[c.linea].AnchoDisponible; math.Abs(antes-ahora) > 0.01 {
				t.Errorf("la línea ocupaba %.3f y ahora %.3f", antes, ahora)
			}
			// «Zeta» es 0,66 pt más ancha que «path»: repartido entre 30 letras,
			// el «0.5 Tc» de la línea baja a 0,478. Nada se monta.
			escrito := contenidoDeSalida(t, salida)
			for _, m := range tc.FindAllSubmatch(escrito, -1) {
				if v, _ := strconv.ParseFloat(string(m[1]), 64); v < 0 {
					t.Errorf("se aprieta con %s Tc:\n%s", m[1], escrito)
				}
			}
		})
	}
}
