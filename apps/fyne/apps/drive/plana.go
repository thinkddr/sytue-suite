// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # «Recientes» y «Favoritos» en el explorador
//
// Son la misma pantalla que «Mi unidad», como en `PrivateFileBrowser` de la web: el «⋯»
// entero, la selección con su barra, el filtro por tipo, la cuadrícula y las teclas. Eran
// una lista aparte que solo dejaba descargar, compartir y poner la estrella: para
// renombrar o tirar lo que se acababa de encontrar ahí había que ir a buscarlo a su carpeta.
// Cambian la cabecera, que no hay carpeta en la que crear ni ordenar, y que cada elemento
// dice dónde vive.

// esPlana dice si el explorador enseña «Recientes» o «Favoritos» y no una carpeta.
func (e *Explorador) esPlana() bool { return e.Plana != MiUnidad }

// conUbicacion dice si lo que se ve viene de todo el árbol, y no de una carpeta: cada
// elemento lleva la suya, no se ordena por columnas y no hay dónde crear nada.
func (e *Explorador) conUbicacion() bool { return e.EnBusqueda || e.esPlana() }

// ---- Los tramos de «Recientes» ----

// tramoVista es un rótulo de fecha delante del elemento `desde` de lo que se ve.
type tramoVista struct {
	desde  int
	titulo string
}

func (e *Explorador) ahora() time.Time {
	if e.Ahora.IsZero() {
		return time.Now()
	}
	return e.Ahora
}

// enTramos junta lo que se ve en sus tramos, en el orden en que se pintan.
func (e *Explorador) enTramos(els []Elemento) []Elemento {
	out := make([]Elemento, 0, len(els))
	for _, t := range AgruparPorFecha(els, e.ahora()) {
		out = append(out, t.Elementos...)
	}
	return out
}

// tramos son los rótulos de lo que se ve; ninguno fuera de «Recientes».
func (e *Explorador) tramos() []tramoVista {
	if e.Plana != Recientes {
		return nil
	}
	var out []tramoVista
	n := 0
	for _, t := range AgruparPorFecha(e.Visibles(), e.ahora()) {
		out = append(out, tramoVista{desde: n, titulo: e.t(claveGrupo[t.Grupo])})
		n += len(t.Elementos)
	}
	return out
}

// ---- En la lista ----

// filaConRotulo es una fila de la lista de «Recientes»: encima lleva, si es la primera de
// su tramo, el rótulo. Va DENTRO de la fila y no en una propia: así cada fila de la lista es
// un elemento, y las flechas, el rango de Mayús y el arrastre cuentan igual que en una carpeta.
type filaConRotulo struct {
	fondo  *canvas.Rectangle
	rotulo *fyne.Container
	fila   fyne.CanvasObject
}

var _ fyne.Layout = (*filaConRotulo)(nil)

func nuevaFilaConRotulo(fila fyne.CanvasObject) *fyne.Container {
	f := &filaConRotulo{fondo: canvas.NewRectangle(color.NRGBA{}), rotulo: container.NewStack(), fila: fila}
	return container.New(f, f.fondo, f.rotulo, fila)
}

func (f *filaConRotulo) alto() float32 {
	if len(f.rotulo.Objects) == 0 {
		return 0
	}
	return AltoRotuloTramo
}

func (f *filaConRotulo) MinSize([]fyne.CanvasObject) fyne.Size {
	m := f.fila.MinSize()
	return fyne.NewSize(m.Width, m.Height+f.alto())
}

func (f *filaConRotulo) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	alto := f.alto()
	f.fondo.Move(fyne.NewPos(0, 0))
	f.fondo.Resize(t)
	f.rotulo.Move(fyne.NewPos(0, 0))
	f.rotulo.Resize(fyne.NewSize(t.Width, alto))
	f.fila.Move(fyne.NewPos(0, alto))
	f.fila.Resize(fyne.NewSize(t.Width, max(t.Height-alto, 0)))
}

// poner deja la fila con ese rótulo, o sin ninguno.
func (f *filaConRotulo) poner(titulo string) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Opaco: debajo está el velo con el que la lista marca la fila que tiene el puntero.
	f.fondo.FillColor = tema.Color(ui.FondoHoja(), v)
	f.rotulo.Objects = nil
	if titulo != "" {
		f.rotulo.Objects = []fyne.CanvasObject{rotuloTramo(titulo, v)}
	}
	// Lo coloca: con el mismo tamaño que antes, Resize no llega a los hijos nuevos y al
	// repintar la lista el rótulo se iba a la esquina.
	f.rotulo.Refresh()
}

// deRotulo saca la fila de dentro de una con rótulo, y le pone el suyo.
func (e *Explorador) deRotulo(i widget.ListItemID, o fyne.CanvasObject) fyne.CanvasObject {
	c, ok := o.(*fyne.Container)
	if !ok {
		return o
	}
	f, ok := c.Layout.(*filaConRotulo)
	if !ok {
		return o
	}
	titulo := ""
	for _, t := range e.tramosLista {
		if t.desde == i {
			titulo = t.titulo
		}
	}
	f.poner(titulo)
	f.Layout(nil, c.Size())
	return f.fila
}

// ajustarTramos da a la primera fila de cada tramo el alto de su rótulo, y se lo quita a
// las que dejan de serlo. Va detrás de la reserva del «+» flotante (`ui.ReservarEnLista`).
func (e *Explorador) ajustarTramos(antes []tramoVista, lineas int) {
	if e.filas == nil {
		return
	}
	alto := ui.AltoFilaDriveCon(lineas)
	son := map[int]bool{}
	for _, t := range e.tramosLista {
		son[t.desde] = true
	}
	for _, t := range antes {
		// El índice que ahora es de la reserva ya tiene su alto.
		if !son[t.desde] && t.desde < len(e.deLista) {
			e.filas.SetItemHeight(t.desde, alto)
		}
	}
	for i := range son {
		e.filas.SetItemHeight(i, alto+AltoRotuloTramo)
	}
}

// filaEnY es la fila de la lista que hay a esa altura de su contenido; -1, un rótulo.
func (e *Explorador) filaEnY(y float32) int {
	alto := ui.AltoFilaDriveCon(e.filasLineas)
	arriba := float32(0) // lo que miden los rótulos de más arriba
	for _, t := range e.tramosLista {
		empieza := float32(t.desde)*alto + arriba
		if y < empieza {
			break
		}
		if y < empieza+AltoRotuloTramo {
			return -1
		}
		arriba += AltoRotuloTramo
	}
	return int((y - arriba) / alto)
}

// ---- En la cuadrícula ----

// Medidas del rótulo de un tramo en la cuadrícula: `sytue-overline pt-3 pb-2`.
const (
	arribaRotuloRejilla float32 = 3 * 0.25 * tema.Rem
	abajoRotuloRejilla  float32 = 2 * 0.25 * tema.Rem
)

var altoRotuloRejilla = arribaRotuloRejilla + tema.TextoXS.Linea + abajoRotuloRejilla

// bloqueRejilla son las tarjetas [desde, hasta) de un tramo, que empiezan en `y` con una
// fila nueva. Sin tramos, la cuadrícula es un bloque solo.
type bloqueRejilla struct {
	desde, hasta int
	y            float32
}

// bloques reparte la cuadrícula para esas columnas y ese paso entre filas (la tarjeta con
// su hueco).
func (r *rejillaVirtual) bloques(cols int, paso float32) []bloqueRejilla {
	n := len(r.elementos)
	if len(r.tramos) == 0 {
		return []bloqueRejilla{{hasta: n}}
	}
	out := make([]bloqueRejilla, 0, len(r.tramos))
	y := float32(0)
	for i, t := range r.tramos {
		b := bloqueRejilla{desde: t.desde, hasta: n, y: y + altoRotuloRejilla}
		if i+1 < len(r.tramos) {
			b.hasta = r.tramos[i+1].desde
		}
		y = b.y + float32(b.filas(cols))*paso - r.rej.Hueco
		out = append(out, b)
	}
	return out
}

func (b bloqueRejilla) filas(cols int) int { return (b.hasta - b.desde + cols - 1) / cols }

// bloqueDe es en cuál está la tarjeta i.
func bloqueDe(bs []bloqueRejilla, i int) int {
	for k, b := range bs {
		if i < b.hasta {
			return k
		}
	}
	return len(bs) - 1
}

// medidas son las columnas, el ancho y el alto de una tarjeta y los bloques a este ancho.
func (r *rejillaVirtual) medidas(ancho float32) (cols int, col, alto float32, bs []bloqueRejilla) {
	cols, col = r.rej.Columnas(ancho), r.rej.AnchoColumna(ancho)
	alto = r.altoTarjeta(col)
	return cols, col, alto, r.bloques(cols, alto+r.rej.Hueco)
}

// ---- La estrella y la etiqueta de la fila ----

// marcasNombre son las dos que la web pone detrás del nombre en la lista: la estrella de un
// favorito (13 px, rellena) y la etiqueta de sensibilidad, que no va en el teléfono.
type marcasNombre struct {
	estrella *iconos.Dibujo
	chip     *canvas.Rectangle
	texto    *canvas.Text
	rotulo   string
}

const (
	ladoEstrellaFila float32 = 13
	// huecoMarca es el `gap-1.5`; anchoMaxChip, el `max-w-28`.
	huecoMarca   float32 = 1.5 * 0.25 * tema.Rem
	anchoMaxChip float32 = 28 * 0.25 * tema.Rem
)

func nuevasMarcasNombre(v tema.Variante) *marcasNombre {
	m := &marcasNombre{
		estrella: iconos.TrazoLleno(iconos.DriveEstrella, ladoEstrellaFila, "warning-text", v),
		chip:     canvas.NewRectangle(color.NRGBA{}),
		texto:    ui.Texto("", tema.Texto2XS, ui.Medio, tema.Color("text-muted", v)),
	}
	m.chip.CornerRadius, m.chip.StrokeWidth = tema.RadioSM, tema.Borde
	return m
}

func (m *marcasNombre) objetos() []fyne.CanvasObject {
	return []fyne.CanvasObject{m.estrella.Objeto(), m.chip, m.texto}
}

// poner dice cuáles se ven.
func (m *marcasNombre) poner(e *Explorador, el Elemento, v tema.Variante) {
	m.estrella.Ver(el.ID != "" && e.Favoritos[el.ID])
	m.estrella.Tenir("warning-text", v)
	m.rotulo = ""
	if el.Etiqueta != nil && (e.Ventana == 0 || e.Ventana >= ui.CorteSM) {
		m.rotulo = el.Etiqueta.Name
	}
	m.chip.Hidden, m.texto.Hidden = m.rotulo == "", m.rotulo == ""
	m.chip.FillColor, m.chip.StrokeColor = tema.Color("bg-subtle", v), tema.Color("border", v)
	m.texto.Color = tema.Color("text-muted", v)
}

// colocar las pone detrás del nombre, que se recorta para que quepan. El nombre ya está en
// su sitio y tiene `cabe` hasta la columna siguiente.
func (m *marcasNombre) colocar(nombre *canvas.Text, completo string, cabe float32) {
	relleno, borde := tema.Espacio(1.5), tema.Espacio(0.5)
	conEstrella := m.estrella.Objeto().Visible()
	anchoChip, ocupan := float32(0), float32(0)
	if conEstrella {
		ocupan += huecoMarca + ladoEstrellaFila
	}
	if m.rotulo != "" {
		dentro := ui.Truncar(m.texto, m.rotulo, tema.Texto2XS, ui.Medio, anchoMaxChip-2*relleno)
		anchoChip = dentro + 2*relleno
		ocupan += huecoMarca + anchoChip
	}
	if ocupan == 0 {
		return
	}
	ancho := ui.Truncar(nombre, completo, tema.TextoBase, ui.Medio, max(cabe-ocupan, 0))
	nombre.Refresh()
	x := nombre.Position().X + ancho
	medio := nombre.Position().Y + nombre.MinSize().Height/2
	if conEstrella {
		x += huecoMarca
		m.estrella.Colocar(x, medio-ladoEstrellaFila/2, ladoEstrellaFila)
		x += ladoEstrellaFila
	}
	if m.rotulo != "" {
		x += huecoMarca
		alto := tema.Texto2XS.Linea + 2*borde
		m.chip.Move(fyne.NewPos(x, medio-alto/2))
		m.chip.Resize(fyne.NewSize(anchoChip, alto))
		m.chip.Refresh()
		m.texto.Refresh()
		ui.ColocarTexto(m.texto, tema.Texto2XS, x+relleno, medio-tema.Texto2XS.Linea/2)
	}
}

// filaConMarcas pone las marcas a la fila de `ui`, que no las tiene.
type filaConMarcas struct {
	fyne.WidgetRenderer
	a      *filaArrastrable
	marcas *marcasNombre
	nombre *canvas.Text
	objs   []fyne.CanvasObject
}

// CreateRenderer es la fila de `ui` con la estrella y la etiqueta detrás del nombre.
func (a *filaArrastrable) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaConMarcas{WidgetRenderer: a.FilaDrive.CreateRenderer(), a: a, marcas: nuevasMarcasNombre(v)}
	dentro := r.WidgetRenderer.Objects()
	r.nombre = nombreDeFila(dentro)
	r.objs = append(append(r.objs, dentro...), r.marcas.objetos()...)
	r.Refresh()
	return r
}

// nombreDeFila es el texto del nombre: el primero de los tres seguidos —nombre, tamaño y
// fecha— que van delante del filete. La tesela lleva otro, el de la extensión. Nil si `ui`
// cambia ese orden: la fila se queda sin marcas, y lo dice TestLaEstrellaMarcadaVaRellena.
func nombreDeFila(objs []fyne.CanvasObject) *canvas.Text {
	for i := 3; i < len(objs); i++ {
		_, filete := objs[i].(*canvas.Rectangle)
		nombre, a := objs[i-3].(*canvas.Text)
		_, b := objs[i-2].(*canvas.Text)
		_, c := objs[i-1].(*canvas.Text)
		if filete && a && b && c {
			return nombre
		}
	}
	return nil
}

func (r *filaConMarcas) Objects() []fyne.CanvasObject { return r.objs }

func (r *filaConMarcas) Layout(t fyne.Size) {
	r.WidgetRenderer.Layout(t)
	r.colocar(t)
}

func (r *filaConMarcas) Refresh() {
	r.WidgetRenderer.Refresh()
	r.marcas.poner(r.a.e, r.a.el, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.colocar(r.a.Size())
}

// colocar pone las marcas hasta donde empieza la columna de la derecha que se vea.
func (r *filaConMarcas) colocar(t fyne.Size) {
	if r.nombre == nil {
		return
	}
	w := r.a.Ventana
	derecha := t.Width - ui.MargenFila - ui.SueloTactil(ui.LadoMasFila) - ui.HuecoFila
	if w == 0 || w >= ui.CorteMD {
		derecha -= ui.ColFecha + ui.HuecoFila
	}
	if w == 0 || w >= ui.CorteSM {
		derecha -= ui.ColTamano + ui.HuecoFila
	}
	r.marcas.colocar(r.nombre, r.a.Nombre, derecha-r.nombre.Position().X)
}
