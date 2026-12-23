// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"math"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// En la web: apps/frontend/apps/rooms/src/client/useTeclasDeLlamada.ts, useSilenciado.ts
//
// Lo que la vista de la llamada hace por su cuenta: el reloj de la cabecera, avisar de que
// se habla con el micrófono cerrado y abrirlo mientras se mantiene Espacio.

// latidoLlamada es cada cuánto se mira el reloj y el nivel del micrófono.
const latidoLlamada = 250 * time.Millisecond

// medidorMicro guarda el pico de lo que capta el micrófono de la llamada. Vive en la rutina
// de audio: atómico y sin memoria. Solo mide con `activo`, que es estar silenciado y querer
// el aviso; el nivel no sale de aquí y el sonido no se guarda.
type medidorMicro struct {
	activo atomic.Bool
	pico   atomic.Uint64
}

func (m *medidorMicro) capturado(pcm []int16) {
	if !m.activo.Load() {
		return
	}
	for n := nivelDe(pcm); ; {
		antes := m.pico.Load()
		if n <= math.Float64frombits(antes) || m.pico.CompareAndSwap(antes, math.Float64bits(n)) {
			return
		}
	}
}

// leer es el pico desde la última vez.
func (m *medidorMicro) leer() float64 { return math.Float64frombits(m.pico.Swap(0)) }

// ConMedidor envuelve la tarjeta de sonido de la llamada para poder decir «estás silenciado».
func (sa *Sala) ConMedidor(d llamada.Dispositivo) llamada.Dispositivo {
	if d == nil {
		return nil
	}
	return dispositivoMedido{Dispositivo: d, m: &sa.medidor}
}

type dispositivoMedido struct {
	llamada.Dispositivo

	m *medidorMicro
}

func (d dispositivoMedido) Abrir(capturado, reproducir func([]int16)) (func(), error) {
	if capturado == nil {
		return d.Dispositivo.Abrir(nil, reproducir)
	}
	return d.Dispositivo.Abrir(func(pcm []int16) {
		d.m.capturado(pcm)
		capturado(pcm)
	}, reproducir)
}

// vozLlamada es el estado de todo esto en la vista.
type vozLlamada struct {
	// AvisoSilenciado y PulsarHablar son los dos ajustes del menú, y AlAjustar los guarda.
	AvisoSilenciado, PulsarHablar bool
	AlAjustar                     func()
	// Medidor es el del micrófono; nil, no se puede avisar.
	Medidor *medidorMicro
	// Ahora es el reloj; las pruebas lo mueven.
	Ahora func() time.Time

	entrada       time.Time
	reloj         *relojLlamada
	silenciado    Silenciado
	avisoMudo     *AvisoSolo // a la vista mientras no sea nil
	hablando      bool
	pararLatido   func()
	mudoALaVista  bool
	conTeclaLarga bool // el lienzo avisa de cuándo se suelta una tecla
}

func (v *VistaLlamada) ahora() time.Time {
	if v.Ahora != nil {
		return v.Ahora()
	}
	return time.Now()
}

// Empezar arranca el reloj, el medidor y las teclas en la ventana de la llamada.
func (v *VistaLlamada) Empezar(c fyne.Canvas) {
	v.entrada = v.ahora()
	c.SetOnTypedKey(v.Tecla)
	if d, ok := c.(desktop.Canvas); ok {
		v.conTeclaLarga = true
		d.SetOnKeyDown(func(k *fyne.KeyEvent) { v.TeclaAbajo(c, k) })
		d.SetOnKeyUp(func(k *fyne.KeyEvent) {
			if k.Name == fyne.KeySpace {
				v.Callar()
			}
		})
	}
	v.latir()
}

// Terminar lo para todo. Se llama al cerrar la ventana.
func (v *VistaLlamada) Terminar() {
	v.Callar()
	if v.pararLatido != nil {
		v.pararLatido()
		v.pararLatido = nil
	}
	if v.Medidor != nil {
		v.Medidor.activo.Store(false)
	}
}

func (v *VistaLlamada) latir() {
	// Con otra cosa enfocada o encima, el soltar de la tecla ya no llega aquí.
	if v.hablando && !v.teclasLibres(fyne.CurrentApp().Driver().CanvasForObject(v)) {
		v.Callar()
	}
	ahora := v.ahora()
	if v.reloj != nil {
		v.reloj.poner(RelojDeLlamada(ahora.Sub(v.entrada)))
	}
	mide := v.Medidor != nil && v.AvisoSilenciado && !v.micro && v.L.PuedePublicar()
	avisa := false
	if v.Medidor != nil {
		v.Medidor.activo.Store(mide)
	}
	if mide {
		avisa = v.silenciado.Medir(v.Medidor.leer(), ahora)
	} else {
		v.silenciado = Silenciado{}
	}
	if avisa != v.mudoALaVista {
		v.mudoALaVista = avisa
		v.Refresh()
	}
	if v.Esperar != nil {
		v.pararLatido = v.Esperar(latidoLlamada, v.latir)
	}
}

// componerMudo es «Tienes el micrófono silenciado», con el botón que lo abre, o «Hablando»
// mientras Espacio tiene el micrófono abierto.
func (v *VistaLlamada) componerMudo(vr tema.Variante) fyne.CanvasObject {
	v.avisoMudo = nil
	if v.hablando {
		v.avisoMudo = NuevoAvisoSolo(v.T.T("meet.speaking", nil), vr)
		return v.avisoMudo
	}
	if !v.mudoALaVista {
		return nil
	}
	v.avisoMudo = NuevoAvisoSolo(v.T.T("meet.mutedSpeaking", nil), vr)
	v.avisoMudo.Boton = ui.NuevoBoton(v.T.T("meet.unmuteMic", nil), v.AlternarMicro).Con(ui.Primario, ui.TallaSM)
	return v.avisoMudo
}

// teclasLibres dice si una tecla suelta es de la llamada: nada enfocado —el chat es un
// campo, y un botón enfocado se pulsa con Espacio— y sin menú ni diálogo encima.
func (v *VistaLlamada) teclasLibres(c fyne.Canvas) bool {
	return c != nil && c.Focused() == nil && c.Overlays().Top() == nil
}

// TeclaAbajo son M, V y H, y Espacio para hablar mientras se mantiene. Es el momento de
// pulsar y no el de escribir: mantener M no abre y cierra el micrófono sin parar.
func (v *VistaLlamada) TeclaAbajo(c fyne.Canvas, k *fyne.KeyEvent) {
	if !v.teclasLibres(c) || conModificador() {
		return
	}
	if k.Name == fyne.KeySpace {
		if v.PulsarHablar && !v.micro && !v.hablando {
			v.AlternarMicro()
			v.hablando = v.micro
			v.Refresh()
		}
		return
	}
	if v.hablando {
		return // M la dejaría en un estado que nadie ha pedido
	}
	switch AccionDeTecla(string(k.Name)) {
	case AccionMicro:
		v.AlternarMicro()
	case AccionCamara:
		if v.ConCamara {
			v.AlternarCamara()
		}
	case AccionMano:
		if v.L.PuedePublicar() {
			v.AlternarMano()
		}
	case AccionNinguna:
	}
}

// Callar cierra el micrófono que abrió Espacio: al soltarla, al perder la ventana el foco
// —la tecla se da por soltada— y al salir.
func (v *VistaLlamada) Callar() {
	if !v.hablando {
		return
	}
	v.hablando = false
	if v.micro {
		v.AlternarMicro()
	}
}

// conModificador: Ctrl+V o ⌘M no son de la llamada.
func conModificador() bool {
	d, ok := fyne.CurrentApp().Driver().(desktop.Driver)
	return ok && d.CurrentKeyModifiers()&^fyne.KeyModifierShift != 0
}

// ajustesDelMicro son los dos del menú, cada uno con lo que hace debajo. Hablar con Espacio,
// solo donde el sistema dice cuándo se suelta una tecla.
func (v *VistaLlamada) ajustesDelMicro() []fyne.CanvasObject {
	if v.AlAjustar == nil || !v.L.PuedePublicar() {
		return nil
	}
	vr := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	out := []fyne.CanvasObject{ui.NuevoSeparadorMenu()}
	poner := func(clave string, valor *bool) {
		e := ui.NuevoElementoMenu(v.T.T(clave, nil), iconos.Ninguno, func() {
			*valor = !*valor
			v.AlAjustar()
			v.Refresh()
		})
		e.Marcada = *valor
		ayuda := ui.NuevoParrafo(v.T.T(clave+"Help", nil), tema.TextoXS, ui.Normal, "text-muted", vr)
		out = append(out, e, container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Abj: tema.Espacio(1.5)},
			ui.AlAncho(anchoAyudaMicro, ayuda)))
	}
	if v.conTeclaLarga {
		poner("meet.pushToTalk", &v.PulsarHablar)
	}
	poner("meet.mutedNotice", &v.AvisoSilenciado)
	return out
}

// anchoAyudaMicro es el `w-56` de lo que explica cada ajuste.
var anchoAyudaMicro = tema.Espacio(56)

// relojLlamada es lo que se lleva dentro, con su nombre: el número solo no dice de qué es.
type relojLlamada struct {
	widget.BaseWidget

	rotulo string
	texto  *canvas.Text
}

func nuevoRelojLlamada(rotulo string, vr tema.Variante) *relojLlamada {
	r := &relojLlamada{rotulo: rotulo, texto: ui.Texto("0:00", tema.TextoSM, ui.Normal, tema.Color("neutral-400", vr))}
	r.ExtendBaseWidget(r)
	return r
}

func (r *relojLlamada) AccessibilityLabel() string             { return r.rotulo + ": " + r.texto.Text }
func (r *relojLlamada) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (r *relojLlamada) poner(s string) {
	if r.texto.Text == s {
		return
	}
	r.texto.Text = s
	r.texto.Refresh()
}

// ancho deja sitio a la hora: sin él, el nombre de la sala se movería al llegar.
func (r *relojLlamada) ancho() float32 {
	return max(ui.Medir(r.texto.Text, tema.TextoSM, ui.Normal).Width, ui.Medir("00:00", tema.TextoSM, ui.Normal).Width)
}

func (r *relojLlamada) CreateRenderer() fyne.WidgetRenderer { return &relojRenderer{r: r} }

type relojRenderer struct{ r *relojLlamada }

func (x *relojRenderer) MinSize() fyne.Size { return fyne.NewSize(x.r.ancho(), tema.TextoSM.Linea) }

func (x *relojRenderer) Layout(fyne.Size)             { ui.ColocarTexto(x.r.texto, tema.TextoSM, 0, 0) }
func (x *relojRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{x.r.texto} }
func (x *relojRenderer) Refresh()                     { x.r.texto.Refresh() }
func (x *relojRenderer) Destroy()                     {}
