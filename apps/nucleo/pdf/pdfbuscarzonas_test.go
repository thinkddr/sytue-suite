// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// censurarLoEncontrado busca y censura todo lo que sale, y devuelve lo que decía cada
// aparición y el documento que queda.
func censurarLoEncontrado(t *testing.T, d *PDFDoc, b BusquedaDeZonas) ([]string, *PDFDoc) {
	t.Helper()
	r, err := d.BuscarZonasPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	dicho := make([]string, 0, len(r.Coincidencias))
	var areas []AreaRedaccion
	for _, c := range r.Coincidencias {
		dicho = append(dicho, c.Texto)
		for _, z := range c.Zonas {
			areas = append(areas, AreaRedaccion{Pagina: c.Pagina, X1: z[0], Y1: z[1], X2: z[2], Y2: z[3]})
		}
	}
	if len(areas) == 0 {
		return dicho, d
	}
	out, err := RedactarPDF(d, areas)
	if err != nil {
		t.Fatal(err)
	}
	return dicho, reabrir(t, out)
}

func paginaConTexto(t *testing.T, contenido string) *PDFDoc {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, contenido, `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >> >> >>`))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Todas las apariciones salen, estén escritas como estén, y al censurarlas no se va
// ni una letra de las de al lado ni de los renglones vecinos.
func TestBuscarZonasNoSeDejaNinguna(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ que, contenido, queda string }{
		{"en un operador", "BT /F1 6 Tf 5 50 Td (con Ana Ruiz y otros) Tj ET", "con y otros"},
		{"partido con kerning", "BT /F1 6 Tf 5 50 Td [(con A) 40 (na R) -30 (uiz y)] TJ ( otros) Tj ET", "con y otros"},
		{"una letra por operador", "BT /F1 6 Tf 5 50 Td (con ) Tj (A) Tj (n) Tj (a) Tj ( ) Tj (R) Tj (u) Tj (i) Tj (z) Tj ( y otros) Tj ET", "con y otros"},
		{"sin espacio escrito", "BT /F1 6 Tf 5 50 Td [(con) -400 (Ana) -400 (Ruiz) -400 (y otros)] TJ ET", "con y otros"},
		{"entre dos renglones", "BT /F1 6 Tf 7 TL 5 50 Td (con do\xf1a Ana) Tj T* (Ruiz y otros) Tj ET", "con doña\ny otros"},
		{"con guion al final", "BT /F1 6 Tf 7 TL 5 50 Td (con Ana Ru-) Tj T* (iz y otros) Tj ET", "con -\ny otros"},
		{"con guion y un blanco", "BT /F1 6 Tf 7 TL 5 50 Td (con Ana Ru- ) Tj T* (iz y otros) Tj ET", "con -\ny otros"},
		{"en otro orden", "BT /F1 6 Tf 1 0 0 1 28.35 50 Tm (Ruiz y otros) Tj 1 0 0 1 5 50 Tm (con Ana) Tj ET", "y otros con"},
		{"con acentos y mayúsculas", "BT /F1 6 Tf 5 50 Td (con \xc1NA RU\xcdZ y otros) Tj ET", "con y otros"},
		{"dos veces", "BT /F1 6 Tf 7 TL 5 50 Td (Ana Ruiz, Ana Ruiz) Tj T* (y otros) Tj ET", ",\ny otros"},
	} {
		dicho, d := censurarLoEncontrado(t, paginaConTexto(t, c.contenido), BusquedaDeZonas{Textos: []string{"ana  ruiz"}})
		if len(dicho) == 0 {
			t.Errorf("%s: no se encuentra", c.que)
			continue
		}
		txt, err := d.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		renglones := strings.Split(txt, "\n")
		for i := range renglones {
			renglones[i] = strings.Join(strings.Fields(renglones[i]), " ")
		}
		slices.Sort(renglones)
		quiero := strings.Split(c.queda, "\n")
		slices.Sort(quiero)
		if got := strings.Join(renglones, "\n"); got != strings.Join(quiero, "\n") {
			t.Errorf("%s: tras censurar %q queda %q; quería %q", c.que, dicho, got, c.queda)
		}
	}
}

func TestBuscarZonasPalabraEnteraYMayusculas(t *testing.T) {
	t.Parallel()
	d := paginaConTexto(t, "BT /F1 6 Tf 5 50 Td (Ma\xf1ana Ana, ANA y banana) Tj ET")
	for _, c := range []struct {
		b      BusquedaDeZonas
		quiero []string
	}{
		{BusquedaDeZonas{Textos: []string{"Ana"}}, []string{"aña", "Ana", "ANA", "ana"}},
		{BusquedaDeZonas{Textos: []string{"Ana"}, PalabraEntera: true}, []string{"Ana", "ANA"}},
		{BusquedaDeZonas{Textos: []string{"Ana"}, DistinguirMayusculas: true}, []string{"Ana"}},
	} {
		if dicho, _ := censurarLoEncontrado(t, d, c.b); !slices.Equal(dicho, c.quiero) {
			t.Errorf("%+v encuentra %q; quería %q", c.b, dicho, c.quiero)
		}
	}
}

// Un dato personal sale por su forma y su cifra de control; un número cualquiera, no.
func TestBuscarZonasPorPatron(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		patron, texto string
		quiero        []string
	}{
		{"correo", "a ana.ruiz+x@correo.example.org, o a b@c.es.", []string{"ana.ruiz+x@correo.example.org", "b@c.es"}},
		{"telefono", "Tel. 612 34 56 78, +34 912 345 678 o 0049 30 1234567; pedido 1234567890", []string{"612 34 56 78", "+34 912 345 678", "0049 30 1234567"}},
		{"iban", "ES91 2100 0418 4502 0005 1332 BIC, DE89370400440532013000; ES00 2100 0418 4502 0005 1332", []string{"ES91 2100 0418 4502 0005 1332", "DE89370400440532013000"}},
		{"tarjeta", "4111 1111 1111 1111 y no 4111 1111 1111 1112", []string{"4111 1111 1111 1111"}},
		{"identidad", "12345678Z, 12.345.678-Z, X1234567L, B58818501, factura 12345678A, 9900000000T", []string{"12345678Z", "12.345.678-Z", "X1234567L", "B58818501"}},
		{"identidad", "RSSMRA85T10A562S RSSMRA85T10A562T 1 85 05 78 006 084 91, 1 85 05 78 006 084 92, 44051401359 44051401358", []string{"RSSMRA85T10A562S", "1 85 05 78 006 084 91", "44051401359"}},
	} {
		var got []string
		rs, hasta := []rune(c.texto), map[int]bool{}
		for _, r := range patronesDeDatos[c.patron].buscar(rs) {
			// Un teléfono con prefijo también casa sin él: es el mismo.
			if !hasta[r[1]] {
				got = append(got, string(rs[r[0]:r[1]]))
			}
			hasta[r[1]] = true
		}
		slices.SortFunc(got, func(a, b string) int { return strings.Index(c.texto, a) - strings.Index(c.texto, b) })
		if !slices.Equal(slices.Compact(got), c.quiero) {
			t.Errorf("%s en %q: %q; quería %q", c.patron, c.texto, got, c.quiero)
		}
	}
	d := paginaConTexto(t, "BT /F1 6 Tf 5 50 Td [(NIF 123) 20 (45678Z a)] TJ ET")
	if dicho, d2 := censurarLoEncontrado(t, d, BusquedaDeZonas{Patrones: []string{"identidad"}}); len(dicho) != 1 {
		t.Errorf("el NIF partido no sale: %q", dicho)
	} else if txt, _ := d2.TextoPlano(0); strings.ContainsAny(txt, "0123456789Z") || !strings.HasPrefix(txt, "NIF") {
		t.Errorf("tras censurar el NIF queda %q", txt)
	}
}

// Lo que dicen los campos y las notas también se busca, y se va al censurar.
func TestBuscarZonasEnCamposYNotas(t *testing.T) {
	t.Parallel()
	con, err := AnadirAnotacionesPDF(paginaEnBlanco(t, "0 0 300 200", 90), []Anotacion{
		{Tipo: AnotTextoLibre, Rect: [4]float64{40, 40, 200, 120}, Texto: "avisar a Ana Ruiz", Tamano: 12, Color: [3]float64{0, 0, 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	dicho, d := censurarLoEncontrado(t, reabrir(t, con), BusquedaDeZonas{Textos: []string{"Ana Ruiz"}})
	if !slices.Equal(dicho, []string{"Ana Ruiz"}) {
		t.Fatalf("en la nota sale %q", dicho)
	}
	if txt, _ := d.TextoPlano(0); strings.Contains(txt, "Ruiz") {
		t.Errorf("la nota sigue diciendo %q", txt)
	}
}

// En la capa de un escaneo lo que se tapa son los píxeles: la zona cubre la palabra
// entera. Y de una página que es solo una imagen se avisa.
func TestBuscarZonasEnUnEscaneo(t *testing.T) {
	t.Parallel()
	d := hojaEscaneada(t, 0, 400, 400, "")
	r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"Ana"}})
	if err != nil || len(r.Coincidencias) != 0 || !slices.Equal(r.SinTexto, []int{0}) {
		t.Fatalf("en una imagen sin texto: %+v, %v", r, err)
	}
	rect := [4]float64{20, 60, 50, 72}
	out, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{0: {
		{Texto: "con", Rect: [4]float64{5, 60, 16, 72}}, {Texto: "Ana", Rect: rect},
	}})
	if err != nil {
		t.Fatal(err)
	}
	r, err = reabrir(t, out).BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"Ana"}})
	if err != nil || len(r.Coincidencias) != 1 || len(r.SinTexto) != 0 {
		t.Fatalf("con su capa: %+v, %v", r, err)
	}
	z := r.Coincidencias[0].Zonas[0]
	if z[0] > rect[0] || z[1] > rect[1] || z[2] < rect[2] || z[3] < rect[3] {
		t.Errorf("la zona %v no tapa la palabra, que está en %v", z, rect)
	}
}

func TestBuscarZonasRechazaLoImposible(t *testing.T) {
	t.Parallel()
	d := docDePrueba(t, "x")
	for _, b := range []BusquedaDeZonas{{}, {Textos: []string{"  "}}, {Patrones: []string{"horoscopo"}}, {Textos: slices.Repeat([]string{"a"}, maxTextosABuscar+1)}} {
		if _, err := d.BuscarZonasPDF(b); err == nil {
			t.Errorf("se buscó %+v", b)
		}
	}
	muchas := paginaConTexto(t, "BT /F1 1 Tf 5 50 Td ("+strings.Repeat("a ", maxAreasPorPagina+5)+") Tj ET")
	if r, err := muchas.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"a"}}); err != nil || !r.HayMas || len(r.Coincidencias) != maxAreasPorPagina {
		t.Errorf("con más de las que caben: %d, hay más: %v, %v", len(r.Coincidencias), r.HayMas, err)
	}
}

// Un formulario que se incluye a sí mismo es un PDF inválido y aquí no se pinta más
// que una vez, pero PDFium lo repite cada vez más pequeño: tras censurar no puede
// quedar ninguna de esas copias.
func TestCensurarUnFormularioQueSeIncluye(t *testing.T) {
	t.Parallel()
	forma := func(otro string) string {
		c := "BT /F1 12 Tf (Ana Ruiz) Tj ET 0.5 0 0 0.5 0 0 cm /" + otro + " Do"
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 -10 100 100] /Length %d /Resources << "+
			"/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> /XObject << /%s %d 0 R >> >> >>\nstream\n%s\nendstream", len(c), otro, map[string]int{"X0": 5, "X1": 6}[otro], c)
	}
	d, err := LeerPDF(pdfConContenido(t, "1 0 0 1 10 50 cm /X0 Do", "/Resources << /XObject << /X0 5 0 R >> >>", forma("X1"), forma("X0")))
	if err != nil {
		t.Fatal(err)
	}
	_, limpio := censurarLoEncontrado(t, d, BusquedaDeZonas{Textos: []string{"Ana Ruiz"}})
	for num := 1; num <= limpio.maxObjeto(); num++ {
		if st, ok := limpio.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			if datos, _ := limpio.datosDeFlujo(st); strings.Contains(string(datos), "Ruiz") {
				t.Errorf("el objeto %d sigue diciendo %q", num, datos)
			}
		}
	}
}

// Lo que se ve y no se puede leer se avisa: quien censura tiene que saber qué páginas
// mirar a mano. Una hoja en blanco, un texto corriente y una foto en un texto, no.
func TestBuscarZonasAvisaDeLoQueNoSePuedeLeer(t *testing.T) {
	t.Parallel()
	const letra = "/F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"
	imagen := "<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n0\nendstream"
	recursos := "/Resources << /Font << " + letra + " /F2 << /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] " +
		"/FirstChar 1 /LastChar 2 /Widths [1 1] /CharProcs << /g1 6 0 R /g2 6 0 R >> /Encoding << /Differences [1 /g1 /g2] >> >> >> /XObject << /I 5 0 R >> >>"
	trazo := "<< /Length 24 >>\nstream\n1 0 d0 0 0 .5 .5 re f    \nendstream"
	texto := "BT /F1 4 Tf 5 50 Td (con Ana Ruiz y otros) Tj ET "
	largo := texto + strings.Repeat("BT /F1 4 Tf 5 40 Td (con Ana Ruiz y otros) Tj ET ", 12)
	for _, c := range []struct {
		nombre, contenido string
		avisa             bool
	}{
		{"en blanco", "q Q", false},
		{"con texto", texto, false},
		{"en trazos", "10 10 m 20 40 l 30 10 l f", true},
		{"solo imagen", "q 30 0 0 30 10 10 cm /I Do Q", true},
		{"texto con una foto", texto + "q 30 0 0 30 10 10 cm /I Do Q", false},
		{"escaneo con su numeración", texto + "q 90 0 0 90 5 5 cm /I Do Q", true},
		{"texto sobre un fondo", "q 100 0 0 100 0 0 cm /I Do Q " + largo, false},
		{"letra sin caracteres", texto + "BT /F2 10 Tf 5 20 Td (\\001\\002\\001\\002) Tj ET", true},
	} {
		d, err := LeerPDF(pdfConContenido(t, c.contenido, recursos, imagen, trazo))
		if err != nil {
			t.Fatal(err)
		}
		r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"Ana"}})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(r.SinTexto) == 1; got != c.avisa {
			t.Errorf("%s: avisa %t, quería %t (%+v)", c.nombre, got, c.avisa, r.Coincidencias)
		}
	}
}

// Letras que no son las de un texto corriente: dónde caen y cuántas zonas dan.
func TestBuscarZonasConOtrasLetras(t *testing.T) {
	t.Parallel()
	recursos := "/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> " +
		"/Ancha << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 5 0 R >> " +
		"/T3 << /Type /Font /Subtype /Type3 /FontBBox [0 0 100 200] /FontMatrix [.001 0 0 .001 0 0] /FirstChar 65 /LastChar 66 " +
		"/Widths [100 100] /CharProcs << /A 6 0 R /B 6 0 R >> /Encoding << /Differences [65 /A /B] >> >> " +
		"/V << /Type /Font /Subtype /Type0 /BaseFont /HeiseiMin-W3 /Encoding /UniJIS-UTF16-V /DescendantFonts [<< /Type /Font " +
		"/Subtype /CIDFontType0 /BaseFont /HeiseiMin-W3 /CIDSystemInfo << /Registry (Adobe) /Ordering (Japan1) /Supplement 2 >> >>] >> >> >>"
	cmap := "begincmap 1 begincodespacerange <00> <FF> endcodespacerange 1 beginbfrange <21> <7E> <FF01> endbfrange endcmap"
	extras := []string{
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cmap), cmap),
		"<< /Length 24 >>\nstream\n100 0 d0 0 0 80 150 re f\nendstream",
	}
	for _, c := range []struct {
		nombre, contenido, busca string
		zonas                    int
		dentro                   [4]float64 // donde tiene que caber todo
		alto                     float64    // el de la primera, como mucho
	}{
		{"de ancho completo", "BT /Ancha 6 Tf 5 50 Td (Ana) Tj ET", "Ana", 1, [4]float64{5, 49, 20, 55}, 6},
		{"escrito al revés de como se ve", "BT /F1 6 Tf 5 40 Td (y otros) Tj 0 10 Td (con Ana) Tj ET", "Ana", 1, [4]float64{15, 49, 35, 55}, 6},
		{"tipo 3 con su escala", "BT /T3 40 Tf 5 50 Td (ABAB) Tj ET", "ABAB", 1, [4]float64{5, 48, 21, 58}, 8},
		{"inclinado, una por letra", "BT /F1 6 Tf .7071 .7071 -.7071 .7071 20 20 Tm (Ana) Tj ET", "Ana", 3, [4]float64{15, 18, 32, 32}, 8},
		{"en vertical", "BT /V 10 Tf 50 80 Td <67714EAC5E02> Tj ET", "東京", 1, [4]float64{45, 60, 55, 80}, 20},
	} {
		d, err := LeerPDF(pdfConContenido(t, c.contenido, recursos, extras...))
		if err != nil {
			t.Fatal(err)
		}
		r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{c.busca}})
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Coincidencias) != 1 || len(r.Coincidencias[0].Zonas) != c.zonas {
			t.Errorf("%s: %+v; quería una aparición con %d zonas", c.nombre, r.Coincidencias, c.zonas)
			continue
		}
		for _, z := range r.Coincidencias[0].Zonas {
			if z[0] < c.dentro[0] || z[1] < c.dentro[1] || z[2] > c.dentro[2] || z[3] > c.dentro[3] {
				t.Errorf("%s: la zona %.2f se sale de %v", c.nombre, z, c.dentro)
			}
		}
		if z := r.Coincidencias[0].Zonas[0]; z[3]-z[1] > c.alto || z[3]-z[1] < c.alto/3 {
			t.Errorf("%s: la zona %.2f mide %.1f de alto; como mucho %g", c.nombre, z, z[3]-z[1], c.alto)
		}
	}
}

// Lo que dice un comentario o un marcador también sale si se pide, con las mismas reglas que el
// texto; sin pedirlo, nada cambia.
func TestBuscarEnComentariosYMarcadores(t *testing.T) {
	t.Parallel()
	d := docConIndice(t, "",
		`<< /Type /Outlines /First 7 0 R /Last 8 0 R /Count 2 >>`,
		`<< /Title (Portada) /Parent 6 0 R /Next 8 0 R /Dest [3 0 R /Fit] >>`,
		`<< /Title (El Plazo) /Parent 6 0 R /Prev 7 0 R /Dest [5 0 R /Fit] >>`)
	d = comentado(
		t, d,
		Anotacion{Tipo: AnotNota, Pagina: 1, Rect: [4]float64{10, 10, 30, 30}, Texto: "nada"},
		Anotacion{Tipo: AnotNota, Pagina: 1, Rect: [4]float64{40, 10, 60, 30}, Texto: "¿Y el plazo? El plazo, digo, y los plazos"},
		Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{5, 40, 95, 70}, Texto: "plazo a la vista"},
	)
	buscar := func(b BusquedaDeZonas) string {
		b.Textos = []string{"Plazo"}
		r, err := d.BuscarZonasPDF(b)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(r.Coincidencias))
		for _, z := range r.Coincidencias {
			que := "texto"
			switch {
			case z.Comentario != nil:
				que = fmt.Sprint("comentario ", *z.Comentario)
			case z.Marcador != nil:
				que = fmt.Sprint("marcador ", *z.Marcador)
			}
			out = append(out, fmt.Sprintf("%d %s %s|%s|%s %d", z.Pagina, que, z.Antes, z.Texto, z.Despues, len(z.Zonas)))
		}
		return strings.Join(out, "; ")
	}
	for _, c := range []struct {
		b      BusquedaDeZonas
		quiero string
	}{
		{BusquedaDeZonas{}, "0 texto |plazo| 1"},
		{BusquedaDeZonas{Comentarios: true}, "0 texto |plazo| 1; 1 comentario 2 |plazo| 1"},
		{BusquedaDeZonas{Marcadores: true}, "0 texto |plazo| 1; 2 marcador 1 |Plazo| 0"},
		{
			BusquedaDeZonas{Comentarios: true, Marcadores: true, Contexto: true},
			"0 texto |plazo| a la vista 1; 1 comentario 2 ¿Y el |plazo|? El plazo, digo, y los plazos 1; 2 marcador 1 El |Plazo| 0",
		},
		{BusquedaDeZonas{Comentarios: true, Marcadores: true, DistinguirMayusculas: true}, "2 marcador 1 |Plazo| 0"},
	} {
		if got := buscar(c.b); got != c.quiero {
			t.Errorf("%+v:\n%s\nquería\n%s", c.b, got, c.quiero)
		}
	}
	r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"plazo"}, Comentarios: true})
	if err != nil || r.Coincidencias[1].Zonas[0] != d.AnotacionesDelDocumento()[2].Rect {
		t.Errorf("el comentario se marca en %+v (%v)", r.Coincidencias, err)
	}
	if r, _ := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"los plazo"}, Comentarios: true, PalabraEntera: true}); len(r.Coincidencias) != 0 {
		t.Errorf("con palabra entera sale %+v", r.Coincidencias)
	}
}

// El texto de un cuadro que sus letras no enseñan (vienen de otro dibujo) sale por el comentario.
func TestBuscarEnUnCuadroQueNoSeLee(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "BT /F1 6 Tf 5 50 Td (El plazo) Tj ET",
		`/Annots [5 0 R 7 0 R] /Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>`,
		`<< /Type /Annot /Subtype /FreeText /Rect [10 5 60 25] /F 4 /Contents (plazo) /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 50 20] /Length 24 >>\nstream\n0 1 0 rg 0 0 50 20 re f \nendstream",
		`<< /Type /Annot /Subtype /Text /Rect [10 30 10 30] /Contents (otro plazo) >>`))
	r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"plazo"}, Comentarios: true})
	if err != nil || len(r.Coincidencias) != 3 || r.Coincidencias[0].Comentario != nil || r.Coincidencias[1].Comentario == nil {
		t.Fatalf("%+v, %v", r.Coincidencias, err)
	}
	if len(r.Coincidencias[1].Zonas) != 1 || len(r.Coincidencias[2].Zonas) != 0 {
		t.Errorf("uno que no ocupa nada se marca: %+v", r.Coincidencias)
	}
}

// Lo que dice un resaltado sale aunque el texto que tiene debajo también lo diga, y aunque esté
// escrito con letras de ancho completo o con ligaduras.
func TestBuscarEnUnComentarioSobreElTexto(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaConTexto(t, "BT /F1 6 Tf 5 50 Td (El plazo) Tj ET"),
		Anotacion{Tipo: AnotResaltado, Rect: [4]float64{0, 40, 60, 60}, Texto: "¿Este ﬁn de ｐｌａｚｏ?"})
	r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"plazo"}, Comentarios: true})
	if err != nil || len(r.Coincidencias) != 2 || r.Coincidencias[1].Comentario == nil {
		t.Errorf("%+v, %v", r.Coincidencias, err)
	}
	if r, err = d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"fin de plazo"}, Comentarios: true}); err != nil || len(r.Coincidencias) != 1 {
		t.Errorf("con otras letras: %+v, %v", r.Coincidencias, err)
	}
}

func TestContextoDe(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("vocablos ", 8)
	for _, c := range []struct{ texto, antes, despues string }{
		{"uno X dos", "uno ", " dos"},
		{largo + "X " + largo, strings.Repeat("vocablos ", 4), strings.Repeat(" vocablos", 4)},
		{strings.Repeat("a", 60) + "X" + strings.Repeat("b", 60), strings.Repeat("a", 40), strings.Repeat("b", 40)},
		{"X", "", ""},
	} {
		rs := []rune(c.texto)
		k := slices.Index(rs, 'X')
		antes, despues := contextoDe(rs, k, k+1)
		if antes != c.antes || despues != c.despues {
			t.Errorf("%q: %q y %q", c.texto, antes, despues)
		}
	}
}
