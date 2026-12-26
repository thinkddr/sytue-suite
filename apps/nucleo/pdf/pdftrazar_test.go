// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// trazado es el documento con esos bloques en trazados, todos si no se dice cuáles, y cuántas letras
// se han quedado como texto.
func trazado(t *testing.T, d *PDFDoc, cuales ...int) (*PDFDoc, int) {
	t.Helper()
	var ids []string
	for i, b := range bloquesDe(t, d) {
		if len(cuales) == 0 || slices.Contains(cuales, i) {
			ids = append(ids, b.ID)
		}
	}
	out, informe, err := cambiarTextoPuesto(d, CambioDeTextoPuesto{IDs: ids, Hacer: hacerTrazar})
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out), informe.comoTexto
}

// recursosDePagina son los nombres de una clase de recursos de la primera página.
func recursosDePagina(t *testing.T, d *PDFDoc, clase pdfName) []pdfName {
	t.Helper()
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	cat, _ := d.resolver(rec[clase]).(pdfDict)
	return clavesOrdenadas(cat)
}

// El contenido en trazados: qué queda como texto y qué se dibuja.
func TestTextoATrazados(t *testing.T) {
	t.Parallel()
	const formulario = `/XObject << /Fm 9 0 R >>`
	for _, c := range []struct {
		nombre, contenido, recursos string
		pagina                      string
		extra                       []string
		cuales                      []int
		textos                      []string // lo que sigue siendo texto
		fuentes                     []pdfName
		tiene, noTiene              []string
		veces                       map[string]int // cuántas sale cada cosa
	}{
		{
			nombre: "uno solo", contenido: "q 1 0 0 rg BT /F1 12 Tf 50 700 Td (Hola) Tj ET Q 0 0 10 10 re f",
			tiene: []string{"q 1 0 0 rg", "f Q 0 0 10 10 re f"}, noTiene: []string{"BT", "Tf", "Td", "ET", "Tj"},
		},
		{
			nombre: "perfilado", contenido: "BT 1 Tr 0.5 w /F1 40 Tf 50 700 Td (Oi) Tj ET", tiene: []string{"1 Tr 0.5 w", "h S"}, noTiene: []string{" f"},
		},
		{
			nombre: "relleno y perfilado", contenido: "BT 2 Tr 0.5 w 1 0 0 rg /F1 40 Tf 50 700 Td (Oi) Tj ET", tiene: []string{"h B"}, noTiene: []string{" f", " S"},
		},
		{ // el perfil de cada una tapa el relleno de la siguiente, como al escribirlas
			nombre: "relleno y perfilado, que se pisan", contenido: "BT 2 Tr 3 w 1 0 0 rg 0 0 1 RG -8 Tc /F1 40 Tf 60 700 Td (OOO) Tj ET", veces: map[string]int{"B": 3},
		},
		{ // y si es transparente, todas a la vez
			nombre: "relleno y perfilado, transparente", contenido: "/G gs BT 2 Tr 3 w 1 0 0 rg 0 0 1 RG /F1 40 Tf 60 700 Td (Oi) Tj ET", recursos: "/ExtGState << /G << /ca 0.5 /CA 0.5 >> >>",
			veces: map[string]int{"B": 1},
		},
		{
			nombre: "relleno transparente", contenido: "/G gs BT /F1 40 Tf 60 700 Td (OOO) Tj ET", recursos: "/ExtGState << /G << /ca 0.5 >> >>",
			veces: map[string]int{"f": 1},
		},
		{
			nombre: "con todas las maneras de colocarlo", contenido: "BT /F1 12 Tf 14 TL 1 0 0 1 50 700 Tm (Uno) Tj T* (Dos) Tj (Tres) ' ET",
			noTiene: []string{"BT", "ET", "Tm", "T*", "'", "/F1"},
		},
		{
			nombre: "el de una comilla, que se queda", contenido: "BT /F1 12 Tf 200 TL 50 700 Td (Uno) Tj /F2 12 Tf (Dos) ' ET", cuales: []int{0},
			textos: []string{"Dos"}, fuentes: []pdfName{"F2"}, tiene: []string{"BT 1 0 0 1 50 500 Tm (Dos) Tj ET"},
		},
		{
			nombre: "la fuente que usa una anotación", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj ET",
			pagina:  "/Annots [<< /Type /Annot /Subtype /Stamp /Rect [60 600 160 620] /F 4 /AP << /N 9 0 R >> >>]",
			extra:   []string{flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 20]", []byte("BT /F1 12 Tf 5 5 Td (Sello) Tj ET"))},
			fuentes: []pdfName{"F1"},
		},
		{
			nombre: "y la que no usa ninguna", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj ET",
			pagina: "/Annots [<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] >> << /Type /Annot /Subtype /Stamp /Rect [60 600 160 620] /F 4 /AP << /N 9 0 R >> >>]",
			extra:  []string{flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 20] /Resources << /Font << /F1 5 0 R >> >>", []byte("BT /F1 12 Tf 5 5 Td (Sello) Tj ET"))},
		},
		{
			nombre: "pintado dos veces", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj ET BT /F1 12 Tf 50.2 700 Td (Uno) Tj ET", noTiene: []string{"BT", "/F1"},
		},
		{
			nombre: "uno de los dos del mismo objeto", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj /F2 12 Tf 0 -100 Td (Dos) Tj 0 -100 Td (Tres) Tj ET",
			cuales: []int{0, 2}, textos: []string{"Dos"}, fuentes: []pdfName{"F2"},
			tiene: []string{"/F2 12 Tf BT 1 0 0 1 50 600 Tm (Dos) Tj ET"}, noTiene: []string{"/F1"},
		},
		{
			nombre: "una de las celdas de un operador", contenido: "BT /F1 12 Tf 50 700 Td [100 (Uno) 50 (s) -5000 (Dos) -5000 (Tr) 30 (es)] TJ ET",
			cuales: []int{1}, textos: []string{"Unos", "Tres"}, fuentes: []pdfName{"F1"},
		},
		{
			nombre: "el espaciado que deja puesto una comilla doble", contenido: "BT /F1 12 Tf 14 TL 50 700 Td 5 1 (Uno dos) \" ET BT /F1 12 Tf 50 600 Td (tres cuatro) Tj ET",
			cuales: []int{0}, textos: []string{"tres cuatro"}, fuentes: []pdfName{"F1"}, tiene: []string{"5 Tw 1 Tc"},
		},
		{
			nombre: "y el interlineado que deja un TD", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj 0 -50 TD (Dos) Tj ET BT 50 600 Td (tres) Tj T* (cuatro) Tj ET",
			cuales: []int{0, 1}, textos: []string{"tres", "cuatro"}, fuentes: []pdfName{"F1"}, tiene: []string{"50 TL"},
		},
		{
			nombre: "los espacios sueltos se van con él", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj ( ) Tj ET", noTiene: []string{"BT", "/F1"},
		},
		{
			nombre: "y se quedan si queda otro", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj 100 0 Td (  ) Tj 0 -100 Td (Dos) Tj ET", cuales: []int{0},
			textos: []string{"Dos"}, fuentes: []pdfName{"F1"}, tiene: []string{"( ) Tj"},
		},
		{
			nombre: "también los que no se ven", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj 3 Tr ( ) Tj ET", noTiene: []string{"BT", "/F1"},
		},
		{ // la «A» de F5 no avanza y su texto es un espacio, como un signo del bengalí
			nombre: "un signo suelto que no avanza", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj /F5 12 Tf 30 0 Td (A) Tj ET", noTiene: []string{"BT", "/F5"},
			extra: []string{
				"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /FirstChar 65 /LastChar 65 /Widths [0] /ToUnicode 10 0 R >>",
				flujoPDF("", []byte("1 begincodespacerange <00> <FF> endcodespacerange 1 beginbfchar <41> <0020> endbfchar")),
			},
		},
		{
			nombre: "lo que no se ve sigue debajo", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj 3 Tr /F2 12 Tf 0 -100 Td (oculto) Tj ET",
			fuentes: []pdfName{"F2"}, tiene: []string{"(oculto) Tj"},
		},
		{ // un rectángulo suelto se encajaría en los píxeles, y una letra no
			nombre: "un punto y una raya", contenido: "BT /F1 9 Tf 50.3 700.3 Td (.) Tj 20 0 Td (\\227) Tj 0 -30.6 Td (\\267) Tj 1 Tr 0.3 w 0 -20 Td (-) Tj ET",
		},
		{
			nombre: "en un formulario", contenido: "/Fm Do", recursos: formulario,
			extra:   []string{flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Resources << /Font << /G1 5 0 R /G2 6 0 R >> >>", []byte("BT /G1 12 Tf 50 700 Td (Dentro) Tj ET"))},
			noTiene: []string{"/Fm "}, tiene: []string{"/SytueFm1 Do"},
		},
		{
			nombre: "con un formulario que escribe con las de la página", contenido: "BT /F1 12 Tf 50 700 Td (Uno) Tj /F2 12 Tf 0 -100 Td (Dos) Tj ET /Fm Do", recursos: formulario,
			extra: []string{flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800]", []byte("BT /F1 12 Tf 50 500 Td (Dentro) Tj ET"))}, cuales: []int{0, 1},
			textos: []string{"Dentro"}, fuentes: []pdfName{"F1"},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, c.recursos, "/CropBox [40 490 340 730] "+c.pagina, c.extra...)
			antes := pintada(t, d, 0)
			out, quedan := trazado(t, d, c.cuales...)
			if hay := losTextos(bloquesDe(t, out)); !slices.Equal(hay, c.textos) && len(hay)+len(c.textos) > 0 || quedan != 0 {
				t.Errorf("siguen siendo texto %q (%d letras) y no %q", hay, quedan, c.textos)
			}
			if n := muyDistintos(antes, pintada(t, out, 0), 0, 0); n > 0 {
				t.Errorf("cambian %d píxeles", n)
			}
			for _, f := range []pdfName{"F1", "F2"} {
				if hay := slices.Contains(recursosDePagina(t, out, "Font"), f); strings.Contains(c.contenido, string(f)) && hay != slices.Contains(c.fuentes, f) {
					t.Errorf("¿sigue la fuente %s? %v", f, hay)
				}
			}
			queda := contenidoDe(t, out)
			for _, s := range c.tiene {
				if !strings.Contains(queda, s) {
					t.Errorf("falta %q en\n%s", s, queda)
				}
			}
			for _, s := range c.noTiene {
				if strings.Contains(queda+" ", s+" ") {
					t.Errorf("sobra %q en\n%s", s, queda)
				}
			}
			for s, n := range c.veces {
				if hay := strings.Count(" "+queda+" ", " "+s+" "); hay != n {
					t.Errorf("%q sale %d veces, y no %d, en\n%s", s, hay, n, queda)
				}
			}
		})
	}
}

// Lo de un documento etiquetado sigue diciendo lo que decía, con sus espacios; lo de los demás, no.
func TestLosTrazadosDicenLoQueDecian(t *testing.T) {
	t.Parallel()
	const parrafo = "BT /F1 12 Tf 50 700 Td (Uno) Tj 40 0 Td (dos) Tj 20 0 Td (mas) Tj -60 -14 Td (que se lee\\255) Tj 0 -14 Td (ran.) Tj ET"
	hebreo := []string{
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 10 0 R >>`,
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 2 beginbfchar <41> <05D0> <42> <05D1> endbfchar")),
	}
	for _, c := range []struct {
		nombre, contenido string
		cuales            []int
		dicen             []string
	}{
		{"etiquetado", "/P << /MCID 0 >> BDC " + parrafo + " EMC", nil, []string{"Uno ", "dos", "mas ", "que se lee\u00ad", "ran. "}},
		{"sin etiquetar", "/P << /Otra 0 >> BDC " + parrafo + " EMC", nil, nil},
		{"adorno", "/Artifact BMC " + parrafo + " EMC", nil, nil},
		{"ya lo dice", "/P << /MCID 0 >> BDC /Span << /ActualText (fin) >> BDC BT /F1 12 Tf 50 700 Td (f\\255n) Tj ET EMC EMC", nil, []string{"fin"}},
		{"dos veces en el mismo sitio", "/P << /MCID 0 >> BDC BT /F1 12 Tf 50 700 Td (Uno) Tj ET BT /F1 12 Tf 50.2 700 Td (Uno) Tj ET EMC", nil, []string{"Uno "}},
		{"las celdas de un operador", "/P << /MCID 0 >> BDC BT /F1 12 Tf 50 700 Td [(Uno) -5000 (Dos) -5000 (Tres)] TJ ET EMC", []int{0, 2}, []string{"Uno Tres "}},
		// El espacio va por delante: lo separa de lo que se ha leído antes, que está a su derecha.
		{"de derecha a izquierda", "/P << /MCID 0 >> BDC BT /F5 12 Tf 50 700 Td (BA) Tj ET EMC", nil, []string{" \u05d0\u05d1"}},
	} {
		d := hojaDeTexto(t, c.contenido, "", "", hebreo...)
		out, _ := trazado(t, d, c.cuales...)
		if n := muyDistintos(pintada(t, d, 0), pintada(t, out, 0), 0, 0); n > 0 {
			t.Errorf("%s: cambian %d píxeles", c.nombre, n)
		}
		var hay []string
		for _, o := range operandosDe(t, out.buf, "BDC") {
			if v, ok := o.(pdfDict)["ActualText"].(pdfString); ok {
				hay = append(hay, decodificarTextoPDF(v))
			}
		}
		if !slices.Equal(hay, c.dicen) {
			t.Errorf("%s: dicen %q, y quería %q", c.nombre, hay, c.dicen)
		}
	}
}

// Con la letra del sistema se pinta, pero no se reparte: el trazado es el de la que la sustituye.
func TestLosTrazadosNoSonDelSistema(t *testing.T) {
	conDirectoriosFuentes(t)
	d := reabrir(t, pdfFuenteSimple(t, "Zq", "", nil))
	quiero := pintada(t, d, 0)
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{"Zq-Regular.ttf": conTablaName(t, goregular.TTF, "Zq", "Regular")}))
	d = reabrir(t, pdfFuenteSimple(t, "Zq", "", nil))
	if muyDistintos(quiero, pintada(t, d, 0), 0, 0) == 0 {
		t.Fatal("la del sistema se ve igual que la otra: no prueba nada")
	}
	out, quedan := trazado(t, d)
	if n := muyDistintos(quiero, pintada(t, out, 0), 0, 0); n > 0 || quedan > 0 {
		t.Errorf("cambian %d píxeles y quedan %d letras", n, quedan)
	}
}

// Lo que no se puede dibujar sigue siendo texto, y se cuenta.
func TestLoQueNoSeTraza(t *testing.T) {
	t.Parallel()
	// Las que recortan, y las de un objeto a medio escribir, se quedan enteras.
	for _, contenido := range []string{
		"BT /F1 12 Tf 50 700 Td (Uno ya) Tj 7 Tr (no) Tj ET 50 695 200 5 re f",
		"BT /F1 12 Tf 50 700 Td (Uno ya) Tj",
		"/F1 12 Tf 50 700 Td (Uno ya) Tj ET",
	} {
		d := hojaDeTexto(t, "q "+contenido+" Q BT /F2 12 Tf 50 600 Td (Dos) Tj ET", "", "")
		antes := pintada(t, d, 0)
		out, quedan := trazado(t, d)
		if hay := losTextos(bloquesDe(t, out)); !slices.Equal(hay, []string{"Uno ya"}) || quedan != 5 {
			t.Errorf("de %q quedan %q (%d letras)", contenido, hay, quedan)
		}
		if n := muyDistintos(antes, pintada(t, out, 0), 0, 0); n > 0 {
			t.Errorf("%q: cambian %d píxeles", contenido, n)
		}
	}
	d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td (Uno) Tj ET BT /F5 12 Tf 50 600 Td (AB) Tj ET", "", "", cuadrosType3("0.001 0 0 0.001 0 0", 500)...)
	out, quedan := trazado(t, d)
	if hay := losTextos(bloquesDe(t, out)); quedan != 2 || !slices.Equal(hay, []string{"AB"}) {
		t.Errorf("quedan %d letras y los textos %q", quedan, hay)
	}
	bs := bloquesDe(t, d)
	for cuales, quiero := range map[string]string{`"` + bs[0].ID + `"`: "", `"` + bs[0].ID + `","` + bs[1].ID + `"`: "2"} {
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "bloque", "cambio": `{"pagina":0,"ids":[` + cuales + `],"hacer":"trazar"}`}})
		if err != nil {
			t.Fatal(err)
		}
		if hay := EditOperationHeaders(r)["X-Sytue-Letras-Como-Texto"]; hay != quiero {
			t.Errorf("%s: se dice que quedan %q, y no %q", cuales, hay, quiero)
		}
	}
	if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: []string{bloquesDe(t, d)[1].ID}, Hacer: hacerTrazar}); !errors.Is(err, ErrNadaQueTrazar) {
		t.Errorf("solo con las de tipo 3: %v", err)
	}
}
