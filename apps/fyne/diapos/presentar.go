// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Salir es el destino que devuelve TeclaPresentando cuando la tecla cierra la
// presentación. No es un índice, así que no puede ser un número: -1 se confundiría con
// «no hay destino» en la primera resta que alguien escriba.
const Salir = -2

// SinDestino es «esta tecla no hace nada aquí».
const SinDestino = -1

// TeclaPresentando es `presentKeyTarget`: a qué diapositiva ENTERA lleva una tecla.
// `ultima` es el índice de la última (0-based).
//
// Es la tabla de PowerPoint y Keynote, la misma que la web: ↓ e Intro avanzan como →, y
// ↑ y Retroceso retroceden como ←, porque un mando de presentaciones manda unas u otras
// según la marca.
func TeclaPresentando(tecla fyne.KeyName, i, ultima int) int {
	return TeclaPresentandoEn(tecla, i, ultima, nil)
}

// TeclaPresentandoEn es `presentKeyTarget` con las ocultas (`Saltables`): las cuatro
// direcciones las saltan, también Inicio y Fin, que van a la primera y la última que se
// enseñan. Sin ocultas (nil) es la tabla de siempre.
func TeclaPresentandoEn(tecla fyne.KeyName, i, ultima int, ocultas []bool) int {
	// Sin máscara no hay nada que saltar: el vecino de siempre.
	vecino := func(dir int) int {
		if n := SiguienteVisible(ocultas, i, dir); n != SinDestino {
			return n
		}
		if len(ocultas) > 0 {
			return i // no queda ninguna que se enseñe en ese sentido
		}
		return i + dir
	}
	switch tecla {
	case fyne.KeyRight, fyne.KeyDown, fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter, fyne.KeyPageDown:
		return min(ultima, vecino(1))
	case fyne.KeyLeft, fyne.KeyUp, fyne.KeyBackspace, fyne.KeyPageUp:
		return max(0, vecino(-1))
	case fyne.KeyHome:
		if n := SiguienteVisible(ocultas, -1, 1); n != SinDestino {
			return n
		}
		return 0
	case fyne.KeyEnd:
		if n := SiguienteVisible(ocultas, len(ocultas), -1); n != SinDestino {
			return min(ultima, n)
		}
		return ultima
	case fyne.KeyEscape:
		return Salir
	default:
		return SinDestino
	}
}

// maxCifras es `PRESENT_DIGITS_MAX`: con cuatro caben 9999 diapositivas, y una cifra de
// más (un dedo que repite) no deja el número inservible para siempre.
const maxCifras = 4

// DiapoDeCifras es `slideFromDigits`: la diapositiva (0-based) que nombran las cifras
// tecleadas para «número + Intro» (1-based, como las cuenta quien presenta), con tope en
// la última. Sin cifras o con un 0, SinDestino: no hay diapositiva cero.
func DiapoDeCifras(cifras string, ultima int) int {
	if cifras == "" {
		return SinDestino
	}
	n := 0
	for _, r := range cifras {
		if r < '0' || r > '9' {
			return SinDestino
		}
		n = n*10 + int(r-'0')
	}
	if n < 1 {
		return SinDestino
	}
	return min(ultima, n-1)
}

// Apagado es la pantalla negra o blanca de PowerPoint: tapa la diapositiva para que el
// público mire a quien habla.
type Apagado int

const (
	// Encendida es la presentación a la vista.
	Encendida Apagado = iota
	// Negra es la pantalla en negro (B o «.»).
	Negra
	// Blanca es la pantalla en blanco (W o «,»).
	Blanca
)

// esModificador es `PRESENT_MODIFIERS`: «?» llega con Mayúsculas, y pulsar Mayúsculas no
// puede devolver la pantalla ni borrar el número a medio teclear.
func esModificador(k fyne.KeyName) bool {
	switch k {
	case desktop.KeyShiftLeft, desktop.KeyShiftRight, desktop.KeyControlLeft, desktop.KeyControlRight,
		desktop.KeyAltLeft, desktop.KeyAltRight, desktop.KeySuperLeft, desktop.KeySuperRight,
		desktop.KeyCapsLock, desktop.KeyMenu:
		return true
	default:
		return false
	}
}

// llegaPorRuna dice si la tecla es de las que Fyne entrega ADEMÁS como carácter: las
// letras, las cifras, la puntuación y el espacio. Esas las atiende `Runa`, que sabe si
// es «?» o «/» según el teclado; atenderlas también en `Tecla` las haría dos veces (la
// B que devuelve la pantalla la volvería a apagar).
func llegaPorRuna(k fyne.KeyName) bool { return len(k) == 1 || k == fyne.KeySpace }

// DestinoAccion es `actionTarget`: a qué diapositiva lleva el enlace de una caja.
// Devuelve SinDestino si el enlace no apunta a ninguna válida.
func DestinoAccion(accion json.RawMessage, i, ultima int) int {
	return DestinoAccionEn(accion, i, ultima, nil)
}

// DestinoAccionEn es `actionTarget` con las ocultas: los destinos relativos las saltan
// como las teclas; el que nombra un número va a ella aunque esté oculta, como «número +
// Intro».
func DestinoAccionEn(accion json.RawMessage, i, ultima int, ocultas []bool) int {
	if len(accion) == 0 {
		return SinDestino
	}
	var s string
	if json.Unmarshal(accion, &s) == nil {
		switch s {
		case "first":
			return TeclaPresentandoEn(fyne.KeyHome, i, ultima, ocultas)
		case "last":
			return TeclaPresentandoEn(fyne.KeyEnd, i, ultima, ocultas)
		case "next":
			return TeclaPresentandoEn(fyne.KeyRight, i, ultima, ocultas)
		case "prev":
			return TeclaPresentandoEn(fyne.KeyLeft, i, ultima, ocultas)
		}
		return SinDestino
	}
	var n int
	if json.Unmarshal(accion, &n) == nil && n >= 1 && n <= ultima+1 {
		return n - 1 // el modelo lo guarda 1-based
	}
	return SinDestino
}

// Transcurrido es `fmtElapsed`: el cronómetro del moderador, «M:SS» o «H:MM:SS».
func Transcurrido(segundos int) string {
	if segundos < 0 {
		segundos = 0
	}
	h, m, s := segundos/3600, segundos/60%60, segundos%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// i18nVars son las variables de una cadena del catálogo.
type i18nVars = i18n.Vars

// Medidas del visor (`Presentation` y `PresentButton` de SlidesCanvas.tsx).
var (
	// LadoBotonVisor es `h-11 w-11`: la zona de toque mínima de un dedo, 44 con el
	// rem de 16.
	LadoBotonVisor = tema.Espacio(11)
	// HuecoBotonesVisor es el `gap-1.5` entre ellos; y van en `right-3 bottom-3`.
	HuecoBotonesVisor  = tema.Espacio(1.5)
	MargenBotonesVisor = tema.Espacio(3)
	// IconoBotonVisor es el `size="md"` del glifo.
	IconoBotonVisor float32 = 16
	// La pista de teclas va en `bottom-4 left-3`.
	AbajoPistaVisor = tema.Espacio(4)
	IzqPistaVisor   = tema.Espacio(3)
	// OpacidadMandos es el `opacity-35` de los mandos en reposo.
	OpacidadMandos float32 = 0.35
	// DesplazaTransicion es el `translateX(4%)` de sytue-present-slide-fwd (y −4 % de
	// -back): una fracción del ancho de la diapositiva.
	DesplazaTransicion float32 = 0.04
)

// DuracionTransicion es el `300ms ease-out` de sytue-present-fade y -slide.
const DuracionTransicion = 300 * time.Millisecond

// DuracionCortina es la de las transiciones en las que se ve la diapositiva que sale: los
// 500 ms de sytue-present-wipe y compañía.
const DuracionCortina = 500 * time.Millisecond

// Presentacion es el modo presentación: UNA diapositiva escalada a la ventana entera,
// sobre la tinta de la presentación (`background: INK`), con sus pasos de animación, la
// capa de notas y los mandos a la vista.
//
// Los mandos no son un adorno —lo dice la web—: en una pantalla táctil no hay Escape ni
// flechas, y sin ellos de aquí no se sale.
//
// Las transiciones de fundido y deslizar son las de la web (ver `transicionar`), y las
// entradas y trayectorias de las cajas al revelar un paso también (ver `animarPaso`).
//
// El morph interpola las cajas emparejadas con la diapositiva anterior (`morph.go`).
//
// ponytail: el giro sale como con `prefers-reduced-motion`: el cambio es instantáneo y lo
// que se ve al acabar el paso es exactamente lo de la web. Fyne no gira un objeto; se
// relevaría pintando la caja en un raster girado durante los 700 ms.
type Presentacion struct {
	widget.BaseWidget

	M *Modelo
	// Diapo y Paso son la posición: el paso 0 es la diapositiva sin animaciones
	// disparadas.
	Diapo, Paso int
	// Notas es la capa de notas del ponente (tecla N).
	Notas bool
	// Moderador dice si la vista del moderador está abierta (tecla P).
	Moderador bool
	// Pantalla es la pantalla negra o blanca (B o W; cualquier tecla vuelve).
	Pantalla Apagado
	// AlSalir cierra la presentación.
	AlSalir func()
	// AlCambiarModerador abre o cierra la vista del moderador.
	AlCambiarModerador func(abierta bool)
	// AlMover avisa de cada cambio de posición (la vista del moderador lo sigue).
	AlMover func()
	// AlCambiarDiapo avisa de la diapositiva a la que se llega (no de los pasos): es lo que
	// «Presentar con Cast» manda a los asistentes.
	AlCambiarDiapo func(diapo int)
	// AbrirMedio reproduce el audio o el vídeo de una caja pulsada; nil, no se pulsan.
	//
	// ponytail: el medio se reproduce con el reproductor del SISTEMA (`AbrirMedioDelSistema`)
	// —o, recortado y en un teléfono, encima de la diapositiva (`verMedio`)—, no dentro de su
	// caja, y el `autoplay` no lo abre solo.
	AbrirMedio func(Caja)
	// Almacen recuerda, por persona, el tamaño de las notas de la vista del moderador;
	// nil, dura lo que la presentación.
	Almacen Almacen
	// tamNotas es el tamaño de las notas del moderador elegido en esta presentación,
	// más uno (0: sin elegir). Vive aquí y no en el Moderador, que se rehace cada vez
	// que se abre: así cerrar y abrir la vista con P no lo pierde aunque no haya
	// Almacen (el `useState` de `Presentation` en la web).
	tamNotas int

	rotulo  func(clave string, v i18nVars) string
	lienzo  *Lienzo
	mandos  mandosVisor
	vivos   bool // los mandos a plena opacidad: el puntero o el foco está en ellos
	enlaces []*enlaceCaja
	// cifras son las de «número + Intro» a medio teclear.
	cifras string
	// ayuda es la lista de teclas («?» o H) mientras está abierta.
	ayuda *ui.Dialogo
	// medio es el vídeo o el audio que suena encima, en un teléfono (verMedio).
	medio *ui.Dialogo

	// velo y corre son el fotograma de la transición en curso: la opacidad de la tinta
	// que tapa la diapositiva y su desplazamiento, en fracción de su ancho.
	velo, corre float32
	cortina     *cortina
	anim        *fyne.Animation
	r           *presentacionRenderer
	// efectos son las animaciones de las cajas del paso revelado.
	efectos []*fyne.Animation

	// Laser es el puntero láser (L): un punto rojo que sigue al ratón, sin el cursor.
	// laserEn es dónde está; nil hasta que se mueve o cuando sale.
	Laser   bool
	laserEn *fyne.Position
	// rueda es lo girado desde el último paso, y ultimaRueda cuándo se pasó.
	rueda       float32
	ultimaRueda time.Time
	// Avance son los segundos del avance automático en bucle (0, a mano). Programar es
	// el reloj con el que se cuentan (nil: uno de verdad; las pruebas ponen el suyo) y
	// parar detiene el que va contando.
	Avance    int
	Programar func(d time.Duration, f func()) (parar func())
	parar     func()
	// voz es la narración (narracion.go); nil, sin ella. espera es el avance automático al que
	// le tocaba pasar y está esperando a que acabe.
	voz    *voz
	espera func()

	// Lapiz dice si se está dibujando sobre la diapositiva (D); trazos es lo dibujado en
	// cada una, por su id, en px del escenario.
	Lapiz  bool
	trazos map[string][][]fyne.Position
	// cuadricula son todas las diapositivas a la vista (G), mientras está abierta.
	cuadricula *cuadricula
	// ensayo es el que se está cronometrando, y alEnsayar quien recibe sus tiempos al salir;
	// pararTic detiene lo que repinta el contador. Ahora es el reloj (nil: el de verdad).
	ensayo    *Ensayo
	alEnsayar func(map[string]time.Duration)
	pararTic  func()
	Ahora     func() time.Time
	// AbrirEnlace abre el enlace web de una caja que alguien ha pulsado; nil, no se pulsan.
	AbrirEnlace func(href string)
}

var (
	_ fyne.Widget        = (*Presentacion)(nil)
	_ fyne.Tappable      = (*Presentacion)(nil)
	_ fyne.Scrollable    = (*Presentacion)(nil)
	_ desktop.Hoverable  = (*Presentacion)(nil)
	_ desktop.Cursorable = (*Presentacion)(nil)
)

// NuevaPresentacion monta el visor desde la diapositiva `desde`.
func NuevaPresentacion(m *Modelo, desde int, rotulo func(string, i18nVars) string) *Presentacion {
	p := &Presentacion{M: m, Diapo: min(max(desde, 0), len(m.Diapos)-1), rotulo: rotulo}
	p.lienzo = NuevoLienzo(m, p.Diapo)
	p.lienzo.Variante = tema.Oscuro
	p.lienzo.ConPasos = true
	p.lienzo.Rotulo = func(c string) string { return p.t(c, nil) }
	p.ExtendBaseWidget(p)
	return p
}

func (p *Presentacion) t(clave string, v i18nVars) string {
	if p.rotulo == nil {
		return clave
	}
	return p.rotulo(clave, v)
}

func (p *Presentacion) ultima() int { return len(p.M.Diapos) - 1 }

// Ir fija diapositiva y paso, con topes: el paso se recorta a los de su destino.
func (p *Presentacion) Ir(diapo, paso int) {
	diapo = min(max(diapo, 0), p.ultima())
	paso = min(max(paso, 0), Pasos(p.M.Diapos[diapo]))
	if diapo == p.Diapo && paso == p.Paso {
		return
	}
	dir := 1
	if diapo < p.Diapo {
		dir = -1
	}
	cambia := diapo != p.Diapo
	if cambia && p.ensayo != nil {
		e := p.ensayo.Pasar(claveDeEnsayo(p.M.Diapos, diapo), p.reloj())
		p.ensayo = &e
	}
	adelante := diapo > p.Diapo || (!cambia && paso > p.Paso)
	anterior, pasoAnterior := p.Diapo, p.Paso
	p.Diapo, p.Paso = diapo, paso
	p.lienzo.Saliendo = nil
	if adelante {
		p.lienzo.Saliendo = salidasEn(p.M.Diapos[diapo], paso)
	}
	if cambia {
		p.voz.empezar()
	}
	p.Refresh()
	p.animarPaso(adelante) // antes que la transición: para los efectos que queden, y el morph es uno
	if cambia {
		p.transicionar(dir, anterior, pasoAnterior)
	}
	if cambia && p.AlCambiarDiapo != nil {
		p.AlCambiarDiapo(diapo)
	}
	if p.AlMover != nil {
		p.AlMover()
	}
	p.ArmarAvance() // el avance automático vuelve a contar desde cero
}

// transicionar arranca la transición de la diapositiva a la que se llega con `dir` (1
// adelante, −1 atrás). La web remonta el envoltorio con `key={slide.id}` y su animación
// CSS vuelve a correr: al cambiar de diapositiva —no de paso— y también al abrir el
// visor. El morph no mueve la diapositiva entera, solo sus cajas.
func (p *Presentacion) transicionar(dir, desde, paso int) {
	if p.anim != nil {
		p.anim.Stop()
	}
	p.cortina = nil
	efecto := p.M.Diapos[p.Diapo].Transicion
	if ui.MenosMovimiento() {
		efecto = ""
	}
	var corre float32
	var cort *cortina
	dur := DuracionTransicion
	switch efecto {
	case "morph":
		p.anim = nil
		p.fotograma(1, 0)
		if dir > 0 {
			p.morfear(desde) // solo al AVANZAR, como la web
		}
		return
	case "fade":
	case "slide":
		corre = DesplazaTransicion * float32(dir)
	case "wipe", "cover", "uncover", "split", "box":
		dur = DuracionCortina
		cort = p.nuevaCortina(efecto, dir, desde, paso)
	default:
		p.anim = nil
		p.fotograma(1, 0)
		return
	}
	if ms, ok := TransicionMSDe(p.M.Diapos[p.Diapo]); ok {
		dur = time.Duration(ms) * time.Millisecond
	}
	p.anim = fyne.NewAnimation(dur, func(a float32) {
		if cort != nil {
			p.fotogramaDe(cort, a)
			return
		}
		p.fotograma(a, corre)
	})
	p.anim.Curve = salidaCSS
	if cort != nil {
		p.anim.Curve = func(t float32) float32 { return 1 - (1-t)*(1-t) } // `frenar`
	}
	p.anim.Start()
}

// curvaCSS es `cubic-bezier(x1, y1, x2, y2)`: la y de cada x, buscando el parámetro por
// bisección (la x de la curva crece con él).
func curvaCSS(x1, y1, x2, y2 float64) fyne.AnimationCurve {
	b := func(t, p1, p2 float64) float64 {
		u := 1 - t
		return 3*u*u*t*p1 + 3*u*t*t*p2 + t*t*t
	}
	return func(x float32) float32 {
		lo, hi := 0.0, 1.0
		for range 30 {
			if m := (lo + hi) / 2; b(m, x1, x2) < float64(x) {
				lo = m
			} else {
				hi = m
			}
		}
		return float32(b((lo+hi)/2, y1, y2))
	}
}

// Las curvas de los efectos (`ease-out`, `ease-in`, `ease-in-out`, las de volar y la de
// las trayectorias) y sus medidas, las de las `@keyframes` de SlidesCanvas.tsx.
var (
	salidaCSS       = curvaCSS(0, 0, 0.58, 1)
	entradaCSS      = curvaCSS(0.42, 0, 1, 1)
	vaivenCSS       = curvaCSS(0.42, 0, 0.58, 1)
	curvaVolar      = curvaCSS(0.22, 1, 0.36, 1)
	curvaVolarFuera = curvaCSS(0.4, 0, 1, 0.6)
	curvaTrayecto   = curvaCSS(0.4, 0, 0.2, 1)
	subidaVolar     = float32(26)   // el `translateY(26px)` de volar
	escalaZoom      = float32(0.82) // el `scale(0.82)` del zoom
	duracionFundir  = 320 * time.Millisecond
	duracionVolar   = 380 * time.Millisecond
	duracionZoom    = 300 * time.Millisecond
	duracionSalir   = 300 * time.Millisecond
	duracionLatido  = 620 * time.Millisecond
	duracionCrecer  = 560 * time.Millisecond
	duracionMover   = 640 * time.Millisecond
)

// vaiven es la escala de un énfasis de ida y vuelta (`0%, 100% { scale(1) } 50% {
// scale(tope) }`): la curva `ease-in-out` va en cada mitad, como la aplica CSS a cada
// tramo entre fotogramas clave.
func vaiven(e, tope float32) float32 {
	if e < 0.5 {
		return 1 + (tope-1)*vaivenCSS(2*e)
	}
	return tope - (tope-1)*vaivenCSS(2*e-1)
}

// salidasEn son las cajas con una salida ANIMADA, o que espera, en el paso `paso`: se siguen
// pintando ese paso para que su efecto las lleve hasta invisibles.
func salidasEn(d Diapo, paso int) map[string]bool {
	var fuera map[string]bool
	for _, pl := range Plan(d) {
		if pl.Paso == paso && pl.Categoria == Salida && (pl.Anim.Tipo != "disappear" || RetardoDe(pl.Anim) > 0) {
			if fuera == nil {
				fuera = map[string]bool{}
			}
			fuera[pl.Caja] = true
		}
	}
	return fuera
}

// animarPaso lanza las animaciones de las cajas que dispara el paso al que se acaba de
// llegar AVANZANDO (al retroceder no se dispara nada: `boxFiringAtStep`). Cada una
// espera su escalón (`delayMs`) mostrando su primer fotograma, como el `fill both`.
func (p *Presentacion) animarPaso(adelante bool) {
	for _, a := range p.efectos {
		a.Stop()
	}
	p.efectos = p.efectos[:0]
	if !adelante || p.Paso == 0 {
		return
	}
	d := p.M.Diapos[p.Diapo]
	k := p.lienzo.escala(p.lienzo.Size())
	for _, pl := range Plan(d) {
		if pl.Paso != p.Paso {
			continue
		}
		dur, curva, f := p.efecto(pl, k)
		if f == nil {
			continue
		}
		if propia, ok := DuracionDe(pl.Anim); ok && dur > 0 {
			dur = time.Duration(propia) * time.Millisecond
		}
		retardo := time.Duration(pl.RetardoMS) * time.Millisecond
		total := retardo + dur
		a := fyne.NewAnimation(total, func(t float32) {
			e := float32(0)
			switch pasado := time.Duration(float64(total) * float64(t)); {
			case t >= 1:
				e = 1 // exacto: el reposo, sin el residuo de la bisección
			case pasado > retardo:
				e = curva(float32(pasado-retardo) / float32(dur))
			}
			f(e)
		})
		a.Curve = fyne.AnimationLinear
		p.efectos = append(p.efectos, a)
		a.Start()
	}
}

// efecto es lo que hace un efecto de la caja en cada fotograma (`e` de 0 a 1, ya con su
// curva): entrar fundiendo, volando 26 px desde abajo o con el zoom, o recorrer su
// trayectoria desde donde estaba. nil si no se anima.
func (p *Presentacion) efecto(pl Planeada, k float32) (time.Duration, fyne.AnimationCurve, func(float32)) {
	id, l := pl.Caja, p.lienzo
	quieta := fyne.Delta{}
	switch pl.Anim.Tipo {
	case "appear", "disappear": // instantáneos, salvo que lleven su propio retardo
		if RetardoDe(pl.Anim) == 0 {
			return 0, nil, nil
		}
		sale := pl.Anim.Tipo == "disappear"
		return 0, fyne.AnimationLinear, func(e float32) {
			if sale {
				e = 1 - e
			}
			l.Efecto(id, e, quieta, 1)
		}
	case "fade":
		return duracionFundir, salidaCSS, func(e float32) { l.Efecto(id, e, quieta, 1) }
	case "zoom":
		return duracionZoom, salidaCSS, func(e float32) { l.Efecto(id, e, quieta, escalaZoom+(1-escalaZoom)*e) }
	case "fly":
		return duracionVolar, curvaVolar, func(e float32) {
			l.Efecto(id, e, fyne.Delta{DY: subidaVolar * k * (1 - e)}, 1)
		}
	case "pulse":
		return duracionLatido, fyne.AnimationLinear, func(e float32) { l.Efecto(id, 1, quieta, vaiven(e, 1.06)) }
	case "grow-shrink":
		return duracionCrecer, fyne.AnimationLinear, func(e float32) { l.Efecto(id, 1, quieta, vaiven(e, 1.22)) }
	case "fade-out":
		return duracionSalir, entradaCSS, func(e float32) { l.Efecto(id, 1-e, quieta, 1) }
	case "fly-out":
		return duracionVolar, curvaVolarFuera, func(e float32) {
			l.Efecto(id, 1-e, fyne.Delta{DY: subidaVolar * k * e}, 1)
		}
	case "zoom-out":
		return duracionSalir, entradaCSS, func(e float32) { l.Efecto(id, 1-e, quieta, 1-(1-escalaZoom)*e) }
	}
	if pl.Categoria != Movimiento {
		return 0, nil, nil
	}
	pts := PuntosMovimiento(pl.Anim.Tipo, pl.Anim.Puntos)
	fin := pts[len(pts)-1]
	mulX, mulY := float64(AnchoEscenario*k)/100, float64(p.M.AltoEscenario()*k)/100
	return duracionMover, curvaTrayecto, func(e float32) {
		// La caja está ya en su reposo tras la trayectoria: se la lleva al punto del
		// recorrido que toca, que al final es ese mismo sitio.
		pt := puntoEnRecorrido(pts, mulX, mulY, float64(e))
		l.Efecto(id, 1, fyne.Delta{DX: float32((pt.DX - fin.DX) * mulX), DY: float32((pt.DY - fin.DY) * mulY)}, 1)
	}
}

// puntoEnRecorrido es el `offset-distance`: el punto de la polilínea a la fracción `t`
// de su LONGITUD (en px, que las dos escalas no son iguales).
func puntoEnRecorrido(pts []Punto, mulX, mulY, t float64) Punto {
	largo := func(a, b Punto) float64 { return math.Hypot((b.DX-a.DX)*mulX, (b.DY-a.DY)*mulY) }
	var total float64
	for i := 1; i < len(pts); i++ {
		total += largo(pts[i-1], pts[i])
	}
	falta := t * total
	for i := 1; i < len(pts); i++ {
		l := largo(pts[i-1], pts[i])
		if falta <= l && l > 0 {
			f := falta / l
			return Punto{DX: pts[i-1].DX + f*(pts[i].DX-pts[i-1].DX), DY: pts[i-1].DY + f*(pts[i].DY-pts[i-1].DY)}
		}
		falta -= l
	}
	return pts[len(pts)-1]
}

// fotograma pone la transición en su avance `a` (de 0 a 1): la diapositiva entra desde
// `corre` × su ancho y desde opacidad 0. Sobre la tinta lisa del visor, opacidad `a` es
// lo mismo, píxel a píxel, que un velo de tinta de 1 − a encima, y eso sí lo pinta Fyne.
func (p *Presentacion) fotograma(a, corre float32) {
	p.velo, p.corre = 1-a, corre*(1-a)
	if p.r == nil {
		return
	}
	p.r.Layout(p.Size())
	p.r.velo.FillColor = conAlfa(tinta, p.velo)
	canvas.Refresh(p.r.velo)
	canvas.Refresh(p.lienzo)
}

func conAlfa(c color.NRGBA, a float32) color.NRGBA { return tokens.ConAlfa(c, float64(a)) }

// Avanzar es `advance`: revela el paso siguiente o salta de diapositiva.
func (p *Presentacion) Avanzar(dir int) { p.Ir(Avanzar(p.M.Diapos, p.Diapo, p.Paso, dir)) }

// Tecla es el `onKeyDown` del visor (`presentCommand` de la web, repartido con `Runa`).
func (p *Presentacion) Tecla(k fyne.KeyName) {
	if esModificador(k) {
		return
	}
	if llegaPorRuna(k) {
		return // llega por Runa: atenderla aquí también la haría dos veces
	}
	if p.ayudaAbierta() {
		// Solo llega aquí desde la ventana del moderador: en la del visor el teclado es
		// del diálogo. Cualquier tecla lo cierra, o no se podría quitar desde allí.
		p.ayuda.Cerrar()
		return
	}
	if p.Pantalla != Encendida {
		p.encender() // cualquier tecla vuelve, y no hace nada más
		return
	}
	cifras := p.cifras
	p.cifras = ""
	if (k == fyne.KeyReturn || k == fyne.KeyEnter) && cifras != "" {
		if d := DiapoDeCifras(cifras, p.ultima()); d != SinDestino {
			p.saltar(d)
		}
		return
	}
	if p.cuadricula != nil && p.cuadricula.Tecla(k) {
		return
	}
	switch k {
	case fyne.KeyRight, fyne.KeyDown, fyne.KeyReturn, fyne.KeyEnter:
		p.Avanzar(1) // paso a paso: revela las animaciones una a una
		return
	case fyne.KeyLeft, fyne.KeyUp, fyne.KeyBackspace:
		p.Avanzar(-1)
		return
	default:
	}
	switch d := TeclaPresentandoEn(k, p.Diapo, p.ultima(), Saltables(p.M.Diapos)); d {
	case SinDestino:
	case Salir:
		if p.Lapiz {
			p.alternarLapiz() // Escape suelta el lápiz; el siguiente termina
			return
		}
		p.salir()
	default:
		p.Ir(d, 0) // un salto aterriza al principio de la diapositiva
	}
}

// Runa atiende lo que Fyne entrega como carácter: el espacio avanza, las cifras se
// apuntan para «número + Intro», N alterna las notas, P la vista del moderador, B y «.»
// apagan en negro, W y «,» en blanco, L es el láser, G la cuadrícula, D el lápiz y E borra
// lo dibujado, y «?» y H abren la lista de teclas.
func (p *Presentacion) Runa(r rune) {
	if p.ayudaAbierta() {
		p.ayuda.Cerrar()
		return
	}
	if p.Pantalla != Encendida {
		p.encender()
		return
	}
	if r >= '0' && r <= '9' {
		p.cifras += string(r)
		if len(p.cifras) > maxCifras {
			p.cifras = p.cifras[len(p.cifras)-maxCifras:]
		}
		return
	}
	p.cifras = ""
	switch r {
	case ' ':
		if p.cuadricula != nil {
			p.cuadricula.abrir()
			return
		}
		p.Avanzar(1)
	case 'n', 'N':
		p.alternarNotas()
	case 'p', 'P':
		p.alternarModerador()
	case 'b', 'B', '.':
		p.apagar(Negra)
	case 'w', 'W', ',':
		p.apagar(Blanca)
	case '?', 'h', 'H':
		p.verAyuda()
	case 'l', 'L':
		p.alternarLaser()
	case 'g', 'G':
		p.alternarCuadricula()
	case 'd', 'D':
		p.alternarLapiz()
	case 'e', 'E':
		p.borrarTrazos()
	}
}

// alternarNotas muestra u oculta las notas del ponente (N o su botón).
func (p *Presentacion) alternarNotas() {
	p.Notas = !p.Notas
	p.Refresh()
}

// alternarModerador abre o cierra la vista del moderador (P, su «Volver» o Atrás). Los
// botones van aquí y no por `Runa`: con la pantalla apagada, `Runa('p')` solo la
// devolvería, y el «Volver» del moderador en el teléfono se quedaría sin hacer nada.
func (p *Presentacion) alternarModerador() {
	// Sin quien abra la vista, P no hace nada, en vez de decir «abierta» sin abrir nada.
	if p.AlCambiarModerador == nil {
		return
	}
	p.Moderador = !p.Moderador
	p.verCuadricula(false) // cambia de ventana: que no se quede en la del público
	p.AlCambiarModerador(p.Moderador)
	p.Refresh()
}

// apagar tapa la diapositiva. Sin animar: se apaga para que el público deje de mirar, y
// un fundido llamaría la atención.
func (p *Presentacion) apagar(a Apagado) {
	p.Pantalla = a
	p.voz.tapar()
	p.Refresh()
	p.anunciar()
}

// encender devuelve la presentación donde estaba.
func (p *Presentacion) encender() {
	p.Pantalla = Encendida
	p.voz.tapar()
	p.Refresh()
	p.anunciar()
}

// anunciar repinta el moderador, que sigue al visor, y avisa al lector de pantalla del
// cambio de `AccessibilityLabel` (la región viva de la web).
func (p *Presentacion) anunciar() {
	if p.AlMover != nil {
		p.AlMover()
	}
}

func (p *Presentacion) ayudaAbierta() bool { return p.ayuda != nil && p.ayuda.Abierto() }

// verAyuda abre la hoja de teclas de la suite sobre el visor (`ShortcutsModal`).
func (p *Presentacion) verAyuda() {
	c := fyne.CurrentApp().Driver().CanvasForObject(p)
	if c == nil {
		return
	}
	p.ayuda = ui.MostrarHojaAtajos(c, p.t("slides.present.help.title", nil), p.t("ui.close", nil),
		GruposDeTeclasPresentando(p.t))
	p.ayuda.AlCerrado = p.voz.tapar
	p.voz.tapar()
}

// GruposDeTeclasPresentando es `presentShortcuts`: la lista de «?», con los nombres de
// las teclas en el idioma de quien presenta («Intro», «AvPág») y el orden de la web.
func GruposDeTeclasPresentando(t func(string, i18nVars) string) []ui.GrupoDeAtajos {
	k := func(c string) string { return t(c, nil) }
	return []ui.GrupoDeAtajos{
		{Titulo: k("slides.present.help.navigate"), Atajos: []ui.AtajoDeTeclado{
			{Teclas: []string{"→", "↓", k("slides.present.key.space"), k("slides.present.key.enter")}, Descripcion: k("slides.present.help.next")},
			{Teclas: []string{"←", "↑", k("slides.present.key.backspace")}, Descripcion: k("slides.present.help.prev")},
			{Teclas: []string{k("slides.present.key.pageDown"), k("slides.present.key.pageUp")}, Descripcion: k("slides.present.help.jump")},
			{Teclas: []string{k("slides.present.key.home"), k("slides.present.key.end")}, Descripcion: k("slides.present.help.ends")},
			{Teclas: []string{k("slides.present.key.number"), k("slides.present.key.enter")}, Descripcion: k("slides.present.help.goTo")},
		}},
		{Titulo: k("slides.present.help.screen"), Atajos: []ui.AtajoDeTeclado{
			{Teclas: []string{"B", "."}, Descripcion: k("slides.present.help.black")},
			{Teclas: []string{"W", ","}, Descripcion: k("slides.present.help.white")},
			{Teclas: []string{"N"}, Descripcion: k("slides.present.help.notes")},
			{Teclas: []string{"P"}, Descripcion: k("slides.present.help.presenter")},
			{Teclas: []string{"L"}, Descripcion: k("slides.present.help.laser")},
			{Teclas: []string{"G"}, Descripcion: k("slides.present.grid")},
			{Teclas: []string{"D"}, Descripcion: k("slides.present.pen")},
			{Teclas: []string{"E"}, Descripcion: k("slides.present.penErase")},
			{Teclas: []string{"?", "H"}, Descripcion: k("slides.present.help.keys")},
			{Teclas: []string{k("slides.present.key.esc")}, Descripcion: k("slides.present.exit")},
		}},
	}
}

func (p *Presentacion) salir() {
	p.terminar()
	if p.AlSalir != nil {
		p.AlSalir()
	}
}

// Tapped es el clic en cualquier sitio del visor: avanza. Con la pantalla apagada, la
// devuelve sin pasar de página; con el lápiz en la mano no avanza.
func (p *Presentacion) Tapped(e *fyne.PointEvent) {
	if p.Pantalla != Encendida {
		p.encender()
		return
	}
	// Leer las notas (o desplazarlas con el dedo) no pasa de diapositiva: el
	// `stopPropagation` de su capa en la web.
	if r := p.r; r != nil && r.verNotas() && e != nil && e.Position.Y >= r.papelNotas.Position().Y {
		return
	}
	if !p.Lapiz && p.cuadricula == nil {
		p.Avanzar(1)
	}
}

// AccessibilityLabel es el `aria-live` del visor: «Diapositiva n de m, paso k de j», o
// la pantalla negra o blanca mientras lo está.
func (p *Presentacion) AccessibilityLabel() string {
	switch p.Pantalla {
	case Negra:
		return p.t("slides.present.blackScreen", nil)
	case Blanca:
		return p.t("slides.present.whiteScreen", nil)
	default:
	}
	s := p.t("slides.aria.slideOf", i18nVars{"n": p.Diapo + 1, "total": p.ultima() + 1})
	if pasos := Pasos(p.M.Diapos[p.Diapo]); pasos > 0 {
		s += ", " + p.t("slides.present.step", i18nVars{"n": p.Paso, "total": pasos})
	}
	if p.vozFalla() {
		s += ". " + p.t("slides.narration.playFailed", nil)
	}
	return s
}

// AccessibilityRole es contenedor: el visor agrupa la diapositiva y sus mandos.
func (p *Presentacion) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// tieneNotas es `slide.notes.trim() !== ”`.
func (p *Presentacion) tieneNotas() bool {
	for _, r := range p.M.Diapos[p.Diapo].Notas {
		if r != ' ' && r != '\n' && r != '\t' && r != '\r' {
			return true
		}
	}
	return false
}

// CreateRenderer compone el fondo, la diapositiva, los enlaces, las notas, la pista y
// los mandos.
func (p *Presentacion) CreateRenderer() fyne.WidgetRenderer {
	r := &presentacionRenderer{
		p:          p,
		recorte:    container.NewClip(container.NewWithoutLayout(p.lienzo)),
		fondo:      canvas.NewRectangle(tinta),
		velo:       canvas.NewRectangle(color.Transparent),
		papelNotas: canvas.NewRectangle(papel),
		desplaza:   container.NewVScroll(ui.Colocados(fyne.Size{})),
		notasDe:    -1,
		pista:      ui.Texto("", tema.TextoXS, ui.Normal, color.NRGBA{R: 255, G: 255, B: 255, A: 115}),
		apagon:     canvas.NewRectangle(color.Black),
		laser:      canvas.NewCircle(rojoLaser),
		halo:       canvas.NewCircle(haloLaser),
		capaLapiz:  nuevaCapaLapiz(p),
		cuenta:     ui.Texto("", tema.TextoSM, ui.Normal, papel),
		// `color-mix(in srgb, black 60%, transparent)`.
		papelCuenta: canvas.NewRectangle(color.NRGBA{A: 153}),
		aviso:       ui.Texto("", tema.TextoSM, ui.Normal, papel),
		papelAviso:  canvas.NewRectangle(color.NRGBA{A: 153}),
	}
	r.papelCuenta.CornerRadius = tema.RadioSM
	r.papelAviso.CornerRadius = tema.RadioSM
	boton := func(i iconos.Ed, clave string, f func()) *botonVisor {
		return nuevoBotonVisor(p, i, p.t(clave, nil), f)
	}
	p.mandos = mandosVisor{
		voz:        boton(iconos.EdVolumen, "slides.narration.listen", func() { p.voz.alternar() }),
		cuadricula: boton(iconos.EdRejillaDiapos, "slides.present.grid", p.alternarCuadricula),
		lapiz:      boton(iconos.EdDraw, "slides.present.pen", p.alternarLapiz),
		borrar:     boton(iconos.EdEraser, "slides.present.penErase", p.borrarTrazos),
		notas:      boton(iconos.EdComentario, "slides.notes", p.alternarNotas),
		anterior:   boton(iconos.EdChevronIzq, "nav.previous", func() { p.Avanzar(-1) }),
		siguiente:  boton(iconos.EdChevronDer, "nav.nextItem", func() { p.Avanzar(1) }),
		salir:      boton(iconos.EdCerrar, "slides.present.exit", p.salir),
	}
	p.r = r
	r.Refresh()
	p.transicionar(1, p.Diapo, p.Paso)
	return r
}

type presentacionRenderer struct {
	p *Presentacion
	// recorte es por dónde se ve la diapositiva: el visor entero, salvo durante una cortina.
	recorte    *container.Clip
	fondo      *canvas.Rectangle
	velo       *canvas.Rectangle
	papelNotas *canvas.Rectangle
	notas      []*canvas.Text
	// desplaza lleva las líneas de las notas (`overflow-auto`); solo se rehacen si
	// cambian la diapositiva o el ancho, para no perder por dónde se iba leyendo.
	desplaza  *container.Scroll
	notasDe   int
	notasPara float32
	pista     *canvas.Text
	// apagon es la pantalla negra o blanca: encima de todo, mandos y notas incluidos,
	// que lo que se quiere es que no se vea nada.
	apagon *canvas.Rectangle
	// laser y halo son el punto del puntero láser y su resplandor.
	laser, halo *canvas.Circle
	// origen y escenario son dónde está la diapositiva y lo que mide, en px del visor.
	origen    fyne.Position
	escenario fyne.Size
	// capaLapiz es la hoja en la que se dibuja; tinta, los trazos hechos, y vivo, el último.
	capaLapiz *capaLapiz
	tinta     fyne.CanvasObject
	vivo      []fyne.CanvasObject
	// cuenta y papelCuenta son el contador de un ensayo.
	cuenta      *canvas.Text
	papelCuenta *canvas.Rectangle
	// aviso y papelAviso dicen que la narración de la diapositiva no suena.
	aviso      *canvas.Text
	papelAviso *canvas.Rectangle
}

func (r *presentacionRenderer) MinSize() fyne.Size { return fyne.NewSize(1, 1) }
func (r *presentacionRenderer) Destroy()           {}

func (r *presentacionRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.fondo, r.recorte}
	if c := r.p.cortina; c != nil && c.sale != nil {
		objs = slices.Insert(objs, map[bool]int{false: 1, true: 2}[c.efecto == "uncover"], fyne.CanvasObject(c.recorte))
	}
	for _, e := range r.p.enlaces {
		objs = append(objs, e)
	}
	// El lápiz, encima de todo lo de la diapositiva.
	if r.tinta != nil {
		objs = append(objs, r.tinta)
	}
	objs = append(objs, r.vivo...)
	if r.p.Lapiz {
		objs = append(objs, r.capaLapiz)
	}
	objs = append(objs, r.velo)
	if r.verNotas() {
		objs = append(objs, r.papelNotas, r.desplaza)
	}
	objs = append(objs, r.pista)
	for _, b := range r.botones() {
		objs = append(objs, b)
	}
	if r.p.ensayo != nil {
		objs = append(objs, r.papelCuenta, r.cuenta)
	}
	if r.p.vozFalla() {
		objs = append(objs, r.papelAviso, r.aviso)
	}
	if r.p.cuadricula != nil && !r.p.Moderador {
		objs = append(objs, r.p.cuadricula)
	}
	if r.p.Laser && r.p.laserEn != nil && r.p.Pantalla == Encendida {
		objs = append(objs, r.halo, r.laser)
	}
	if r.p.Pantalla != Encendida {
		objs = append(objs, r.apagon)
	}
	return objs
}

func (r *presentacionRenderer) verNotas() bool { return r.p.Notas && r.p.tieneNotas() }

// mandosVisor son los botones de la esquina.
type mandosVisor struct{ voz, cuadricula, lapiz, borrar, notas, anterior, siguiente, salir *botonVisor }

func (m mandosVisor) todos() []*botonVisor {
	if m.salir == nil {
		return nil // aún sin componer
	}
	return []*botonVisor{m.voz, m.cuadricula, m.lapiz, m.borrar, m.notas, m.anterior, m.siguiente, m.salir}
}

// botones son los mandos que se ven: el de la voz y el de notas solo si la diapositiva tiene, y
// el de borrar lo dibujado si hay algo que borrar.
func (r *presentacionRenderer) botones() []*botonVisor {
	m := r.p.mandos
	return slices.DeleteFunc(m.todos(), func(b *botonVisor) bool {
		return (b == m.notas && !r.p.tieneNotas()) || (b == m.borrar && !r.p.hayTrazos()) || (b == m.voz && !r.p.tieneVoz())
	})
}

func (r *presentacionRenderer) Layout(t fyne.Size) {
	p := r.p
	ui.FondoHastaElBorde(p, r.fondo, t)
	ui.FondoHastaElBorde(p, r.apagon, t)
	r.velo.Resize(t)
	esc := p.lienzo.MedidaEscenario(t)
	dx := p.corre * esc.Width
	p.lienzo.Resize(t)
	hueco, sitio := t, fyne.NewPos(0, 0)
	if p.cortina != nil {
		sitio, hueco, dx = p.cortina.colocar(t, esc)
	}
	r.recorte.Move(sitio)
	r.recorte.Resize(hueco)
	p.lienzo.Move(fyne.NewPos(dx, 0).Subtract(sitio))

	// Los enlaces de acción son una capa pulsable encima de su caja.
	o := fyne.NewPos((t.Width-esc.Width)/2+dx, (t.Height-esc.Height)/2)
	if dentro := o.SubtractXY(dx, 0); esc != r.escenario || dentro != r.origen {
		r.origen, r.escenario = dentro, esc
		r.pintarTrazos()
	}
	r.capaLapiz.Move(r.origen)
	r.capaLapiz.Resize(esc)
	if p.cuadricula != nil && !p.Moderador {
		p.cuadricula.Resize(t)
	}
	for _, e := range p.enlaces {
		c := e.caja
		e.Move(o.AddXY(float32(c.X)/100*esc.Width, float32(c.Y)/100*esc.Height))
		e.Resize(fyne.NewSize(float32(c.W)/100*esc.Width, float32(c.H)/100*esc.Height))
	}

	if r.verNotas() {
		r.colocarNotas(t)
	}

	ui.ColocarTexto(r.pista, tema.TextoXS, IzqPistaVisor, t.Height-AbajoPistaVisor-tema.TextoXS.Linea)

	r.contar()
	r.avisar(t)

	bs := r.botones()
	x := t.Width - MargenBotonesVisor - float32(len(bs))*LadoBotonVisor - float32(len(bs)-1)*HuecoBotonesVisor
	y := t.Height - MargenBotonesVisor - LadoBotonVisor
	// En un teléfono no caben las dos cosas, y allí no hay teclas que contar.
	r.pista.Hidden = IzqPistaVisor+ui.Medir(r.pista.Text, tema.TextoXS, ui.Normal).Width > x
	for _, b := range bs {
		b.Move(fyne.NewPos(x, y))
		b.Resize(fyne.NewSize(LadoBotonVisor, LadoBotonVisor))
		x += LadoBotonVisor + HuecoBotonesVisor
	}
}

// colocarNotas es la capa de notas: `fixed inset-x-0 bottom-0 max-h-[32%] px-8 pt-4
// pb-16` sobre el papel, con el texto `mx-auto max-w-4xl text-base leading-relaxed
// whitespace-pre-wrap`, y `overflow-auto`: lo que pasa del 32 % se desplaza. Los
// rellenos van DENTRO de lo que se desplaza, como en la web, para que la última línea
// pueda subir por encima de los mandos.
func (r *presentacionRenderer) colocarNotas(t fyne.Size) {
	p := r.p
	e := tema.Escalon{Tam: tema.TextoBase.Tam, Linea: tema.TextoBase.Tam * 1.625}
	ancho := min(t.Width-2*tema.Espacio(8), 56*tema.Rem) // max-w-4xl = 56rem
	arriba, abajo := tema.Espacio(4), tema.Espacio(16)
	if p.Diapo != r.notasDe || t.Width != r.notasPara {
		if p.Diapo != r.notasDe {
			r.desplaza.Offset = fyne.Position{}
		}
		r.notasDe, r.notasPara = p.Diapo, t.Width
		lineas := ui.Lineas(p.M.Diapos[p.Diapo].Notas, e, ui.Normal, ancho)
		r.notas = r.notas[:0]
		objs := make([]fyne.CanvasObject, 0, len(lineas))
		x, y := (t.Width-ancho)/2, arriba
		for _, l := range lineas {
			txt := ui.Texto(l, e, ui.Normal, tinta)
			ui.ColocarTexto(txt, e, x, y)
			r.notas = append(r.notas, txt)
			objs = append(objs, txt)
			y += e.Linea
		}
		r.desplaza.Content = ui.Colocados(fyne.NewSize(t.Width, y+abajo), objs...)
		r.desplaza.Refresh()
	}
	alto := min(r.desplaza.Content.MinSize().Height, t.Height*0.32)
	r.papelNotas.Resize(fyne.NewSize(t.Width, alto))
	r.papelNotas.Move(fyne.NewPos(0, t.Height-alto))
	r.desplaza.Resize(fyne.NewSize(t.Width, alto))
	r.desplaza.Move(fyne.NewPos(0, t.Height-alto))
}

func (r *presentacionRenderer) Refresh() {
	p := r.p
	if p.laserEn != nil {
		r.laser.Move(p.laserEn.SubtractXY(ladoLaser/2, ladoLaser/2))
		r.laser.Resize(fyne.NewSquareSize(ladoLaser))
		r.halo.Move(p.laserEn.SubtractXY(ladoHalo/2, ladoHalo/2))
		r.halo.Resize(fyne.NewSquareSize(ladoHalo))
	}
	p.lienzo.Indice, p.lienzo.Paso = p.Diapo, p.Paso
	p.lienzo.Refresh()

	// Una capa pulsable por caja con enlace PRESENTE en este paso —a otra diapositiva o a
	// una web—, y por cada audio o vídeo, que se reproduce al pulsarlo (ver `AbrirMedio`).
	d := p.M.Diapos[p.Diapo]
	por := PorCaja(Plan(d))
	cajas := slices.DeleteFunc(slices.Clone(d.Cajas), func(c Caja) bool {
		pulsable := len(c.Accion) > 0 || (c.Tipo == "media" && p.AbrirMedio != nil) ||
			(p.AbrirEnlace != nil && EnlaceDe(c) != "")
		return !pulsable || !PresenteEn(por[c.ID], p.Paso)
	})
	if !mismasCajas(p.enlaces, cajas) {
		p.enlaces = p.enlaces[:0]
		for _, c := range cajas {
			p.enlaces = append(p.enlaces, nuevoEnlaceCaja(p, c))
		}
	}
	r.pintarTrazos()

	clave := "slides.present.keys"
	if p.Moderador {
		clave = "slides.present.presenterOpen"
	}
	r.pista.Text = p.t(clave, nil)
	r.pista.Refresh()

	// `background: black` o `white` de la web: el negro y el blanco puros, no la tinta ni
	// el papel del tema, que es lo que hace PowerPoint.
	if p.Pantalla == Blanca {
		r.apagon.FillColor = color.White
	} else {
		r.apagon.FillColor = color.Black
	}
	r.apagon.Refresh()

	// Inerte si no lleva a ningún sitio: con ocultas al final (o al principio), el tope
	// no es la última diapositiva sino la última que se enseña.
	quieto := func(dir int) bool {
		d, s := Avanzar(p.M.Diapos, p.Diapo, p.Paso, dir)
		return d == p.Diapo && s == p.Paso
	}
	p.mandos.cuadricula.Activo = p.cuadricula != nil
	p.mandos.lapiz.Activo = p.Lapiz
	// Es su acción y no su estado: la voz suena sola, y hay que poder pararla.
	p.mandos.voz.icono, p.mandos.voz.rotulo = iconos.EdVolumen, p.t("slides.narration.listen", nil)
	if p.voz != nil && p.voz.estado == vozSonando {
		p.mandos.voz.icono, p.mandos.voz.rotulo = iconos.EdPausa, p.t("slides.narration.quiet", nil)
	}
	p.mandos.notas.Activo = p.Notas
	p.mandos.anterior.Inerte = quieto(-1)
	p.mandos.siguiente.Inerte = quieto(1)
	for _, b := range p.mandos.todos() {
		b.Refresh()
	}
	r.Layout(p.Size())
	canvas.Refresh(p)
}

// ---- mandos ----

// botonVisor es PresentButton: 38,5 × 38,5, `rounded-md`, borde blanco al 22 %, fondo
// negro al 45 % (blanco al 24 % pulsado) y el glifo blanco de 16. Frena el clic —si no,
// el visor avanzaría además de lo que haga el botón—.
type botonVisor struct {
	widget.BaseWidget
	p        *Presentacion
	icono    iconos.Ed
	rotulo   string
	alPulsar func()
	Activo   bool
	Inerte   bool
	encima   bool
	enfocado bool
}

var (
	_ fyne.Tappable     = (*botonVisor)(nil)
	_ fyne.Focusable    = (*botonVisor)(nil)
	_ desktop.Hoverable = (*botonVisor)(nil)
)

func nuevoBotonVisor(p *Presentacion, i iconos.Ed, rotulo string, f func()) *botonVisor {
	b := &botonVisor{p: p, icono: i, rotulo: rotulo, alPulsar: f}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonVisor) Tapped(*fyne.PointEvent) {
	if !b.Inerte && b.alPulsar != nil {
		b.alPulsar()
	}
}

// Los mandos se atenúan juntos y vuelven enteros al apuntar a CUALQUIERA de ellos o al
// llegarles el foco (`focus-within:opacity-100 hover:opacity-100` del grupo).
func (b *botonVisor) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.p.avivar() }
func (b *botonVisor) MouseMoved(*desktop.MouseEvent) {}
func (b *botonVisor) MouseOut()                      { b.encima = false; b.p.avivar() }
func (b *botonVisor) FocusGained()                   { b.enfocado = true; b.p.avivar() }
func (b *botonVisor) FocusLost()                     { b.enfocado = false; b.p.avivar() }

// TypedRune: el espacio pulsa el botón; el resto de caracteres siguen siendo del visor
// (N, P, B…), como en la web, donde la tecla sube del botón al visor. Con la pantalla
// apagada, también el espacio la devuelve y nada más.
func (b *botonVisor) TypedRune(r rune) {
	if r == ' ' && b.p.Pantalla == Encendida && !b.p.ayudaAbierta() {
		b.Tapped(nil)
		return
	}
	b.p.Runa(r)
}

func (b *botonVisor) TypedKey(e *fyne.KeyEvent) {
	if (e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter) && b.p.Pantalla == Encendida {
		b.Tapped(nil)
		return
	}
	b.p.Tecla(e.Name) // el resto de teclas siguen siendo del visor: Escape sale
}

func (b *botonVisor) AccessibilityLabel() string             { return b.rotulo }
func (b *botonVisor) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (p *Presentacion) avivar() {
	vivos := false
	for _, b := range p.mandos.todos() {
		vivos = vivos || b.encima || b.enfocado
	}
	if vivos != p.vivos {
		p.vivos = vivos
		for _, b := range p.mandos.todos() {
			b.Refresh()
		}
	}
}

func (b *botonVisor) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(LadoBotonVisor, LadoBotonVisor)
}

func (b *botonVisor) CreateRenderer() fyne.WidgetRenderer {
	r := &botonVisorRenderer{
		b:    b,
		aro:  ui.NuevoAro(tema.Forma("radius-control"), ui.SinHueco, tema.Oscuro),
		caja: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.Forma("radius-control")),
	}
	r.dibujar()
	r.Refresh()
	return r
}

type botonVisorRenderer struct {
	b       *botonVisor
	icono   iconos.Ed
	aro     *ui.Aro
	caja    *ui.Caja
	glifo   *iconos.Dibujo
	objetos []fyne.CanvasObject
}

// dibujar pone el glifo del botón: el de la voz cambia.
func (r *botonVisorRenderer) dibujar() {
	r.icono = r.b.icono
	r.glifo = iconos.TrazoEdConTinta(r.icono, IconoBotonVisor, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	r.objetos = append(append(r.aro.Objetos(), r.caja.Objetos()...), r.glifo.Objeto())
}

func (r *botonVisorRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonVisorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonVisorRenderer) Destroy()                     {}

func (r *botonVisorRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	r.glifo.Colocar((t.Width-IconoBotonVisor)/2, (t.Height-IconoBotonVisor)/2, IconoBotonVisor)
}

// Refresh pinta los tres colores con la opacidad del grupo encima.
//
// ponytail: la web atenúa el GRUPO ya compuesto (`opacity-35`); aquí se multiplica el
// alfa de cada capa, y donde el borde, el fondo y el glifo se solapan el resultado
// difiere en unos pocos niveles. Fyne no tiene opacidad de subárbol.
func (r *botonVisorRenderer) Refresh() {
	if r.icono != r.b.icono {
		r.dibujar()
	}
	op := float32(1)
	if !r.b.p.vivos {
		op = OpacidadMandos
	}
	if r.b.Inerte {
		op *= 0.3 // `disabled:opacity-30`
	}
	alfa := func(c color.NRGBA) color.NRGBA { c.A = uint8(float32(c.A) * op); return c }
	fondo := color.NRGBA{A: 115} // negro al 45 %
	if r.b.Activo {
		fondo = color.NRGBA{R: 255, G: 255, B: 255, A: 61} // blanco al 24 %
	}
	r.caja.Pintar(alfa(fondo), alfa(color.NRGBA{R: 255, G: 255, B: 255, A: 56})) // blanco al 22 %
	r.glifo.TenirCon(alfa(color.NRGBA{R: 255, G: 255, B: 255, A: 255}))
	r.aro.Pintar(tema.Oscuro)
	r.aro.Ver(r.b.enfocado)
	r.Layout(r.b.Size())
}

// ---- enlaces de acción ----

// enlaceCaja es la capa pulsable de una caja con enlace: el clic navega, abre la web o
// reproduce el medio, y NO avanza el visor. Es `role="link"` con el destino por nombre, y con
// el teclado se llega con Tab y se pulsa con Intro. Nada de esto pasa solo: el avance
// automático no pulsa.
type enlaceCaja struct {
	widget.BaseWidget
	p        *Presentacion
	caja     Caja
	aro      *ui.Aro
	enfocado bool
}

var (
	_ fyne.Tappable      = (*enlaceCaja)(nil)
	_ fyne.Focusable     = (*enlaceCaja)(nil)
	_ desktop.Cursorable = (*enlaceCaja)(nil)
)

func nuevoEnlaceCaja(p *Presentacion, c Caja) *enlaceCaja {
	e := &enlaceCaja{p: p, caja: c}
	e.ExtendBaseWidget(e)
	return e
}

func (e *enlaceCaja) Tapped(ev *fyne.PointEvent) {
	if ev != nil { // con el ratón no se queda el foco: el siguiente Intro avanza
		if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
			c.Unfocus()
		}
	}
	if href := EnlaceDe(e.caja); href != "" && e.p.AbrirEnlace != nil {
		e.p.AbrirEnlace(href)
		return
	}
	if len(e.caja.Accion) == 0 && e.caja.Tipo == "media" {
		e.p.AbrirMedio(e.caja)
		return
	}
	if d := DestinoAccionEn(e.caja.Accion, e.p.Diapo, e.p.ultima(), Saltables(e.p.M.Diapos)); d != SinDestino {
		e.p.Ir(d, 0)
	}
}

func (e *enlaceCaja) FocusGained() { e.enfocar(true) }
func (e *enlaceCaja) FocusLost()   { e.enfocar(false) }

func (e *enlaceCaja) enfocar(si bool) {
	e.enfocado = si
	e.Refresh()
}

// TypedRune y TypedKey: Intro lo pulsa y las demás teclas siguen siendo del visor. Con la
// pantalla apagada, también Intro es del visor: la devuelve y nada más.
func (e *enlaceCaja) TypedRune(r rune) { e.p.Runa(r) }

func (e *enlaceCaja) TypedKey(k *fyne.KeyEvent) {
	if ui.SubirEscape(e, k) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if (k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter) && e.p.Pantalla == Encendida && e.p.cuadricula == nil {
		e.Tapped(nil)
		return
	}
	e.p.Tecla(k.Name)
}

// Cursor es el `cursor: pointer` de la caja con enlace.
func (e *enlaceCaja) Cursor() desktop.Cursor { return desktop.PointerCursor }

// AccessibilityLabel es `actionLabel`, el destino dicho con palabras, o la web que abre.
func (e *enlaceCaja) AccessibilityLabel() string {
	if href := EnlaceDe(e.caja); href != "" {
		return e.p.t("sheet.link.open", i18nVars{"url": htmltext.RotuloEnlace(href)})
	}
	var s string
	if json.Unmarshal(e.caja.Accion, &s) == nil {
		switch s {
		case "first":
			return e.p.t("slides.link.goFirst", nil)
		case "last":
			return e.p.t("slides.link.goLast", nil)
		case "next":
			return e.p.t("slides.link.goNext", nil)
		case "prev":
			return e.p.t("slides.link.goPrev", nil)
		}
	}
	var n int
	_ = json.Unmarshal(e.caja.Accion, &n)
	return e.p.t("slides.link.goTo", i18nVars{"n": n})
}

func (e *enlaceCaja) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

func (e *enlaceCaja) CreateRenderer() fyne.WidgetRenderer {
	e.aro = ui.NuevoAro(tema.RadioSM, ui.SinHueco, tema.Oscuro)
	r := &enlaceRenderer{e: e, objetos: append(e.aro.Abierto().Objetos(), canvas.NewRectangle(color.Transparent))}
	r.Refresh()
	return r
}

type enlaceRenderer struct {
	e       *enlaceCaja
	objetos []fyne.CanvasObject
}

func (r *enlaceRenderer) MinSize() fyne.Size           { return fyne.NewSize(1, 1) }
func (r *enlaceRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *enlaceRenderer) Destroy()                     {}
func (r *enlaceRenderer) Layout(t fyne.Size)           { r.e.aro.Colocar(t) }
func (r *enlaceRenderer) Refresh() {
	r.e.aro.Ver(r.e.enfocado)
	canvas.Refresh(r.e)
}

// ---- abrirla en una ventana ----

// Presentar abre la presentación en una ventana a pantalla completa, desde la
// diapositiva `desde`. `moderador` abre además la vista del moderador.
//
// El pantalla completa es del TOOLKIT y no de la plataforma: `SetFullScreen` lo
// resuelve en los cinco destinos. Va en una ventana PROPIA y no encima del editor: la
// web la pone encima porque en un navegador no hay otra; aquí, cerrarla devuelve el
// foco a la ventana del editor, que sigue donde estaba.
func Presentar(m *Modelo, desde int, moderador bool, idioma i18n.Locale,
	rotulo func(string, i18nVars) string, almacen Almacen,
) *Presentacion {
	a := fyne.CurrentApp()
	w := a.NewWindow(rotulo("slides.present", nil))
	w.SetPadded(false)
	p := NuevaPresentacion(m, desde, rotulo)
	p.Almacen = almacen
	p.Avance = LeerAvance(almacen)
	p.AlSalir = func() { w.Close() }
	p.AbrirMedio = func(c Caja) {
		if ini, fin := RecorteDeMedio(c); ui.EsMovil() && seOyeAqui(c) && ini+fin > 0 {
			p.verMedio(c, idioma, abrirMedio, func(f func()) { go f() })
			return
		}
		AbrirMedioDelSistema(c)
	}
	p.AbrirEnlace = func(href string) { _ = api.AbrirEnlace(a, href) }
	teclado(w, p)
	w.SetContent(p)
	w.SetFullScreen(true)
	if HayModerador() {
		p.AlCambiarModerador = ventanaModerador(p, idioma, rotulo)
	} else {
		p.AlCambiarModerador = ModeradorEnLaMisma(w, p, idioma)
	}
	// Explicar diez minutos la misma diapositiva no puede apagar el proyector.
	// Clave por ventana: puede haber dos presentaciones a la vez.
	clave := fmt.Sprintf("presentar-%p", p)
	ventana.PantallaEncendida(a, clave, true)
	w.SetOnClosed(func() {
		ventana.PantallaEncendida(a, clave, false)
		p.terminar()
		if p.Moderador && p.AlCambiarModerador != nil {
			p.AlCambiarModerador(false)
		}
	})
	w.Show()
	if moderador {
		p.alternarModerador()
	}
	p.ArmarAvance()
	return p
}

// HayModerador dice si la vista del moderador va en una segunda ventana. En un teléfono
// o una tableta no la hay: va en la misma, como la otra pestaña de la web (ver
// ModeradorEnLaMisma).
func HayModerador() bool { return !ui.EsTactil() }

// ModeradorEnLaMisma es la vista del moderador donde no hay segunda ventana: la misma
// ventana pasa de la presentación a la vista, como se pasa de pestaña en el navegador
// del teléfono, y vuelve tocando la diapositiva actual o con la P.
func ModeradorEnLaMisma(w fyne.Window, p *Presentacion, idioma i18n.Locale) func(bool) {
	var (
		parar func()
		mover func()
	)
	return func(abierta bool) {
		if !abierta {
			if parar != nil {
				parar()
				parar, p.AlMover = nil, mover
			}
			w.SetContent(p)
			return
		}
		if parar != nil {
			return
		}
		mod := NuevoModerador(p, idioma)
		mod.AlVolver = p.alternarModerador
		mover = p.AlMover
		p.AlMover = func() {
			mod.Refresh()
			if mover != nil {
				mover()
			}
		}
		w.SetContent(mod)
		parar = cadaSegundo(mod.Refresh)
	}
}

func teclado(w fyne.Window, p *Presentacion) {
	w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) { p.Tecla(e.Name) })
	w.Canvas().SetOnTypedRune(p.Runa)
	ui.AlAtras(w.Canvas(), func() bool {
		if p.Moderador {
			p.alternarModerador()
		} else {
			p.Tecla(fyne.KeyEscape)
		}
		return true
	})
}

// ventanaModerador devuelve lo que abre y cierra la segunda ventana: la del moderador,
// de 1040 × 720, con el MISMO teclado que el visor y un reloj que la repinta cada
// segundo mientras está abierta. Cerrarla a mano apaga el moderador, como el
// `beforeunload` de la web.
func ventanaModerador(p *Presentacion, idioma i18n.Locale, rotulo func(string, i18nVars) string) func(bool) {
	var (
		wm    fyne.Window
		parar func()
	)
	return func(abierta bool) {
		if !abierta {
			if wm != nil {
				wm.Close()
			}
			return
		}
		if wm != nil {
			return
		}
		mod := NuevoModerador(p, idioma)
		wm = fyne.CurrentApp().NewWindow(rotulo("slides.presenter.title", nil))
		wm.SetPadded(false)
		wm.SetContent(mod)
		wm.Resize(fyne.NewSize(AnchoModerador, AltoModerador))
		teclado(wm, p)
		mover := p.AlMover
		p.AlMover = func() {
			mod.Refresh()
			if mover != nil {
				mover()
			}
		}
		parar = cadaSegundo(mod.Refresh)
		wm.SetOnClosed(func() {
			parar()
			wm, p.AlMover = nil, mover
			if p.Moderador {
				p.cuadricula = nil // no es para el público
				p.Moderador = false
				p.Refresh()
			}
		})
		wm.Show()
	}
}
