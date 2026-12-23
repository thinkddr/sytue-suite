// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"maps"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que se ve de «Leer en una columna»: los objetos de Fyne de las piezas que están cerca de la
// ventana. Un documento de quinientas páginas tiene montada, como mucho, una pantalla más por
// arriba y otra por abajo.

// lienzoDeColumna mide lo que todo el documento y lleva dentro solo lo montado.
type lienzoDeColumna struct {
	widget.BaseWidget
	c    *columna
	capa fyne.CanvasObject
	// punto es donde se abre el menú.
	punto *canvas.Rectangle
	objs  []fyne.CanvasObject
}

func nuevoLienzoDeColumna(c *columna) *lienzoDeColumna {
	l := &lienzoDeColumna{c: c, punto: canvas.NewRectangle(color.Transparent)}
	if ui.EsTactil() {
		l.capa = nuevaCapaDeColumna(c)
	} else {
		l.capa = nuevaCapaConRaton(c)
	}
	l.objs = []fyne.CanvasObject{l.capa, l.punto}
	l.ExtendBaseWidget(l)
	return l
}

// MinSize no pide ancho: la columna se hace al que haya.
func (l *lienzoDeColumna) MinSize() fyne.Size {
	if len(l.c.arribas) == 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(0, l.c.alto())
}

func (l *lienzoDeColumna) CreateRenderer() fyne.WidgetRenderer { return &lienzoRenderer{l} }

type lienzoRenderer struct{ l *lienzoDeColumna }

func (r *lienzoRenderer) MinSize() fyne.Size           { return r.l.MinSize() }
func (r *lienzoRenderer) Objects() []fyne.CanvasObject { return r.l.objs }
func (r *lienzoRenderer) Destroy()                     {}
func (r *lienzoRenderer) Layout(t fyne.Size)           { r.l.capa.Resize(t) }
func (r *lienzoRenderer) Refresh()                     { canvas.Refresh(r.l) }

// tinta es un color del tema para escribir sobre el papel elegido, que no es el de la interfaz.
func (c *columna) tinta(nombre string) color.NRGBA {
	return tema.Color(nombre, sobreElPapel(c.papel, tema.Claro))
}

// fondo es el del papel.
func (c *columna) fondo() *ui.Liso {
	return ui.NuevoLisoCon(func(tema.Variante) color.NRGBA { return c.p.papel.color() })
}

// desmontar quita lo que se ve: cambia de color, o deja de verse.
func (c *columna) desmontar() {
	c.montadas = map[*pieza]fyne.CanvasObject{}
	c.enfocada = nil
	c.lienzo.objs = []fyne.CanvasObject{c.lienzo.capa, c.lienzo.punto}
}

// montar deja puestos los objetos de lo que se ve y de una pantalla más a cada lado, y quita los
// demás. El que tiene el teclado se queda: al quitarlo se perdería por dónde se iba.
func (c *columna) montar() {
	arriba, ve := c.desplazar.Offset.Y, c.vista.Height
	antes := c.montadas
	c.montadas = make(map[*pieza]fyne.CanvasObject, len(antes))
	izq := c.izquierda()
	var adornos, objs []fyne.CanvasObject
	cambia := false
	poner := func(z *pieza, o fyne.CanvasObject) {
		c.montadas[z] = o
		for _, x := range z.dentro {
			if c.montadas[x] == nil {
				c.montadas[x] = antes[x]
			}
		}
		if en := fyne.NewPos(izq+z.x, c.arribas[z.pagina-1]+z.y); o.Position() != en {
			o.Move(en)
		}
		if z.clase.adorno() {
			adornos = append(adornos, o)
		} else {
			objs = append(objs, o)
		}
	}
	for n := c.paginaEn(arriba - ve); n <= len(c.altos) && c.arribas[n-1] < arriba+2*ve; n++ {
		h := c.hechas[n]
		if h == nil {
			continue
		}
		for _, z := range h.piezas {
			if y := c.arribas[n-1] + z.y; y+z.alto < arriba-ve || y > arriba+2*ve {
				continue
			}
			o := antes[z]
			if o == nil {
				o, cambia = c.objetoDe(z), true
			}
			poner(z, o)
		}
	}
	if z := c.enfocadaFuera(); z != nil && c.montadas[z] == nil && antes[z] != nil {
		poner(z, antes[z])
	}
	if !cambia && len(antes) == len(c.montadas) {
		return
	}
	l := c.lienzo
	l.objs = append(append([]fyne.CanvasObject{l.capa, l.punto}, adornos...), objs...)
	canvas.Refresh(l)
	c.pedirDibujos()
}

// enfocadaFuera es la pieza de fuera que lleva el teclado: ella, o la tabla en la que está.
func (c *columna) enfocadaFuera() *pieza {
	if c.enfocada != nil && c.enfocada.en != nil {
		return c.enfocada.en
	}
	return c.enfocada
}

// objetoDe hace el de una pieza, a su tamaño.
func (c *columna) objetoDe(z *pieza) fyne.CanvasObject {
	var o fyne.CanvasObject
	switch z.clase {
	case piezaTexto:
		o = nuevoTextoDeColumna(c, z)
	case piezaFigura:
		o = nuevaFiguraDeColumna(c, z)
	case piezaTabla:
		dentro := make([]fyne.CanvasObject, len(z.dentro))
		for i, x := range z.dentro {
			dentro[i] = c.objetoDe(x)
			dentro[i].Move(fyne.NewPos(x.x, x.y))
			c.montadas[x] = dentro[i]
		}
		d := ui.NuevoDesplazaLado(container.New(&quietos{fyne.NewSize(z.anchoDentro, z.alto)}, dentro...), z.anchoDentro,
			func() fyne.Scrollable { return c.desplazar })
		d.Raton, _ = c.lienzo.capa.(fyne.Draggable)
		d.Resize(fyne.NewSize(z.ancho, z.alto))
		if z.corrida > 0 {
			d.Mostrar(z.corrida, z.ancho)
		}
		d.AlDesplazar = func() { z.corrida = d.X() }
		return d
	case piezaReconocer:
		o = nuevoBotonDeReconocer(c.p)
	default:
		o = c.adorno(z)
	}
	o.Resize(fyne.NewSize(z.ancho, z.alto))
	return o
}

// quietos deja cada cosa donde está, en una caja de ese tamaño.
type quietos struct{ tam fyne.Size }

func (q *quietos) MinSize([]fyne.CanvasObject) fyne.Size { return q.tam }
func (q *quietos) Layout([]fyne.CanvasObject, fyne.Size) {}

func (c *columna) adorno(z *pieza) fyne.CanvasObject {
	q := canvas.NewRectangle(c.tinta("border"))
	switch z.clase {
	case piezaFilo:
		q.FillColor, q.CornerRadius = c.tinta("border-strong"), z.ancho/2
	case piezaCelda, piezaCabecera:
		q.FillColor, q.StrokeColor, q.StrokeWidth = color.Transparent, c.tinta("border"), tema.Borde
		if z.clase == piezaCabecera {
			a := c.tinta("text")
			a.A = 15
			q.FillColor = a
		}
	default:
	}
	return q
}

func nuevoBotonDeReconocer(p *Pantalla) *ui.Boton {
	return ui.NuevoBoton(p.t("pdf.tools.ocr"), func() { p.abrirDialogo(DialogoHerramientas) }).Con(ui.Secundario, ui.TallaMD)
}

// ---- Un texto ----

// textoDeColumna es un párrafo, un título, un punto de una lista o lo que dice una celda. Se lee
// entero de una vez; sus enlaces van dentro, y son lo que coge el teclado.
type textoDeColumna struct {
	widget.BaseWidget
	c       *columna
	z       *pieza
	enlaces []*enlaceDeColumna
	objs    []fyne.CanvasObject
	// marcado es lo que se pintó como seleccionado.
	marcado [2]int
}

var _ fyne.Accessible = (*textoDeColumna)(nil)

func nuevoTextoDeColumna(c *columna, z *pieza) *textoDeColumna {
	t := &textoDeColumna{c: c, z: z}
	t.ExtendBaseWidget(t)
	t.componer()
	return t
}

// AccessibilityLabel es lo que dice, con el signo de su lista.
func (t *textoDeColumna) AccessibilityLabel() string { return t.z.dicho() }

// AccessibilityRole: Fyne no tiene títulos, listas ni celdas; todo es texto.
func (t *textoDeColumna) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (t *textoDeColumna) CreateRenderer() fyne.WidgetRenderer { return &textoColumnaRenderer{t} }

type textoColumnaRenderer struct{ t *textoDeColumna }

func (r *textoColumnaRenderer) MinSize() fyne.Size           { return fyne.NewSize(r.t.z.ancho, r.t.z.alto) }
func (r *textoColumnaRenderer) Objects() []fyne.CanvasObject { return r.t.objs }
func (r *textoColumnaRenderer) Destroy()                     {}
func (r *textoColumnaRenderer) Layout(fyne.Size)             {}
func (r *textoColumnaRenderer) Refresh()                     { canvas.Refresh(r.t) }

// enSuRenglon va delante de cada texto y ni se ve ni ocupa: Fyne lo cuelga de la letra más alta
// que lleve, y uno escrito entero con la de reserva («∈», una palabra en árabe) quedaba más alto
// que el resto de su renglón.
const enSuRenglon = "\u200b"

// componer rehace lo que se pinta: lo buscado y lo seleccionado, debajo, y las letras encima.
func (t *textoDeColumna) componer() {
	c, z := t.c, t.z
	v := sobreElPapel(c.papel, tema.Claro)
	t.objs = t.objs[:0:0]
	for _, x := range c.halladosDe(z.pagina)[z] {
		for _, caja := range z.cajas(x.desde, x.hasta) {
			t.poner(rectanguloDeHallazgo(x.cual == c.p.halla.cual, 1, v), caja)
		}
	}
	desde, hasta, hay := c.seleccionadoDe(z)
	t.marcado = [2]int{desde, hasta}
	if hay {
		a := tema.Color("focus-ring", v)
		for _, caja := range z.cajas(desde, hasta) {
			t.poner(canvas.NewRectangle(color.NRGBA{R: a.R, G: a.G, B: a.B, A: 66}), caja)
		}
	}
	base := ui.LineaBaseConCara(tema.Escalon{Tam: z.tam, Linea: z.linea}, tema.Regular)
	escribir := func(s string, l letraDeTrozo, x, y float32, tinta color.NRGBA) {
		e := tema.Escalon{Tam: z.tam * l.escala(), Linea: z.linea}
		sube := base - ui.LineaBaseConCara(e, l.cara())
		switch {
		case l.sube > 0:
			sube -= subeNota * z.tam
		case l.sube < 0:
			sube += bajaNota * z.tam
		}
		q := ui.TextoConCara(enSuRenglon+s, e, l.cara(), tinta)
		ui.ColocarTexto(q, e, x, y+sube)
		t.objs = append(t.objs, q)
	}
	corriente, enlace := c.tinta("text"), c.tinta("accent-text")
	if z.tenue {
		corriente = c.tinta("text-muted")
	}
	if z.rotulo != "" {
		escribir(z.rotulo, letraDeTrozo{}, z.rotuloX, 0, corriente)
	}
	for _, r := range z.renglones {
		for _, x := range r.trazos {
			tinta := corriente
			if x.enlace != nil {
				tinta = enlace
				raya := canvas.NewRectangle(enlace)
				raya.Move(fyne.NewPos(x.x, r.y+base+ui.SubrayadoLetra*z.tam))
				raya.Resize(fyne.NewSize(x.ancho, max(z.tam/16, 1)))
				t.objs = append(t.objs, raya)
			}
			escribir(x.escrito(z.texto), x.letra, x.x, r.y, tinta)
		}
	}
	t.ponerEnlaces()
}

func (t *textoDeColumna) poner(q fyne.CanvasObject, caja cajaDeTexto) {
	q.Move(caja.en)
	q.Resize(caja.tam)
	t.objs = append(t.objs, q)
}

// ponerEnlaces los deja encima de sus letras, los mismos de antes si ya estaban.
func (t *textoDeColumna) ponerEnlaces() {
	if t.enlaces == nil {
		desde, ini := 0, 0
		var suyo *motor.AdondeLleva
		cerrar := func(hasta int) {
			if suyo != nil {
				t.enlaces = append(t.enlaces, nuevoEnlaceDeColumna(t, suyo, desde, hasta))
			}
		}
		for _, x := range t.z.texto.tramos {
			if !mismoEnlace(x.enlace, suyo) {
				cerrar(ini)
				desde, suyo = ini, x.enlace
			}
			ini = x.hasta
		}
		cerrar(ini)
	}
	for _, e := range t.enlaces {
		t.objs = append(append(t.objs, e), e.resto...)
	}
}

// repintar pone lo buscado y lo seleccionado de ahora.
func (t *textoDeColumna) repintar() {
	t.componer()
	canvas.Refresh(t)
}

// ---- Un enlace ----

// enlaceDeColumna es uno del documento: el primero de sus renglones coge el teclado y pinta el
// aro de todos; en los demás también se puede pulsar.
type enlaceDeColumna struct {
	ui.Pulsable
	c     *columna
	cajas []cajaDeTexto
	resto []fyne.CanvasObject
}

var _ desktop.Cursorable = (*enlaceDeColumna)(nil)

func nuevoEnlaceDeColumna(t *textoDeColumna, a *motor.AdondeLleva, desde, hasta int) *enlaceDeColumna {
	c, z := t.c, t.z
	e := &enlaceDeColumna{c: c, cajas: z.cajas(desde, hasta)}
	e.Nombre, e.AlPulsar = c.p.seguir(a)
	e.Nombre = strings.TrimSpace(string(z.texto.runas[desde:hasta])) + ". " + e.Nombre
	e.AlEnfocar = func() {
		c.enfocada = z
		c.asomarPieza(z, e.cajas)
	}
	e.ExtendBaseWidget(e)
	if len(e.cajas) == 0 {
		return e
	}
	e.Move(e.cajas[0].en)
	e.Resize(e.cajas[0].tam)
	for _, caja := range e.cajas[1:] {
		o := &zonaDeEnlace{e: e}
		o.ExtendBaseWidget(o)
		o.Move(caja.en)
		o.Resize(caja.tam)
		e.resto = append(e.resto, o)
	}
	return e
}

// seguir es a dónde lleva un enlace, dicho y hecho.
func (p *Pantalla) seguir(a *motor.AdondeLleva) (string, func()) {
	if a.URL != "" {
		return p.tv("pdf.link.external", i18n.Vars{"url": a.URL}), func() { abrirFuera(a.URL) }
	}
	return p.tv("pdf.link.internal", i18n.Vars{"n": p.Contenido.NombreDePagina(a.Destino + 1)}), func() { p.IrA(a.Destino + 1) }
}

func (e *enlaceDeColumna) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }
func (e *enlaceDeColumna) Cursor() desktop.Cursor                 { return desktop.PointerCursor }

func (e *enlaceDeColumna) CreateRenderer() fyne.WidgetRenderer {
	r := &enlaceColumnaRenderer{e: e}
	for range e.cajas {
		r.objs = append(r.objs, canvas.NewRectangle(color.Transparent))
	}
	r.Refresh()
	return r
}

type enlaceColumnaRenderer struct {
	e    *enlaceDeColumna
	objs []fyne.CanvasObject
}

func (r *enlaceColumnaRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *enlaceColumnaRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *enlaceColumnaRenderer) Destroy()                     {}

func (r *enlaceColumnaRenderer) Layout(fyne.Size) {
	for i, o := range r.objs {
		o.Move(r.e.cajas[i].en.Subtract(r.e.cajas[0].en))
		o.Resize(r.e.cajas[i].tam)
	}
}

func (r *enlaceColumnaRenderer) Refresh() {
	a := r.e.c.papel.acentoClaro()
	for _, o := range r.objs {
		q, _ := o.(*canvas.Rectangle)
		q.FillColor, q.StrokeWidth, q.CornerRadius = color.Transparent, 0, 2
		if r.e.Encima() || r.e.Enfocado() {
			q.FillColor = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 26}
		}
		if r.e.Enfocado() {
			q.StrokeColor, q.StrokeWidth = a, 2
		}
		q.Refresh()
	}
}

// zonaDeEnlace es otro renglón de un enlace.
type zonaDeEnlace struct {
	widget.BaseWidget
	e *enlaceDeColumna
}

func (o *zonaDeEnlace) Tapped(ev *fyne.PointEvent) { o.e.Tapped(ev) }
func (o *zonaDeEnlace) Cursor() desktop.Cursor     { return desktop.PointerCursor }
func (o *zonaDeEnlace) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// asomarPieza deja a la vista esas cajas de una pieza, también de lado si va en una tabla.
func (c *columna) asomarPieza(z *pieza, cajas []cajaDeTexto) {
	if len(cajas) == 0 {
		return
	}
	if z.en != nil {
		if d, ok := c.montadas[z.en].(*ui.DesplazaLado); ok {
			d.Mostrar(z.x+cajas[0].en.X, cajas[0].tam.Width)
		}
	}
	primera, ultima := cajas[0], cajas[len(cajas)-1]
	c.asomar(c.arribas[z.pagina-1]+z.enSuPagina().Y+primera.en.Y, ultima.en.Y+ultima.tam.Height-primera.en.Y)
}

// ---- Lo que no es texto ----

// figuraDeColumna es un recorte de la página. Pulsarla la enseña en ella, donde se puede ampliar.
type figuraDeColumna struct {
	ui.Pulsable
	c *columna
	z *pieza
}

func nuevaFiguraDeColumna(c *columna, z *pieza) *figuraDeColumna {
	f := &figuraDeColumna{c: c, z: z}
	f.Nombre = z.bloque.Alt
	if f.Nombre == "" {
		f.Nombre = c.p.t("group.image")
	}
	f.Nombre += ". " + c.p.t("pdf.view.reflow.onPage")
	f.AlPulsar = func() { c.verEnLaPagina(z) }
	f.AlEnfocar = func() {
		c.enfocada = z
		c.asomarPieza(z, []cajaDeTexto{{tam: fyne.NewSize(z.ancho, z.alto)}})
	}
	f.ExtendBaseWidget(f)
	return f
}

func (f *figuraDeColumna) CreateRenderer() fyne.WidgetRenderer {
	r := &figuraRenderer{f: f, hueco: canvas.NewRectangle(color.Transparent), aro: canvas.NewRectangle(color.Transparent), dibujo: &canvas.Image{FillMode: canvas.ImageFillStretch}}
	r.aro.CornerRadius = 2
	r.Refresh()
	return r
}

type figuraRenderer struct {
	f          *figuraDeColumna
	hueco, aro *canvas.Rectangle
	dibujo     *canvas.Image
	aviso      *ui.Parrafo
}

func (r *figuraRenderer) MinSize() fyne.Size { return fyne.NewSize(r.f.z.ancho, r.f.z.alto) }
func (r *figuraRenderer) Destroy()           {}

func (r *figuraRenderer) Objects() []fyne.CanvasObject {
	if r.aviso != nil {
		return []fyne.CanvasObject{r.hueco, r.aviso, r.aro}
	}
	return []fyne.CanvasObject{r.hueco, r.dibujo, r.aro}
}

func (r *figuraRenderer) Layout(t fyne.Size) {
	r.hueco.Resize(t)
	r.aro.Resize(t)
	r.dibujo.Resize(r.f.z.dibujo)
	if r.aviso != nil {
		r.aviso.Resize(t)
	}
}

func (r *figuraRenderer) Refresh() {
	c := r.f.c
	img, fallo := c.dibujos.de(r.f.z.pagina, r.f.z.orden)
	r.hueco.FillColor = color.Transparent
	if img == nil {
		a := c.tinta("text")
		a.A = 10
		r.hueco.FillColor = a
	}
	r.dibujo.Image = img
	r.dibujo.Hidden = img == nil
	if fallo && img == nil && r.aviso == nil {
		r.aviso = ui.NuevoParrafo(c.p.t("pdf.page.failed"), tema.TextoSM, ui.Normal, "text-muted", sobreElPapel(c.papel, tema.Claro)).A(r.f.z.ancho)
	}
	r.aro.StrokeWidth = 0
	if r.f.Encima() || r.f.Enfocado() {
		r.aro.StrokeColor, r.aro.StrokeWidth = c.papel.acentoClaro(), 2
	}
	r.Layout(r.f.Size())
	canvas.Refresh(r.f)
}

// acentoClaro es el de [papel.acento] cuando el papel no depende de la interfaz.
func (m papel) acentoClaro() color.NRGBA {
	if m == papelNoche {
		return m.acento()
	}
	return tema.Color("accent", tema.Claro)
}

// dibujosDeColumna son los recortes de las páginas que se están viendo.
type dibujosDeColumna struct {
	// de cada página, a qué escala se recortó y los de sus piezas.
	paginas  map[int]recortes
	fallidos map[int]bool
	pidiendo bool
}

type recortes struct {
	escala   float64
	porOrden map[int]image.Image
}

func (d *dibujosDeColumna) olvidar()     { d.paginas, d.fallidos = map[int]recortes{}, map[int]bool{} }
func (d *dibujosDeColumna) quitar(n int) { delete(d.paginas, n) }

func (d *dibujosDeColumna) de(n, orden int) (image.Image, bool) {
	return d.paginas[n].porOrden[orden], d.fallidos[n]
}

// pideDibujo es a qué escala hace falta una página para sus figuras, si la que hay no llega.
func (c *columna) pideDibujo(n int) (escala float64, figuras map[int]CajaSVG) {
	h := c.hechas[n]
	pag, hay := c.p.paginaDe(n)
	if h == nil || !hay || c.dibujos.fallidos[n] {
		return 0, nil
	}
	figuras = map[int]CajaSVG{}
	for _, z := range h.leidas {
		if z.clase != piezaFigura {
			continue
		}
		caja := RectEnSVG(pag, z.bloque.Caja)
		figuras[z.orden] = caja
		escala = max(escala, float64(z.dibujo.Width)/caja.Ancho)
	}
	escala = acotarEscala(escala*c.p.escalaDelLienzo(), pag)
	if escala <= 0 || c.dibujos.paginas[n].escala >= 0.9*escala {
		return 0, nil
	}
	return escala, figuras
}

// pedirDibujos trae el de la página más cercana que lo necesite, de una en una: al pasar deprisa
// por el documento no se piden las que ya han quedado atrás.
func (c *columna) pedirDibujos() {
	doc := c.p.doc
	if c.dibujos.pidiendo || doc == nil {
		return
	}
	n, lejos := 0, len(c.altos)
	for z := range c.montadas {
		if d := max(z.pagina-c.ancla.pagina, c.ancla.pagina-z.pagina); z.clase == piezaFigura && d < lejos {
			if e, _ := c.pideDibujo(z.pagina); e > 0 {
				n, lejos = z.pagina, d
			}
		}
	}
	if n == 0 {
		return
	}
	escala, figuras := c.pideDibujo(n)
	c.dibujos.pidiendo = true
	p, vez, sin := c.p, c.vez, c.p.sinComentarios
	entera, suEscala := p.imagenes[n], p.escalaDe(n)
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		if entera == nil || suEscala < 0.9*escala {
			entera, suEscala = nil, escala
			if imgs, err := doc.Vistas(ctx, n, n, escala, sin); err == nil {
				entera = imgs[n]
			}
		}
		r := recortes{escala: suEscala, porOrden: map[int]image.Image{}}
		for orden, caja := range figuras {
			if entera != nil {
				r.porOrden[orden] = recorteDe(entera, caja, suEscala)
			}
		}
		fyne.Do(func() {
			defer p.avisarRed()
			c.dibujos.pidiendo = false
			if p.columna != c || c.vez != vez {
				return
			}
			if c.hechas[n] != nil {
				c.dibujos.paginas[n], c.dibujos.fallidos[n] = r, entera == nil
				c.refrescarFiguras(n)
			}
			c.pedirDibujos()
		})
	}()
}

func (c *columna) refrescarFiguras(n int) {
	for o := range maps.Values(c.montadas) {
		if f, ok := o.(*figuraDeColumna); ok && f.z.pagina == n {
			f.Refresh()
		}
	}
}
