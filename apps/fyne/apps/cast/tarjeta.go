// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Medidas de VideoCard: póster 16:9 `rounded-card`, título en dos líneas y autor y
// datos en líneas distintas. Esquinas y jerarquía siguen la forma elegida.
func radioTarjeta() float32 { return tema.Forma("radius-card") }

func escalonTituloTarjeta() tema.Escalon {
	escala := tema.Forma("title-scale")
	tam := tema.TextoSM.Tam * escala
	return tema.Escalon{Tam: tam, Linea: 1.375 * tam}
}

const (
	HuecoPieTarjeta = 3 * 0.25 * tema.Rem
	margenMarcas    = 2 * 0.25 * tema.Rem
	// altoVisto es la barra de lo visto (`h-1`).
	altoVisto = 0.25 * tema.Rem
)

// AltoTarjeta es lo que mide una tarjeta de ese ancho con el título en DOS renglones:
// su tope (`line-clamp-2`), y lo que reservan los esqueletos.
func AltoTarjeta(ancho float32) float32 { return altoTarjetaCon(ancho, 2) }

// altoTarjetaCon es el de una tarjeta con el título en esos renglones.
func altoTarjetaCon(ancho float32, renglones int) float32 {
	return ancho*9/16 + HuecoPieTarjeta + float32(renglones)*escalonTituloTarjeta().Linea + 2*tema.Espacio(1) + 2*tema.TextoXS.Linea
}

// renglonesTitulo es en cuántos renglones cae el título a ese ancho: uno o dos.
func renglonesTitulo(titulo string, ancho float32) int {
	return min(max(len(ui.Repartir(titulo, escalonTituloTarjeta(), ui.PesoTitulo(4), ancho)), 1), 2)
}

// Tarjeta es un vídeo en una rejilla: póster, duración o «EN DIRECTO», título y datos.
// Pulsarla abre el vídeo.
type Tarjeta struct {
	ui.Pulsable

	Video api.CastVideo
	// Propia enseña la visibilidad en vez del autor: en «Tus vídeos» el autor es uno.
	Propia bool
	// SinPie enseña solo el póster (el de «Gestionar»: el título ya está en la página).
	SinPie bool
	// Visto es lo que lleva visto quien está dentro (de 0 a 1): una barra fina al pie
	// del póster. Un directo no la lleva: no hay dónde seguir.
	Visto float64
	// AlOlvidar es el aspa de «Seguir viendo», en el sitio de «Ver después».
	AlOlvidar func()
	// Eligiendo pone la casilla de la selección múltiple; Elegida, marcada. Pulsar la
	// tarjeta la marca en vez de abrirla.
	Eligiendo, Elegida bool
	// AlMantener entra en el modo selección con este vídeo ya marcado (mantener pulsado
	// en el móvil o clic derecho fuera de selección).
	AlMantener func()

	v    Vista
	cols atomic.Uint32 // ancho de CSS del póster, para el radio en píxeles de dispositivo
}

var (
	_ fyne.Widget            = (*Tarjeta)(nil)
	_ fyne.SecondaryTappable = (*Tarjeta)(nil)
)

// TappedSecondary empieza a seleccionar con este vídeo marcado cuando no se está eligiendo.
func (t *Tarjeta) TappedSecondary(*fyne.PointEvent) {
	if t.AlMantener != nil && !t.Eligiendo {
		t.AlMantener()
	}
}

// MantenerDisponible dice al filtro móvil si mantener pulsada la tarjeta inicia selección.
func (t *Tarjeta) MantenerDisponible() bool {
	return t.AlMantener != nil && !t.Eligiendo
}

// NuevaTarjeta crea la tarjeta.
func NuevaTarjeta(v Vista, video api.CastVideo, propia bool, alAbrir func(api.CastVideo)) *Tarjeta {
	t := &Tarjeta{Video: video, Propia: propia, v: v}
	t.Nombre = video.Title
	if v.Visto != nil && !video.EnDirecto() {
		t.Visto = min(v.Visto(video.ID), 1)
	}
	if alAbrir != nil {
		t.AlPulsar = func() { alAbrir(video) }
	}
	t.ExtendBaseWidget(t)
	return t
}

// AccessibilityRole: es un enlace a la página del vídeo.
func (t *Tarjeta) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

// AccessibilityLabel es el título y los datos, como los lee la web.
// Con algo visto, lo dice también (la barra no se ve con un lector de pantalla).
func (t *Tarjeta) AccessibilityLabel() string {
	if t.Eligiendo {
		return t.v.Traduce("select.video", i18n.Vars{"title": t.Video.Title})
	}
	etiqueta := t.Video.Title + ". " + t.datos()
	if t.Visto > 0 {
		etiqueta += ". " + t.v.Traduce("card.watched", i18n.Vars{"percent": t.porcentaje()})
	}
	return etiqueta
}

// porcentaje es lo visto en enteros, como lo escribe la web.
func (t *Tarjeta) porcentaje() int { return int(math.Round(t.Visto * 100)) }

// autor es quien publica; en la biblioteca propia, la visibilidad del vídeo.
func (t *Tarjeta) autor() string {
	if t.Propia {
		return t.v.Traduce(claveVisibilidad(t.Video.Visibility))
	}
	if t.Video.Owner.Name != "" {
		return t.Video.Owner.Name
	}
	return t.v.Traduce("card.untitledOwner")
}

// resumen es la línea de vistas y fecha, sin repetir quien publica.
func (t *Tarjeta) resumen() string {
	v, vid := t.v, t.Video
	var partes []string
	switch {
	case vid.EnDirecto() && vid.Live != nil:
		partes = append(partes, v.Traduce("live.viewers", i18n.Vars{"count": vid.Live.ViewersNow}))
	case vid.Status == api.CastStatusReady:
		if s := v.Traduce("watch.views", i18n.Vars{"count": vid.Views}); s != "" {
			partes = append(partes, s)
		}
	}
	partes = append(partes, Hace(v, vid.Fecha()))
	return strings.Join(partes, " · ")
}

// datos conserva toda la información para el nombre accesible del enlace.
func (t *Tarjeta) datos() string { return t.autor() + " · " + t.resumen() }

type tarjetaRenderer struct {
	t        *Tarjeta
	aro      *ui.Aro
	fondo    *ui.Caja
	marco    *canvas.Rectangle
	glifo    *iconos.Dibujo
	poster   *canvas.Raster
	marca    *ui.Insignia
	pildora  *ui.Caja
	duracion *canvas.Text
	pista    *ui.Caja
	visto    *ui.Caja
	titulo   *ui.Parrafo
	autor    *canvas.Text
	datos    *canvas.Text
	placa    *ui.Caja
	boton    *ui.BotonIcono
	tic      *iconos.Dibujo
	objetos  []fyne.CanvasObject
}

// CreateRenderer arma la tarjeta.
func (t *Tarjeta) CreateRenderer() fyne.WidgetRenderer {
	v := t.v.Variante
	r := &tarjetaRenderer{t: t}
	r.aro = ui.NuevoAro(radioTarjeta(), ui.SinHueco, v)
	r.fondo = ui.NuevaCaja(tema.Color("surface-sunken", v), color.NRGBA{}, radioTarjeta())
	r.marco = canvas.NewRectangle(color.Transparent)
	r.marco.StrokeColor = tema.Color("border-subtle", v)
	r.marco.StrokeWidth = 1
	r.marco.CornerRadius = radioTarjeta()
	glifo := iconos.Video
	if t.Video.Kind == "live" {
		glifo = iconos.Emitir
	}
	r.glifo = iconos.Trazo(glifo, 32, "text-subtle", v)
	r.poster = canvas.NewRaster(r.generar)
	r.poster.ScaleMode = canvas.ImageScaleSmooth
	r.titulo = ui.NuevoParrafo(t.Video.Title, escalonTituloTarjeta(), ui.PesoTitulo(4), "text", v).Recortado(2)
	r.autor = ui.Texto(t.autor(), tema.TextoXS, ui.Normal, tema.Color("text-muted", v))
	r.datos = ui.Texto(t.resumen(), tema.TextoXS, ui.Normal, tema.Color("text-subtle", v))
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.fondo.Objetos()...)
	r.objetos = append(r.objetos, r.glifo.Objeto(), r.poster, r.marco)

	vid := t.Video
	switch {
	case vid.EnDirecto():
		r.marca = InsigniaDirecto(t.v)
	case vid.Status != api.CastStatusReady && vid.Status != "":
		r.marca = ui.NuevaInsignia(t.v.Traduce(claveEstado(vid.Status)), tonoEstado(vid.Status))
	}
	if r.marca != nil {
		r.objetos = append(r.objetos, r.marca)
	}
	if vid.DurationMS > 0 && !vid.EnDirecto() {
		texto := Duracion(time.Duration(vid.DurationMS) * time.Millisecond)
		r.pildora = ui.NuevaCaja(color.NRGBA{A: 204}, color.NRGBA{R: 255, G: 255, B: 255, A: 38}, tema.RadioSM)
		r.duracion = ui.Texto(texto, tema.TextoXS, ui.Medio, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		r.objetos = append(r.objetos, r.pildora.Objetos()...)
		r.objetos = append(r.objetos, r.duracion)
	}
	if t.Visto > 0 {
		v := t.v.Variante
		r.pista = ui.NuevaCaja(color.NRGBA{A: 102}, color.NRGBA{}, altoVisto/2)
		r.visto = ui.NuevaCaja(tema.Color("primary", v), color.NRGBA{}, altoVisto/2)
		r.objetos = append(r.objetos, r.pista.Objetos()...)
		r.objetos = append(r.objetos, r.visto.Objetos()...)
	}
	if !t.SinPie {
		r.objetos = append(r.objetos, r.titulo, r.autor, r.datos)
		r.accesorios()
	}
	r.Refresh()
	return r
}

// accesorios es lo de la esquina de arriba a la derecha: la casilla mientras se elige, el
// aspa de «Seguir viendo» o el reloj de «Ver después».
func (r *tarjetaRenderer) accesorios() {
	t, v := r.t, r.t.v.Variante
	if t.Eligiendo {
		blanco := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		relleno, borde := blanco, tema.Color("border-strong", v)
		if t.Elegida {
			relleno, borde = tema.Color("primary", v), blanco
		}
		r.placa = ui.NuevaCaja(relleno, borde, tema.RadioSM)
		r.objetos = append(r.objetos, r.placa.Objetos()...)
		if t.Elegida {
			r.tic = iconos.TrazoConTinta(iconos.Tic, ladoCasilla-6, tema.Color("on-primary", v))
			r.objetos = append(r.objetos, r.tic.Objeto())
		}
		return
	}
	titulo := i18n.Vars{"title": t.Video.Title}
	switch {
	case t.AlOlvidar != nil:
		r.boton = ui.NuevoBotonIcono(iconos.Cerrar, t.v.Traduce("home.forget", titulo), t.AlOlvidar)
	case t.v.AlDespues != nil && t.Video.Status == api.CastStatusReady:
		icono, clave := iconos.Reloj, "later.add"
		if t.v.EnDespues(t.Video.ID) {
			icono, clave = iconos.Tic, "later.remove"
		}
		r.boton = ui.NuevoBotonIcono(icono, t.v.Traduce(clave, titulo), func() { t.v.AlDespues(t.Video) })
	default:
		return
	}
	r.boton.Lado = max(ui.LadoIconoSM, ui.SueloTactil(ui.LadoIconoSM))
	// Placa propia: sobre un póster cualquiera, un glifo suelto no se ve.
	r.placa = ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.Forma("radius-control"))
	r.objetos = append(r.objetos, r.placa.Objetos()...)
	r.objetos = append(r.objetos, r.boton)
}

// ladoCasilla es el de la casilla de la tarjeta: más grande que la de un formulario,
// porque va sobre una imagen.
const ladoCasilla float32 = 24

// colocarAccesorios los pone en su esquina.
func (r *tarjetaRenderer) colocarAccesorios(ancho float32) {
	if r.placa == nil {
		return
	}
	lado := ladoCasilla
	if r.boton != nil {
		lado = r.boton.Lado
	}
	p := fyne.NewPos(ancho-margenMarcas-lado, margenMarcas)
	ui.MoverCaja(r.placa, p, fyne.NewSize(lado, lado))
	if r.boton != nil {
		r.boton.Move(p)
		r.boton.Resize(fyne.NewSize(lado, lado))
	}
	if r.tic != nil {
		r.tic.Colocar(p.X+3, p.Y+3, lado-6)
	}
}

// generar pide el póster a la caché: aquí solo hay un acierto o un hueco, el trabajo
// va en segundo plano (ver photos.Fototeca.Tesela).
func (r *tarjetaRenderer) generar(w, h int) image.Image {
	teca := r.t.v.Teca
	if teca == nil || r.t.Video.PosterURL == "" {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	radio := radioTarjeta()
	if caja := math.Float32frombits(r.t.cols.Load()); caja > 0 {
		radio *= float32(w) / caja
	}
	if m := teca.Tesela(r.t.Video.ID, w, h, radio); m != nil {
		return m
	}
	return image.NewNRGBA(image.Rect(0, 0, 1, 1))
}

func (r *tarjetaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10*tema.Rem, AltoTarjeta(10*tema.Rem))
}
func (r *tarjetaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *tarjetaRenderer) Destroy()                     {}

func (r *tarjetaRenderer) Layout(t fyne.Size) {
	alto := t.Width * 9 / 16
	caja := fyne.NewSize(t.Width, alto)
	r.aro.Colocar(t)
	r.aro.Ver(r.t.Enfocado())
	ui.MoverCaja(r.fondo, fyne.NewPos(0, 0), caja)
	r.poster.Move(fyne.NewPos(0, 0))
	r.poster.Resize(caja)
	r.marco.Move(fyne.NewPos(0, 0))
	r.marco.Resize(caja)
	r.t.cols.Store(math.Float32bits(t.Width))
	r.glifo.Colocar((t.Width-32)/2, (alto-32)/2, 32)
	if r.marca != nil {
		m := r.marca.MinSize()
		r.marca.Move(fyne.NewPos(margenMarcas, margenMarcas))
		r.marca.Resize(m)
	}
	r.colocarAccesorios(t.Width)
	if r.pildora != nil {
		m := ui.Medir(r.duracion.Text, tema.TextoXS, ui.Medio)
		w, h := m.Width+2*tema.Espacio(1.5), tema.TextoXS.Linea+tema.Espacio(0.5)
		x, y := t.Width-margenMarcas-w, alto-margenMarcas-h
		ui.MoverCaja(r.pildora, fyne.NewPos(x, y), fyne.NewSize(w, h))
		ui.ColocarTexto(r.duracion, tema.TextoXS, x+tema.Espacio(1.5), y+tema.Espacio(0.25))
	}
	if r.visto != nil {
		// La barra de la web es `h-1` a todo el ancho y la recorta el `overflow-hidden`
		// del póster redondeado; aquí no hay recorte, así que va entre las curvas de las
		// esquinas, con los extremos redondos.
		x0 := radioTarjeta()
		ancho := max(t.Width-2*x0, 0)
		y0 := alto - altoVisto
		ui.MoverCaja(r.pista, fyne.NewPos(x0, y0), fyne.NewSize(ancho, altoVisto))
		lleno := max(ancho*float32(r.t.porcentaje())/100, ancho*0.02)
		ui.MoverCaja(r.visto, fyne.NewPos(x0, y0), fyne.NewSize(lleno, altoVisto))
	}
	// El autor va PEGADO al título, tenga uno o dos renglones, como en VideoCard.tsx
	// (`flex flex-col gap-1`). Reservando siempre dos, un título corto dejaba un renglón
	// en blanco entre él y su autor, y parecían de tarjetas distintas.
	y := alto + HuecoPieTarjeta
	altoTitulo := float32(renglonesTitulo(r.t.Video.Title, t.Width)) * escalonTituloTarjeta().Linea
	r.titulo.Move(fyne.NewPos(0, y))
	r.titulo.Resize(fyne.NewSize(t.Width, altoTitulo))
	y += altoTitulo + tema.Espacio(1)
	ui.Truncar(r.autor, r.t.autor(), tema.TextoXS, ui.Normal, t.Width)
	ui.ColocarTexto(r.autor, tema.TextoXS, 0, y)
	y += tema.TextoXS.Linea + tema.Espacio(1)
	ui.Truncar(r.datos, r.t.resumen(), tema.TextoXS, ui.Normal, t.Width)
	ui.ColocarTexto(r.datos, tema.TextoXS, 0, y)
}

func (r *tarjetaRenderer) Refresh() {
	v := r.t.v.Variante
	encima := r.t.Encima() || r.t.Enfocado()
	radio := radioTarjeta()
	r.aro.CambiarRadio(radio)
	r.fondo.CambiarRadio(radio)
	r.marco.CornerRadius = radio
	if encima {
		r.marco.StrokeColor = tema.Color("border-strong", v)
		r.titulo.Tinta = tema.Color("primary-text", v)
	} else {
		r.marco.StrokeColor = tema.Color("border-subtle", v)
		r.titulo.Tinta = tema.Color("text", v)
	}
	if r.t.Elegida {
		r.marco.StrokeColor, r.marco.StrokeWidth = tema.Color("primary", v), 3
	}
	r.marco.Refresh()
	r.titulo.Escalon, r.titulo.Peso = escalonTituloTarjeta(), ui.PesoTitulo(4)
	r.aro.Ver(r.t.Enfocado())
	r.poster.Refresh()
	r.titulo.Refresh()
	canvas.Refresh(r.t)
}

// ---- La rejilla ----

// ColumnasRejilla es `grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4` (REJILLA
// de Estados.tsx), contra el ancho de la VENTANA (son media queries). La cuarta columna
// llega en `2xl:` (1536), no en `xl:`: a 1280, con el menú al lado, cuatro tarjetas se
// quedaban en 231 px de póster y la web pinta tres de 300.
func ColumnasRejilla(ventana float32) int {
	switch {
	case ventana >= ui.Corte2XL:
		return 4
	case ventana >= ui.CorteLG:
		return 3
	case ventana >= ui.CorteSM:
		return 2
	}
	return 1
}

// HuecoFilasRejilla es el `gap-y-6` entre filas de tarjetas: más que el `gap-x-4` de
// entre columnas, para que el pie de una tarjeta no se lea como el de la de debajo.
const HuecoFilasRejilla = 6 * 0.25 * tema.Rem

// Rejilla coloca tarjetas (o sus esqueletos) en columnas iguales con `gap-x-4 gap-y-6`,
// cada fila del alto de su tarjeta más alta, como las filas de `grid`.
func Rejilla(v Vista, hijos ...fyne.CanvasObject) *fyne.Container {
	return container.New(&rejilla{cols: ColumnasRejilla(v.Ventana)}, hijos...)
}

type rejilla struct{ cols int }

func (r *rejilla) columna(ancho float32) float32 {
	return (ancho - float32(r.cols-1)*HuecoRejilla) / float32(r.cols)
}

func (r *rejilla) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, r.AltoCon(objs, float32(r.cols)*12*tema.Rem))
}

// altoDe es lo que pide un hijo a ese ancho: una tarjeta, lo suyo (el título en uno o
// dos renglones); un esqueleto, el tope.
func altoDe(o fyne.CanvasObject, ancho float32) float32 {
	if t, es := o.(*Tarjeta); es {
		return altoTarjetaCon(ancho, renglonesTitulo(t.Video.Title, ancho))
	}
	return AltoTarjeta(ancho)
}

// filas es el alto de cada fila a ese ancho de columna: el de su tarjeta más alta. Con
// todas al tope, una fila de títulos cortos —y en el teléfono, CADA tarjeta de título
// corto— arrastraba un renglón en blanco.
func (r *rejilla) filas(objs []fyne.CanvasObject, columna float32) []float32 {
	altos := make([]float32, 0, (len(objs)+r.cols-1)/r.cols)
	for i, o := range objs {
		if i%r.cols == 0 {
			altos = append(altos, 0)
		}
		f := len(altos) - 1
		altos[f] = max(altos[f], altoDe(o, columna))
	}
	return altos
}

// AltoCon es el de las filas que salen a ese ancho.
func (r *rejilla) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	var alto float32
	for i, h := range r.filas(objs, r.columna(ancho)) {
		if i > 0 {
			alto += HuecoFilasRejilla
		}
		alto += h
	}
	return alto
}

func (r *rejilla) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	w := r.columna(t.Width)
	altos := r.filas(objs, w)
	var y float32
	for i, o := range objs {
		c, f := i%r.cols, i/r.cols
		if c == 0 && f > 0 {
			y += altos[f-1] + HuecoFilasRejilla
		}
		o.Move(fyne.NewPos(float32(c)*(w+HuecoRejilla), y))
		o.Resize(fyne.NewSize(w, altos[f]))
	}
}

// Tarjetas es la rejilla de una lista de vídeos.
// `retocar` cambia cada una antes de pintarla (la casilla, el aspa de «Seguir viendo»).
func Tarjetas(v Vista, videos []api.CastVideo, propias bool, alAbrir func(api.CastVideo), retocar ...func(*Tarjeta)) *fyne.Container {
	hijos := make([]fyne.CanvasObject, len(videos))
	for i, vid := range videos {
		t := NuevaTarjeta(v, vid, propias, alAbrir)
		for _, f := range retocar {
			f(t)
		}
		hijos[i] = t
	}
	return Rejilla(v, hijos...)
}

// seccionVideos es una sección con título y su rejilla; nil si no hay vídeos.
func seccionVideos(v Vista, titulo string, videos []api.CastVideo, alAbrir func(api.CastVideo)) []ui.Bloque {
	if len(videos) == 0 {
		return nil
	}
	return []ui.Bloque{
		{Obj: TituloSeccion(v, titulo), Margen: HuecoTitulo},
		{Obj: Tarjetas(v, videos, false, alAbrir), Margen: HuecoSeccion},
	}
}
