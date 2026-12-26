// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"maps"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El organizador: las páginas en una cuadrícula, para moverlas, girarlas, duplicarlas o
// quitarlas y sacar una copia así. Es `OrganizadorDePaginas.tsx`; las cuentas son las de
// `visorlogica.go`.

const (
	// loteDeCartas es de cuántas en cuántas se dibujan las que se ven.
	loteDeCartas = 8
	// topeDeDibujos es cuántos se guardan; pasado, se sueltan los que no se ven.
	topeDeDibujos = 200
)

type organizador struct {
	dialogoDePaginas
	cartas   []carta
	elegidas elegidas
	piezas   map[int]*cartaDePagina // por carta: repintar no las crea de nuevo ni pierde el foco

	dibujos  map[int]image.Image // por página; nil es que no se ha podido
	pidiendo bool

	ventana  *container.Scroll
	columnas int
	lado     float32
	// arrastradas es lo que se lleva el ratón y hueco delante de cuál caería; -1, nada.
	arrastradas elegidas
	hueco       int
}

func nuevoOrganizador(a *dialogoAbierto) *organizador {
	o := &organizador{
		dialogoDePaginas: dialogoDePaginas{a: a}, cartas: cartasDe(len(a.p.Contenido.Paginas)),
		elegidas: elegidas{}, piezas: map[int]*cartaDePagina{}, dibujos: map[int]image.Image{}, hueco: -1,
	}
	o.ventana = container.NewVScroll(container.NewWithoutLayout())
	o.ventana.OnScrolled = func(fyne.Position) { o.pedirVisibles() }
	return o
}

// ---- Lo que se hace con las elegidas ----

func (o *organizador) poner(cartas []carta) {
	o.cartas = cartas
	o.a.rehacer()
}

// correr las lleva un paso antes o después, todas juntas.
func (o *organizador) correr(paso int, cuales elegidas) {
	primera, ultima := -1, -1
	for i, c := range o.cartas {
		if cuales[c.id] {
			if primera < 0 {
				primera = i
			}
			ultima = i
		}
	}
	if primera < 0 {
		return
	}
	hasta := primera - 1
	if paso > 0 {
		hasta = ultima + 2
	}
	o.poner(moverCartas(o.cartas, cuales, hasta))
}

func (o *organizador) quitar() {
	if len(o.elegidas) == 0 {
		return
	}
	cartas := quitarCartas(o.cartas, o.elegidas)
	for id := range o.elegidas {
		delete(o.piezas, id)
	}
	o.elegidas = elegidas{}
	o.poner(cartas)
}

func (o *organizador) alternar(id int) {
	if o.elegidas[id] {
		delete(o.elegidas, id)
	} else {
		o.elegidas[id] = true
	}
	o.a.rehacer()
}

func (o *organizador) alternarTodas() {
	todas := len(o.elegidas) == len(o.cartas)
	o.elegidas = elegidas{}
	if !todas {
		for _, c := range o.cartas {
			o.elegidas[c.id] = true
		}
	}
	o.a.rehacer()
}

// con son las que se mueven al tirar de una o al empujarla con el teclado: las elegidas si
// es de ellas, y si no, ella sola.
func (o *organizador) con(id int) elegidas {
	if o.elegidas[id] {
		return o.elegidas
	}
	return elegidas{id: true}
}

// ---- Cómo se ve ----

func (o *organizador) vista(ancho float32) fyne.CanvasObject {
	a, p := o.a, o.a.p
	c := p.Contenido
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.organizer.help"), ancho), o.barra(ancho), o.cuadricula(ancho)}
	if c.Total > len(c.Paginas) {
		partes = append(partes, avisoDeColor(p.tv("pdf.organizer.rest", i18n.Vars{"n": len(c.Paginas)}), "warning-text", "warning-bg", ancho))
	}
	// Sin ninguna página no hay documento.
	nada := !cartasCambiadas(o.cartas, len(c.Paginas)) || len(o.cartas)+c.Total-len(c.Paginas) == 0
	o.pie(a.t("pdf.apply"), nada, func() { a.aplicar(o.cambio()) })
	return o.montar(append(partes, notaDialogo(a.t("pdf.dialog.copyNote"), ancho))...)
}

func (o *organizador) cambio() api.PDFCambio {
	c := o.a.p.Contenido
	campos := map[string]string{}
	for k, v := range camposDeCartas(o.cartas, len(c.Paginas), c.Total) {
		campos[k] = fmt.Sprint(v)
	}
	return api.PDFCambio{Op: "paginas", Campos: campos, Sufijo: o.a.t("pdf.suffix.organized")}
}

func (o *organizador) barra(ancho float32) fyne.CanvasObject {
	a := o.a
	lado := ui.SueloTactil(ui.LadoIconoLG)
	todas := NuevaAccion(a.t("pdf.organizer.all"), o.alternarTodas).ConBorde()
	todas.Peso, todas.Alto = ui.Normal, lado
	if len(o.elegidas) > 0 && len(o.elegidas) == len(o.cartas) {
		todas.Fondo, todas.FondoEncima = "selected", ""
	}
	objs := []fyne.CanvasObject{todas}
	boton := func(i iconos.Icono, clave string, f func()) *ui.BotonIcono {
		b := botonBarra(i, a.t(clave), lado, iconos.TallaSM, f)
		b.Inerte = len(o.elegidas) == 0
		objs = append(objs, b)
		return b
	}
	girar := func(grados int) func() { return func() { o.poner(girarCartas(o.cartas, o.elegidas, grados)) } }
	boton(iconos.ChevronIzquierda, "pdf.organizer.left", func() { o.correr(-1, o.elegidas) })
	boton(iconos.ChevronDerecha, "pdf.organizer.right", func() { o.correr(1, o.elegidas) })
	alReves := "pdf.organizer.swap"
	if len(o.elegidas) > 2 {
		alReves = "pdf.op.invertir"
	}
	boton(iconos.Intercambiar, alReves, func() { o.poner(invertirCartas(o.cartas, o.elegidas)) }).Inerte = len(o.elegidas) < 2
	boton(iconos.Deshacer, "pdf.view.rotateLeft", girar(-90))
	boton(iconos.Rotar, "pdf.view.rotateRight", girar(90))
	boton(iconos.Copias, "slides.layout.duplicate", func() { o.poner(duplicarCartas(o.cartas, o.elegidas)) })
	boton(iconos.Papelera, "pdf.op.borrar", o.quitar)
	objs = append(objs, container.New(&centradoEnAlto{alto: lado}, nuevoRotuloTabular(
		a.p.tv("pdf.organizer.count", i18n.Vars{"n": len(o.elegidas), "total": len(o.cartas)}), tema.TextoXS, ui.Normal, "text-muted")))
	return container.New(&filaQueEnvuelve{hueco: tema.Espacio(1), huecoY: tema.Espacio(1), ancho: ancho}, objs...)
}

// cuadricula son las cartas, con su propio desplazamiento: así la barra no se va de la
// vista, que es el `sticky top-0` de la web.
func (o *organizador) cuadricula(ancho float32) fyne.CanvasObject {
	rejilla := ui.Rejilla{Min: 6.5 * tema.Rem, Hueco: tema.Espacio(2)}
	o.columnas, o.lado = rejilla.Columnas(ancho), rejilla.AnchoColumna(ancho)
	objs := make([]fyne.CanvasObject, len(o.cartas))
	for i, c := range o.cartas {
		x := o.piezas[c.id]
		if x == nil {
			x = nuevaCartaDePagina(o, o.a.p.Contenido.Paginas[c.pagina-1])
			o.piezas[c.id] = x
		}
		x.c, x.sitio = c, i
		x.Nombre = o.a.p.tv("pdf.page.n", i18n.Vars{"n": c.pagina})
		if c.giro != 0 {
			x.Nombre += fmt.Sprintf(" · %d°", c.giro)
		}
		x.Refresh()
		objs[i] = x.pieza()
	}
	o.ventana.Content = container.New(ui.Rejilla{Fijas: o.columnas, Hueco: rejilla.Hueco}, objs...)
	o.ventana.Refresh()
	alto := float32(600)
	if l := o.a.lienzo(); l.Height > 0 {
		alto = l.Height
	}
	// Lo demás del diálogo: el título, la ayuda, la barra, la nota y el pie.
	resto := float32(330)
	if o.a.estrecha() {
		resto = 430
	}
	filas := (len(o.cartas) + o.columnas - 1) / o.columnas
	return container.New(&cajaDeCartas{o, ancho, min(max(alto-resto, 200), float32(filas)*o.paso()+tema.Espacio(1))}, o.ventana)
}

func (a *dialogoAbierto) lienzo() fyne.Size {
	if c := fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz); c != nil {
		return c.Size()
	}
	return fyne.Size{}
}

// cajaDeCartas da a la cuadrícula su medida, y pide los dibujos de lo que se ve cuando ya
// la tiene.
type cajaDeCartas struct {
	o           *organizador
	ancho, alto float32
}

func (l *cajaDeCartas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(l.ancho, l.alto) }

func (l *cajaDeCartas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	l.o.pedirVisibles()
}

// ---- Los dibujos ----

// altoDeCarta es `p-1.5`, el cuadro y el número debajo; paso, una fila con su hueco.
func (o *organizador) altoDeCarta() float32 {
	return o.lado + tema.Espacio(1) + tema.TextoXS.Linea
}
func (o *organizador) paso() float32 { return o.altoDeCarta() + tema.Espacio(2) }

// visibles son los sitios que se ven, con una fila de más por debajo.
func (o *organizador) visibles() (desde, hasta int) {
	alto := o.ventana.Size().Height
	if alto <= 0 || o.columnas == 0 {
		return 0, 0
	}
	fila := int(o.ventana.Offset.Y / o.paso())
	filas := int(alto/o.paso()) + 2
	desde = min(max(fila, 0)*o.columnas, len(o.cartas))
	return desde, min(desde+filas*o.columnas, len(o.cartas))
}

// siguienteTanda son las páginas seguidas que se ven y aún no están dibujadas, las
// primeras que quepan en un lote; de paso suelta los dibujos que sobran.
func (o *organizador) siguienteTanda() []int {
	desde, hasta := o.visibles()
	var faltan []int
	seVen := map[int]bool{}
	for _, c := range o.cartas[desde:hasta] {
		seVen[c.pagina] = true
		if _, ya := o.dibujos[c.pagina]; !ya && !slices.Contains(faltan, c.pagina) {
			faltan = append(faltan, c.pagina)
		}
	}
	if len(faltan) == 0 {
		return nil
	}
	if len(o.dibujos) > topeDeDibujos {
		maps.DeleteFunc(o.dibujos, func(n int, _ image.Image) bool { return !seVen[n] })
	}
	slices.Sort(faltan)
	n := 1
	for n < min(len(faltan), loteDeCartas) && faltan[n] == faltan[n-1]+1 {
		n++
	}
	return faltan[:n]
}

// pedirVisibles dibuja en pequeño lo que se ve y aún no lo está, de tanda en tanda: un
// documento de mil páginas no se dibuja entero para mover una.
func (o *organizador) pedirVisibles() {
	p := o.a.p
	if o.pidiendo || !o.a.abierto() {
		return
	}
	faltan := o.siguienteTanda()
	if len(faltan) == 0 {
		return
	}
	pag, densidad := p.Contenido.Paginas[faltan[0]-1], float32(1)
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
		densidad = c.Scale()
	}
	escala := max(float64(o.lado*densidad)/max(pag.Ancho, pag.Alto), 0.1)
	doc := p.doc
	o.pidiendo = true
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		imgs, _ := doc.Imagenes(ctx, faltan[0], faltan[len(faltan)-1], escala)
		fyne.Do(func() {
			defer p.avisarRed()
			o.pidiendo = false
			if p.doc != doc || !o.a.abierto() {
				return
			}
			for _, n := range faltan {
				o.dibujos[n] = imgs[n] // la que no se ha podido, en blanco y sin insistir
			}
			for _, x := range o.piezas {
				if slices.Contains(faltan, x.c.pagina) {
					x.Refresh()
				}
			}
			o.pedirVisibles()
		})
	}()
}

// ---- Arrastrar con el ratón ----

// arrastrar dice delante de cuál caería lo que se lleva; `en` es dentro de la cuadrícula.
func (o *organizador) arrastrar(x *cartaDePagina, en fyne.Position) {
	if o.arrastradas == nil {
		o.arrastradas = o.con(x.c.id)
	}
	paso := o.lado + tema.Espacio(2)
	col := min(max(int(en.X/paso), 0), o.columnas-1)
	i := max(int(en.Y/o.paso()), 0)*o.columnas + col
	if en.X-float32(col)*paso > o.lado/2 {
		i++
	}
	o.marcarHueco(min(i, len(o.cartas)))
	// Cerca del borde, la cuadrícula corre.
	const orilla, tiron = 24, 12
	y, v := en.Y-o.ventana.Offset.Y, o.ventana
	switch {
	case y < orilla:
		v.ScrollToOffset(fyne.NewPos(0, max(v.Offset.Y-tiron, 0)))
	case y > v.Size().Height-orilla:
		v.ScrollToOffset(fyne.NewPos(0, v.Offset.Y+tiron))
	}
}

func (o *organizador) marcarHueco(i int) {
	if i == o.hueco {
		return
	}
	o.hueco = i
	for _, x := range o.piezas {
		x.Refresh()
	}
}

func (o *organizador) soltar() {
	cuales, hueco := o.arrastradas, o.hueco
	o.arrastradas, o.hueco = nil, -1
	if cuales != nil && hueco >= 0 {
		o.poner(moverCartas(o.cartas, cuales, hueco))
	}
}

// ---- Una carta ----

// cartaDePagina es una página de la cuadrícula: un botón que la elige.
type cartaDePagina struct {
	ui.Pulsable
	o     *organizador
	c     carta
	sitio int
	pag   Pagina
	raton *cartaConRaton
}

// cartaConRaton es la misma, que además se arrastra. Con el dedo no: tirar de una carta
// sería no poder desplazar la cuadrícula.
type cartaConRaton struct{ *cartaDePagina }

var (
	_ fyne.Draggable    = (*cartaConRaton)(nil)
	_ fyne.Shortcutable = (*cartaDePagina)(nil)
	_ desktop.Hoverable = (*cartaDePagina)(nil)
)

func nuevaCartaDePagina(o *organizador, pag Pagina) *cartaDePagina {
	x := &cartaDePagina{o: o, pag: pag}
	x.AlPulsar = func() { o.alternar(x.c.id) }
	if ui.EsTactil() {
		x.ExtendBaseWidget(x)
		return x
	}
	x.raton = &cartaConRaton{x}
	x.ExtendBaseWidget(x.raton)
	return x
}

// pieza es lo que va en la cuadrícula.
func (x *cartaDePagina) pieza() fyne.CanvasObject {
	if x.raton != nil {
		return x.raton
	}
	return x
}

func (r *cartaConRaton) Dragged(e *fyne.DragEvent) {
	r.o.arrastrar(r.cartaDePagina, r.Position().Add(e.Position))
}
func (r *cartaConRaton) DragEnd() { r.o.soltar() }

// TypedShortcut es Alt con las flechas: la mueve, o las elegidas si es una de ellas.
func (x *cartaDePagina) TypedShortcut(s fyne.Shortcut) {
	a, ok := s.(*desktop.CustomShortcut)
	if !ok || a.Modifier != fyne.KeyModifierAlt {
		return
	}
	switch a.KeyName { //nolint:exhaustive // solo dos teclas mueven una página
	case fyne.KeyLeft:
		x.o.correr(-1, x.o.con(x.c.id))
	case fyne.KeyRight:
		x.o.correr(1, x.o.con(x.c.id))
	}
}

// TypedKey: las flechas van de una a otra y Supr quita las elegidas.
func (x *cartaDePagina) TypedKey(e *fyne.KeyEvent) {
	o := x.o
	var a int
	switch e.Name {
	case fyne.KeyLeft:
		a = x.sitio - 1
	case fyne.KeyRight:
		a = x.sitio + 1
	case fyne.KeyUp:
		a = x.sitio - o.columnas
	case fyne.KeyDown:
		a = x.sitio + o.columnas
	case fyne.KeyHome:
		a = 0
	case fyne.KeyEnd:
		a = len(o.cartas) - 1
	case fyne.KeyDelete:
		o.quitar()
		return
	default:
		x.Pulsable.TypedKey(e)
		return
	}
	if a < 0 || a >= len(o.cartas) {
		return
	}
	otra := o.piezas[o.cartas[a].id]
	if c := x.Lienzo(); c != nil {
		if f, ok := otra.pieza().(fyne.Focusable); ok {
			c.Focus(f)
		}
	}
	y, v := float32(a/o.columnas)*o.paso(), o.ventana
	if y < v.Offset.Y || y+o.altoDeCarta() > v.Offset.Y+v.Size().Height {
		v.ScrollToOffset(fyne.NewPos(0, y))
	}
}

func (x *cartaDePagina) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pintaCarta{
		x: x, fondo: canvas.NewRectangle(color.Transparent), papel: canvas.NewRectangle(color.Transparent),
		foto: canvas.NewImageFromImage(nil), barra: canvas.NewRectangle(color.Transparent),
		numero: nuevoTabular(numeroDePagina(x.pag.Numero), tema.TextoXS, ui.Normal, tema.Color("text", v)),
	}
	r.fondo.CornerRadius, r.papel.StrokeWidth = tema.RadioMD, tema.Borde
	r.foto.FillMode = canvas.ImageFillStretch
	r.Refresh()
	return r
}

type pintaCarta struct {
	x                   *cartaDePagina
	fondo, papel, barra *canvas.Rectangle
	foto                *canvas.Image
	numero              *tabular
	de                  image.Image
	giro                int
}

func (r *pintaCarta) MinSize() fyne.Size { return fyne.NewSize(r.x.o.lado, r.x.o.altoDeCarta()) }
func (r *pintaCarta) Destroy()           {}
func (r *pintaCarta) Objects() []fyne.CanvasObject {
	return append([]fyne.CanvasObject{r.fondo, r.papel, r.foto, r.barra}, r.numero.Objetos()...)
}

func (r *pintaCarta) Layout(t fyne.Size) {
	m := tema.Espacio(1.5)
	r.fondo.Resize(t)
	cuadro := max(t.Width-2*m, 0) // sin colocar aún mide cero
	pag := girada(r.x.pag, r.x.c.giro)
	k := float64(cuadro) / max(pag.Ancho, pag.Alto)
	w, h := float32(pag.Ancho*k), float32(pag.Alto*k)
	pos := fyne.NewPos(m+(cuadro-w)/2, m+(cuadro-h)/2)
	r.papel.Move(pos)
	r.papel.Resize(fyne.NewSize(w, h))
	r.foto.Move(pos.AddXY(tema.Borde, tema.Borde))
	r.foto.Resize(fyne.NewSize(max(w-2*tema.Borde, 0), max(h-2*tema.Borde, 0)))
	r.numero.Colocar((t.Width-r.numero.Ancho())/2, m+cuadro+tema.Espacio(1))
	r.barra.Resize(fyne.NewSize(3, t.Height))
	r.barra.Move(fyne.NewPos(-3, 0))
	if o := r.x.o; o.hueco != r.x.sitio {
		r.barra.Move(fyne.NewPos(t.Width, 0))
	}
}

func (r *pintaCarta) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x, o := r.x, r.x.o
	r.fondo.FillColor, r.fondo.StrokeWidth = color.Transparent, 0
	switch {
	case o.elegidas[x.c.id]:
		r.fondo.FillColor = tema.Color("selected", v)
		r.fondo.StrokeColor, r.fondo.StrokeWidth = tema.Color("border-strong", v), 1
	case x.Encima():
		r.fondo.FillColor = tema.Color("bg-subtle", v)
	}
	if x.Enfocado() {
		r.fondo.StrokeColor, r.fondo.StrokeWidth = tema.Color("focus-ring", v), 2
	}
	r.papel.FillColor, r.papel.StrokeColor = ColorPapel, tema.Color("border", v)
	if img := o.dibujos[x.c.pagina]; img != r.de || x.c.giro != r.giro {
		r.de, r.giro = img, x.c.giro
		r.foto.Image = nil
		if img != nil {
			r.foto.Image = girarImagen(img, x.c.giro)
		}
	}
	r.foto.Hidden = r.foto.Image == nil
	r.barra.FillColor = tema.Color("primary", v)
	ultima := x.sitio == len(o.cartas)-1
	r.barra.Hidden = o.hueco < 0 || o.hueco != x.sitio && (o.hueco != len(o.cartas) || !ultima)
	r.numero.Tenir(tema.Color("text", v))
	r.Layout(x.Size())
	for _, y := range r.Objects() {
		y.Refresh()
	}
}
