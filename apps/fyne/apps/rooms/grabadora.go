// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"bytes"
	"context"
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En la web: apps/frontend/apps/rooms/src/components/GrabadoraDeVoz.tsx
//
// Mensajes de voz: se graba SOLO al pulsar el botón, se ve que se graba, se escucha antes
// de mandarlo y se descarta si no gusta. El micrófono se suelta al parar. Usa la misma
// tarjeta de sonido que la llamada (`AudioDe`); el fichero es un adjunto como otro (voz.go).

// faseVoz es en qué anda la grabadora.
type faseVoz uint8

const (
	vozEspera faseVoz = iota // abriendo el micrófono
	vozGraba
	vozLista
	vozDenegada // sin permiso
	vozFallida
)

// cadaVoz es cada cuánto se pinta el nivel y el tiempo, y maxVoz lo más que se baja de una
// nota para escucharla: lo que ocupa una de TopeVoz, con margen. Lo mayor se descarga.
const (
	cadaVoz       = 250 * time.Millisecond
	maxVoz        = 12 << 20
	muestrasDeVoz = int(TopeVoz/time.Second) * MuestreoVoz
	idPropia      = "la-que-se-graba"
)

// grabadora es la grabación en curso, o la hecha y aún sin añadir. Hay una como mucho.
type grabadora struct {
	sa     *Sala
	ambito ambitoSubida
	panel  *PanelVoz

	// mu guarda lo que escribe la rutina de audio.
	mu    sync.Mutex
	pcm   []int16
	nivel float64
	fin   bool

	cerrar func() // suelta el micrófono; nil, ya suelto
	parar  func() // el temporizador del panel
}

func (g *grabadora) capturado(pcm []int16) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.fin || len(g.pcm) >= muestrasDeVoz {
		return
	}
	g.nivel = max(g.nivel, nivelDe(pcm))
	g.pcm = append(g.pcm, diezmar(pcm)...)
}

// puedeGrabar: con tarjeta de sonido, dónde subirlo y sin llamada. Durante una llamada no:
// la tarjeta de macOS es una para toda la app, y abrirla otra vez dejaría la llamada muda.
func (sa *Sala) puedeGrabar() bool {
	return sa.AudioDe != nil && sa.Ficheros != nil && sa.ventanaLlamada == nil && sa.abierto != ""
}

// ponerVoz enseña o quita el botón del micrófono en la caja del canal.
func (sa *Sala) ponerVoz() {
	c := sa.P.Canal.Compositor
	antes := c.AlVoz != nil
	c.AlVoz = nil
	if sa.puedeGrabar() {
		c.AlVoz = sa.GrabarVoz
	}
	if antes != (c.AlVoz != nil) {
		c.Refresh()
	}
}

// GrabarVoz abre el micrófono y empieza a grabar.
func (sa *Sala) GrabarVoz() {
	if sa.voz != nil || !sa.puedeGrabar() {
		return
	}
	sa.pararSonido()
	g := &grabadora{sa: sa, ambito: sa.ambitoAdjunto(), pcm: make([]int16, 0, muestrasDeVoz)}
	g.panel = nuevoPanelVoz(sa.P.T)
	g.panel.alParar, g.panel.alDescartar = func() { g.terminar(false) }, sa.descartarVoz
	g.panel.alEscuchar, g.panel.alAnadir = g.escuchar, g.anadir
	sa.voz = g
	sa.P.Canal.Compositor.PonerPanel(g.panel)
	d := sa.AudioDe(sa.MicroElegido, sa.AltavozElegido)
	sa.Lanzar(func() {
		if sa.PedirMicro != nil && sa.PedirMicro() != nil {
			fyne.Do(func() { g.pasar(vozDenegada) })
			return
		}
		cerrar, err := d.Abrir(g.capturado, func(out []int16) { clear(out) })
		fyne.Do(func() {
			switch {
			case err != nil:
				g.pasar(vozFallida)
			case sa.voz != g: // se descartó mientras abría
				cerrar()
			default:
				g.cerrar = cerrar
				g.pasar(vozGraba)
				g.latir()
			}
		})
	})
}

// pasar cambia de fase y lleva el foco a su mando: el anterior se ha ido.
func (g *grabadora) pasar(f faseVoz) {
	if g.sa.voz != g {
		return
	}
	g.panel.fase = f
	g.panel.montar()
	g.sa.P.Canal.Compositor.PonerPanel(g.panel)
	if c := fyne.CurrentApp().Driver().CanvasForObject(g.panel); c != nil && g.panel.mando != nil {
		c.Focus(g.panel.mando)
	}
}

func (g *grabadora) latir() {
	g.mu.Lock()
	n, nivel := len(g.pcm), g.nivel
	g.nivel = 0
	g.mu.Unlock()
	g.panel.poner(duracionVoz(n), nivel)
	if n >= muestrasDeVoz {
		g.terminar(true)
		return
	}
	// Se fue la app mientras el micrófono se abría: EnSegundoPlano no tenía aún qué parar.
	if n > 0 && g.sa.enFondo && ui.EsMovil() {
		g.terminar(false)
		return
	}
	g.parar = g.sa.Esperar(cadaVoz, g.latir)
}

func duracionVoz(muestras int) time.Duration {
	return time.Duration(muestras) * time.Second / MuestreoVoz
}

// soltar para el temporizador y suelta el micrófono. Fuera del cerrojo: cerrar espera a la
// rutina de audio, que lo puede estar pidiendo.
func (g *grabadora) soltar() {
	if g.parar != nil {
		g.parar()
		g.parar = nil
	}
	g.mu.Lock()
	g.fin = true
	g.mu.Unlock()
	if g.cerrar != nil {
		g.cerrar()
		g.cerrar = nil
	}
}

// terminar para la grabación y la deja para escucharla. `tope`, la paró el límite.
func (g *grabadora) terminar(tope bool) {
	if g.cerrar == nil {
		return
	}
	g.soltar()
	g.panel.tope = tope
	g.panel.poner(duracionVoz(len(g.pcm)), 0)
	if !slices.ContainsFunc(g.pcm, func(v int16) bool { return v != 0 }) {
		// macOS no dice que no hay permiso: da silencio.
		g.pasar(vozDenegada)
		return
	}
	g.pasar(vozLista)
}

// descartarVoz la tira, y suelta el micrófono si seguía grabando.
func (sa *Sala) descartarVoz() {
	g := sa.voz
	if g == nil {
		return
	}
	g.soltar()
	if sa.sonando == idPropia {
		sa.pararSonido()
	}
	sa.voz = nil
	sa.P.Canal.Compositor.PonerPanel(nil)
}

// guardarVoz la para y la deja para escuchar: se abre una llamada, que necesita la tarjeta.
func (sa *Sala) guardarVoz() {
	switch g := sa.voz; {
	case g == nil:
	case g.cerrar != nil:
		g.terminar(false)
	case g.panel.fase == vozEspera:
		sa.descartarVoz()
	}
	if sa.sonando != "" {
		sa.pararSonido()
	}
}

func (g *grabadora) escuchar() {
	if g.sa.sonando == idPropia {
		g.sa.pararSonido()
	} else if pcm, err := PCMDe(WAVDe(g.pcm)); err == nil {
		g.sa.tocar(idPropia, pcm)
	}
	g.panel.vigilar(g.sa)
}

// anadir la sube a la caja como cualquier adjunto. Sin red, o sin sitio, se queda aquí.
func (g *grabadora) anadir() {
	c := g.ambito.compositor
	if c.Inerte || !g.sa.adjuntoVigente(g.ambito) {
		return
	}
	if len(c.Pendientes) >= MaxAdjuntos {
		c.PonerAvisoComando(g.sa.P.T.T("composer.maxAttachments", i18n.Vars{"count": MaxAdjuntos}))
		return
	}
	wav := WAVDe(g.pcm)
	g.sa.descartarVoz()
	g.sa.subirDe(g.ambito, NombreDeVoz(g.sa.ahora()), TipoVoz, func() (io.ReadCloser, int64, error) {
		return io.NopCloser(bytes.NewReader(wav)), int64(len(wav)), nil
	})
	c.enfocar()
}

// ---- Escuchar ----

// tocar reproduce unas muestras a la velocidad de la tarjeta. Suena una cosa a la vez.
func (sa *Sala) tocar(id string, pcm []int16) {
	sa.pararSonido()
	if sa.AudioDe == nil {
		return
	}
	var pos atomic.Int64
	sa.sonando = id
	d := sa.AudioDe("", sa.AltavozElegido)
	sa.Lanzar(func() {
		cerrar, err := d.Abrir(nil, func(out []int16) {
			i := min(int(pos.Load()), len(pcm))
			clear(out[copy(out, pcm[i:]):])
			pos.Add(int64(len(out)))
		})
		fyne.Do(func() {
			switch {
			case err != nil:
				if sa.sonando == id {
					sa.sonando = ""
				}
				sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("error.loadFailed", nil))
			case sa.sonando != id || sa.cerrarSonido != nil:
				cerrar() // se paró, o se pidió otra cosa, mientras abría
			default:
				sa.cerrarSonido = cerrar
				sa.esperarFin(id, func() bool { return int(pos.Load()) >= len(pcm)+llamada.Muestreo/5 })
			}
		})
	})
}

// esperarFin suelta el altavoz cuando ha sonado todo, con un margen para lo que la tarjeta
// aún tiene en su cola.
func (sa *Sala) esperarFin(id string, acabo func() bool) {
	sa.finSonido = sa.Esperar(cadaVoz/2, func() {
		if sa.sonando != id {
			return
		}
		if acabo() {
			sa.pararSonido()
			return
		}
		sa.esperarFin(id, acabo)
	})
}

func (sa *Sala) pararSonido() {
	sa.sonando = ""
	if sa.finSonido != nil {
		sa.finSonido()
		sa.finSonido = nil
	}
	if sa.cerrarSonido != nil {
		sa.cerrarSonido()
		sa.cerrarSonido = nil
	}
}

// seEscucha dice si un adjunto es una nota que esta app sabe tocar: WAV. Lo demás se
// descarga, como hasta ahora: no hay códec que lo abra sin una dependencia nueva.
func seEscucha(a Adjunto) bool {
	return (a.Tipo == TipoVoz || a.Tipo == "audio/x-wav" || a.Tipo == "audio/wave") && a.Bytes <= maxVoz
}

// botonEscuchar toca o para una nota recibida. Él mismo mira cuándo ha acabado: la fila se
// puede rehacer mientras suena, y el botón nuevo tiene que saberlo.
func (sa *Sala) botonEscuchar(canal string, a Adjunto) fyne.CanvasObject {
	b := ui.NuevoBotonIcono(iconos.Reproducir, "", nil)
	b.Lado, b.Radio = ui.SueloTactil(tema.Espacio(8)), tema.Forma("radius-control")
	mirar := sa.seguirSonido(b, a.ID)
	b.AlPulsar = func() {
		if sa.sonando == a.ID {
			sa.pararSonido()
		} else {
			sa.Escuchar(canal, a)
		}
		mirar()
	}
	mirar()
	return b
}

// seguirSonido devuelve lo que pone el botón como esté sonando `id`, y lo vuelve a mirar
// hasta que calle.
func (sa *Sala) seguirSonido(b *ui.BotonIcono, id string) func() {
	t := sa.P.T
	var mirar func()
	mirar = func() {
		b.Icono, b.Rotulo = iconos.Reproducir, t.T("voice.play", nil)
		if sa.sonando == id {
			b.Icono, b.Rotulo = iconos.Cuadrado, t.T("voice.stop", nil)
			sa.Esperar(cadaVoz, mirar)
		}
		b.Refresh()
	}
	return mirar
}

// Escuchar baja la nota, la descifra aquí y la toca.
func (sa *Sala) Escuchar(canal string, a Adjunto) {
	if sa.Ficheros == nil || sa.AudioDe == nil {
		return
	}
	sa.pararSonido()
	sa.sonando = a.ID
	pedir(sa, func(ctx context.Context) ([]int16, error) {
		rc, err := sa.Ficheros.ChannelContent(ctx, canal, a.ID, false)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		datos, err := io.ReadAll(io.LimitReader(rc, maxVoz))
		if err != nil {
			return nil, err
		}
		return PCMDe(datos)
	}, func(pcm []int16, err error) {
		switch {
		case sa.sonando != a.ID: // se paró mientras bajaba
		case err != nil:
			sa.sonando = ""
			sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("error.loadFailed", nil))
		default:
			sa.tocar(a.ID, pcm)
		}
	})
}

// ---- El panel ----

// PanelVoz es la caja `border bg-bg rounded-md px-2.5 py-2 text-sm gap-2 flex-wrap` que va
// sobre la de escribir mientras se graba.
type PanelVoz struct {
	widget.BaseWidget

	T *i18n.Translator

	fase     faseVoz
	tope     bool
	duracion time.Duration

	alParar, alDescartar, alEscuchar, alAnadir func()

	reloj *ui.Rotulo
	nivel *ui.BarraProgreso
	// sitioNivel es la caja del nivel, que da el ancho.
	sitioNivel *fyne.Container
	play       *ui.BotonIcono
	mando      fyne.Focusable
	caja       *ui.Caja
	cosas      []fyne.CanvasObject
}

var (
	canalonVoz = tema.Espacio(2.5)
	rellenoVoz = tema.Espacio(2)
	huecoVoz   = tema.Espacio(2)
	// El nivel se encoge en el teléfono para que «Descartar» quepa en la misma fila.
	anchoNivel, anchoNivelEstrecho = tema.Espacio(24), tema.Espacio(9)
)

func nuevoPanelVoz(t *i18n.Translator) *PanelVoz {
	p := &PanelVoz{T: t}
	p.montar()
	p.ExtendBaseWidget(p)
	return p
}

// AccessibilityLabel es el nombre del grupo.
func (p *PanelVoz) AccessibilityLabel() string { return p.T.T("voice.message", nil) }

// AccessibilityRole: un grupo.
func (p *PanelVoz) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// poner cambia el tiempo y el nivel sin rehacer la fila, que perdería el foco.
func (p *PanelVoz) poner(d time.Duration, nivel float64) {
	p.duracion = d
	if p.reloj != nil {
		p.reloj.Texto = RelojDeLlamada(d)
		p.reloj.Refresh()
	}
	if p.nivel != nil {
		p.nivel.Fraccion = nivel
		p.nivel.Refresh()
	}
}

// vigilar pone el botón de escuchar como esté sonando la grabación.
func (p *PanelVoz) vigilar(sa *Sala) {
	if p.play != nil {
		sa.seguirSonido(p.play, idPropia)()
	}
}

// montar rehace las piezas de la fase.
func (p *PanelVoz) montar() {
	t, v := p.T, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.reloj, p.nivel, p.play, p.mando = nil, nil, nil, nil
	reloj := func() fyne.CanvasObject {
		p.reloj = ui.NuevoRotulo(RelojDeLlamada(p.duracion), tema.TextoSM, ui.Normal, "text-muted")
		// Con sitio para «05:00»: si no, todo lo de su derecha bailaría cada segundo.
		return container.New(anchoFijo(ui.Medir("00:00", tema.TextoSM, ui.Normal).Width), p.reloj)
	}
	principal := func(clave string, al func()) fyne.CanvasObject {
		b := ui.NuevoBoton(t.T(clave, nil), al).Con(ui.Primario, ui.TallaSM)
		p.mando = b
		return b
	}
	cerrar := ui.NuevoBoton(t.T("voice.discard", nil), p.descartar).Con(ui.Fantasma, ui.TallaSM)
	p.cosas = nil
	switch p.fase {
	case vozEspera:
		p.cosas = append(p.cosas, ui.NuevaRueda(16, "text-subtle", v))
	case vozGraba:
		punto := canvas.NewCircle(tema.Color("danger", v))
		p.nivel = ui.NuevaBarraProgreso(t.T("voice.recording", nil), 0)
		p.sitioNivel = container.New(anchoFijo(anchoNivel), p.nivel)
		p.cosas = append(p.cosas,
			container.New(cuadro(tema.Espacio(2.5)), punto),
			ui.NuevoRotulo(t.T("voice.recording", nil), tema.TextoSM, ui.Medio, "text"), reloj(),
			p.sitioNivel,
			principal("voice.stop", func() { p.alParar() }))
	case vozLista:
		p.play = ui.NuevoBotonIcono(iconos.Reproducir, t.T("voice.play", nil), func() { p.alEscuchar() })
		p.play.Lado = ui.SueloTactil(tema.Espacio(8))
		p.cosas = append(p.cosas, p.play, reloj(), principal("voice.attach", func() { p.alAnadir() }))
	case vozDenegada, vozFallida:
		clave := "voice.denied"
		if p.fase == vozFallida {
			clave = "voice.failed"
		}
		p.cosas = append(p.cosas, ui.NuevoParrafo(t.T(clave, nil), tema.TextoSM, ui.Normal, "danger-text", v))
		cerrar.Texto = t.T("action.close", nil)
		p.mando = cerrar
	}
	p.cosas = append(p.cosas, cerrar)
	if p.fase == vozLista && p.tope {
		p.cosas = append(p.cosas, ui.NuevoRotulo(
			t.T("voice.limit", i18n.Vars{"count": int(TopeVoz / time.Minute)}), tema.TextoXS, ui.Normal, "text-muted"))
	}
	p.Refresh()
}

func (p *PanelVoz) descartar() {
	if p.alDescartar != nil {
		p.alDescartar()
	}
}

// AltoPara es lo que ocupa a ese ancho, con las piezas que no quepan en otra fila.
func (p *PanelVoz) AltoPara(ancho float32) float32 {
	return 2*(rellenoVoz+tema.Borde) + p.repartir(ancho, false)
}

// repartir coloca las piezas en filas. Un aviso largo va solo, a lo ancho.
func (p *PanelVoz) repartir(ancho float32, mover bool) float32 {
	x, y, cabe := canalonVoz+tema.Borde, rellenoVoz+tema.Borde, max(ancho-2*(canalonVoz+tema.Borde), 0)
	if p.sitioNivel != nil {
		p.sitioNivel.Layout = anchoFijo(anchoNivel)
		if ancho < ui.Estrecho {
			p.sitioNivel.Layout = anchoFijo(anchoNivelEstrecho)
		}
	}
	resto, alto := p.cosas, float32(0)
	if texto, es := p.cosas[0].(*ui.Parrafo); es {
		alto = ui.AltoParrafo(texto, cabe)
		if mover {
			texto.Move(fyne.NewPos(x, y))
			texto.Resize(fyne.NewSize(cabe, alto))
		}
		resto, alto = p.cosas[1:], alto+huecoVoz
	}
	return alto + colocarEnvuelto(resto, x, y+alto, cabe, huecoVoz, mover)
}

// CreateRenderer implementa fyne.Widget.
func (p *PanelVoz) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.caja = ui.NuevaCaja(tema.Color("bg", v), tema.Color("border", v), tema.RadioMD)
	return &panelVozRenderer{p: p}
}

type panelVozRenderer struct{ p *PanelVoz }

func (r *panelVozRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.p.AltoPara(r.p.Size().Width))
}
func (r *panelVozRenderer) Destroy() {}
func (r *panelVozRenderer) Objects() []fyne.CanvasObject {
	return append(r.p.caja.Objetos(), r.p.cosas...)
}

func (r *panelVozRenderer) Layout(t fyne.Size) {
	ui.MoverCaja(r.p.caja, fyne.Position{}, t)
	r.p.repartir(t.Width, true)
}

func (r *panelVozRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.p.caja.Pintar(tema.Color("bg", v), tema.Color("border", v))
	r.Layout(r.p.Size())
	canvas.Refresh(r.p)
}

// cuadro es un `h-* w-*`: su hijo mide justo eso.
type cuadro float32

func (c cuadro) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSquareSize(float32(c)) }
func (c cuadro) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.Position{})
		o.Resize(t)
	}
}
