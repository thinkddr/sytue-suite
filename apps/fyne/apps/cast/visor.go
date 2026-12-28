// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Mando es lo que el visor le pide al reproductor. Lo cumple `video.Reproductor`; los
// tests ponen uno de mentira. En directo no hay mando: solo se mira.
type Mando interface {
	Alternar()
	Buscar(time.Duration)
	Posicion() time.Duration
	Duracion() time.Duration
	Pausado() bool
	Silenciar(bool)
	Silenciado() bool
	Volumen(float64)
}

// Visor es el reproductor de la página de un vídeo (Player y LivePlayer de la web): el
// cuadro negro 16:9 con la imagen y, debajo, la barra de mandos.
//
// Vive en App y no se rehace al repintar la página: los fotogramas le llegan 30 veces
// por segundo y rehacer la página cada vez sería absurdo. Se rehace solo su barra.
type Visor struct {
	v Vista

	// Mando es el reproductor de un vídeo bajo demanda; nil, sin mandos de tiempo.
	Mando Mando
	// Directo pinta la marca «EN DIRECTO» y los espectadores en vez de la barra de tiempo.
	Directo bool
	Viendo  int
	// SinSonido es que el directo está silenciado: no hay Mando que lo diga.
	SinSonido  bool
	AlAmpliar  func()
	AlSilencio func()
	// AlVelocidad abre el menú de velocidad y repetir («1×»); nil, sin menú (directo).
	AlVelocidad func(disparador fyne.CanvasObject)
	// Velocidad es el factor en curso (1 por defecto), que se pinta en el botón («1×»).
	Velocidad float64
	// AlCalidad abre el menú de calidad colgado de su engranaje; nil, sin menú (un
	// directo, o un vídeo con una sola calidad).
	AlCalidad func(disparador fyne.CanvasObject)
	// ConCalidad indica que el vídeo ofrece varias calidades en su engranaje.
	ConCalidad bool
	// AlPiP saca el vídeo a la ventana de imagen dentro de imagen; nil, sin botón.
	AlPiP func()
	// AlMedir avisa del tamaño del cuadro (en unidades de Fyne) cuando cambia: al
	// redimensionar la ventana o pasar a pantalla completa. Lo usa la calidad
	// «Automática».
	AlMedir func(fyne.Size)
	// AlDesdeInicio es «Empezar desde el principio», sobre el cuadro, cuando el vídeo
	// sigue donde se dejó (reanudar.go); nil, no se ofrece.
	AlDesdeInicio func()
	// Retomado es desde dónde sigue el vídeo cuando se ofrece volver al principio.
	Retomado time.Duration

	// Capitulos son los de la descripción (marcas en la barra, anterior y siguiente);
	// Tramo, el que se repite. AlCapitulo salta al anterior (−1) o al siguiente (1).
	Capitulos  []Capitulo
	Tramo      Tramo
	AlCapitulo func(sentido int)
	// AlMas abre «Más opciones»; nil, sin botón. MasActivo lo resalta: hay un tramo o un
	// temporizador en marcha, que si no se ven no se sabe por qué se para el vídeo.
	AlMas     func(disparador fyne.CanvasObject)
	MasActivo bool
	// AlCine entra y sale del modo cine (solo en ventana ancha); nil, sin botón.
	AlCine func()
	Cine   bool
	// Ampliado es que está a pantalla completa (ampliado.go), y AlMover avisa del puntero
	// sobre el vídeo (false, al salir de él).
	Ampliado bool
	AlMover  func(dentro bool)
	// AlVolumen avisa de que se ha movido el volumen, para recordarlo.
	AlVolumen func(float64)

	// volumen es el del deslizador, de 0 a 1 (el reproductor no lo devuelve).
	volumen float64

	medido fyne.Size

	fondo      *canvas.Rectangle
	imagen     *canvas.Image
	aviso      fyne.CanvasObject
	inicio     *ui.Boton
	fondoBarra *canvas.Rectangle
	lineaBarra *canvas.Rectangle
	barra      *fyne.Container
	barraCaja  *fyne.Container
	toque      *toque
	raiz       *fyne.Container
	tiempo     *canvas.Text
	progreso   *progresoVisor
	boton      *ui.BotonIcono
	capitulo   *canvas.Text
	// vecinos son los botones de capítulo anterior y siguiente (nil sin capítulos).
	vecinos [2]*ui.BotonIcono
	// frase es la caja de los subtítulos; encima, lo que tapa el cuadro («A continuación»).
	frase  *fraseVisor
	encima fyne.CanvasObject
}

// NuevoVisor crea el visor vacío (negro, con el póster si se le pone).
func NuevoVisor(v Vista) *Visor {
	x := &Visor{v: v, volumen: 1}
	x.fondo = canvas.NewRectangle(color.NRGBA{A: 255})
	x.fondo.CornerRadius = tema.Forma("radius-card")
	x.imagen = canvas.NewImageFromImage(nil)
	x.imagen.CornerRadius = tema.Forma("radius-card")
	x.imagen.FillMode = canvas.ImageFillContain
	x.imagen.ScaleMode = canvas.ImageScaleSmooth
	x.fondoBarra = canvas.NewRectangle(tema.Color("surface", v.Variante))
	x.lineaBarra = canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
	x.barra = container.NewWithoutLayout()
	x.barraCaja = container.New(&fondoBarraLayout{}, x.fondoBarra, x.lineaBarra, x.barra)
	// Tocar el vídeo lo pausa o lo sigue, como en cualquier reproductor de teléfono (y
	// como el clic sobre el <video> de la web).
	x.toque = &toque{al: x.alternar, x: x}
	x.toque.ExtendBaseWidget(x.toque)
	x.frase = nuevaFrase()
	x.raiz = container.New(&visorLayout{x: x}, x.fondo, x.imagen, x.toque, x.barraCaja, x.frase)
	return x
}

// Objeto es lo que se cuelga de la página.
func (x *Visor) Objeto() fyne.CanvasObject { return x.raiz }

// Imagen pone el fotograma (o el póster). En el hilo de la interfaz.
func (x *Visor) Imagen(img image.Image) {
	x.imagen.Image = img
	x.imagen.Refresh()
}

// Medido es el tamaño del cuadro en el último reparto (unidades de Fyne).
func (x *Visor) Medido() fyne.Size { return x.medido }

// TieneImagen dice si hay algo pintado.
func (x *Visor) TieneImagen() bool { return x.imagen.Image != nil }

// Aviso pone un mensaje encima del cuadro negro («procesando», «el directo no ha
// empezado»). Vacío lo quita. `rueda` añade el indicador de trabajo.
func (x *Visor) Aviso(texto string, rueda bool) {
	if rueda {
		x.ponerAviso(texto, ui.NuevaRuedaCon(ui.LadoRueda, tintaAvisoVisor), 0x80)
		return
	}
	x.ponerAviso(texto, nil, 0xcc)
}

// Error es el aviso de que el vídeo no se puede reproducir, con su icono.
func (x *Visor) Error(texto string) {
	x.ponerAviso(texto, iconos.TrazoConTinta(iconos.Aviso, ui.LadoRueda, tintaAvisoVisor).Objeto(), 0xcc)
}

var tintaAvisoVisor = color.NRGBA{R: 255, G: 255, B: 255, A: 230}

// ponerAviso lo pone sobre un velo (`bg-black/80`): debajo puede haber un fotograma claro.
func (x *Visor) ponerAviso(texto string, encima fyne.CanvasObject, velo uint8) {
	if x.aviso != nil {
		x.raiz.Objects = sinObjeto(x.raiz.Objects, x.aviso)
	}
	x.aviso = nil
	if texto != "" {
		hijos := []fyne.CanvasObject{canvas.NewRectangle(color.NRGBA{A: velo})}
		if encima != nil {
			hijos = append(hijos, encima)
		}
		hijos = append(hijos, ui.NuevoParrafoConTinta(texto, tema.TextoSM, ui.Medio, tintaAvisoVisor))
		x.aviso = container.New(&avisoVisor{}, hijos...)
		x.raiz.Objects = append(x.raiz.Objects, x.aviso)
	}
	x.raiz.Refresh()
}

// dosFilas dice si la barra lleva el progreso en una fila propia encima de los mandos
// (todo vídeo bajo demanda, como Player.tsx). Los directos y el PiP van en una sola fila.
func (x *Visor) dosFilas() bool { return x.Mando != nil && !x.Directo }

func (x *Visor) ladoMando() float32 {
	lado := ui.SueloTactil(ui.LadoIconoLG)
	if x.v.Movil {
		lado = max(lado, ui.SueloTactilBarra)
	}
	return lado
}

func (x *Visor) altoProgreso() float32 {
	h := max(tema.Espacio(5), ui.AltoDeslizador())
	if x.v.Movil {
		h = max(h, ui.SueloTactilDeslizador)
	}
	return h
}

func (x *Visor) altoBarra() float32 {
	if x.dosFilas() {
		return x.altoProgreso() + tema.Espacio(1) + x.ladoMando() + tema.Espacio(1.5)
	}
	return max(altoBarraVisor, x.ladoMando()+tema.Espacio(2))
}

// ponerVariante cambia de claro a oscuro: con el vídeo en pausa nadie más rehace los
// mandos, y se quedaban con los colores de antes.
func (x *Visor) ponerVariante(v tema.Variante) {
	if x.v.Variante != v {
		x.v.Variante = v
		x.Rehacer()
	}
}

// Rehacer vuelve a armar la barra de mandos con el estado del mando: se llama al
// cambiar pausa, silencio o espectadores, y cada medio segundo para el tiempo.
func (x *Visor) Rehacer() {
	v := x.v
	x.fondoBarra.FillColor = tema.Color("surface", v.Variante)
	x.lineaBarra.FillColor = tema.Color("border-subtle", v.Variante)
	x.fondoBarra.Refresh()
	x.lineaBarra.Refresh()
	ladoMando := x.ladoMando()
	mando := func(icono iconos.Icono, rotulo string, al func(), activo bool) *ui.BotonIcono {
		b := botonVisor(icono, rotulo, x.sinFoco(al), activo)
		b.Lado = ladoMando
		return b
	}
	silencio := x.SinSonido || (x.Mando != nil && x.Mando.Silenciado())
	glifoSil, rotuloSil := iconos.Voz, "player.mute"
	if silencio {
		glifoSil, rotuloSil = iconos.VozApagada, "player.unmute"
	}
	botonSilencio := mando(glifoSil, v.Traduce(rotuloSil), x.AlSilencio, x.AlSilencio != nil)
	volumen := x.deslizadorVolumen()
	if x.dosFilas() {
		glifo, rotulo := iconos.Pausa, "player.pause"
		if x.Mando.Pausado() {
			glifo, rotulo = iconos.Reproducir, "player.play"
		}
		x.boton = mando(glifo, v.Traduce(rotulo), x.Mando.Alternar, true)
		d := x.Mando.Duracion()
		x.progreso = nuevoProgreso(d, x.Mando.Posicion(), v.Traduce("player.seek"), x.Mando.Buscar)
		x.progreso.capitulos, x.progreso.tramo = x.Capitulos, x.Tramo
		x.tiempo = ui.Texto(x.textoTiempo(), tema.TextoXS, ui.Medio, tema.Color("text-muted", v.Variante))

		izquierda := []fyne.CanvasObject{x.boton}
		x.vecinos = [2]*ui.BotonIcono{}
		var anchos []fyne.CanvasObject // lo que solo cabe en un reproductor ancho
		if x.AlCapitulo != nil && len(x.Capitulos) > 0 {
			for i, c := range []struct {
				icono   iconos.Icono
				clave   string
				sentido int
			}{{iconos.ChevronIzquierda, "player.previousChapter", -1}, {iconos.ChevronDerecha, "player.nextChapter", 1}} {
				x.vecinos[i] = mando(c.icono, v.Traduce(c.clave), func() { x.AlCapitulo(c.sentido) }, true)
				anchos = append(anchos, x.vecinos[i])
			}
			x.apagarVecinos()
			izquierda = append(izquierda, anchos...)
		}
		izquierda = append(izquierda, botonSilencio)
		if volumen != nil {
			izquierda = append(izquierda, volumen)
			anchos = append(anchos, volumen)
		}
		izquierda = append(izquierda, x.tiempo)
		x.capitulo = nil
		if len(x.Capitulos) > 0 {
			x.capitulo = ui.Texto(x.tituloCapitulo(), tema.TextoXS, ui.Normal, tema.Color("text-muted", v.Variante))
			izquierda = append(izquierda, x.capitulo)
			anchos = append(anchos, x.capitulo)
		}

		derecha, pip := x.mandosDerecha(mando)
		hijos := make([]fyne.CanvasObject, 0, 1+len(izquierda)+len(derecha))
		hijos = append(hijos, x.progreso)
		hijos = append(hijos, izquierda...)
		hijos = append(hijos, derecha...)
		x.barra.Objects = hijos
		x.barra.Layout = &barraVisor{
			dosFilas:     true,
			altoProgreso: x.altoProgreso(),
			ladoMando:    ladoMando,
			alto:         x.altoBarra(),
			derecha:      len(derecha),
			anchos:       anchos,
			capitulo:     x.capitulo,
			tituloCap:    x.tituloCapitulo,
			tiempo:       x.tiempo,
			pip:          pip,
		}
	} else {
		var hijos []fyne.CanvasObject
		if x.Directo {
			hijos = append(hijos, InsigniaDirecto(v),
				ui.Texto(v.Traduce("live.viewers", i18n.Vars{"count": x.Viendo}), tema.TextoXS, ui.Medio, tema.Color("text-muted", v.Variante)))
		}
		derecha := []fyne.CanvasObject{botonSilencio}
		if volumen != nil {
			derecha = append(derecha, volumen)
		}
		derecha = append(derecha, x.botonAmpliar(mando))
		hijos = append(hijos, derecha...)
		x.barra.Objects = hijos
		x.barra.Layout = &barraVisor{directo: true, derecha: len(derecha), volumen: volumen, alto: x.altoBarra()}
	}
	x.barra.Refresh()
	x.rehacerInicio()
	x.raiz.Refresh()
}

// deslizadorVolumen es nil sin nada que suene.
func (x *Visor) deslizadorVolumen() fyne.CanvasObject {
	if x.Mando == nil {
		return nil
	}
	vol := ui.NuevoDeslizador(0, 1, x.volumen, func(f float64) {
		x.volumen = f
		x.Mando.Volumen(f)
		if x.AlVolumen != nil {
			x.AlVolumen(f)
		}
	}).Con(x.v.Traduce("player.volume"))
	vol.Paso = 0.05
	return container.New(&anchoFijo{ancho: 5 * tema.Rem}, vol)
}

// mandosDerecha son los de la derecha de un vídeo; `pip`, el que se esconde si no cabe.
func (x *Visor) mandosDerecha(mando func(iconos.Icono, string, func(), bool) *ui.BotonIcono) (derecha []fyne.CanvasObject, pip fyne.CanvasObject) {
	v := x.v
	if x.AlVelocidad != nil {
		vel := x.Velocidad
		if vel <= 0 {
			vel = 1
		}
		etiquetaVel := i18n.FormatNumber(v.T.Locale(), vel) + "×"
		var bVel *ui.Boton
		bVel = ui.NuevoBoton(etiquetaVel, x.sinFoco(func() { x.AlVelocidad(bVel) })).Con(ui.Fantasma, ui.TallaSM)
		bVel.Rotulo = v.Traduce("player.speedNow", i18n.Vars{"rate": etiquetaVel})
		derecha = append(derecha, bVel)
	}
	if x.AlCalidad != nil {
		var b *ui.BotonIcono
		b = mando(iconos.Ajustes, v.Traduce("player.quality"), func() { x.AlCalidad(b) }, true)
		derecha = append(derecha, b)
	}
	if x.AlMas != nil {
		var b *ui.BotonIcono
		b = mando(iconos.Puntos, v.Traduce("player.more"), func() { x.AlMas(b) }, true)
		b.Pulsado = x.MasActivo
		derecha = append(derecha, b)
	}
	if x.AlCine != nil {
		rotulo := "player.cinema"
		if x.Cine {
			rotulo = "player.exitCinema"
		}
		b := mando(iconos.AjustarAncho, v.Traduce(rotulo), x.AlCine, true)
		b.Pulsado = x.Cine
		derecha = append(derecha, b)
	}
	if x.AlPiP != nil {
		pip = mando(iconos.ImagenEnImagen, v.Traduce("player.pip"), x.AlPiP, true)
		derecha = append(derecha, pip)
	}
	derecha = append(derecha, x.botonAmpliar(mando))
	return derecha, pip
}

// botonAmpliar entra en la pantalla completa y sale de ella.
func (x *Visor) botonAmpliar(mando func(iconos.Icono, string, func(), bool) *ui.BotonIcono) *ui.BotonIcono {
	icono, clave := iconos.Maximizar, "player.fullscreen"
	if x.Ampliado {
		icono, clave = iconos.Minimizar, "player.exitFullscreen"
	}
	return mando(icono, x.v.Traduce(clave), x.AlAmpliar, x.AlAmpliar != nil)
}

// rehacerInicio pone o quita «Empezar desde el principio» (el botón de arriba a la
// izquierda del Player de la web).
func (x *Visor) rehacerInicio() {
	if x.inicio != nil {
		x.raiz.Objects = sinObjeto(x.raiz.Objects, x.inicio)
		x.inicio = nil
	}
	if x.AlDesdeInicio == nil || x.Mando == nil || x.Directo || x.encima != nil {
		return
	}
	b := ui.NuevoBoton(x.v.Traduce("player.restart"), x.AlDesdeInicio)
	if x.Retomado > 0 {
		// La web lo anuncia al empezar; aquí lo dice el botón que lo deshace.
		b.Rotulo = x.v.Traduce("player.resumedAt", i18n.Vars{"time": Duracion(x.Retomado)}) + ". " + b.Texto
	}
	b.Variante, b.Icono, b.Talla = ui.Secundario, iconos.Rotar, ui.TallaSM
	if (x.v.Ventana > 0 && x.v.Ventana < ui.CorteSM) || x.v.Movil || ui.EsTactil() {
		// Por debajo de sm o con el dedo, un objetivo de 44 px como el `max-sm:h-11` de la web.
		b.Talla = ui.TallaLG
	}
	x.inicio = b
	x.raiz.Objects = append(x.raiz.Objects, b)
}

// TieneInicio dice si se ofrece «Empezar desde el principio».
func (x *Visor) TieneInicio() bool { return x.inicio != nil }

// DesdeInicio pulsa «Empezar desde el principio».
func (x *Visor) DesdeInicio() {
	if x.AlDesdeInicio != nil {
		x.AlDesdeInicio()
	}
}

// alternar es tocar el vídeo: pausa o sigue. En directo no hay nada que pausar.
func (x *Visor) alternar() {
	if x.Mando == nil || x.Directo {
		return
	}
	x.Mando.Alternar()
	x.Rehacer()
}

// toque es la superficie del vídeo que se pulsa.
type toque struct {
	widget.BaseWidget
	al func()
	x  *Visor
}

var _ desktop.Hoverable = (*toque)(nil)

func (t *toque) mover(dentro bool) {
	if t.x != nil && t.x.AlMover != nil {
		t.x.AlMover(dentro)
	}
}

// MouseIn, MouseMoved y MouseOut despiertan los mandos de la pantalla completa.
func (t *toque) MouseIn(*desktop.MouseEvent) { t.mover(true) }

// MouseMoved es el puntero moviéndose sobre el vídeo.
func (t *toque) MouseMoved(*desktop.MouseEvent) { t.mover(true) }

// MouseOut es el puntero que se va, a la barra de mandos.
func (t *toque) MouseOut() { t.mover(false) }

func (t *toque) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// Tapped pausa o sigue.
func (t *toque) Tapped(*fyne.PointEvent) {
	if t.al != nil {
		t.al()
	}
}

// Avanzar actualiza el tiempo y la barra de progreso sin rehacer nada.
func (x *Visor) Avanzar() {
	if x.Mando == nil || x.tiempo == nil {
		return
	}
	x.tiempo.Text = x.textoTiempo()
	x.tiempo.Refresh()
	x.progreso.Valor = x.Mando.Posicion().Seconds()
	x.progreso.Refresh()
	x.apagarVecinos()
	if x.capitulo != nil {
		x.capitulo.Text = x.tituloCapitulo()
	}
	x.barra.Refresh()
}

// apagarVecinos deja inerte el botón de capítulo que no lleva a ninguna parte.
func (x *Visor) apagarVecinos() {
	for i, sentido := range []int{-1, 1} {
		b := x.vecinos[i]
		if b == nil {
			continue
		}
		if _, hay := CapituloVecino(x.Capitulos, x.Mando.Posicion(), sentido); b.Inerte == hay {
			b.Inerte = !hay
			b.Refresh()
		}
	}
}

// tituloCapitulo es el del capítulo por el que va, o "" antes del primero.
func (x *Visor) tituloCapitulo() string {
	if x.Mando == nil {
		return ""
	}
	if i := CapituloEn(x.Capitulos, x.Mando.Posicion()); i >= 0 {
		return x.Capitulos[i].Titulo
	}
	return ""
}

// sinFoco suelta el foco antes de hacer `al`. Pulsar un mando le da el foco y Rehacer lo
// sustituye por otro: las teclas del reproductor iban a un botón que ya no estaba.
func (x *Visor) sinFoco(al func()) func() {
	if al == nil {
		return nil
	}
	return func() {
		if c := fyne.CurrentApp().Driver().CanvasForObject(x.raiz); c != nil {
			c.Unfocus()
		}
		al()
	}
}

// Frase pone el subtítulo de ahora; "", ninguno.
func (x *Visor) Frase(texto string) { x.frase.poner(texto) }

// Encima tapa el cuadro con algo que se pulsa («A continuación»); nil lo quita.
func (x *Visor) Encima(o fyne.CanvasObject) {
	if x.encima != nil {
		x.raiz.Objects = sinObjeto(x.raiz.Objects, x.encima)
	}
	x.encima = o
	if o != nil {
		x.raiz.Objects = append(x.raiz.Objects, o)
	}
	x.raiz.Refresh()
}

func (x *Visor) textoTiempo() string {
	return Duracion(x.Mando.Posicion()) + " / " + Duracion(x.Mando.Duracion())
}

// botonVisor es un mando cuadrado de la barra (el IconButton de la web, talla LG), con
// los glifos de Player.tsx: todos del catálogo y de trazo, como la web. Eran propios, y
// reproducir y pausa iban rellenos junto a los de trazo del catálogo.
func botonVisor(icono iconos.Icono, rotulo string, al func(), activo bool) *ui.BotonIcono {
	b := botonIconoVisor(icono, rotulo, al)
	b.Inerte = !activo
	return b
}

// botonIconoVisor es un mando de la barra que siempre responde.
func botonIconoVisor(icono iconos.Icono, rotulo string, al func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(icono, rotulo, al)
	b.Lado, b.TamIcono = ui.LadoIconoLG, iconos.TallaMD
	return b
}

// Medidas del visor: la barra es `h-11 px-2 gap-2`.
var (
	altoBarraVisor           = tema.Espacio(11)
	margenBarra              = tema.Espacio(2)
	anchoProgresoMin float32 = 6 * tema.Rem
)

// AltoVisor es lo que mide el visor a un ancho: el cuadro 16:9 más la barra.
func AltoVisor(ancho float32) float32 { return ancho*9/16 + altoBarraVisor }

type visorLayout struct{ x *Visor }

func (l *visorLayout) altoBarra() float32 {
	if l.x != nil {
		return l.x.altoBarra()
	}
	return altoBarraVisor
}

func (l *visorLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(16*tema.Rem, 16*tema.Rem*9/16+l.altoBarra())
}

// AltoCon: el del cuadro a ese ancho más la barra.
func (l *visorLayout) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	return ancho*9/16 + l.altoBarra()
}

func (l *visorLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	hb := l.altoBarra()
	alto := max(t.Height-hb, 0)
	cuadro := fyne.NewSize(t.Width, alto)
	if x := l.x; x != nil {
		radio := tema.Forma("radius-card")
		// Por debajo de sm el vídeo va a sangre (`max-sm:*:rounded-none`); el resto
		// conserva las esquinas de tarjeta, también al cambiar la forma abierto.
		if (x.v.Ventana > 0 && x.v.Ventana < ui.CorteSM) || x.Cine || x.Ampliado {
			radio = 0
		}
		x.fondo.CornerRadius, x.imagen.CornerRadius = radio, radio
	}
	if x := l.x; x != nil && cuadro != x.medido && cuadro.Width > 0 {
		x.medido = cuadro
		if x.AlMedir != nil {
			x.AlMedir(cuadro)
		}
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(cuadro)
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(cuadro)
	objs[2].Move(fyne.NewPos(0, 0))
	objs[2].Resize(cuadro)
	objs[3].Move(fyne.NewPos(0, alto))
	objs[3].Resize(fyne.NewSize(t.Width, hb))
	for _, o := range objs[4:] {
		if b, ok := o.(*ui.Boton); ok && l.x != nil && b == l.x.inicio {
			m := b.MinSize()
			b.Move(fyne.NewPos(tema.Espacio(3), tema.Espacio(3)))
			b.Resize(m)
			continue
		}
		o.Move(fyne.NewPos(0, 0))
		o.Resize(cuadro)
	}
}

// barraVisor: en bajo demanda (`dosFilas`) el deslizador va arriba a todo el ancho y los
// mandos debajo (`Player.tsx`); en directo y PiP, una sola fila con la marca a la
// izquierda y los mandos a la derecha.
type barraVisor struct {
	dosFilas     bool
	directo      bool
	altoProgreso float32
	ladoMando    float32
	alto         float32
	// derecha es cuántos de los últimos hijos van a la derecha.
	derecha int
	// volumen (en directo), anchos, tiempo y pip se ocultan por debajo de los cortes de
	// contenedor de Player.tsx: @lg (32rem = 512 px), @sm (24rem = 384 px) y @xs (20rem =
	// 320 px).
	volumen fyne.CanvasObject
	anchos  []fyne.CanvasObject
	tiempo  *canvas.Text
	pip     fyne.CanvasObject
	// capitulo es el título del capítulo en curso, que se queda con lo que sobre.
	capitulo  *canvas.Text
	tituloCap func() string
}

// Cortes de contenedor de Player.tsx (`@lg`, `@sm`, `@xs`).
const (
	anchoConVolumen = 32 * tema.Rem
	anchoConPiP     = 24 * tema.Rem
	anchoConTiempo  = 20 * tema.Rem
)

var huecoBarra = tema.Espacio(1)

func (b *barraVisor) MinSize([]fyne.CanvasObject) fyne.Size {
	h := b.alto
	if h <= 0 {
		h = altoBarraVisor
	}
	return fyne.NewSize(anchoProgresoMin, h)
}

func (b *barraVisor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	if b.dosFilas {
		b.layoutDosFilas(objs, t)
		return
	}
	colocar := func(o fyne.CanvasObject, x float32) float32 {
		m := o.MinSize()
		if tx, ok := o.(*canvas.Text); ok {
			ui.ColocarTexto(tx, tema.TextoXS, x, (t.Height-tema.TextoXS.Linea)/2)
			return x + ui.Medir(tx.Text, tema.TextoXS, ui.Medio).Width
		}
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		return x + m.Width
	}
	n := min(max(b.derecha, 1), len(objs))
	derecha := objs[len(objs)-n:]
	izquierda := objs[:len(objs)-n]
	if b.volumen != nil {
		if t.Width < anchoConVolumen {
			b.volumen.Hide()
			derecha = sinObjeto(derecha, b.volumen)
		} else {
			b.volumen.Show()
		}
	}
	anchoDer := float32(0)
	for i, o := range derecha {
		if i > 0 {
			anchoDer += margenBarra
		}
		anchoDer += o.MinSize().Width
	}
	xd := t.Width - margenBarra - anchoDer
	xr := xd
	for _, o := range derecha {
		xr = colocar(o, xr) + margenBarra
	}
	x := margenBarra
	if b.directo || len(izquierda) < 3 {
		for _, o := range izquierda {
			x = colocar(o, x) + margenBarra
		}
		return
	}
	x = colocar(izquierda[0], x) + margenBarra
	tiempo, ok := izquierda[2].(*canvas.Text)
	if !ok {
		return
	}
	anchoTiempo := ui.Medir(tiempo.Text, tema.TextoXS, ui.Medio).Width
	xt := xd - margenBarra - anchoTiempo
	colocar(tiempo, xt)
	p := izquierda[1]
	m := p.MinSize()
	p.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
	p.Resize(fyne.NewSize(max(xt-2*margenBarra-x, 0), m.Height))
}

// siCabe enseña `o`, o lo esconde y lo quita de la fila.
func siCabe(fila []fyne.CanvasObject, o fyne.CanvasObject, cabe bool) []fyne.CanvasObject {
	if cabe {
		o.Show()
		return fila
	}
	o.Hide()
	return sinObjeto(fila, o)
}

func (b *barraVisor) layoutDosFilas(objs []fyne.CanvasObject, t fyne.Size) {
	// Fila 1: barra de progreso a todo el ancho (`px-2`).
	prog := objs[0]
	prog.Move(fyne.NewPos(margenBarra, 0))
	prog.Resize(fyne.NewSize(max(t.Width-2*margenBarra, 0), b.altoProgreso))

	resto := objs[1:]
	if len(resto) == 0 {
		return
	}
	n := min(max(b.derecha, 1), len(resto))
	derecha := resto[len(resto)-n:]
	izquierda := resto[:len(resto)-n]

	for _, o := range b.anchos {
		izquierda = siCabe(izquierda, o, t.Width >= anchoConVolumen)
	}
	if b.tiempo != nil {
		izquierda = siCabe(izquierda, b.tiempo, t.Width >= anchoConTiempo)
	}
	if b.pip != nil {
		derecha = siCabe(derecha, b.pip, t.Width >= anchoConPiP)
	}

	yFila := b.altoProgreso + tema.Espacio(1)
	hFila := max(t.Height-yFila-tema.Espacio(1.5), b.ladoMando)
	medir := func(o fyne.CanvasObject) fyne.Size {
		if tx, ok := o.(*canvas.Text); ok {
			return fyne.NewSize(ui.Medir(tx.Text, tema.TextoXS, ui.Medio).Width, tema.TextoXS.Linea)
		}
		m := o.MinSize()
		if _, ok := o.(*ui.Boton); ok {
			return fyne.NewSize(max(m.Width, b.ladoMando), max(m.Height, b.ladoMando))
		}
		return m
	}
	colocar := func(o fyne.CanvasObject, x float32) float32 {
		m := medir(o)
		if tx, ok := o.(*canvas.Text); ok {
			ui.ColocarTexto(tx, tema.TextoXS, x, yFila+(hFila-tema.TextoXS.Linea)/2)
			return x + m.Width
		}
		o.Move(fyne.NewPos(x, yFila+(hFila-m.Height)/2))
		o.Resize(m)
		return x + m.Width
	}

	anchoDer := float32(0)
	for i, o := range derecha {
		if i > 0 {
			anchoDer += huecoBarra
		}
		anchoDer += medir(o).Width
	}
	xd := max(t.Width-margenBarra-anchoDer, margenBarra)
	xr := xd
	for _, o := range derecha {
		xr = colocar(o, xr) + huecoBarra
	}

	x := margenBarra
	for _, o := range izquierda {
		if b.capitulo != nil && o == b.capitulo {
			sitio := xd - 2*huecoBarra - tema.Espacio(1) - x
			if sitio < 3*tema.Rem {
				b.capitulo.Hide()
				continue
			}
			ui.Truncar(b.capitulo, b.tituloCap(), tema.TextoXS, ui.Normal, sitio)
			ui.ColocarTexto(b.capitulo, tema.TextoXS, x+tema.Espacio(1), yFila+(hFila-tema.TextoXS.Linea)/2)
			continue
		}
		m := medir(o)
		if b.tiempo != nil && o == b.tiempo && x+m.Width > xd-huecoBarra {
			b.tiempo.Hide()
			continue
		}
		x = colocar(o, x) + huecoBarra
	}
}

// avisoVisor centra la rueda y el mensaje sobre el cuadro.
type avisoVisor struct{}

// fondoBarraLayout da superficie y un filete inferior de 1 px a la barra de mandos del
// reproductor para separarla del contenido de la página sin añadir altura.
type fondoBarraLayout struct{}

func (*fondoBarraLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return objs[2].MinSize()
}

func (*fondoBarraLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(0, max(t.Height-1, 0)))
	objs[1].Resize(fyne.NewSize(t.Width, 1))
	objs[2].Move(fyne.NewPos(0, 0))
	objs[2].Resize(t)
}

func (avisoVisor) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (avisoVisor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	ancho := min(t.Width-2*tema.Espacio(6), 28*tema.Rem)
	texto, ok := objs[len(objs)-1].(*ui.Parrafo)
	if !ok {
		return
	}
	alto := ui.AltoParrafo(texto, ancho)
	y := (t.Height - alto) / 2
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	if len(objs) > 2 {
		y -= (ui.LadoRueda + tema.Espacio(3)) / 2
		objs[1].Move(fyne.NewPos((t.Width-ui.LadoRueda)/2, y))
		objs[1].Resize(fyne.NewSize(ui.LadoRueda, ui.LadoRueda))
		y += ui.LadoRueda + tema.Espacio(3)
	}
	w := min(ui.Medir(texto.Texto, tema.TextoSM, ui.Medio).Width, ancho)
	texto.Move(fyne.NewPos((t.Width-w)/2, y))
	texto.Resize(fyne.NewSize(w, alto))
}

// sinObjeto es la lista sin ese objeto, en una copia.
func sinObjeto(objs []fyne.CanvasObject, fuera fyne.CanvasObject) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(objs))
	for _, o := range objs {
		if o != fuera {
			out = append(out, o)
		}
	}
	return out
}
