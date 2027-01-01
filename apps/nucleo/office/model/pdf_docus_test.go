// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// pdfDocus es el PDF de ese HTML, conforme, y las palabras de cada página.
func pdfDocus(t *testing.T, html string) (doc *PDFDoc, texto []string, inf InformePDF) {
	t.Helper()
	datos, inf, err := ExportPDFAccesible(KindDocument, "El título", "es", stateWithContent(t, "doc:html", html))
	if err != nil {
		t.Fatal(err)
	}
	if errs := uacheck.Verificar(datos); len(errs) > 0 {
		t.Errorf("PDF/UA: %v", errs)
	}
	if doc, err = LeerPDF(datos); err != nil {
		t.Fatal(err)
	}
	texto = textoDePDF(t, datos)
	for i := range texto {
		texto[i] = strings.Join(strings.Fields(texto[i]), " ")
	}
	return doc, texto, inf
}

func igualPaginas(t *testing.T, texto []string, quiero ...string) {
	t.Helper()
	if !slices.Equal(texto, quiero) {
		t.Errorf("páginas:\n%q\nquería:\n%q", texto, quiero)
	}
}

const (
	paginaA4  = `<div data-sytue-page="" data-width="794" data-height="1123" data-margins="96 96 96 96"></div>`
	saltoHTML = `<div data-page-break="" contenteditable="false"></div>`
)

// Cada sección de los vectores sale en su papel, con el encabezado y el pie que le tocan a cada página y
// su número en su formato.
func TestElPDFDeLasSeccionesDeLosVectores(t *testing.T) {
	t.Parallel()
	const tres = `<p>x</p>` + saltoHTML + `<p>x</p>` + saltoHTML + `<p>x</p>` // así hay primera, impar y par
	const marca = `<div ` + atrHoja + `=`
	for _, c := range leerVectoresHojas(t).Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			html := c.HTML
			if strings.Count(html, marca) == len(c.Secciones)-1 { // si no, la hay donde no es de nadie
				html = strings.ReplaceAll(html, marca, tres+marca)
			}
			doc, texto, _ := pdfDocus(t, html+tres)
			x := parseHTMLDoc(c.HTML, true)
			i, numero := 0, max(x.comienzoDe(0), 1)
			for k, s := range c.Secciones {
				impar := numero%2 == 1
				if s.Desde != nil { // la que vuelve a contar elige su número: manda la cara de la hoja
					numero, impar = *s.Desde, i%2 == 0
				}
				if s.Salto != nil && (*s.Salto == saltoImpar && !impar || *s.Salto == saltoPar && impar) {
					if texto[i] != "" {
						t.Errorf("la página %d debía ir en blanco: %q", i+1, texto[i])
					}
					i++
					if s.Desde == nil {
						numero++
					}
				}
				for n := range 3 {
					p, err := doc.Pagina(i)
					if err != nil {
						t.Fatal(err)
					}
					if !cerca(p.Ancho, s.Papel[0]*0.75) || !cerca(p.Alto, s.Papel[1]*0.75) {
						t.Errorf("sección %d: la página %d mide %v×%v", k, i+1, p.Ancho, p.Alto)
					}
					quiero := "x"
					if n == 0 {
						quiero = strings.TrimSpace(s.Texto + " x")
					}
					for clase, v := range [2]vectorDeRegion{s.Encabezado, s.Pie} {
						cual := v.Impar
						switch {
						case n == 0 && v.Distinta:
							cual = v.Primera
						case numero%2 == 0:
							cual = v.Par
						}
						if cual == nil {
							continue
						}
						texto := *cual
						for _, r := range x.regionDe(k, clase, n == 0, numero%2 == 0).runs {
							if r.field == "PAGE" { // en los vectores, un campo va solo
								f := numeracion.LeerPagina(r.pagina)
								f.Desde = 1
								texto = f.Escrito(numero)
							}
						}
						quiero = strings.TrimSpace(quiero + " " + texto)
					}
					if texto[i] != quiero {
						t.Errorf("sección %d, página %d: %q, quería %q", k, i+1, texto[i], quiero)
					}
					i++
					numero++
				}
			}
			if doc.NumPaginas() != i {
				t.Errorf("%d páginas, quería %d", doc.NumPaginas(), i)
			}
		})
	}
}

// El campo dice la página en su formato, o la página y cuántas hay; el título del documento no se
// imprime, que en la página no está.
func TestLosNumerosDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	_, texto, _ := pdfDocus(t, paginaA4+`<div data-doc-footer=""><span data-page-field="lower-roman 3">iii</span></div><h1>Prólogo</h1>`+saltoHTML+`<p>sigue</p>`+
		hojaDePrueba(saltoPagina, ` data-desde="1"`)+regionHTML(clPie, varNormal, false, `<span data-page-field="">Página 1 de 9</span>`)+`<p>cuerpo</p>`+saltoHTML+`<p>fin</p>`+hojaDePrueba(saltoPagina, ` data-desde="70"`)+`<p>anexo</p>`)
	igualPaginas(t, texto, "Prólogo iii", "sigue iv", "cuerpo Página 1 de 5", "fin Página 2 de 5", "anexo Página 70")
}

// Las notas al pie van en la página que las llama; las finales, detrás del texto. Lo que no llama nadie
// se queda donde estaba.
func TestLasNotasDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	llamada := func(n, resto string) string {
		return `<sup data-footnote-ref="` + n + `"` + resto + `><a href="#fn-` + n + `">` + n + `</a></sup>`
	}
	_, texto, _ := pdfDocus(t, paginaA4+`<p>uno`+llamada("2", "")+`</p>`+saltoHTML+
		`<table><tr><td>dos`+llamada("1", "")+llamada("3", ` data-note-class="endnote"`)+`</td></tr></table>`+saltoHTML+`<p>tres`+llamada("1", "")+`</p>`+
		`<section data-footnotes><hr><ol><li id="fn-1">primera</li><li id="fn-2">segunda</li><li id="fn-3">final</li><li id="fn-4">suelta</li></ol></section>`)
	igualPaginas(t, texto, "uno2 2. segunda", "dos13 1. primera", "tres1 1. suelta 3. final")
}

// Los saltos de página de un párrafo, como los de Word; los títulos de una tabla, en cada página; y un
// salto seguido de una sección, uno solo.
func TestLosSaltosDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	_, texto, _ := pdfDocus(t, paginaA4+`<p style="break-after:page">a</p><p>b</p><h2 style="page-break-before:always">c</h2>`+saltoHTML+saltoHTML+`<p>d</p>`+
		saltoHTML+hojaDePrueba(saltoPagina, "")+`<p>e</p>`)
	igualPaginas(t, texto, "a", "b", "c", "", "d", "e")

	var tabla strings.Builder
	tabla.WriteString(paginaA4 + `<table><thead><tr><th>Título</th></tr></thead><tbody>`)
	for i := range 60 {
		fmt.Fprintf(&tabla, `<tr><td>f%d</td></tr>`, i)
	}
	_, texto, _ = pdfDocus(t, tabla.String()+`</tbody></table>`)
	if len(texto) != 3 {
		t.Fatalf("%d páginas", len(texto))
	}
	for i, p := range texto {
		if !strings.HasPrefix(p, "Título f") || i == 0 && !strings.HasPrefix(p, "Título f0 ") {
			t.Errorf("la página %d empieza por %.20q", i+1, p)
		}
	}
}

// En una página de serie caben 38 renglones de 24 px, los de la web; y en la que tiene nota, los que deja.
func TestLosRenglonesDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	html := paginaA4 + `<div>` + strings.TrimSuffix(strings.Repeat(`r<br>`, 80), `<br>`) + `</div>`
	_, texto, _ := pdfDocus(t, html)
	igualPaginas(t, texto, strings.TrimSpace(strings.Repeat("r ", 38)), strings.TrimSpace(strings.Repeat("r ", 38)), "r r r r")
	_, texto, _ = pdfDocus(t, strings.Replace(html, "r<br>", `r<sup data-footnote-ref="1"><a href="#fn-1">1</a></sup><br>`, 1)+
		`<section data-footnotes><ol><li id="fn-1">nota</li></ol></section>`)
	if n := strings.Count(texto[0], "r"); n != 37 { // 24 px de la nota y 17 de su raya, donde había 19 sueltos
		t.Errorf("con la nota caben %d", n)
	}
}

// El color del papel, el borde y la marca de agua están en su sitio, detrás del texto.
func TestElPapelDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	const m = `<div data-sytue-page="" data-width="400" data-height="600" data-margins="80 80 80 80" data-color="#FFEEDD"></div>` +
		`<div data-sytue-page-border data-style="solid" data-width="4" data-color="#0000FF"></div>`
	pinta := func(html string) func(x, y int) [3]uint8 {
		doc, _, _ := pdfDocus(t, html)
		img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
		if err != nil {
			t.Fatal(err)
		}
		return func(x, y int) [3]uint8 { c := img.RGBAAt(x, y); return [3]uint8{c.R, c.G, c.B} }
	}
	papel, azul := [3]uint8{0xFF, 0xEE, 0xDD}, [3]uint8{0, 0, 0xFF}
	px := pinta(m + `<p>hola</p>`)
	for _, c := range []struct {
		x, y   int
		quiero [3]uint8
	}{{5, 5, papel}, {42, 300, azul}, {357, 300, azul}, {200, 42, azul}, {200, 557, azul}, {200, 300, papel}, {38, 300, papel}} {
		if hay := px(c.x, c.y); hay != c.quiero {
			t.Errorf("en (%d, %d) hay %v, quería %v", c.x, c.y, hay, c.quiero)
		}
	}
	// La marca, girada: hay tinta hacia arriba a la derecha y no hacia arriba a la izquierda.
	px = pinta(m + `<div data-sytue-watermark data-kind="text" data-color="#000000" data-opacity="0.5" data-size="200" data-diagonal="1" data-text="IIIII"></div><p>hola</p>`)
	tinta := func(x0, x1, y0, y1 int) (n int) {
		for x := x0; x < x1; x++ {
			for y := y0; y < y1; y++ {
				if px(x, y) != papel {
					n++
				}
			}
		}
		return n
	}
	if a, b := tinta(235, 300, 200, 265), tinta(100, 165, 200, 265); a < 100 || b != 0 {
		t.Errorf("la marca de agua deja %d px a la derecha y %d a la izquierda", a, b)
	}
}

// Una imagen va en su renglón, encogida si no cabe en la página; la que no se puede incrustar se cuenta
// una vez aunque se repita en cada página, y se dice cuál era.
func TestLasImagenesDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	img := func(atrs string) string { return `<img src="` + pngValido(t) + `" ` + atrs + `>` }
	doc, texto, inf := pdfDocus(t, paginaA4+`<div data-doc-header=""><img src="https://example.invalid/x.png" alt="Escudo"></div><p>a `+img(`width="20" height="20" alt="punto"`)+` b</p>`+
		`<p>`+img(`width="2000" height="4000" alt="cartel"`)+`</p>`+saltoHTML+`<p>c</p>`)
	igualPaginas(t, texto, "a b [Escudo]", "[Escudo]", "c [Escudo]")
	if inf.ImagenesPerdidas != 1 || inf.ImagenesSinAlt != 0 {
		t.Errorf("informe: %+v", inf)
	}
	for i := range 3 {
		if p, _ := doc.Pagina(i); !cerca(p.Alto, 1123*0.75) {
			t.Errorf("la página %d mide %v", i+1, p.Alto)
		}
	}
}

// Un cuadro de texto sale en su sitio, con su borde y su fondo, y el texto lo rodea; lo mismo una imagen
// a un lado.
func TestLosCuadrosDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	doc, texto, _ := pdfDocus(t, pagina+cuadroHTML(`float:right;width:200px;margin-left:16px;border:4px solid #0000ff;background-color:#ffff00;padding:20px;`, `<p>dentro</p>`)+
		`<p>`+strings.Repeat("palabra ", 30)+`</p>`)
	igualPaginas(t, texto, "dentro "+strings.TrimSpace(strings.Repeat("palabra ", 30)))
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
	if err != nil {
		t.Fatal(err)
	}
	// El cuadro va de 250 a 450 y de 50 a 122: 24 px de renglón, 40 de relleno y 8 de borde.
	azul, amarillo, blanco := [3]uint8{0, 0, 0xFF}, [3]uint8{0xFF, 0xFF, 0}, [3]uint8{0xFF, 0xFF, 0xFF}
	for _, c := range []struct {
		x, y   int
		quiero [3]uint8
	}{
		{252, 90, azul},
		{447, 90, azul},
		{350, 52, azul},
		{350, 119, azul},
		{260, 90, amarillo},
		{440, 60, amarillo},
		{350, 112, amarillo},
		{247, 90, blanco},
		{452, 90, blanco},
		{350, 48, blanco},
		{240, 60, blanco},
	} {
		if p := img.RGBAAt(c.x, c.y); [3]uint8{p.R, p.G, p.B} != c.quiero {
			t.Errorf("en (%d, %d) hay %v, quería %v", c.x, c.y, p, c.quiero)
		}
	}
	tinta := func(x0, x1, y0, y1 int) (n int) {
		for x := x0; x < x1; x++ {
			for y := y0; y < y1; y++ {
				if p := img.RGBAAt(x, y); p.R < 100 && p.B < 100 {
					n++
				}
			}
		}
		return n
	}
	if al, debajo := tinta(50, 234, 50, 120), tinta(250, 450, 125, 200); al < 100 || debajo < 100 {
		t.Errorf("al lado hay %d px de texto y debajo %d", al, debajo)
	}

	// El que no cabe se lleva a la página siguiente el texto que lo rodea.
	largo := strings.TrimSuffix(strings.Repeat(`r<br>`, 11), `<br>`)
	_, texto, _ = pdfDocus(t, pagina+`<p>`+largo+`</p>`+cuadroHTML(cuadroDeSerie, `<p>uno</p><p>dos</p>`)+`<p>al lado</p>`)
	igualPaginas(t, texto, strings.TrimSpace(strings.Repeat("r ", 11)), "uno dos al lado")

	// Vacío, con su tabla, su raya y su lista: sale lo que lleva.
	_, texto, _ = pdfDocus(t, pagina+cuadroHTML(cuadroDeSerie, ``)+cuadroHTML(cuadroDeSerie, `<h2>T</h2><hr><ul><li>u</li></ul><table><tr><td>c</td></tr></table>`)+`<p>fin</p>`)
	igualPaginas(t, texto, "T • u c fin")
}

// Lo que se pone a un párrafo: borde y relleno por lados, versalitas, espaciado, e ir a un punto.
func TestElAspectoDeLosParrafosDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	doc, texto, _ := pdfDocus(t, pagina+`<p style="border-left:4px solid #0000ff;background-color:#ffff00;padding:10px 20px 30px;margin:0 0 0 40px">a<br>b</p>`+
		`<p><span style="font-variant:small-caps">Straße</span></p>`)
	igualPaginas(t, texto, "a b STRASSE")
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
	if err != nil {
		t.Fatal(err)
	}
	// De 90 a 450, y de alto 48 de sus dos renglones más 40 de relleno.
	azul, amarillo, blanco := [3]uint8{0, 0, 0xFF}, [3]uint8{0xFF, 0xFF, 0}, [3]uint8{0xFF, 0xFF, 0xFF}
	for _, c := range []struct {
		x, y   int
		quiero [3]uint8
	}{
		{88, 90, blanco},
		{92, 52, azul},
		{92, 136, azul},
		{100, 90, amarillo},
		{448, 52, amarillo},
		{300, 136, amarillo},
		{300, 140, blanco},
		{452, 90, blanco},
	} {
		if p := img.RGBAAt(c.x, c.y); [3]uint8{p.R, p.G, p.B} != c.quiero {
			t.Errorf("en (%d, %d) hay %v, quería %v", c.x, c.y, p, c.quiero)
		}
	}
}

// El borde de un tramo lo rodea entero, aunque lleve varios formatos dentro, y fuera de él no hay.
func TestElBordeDeUnTramoEnElPDFDeDocus(t *testing.T) {
	t.Parallel()
	doc, texto, _ := pdfDocus(t, `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`+
		`<p>uno <span style="border:2px solid #0000ff">dos <b>y</b> tres</span> fin</p>`)
	igualPaginas(t, texto, "uno dos y tres fin")
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
	if err != nil {
		t.Fatal(err)
	}
	// Con un solo recuadro, un renglón de píxeles a media altura lo corta dos veces.
	azul := func(y int) (veces int) {
		dentro := false
		for x := range img.Bounds().Dx() {
			p := img.RGBAAt(x, y)
			es := p.B > 200 && p.R < 100
			if es && !dentro {
				veces++
			}
			dentro = es
		}
		return veces
	}
	maximo, lineas := 0, 0
	for y := range img.Bounds().Dy() {
		n := azul(y)
		maximo = max(maximo, n)
		if n > 0 {
			lineas++
		}
	}
	if maximo != 2 || lineas < 40 {
		t.Errorf("el recuadro corta %d veces y ocupa %d renglones de píxeles", maximo, lineas)
	}
}

// Los enlaces a un punto del documento llevan a él, y los que no apuntan a nada son texto. Los títulos
// salen en el panel de marcadores.
func TestLosEnlacesInternosDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	datos, _, err := ExportPDFAccesible(KindDocument, "T", "es", stateWithContent(t, "doc:html",
		`<nav data-toc=""><ul><li><a href="#h-1">Uno</a></li><li><a href="#celda">Celda</a></li><li><a href="#roto">Roto</a></li></ul></nav>`+
			`<h1 id="h-1">Uno</h1><table><tr><td><p id="celda">c</p></td></tr></table>`))
	if err != nil {
		t.Fatal(err)
	}
	if faltas := uacheck.Verificar(datos); len(faltas) > 0 {
		t.Error("PDF/UA:", faltas)
	}
	s := string(datos)
	if n := strings.Count(s, "/Subtype /Link"); n != 2 {
		t.Errorf("hay %d enlaces", n)
	}
	for _, quiero := range []string{"/Contents (Uno)", "/Contents (Celda)", "/Title (Uno)"} {
		if !strings.Contains(s, quiero) {
			t.Error("falta", quiero)
		}
	}
	if n := strings.Count(s, "/Dest ["); n != 3 {
		t.Errorf("hay %d destinos", n)
	}
}

// Una ecuación en el renglón va dibujada, del tamaño y del color del texto y sobre su línea base.
func TestLaEcuacionEnElRenglonDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	roja := func(html string) (x0, y0, x1, y1 int) {
		doc, _, _ := pdfDocus(t, pagina+html)
		img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
		if err != nil {
			t.Fatal(err)
		}
		x0, y0 = 1<<30, 1<<30
		for x := range img.Rect.Dx() {
			for y := range img.Rect.Dy() {
				if p := img.RGBAAt(x, y); p.R > 180 && p.G < 90 && p.B < 90 {
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
		}
		return x0, y0, x1, y1
	}
	ec := func(latex, css string) string {
		return `<p>x<span data-sytue-eq="` + latex + `" contenteditable="false" style="color:#ff0000;` + css + `">leída</span>x</p>`
	}
	letra := func(css string) string { return `<p>x<span style="color:#ff0000;` + css + `">H</span>x</p>` }
	_, _, _, base := roja(letra(""))
	x0, y0, x1, y1 := roja(ec("H", ""))
	if x1 <= x0 || max(base-y1, y1-base) > 3 {
		t.Errorf("la H de la ecuación acaba en %d y la del texto en %d", y1, base)
	}
	// Un quebrado sube y baja de la línea base, y uno más grande ocupa más.
	_, arriba, _, abajo := roja(ec(`\frac{H}{H}`, ""))
	if abajo <= base+8 || abajo-arriba < (y1-y0)*3/2 {
		t.Errorf("el quebrado va de %d a %d, y la línea base está en %d", arriba, abajo, base)
	}
	if _, a, _, b := roja(ec("H", "font-size:24pt")); b-a < (y1-y0)*3/2 {
		t.Errorf("a 24 puntos mide %d y a 12, %d", b-a, y1-y0)
	}
}

// Una tabla dentro de una celda es otra tabla, a su medida y con el aspecto de la celda, y una regla y un
// cuadro de texto salen también.
func TestLasTablasDentroDeOtrasEnElPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	const tabla = `<table style="width:100%"><tr><td style="width:50%"><p>fuera</p>` +
		`<table style="width:50%"><tr><td style="background-color:#ff0000">a</td><td>b</td></tr></table><hr>CUADRO<p>detrás</p></td><td>lado</td></tr></table>`
	html := pagina + strings.Replace(tabla, "CUADRO", cuadroHTML(cuadroDeSerie, `<p>cuadro</p>`), 1)
	doc, texto, _ := pdfDocus(t, html)
	igualPaginas(t, texto, "fuera a b cuadro detrás lado")
	datos, _, err := ExportPDFAccesible(KindDocument, "T", "es", stateWithContent(t, "doc:html", html))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(datos), "/S /Table"); n != 2 {
		t.Errorf("hay %d tablas", n)
	}
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
	if err != nil {
		t.Fatal(err)
	}
	x0, x1 := 1<<30, 0
	for x := range img.Rect.Dx() {
		for y := range img.Rect.Dy() {
			if p := img.RGBAAt(x, y); p.R > 240 && p.G < 20 && p.B < 20 {
				x0, x1 = min(x0, x), max(x1, x)
			}
		}
	}
	// La celda mide 200 px, y 183 sin sus márgenes ni sus bordes; la tabla, la mitad; y la roja, la mitad.
	if x0 < 56 || x0 > 62 || x1-x0 < 40 || x1-x0 > 50 {
		t.Errorf("la celda roja va de %d a %d", x0, x1)
	}
}

// Una tabla interior más alta que la página se parte: primero entre sus filas y, si una no cabe, entre sus
// renglones. Nada se sale de la hoja.
func TestLasTablasInterioresSePartenEntrePaginas(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	largo := func(n int) string { return strings.TrimSpace(strings.Repeat("palabra ", n)) }
	for nombre, dentro := range map[string]string{
		"filas":     strings.Repeat(`<tr><td>uno</td><td><p>palabra</p><p>palabra</p></td></tr>`, 20),
		"una fila":  `<tr><td>` + largo(60) + `</td><td><p>` + largo(20) + `</p><p style="font-size:9pt">` + largo(90) + `</p></td></tr>`,
		"combinada": `<tr><td rowspan="12">` + largo(50) + `</td><td>palabra</td></tr>` + strings.Repeat(`<tr><td>`+largo(9)+`</td></tr>`, 11),
		"tres":      `<tr><td>` + largo(9) + `<table><tr><td><div data-marco="" style="border:2px solid #ff0000;padding:8px">` + largo(5) + `</div>` + largo(90) + `</td></tr></table></td></tr>`,
	} {
		t.Run(nombre, func(t *testing.T) {
			html := pagina + `<p>antes</p><table><tr><td>` + `<table>` + dentro + `</table></td><td>lado</td></tr></table><p>fin</p>`
			doc, texto, _ := pdfDocus(t, html)
			if len(texto) < 2 {
				t.Fatalf("sale en %d páginas", len(texto))
			}
			if n, quiero := strings.Count(strings.Join(texto, " "), "palabra"), strings.Count(html, "palabra"); n != quiero {
				t.Errorf("salen %d palabras de %d", n, quiero)
			}
			for i := range texto {
				fs, err := doc.TextoDePagina(i)
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range fs {
					if f.Y < 37 || f.Y > 300-37 {
						t.Fatalf("página %d: %q a %.1f puntos de abajo", i+1, f.Texto, f.Y)
					}
				}
			}
		})
	}
}

// Las columnas van a la par, con lo que lleven dentro, y las que tienen un salto de página van seguidas.
func TestLasColumnasDelPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	columnas := func(n, dentro string) string {
		return `<div class="sytue-cols" data-cols="` + n + `" style="column-count: ` + n + `; column-gap: 2em;">` + dentro + `</div>`
	}
	tinta := func(html string) (izquierda, derecha int) {
		doc, _, _ := pdfDocus(t, pagina+html)
		img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
		if err != nil {
			t.Fatal(err)
		}
		for x := range 500 {
			for y := range 400 {
				if p := img.RGBAAt(x, y); p.R > 100 {
					continue
				}
				if x < 250 {
					izquierda++
				} else {
					derecha++
				}
			}
		}
		return izquierda, derecha
	}
	seis := `<p>` + strings.Repeat("a<br>", 5) + `a</p>`
	if i, d := tinta(columnas("2", seis)); i == 0 || i != d {
		t.Errorf("a un lado hay %d px de tinta y al otro %d", i, d)
	}
	if i, d := tinta(columnas("2", seis+`<div data-page-break=""></div>`+seis)); i == 0 || d != 0 {
		t.Errorf("con un salto dentro no van seguidas: %d y %d", i, d)
	}
	_, texto, _ := pdfDocus(t, pagina+`<p>antes</p>`+columnas("3", `<h2>T</h2><p>u</p>`+cuadroHTML(cuadroDeSerie, `<p>cuadro</p>`)+
		`<ul><li>v</li></ul><hr><table><tr><td>c</td></tr></table>`)+`<p>fin</p>`)
	igualPaginas(t, texto, "antes T u cuadro • v c fin")
}

// La imagen «cuadrada» o «estrecha» flota al lado que dice; las demás van en su renglón.
func TestLaImagenQueFlotaEnElPDFDeDocus(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="500" data-height="400" data-margins="50 50 50 50"></div>`
	for nombre, c := range map[string]struct {
		atrs string
		x0   int // dónde empieza
	}{
		"en su renglón":                 {``, 50},
		"cuadrada, a la izquierda":      {`data-wrap="square"`, 50},
		"estrecha, a la derecha":        {`data-wrap="tight" data-align="right"`, 350},
		"pegada de otro, con su estilo": {`style="float: right"`, 350},
		"arriba y abajo, en su renglón": {`data-wrap="topBottom" data-align="right"`, 50},
	} {
		t.Run(nombre, func(t *testing.T) {
			doc, _, _ := pdfDocus(t, pagina+`<p><img src="`+pngValido(t)+`" width="100" height="100" alt="x" `+c.atrs+`></p><p>`+strings.Repeat("palabra ", 30)+`</p>`)
			img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
			if err != nil {
				t.Fatal(err)
			}
			for _, x0 := range []int{50, 350} { // su único punto, el segundo de cuatro
				if p := img.RGBAAt(x0+37, 50+37); (p.R == 200 && p.G == 0) != (x0 == c.x0) {
					t.Errorf("en %d hay %v", x0, p)
				}
			}
		})
	}
}

// Un documento con listas, tablas, notas y secciones, cuadros e imágenes al azar sale entero: cada palabra, una vez.
func TestElPDFDeDocusNoPierdeNada(t *testing.T) {
	t.Parallel()
	for semilla := range uint64(40) {
		az := rand.New(rand.NewPCG(semilla, 11))
		n := 0
		var b, notas strings.Builder
		b.WriteString(`<div data-sytue-page="" data-width="500" data-height="400" data-margins="40 40 40 40"></div>`)
		palabras := func(tope int) string {
			var s strings.Builder
			for range 1 + az.IntN(tope) {
				n++
				s.WriteString("w" + strconv.Itoa(n) + "z ")
			}
			if az.IntN(5) == 0 {
				n++
				id := strconv.Itoa(n)
				clase := []string{"", ` data-note-class="endnote"`}[az.IntN(2)]
				s.WriteString(`<sup data-footnote-ref="` + id + `"` + clase + `><a href="#fn-` + id + `">*</a></sup>`)
				notas.WriteString(`<li id="fn-` + id + `">w` + id + `z</li>`)
			}
			return s.String()
		}
		for range 5 + az.IntN(25) {
			switch az.IntN(10) {
			case 0:
				b.WriteString(`<h2>` + palabras(5) + `</h2>`)
			case 1:
				b.WriteString(`<ol><li>` + palabras(20) + `<ul><li>` + palabras(9) + `</li></ul></li><li>` + palabras(3) + `</li></ol>`)
			case 2:
				b.WriteString(`<table><tr><td rowspan="2">` + palabras(8) + `</td><td>` + palabras(4) + `</td></tr><tr><td>` + palabras(3) + `</td></tr>`)
				for range az.IntN(9) {
					b.WriteString(`<tr><td><p>` + palabras(30) + `</p><p>` + palabras(200) + `</p></td><td>` + palabras(9) + `</td></tr>`)
				}
				b.WriteString(`</table>`)
			case 6:
				b.WriteString(`<table><tr><td>` + palabras(9) + `<table><tr><td>` + palabras(30) + `<hr><table><tr><td>` + palabras(5) +
					`</td></tr></table></td><td>` + palabras(9) + `</td></tr></table></td><td>` + palabras(20) + `</td></tr></table>`)
			case 3:
				b.WriteString(hojaDePrueba([]string{saltoPagina, saltoImpar, saltoPar}[az.IntN(3)], ""))
			case 4:
				b.WriteString(cuadroHTML([]string{
					cuadroDeSerie, `float:left;width:150px;margin-right:16px;padding:8px;background-color:#eeeeee;`, `width:300px;margin-left:auto;margin-right:auto;border:2px dashed #ff0000;`,
				}[az.IntN(3)], `<p>`+palabras(9)+`</p><p>`+palabras(60)+`</p>`))
			case 5:
				b.WriteString(`<p><img src="` + pngValido(t) + `" width="120" height="` + strconv.Itoa(20+az.IntN(200)) + `" alt="x" data-wrap="square" data-align="` + []string{"left", "right"}[az.IntN(2)] + `">` + palabras(40) + `</p>`)
			default:
				b.WriteString(`<p>` + palabras(90) + `</p>`)
			}
		}
		_, texto, _ := pdfDocus(t, b.String()+`<section data-footnotes><ol>`+notas.String()+`</ol></section>`)
		todo := strings.Join(texto, " ")
		for i := 1; i <= n; i++ {
			if k := strings.Count(todo, "w"+strconv.Itoa(i)+"z"); k != 1 {
				t.Fatalf("semilla %d: w%dz sale %d veces", semilla, i, k)
			}
		}
	}
}
