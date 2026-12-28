// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # La pantalla de desbloqueo de los datos cifrados
//
// Una sola para toda la suite: la puerta de la bóveda (Drive, Mail, y el Drive de paso de
// la ofimática y de Rooms), la espera y el fallo de quien la monta, la fuente retenida y la
// contraseña de un cuaderno de Notepads. Antes cada sitio pintaba lo suyo —un título en
// negrita pegado arriba, un párrafo a todo el ancho, una barra de lado a lado y los botones
// en fila, que en un teléfono se salían— y abrir los datos parecía un error.
//
// La forma dice en qué punto está antes de leer nada: el emblema (candado, llave, reloj o
// peligro, con el arco girando mientras trabaja), un título corto, una explicación y UNA
// acción principal a lo ancho. Lo que destruye va aparte, bajo un filete, y nunca con el
// aspecto de la salida normal.

// EstadoDesbloqueo elige el emblema y su tono.
type EstadoDesbloqueo uint8

// Los estados de la pantalla.
const (
	// DesbloqueoCerrado pide algo aquí mismo: la contraseña de un cuaderno.
	DesbloqueoCerrado EstadoDesbloqueo = iota
	// DesbloqueoAbriendo trabaja solo: el arco gira alrededor del candado.
	DesbloqueoAbriendo
	// DesbloqueoLlave pide la clave: entrar en Sytue ID o añadir una passkey.
	DesbloqueoLlave
	// DesbloqueoNavegador espera a que la persona termine en el navegador.
	DesbloqueoNavegador
	// DesbloqueoEspera no es un fallo: hay que volver más tarde o decidir algo.
	DesbloqueoEspera
	// DesbloqueoFallo no se ha podido abrir.
	DesbloqueoFallo
	// DesbloqueoBorrado confirma algo que no se puede deshacer.
	DesbloqueoBorrado
	// DesbloqueoAbierto ya está: protegido y a la vista.
	DesbloqueoAbierto
)

// pinta es el icono y los dos colores de cada estado: el trazo y el disco.
func (e EstadoDesbloqueo) pinta(v tema.Variante) (i iconos.Icono, trazo string, disco color.NRGBA) {
	switch e {
	case DesbloqueoLlave:
		i = iconos.Llave
	case DesbloqueoNavegador:
		i = iconos.Globo
	case DesbloqueoEspera:
		return iconos.Reloj, "warning-text", tema.Color("warning-bg", v)
	case DesbloqueoFallo:
		return iconos.Peligro, "danger-text", tema.Color("danger-bg", v)
	case DesbloqueoBorrado:
		return iconos.Papelera, "danger-text", tema.Color("danger-bg", v)
	case DesbloqueoAbierto:
		return iconos.Escudo, "success-text", tema.Color("success-bg", v)
	case DesbloqueoCerrado, DesbloqueoAbriendo:
		i = iconos.Candado
	default:
		i = iconos.Candado
	}
	return i, "primary-text", tokens.ConAlfa(tema.Color("primary", v), 0.12)
}

// trabaja dice si el emblema lleva el arco girando.
func (e EstadoDesbloqueo) trabaja() bool {
	return e == DesbloqueoAbriendo || e == DesbloqueoNavegador
}

// Medidas del emblema: el disco, el icono y el arco que lo rodea a cierta distancia.
const (
	LadoEmblema        float32 = 88
	LadoEmblemaDialogo float32 = 64
	LadoEmblemaFranja  float32 = 44
	discoEmblema       float32 = 0.73
	iconoEmblema       float32 = 0.34
	grosorArcoEmblema  float32 = 3
	barridoArcoEmblema float32 = 96
	// vueltaEmblema es más lenta que la de `Rueda` (700 ms): grande y sola en la pantalla,
	// a esa velocidad mete prisa en vez de decir «ya casi».
	vueltaEmblema = 1300 * time.Millisecond
)

// EmblemaDesbloqueo es la señal de arriba: un disco de color con su icono y, mientras se
// trabaja, un arco que lo rodea. Con «menos movimiento» el arco se queda quieto.
type EmblemaDesbloqueo struct {
	widget.BaseWidget
	Estado EstadoDesbloqueo
	// Lado es el de la caja, arco incluido. Con 0, LadoEmblema.
	Lado float32

	giro animacionSinFin
}

var (
	_ fyne.Widget     = (*EmblemaDesbloqueo)(nil)
	_ fyne.Accessible = (*EmblemaDesbloqueo)(nil)
)

// NuevoEmblemaDesbloqueo crea el emblema de un estado.
func NuevoEmblemaDesbloqueo(estado EstadoDesbloqueo, lado float32) *EmblemaDesbloqueo {
	e := &EmblemaDesbloqueo{Estado: estado, Lado: lado}
	e.ExtendBaseWidget(e)
	return e
}

func (e *EmblemaDesbloqueo) lado() float32 {
	if e.Lado <= 0 {
		return LadoEmblema
	}
	return e.Lado
}

// AccessibilityLabel es vacío: lo que pasa lo dice el título, justo debajo.
func (e *EmblemaDesbloqueo) AccessibilityLabel() string { return "" }

// AccessibilityRole: es un dibujo, no un control.
func (e *EmblemaDesbloqueo) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// CreateRenderer monta el disco, el icono, la pista del arco y el arco.
func (e *EmblemaDesbloqueo) CreateRenderer() fyne.WidgetRenderer {
	r := &emblemaRenderer{
		e: e, disco: canvas.NewCircle(color.NRGBA{}), pista: canvas.NewCircle(color.NRGBA{}),
		arco: canvas.NewArc(0, barridoArcoEmblema, 1, color.NRGBA{}),
	}
	r.Refresh()
	return r
}

type emblemaRenderer struct {
	e            *EmblemaDesbloqueo
	disco, pista *canvas.Circle
	arco         *canvas.Arc
	icono        *iconos.Dibujo
	estado       EstadoDesbloqueo
	variante     tema.Variante
	gira         bool
}

func (r *emblemaRenderer) MinSize() fyne.Size { return fyne.NewSize(r.e.lado(), r.e.lado()) }

func (r *emblemaRenderer) Objects() []fyne.CanvasObject {
	if r.gira {
		r.e.giro.pintada()
	}
	return []fyne.CanvasObject{r.pista, r.disco, r.arco, r.icono.Objeto()}
}

func (r *emblemaRenderer) Destroy() { r.e.giro.parar() }

func (r *emblemaRenderer) Layout(t fyne.Size) {
	lado := min(t.Width, t.Height)
	centro := fyne.NewPos(t.Width/2, t.Height/2)
	poner := func(o fyne.CanvasObject, d float32) {
		o.Resize(fyne.NewSquareSize(d))
		o.Move(centro.SubtractXY(d/2, d/2))
	}
	poner(r.disco, lado*discoEmblema)
	poner(r.pista, lado-grosorArcoEmblema)
	poner(r.icono.Objeto(), r.icono.Medida().Width)
	poner(r.arco, lado)
}

func (r *emblemaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	icono, trazo, disco := r.e.Estado.pinta(v)
	if r.icono == nil || r.estado != r.e.Estado || r.variante != v {
		r.icono = iconos.Trazo(icono, r.e.lado()*iconoEmblema, trazo, v)
		r.estado, r.variante = r.e.Estado, v
	}
	r.disco.FillColor = disco
	acento := tema.Color("primary", v)
	trabaja := r.e.Estado.trabaja()
	// Quieto, la pista es un halo del color del estado: sin él, el disco flota en un hueco.
	r.pista.StrokeWidth, r.pista.StrokeColor, r.pista.FillColor = grosorArcoEmblema, tokens.ConAlfa(acento, 0.16), color.NRGBA{}
	if !trabaja {
		r.pista.StrokeWidth, r.pista.FillColor = 0, color.NRGBA{R: disco.R, G: disco.G, B: disco.B, A: uint8(float32(disco.A) * 0.45)}
	}
	r.arco.FillColor = acento
	r.arco.CutoutRatio = 1 - 2*grosorArcoEmblema/r.e.lado()
	r.arco.CornerRadius = grosorArcoEmblema / 2
	ver(r.arco, trabaja)
	switch gira := trabaja && !MenosMovimiento(); {
	case gira && !r.gira:
		r.e.giro.arrancar(vueltaEmblema, func(p float32) {
			r.arco.StartAngle = 360 * p
			r.arco.EndAngle = 360*p + barridoArcoEmblema
			r.arco.Refresh()
		})
		r.gira = true
	case !gira && r.gira:
		r.e.giro.parar()
		r.gira = false
	}
	if t := r.e.Size(); t.Width > 0 {
		r.Layout(t)
	}
	for _, o := range []fyne.CanvasObject{r.disco, r.pista, r.arco, r.icono.Objeto()} {
		o.Refresh()
	}
}

// Medidas de la pantalla.
const (
	// AnchoDesbloqueo es el de la tarjeta: unas sesenta letras de cuerpo por línea.
	AnchoDesbloqueo float32 = 28 * tema.Rem
	// margenDesbloqueo es el `p-7` de dentro de la tarjeta y margenPantallaDesbloqueo, lo
	// que la separa del borde de la ventana.
	margenDesbloqueo         float32 = 1.75 * tema.Rem
	margenPantallaDesbloqueo float32 = 1.25 * tema.Rem
	// largoCentrado son las letras a partir de las que un texto deja de ir centrado: de
	// cuatro líneas en adelante, buscar dónde empieza cada una cansa.
	largoCentrado = 200
	// esperaTarda es lo que se espera antes de decir que está tardando: con una bóveda
	// normal, abrir son unos segundos.
	esperaTarda = 15 * time.Second
)

// Desbloqueo es la pantalla: rellena los campos y llama a Refresh. Los botones y las
// casillas son de quien la usa, y pueden ser los mismos de un estado a otro: uno escondido
// (`Hide`) no ocupa sitio.
type Desbloqueo struct {
	widget.BaseWidget

	Estado EstadoDesbloqueo
	// Marca es el producto que se abre («Sytue Drive»), encima del título.
	Marca       string
	Titulo      string
	Descripcion string
	// Tarda releva a la explicación si a los `esperaTarda` sigue en DesbloqueoAbriendo:
	// quien mira una rueda medio minuto necesita saber que no se ha colgado.
	Tarda string
	// Codigo es el dato corto que pide soporte ante un fallo, en monoespaciada.
	Codigo string
	// Cuerpo va entre el texto y los botones: la contraseña, las casillas.
	Cuerpo []fyne.CanvasObject
	// Acciones van a lo ancho, una debajo de otra; la primera visible es la principal.
	Acciones []fyne.CanvasObject
	// Discreta va aparte, bajo un filete: lo que destruye.
	Discreta fyne.CanvasObject
	// Nota es la línea de debajo de la tarjeta: quién puede leer esto.
	Nota string
	// Franja la pinta en horizontal y sin tarjeta, para lo que se abre encima de un
	// editor que sigue a la vista (el Drive de paso de la ofimática).
	Franja bool
}

var (
	_ fyne.Widget     = (*Desbloqueo)(nil)
	_ fyne.Accessible = (*Desbloqueo)(nil)
)

// NuevoDesbloqueo crea la pantalla.
func NuevoDesbloqueo(estado EstadoDesbloqueo, titulo, descripcion string) *Desbloqueo {
	d := &Desbloqueo{Estado: estado, Titulo: titulo, Descripcion: descripcion}
	d.ExtendBaseWidget(d)
	return d
}

// CabeceraDesbloqueo es el emblema y su explicación, centrados, para lo que va DENTRO de un
// diálogo: el título y los botones ya los pone el diálogo.
func CabeceraDesbloqueo(estado EstadoDesbloqueo, texto string) *fyne.Container {
	p := NuevoParrafo(texto, tema.TextoBase, Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if len([]rune(texto)) <= largoCentrado {
		p.Alineacion = fyne.TextAlignCenter
	}
	return container.New(Columna{Hueco: tema.Espacio(3)},
		container.New(Columna{Encaja: true}, NuevoEmblemaDesbloqueo(estado, LadoEmblemaDialogo)), p)
}

// Con pone las acciones, la principal primero, y devuelve la pantalla para encadenarla.
func (d *Desbloqueo) Con(acciones ...fyne.CanvasObject) *Desbloqueo {
	d.Acciones = acciones
	return d
}

// AccessibilityLabel junta el título y la explicación.
func (d *Desbloqueo) AccessibilityLabel() string {
	if d.Descripcion == "" {
		return d.Titulo
	}
	return d.Titulo + ". " + d.Descripcion
}

// AccessibilityRole implementa fyne.Accessible.
func (d *Desbloqueo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// CreateRenderer monta la tarjeta dentro de un desplazamiento: en un teléfono apaisado, o
// con la confirmación de vaciar, no cabe entera.
func (d *Desbloqueo) CreateRenderer() fyne.WidgetRenderer {
	r := &desbloqueoRenderer{d: d, centro: &centroDesbloqueo{}}
	r.emblema = NuevoEmblemaDesbloqueo(d.Estado, 0)
	r.tarjeta = NuevaTarjeta("", nil) // solo la caja: el contenido va encima, con su propio alto
	r.lienzo = container.New(r.centro)
	r.desliza = container.NewVScroll(r.lienzo)
	r.fondo, r.filete = canvas.NewRectangle(color.NRGBA{}), canvas.NewRectangle(color.NRGBA{})
	r.rehacer()
	return r
}

type desbloqueoRenderer struct {
	d             *Desbloqueo
	emblema       *EmblemaDesbloqueo
	tarjeta       *Tarjeta
	centro        *centroDesbloqueo
	lienzo        *fyne.Container
	desliza       *container.Scroll
	fondo, filete *canvas.Rectangle // los de la franja
	columna       *fyne.Container   // la de la franja
	reloj         *time.Timer       // el de `Tarda`
	tarde         bool
}

func (r *desbloqueoRenderer) Destroy() { r.pararReloj() }

// vigilar arranca el reloj de `Tarda` al empezar a abrir y lo para al salir de ahí.
func (r *desbloqueoRenderer) vigilar() {
	abriendo := r.d.Estado == DesbloqueoAbriendo && r.d.Tarda != ""
	switch {
	case !abriendo:
		r.pararReloj()
	case r.reloj == nil:
		var este *time.Timer
		este = time.AfterFunc(esperaTarda, func() {
			fyne.Do(func() {
				if r.reloj == este {
					r.tarde = true
					r.Refresh()
				}
			})
		})
		r.reloj = este
	}
}

func (r *desbloqueoRenderer) pararReloj() {
	if r.reloj != nil {
		r.reloj.Stop()
	}
	r.reloj, r.tarde = nil, false
}

// explicacion es la descripción de ahora.
func (r *desbloqueoRenderer) explicacion() string {
	if r.tarde {
		return r.d.Tarda
	}
	return r.d.Descripcion
}

func (r *desbloqueoRenderer) Objects() []fyne.CanvasObject {
	if r.d.Franja {
		return []fyne.CanvasObject{r.fondo, r.emblema, r.columna, r.filete}
	}
	return []fyne.CanvasObject{r.desliza}
}

const (
	margenFranja float32 = 1 * tema.Rem
	anchoFranja  float32 = 48 * tema.Rem
)

func (r *desbloqueoRenderer) anchoColumnaFranja(ancho float32) float32 {
	return max(min(ancho-2*margenFranja-LadoEmblemaFranja-margenFranja, anchoFranja), 1)
}

func (r *desbloqueoRenderer) MinSize() fyne.Size {
	if !r.d.Franja {
		return r.desliza.MinSize()
	}
	ancho := r.d.Size().Width
	if ancho <= 0 {
		ancho = AnchoDesbloqueo
	}
	alto := max(AltoA(r.columna, r.anchoColumnaFranja(ancho)), LadoEmblemaFranja)
	return fyne.NewSize(0, alto+2*margenFranja+tema.Borde)
}

func (r *desbloqueoRenderer) Layout(t fyne.Size) {
	if !r.d.Franja {
		r.centro.ancho = t.Width
		r.desliza.Resize(t)
		r.desliza.Refresh()
		return
	}
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	r.emblema.Move(fyne.NewPos(margenFranja, margenFranja))
	r.emblema.Resize(fyne.NewSquareSize(LadoEmblemaFranja))
	ancho := r.anchoColumnaFranja(t.Width)
	r.columna.Move(fyne.NewPos(2*margenFranja+LadoEmblemaFranja, margenFranja))
	r.columna.Resize(fyne.NewSize(ancho, AltoA(r.columna, ancho)))
}

func (r *desbloqueoRenderer) Refresh() {
	r.rehacer()
	if t := r.d.Size(); t.Width > 0 {
		r.Layout(t)
	}
	canvas.Refresh(r.d)
}

// visibles son los que no son nil ni están escondidos.
func visibles(objs []fyne.CanvasObject) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(objs))
	for _, o := range objs {
		if o != nil && o.Visible() {
			out = append(out, o)
		}
	}
	return out
}

// rehacer arma los textos de ahora alrededor de los controles, que son los mismos.
func (r *desbloqueoRenderer) rehacer() {
	d, v := r.d, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.vigilar()
	descripcion := r.explicacion()
	r.emblema.Estado = d.Estado
	if d.Franja {
		r.rehacerFranja(v)
		return
	}
	r.emblema.Lado = LadoEmblema
	r.emblema.Refresh()
	centrado := func(p *Parrafo) *Parrafo { p.Alineacion = fyne.TextAlignCenter; return p }
	bloques := []Bloque{{Obj: container.New(Columna{Encaja: true}, r.emblema), Margen: tema.Espacio(4)}}
	if d.Marca != "" {
		bloques = append(bloques, Bloque{
			Obj:    centrado(NuevoParrafo(d.Marca, tema.TextoXS, SemiNegrita, "text-subtle", v)),
			Margen: tema.Espacio(1),
		})
	}
	bloques = append(bloques, Bloque{
		Obj: centrado(NuevoParrafo(d.Titulo, EscalonTitulo(3), PesoTitulo(3), "text", v)), Margen: tema.Espacio(2),
	})
	if descripcion != "" {
		p := NuevoParrafo(descripcion, tema.TextoBase, Normal, "text-muted", v)
		if len([]rune(descripcion)) <= largoCentrado {
			centrado(p)
		}
		bloques = append(bloques, Bloque{Obj: p, Margen: tema.Espacio(2)})
	}
	if d.Codigo != "" {
		bloques = append(bloques, Bloque{
			Obj: centrado(NuevoParrafo(d.Codigo, tema.TextoXS, Normal, "text-subtle", v)), Margen: tema.Espacio(1),
		})
	}
	bloques[len(bloques)-1].Margen = tema.Espacio(5)
	if c := visibles(d.Cuerpo); len(c) > 0 {
		bloques = append(bloques, Bloque{Obj: container.New(Columna{Hueco: tema.Espacio(3)}, c...), Margen: tema.Espacio(5)})
	}
	if a := visibles(d.Acciones); len(a) > 0 {
		bloques = append(bloques, Bloque{Obj: container.New(Columna{Hueco: tema.Espacio(2)}, a...), Margen: tema.Espacio(4)})
	}
	if d.Discreta != nil && d.Discreta.Visible() {
		filete := canvas.NewRectangle(bordeDePanel(v))
		filete.SetMinSize(fyne.NewSize(0, tema.Borde))
		bloques = append(bloques,
			Bloque{Obj: filete, Margen: tema.Espacio(3)},
			Bloque{Obj: container.New(Columna{Encaja: true, Tope: true}, d.Discreta)})
	}
	bloques[len(bloques)-1].Margen = 0
	nota := centrado(NuevoParrafo(d.Nota, tema.TextoXS, Normal, "text-subtle", v))
	ver(nota, d.Nota != "")
	r.lienzo.Objects = []fyne.CanvasObject{r.tarjeta, PilaBloques(bloques...), nota}
	r.lienzo.Refresh()
}

func (r *desbloqueoRenderer) rehacerFranja(v tema.Variante) {
	d := r.d
	r.emblema.Lado = LadoEmblemaFranja
	r.emblema.Refresh()
	r.fondo.FillColor, r.filete.FillColor = tema.Color(fondoPanel, v), bordeDePanel(v)
	textos := []fyne.CanvasObject{NuevoParrafo(d.Titulo, tema.TextoBase, SemiNegrita, "text", v)}
	if descripcion := r.explicacion(); descripcion != "" {
		textos = append(textos, NuevoParrafo(descripcion, tema.TextoSM, Normal, "text-muted", v))
	}
	if d.Codigo != "" {
		textos = append(textos, NuevoParrafo(d.Codigo, tema.TextoXS, Normal, "text-subtle", v))
	}
	piezas := []fyne.CanvasObject{container.New(Columna{Hueco: tema.Espacio(1)}, textos...)}
	piezas = append(piezas, visibles(d.Cuerpo)...)
	acciones := visibles(d.Acciones)
	if d.Discreta != nil && d.Discreta.Visible() {
		acciones = append(acciones, d.Discreta)
	}
	if len(acciones) > 0 {
		fila := FilaAuto{Hueco: tema.Espacio(2), SaltoFila: tema.Espacio(2), Derecha: len(acciones), Partir: true}
		piezas = append(piezas, container.New(fila, acciones...))
	}
	r.columna = container.New(Columna{Hueco: tema.Espacio(3)}, piezas...)
	r.columna.Refresh() // los controles son los mismos de antes, con otra variante o apagados
}

// centroDesbloqueo coloca la tarjeta, su contenido y la nota: la tarjeta en el centro de la
// ventana, un poco por encima del medio, y la nota debajo. En un teléfono no hay tarjeta: el
// contenido va sobre el fondo, de lado a lado.
type centroDesbloqueo struct {
	// ancho es el que va a tener: `MinSize` no lo recibe y el alto depende de él.
	ancho float32
}

func (c *centroDesbloqueo) medidas(ancho float32) (tarjeta, margen float32, conCaja bool) {
	if ancho <= 0 {
		ancho = AnchoDesbloqueo + 2*margenPantallaDesbloqueo
	}
	if ancho < AnchoDesbloqueo+4*margenPantallaDesbloqueo {
		return ancho, margenPantallaDesbloqueo, false
	}
	return AnchoDesbloqueo, margenDesbloqueo, true
}

func (c *centroDesbloqueo) altos(objs []fyne.CanvasObject, ancho float32) (tarjeta, nota float32) {
	w, m, _ := c.medidas(ancho)
	tarjeta = AltoA(objs[1], w-2*m) + 2*m
	if objs[2].Visible() {
		nota = tema.Espacio(4) + AltoA(objs[2], w-2*m)
	}
	return tarjeta, nota
}

// MinSize no pide ancho: la ventana puede encoger hasta el de un teléfono.
func (c *centroDesbloqueo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	tarjeta, nota := c.altos(objs, c.ancho)
	return fyne.NewSize(0, tarjeta+nota+2*margenPantallaDesbloqueo)
}

func (c *centroDesbloqueo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	w, m, conCaja := c.medidas(t.Width)
	alto, nota := c.altos(objs, t.Width)
	x := float32(int((t.Width - w) / 2))
	// Al 42 % del alto y no a la mitad: el centro óptico de una tarjeta sola está algo por
	// encima del geométrico.
	y := float32(int(max((t.Height-alto-nota)*0.42, margenPantallaDesbloqueo)))
	ver(objs[0], conCaja)
	objs[0].Move(fyne.NewPos(x, y))
	objs[0].Resize(fyne.NewSize(w, alto))
	objs[1].Move(fyne.NewPos(x+m, y+m))
	objs[1].Resize(fyne.NewSize(w-2*m, alto-2*m))
	objs[2].Move(fyne.NewPos(x+m, y+alto+tema.Espacio(4)))
	objs[2].Resize(fyne.NewSize(w-2*m, max(nota-tema.Espacio(4), 0)))
}
