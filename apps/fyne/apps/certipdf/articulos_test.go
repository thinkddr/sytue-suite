// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// conArticulos son tres páginas con «Crónica», que va por dos columnas de la primera y sigue en
// la tercera, y otro sin título.
func conArticulos() []byte {
	pagina := func(suyas string) string {
		return "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /B [" + suyas + "] >>"
	}
	return pdfDeObjetos([]string{
		"<< /Type /Catalog /Pages 2 0 R /Threads [6 0 R 7 0 R] >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>",
		pagina("8 0 R 9 0 R"), pagina("11 0 R"), pagina("10 0 R"),
		"<< /Type /Thread /F 8 0 R /I << /Title (Cronica) >> >>", "<< /Type /Thread /F 11 0 R >>",
		"<< /Type /Bead /T 6 0 R /N 9 0 R /V 10 0 R /P 3 0 R /R [40 100 290 800] >>",
		"<< /Type /Bead /T 6 0 R /N 10 0 R /V 8 0 R /P 3 0 R /R [305 100 555 800] >>",
		"<< /Type /Bead /T 6 0 R /N 8 0 R /V 9 0 R /P 5 0 R /R [40 300 555 500] >>",
		"<< /Type /Bead /T 7 0 R /N 11 0 R /V 11 0 R /P 4 0 R /R [40 40 555 800] >>",
	})
}

func conPanelDeArticulos(t *testing.T, datos []byte) (*Pantalla, *panelArticulos, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, datos)
	fyne.DoAndWait(func() {
		p.abrirPanel(PanelIndice)
		p.panel.articulosP.mandos.puestos["cabeza"].(*detalles).AlPulsar()
	})
	p.panel.articulosP.leido(t, nil)
	return p, p.panel.articulosP, d, w
}

func (x *panelArticulos) leido(t *testing.T, antes *Contenido) {
	t.Helper()
	p := x.l.pant
	hasta(t, func() bool {
		return p.Contenido != antes && !p.Trabajando && x.de == p.Contenido && !x.leyendo || p.Error != ""
	})
	if !x.leida || p.Error != "" || x.fallo != "" {
		t.Fatalf("no se lee: %q %q", p.Error, x.fallo)
	}
}

func textoDeArticulos(p *Pantalla) string {
	f, es := p.franjaArticulos().(*franja)
	if !es {
		return ""
	}
	return f.texto
}

func (e *enArticulos) mando(nombre string) *Accion {
	a, _ := e.mandos.puestos[nombre].(*Accion)
	return a
}

func articulosDe(doc *motor.PDFDoc) string {
	articulos := doc.ArticulosDelDocumento()
	out := make([]string, 0, len(articulos))
	for _, a := range articulos {
		s := a.Titulo + ":"
		for _, c := range a.Cajas {
			s += fmt.Sprintf(" %d%.0f", c.Pagina, c.Rect)
		}
		out = append(out, s)
	}
	return strings.Join(out, " | ")
}

func TestSeLeeUnArticulo(t *testing.T) {
	p, x, _, w := conPanelDeArticulos(t, conArticulos())
	if hay := x.lista(); !slices.Equal(hay, []string{"Cronica 1|Zonas: 3", "Sin título 2|Zonas: 1"}) {
		t.Fatalf("la lista: %q", hay)
	}
	if c := x.mandos.puestos["cabeza"].(*detalles); c.Nombre != "Artículos 2" {
		t.Errorf("la sección se llama %q", c.Nombre)
	}
	ajuste, zoom := p.Ajuste, p.Zoom
	// seVe dice por qué zona se va, cuál se señala y si está entera a lo ancho.
	seVe := func(que, franja string, pagina int, rect Rect) {
		t.Helper()
		if hay := textoDeArticulos(p); hay != franja || !franjaDe(w, franja) {
			t.Errorf("%s: dice %q", que, hay)
		}
		h := p.hojas[pagina]
		c, d := h.cajaVista(rect), p.desplazar
		x, y := h.Position().X+float32(c.X*h.zoom), h.Position().Y+float32(c.Y*h.zoom)
		if ancho := float32(c.Ancho * h.zoom); x < d.Offset.X || x+ancho > d.Offset.X+d.Size().Width || p.Zoom != 2 && ancho != d.Size().Width-48 {
			t.Errorf("%s: la zona va de %v a %v y se ve de %v a %v", que, x, x+ancho, d.Offset.X, d.Offset.X+d.Size().Width)
		}
		if y < d.Offset.Y || y > d.Offset.Y+d.Size().Height/2 || p.PaginaActual != pagina+1 {
			t.Errorf("%s: empieza en %v y se ve desde %v, en la página %d", que, y, d.Offset.Y, p.PaginaActual)
		}
		for i, h := range p.hojas {
			if n := len(h.marcas); (n == 1) != (i == pagina) || n == 1 && h.marcas[0].Rect != rect {
				t.Errorf("%s: en la página %d se señala %+v", que, i+1, h.marcas)
			}
		}
	}
	fyne.DoAndWait(func() {
		w.Canvas().SetOnTypedKey(p.Tecla)
		w.Canvas().Focus(x.mandos.puestos["ir 0"].(*filaIndice))
		p.irSinApuntar(3)
		p.girarVista()
		x.mandos.puestos["ir 0"].(*filaIndice).AlPulsar()
	})
	e := &p.articulos
	seVe("al empezar", "Cronica · Zona 1 de 3", 0, Rect{40, 100, 290, 800})
	if w.Canvas().Focused() != fyne.Focusable(e.mando("nav.nextItem")) || !e.mando("nav.previous").Inerte || p.giro != 0 {
		t.Errorf("el foco no entra en la franja: %T", w.Canvas().Focused())
	}
	siguiente := e.mando("nav.nextItem")
	fyne.DoAndWait(func() { siguiente.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) })
	seVe("la segunda", "Cronica · Zona 2 de 3", 0, Rect{305, 100, 555, 800})
	fyne.DoAndWait(func() { siguiente.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) })
	seVe("en otra página", "Cronica · Zona 3 de 3", 2, Rect{40, 300, 555, 500})
	if !siguiente.Inerte || w.Canvas().Focused() != fyne.Focusable(siguiente) {
		t.Error("en la última sigue habiendo siguiente, o se pierde el foco")
	}
	fyne.DoAndWait(e.mando("nav.previous").AlPulsar)
	seVe("de vuelta", "Cronica · Zona 2 de 3", 0, Rect{305, 100, 555, 800})

	fyne.DoAndWait(func() { siguiente.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) })
	if e.activo() || textoDeArticulos(p) != "" || p.Ajuste != ajuste || p.Zoom != zoom || len(p.hojas[0].marcas) != 0 {
		t.Errorf("al dejarlo queda %+v, a %v", e, p.Zoom)
	}
	if w.Canvas().Focused() != fyne.Focusable(x.menuDe(t, "Cronica")) {
		t.Errorf("el foco no vuelve a la lista: %T", w.Canvas().Focused())
	}
	if len(p.rastro.atras) != 1 {
		t.Errorf("para volver hay %d saltos", len(p.rastro.atras))
	}
}

func TestSeMarcaUnArticulo(t *testing.T) {
	p, x, d, w := conPanelDeArticulos(t, conArticulos())
	antes := p.Contenido
	cambia := func(quiero string) {
		t.Helper()
		x.leido(t, antes)
		antes = p.Contenido
		if _, doc := d.ultimo(t); articulosDe(doc) != quiero {
			t.Errorf("queda %s\nse espera %s", articulosDe(doc), quiero)
		}
	}
	const cronica, otro = "Cronica: 0[40 100 290 800] 0[305 100 555 800] 2[40 300 555 500]", ": 1[40 40 555 800]"
	e := &p.articulos
	arrastra := func(i int, x, y, dx, dy float32) {
		fyne.DoAndWait(func() {
			h := p.hojas[i]
			z := float32(h.zoom)
			h.Arrastrar(fyne.NewPos((x+dx)*z, (y+dy)*z), fyne.NewDelta(dx*z, dy*z))
			h.Soltar()
		})
	}
	dice := func(quiero string) {
		t.Helper()
		if hay := strings.TrimPrefix(textoDeArticulos(p), "Arrastra sobre cada zona en el orden en que se lee. "); hay != quiero {
			t.Errorf("dice %q; se espera %q", hay, quiero)
		}
	}

	fyne.DoAndWait(func() {
		p.irSinApuntar(2)
		w.Canvas().Focus(x.mandos.puestos["poner"].(*Accion))
		x.mandos.puestos["poner"].(*Accion).AlPulsar()
	})
	dice("Zonas: 0")
	if !e.mando("guardar").Inerte || w.Canvas().Focused() != fyne.Focusable(e.mando("pagina")) {
		t.Errorf("sin zonas se deja guardar, o el foco está en %T", w.Canvas().Focused())
	}
	arrastra(1, 100, 100, 1, 1) // un clic no es una zona
	arrastra(1, 100, 100, 200, 50)
	arrastra(1, 100, 300, 200, 50)
	fyne.DoAndWait(e.mando("pagina").AlPulsar)
	dice("Zonas: 3")
	numeros := func() (r []string) {
		for _, x := range p.hojas[1].numeros {
			r = append(r, x.Texto+" "+x.Nombre)
			if o := test.WidgetRenderer(p.hojas[1]).Objects(); !slices.Contains(o, fyne.CanvasObject(x.Accion)) || x.Position() == (fyne.Position{}) != (x.Texto == "3") || min(x.Size().Width, x.Size().Height) < 24 {
				t.Errorf("el número %s no está en su zona, o es pequeño: %v %v", x.Texto, x.Position(), x.Size())
			}
		}
		return r
	}
	if hay := numeros(); !slices.Equal(hay, []string{"1 Quitar la zona 1", "2 Quitar la zona 2", "3 Quitar la zona 3"}) || len(p.hojas[1].marcas) != 3 || len(p.hojas[0].numeros) != 0 {
		t.Errorf("sobre la página: %q", hay)
	}
	fyne.DoAndWait(func() {
		n := p.hojas[1].numeros[2].Accion
		w.Canvas().Focus(n)
		n.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	})
	dice("Zonas: 2")
	if w.Canvas().Focused() != fyne.Focusable(e.mando("pagina")) {
		t.Errorf("al quitar la última el foco queda en %T", w.Canvas().Focused())
	}

	// Escape suelta la herramienta, no lo marcado.
	fyne.DoAndWait(func() { p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape}) })
	dice("Zonas: 2")
	if p.barra.Herramienta != Mano || len(numeros()) != 2 {
		t.Error("Escape no suelta la herramienta")
	}
	fyne.DoAndWait(e.mando("seguir").AlPulsar)
	if p.barra.Herramienta != MarcarArticulo || e.mando("seguir") != nil {
		t.Error("no se sigue marcando")
	}
	fyne.DoAndWait(e.mando("guardar").AlPulsar)
	responderNombre(t, w, "", " Nuevo ")
	cambia(cronica + " | " + otro + " | Nuevo: 1[100 692 300 742] 1[100 492 300 542]")
	if e.activo() || p.barra.Herramienta != Mano || w.Canvas().Focused() != fyne.Focusable(x.mandos.puestos["poner"].(*Accion)) {
		t.Errorf("al guardar no se deja de marcar, o el foco queda en %T", w.Canvas().Focused())
	}

	x.elegir(t, w, "Nuevo", "Cambiar las zonas")
	dice("Zonas: 2")
	fyne.DoAndWait(p.hojas[1].numeros[0].AlPulsar)
	fyne.DoAndWait(func() { p.irSinApuntar(3); p.Recomponer(); e.mando("pagina").AlPulsar() })
	fyne.DoAndWait(e.mando("guardar").AlPulsar)
	hasta(t, func() bool { return !e.activo() })
	cambia(cronica + " | " + otro + " | Nuevo: 1[100 492 300 542] 2[0 0 595 842]")

	x.elegir(t, w, "Sin título", "Renombrar")
	responderNombre(t, w, "", "Aviso")
	cambia(cronica + " | Aviso: 1[40 40 555 800] | Nuevo: 1[100 492 300 542] 2[0 0 595 842]")
	x.elegir(t, w, "Aviso", "Quitar el artículo")
	fyne.DoAndWait(func() { botonDeDialogo(t, w.Canvas().Overlays().Top(), "Quitar el artículo").AlPulsar() })
	cambia(cronica + " | Nuevo: 1[100 492 300 542] 2[0 0 595 842]")
	if w.Canvas().Focused() != fyne.Focusable(x.menuDe(t, "Nuevo")) {
		t.Errorf("al quitarlo el foco queda en %T", w.Canvas().Focused())
	}
	if !slices.Equal(x.lista(), []string{"Cronica 1|Zonas: 3", "Nuevo 2|Zonas: 2"}) {
		t.Errorf("la lista: %q", x.lista())
	}
}

// Lo que se hacía con uno no pasa a otro documento, ni a otras páginas, y una lista rota no lleva
// a ningún sitio.
func TestLosArticulosSeOlvidan(t *testing.T) {
	p, x, _, _ := conPanelDeArticulos(t, conArticulos())
	con := func(total, articulos int) bool {
		c := *p.Contenido
		c.Total, c.Articulos = total, articulos
		fyne.DoAndWait(func() {
			p.marcarArticulo(nil, nil)
			p.PonerContenido(&c)
		})
		return p.articulos.marcando && p.barra.Herramienta == MarcarArticulo
	}
	if !con(3, 2) || con(3, 1) || con(2, 1) {
		t.Error("se olvidan cuando no toca")
	}
	if f := x.filaDe(motor.Articulo{}, 0); f.m.Pagina != -1 || f.m.Titulo != "Sin título" {
		t.Errorf("uno sin zonas queda %+v", f)
	}

	p, _, _ = abrirDeVerdad(t, capitulos(2))
	fyne.DoAndWait(func() { p.abrirPanel(PanelIndice) })
	if p.panel.articulosP != nil {
		t.Error("la sección sale sin artículos")
	}
	fyne.DoAndWait(func() { p.panel.editarIndice(p.Contenido.Indice, nil) })
	if p.panel.articulosP == nil {
		t.Error("no sale al editar el índice")
	}
}

func TestSiNoSeGuardaSeSigueMarcando(t *testing.T) {
	p, _, _, w := conPanelDeArticulos(t, conArticulos())
	fyne.DoAndWait(func() {
		p.marcarArticulo([]motor.CajaDeArticulo{{Pagina: 9, Rect: Rect{1, 1, 9, 9}}}, nil)
		p.articulos.mando("guardar").AlPulsar()
	})
	responderNombre(t, w, "", "No cabe")
	hasta(t, func() bool { return p.Error != "" && !p.Trabajando })
	if e := &p.articulos; !e.marcando || len(e.zonas) != 1 || p.barra.Herramienta != MarcarArticulo {
		t.Errorf("queda %+v", e)
	}
	// Leer otro deja de marcar.
	fyne.DoAndWait(func() { p.panel.articulosP.mandos.puestos["ir 1"].(*filaIndice).AlPulsar() })
	if e := &p.articulos; e.marcando || len(e.zonas) != 0 || p.barra.Herramienta != Mano || textoDeArticulos(p) != "Sin título · Zona 1 de 1" {
		t.Errorf("al leer otro queda %+v", e)
	}
}

// Se lee sobre la página: de la vista en una columna se sale, y se dice.
func TestUnArticuloVuelveALaPagina(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 20})
	p := l.p
	l.leer()
	p.seguirArticulo(motor.Articulo{Titulo: "A", Cajas: []motor.CajaDeArticulo{{Pagina: 8, Rect: Rect{10, 10, 60, 60}}}}, 0)
	if p.enColumna() != nil || p.Aviso != p.t("pdf.view.reflow.leave") || p.PaginaActual != 9 {
		t.Errorf("va a la %d, y dice %q", p.PaginaActual, p.Aviso)
	}
}

// Una zona estrecha no se agranda sin fin, y al dejar de leer vuelve el zoom que había puesto a
// mano, también si es para marcar otro.
func TestElZoomDeAntesDeLeer(t *testing.T) {
	p, x, _, w := conPanelDeArticulos(t, conArticulos())
	estrecha := motor.Articulo{Titulo: "Nota", Cajas: []motor.CajaDeArticulo{{Pagina: 0, Rect: Rect{40, 100, 60, 200}}}}
	for _, deja := range []func(){p.dejarArticulo, func() { p.marcarArticulo(nil, nil) }} {
		fyne.DoAndWait(func() {
			p.Ajuste = AjusteLibre
			p.ponerZoom(0.7)
			p.seguirArticulo(estrecha, 0)
		})
		if p.Zoom != 2 {
			t.Errorf("la estrecha se ve a %v", p.Zoom)
		}
		fyne.DoAndWait(deja)
		if p.Zoom != 0.7 || p.Ajuste != AjusteLibre || p.articulos.sigue != nil {
			t.Errorf("al dejarla queda a %v y %+v", p.Zoom, p.articulos)
		}
	}
	fyne.DoAndWait(p.dejarArticulo)

	// Con el mismo título no hay nada que guardar.
	antes := p.Contenido
	x.elegir(t, w, "Cronica", "Renombrar")
	responderNombre(t, w, "Cronica", "")
	if p.Trabajando || p.Contenido != antes {
		t.Error("se guarda sin haber cambiado el título")
	}
}
