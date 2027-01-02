// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// hecho es el documento con eso hecho a los bloques que tienen esos textos, en ese orden.
func hecho(t *testing.T, d *PDFDoc, hacer string, en []int, textos ...string) *PDFDoc {
	t.Helper()
	out, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: idsDeTextos(t, d, textos...), Hacer: hacer, En: en})
	if err != nil {
		t.Fatalf("%s %q: %v", hacer, textos, err)
	}
	return reabrir(t, out)
}

func idsDeTextos(t *testing.T, d *PDFDoc, textos ...string) []string {
	t.Helper()
	ts := bloquesDe(t, d)
	out := make([]string, len(textos))
	for i, s := range textos {
		k := slices.IndexFunc(ts, func(b TextoDePagina) bool { return b.Texto == s })
		if k < 0 {
			t.Fatalf("no está %q: %q", s, losTextos(ts))
		}
		out[i] = ts[k].ID
	}
	return out
}

func igualALaVista(t *testing.T, que string, a, b *PDFDoc) {
	t.Helper()
	var png [2][]byte
	for i, d := range []*PDFDoc{a, b} {
		salida, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: 2})
		if err != nil {
			t.Fatal(err)
		}
		png[i] = salida
	}
	if !bytes.Equal(png[0], png[1]) {
		t.Errorf("%s: la página se ve distinta", que)
	}
}

func conEstosTextos(t *testing.T, que string, d *PDFDoc, quiere ...string) {
	t.Helper()
	if hay := losTextos(bloquesDe(t, d)); !slices.Equal(hay, quiere) {
		t.Errorf("%s: hay %q, y quería %q", que, hay, quiere)
	}
}

// Al unir manda lo que dice quien edita, y al releerlo sigue así.
func TestUnirTextos(t *testing.T) {
	t.Parallel()
	const larga = "Este parrafo va escrito en dos trozos que no se"
	for _, c := range []struct {
		nombre, contenido string
		textos            []string // en el orden en que se eligen
		quiere            []string
		semueve           bool
	}{
		{
			nombre:    "uno debajo de otro, muy separados",
			contenido: lineas("F1", 12, 50, 700, 14, larga) + lineas("F1", 12, 50, 640, 14, "juntaban solos y ahora si"),
			textos:    []string{"juntaban solos y ahora si", larga},
			quiere:    []string{larga + " juntaban solos y ahora si"},
		},
		{
			nombre:    "con otra letra, y tras un punto",
			contenido: lineas("F1", 12, 50, 700, 14, larga+" juntan.") + lineas("F2", 18, 50, 670, 14, "Es otro") + lineas("F3", 12, 50, 500, 14, "Aparte"),
			textos:    []string{larga + " juntan.", "Es otro"},
			quiere:    []string{larga + " juntan.\nEs otro", "Aparte"},
		},
		{
			nombre:    "de lado a lado del mismo renglón",
			contenido: lineas("F1", 12, 50, 700, 14, "Nombre") + lineas("F1", 12, 300, 700, 14, "Ana") + lineas("F1", 12, 50, 600, 14, "Otro"),
			textos:    []string{"Ana", "Nombre"},
			quiere:    []string{"Nombre Ana", "Otro"},
		},
		{
			nombre:    "las dos celdas de un operador",
			contenido: "BT /F1 12 Tf 50 700 Td [(Uno) -5000 (Dos) -5000 (Tres)] TJ ET",
			textos:    []string{"Uno", "Tres"},
			quiere:    []string{"Uno Tres", "Dos"},
		},
		{
			nombre:    "dos columnas",
			contenido: lineas("F1", 12, 50, 700, 14, "Primera columna de este texto", "que sigue hasta") + lineas("F1", 12, 300, 700, 14, "la segunda, y aqui", "acaba"),
			textos:    []string{"la segunda, y aqui\nacaba", "Primera columna de este texto que sigue hasta"},
			quiere:    []string{"Primera columna de este texto que sigue hasta\nla segunda, y aqui\nacaba"},
			semueve:   true,
		},
		{
			nombre:    "con la palabra partida",
			contenido: lineas("F1", 12, 50, 700, 14, larga+" lee\\255") + lineas("F1", 12, 50, 640, 14, "ran nunca"),
			textos:    []string{larga + " lee\u00ad", "ran nunca"},
			quiere:    []string{larga + " leeran nunca"},
		},
		{
			nombre:    "con la palabra partida, en una columna estrecha",
			contenido: lineas("F1", 12, 50, 700, 14, "Una pala-") + lineas("F1", 12, 50, 640, 14, "bra sola"),
			textos:    []string{"Una pala-", "bra sola"},
			quiere:    []string{"Una palabra sola"},
		},
		{
			nombre:    "con el primero de una lista",
			contenido: lineas("F1", 12, 50, 700, 14, larga) + lineas("F1", 12, 50, 640, 14, "- juntan con lo que va delante, aunque quepa"),
			textos:    []string{larga, "- juntan con lo que va delante, aunque quepa"},
			quiere:    []string{larga + "\n- juntan con lo que va delante, aunque quepa"},
		},
		{
			nombre:    "dos en un renglón, y otro debajo",
			contenido: lineas("F1", 12, 50, 700, 14, "Nota:") + lineas("F1", 12, 120, 700, 14, larga) + lineas("F1", 12, 50, 640, 14, "juntaban"),
			textos:    []string{"Nota:", larga, "juntaban"},
			quiere:    []string{"Nota: " + larga + " juntaban"},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			unido := hecho(t, d, hacerUnir, nil, c.textos...)
			conEstosTextos(t, "unido", unido, c.quiere...)
			if !c.semueve {
				igualALaVista(t, "al unir", d, unido)
			}
			if i := slices.IndexFunc(c.quiere, func(s string) bool { return strings.Contains(s, "\n") || strings.Contains(s, " ") }); i == 0 {
				nuevo := strings.Replace(c.quiere[0], " ", " mas ", 1)
				out := cambiadoTexto(t, unido, 0, CambioDeTextoPuesto{Texto: &nuevo})
				conEstosTextos(t, "al cambiarlo", out, append([]string{nuevo}, c.quiere[1:]...)...)
			}
		})
	}
}

// Lo que se parte se queda donde estaba, y no se vuelve a juntar solo.
func TestPartirTextos(t *testing.T) {
	t.Parallel()
	const dos = "Un parrafo.\nOtro parrafo."
	dosParrafos := lineas("F1", 12, 50, 700, 14, "Un parrafo.", "Otro parrafo.")
	for _, c := range []struct {
		nombre, contenido, texto string
		en                       []int
		quiere                   []string
	}{
		{"por párrafos", dosParrafos + lineas("F1", 12, 50, 600, 14, "Lejos"), dos, nil, []string{"Un parrafo.", "Otro parrafo.", "Lejos"}},
		{
			"uno solo, por renglones", lineas("F1", 12, 50, 700, 14, parrafo1, parrafo2, parrafo3), parrafo, nil,
			[]string{parrafo1, parrafo2, parrafo3},
		},
		{
			"por párrafos, que no son renglones", lineas("F1", 12, 50, 700, 14, "Este ocupa dos renglones de los", "tres.", "Este, uno."), "Este ocupa dos renglones de los tres.\nEste, uno.", nil,
			[]string{"Este ocupa dos renglones de los tres.", "Este, uno."},
		},
		{"por donde se dice", dosParrafos, dos, []int{17, 3, 3}, []string{"Un", "parrafo.\nOtro", "parrafo."}},
		{"por donde empieza un renglón", dosParrafos, dos, []int{11, 12, 0, 500}, []string{"Un parrafo.", "Otro parrafo."}},
		{"en mitad de una palabra", dosParrafos, dos, []int{5}, []string{"Un pa", "rrafo.\nOtro parrafo."}},
		{"por dos sitios de un renglón, al revés", dosParrafos, dos, []int{5, 3}, []string{"Un", "pa", "rrafo.\nOtro parrafo."}},
		{
			"con una letra de dos caracteres", "BT /F1 12 Tf 50 700 Td (fin y ) Tj /Span << /ActualText (fi) >> BDC (f) Tj EMC (n) Tj ET", "fin y fin",
			[]int{7},
			[]string{"fin y fi", "n"},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			partido := hecho(t, d, hacerPartir, c.en, c.texto)
			conEstosTextos(t, "partido", partido, c.quiere...)
			igualALaVista(t, "al partir", d, partido)
			// Y se puede deshacer, también desde uno partido por la mitad de un renglón.
			junto := hecho(t, partido, hacerUnir, nil, c.quiere[:2]...)
			if quedan := losTextos(bloquesDe(t, junto)); len(quedan) != len(c.quiere)-1 || !strings.HasPrefix(c.texto, quedan[0]) {
				t.Errorf("al volver a unir quedan %q", quedan)
			} else {
				igualALaVista(t, "al volver a unir", d, junto)
			}
		})
	}
}

// Lo que se parte sigue de su color, aunque ya lo trajera puesto la página.
func TestPartirUnTextoDeColor(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "1 0 0 rg "+lineas("F1", 12, 50, 700, 14, "Un parrafo rojo")+"0 g "+lineas("F1", 12, 50, 600, 14, "Negro"), "", "")
	partido := hecho(t, d, hacerPartir, []int{5}, "Un parrafo rojo")
	conEstosTextos(t, "partido", partido, "Un pa", "rrafo rojo", "Negro")
	igualALaVista(t, "al partir el rojo", d, partido)
}

// El operador que además pone el espaciado lo deja puesto para lo que sigue.
func TestPartirUnTextoConSuEspaciado(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, `BT /F1 12 Tf 14 TL 50 714 Td 3 1 (Un parrafo) " (y otro) ' ET`, "", "")
	igualALaVista(t, "al partir", d, hecho(t, d, hacerPartir, []int{5}, "Un parrafo\ny otro"))
}

// En un renglón de dos trozos, el de la derecha va detrás aunque se pinte antes y más arriba, y al
// cambiar el texto sigue a su altura.
func TestUnRenglonDeDosAlturas(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, lineas("F2", 14, 200, 703, 14, "Ana Garcia")+lineas("F1", 12, 50, 700, 14, "Nombre:"), "", "")
	junto := hecho(t, d, hacerUnir, nil, "Nombre:", "Ana Garcia")
	if b := unTexto(t, junto); b.Texto != "Nombre: Ana Garcia" || b.Tamano != 14 {
		t.Errorf("queda %q, de %g", b.Texto, b.Tamano)
	}
	var alturas []string
	for _, r := range renglonesPintados(t, cambiadoTexto(t, junto, 0, CambioDeTextoPuesto{Texto: ptr("Nombre: Eva Garcia")}), 0) {
		for _, l := range r.letras {
			if l.texto == "N" || l.texto == "G" {
				alturas = append(alturas, fmt.Sprintf("%s %.0f", l.texto, r.b+l.base))
			}
		}
	}
	if !slices.Equal(alturas, []string{"N 700", "G 703"}) {
		t.Errorf("queda en %q", alturas)
	}
	// Su hueco, si se une uno que ya iba enlazado, se mide con la letra que tiene más texto.
	e := hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Nombre:")+lineas("F2", 24, 120, 700, 14, "Ana Garcia")+lineas("F1", 12, 50, 600, 14, "Debajo"), "", "")
	e = hecho(t, hecho(t, e, hacerEnlazar, nil, "Nombre:", "Debajo"), hacerUnir, nil, "Nombre:", "Ana Garcia")
	if hay := loApuntado(t, e); !strings.Contains(hay[0], "/Caja [0 8.") {
		t.Errorf("se apunta %q", hay)
	}
}

const (
	columna1 = "La primera columna del texto tiene tres renglones, y no acaba la frase en ella, porque"
	columna2 = "sigue en la segunda, que es algo mas ancha y no la acaba hasta que llega al final de ella, donde"
	columna3 = "la tercera, la de la derecha, la mas estrecha de las tres que hay en la hoja."
)

// enlazados es un documento con tres columnas enlazadas, la segunda más ancha y la tercera con
// otra letra, y un título que no lo está.
func enlazados(t *testing.T) *PDFDoc {
	t.Helper()
	d := hojaDeTexto(t, lineas("F1", 12, 40, 700, 14, "La primera columna del texto", "tiene tres renglones, y no", "acaba la frase en ella, porque")+
		lineas("F1", 12, 220, 650, 14, "sigue en la segunda, que es algo mas", "ancha y no la acaba hasta que llega", "al final de ella, donde")+
		lineas("F3", 12, 440, 700, 16, "la tercera, la de la derecha, la", "mas estrecha de las tres que hay", "en la hoja.")+
		lineas("F2", 20, 50, 750, 20, "El titulo"), "", "")
	e := hecho(t, d, hacerEnlazar, nil, columna1, columna2, columna3)
	igualALaVista(t, "al enlazar", d, e)
	return e
}

func cadenasDe(t *testing.T, d *PDFDoc) []string {
	t.Helper()
	ts := bloquesDe(t, d)
	var out []string
	for _, b := range ts {
		if b.Cadena == "" {
			continue
		}
		k := slices.IndexFunc(ts, func(q TextoDePagina) bool { return q.ID == b.Cadena })
		if k < 0 || ts[k].Lugar != 1 {
			t.Errorf("%q es de una cadena que no empieza en ninguno", b.Texto)
		}
		for len(out) < b.Lugar {
			out = append(out, "")
		}
		out[b.Lugar-1] = b.Texto
	}
	return out
}

// cambiadoEnCadena cambia el bloque que va en ese lugar.
func cambiadoEnCadena(t *testing.T, d *PDFDoc, lugar int, c CambioDeTextoPuesto) *PDFDoc {
	t.Helper()
	k := slices.IndexFunc(bloquesDe(t, d), func(b TextoDePagina) bool { return b.Lugar == lugar })
	if k < 0 {
		t.Fatalf("no hay %d enlazados: %q", lugar, losTextos(bloquesDe(t, d)))
	}
	return cambiadoTexto(t, d, k, c)
}

// enCorto es lo que se pinta en la página, sin el título: H es Helvetica de 12; T, Times, y en
// negro si no se dice.
func enCorto(t *testing.T, d *PDFDoc) string {
	t.Helper()
	hay := strings.Join(slices.DeleteFunc(loPintado(t, d, 0), func(s string) bool { return strings.HasSuffix(s, "El titulo") }), "\n")
	return strings.NewReplacer(" #000000", "", " Helvetica 12", " H", " Times-Roman 12", " T").Replace(hay)
}

// Lo que no cabe en un bloque enlazado sigue en el siguiente, con el ancho de ese y donde estaba
// cada renglón; al quitar texto, sube el de los de detrás.
func TestCambiarTextosEnlazados(t *testing.T) {
	t.Parallel()
	const (
		pinta1 = "40,700-195 H:La primera columna del texto\n40,686-175 H:tiene tres renglones, y no\n40,672-198 H:acaba la frase en ella, porque\n"
		pinta2 = "220,650-422 H:sigue en la segunda, que es algo mas\n220,636-412 H:ancha y no la acaba hasta que llega\n220,622-333 H:al final de ella, donde\n"
		pinta3 = "440,700-580 T:la tercera, la de la derecha, la\n440,684-593 T:mas estrecha de las tres que hay\n440,668-490 T:en la hoja."
	)
	base := enlazados(t).buf
	for _, c := range []struct {
		nombre string
		lugar  int
		cambio CambioDeTextoPuesto
		textos []string // los de la cadena
		pinta  string
	}{
		{
			"con más texto", 1,
			CambioDeTextoPuesto{Texto: ptr(strings.Replace(columna1, "tiene tres", "tiene unos cuantos", 1))},
			[]string{
				"La primera columna del texto tiene unos cuantos renglones, y no acaba la",
				"frase en ella, porque sigue en la segunda, que es algo mas ancha y no la acaba hasta que llega al final de",
				"ella, donde\n" + columna3,
			},
			"40,700-195 H:La primera columna del texto\n40,686-141 H:tiene unos cuantos\n40,672-171 H:renglones, y no acaba la\n" +
				"220,650-391 H:frase en ella, porque sigue en la\n220,636-406 H:segunda, que es algo mas ancha y\n220,622-421 H:no la acaba hasta que llega al final de\n" +
				"440,700-499 H:ella, donde\n440,684-580 T:la tercera, la de la derecha, la\n440,668-593 T:mas estrecha de las tres que hay\n440,652-490 T:en la hoja.",
		},
		{
			"con menos, el último se queda sin nada", 1,
			CambioDeTextoPuesto{Texto: ptr("La primera, porque")},
			[]string{"La primera, porque sigue en la segunda, que es algo mas ancha y no la acaba hasta", "que llega al final de ella, donde\n" + columna3},
			"40,700-190 H:La primera, porque sigue en\n40,686-193 H:la segunda, que es algo mas\n40,672-180 H:ancha y no la acaba hasta\n" +
				"220,650-385 H:que llega al final de ella, donde\n220,636-382 T:la tercera, la de la derecha, la mas\n220,622-404 T:estrecha de las tres que hay en la hoja.",
		},
		{
			"con otro párrafo", 2,
			CambioDeTextoPuesto{Texto: ptr("sigue.\nOtro parrafo hasta")},
			[]string{columna1, "sigue.\nOtro parrafo hasta\nla tercera, la de la derecha, la mas", "estrecha de las tres que hay en la hoja."},
			pinta1 + "220,650-252 H:sigue.\n220,636-317 H:Otro parrafo hasta\n220,622-382 T:la tercera, la de la derecha, la mas\n" +
				"440,700-585 T:estrecha de las tres que hay en\n440,684-475 T:la hoja.",
		},
		{
			"el de en medio, sin nada", 2,
			CambioDeTextoPuesto{Texto: ptr(" ")},
			[]string{columna1, columna3},
			pinta1 + "220,650-382 T:la tercera, la de la derecha, la mas\n220,636-404 T:estrecha de las tres que hay en la hoja.",
		},
		{
			"el último, sin nada", 3, CambioDeTextoPuesto{Texto: ptr("")}, []string{columna1, columna2}, pinta1 + strings.TrimSpace(pinta2),
		},
		{
			"con la letra más grande", 1,
			CambioDeTextoPuesto{Tamano: 18},
			[]string{"La primera columna del texto", "tiene tres renglones, y no acaba la frase en ella,", "porque " + columna2 + "\n" + columna3},
			"40,700-126 Helvetica 18:La primera\n40,679-181 Helvetica 18:columna del texto\n" +
				"220,650-422 Helvetica 18:tiene tres renglones, y no\n220,629-396 Helvetica 18:acaba la frase en ella,\n" +
				"440,700-557 Helvetica 18:porque  H:sigue en la\n440,684-581 H:segunda, que es algo mas\n440,668-580 H:ancha y no la acaba hasta\n" +
				"440,652-569 H:que llega al final de ella,\n440,636-473 H:donde\n" +
				"440,620-580 T:la tercera, la de la derecha, la\n440,604-593 T:mas estrecha de las tres que hay\n440,588-490 T:en la hoja.",
		},
		{
			"parte en negrita", 2,
			CambioDeTextoPuesto{Negrita: ptr(true), Desde: 9, Hasta: 20},
			[]string{columna1, columna2, columna3},
			pinta1 + "220,650-400 H:sigue en  Helvetica-Bold 12:la segunda,  H:que es algo\n220,636-409 H:mas ancha y no la acaba hasta que\n220,622-362 H:llega al final de ella, donde\n" + pinta3,
		},
		{
			"más estrecho", 2,
			CambioDeTextoPuesto{Ancho: 120},
			[]string{columna1, "sigue en la segunda, que es algo mas ancha y no la acaba", "hasta que llega al final de ella, donde\n" + columna3},
			pinta1 + "220,650-331 H:sigue en la segunda,\n220,636-308 H:que es algo mas\n220,622-327 H:ancha y no la acaba\n" +
				"440,700-576 H:hasta que llega al final de\n440,684-499 H:ella, donde\n440,668-580 T:la tercera, la de la derecha, la\n440,652-593 T:mas estrecha de las tres que hay\n440,636-490 T:en la hoja.",
		},
		{
			"más ancho y en otro sitio", 1,
			CambioDeTextoPuesto{Ancho: 160, Mover: [2]float64{-10, 20}},
			[]string{columna1, columna2, columna3},
			"30,720-185 H:La primera columna del texto\n30,706-165 H:tiene tres renglones, y no\n30,692-188 H:acaba la frase en ella, porque\n" + pinta2 + pinta3,
		},
		{
			"alineado de otra manera", 2,
			CambioDeTextoPuesto{Alinear: alinearDerecha},
			[]string{columna1, columna2, columna3},
			pinta1 + "220,650-422 H:sigue en la segunda, que es algo mas\n230,636-422 H:ancha y no la acaba hasta que llega\n309,622-422 H:al final de ella, donde\n" + pinta3,
		},
		{
			"de otro color", 2,
			CambioDeTextoPuesto{Color: "#ff0000"},
			[]string{columna1, columna2, columna3},
			pinta1 + strings.ReplaceAll(pinta2, " H:", " H #ff0000:") + pinta3,
		},
		{
			"movido", 2,
			CambioDeTextoPuesto{Mover: [2]float64{10, -10}},
			[]string{columna1, columna2, columna3},
			pinta1 + "230,640-432 H:sigue en la segunda, que es algo mas\n230,626-422 H:ancha y no la acaba hasta que llega\n230,612-343 H:al final de ella, donde\n" + pinta3,
		},
		{"quitado", 2, CambioDeTextoPuesto{Quitar: true}, []string{columna1, columna3}, pinta1 + pinta3},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			e := cambiadoEnCadena(t, reabrir(t, base), c.lugar, c.cambio)
			if hay := cadenasDe(t, e); !slices.Equal(hay, c.textos) {
				t.Errorf("la cadena es %q", hay)
			}
			if hay := enCorto(t, e); hay != c.pinta {
				t.Errorf("se pinta\n%s\ny quería\n%s", hay, c.pinta)
			}
		})
	}
}

// Elegidos dos de una cadena y uno suelto, cada uno cambia una vez.
func TestCambiarVariosConEnlazados(t *testing.T) {
	t.Parallel()
	d := enlazados(t)
	out, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: idsDeTextos(t, d, columna1, columna2, "El titulo"), Tamano: 10})
	if err != nil {
		t.Fatal(err)
	}
	e := reabrir(t, out)
	if hay := loPintado(t, e, 0); !slices.ContainsFunc(hay, func(s string) bool { return strings.HasSuffix(s, "Helvetica-Bold 10 #000000:El titulo") }) {
		t.Errorf("el suelto no cambia: %q", hay)
	}
	for _, r := range renglonesPintados(t, e, 0) {
		if len(r.repintados) > 0 {
			t.Errorf("se pinta dos veces %q", textoDeLetras(r.letras))
		}
	}
}

// Cada bloque se acuerda de su hueco, aunque con menos texto no se vea: lo ancho, lo alto y lo que
// hay entre dos renglones.
func TestLosHuecosDeUnaCadena(t *testing.T) {
	t.Parallel()
	d := cambiadoEnCadena(t, enlazados(t), 3, CambioDeTextoPuesto{Quitar: true})
	antes := enCorto(t, d)
	corto := cambiadoEnCadena(t, d, 2, CambioDeTextoPuesto{Texto: ptr("sigue")})
	if hay := enCorto(t, corto); !strings.HasSuffix(hay, "\n220,650-249 H:sigue") {
		t.Fatalf("con menos texto se pinta\n%s", hay)
	}
	if hay := enCorto(t, cambiadoEnCadena(t, corto, 2, CambioDeTextoPuesto{Texto: ptr(columna2)})); hay != antes {
		t.Errorf("con el de antes otra vez se pinta\n%s\ny quería\n%s", hay, antes)
	}
	// Y con otro detrás, se llena hasta donde llegaba y no más.
	largo := cambiadoEnCadena(t, hecho(t, corto, hacerEnlazar, nil, "sigue", "El titulo"), 2, CambioDeTextoPuesto{Texto: ptr(columna2 + " se va a otra parte")})
	if hay := enCorto(t, largo); !strings.HasSuffix(hay, "\n220,622-399 H:al final de ella, donde se va a otra\n50,750-77 H:parte") {
		t.Errorf("con más del que cabe se pinta\n%s", hay)
	}
}

// La palabra que se parte entre dos bloques enlazados es una: con otro texto delante, su guion
// se va, y se pone donde haga falta.
func TestLaPalabraPartidaEntreDosEnlazados(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Entre estos dos bloques se parte una pala-")+lineas("F1", 12, 320, 650, 14, "bra, que sigue siendo una."), "", "")
	d = hecho(t, d, hacerEnlazar, nil, "Entre estos dos bloques se parte una pala-", "bra, que sigue siendo una.")
	conEstosTextos(t, "enlazados", d, "Entre estos dos bloques se parte una pala-", "bra, que sigue siendo una.")
	for texto, quiere := range map[string][]string{
		"Entre estos dos bloques va una pala-":               {"Entre estos dos bloques va una palabra,", "que sigue siendo una."},
		"Entre estos dos bloques va una pala":                {"Entre estos dos bloques va una palabra,", "que sigue siendo una."},
		"Entre estos dos bloques que hay se parte una pala-": {"Entre estos dos bloques que hay se parte", "una palabra, que sigue siendo una."},
	} {
		if hay := cadenasDe(t, cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{Texto: &texto})); !slices.Equal(hay, quiere) {
			t.Errorf("con %q quedan %q", texto, hay)
		}
	}
	// Sin tocar ese renglón, sigue como estaba.
	azul := cambiadoEnCadena(t, d, 2, CambioDeTextoPuesto{Texto: ptr("bra, que es una.")})
	if hay := cadenasDe(t, azul); !slices.Equal(hay, []string{"Entre estos dos bloques se parte una pala-", "bra, que es una."}) {
		t.Errorf("al cambiar el segundo quedan %q", hay)
	}
	junto := hecho(t, d, hacerUnir, nil, "bra, que sigue siendo una.", "Entre estos dos bloques se parte una pala-")
	conEstosTextos(t, "unidos", junto, "Entre estos dos bloques se parte una palabra, que sigue siendo una.")
}

// Soltar deja cada texto donde está, y ya no se lleva a los demás.
func TestSoltarTextosEnlazados(t *testing.T) {
	t.Parallel()
	d := enlazados(t)
	for _, c := range []struct {
		sueltos, quedan []string
	}{
		{[]string{columna2}, []string{columna1, columna3}},
		{[]string{columna3, columna1}, nil},
		{[]string{columna1, "El titulo"}, []string{columna2, columna3}},
	} {
		e := hecho(t, d, hacerSoltar, nil, c.sueltos...)
		igualALaVista(t, "al soltar", d, e)
		if hay := cadenasDe(t, e); !slices.Equal(hay, c.quedan) {
			t.Errorf("sin %q, la cadena es %q", c.sueltos, hay)
		}
		conEstosTextos(t, "al soltar", e, columna1, columna2, columna3, "El titulo")
		mas := cambiadoTexto(t, e, 1, CambioDeTextoPuesto{Texto: ptr(columna2 + " no llega nunca")})
		if slices.Contains(c.sueltos, columna2) || len(c.quedan) == 0 {
			conEstosTextos(t, "al cambiar el que se ha soltado", mas, columna1, columna2+" no llega nunca", columna3, "El titulo")
		}
	}
}

// Los trozos de uno enlazado siguen en la cadena, y otro bloque se le puede añadir detrás.
func TestPartirYAlargarUnaCadena(t *testing.T) {
	t.Parallel()
	d := enlazados(t)
	e := hecho(t, d, hacerPartir, []int{strings.Index(columna2, "hasta")}, columna2)
	igualALaVista(t, "al partir uno enlazado", d, e)
	quiere := []string{columna1, "sigue en la segunda, que es algo mas ancha y no la acaba", "hasta que llega al final de ella, donde", columna3}
	if hay := cadenasDe(t, e); !slices.Equal(hay, quiere) {
		t.Errorf("partido, la cadena es %q", hay)
	}
	f := hecho(t, e, hacerEnlazar, nil, quiere[2], "El titulo")
	igualALaVista(t, "al enlazar otro", d, f)
	if hay := cadenasDe(t, f); !slices.Equal(hay, append(slices.Clone(quiere), "El titulo")) {
		t.Errorf("con uno más, la cadena es %q", hay)
	}
	// Unidos dos de la cadena, siguen en ella; y unidos todos, ya no hay cadena.
	g := hecho(t, e, hacerUnir, nil, quiere[1], quiere[2])
	igualALaVista(t, "al unir dos enlazados", d, g)
	if hay := cadenasDe(t, g); !slices.Equal(hay, []string{columna1, columna2, columna3}) {
		t.Errorf("unidos dos, la cadena es %q", hay)
	}
	// Los de al lado, que ya tenían su marca, se van debajo del primero con ella.
	todos := hecho(t, d, hacerUnir, nil, columna3, columna1, columna2)
	if hay := cadenasDe(t, todos); hay != nil || strings.Contains(contenidoDe(t, todos), "/Cadena") {
		t.Errorf("unidos todos, sigue la cadena: %q", hay)
	}
	if hay := enCorto(t, todos); !strings.HasSuffix(hay, "\n40,658-242 H:sigue en la segunda, que es algo mas\n40,644-232 H:ancha y no la acaba hasta que llega\n40,630-153 H:al final de ella, donde\n"+
		"40,614-180 T:la tercera, la de la derecha, la\n40,598-193 T:mas estrecha de las tres que hay\n40,582-90 T:en la hoja.") {
		t.Errorf("unidos todos se pinta\n%s", hay)
	}
}

// Lo que ya iba enlazado sigue como iba al enlazarle otro o unirle uno suelto; lo nuevo, según se ve.
func TestComoSiguenLosEnlazados(t *testing.T) {
	t.Parallel()
	const una, debajo, otra = "La primera columna del texto sigue en la otra, porque aqui", "Uno debajo", "no cabe entera"
	d := hojaDeTexto(t, lineas("F2", 20, 50, 750, 20, "El titulo")+lineas("F1", 12, 40, 700, 14, "La primera columna del texto", "sigue en la otra, porque aqui")+
		lineas("F1", 12, 220, 650, 14, otra)+lineas("F1", 12, 40, 600, 14, debajo)+lineas("F1", 12, 440, 650, 14, "Otra."), "", "")
	for _, c := range []struct{ hacer, uno, dos, quiere string }{
		{hacerEnlazar, "El titulo", una, "/Lugar 2 /Renglon 1 /Sigue 0"},
		{hacerEnlazar, una, otra, "/Lugar 2 /Renglon 1 /Sigue 1"},
		{hacerUnir, una, debajo, "/Lugar 2 /Renglon 2 /Sigue 1"},
		{hacerEnlazar, otra, "Otra.", "/Lugar 2 /Renglon 2 /Sigue 1"},
	} {
		d = hecho(t, d, c.hacer, nil, c.uno, c.dos)
		if hay := loApuntado(t, d); !strings.Contains(strings.Join(hay, "\n"), c.quiere) {
			t.Errorf("%s %q y %q: no se apunta %s:\n%s", c.hacer, c.uno, c.dos, c.quiere, strings.Join(hay, "\n"))
		}
	}
}

var reApuntado = regexp.MustCompile(`/` + marcaDeRenglon + ` << (.*?) >> BDC`)

// loApuntado es lo que dicen las marcas del contenido, sin su alineación si es a la izquierda.
func loApuntado(t *testing.T, d *PDFDoc) []string {
	t.Helper()
	hay := reApuntado.FindAllStringSubmatch(contenidoDe(t, d), -1)
	out := make([]string, 0, len(hay))
	for _, m := range hay {
		out = append(out, strings.TrimPrefix(m[1], "/Alinear /izquierda "))
	}
	return out
}

// Cada renglón apunta de qué bloque es, cuál de los suyos y cómo sigue; y si está enlazado, en qué
// lugar y el hueco, en cuerpos de su letra y desde donde empieza.
func TestLoQueSeApunta(t *testing.T) {
	t.Parallel()
	d := enlazados(t)
	conHueco := hecho(t, hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Otro.")+lineas("F1", 12, 300, 700, 14, "Aqui caben tres renglones", "aunque luego tenga dos, y", "se acuerda."), "", ""),
		hacerEnlazar, nil, "Otro.", "Aqui caben tres renglones\naunque luego tenga dos, y\nse acuerda.")
	dosVeces := func(cual string) []string { return []string{cual, cual} }
	uno := []string{
		"/Bloque 2 /Cadena 1 /Caja [0 13.174 2.333333 1.166667] /Lugar 1 /Renglon 0 /Sigue 1",
		"/Bloque 2 /Cadena 1 /Caja [0 13.174 2.333333 1.166667] /Lugar 1 /Renglon 1 /Sigue 1 /Viene 1",
		"/Bloque 2 /Cadena 1 /Caja [0 13.174 2.333333 1.166667] /Lugar 1 /Renglon 2 /Sigue 1 /Viene 1",
	}
	tres := func(lugar int) []string {
		que := fmt.Sprintf("/Bloque 4 /Cadena 1 /Caja [0 12.774 2.666667 1.333333] /Lugar %d /Renglon ", lugar)
		return []string{que + "0 /Sigue 1", que + "1 /Sigue 1 /Viene 1", que + "2 /Sigue 0 /Viene 1"}
	}
	const (
		trozo = "/Bloque 5 /Cadena 1 /Caja [0 16.843 2.333333 1.166667] /Lugar 3 /Renglon "
		junto = "/Bloque 3 /Cadena 1 /Caja [0 16.843 6.333333 1.166667] /Lugar 2 /Renglon "
	)
	for _, c := range []struct {
		nombre string
		d      *PDFDoc
		quiere []string
	}{
		{
			"enlazados", d,
			slices.Concat(uno, []string{
				"/Bloque 3 /Cadena 1 /Caja [0 16.843 2.333333 1.166667] /Lugar 2 /Renglon 0 /Sigue 1",
				"/Bloque 3 /Cadena 1 /Caja [0 16.843 2.333333 1.166667] /Lugar 2 /Renglon 1 /Sigue 1 /Viene 1",
				"/Bloque 3 /Cadena 1 /Caja [0 16.843 2.333333 1.166667] /Lugar 2 /Renglon 2 /Sigue 0 /Viene 1",
			}, tres(3)),
		},
		{ // el primer trozo mide un renglón, y el segundo empieza a mitad de la columna
			"partido", hecho(t, d, hacerPartir, []int{len("sigue en la segunda, que ")}, columna2),
			slices.Concat(uno, []string{
				"/Bloque 3 /Cadena 1 /Caja [0 16.843 0 1.166667] /Lugar 2 /Renglon 0 /Sigue 1",
				"/Bloque 5 /Cadena 1 /Caja [-11.452 16.843 2.333333 1.166667] /Lugar 3 /Renglon 0 /Sigue 1",
				trozo + "1 /Sigue 1 /Viene 1", trozo + "2 /Sigue 0 /Viene 1",
			}, tres(4)),
		},
		{ // en el orden de la cadena, aunque el otro esté más arriba
			"unidos dos", hecho(t, d, hacerUnir, nil, columna3, columna2),
			append(
				slices.Clone(uno), junto+"0 /Sigue 1", junto+"1 /Sigue 1 /Viene 1", junto+"2 /Sigue 0 /Viene 1",
				junto+"3 /Sigue 1 /Viene 0", junto+"4 /Sigue 1 /Viene 1", junto+"5 /Sigue 0 /Viene 1",
			),
		},
		{
			"suelto", hecho(t, d, hacerSoltar, nil, columna2),
			slices.Concat(uno, []string{"/Bloque 3 /Renglon 0 /Sigue 1", "/Bloque 3 /Renglon 1 /Sigue 1 /Viene 1", "/Bloque 3 /Renglon 2 /Viene 1"}, tres(3)),
		},
		{
			"dos en un renglón", hecho(t, hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Nombre")+lineas("F1", 12, 300, 702, 14, "Ana"), "", ""), hacerUnir, nil, "Nombre", "Ana"),
			dosVeces("/Bloque 1 /Renglon 0"),
		},
		{ // el segundo se queda con lo que sobraba del hueco
			"partido uno con menos texto", hecho(t, cambiadoEnCadena(t, conHueco, 2, CambioDeTextoPuesto{Texto: ptr("Uno.\nDos.")}), hacerPartir, nil, "Uno.\nDos."),
			[]string{
				"/Bloque 2 /Cadena 1 /Caja [0 2.223 0 1.2] /Lugar 1 /Renglon 0 /Sigue 0",
				"/Bloque 3 /Cadena 1 /Caja [0 11.786 0 1.166667] /Lugar 2 /Renglon 0 /Sigue 0",
				"/Bloque 4 /Cadena 1 /Caja [0 11.786 1.166666 1.166667] /Lugar 3 /Renglon 0 /Sigue 0",
			},
		},
		{"partido por renglones", hecho(t, hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Un parrafo.", "Otro parrafo."), "", ""), hacerPartir, nil, "Un parrafo.\nOtro parrafo."), []string{"/Bloque 1 /Renglon 0", "/Bloque 2 /Renglon 0"}},
	} {
		if hay := loApuntado(t, c.d); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s: se apunta\n%s\ny quería\n%s", c.nombre, strings.Join(hay, "\n"), strings.Join(c.quiere, "\n"))
		}
	}
}

// Los que están al lado van debajo del primero, en su columna; los demás no se mueven.
func TestDondeQuedanLosUnidos(t *testing.T) {
	t.Parallel()
	alaDerecha := func(y int, cortas ...string) string { // las tres acaban en 500
		var b strings.Builder
		for i, s := range cortas {
			fmt.Fprintf(&b, "BT /F1 12 Tf %.3f %d Td (%s) Tj ET ", 500-anchoHelvetica(t, s), y-14*i, s)
		}
		return b.String()
	}
	for _, c := range []struct {
		nombre, contenido, pinta string
		textos                   []string
		apunta                   string // en alguna marca
	}{
		{
			"tres columnas",
			lineas("F1", 12, 50, 700, 14, "Primera columna de este texto", "que sigue hasta") +
				lineas("F1", 12, 300, 700, 18, "la segunda, y aqui sigue otra vez,", "mas ancha y") + lineas("F1", 12, 520, 690, 14, "acaba"),
			"50,700-213 H:Primera columna de este texto\n50,686-135 H:que sigue hasta\n50,668-229 H:la segunda, y aqui sigue otra vez,\n50,650-118 H:mas ancha y\n50,636-83 H:acaba",
			[]string{"Primera columna de este texto que sigue hasta\nla segunda, y aqui sigue otra vez, mas ancha y\nacaba"},
			"/Bloque 1 /Renglon 4 /Viene 0",
		},
		{
			"columnas de una palabra", lineas("F1", 12, 50, 700, 14, "Peras") + lineas("F1", 12, 90, 700, 14, "y uvas") + lineas("F1", 12, 50, 600, 14, "no"),
			"50,700-125 H:Peras y uvas\n50,600-63 H:no",
			[]string{"Peras y uvas\nno"},
			"",
		},
		{
			"una a la derecha y más abajo", lineas("F1", 12, 50, 700, 14, "Un texto") + lineas("F1", 12, 300, 640, 14, "y el otro"),
			"50,700-95 H:Un texto\n50,686-93 H:y el otro",
			[]string{"Un texto\ny el otro"},
			"",
		},
		{
			"lo de debajo hace sitio a lo de al lado",
			lineas("F1", 12, 50, 700, 14, "Primera columna") + lineas("F1", 12, 300, 695, 14, "Al lado") + lineas("F2", 12, 50, 684, 14, "Debajo"),
			"50,700-141 H:Primera columna\n50,686-87 H:Al lado\n50,671-90 Helvetica-Bold 12:Debajo",
			[]string{"Primera columna\nAl lado\nDebajo"},
			"",
		},
		{
			"manda la alineación del que tiene más renglones",
			lineas("F1", 12, 330, 700, 14, "Un titulo que va delante y es largo") + alaDerecha(660, "a la derecha del todo,", "uno,", "dos y tres"),
			"", nil, "/Alinear /derecha /Bloque 1 /Renglon 3 /Viene",
		},
		{
			"y si son de uno, la que hacen juntos",
			alaDerecha(700, "a la derecha del todo,") + alaDerecha(660, "uno,") + alaDerecha(620, "dos y tres"),
			"", nil, "/Alinear /derecha /Bloque 1 /Renglon 2 /Viene",
		},
		{
			"aunque el primero sea el más corto",
			alaDerecha(700, "uno,") + alaDerecha(660, "a la derecha del todo,") + alaDerecha(620, "dos y tres"),
			"", nil, "/Alinear /derecha /Bloque 1 /Renglon 2 /Viene",
		},
	} {
		d := hojaDeTexto(t, c.contenido, "", "")
		e := hecho(t, d, hacerUnir, nil, losTextos(bloquesDe(t, d))...)
		if c.pinta != "" {
			if hay := enCorto(t, e); hay != c.pinta {
				t.Errorf("%s: se pinta\n%s\ny quería\n%s", c.nombre, hay, c.pinta)
			}
		} else {
			igualALaVista(t, c.nombre, d, e)
		}
		if c.textos != nil {
			conEstosTextos(t, c.nombre, e, c.textos...)
		}
		if hay := loApuntado(t, e); c.apunta != "" && !slices.ContainsFunc(hay, func(s string) bool { return strings.HasPrefix(s, c.apunta) }) {
			t.Errorf("%s: se apunta %q", c.nombre, hay)
		}
	}
}

func anchoHelvetica(t *testing.T, s string) float64 {
	t.Helper()
	return renglonesPintados(t, hojaDeTexto(t, lineas("F1", 12, 0, 700, 14, s), "", ""), 0)[0].hasta
}

// Una marca puede venir de cualquier sitio: lo que no vale no se cree.
func TestLasMarcasQueNoValen(t *testing.T) {
	t.Parallel()
	marcado := func(props, cual string) string {
		return fmt.Sprintf("/%s << /Alinear /izquierda %s >> BDC %s EMC ", marcaDeRenglon, props, cual)
	}
	dos := func(una, otra string) *PDFDoc {
		return hojaDeTexto(t, marcado(una, lineas("F1", 12, 50, 700, 14, "Uno"))+marcado(otra, lineas("F1", 12, 300, 600, 14, "Dos")), "", "")
	}
	for _, n := range []string{"0", "-3", "1073741824", "99999999999999999999", "(a)", "[1]"} {
		d := dos("/Bloque "+n+" /Renglon 0", "/Bloque "+n+" /Renglon 1")
		conEstosTextos(t, "bloque "+n, d, "Uno", "Dos")
		d = dos("/Bloque 1 /Renglon 0 /Cadena "+n+" /Lugar 1", "/Bloque 2 /Renglon 0 /Cadena "+n+" /Lugar 2")
		if hay := cadenasDe(t, d); hay != nil {
			t.Errorf("con cadena %s hay %q", n, hay)
		}
	}
	if hay := cadenasDe(t, dos("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1", "/Bloque 2 /Renglon 0")); hay != nil {
		t.Errorf("de uno solo hay %q", hay)
	}
	const girado = "BT /F1 12 Tf 0 1 -1 0 500 500 Tm (Girado) Tj ET "
	d := hojaDeTexto(t, marcado("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1", lineas("F1", 12, 50, 700, 14, "Uno"))+marcado("/Bloque 2 /Renglon 0 /Cadena 1 /Lugar 2", girado), "", "")
	if hay := cadenasDe(t, d); hay != nil {
		t.Errorf("con uno girado hay %q", hay)
	}
	conEstosTextos(t, "con otros sin marca", hojaDeTexto(t, marcado("/Bloque 1 /Renglon 0", lineas("F1", 12, 50, 700, 14, "Uno"))+lineas("F1", 12, 50, 600, 14, "Dos y", "tres")+lineas("F1", 12, 50, 500, 14, "Cuatro"), "", ""),
		"Uno", "Dos y\ntres", "Cuatro")
	// El guion solo se va si partía una palabra, y si dice que la partía uno que no está, no se junta nada.
	for _, c := range []struct{ uno, sigue, cambia, quiere string }{
		{"Uno-", "1", "Un-", "Un-Dos"}, {"Uno-", "2", "Un-", "UnDos"}, {"Uno", "2", "Un", "Un Dos"}, {"Uno", "1", "Un", "Un Dos"}, {"Uno", "0", "Un", "Un|Dos"},
	} {
		d := hojaDeTexto(t, marcado("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1 /Caja [0 9 0 1.2] /Sigue "+c.sigue, lineas("F1", 12, 50, 700, 14, c.uno))+
			marcado("/Bloque 2 /Renglon 0 /Cadena 1 /Lugar 2", lineas("F1", 12, 300, 600, 14, "Dos")), "", "")
		if hay := strings.Join(losTextos(bloquesDe(t, cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{Texto: ptr(c.cambia)}))), "|"); hay != c.quiere {
			t.Errorf("%q, que sigue con %s, queda %q", c.uno, c.sigue, hay)
		}
	}
	// Dice que sigue tras un guion que no está: no se come la última letra.
	d = dos("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1 /Sigue 2", "/Bloque 2 /Renglon 0 /Cadena 1 /Lugar 2 /Caja [0 9 0 1.2]")
	if hay := cadenasDe(t, cambiadoEnCadena(t, d, 2, CambioDeTextoPuesto{Texto: ptr("Dos mas")})); strings.Join(hay, " ") != "Uno Dos mas" {
		t.Errorf("con un guion que no está quedan %q", hay)
	}
	// Enlazado con uno que no se puede reescribir, tampoco se cambia, y se dice.
	d = hojaDeTexto(t, marcado("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1", lineas("F1", 12, 50, 700, 14, "Uno"))+marcado("/Bloque 2 /Renglon 0 /Cadena 1 /Lugar 2", lineas("F5", 12, 50, 600, 14, "AB")),
		"", "", conUnicode(9, "Helvetica", "", "<41> <05D0>", "<42> <05D1>")...)
	if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: idsDeTextos(t, d, "Uno"), Texto: ptr("Un")}); !errors.Is(err, errSoloMover) {
		t.Errorf("enlazado con uno en hebreo: %v", err)
	}
	// Una marca que envuelve otro texto no se cambia: el otro no es del bloque.
	d = hojaDeTexto(t, marcado("", lineas("F1", 12, 50, 700, 14, "Uno")+lineas("F1", 12, 300, 600, 14, "Dos"))+lineas("F1", 12, 50, 500, 14, "Tres"), "", "")
	conEstosTextos(t, "con una marca de dos", hecho(t, d, hacerUnir, nil, "Uno", "Tres"), "Uno\nTres", "Dos")
	conEstosTextos(t, "del mismo bloque", dos("/Bloque 1 /Renglon 0 /Sigue 0", "/Bloque 1 /Renglon 1 /Viene 0"), "Uno\nDos")
	// Sin un hueco que valga, es lo que ocupa su texto: aquí, un renglón.
	const largo = "Uno y otro mas"
	for caja, quiere := range map[string][]string{
		"[0 9 3 1.2]":     nil, // caben los dos en el primero
		"[0 9 0 1.2]":     {largo, "Dos"},
		"[0 9 -3 1.2]":    {"Uno", "y otro mas\nDos"},
		"[0 -9 3 1.2]":    {"Uno", "y otro mas\nDos"},
		"[0 0 3 1.2]":     {"Uno", "y otro mas\nDos"},
		"[0 9 3 0]":       {"Uno", "y otro mas\nDos"},
		"[0 9 3 -1]":      {"Uno", "y otro mas\nDos"},
		"[0 9 3]":         {"Uno", "y otro mas\nDos"},
		"[0 1e9 3 1.2]":   {"Uno", "y otro mas\nDos"},
		"[-1e9 9 3 1.2]":  {"Uno", "y otro mas\nDos"},
		"[0 (a) 3 1.2]":   {"Uno", "y otro mas\nDos"},
		"/Nada":           {"Uno", "y otro mas\nDos"},
		"[0 9 1e9 1.2]":   {"Uno", "y otro mas\nDos"},
		"[0 9 3 1e9]":     {"Uno", "y otro mas\nDos"},
		"[0 9 3 1.2 1.2]": {"Uno", "y otro mas\nDos"},
	} {
		d := dos("/Bloque 1 /Renglon 0 /Cadena 1 /Lugar 1 /Caja "+caja, "/Bloque 2 /Renglon 0 /Cadena 1 /Lugar 2 /Caja [0 9 0 1.2]")
		if hay := cadenasDe(t, cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{Texto: ptr(largo)})); !slices.Equal(hay, quiere) {
			t.Errorf("con la caja %s quedan %q", caja, hay)
		}
	}
}

// Las marcas de un formulario que se pinta dos veces se leen dos veces: son dos cadenas.
func TestLasCadenasDeUnFormularioRepetido(t *testing.T) {
	t.Parallel()
	marcado := func(bloque int, cual string) string {
		return fmt.Sprintf("/%s << /Alinear /izquierda /Bloque %d /Renglon 0 /Cadena 3 /Lugar %d /Caja [0 9 0 1.2] >> BDC %s EMC ", marcaDeRenglon, bloque, bloque, cual)
	}
	d := hojaDeTexto(t, "q /Fm Do Q q 1 0 0 1 0 -300 cm /Fm Do Q", "/XObject << /Fm 9 0 R >>", "",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Resources << /Font << /F1 5 0 R >> >>",
			[]byte(marcado(1, lineas("F1", 12, 50, 700, 14, "Uno"))+marcado(2, lineas("F1", 12, 300, 700, 14, "Dos")))))
	ts := bloquesDe(t, d)
	conEstosTextos(t, "repetido", d, "Uno", "Dos", "Uno", "Dos")
	if ts[1].Cadena != ts[0].ID || ts[3].Cadena != ts[2].ID || ts[2].Lugar != 1 {
		t.Errorf("las cadenas son %+v", ts)
	}
	conEstosTextos(t, "cambiado uno", cambiadoTexto(t, d, 2, CambioDeTextoPuesto{Texto: ptr("Uno y dos")}), "Uno", "Dos", "Uno y dos", "Dos")
	if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[2].ID}, Hacer: hacerUnir}); !errors.Is(err, errTextosAparte) {
		t.Errorf("al unir los de dos formularios: %v", err)
	}
}

func TestLoQueNoSePuedeUnirNiPartir(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Uno")+lineas("F1", 12, 50, 500, 14, "Dos")+
		"BT /F1 12 Tf 0 1 -1 0 500 500 Tm (Girado) Tj ET BT /F5 12 Tf 50 300 Td <0001> Tj ET", "", "",
		`<< /Type /Font /Subtype /Type0 /BaseFont /Ajena /Encoding /Identity-V /DescendantFonts [<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Ajena /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> >>] >>`)
	ts := bloquesDe(t, d)
	if len(ts) != 4 || ts[3].SoloMover == "" {
		t.Fatalf("hay %+v", ts)
	}
	for _, c := range []struct {
		cambio CambioDeTextoPuesto
		quiere error
	}{
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID}, Hacer: hacerUnir}, errVariosTextos},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[0].ID}, Hacer: hacerUnir}, errVariosTextos},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[0].ID}, Hacer: hacerEnlazar}, errVariosTextos},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[2].ID}, Hacer: hacerUnir}, errTextosAparte},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[2].ID}, Hacer: hacerEnlazar}, errTextosAparte},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[3].ID}, Hacer: hacerEnlazar}, errSoloMover},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID}, Hacer: hacerPartir}, errNadaQuePartir},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID}, Hacer: hacerPartir, En: []int{0, 3, 9, -1}}, errNadaQuePartir},
		{CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[1].ID}, Hacer: hacerSoltar}, errSinEnlace},
	} {
		if _, err := CambiarTextoPuestoPDF(d, c.cambio); !errors.Is(err, c.quiere) {
			t.Errorf("%+v: %v", c.cambio, err)
		}
	}
	// Uno que no se puede reescribir se parte entre dos renglones, y no por dentro.
	hebreo := hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (AB) Tj 0 -14 Td (BA) Tj ET", "", "", conUnicode(9, "Helvetica", "", "<41> <05D0>", "<42> <05D1>")...)
	id := []string{unTexto(t, hebreo).ID}
	if _, err := CambiarTextoPuestoPDF(hebreo, CambioDeTextoPuesto{IDs: id, Hacer: hacerPartir, En: []int{1}}); !errors.Is(err, errSoloMover) {
		t.Errorf("hebreo, por dentro: %v", err)
	}
	if _, err := CambiarTextoPuestoPDF(hebreo, CambioDeTextoPuesto{IDs: id, Hacer: hacerPartir}); err != nil {
		t.Errorf("hebreo, por renglones: %v", err)
	}
	if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: []string{ts[0].ID, ts[1].ID}, Hacer: hacerPartir}); err == nil {
		t.Error("parte dos a la vez")
	}
	if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: []string{ts[0].ID}, Hacer: hacerPartir, En: make([]int, maxCortes+1)}); err == nil {
		t.Error("parte por demasiados sitios")
	}
}

// Enlazar textos de páginas distintas los encadena, refluye el texto que sobra a la página
// siguiente copiando la fuente si hace falta, y permite soltarlos después.
func TestEnlazarTextosDePaginasDistintas(t *testing.T) {
	t.Parallel()
	p0 := hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Primera linea", "segunda linea"), "", "")
	p1 := hojaDeTexto(t, lineas("F5", 12, 50, 700, 14, "tercera linea", "cuarta linea"), "", "",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	e := NuevoEnsambladorPDF()
	if err := e.AnadirPagina(p0, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := e.AnadirPagina(p1, 0, 0); err != nil {
		t.Fatal(err)
	}
	raw, err := e.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, raw)
	t0, err := d.TextosDeLaPagina(0)
	if err != nil || len(t0) != 1 {
		t.Fatalf("pág 0: %+v, err=%v", t0, err)
	}
	t1, err := d.TextosDeLaPagina(1)
	if err != nil || len(t1) != 1 {
		t.Fatalf("pág 1: %+v, err=%v", t1, err)
	}

	// Enlazar el bloque de la página 0 con el de la página 1.
	enlazadoRaw, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{
		Pagina:  0,
		Paginas: []int{0, 1},
		IDs:     []string{t0[0].ID, t1[0].ID},
		Hacer:   hacerEnlazar,
	})
	if err != nil {
		t.Fatalf("enlazar entre páginas: %v", err)
	}
	d = reabrir(t, enlazadoRaw)
	t0, _ = d.TextosDeLaPagina(0)
	t1, _ = d.TextosDeLaPagina(1)
	if t0[0].Cadena != t0[0].ID || t0[0].Lugar != 1 || t0[0].PaginaCadena != nil {
		t.Fatalf("pág 0 enlazada: %+v", t0[0])
	}
	if t1[0].Cadena != t0[0].ID || t1[0].Lugar != 2 || t1[0].PaginaCadena == nil || *t1[0].PaginaCadena != 0 {
		t.Fatalf("pág 1 enlazada: %+v", t1[0])
	}

	// Escribir más texto en la página 0 hace que el sobrante pase a la página 1 (copiando Helvetica).
	masTexto := "Primera linea ampliada con muchas palabras adicionales para desbordar hacia la pagina siguiente"
	masRaw, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{
		Pagina: 0,
		IDs:    []string{t0[0].ID},
		Texto:  &masTexto,
	})
	if err != nil {
		t.Fatalf("editar texto enlazado entre páginas: %v", err)
	}
	dMas := reabrir(t, masRaw)
	m0, _ := dMas.TextosDeLaPagina(0)
	m1, _ := dMas.TextosDeLaPagina(1)
	if len(m0) != 1 || len(m1) != 1 {
		t.Fatalf("esperaba 1 bloque en cada página, hay %d y %d", len(m0), len(m1))
	}
	if !strings.Contains(m1[0].Texto, "desbordar") && !strings.Contains(m1[0].Texto, "siguiente") {
		t.Errorf("el texto no refluyó a la página 1: pág0=%q pág1=%q", m0[0].Texto, m1[0].Texto)
	}
	if m1[0].Cadena != m0[0].ID || m1[0].PaginaCadena == nil || *m1[0].PaginaCadena != 0 {
		t.Errorf("se perdió la cadena entre páginas tras refluir: pág0=%+v pág1=%+v", m0[0], m1[0])
	}

	// Soltar el enlace desde la página 1 desliga los dos bloques.
	sueltoRaw, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{
		Pagina: 1,
		IDs:    []string{t1[0].ID},
		Hacer:  hacerSoltar,
	})
	if err != nil {
		t.Fatalf("soltar entre páginas: %v", err)
	}
	dSuelto := reabrir(t, sueltoRaw)
	s0, _ := dSuelto.TextosDeLaPagina(0)
	s1, _ := dSuelto.TextosDeLaPagina(1)
	if s0[0].Cadena != "" || s1[0].Cadena != "" || s1[0].PaginaCadena != nil {
		t.Errorf("tras soltar siguen enlazados: pág0=%+v pág1=%+v", s0[0], s1[0])
	}

	// Unir textos de páginas distintas sigue rechazándose con errTextosAparte.
	if _, err := CambiarTextoPuestoPDF(dSuelto, CambioDeTextoPuesto{
		Pagina:  0,
		Paginas: []int{0, 1},
		IDs:     []string{s0[0].ID, s1[0].ID},
		Hacer:   hacerUnir,
	}); !errors.Is(err, errTextosAparte) {
		t.Errorf("unir entre páginas dio %v, esperaba errTextosAparte", err)
	}
}
