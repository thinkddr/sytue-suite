// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestElNumeroDeUnaLista(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ lista, quiere string }{
		{"•", "• • • • • • • •"},
		{"1.", "1. 2. 4. 9. 26. 27. 90. 1994."},
		{"(1)", "(1) (2) (4) (9) (26) (27) (90) (1994)"},
		{"a)", "a) b) d) i) z) aa) cl) bxr)"},
		{"A.", "A. B. D. I. Z. AA. CL. BXR."},
		{"i.", "i. ii. iv. ix. xxvi. xxvii. xc. mcmxciv."},
		{"I)", "I) II) IV) IX) XXVI) XXVII) XC) MCMXCIV)"},
	} {
		hay := make([]string, 0, 8)
		for _, k := range []int{1, 2, 4, 9, 26, 27, 90, 1994} {
			hay = append(hay, puntoDeLista(c.lista, k))
		}
		if s := strings.Join(hay, " "); s != c.quiere {
			t.Errorf("%s: %s, y no %s", c.lista, s, c.quiere)
		}
	}
}

// casosDeListas son también los de la web (listasDeTexto.test.ts).
func casosDeListas(t *testing.T) (casos struct {
	ComoEs []struct {
		Texto, Lista string
		Desde, Hasta int
	} `json:"como_es"`
	Poner []struct {
		Que, Texto, Lista, Queda string
		Desde, Hasta             int
	}
	Seguir []struct {
		Que, Texto, Queda string
		En, Cursor        int
	}
},
) {
	t.Helper()
	datos, err := os.ReadFile("testdata/listas.json")
	if err == nil {
		err = json.Unmarshal(datos, &casos)
	}
	if err != nil || len(casos.ComoEs) == 0 || len(casos.Poner) == 0 || len(casos.Seguir) == 0 {
		t.Fatal("sin casos: ", err)
	}
	return casos
}

func TestQueListaEs(t *testing.T) {
	t.Parallel()
	for _, c := range casosDeListas(t).ComoEs {
		if hay := ListaDelTexto(c.Texto, c.Desde, c.Hasta); hay != c.Lista {
			t.Errorf("%q: %q, y no %q", c.Texto, hay, c.Lista)
		}
	}
}

func TestHacerUnaLista(t *testing.T) {
	t.Parallel()
	for _, c := range casosDeListas(t).Poner {
		if hay, _, _ := PonerEnLista(c.Texto, c.Lista, c.Desde, c.Hasta); hay != c.Queda {
			t.Errorf("%s: %q, y no %q", c.Que, hay, c.Queda)
		}
	}
	for _, c := range []struct {
		texto, lista               string
		desde, hasta, queda, sigue int
	}{
		{"Uno\nDos\nTres", "•", 5, 5, 7, 7},
		{"Uno\nDos\nTres", "a)", 1, 12, 4, 21},
		{"a)\tUno\nb)\tDos", "no", 1, 9, 0, 4},
		{"9.\tUno\n1.\tDos", "(1)", 3, 13, 4, 15},
		{"•\tUno\n•\tDos", "1.", 9, 11, 10, 12},
		{"", "•", 0, 1, 2, 2},
	} {
		// Sin nada seleccionado, la lista es del párrafo del cursor.
		_, queda, sigue := PonerEnLista(c.texto, c.lista, c.desde, max(c.hasta, c.desde+1))
		if c.hasta == c.desde {
			sigue = queda
		}
		if queda != c.queda || sigue != c.sigue {
			t.Errorf("%q con %q: %d y %d, y no %d y %d", c.texto, c.lista, queda, sigue, c.queda, c.sigue)
		}
	}
	if hay, _, _ := PonerEnLista("•\tUno", "", 0, 0); hay != "•\tUno" {
		t.Errorf("sin decir cuál: %q", hay)
	}
}

func TestSeguirUnaLista(t *testing.T) {
	t.Parallel()
	for _, c := range casosDeListas(t).Seguir {
		hay, en, bien := SeguirLaLista(c.Texto, c.En)
		if !bien {
			if c.Queda != "" || hay != c.Texto || en != c.En {
				t.Errorf("%s: no sigue, y queda %q en %d", c.Que, hay, en)
			}
		} else if hay != c.Queda || en != c.Cursor {
			t.Errorf("%s: %q en %d, y no %q en %d", c.Que, hay, en, c.Queda, c.Cursor)
		}
	}
}

// dondeVa es cada renglón: el punto, si es de una lista, dónde empieza su texto y su línea base.
func dondeVa(t *testing.T, d *PDFDoc) string {
	t.Helper()
	rs := renglonesPintados(t, d, 0)
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		x, i := r.a, trasElTabulador(r.letras)
		for _, l := range r.letras[:i] {
			x += l.ancho + l.tras
		}
		out = append(out, fmt.Sprintf("%s%.4g,%.4g %s", strings.TrimSpace(textoDeLetras(r.letras[:i])), math.Round(x*10)/10, math.Round(r.b*10)/10, textoDeLetras(r.letras[i:])))
	}
	return strings.Join(out, " | ")
}

func TestPonerUnTextoEnUnaLista(t *testing.T) {
	t.Parallel()
	// Como las chinas: todas ocupan un cuerpo entero.
	ancha := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /FirstChar 32 /LastChar 126 /Widths [" + strings.Repeat("1000 ", 95) + "] >>"
	uno, otro := "Uno", "•\tUno\n•\tDos\n•\tDos y medio\nTres"
	parrafos := lineas("F1", 10, 50, 700, 12, "Uno", "Dos", "Tres")
	for _, c := range []struct {
		nombre, contenido string
		cambios           []CambioDeTextoPuesto
		lee, lista        string
		donde             string
	}{
		{"viñetas", parrafos, []CambioDeTextoPuesto{{Lista: "•"}}, "•\tUno\n•\tDos\n•\tTres", "•", "•70,700 Uno | •70,688 Dos | •70,676 Tres"},
		{"números", parrafos, []CambioDeTextoPuesto{{Lista: "1."}}, "1.\tUno\n2.\tDos\n3.\tTres", "1.", "1.70,700 Uno | 2.70,688 Dos | 3.70,676 Tres"},
		{"poner y quitar", parrafos, []CambioDeTextoPuesto{{Lista: "•"}, {Lista: "no"}}, "Uno\nDos\nTres", "", "50,700 Uno | 50,688 Dos | 50,676 Tres"},
		{"de una a otra", parrafos, []CambioDeTextoPuesto{{Lista: "•"}, {Lista: "(a)"}}, "(a)\tUno\n(b)\tDos\n(c)\tTres", "(a)", "(a)70,700 Uno | (b)70,688 Dos | (c)70,676 Tres"},
		{"solo uno", parrafos, []CambioDeTextoPuesto{{Lista: "•", Desde: 5, Hasta: 6}}, "Uno\n•\tDos\nTres", "", "50,700 Uno | •70,688 Dos | 50,676 Tres"},
		{"escribir otro", parrafos, []CambioDeTextoPuesto{{Lista: "•"}, {Texto: &otro}}, otro, "", "•70,700 Uno | •70,688 Dos | •70,676 Dos y medio | 50,664 Tres"},
		{"borrar el punto a mano", parrafos, []CambioDeTextoPuesto{{Lista: "•"}, {Texto: &uno}}, "Uno", "", "50,700 Uno"},
		{"la que ya lo era por el dibujo", "BT /F1 10 Tf 50 700 Td (\225) Tj 15 0 Td (Uno) Tj -15 -12 Td (\225) Tj 15 0 Td (Dos) Tj ET", []CambioDeTextoPuesto{{Lista: "1."}}, "1.\tUno\n2.\tDos", "1.", "1.65,700 Uno | 2.65,688 Dos"},
		{"y al quitarla", "BT /F1 10 Tf 50 700 Td (\225) Tj 15 0 Td (Uno) Tj -15 -12 Td (\225) Tj 15 0 Td (Dos) Tj ET", []CambioDeTextoPuesto{{Lista: "no"}}, "Uno\nDos", "", "50,700 Uno | 50,688 Dos"},
		{"en columna estrecha, sangra", lineas("F1", 10, 50, 700, 12, "Uno dos tres cuatro"), []CambioDeTextoPuesto{{Lista: "•", Ancho: 70}}, "•\tUno dos tres cuatro", "•", "•70,700 Uno dos | 70,688 tres cuatro"},
		{"y vuelve a ocuparla", lineas("F1", 10, 50, 700, 12, "Uno dos tres cuatro"), []CambioDeTextoPuesto{{Lista: "•", Ancho: 70}, {Lista: "no"}}, "Uno dos tres cuatro", "", "50,700 Uno dos tres | 50,688 cuatro"},
		{"de los que empiezan por un número", lineas("F1", 10, 50, 700, 12, "2nd"), []CambioDeTextoPuesto{{Lista: "1."}, {Texto: ptr("1.\t2nd\n2.\t13:00 - 13:25")}}, "1.\t2nd\n2.\t13:00 - 13:25", "1.", "1.70,700 2nd | 2.70,688 13:00 - 13:25"},
		{"con letras tan anchas que no hay hueco", lineas("F5", 10, 50, 700, 12, "Uno"), []CambioDeTextoPuesto{{Lista: "1."}, {Texto: ptr("1.\tUnos")}}, "1.\tUnos", "1.", "1.72.5,700 Unos"},
		{"un título con su número sigue como iba", lineas("F1", 10, 50, 700, 12, "1. Uno dos"), []CambioDeTextoPuesto{{Texto: ptr("1. Uno dos tres"), Ancho: 60}}, "1. Uno dos tres", "1.", "50,700 1. Uno dos | 61.1,688 tres"},
		{"y al quitarle el número, tampoco", lineas("F1", 10, 50, 700, 12, "1. Uno dos tres"), []CambioDeTextoPuesto{{Lista: "no", Ancho: 40}}, "Uno dos tres", "", "50,700 Uno dos | 50,688 tres"},
		{"de número suelto a viñeta", lineas("F1", 10, 50, 700, 12, "1. Uno dos tres"), []CambioDeTextoPuesto{{Lista: "•", Ancho: 60}}, "•\tUno dos tres", "•", "•61.1,700 Uno dos | 61.1,688 tres"},
		{"el que entraba en su primer renglón cuelga de su punto", "BT /F1 10 Tf 65 700 Td (Uno dos tres cuatro cinco) Tj -15 -12 Td (seis siete ocho nueve diez) Tj 0 -12 Td (once doce) Tj ET", []CambioDeTextoPuesto{{Lista: "•"}}, "•\tUno dos tres cuatro cinco seis siete ocho nueve diez once doce", "•", "•70,700 Uno dos tres cuatro | 70,688 cinco seis siete ocho | 70,676 nueve diez once doce"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "", ancha)
			for _, x := range c.cambios {
				d = cambiadoTexto(t, d, 0, x)
			}
			b := unTexto(t, d)
			if hay := dondeVa(t, d); b.Texto != c.lee || b.Lista != c.lista || hay != c.donde {
				t.Errorf("se lee %q, lista %q\ny no   %q, lista %q\nva   %s\ny no %s", b.Texto, b.Lista, c.lee, c.lista, hay, c.donde)
			}
		})
	}
}

// Quitar una lista conserva el ancho original de la columna en lugar de encogerla al último renglón.
func TestQuitarListaConservaAncho(t *testing.T) {
	t.Parallel()
	// Dos renglones de una columna ancha (200 pt), donde al pasar a lista las palabras cortas
	// acaban dejando el renglón más largo más estrecho que la columna original.
	contenido := lineas("F1", 10, 50, 700, 12, "Primera linea con bastante texto", "segunda linea mas corta")
	d := hojaDeTexto(t, contenido, "", "")
	antes := unTexto(t, d)
	anchoOriginal := antes.Rect[2] - antes.Rect[0]

	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Lista: "•"})
	conLista := unTexto(t, d)
	if conLista.Lista != "•" {
		t.Fatalf("esperaba lista con viñetas, queda %q", conLista.Lista)
	}
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Lista: "no"})
	trasQuitar := unTexto(t, d)
	if trasQuitar.Lista != "" {
		t.Fatalf("esperaba sin lista, queda %q", trasQuitar.Lista)
	}
	// Al añadir más texto después de quitar la lista, debe seguir aprovechando el ancho original.
	largo := "Primera linea con bastante texto seguida de palabras para comprobar el ancho"
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: &largo})
	despues := unTexto(t, d)
	anchoDespues := despues.Rect[2] - despues.Rect[0]
	if anchoDespues < anchoOriginal-15 {
		t.Errorf("la columna se encogió tras quitar la lista: antes=%.1f, después=%.1f (texto=%q, donde=%s)",
			anchoOriginal, anchoDespues, despues.Texto, dondeVa(t, d))
	}
}

// Poner una lista en la celda de una tabla no empuja el texto hacia la celda vecina ni los junta.
func TestListaEnCeldaDeTabla(t *testing.T) {
	t.Parallel()
	// Dos celdas lado a lado: izquierda en x=50..135 y derecha en x=145..260, con borde vertical en x=140.
	contenido := "0.5 w 45 680 m 45 715 l 140 680 m 140 715 l 265 680 m 265 715 l S " +
		"BT /F1 10 Tf 50 700 Td (Elemento uno dos) Tj ET " +
		"BT /F1 10 Tf 145 700 Td (Vecino derecho) Tj ET"
	d := hojaDeTexto(t, contenido, "", "")
	antes := bloquesDe(t, d)
	if len(antes) != 2 {
		t.Fatalf("esperaba 2 celdas, hay %d: %+v", len(antes), antes)
	}
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Lista: "•"})
	despues := bloquesDe(t, d)
	if len(despues) != 2 {
		t.Fatalf("la lista juntó las dos celdas: quedan %d bloques: %+v", len(despues), despues)
	}
	if despues[0].Rect[2] >= despues[1].Rect[0]-1 {
		t.Errorf("la celda izquierda invadió a la derecha: izq=%v der=%v", despues[0].Rect, despues[1].Rect)
	}
	if despues[0].Lista != "•" || despues[1].Texto != "Vecino derecho" {
		t.Errorf("celdas inesperadas: izq=(%q, lista=%q) der=%q", despues[0].Texto, despues[0].Lista, despues[1].Texto)
	}

	// También sin bordes dibujados, guiándose solo por el texto vecino de la columna contigua.
	sinBordes := "BT /F1 10 Tf 50 700 Td (Elemento uno dos) Tj ET " +
		"BT /F1 10 Tf 145 700 Td (Vecino derecho) Tj ET"
	d2 := hojaDeTexto(t, sinBordes, "", "")
	antes2 := bloquesDe(t, d2)
	if len(antes2) != 2 {
		t.Fatalf("sin bordes esperaba 2 celdas, hay %d", len(antes2))
	}
	d2 = cambiadoTexto(t, d2, 0, CambioDeTextoPuesto{Lista: "•"})
	despues2 := bloquesDe(t, d2)
	if len(despues2) != 2 {
		t.Fatalf("sin bordes la lista juntó las celdas: %+v", despues2)
	}
	if despues2[0].Rect[2] >= despues2[1].Rect[0]-1 {
		t.Errorf("sin bordes la celda izquierda invadió a la derecha: izq=%v der=%v", despues2[0].Rect, despues2[1].Rect)
	}
}
