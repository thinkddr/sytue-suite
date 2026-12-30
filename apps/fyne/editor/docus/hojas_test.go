// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// parrafos son n seguidos de una línea.
func parrafos(n int) string {
	var s strings.Builder
	for i := range n {
		fmt.Fprintf(&s, "<p>Párrafo %d</p>", i+1)
	}
	return s.String()
}

func region(clase, cual, dentro string) string {
	estilo := rico.EstiloEncabezado
	if clase == rico.Pie {
		estilo = rico.EstiloPie
	}
	return `<div data-doc-` + clase + `="` + cual + `" style="` + estilo + `">` + dentro + `</div>`
}

const campoDePagina = `<span data-page-field="lower-roman 1" style="white-space:nowrap">i</span>`

// marcaDeHoja abre una sección con ese papel y esos márgenes.
func marcaDeHoja(salto string, ancho, alto int, mas string) string {
	return `<div data-sytue-hoja="` + salto + fmt.Sprintf(`" data-width="%d" data-height="%d" data-margins="96 96 96 96"`, ancho, alto) + mas +
		` contenteditable="false" style="page-break-before:always;break-before:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>`
}

// textos son los que se pintan en esa página, por orden.
func textos(f *Folio, pagina int) []string {
	h := &f.hojas[pagina]
	var out []string
	for _, o := range pintarVentana(f, fyne.NewPos(0, 0), tema.Claro, float32(h.Y), float32(h.Y+h.Alto)) {
		if t, ok := o.(*canvas.Text); ok && t.Text != "" {
			if y := t.Position().Y; y >= float32(h.Y) && y < float32(h.Y+h.Alto) {
				out = append(out, t.Text)
			}
		}
	}
	return out
}

// TestElTextoSeReparteEnHojas: nada se pinta en el hueco entre dos hojas ni en sus márgenes, y cada una
// mide lo que su papel.
func TestElTextoSeReparteEnHojas(t *testing.T) {
	f := folioCon(t, parrafos(120))
	if len(f.hojas) < 3 {
		t.Fatalf("120 párrafos caben en %d páginas", len(f.hojas))
	}
	m := f.pagina.margenes()
	for i, h := range f.hojas {
		if want := float64(i) * float64(AltoPagina+huecoHojas); math.Abs(h.Y-want) > .01 || h.Alto != float64(AltoPagina) {
			t.Errorf("la hoja %d está en %g y mide %g; se esperaba %g", i+1, h.Y, h.Alto, want)
		}
	}
	for i, c := range f.cajas {
		h := &f.hojas[f.hojaEn(c.y)]
		if y := float64(c.y + m[0]); y < h.Y+h.Arriba-.01 || y+float64(c.alto) > h.Y+h.Alto-h.Abajo+.01 {
			t.Errorf("el párrafo %d se sale de la página: %g–%g", i+1, y, y+float64(c.alto))
		}
	}
	if u, total := f.paginas(); u != 1 || total != len(f.hojas) {
		t.Errorf("la barra de estado dice %d de %d", u, total)
	}
}

// TestLosEncabezadosDeCadaPagina: cada página enseña el suyo con su número: el de la primera, el de las
// pares y, en la segunda sección, el heredado. Un clic en la copia trae el de verdad para escribir ahí.
func TestLosEncabezadosDeCadaPagina(t *testing.T) {
	cab := strings.Replace(region("header", "", "Informe "+campoDePagina), `data-doc-header=""`, `data-doc-header="" data-first-page-different=""`, 1)
	f := folioCon(t, cab+region("header", "first", "Portada")+region("header", "even", "Par "+campoDePagina)+
		parrafos(60)+marcaDeHoja("pagina", 1123, 794, ` data-desde="1"`)+parrafos(8))
	quiero := []string{"Portada", "Par ii Párrafo 30", "Informe iii Párrafo 59", "Informe i Párrafo 1"}
	if len(f.hojas) != len(quiero) {
		t.Fatalf("hay %d páginas", len(f.hojas))
	}
	for i, q := range quiero {
		if got := strings.Join(strings.Fields(strings.Join(textos(f, i), " ")), " "); !strings.HasPrefix(got, q) {
			t.Errorf("la página %d enseña «%s» y le toca «%s»", i+1, got, q)
		}
	}
	// El de verdad está en la 3; un clic en el de la 4 lo lleva allí.
	r := f.regionDePagina(3, 0)
	if r == nil || r.pagina != 2 {
		t.Fatalf("el corriente se escribe en la %+v", r)
	}
	copia := f.copiaDeBanda(3, 0)
	ox, oy := f.pag.origen()
	f.pag.Tapped(&fyne.PointEvent{Position: fyne.NewPos(ox+5, oy+copia[0].y+15)})
	if r = f.regionDePagina(3, 0); r.pagina != 3 || !f.enRegion() || f.paginaDelCursor() != 3 {
		t.Errorf("tras el clic, el cursor está en la página %d, y el encabezado, en la %d", f.paginaDelCursor()+1, r.pagina+1)
	}
	f.escribir("X")
	if f.regionDePagina(3, 0).pagina != 3 || !strings.Contains(strings.Join(textos(f, 2), " "), "X") {
		t.Error("lo escrito tiene que verse en todas las páginas que lo llevan, y el cursor, quedarse en la suya")
	}
}

// TestLasNotasVanAlPieDeSuPagina: la nota baja al pie de la página que la cita, con su raya, y un clic
// ahí escribe en ella.
func TestLasNotasVanAlPieDeSuPagina(t *testing.T) {
	f := folioCon(t, parrafos(50)+marcaDeHoja("pagina", 1123, 794, "")+"<p>Anexo</p>")
	f.mover(punto{45, 2}, false)
	f.Mandar(editor.NotaPie, "Una nota al pie.")
	h := -1
	for i := range f.hojas {
		if len(f.hojas[i].notas) > 0 {
			h = i
		}
	}
	if h < 0 || h != f.hojaEn(f.cajas[45].y) {
		t.Fatalf("la nota está en la página %d y se cita en la %d", h+1, f.hojaEn(f.cajas[45].y)+1)
	}
	n := f.hojas[h].notas[0][0]
	c := f.cajas[n]
	pie := float32(f.hojas[h].Y+f.hojas[h].Alto-f.hojas[h].Abajo) - f.papeles[0].m[0]
	if c.y+c.alto > pie+.01 || c.y < f.hojas[h].hasta {
		t.Errorf("la nota va de %g a %g; el texto acaba en %g y el margen empieza en %g", c.y, c.y+c.alto, f.hojas[h].hasta, pie)
	}
	f.mover(punto{n, 0}, false)
	if f.paginaDelCursor() != h || f.seccionDelCursor() != 0 {
		t.Errorf("la nota es de la sección que la cita: %d", f.seccionDelCursor())
	}
	if q := f.enMaqueta(30, c.y+c.alto/2); q.b != n {
		t.Errorf("un clic en la nota cae en el bloque %d y es el %d", q.b, n)
	}
}

// TestLasFlechasCruzanDePagina: ↓ en la última línea de una hoja lleva a la primera de la siguiente, y ↑
// vuelve; y no entran en los encabezados.
func TestLasFlechasCruzanDePagina(t *testing.T) {
	f := folioCon(t, region("header", "", "Arriba")+parrafos(60)+region("footer", "", "Abajo"))
	ultimo := 0
	for i, c := range f.cajas {
		if !c.aparte && f.hojaEn(c.y) == 0 {
			ultimo = i
		}
	}
	f.mover(punto{ultimo, 3}, false)
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if f.cur != (punto{ultimo + 1, 3}) || f.paginaDelCursor() != 1 {
		t.Errorf("↓ lleva a %v, en la página %d", f.cur, f.paginaDelCursor()+1)
	}
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if f.cur != (punto{ultimo, 3}) {
		t.Errorf("↑ vuelve a %v", f.cur)
	}
	f.mover(punto{1, 0}, false)
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if f.enRegion() {
		t.Error("desde el texto no se entra en el encabezado con las flechas")
	}
}

// TestLasOrdenesDeSeccion: el salto abre sección con el cursor detrás, su papel es suyo, y su
// numeración puede empezar o seguir.
func TestLasOrdenesDeSeccion(t *testing.T) {
	f := folioCon(t, `<p>uno</p><p>dos</p>`)
	f.mover(punto{1, 0}, false)
	f.Mandar(editor.SaltoDeSeccion, "impar")
	if len(f.secciones) != 2 || f.seccionDelCursor() != 1 || len(f.hojas) != 3 || !f.hojas[1].Blanca {
		t.Fatalf("%d secciones, el cursor en la %d y %d páginas", len(f.secciones), f.seccionDelCursor(), len(f.hojas))
	}
	p := f.Pagina()
	orientar(&p, true)
	p.Papel = PapelBlanco
	f.GuardarPagina(p)
	if a, b := f.papeles[0], f.papeles[1]; a.ancho != AnchoPagina || b.ancho != AltoPagina || b.x != (a.ancho-b.ancho)/2 {
		t.Errorf("solo gira la del cursor, y van centradas: %+v %+v", a, b)
	}
	if f.pagina.Apaisada || !f.Pagina().Apaisada {
		t.Error("la primera sección sigue vertical")
	}
	f.Mandar(editor.FormatoNumeroPagina, "decimal 7")
	if n := f.hojas[2].Numero; n != 7 {
		t.Errorf("empieza en %d", n)
	}
	f.Mandar(editor.FormatoNumeroPagina, "decimal sigue")
	if n := f.hojas[2].Numero; n != 3 {
		t.Errorf("sigue en %d", n)
	}
	f.Mandar(editor.InsertarEncabezado, "")
	f.escribir("A")
	if f.estadoDeSeccion() != (estadoDeSeccion{i: 0}) && f.seccionDelCursor() != 0 {
		t.Errorf("sin encabezados, se crea en la primera y se hereda: %+v", f.estadoDeSeccion())
	}
	for range len(f.hist.atras) {
		f.deshacer()
	}
	if got := f.Serializar(); got != `<p>uno</p><p>dos</p>` {
		t.Errorf("deshacerlo todo deja %s", got)
	}
}

// TestLasHojasSePintan deja, con SYTUE_CAPTURAS, el PNG de cada ancho y tema.
func TestLasHojasSePintan(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	fila := func(a, b string) string { return "<tr><td>" + a + "</td><td>" + b + "</td></tr>" }
	tabla := `<table><thead><tr><th>Partida</th><th>Importe</th></tr></thead><tbody>`
	for i := range 14 {
		tabla += fila(fmt.Sprintf("Partida %d", i+1), fmt.Sprint((i+1)*120))
	}
	tabla += "</tbody></table>"
	doc := region("header", "", "Informe trimestral · "+campoDePagina) + `<h1>Informe trimestral</h1>` + parrafos(18) + tabla +
		`<p style="background-color:#fef3c7;border:1px solid #92400e;padding:8px">` + strings.Repeat("Un párrafo sombreado que cruza de una página a otra y se cierra en cada una. ", 30) + `</p>` +
		parrafos(6) + marcaDeHoja("pagina", 1123, 794, "") + `<h2>Anexo apaisado</h2>` + parrafos(8) + region("footer", "", "")
	for _, x := range []struct {
		tema  string
		ancho float32
	}{{"claro", 1280}, {"oscuro", 1280}, {"claro", 390}} {
		tema.Elegir(x.tema)
		f := folioCon(t, doc)
		f.mover(punto{4, 2}, false)
		f.Mandar(editor.NotaPie, "Una nota al pie.")
		f.Mandar(cmdMarcaAgua, valorMarca(rico.SanearMarcaAgua(false, "BORRADOR", "", "#64748b", "0.12", "96", "1")))
		f.Mandar(cmdBorde, "solid\x1f1\x1f#64748b")
		c := software.NewCanvas()
		c.SetPadded(false)
		c.SetContent(container.NewStack(f))
		z := float32(50)
		if x.ancho < 768 {
			z = 40
		}
		f.ctx.PonerZoom(int(z))
		c.Resize(fyne.NewSize(x.ancho, f.altoPapel()*z/100+2*AireFolio))
		test.WidgetRenderer(f.pag).Refresh()
		fh, err := os.Create(filepath.Join(dir, fmt.Sprintf("docus-hojas-%s-%g.png", x.tema, x.ancho)))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(fh, c.Capture()); err != nil {
			t.Fatal(err)
		}
		_ = fh.Close()
	}
	tema.Elegir("")
}
