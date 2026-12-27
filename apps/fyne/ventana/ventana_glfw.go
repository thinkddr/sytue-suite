// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build (linux || darwin || windows) && !android && !ios && !wasm && !test_web_driver

package ventana

import (
	"math"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Fyne no enseña su `*glfw.Window`, pero sí deja correr algo con el contexto de la ventana
// puesto (`RunWithContext`), y ahí GLFW dice de cuál es. La ventana de las pruebas no lo
// tiene, y entonces aquí no se hace nada.
type conContexto interface{ RunWithContext(f func()) }

// nativaDe es la ventana de GLFW, o nil si aún no se ha creado, si se está cerrando o si no
// es una ventana de verdad.
func nativaDe(w fyne.Window) (gw *glfw.Window) {
	if c, ok := w.(conContexto); ok {
		c.RunWithContext(func() { gw = glfw.GetCurrentContext() })
	}
	return gw
}

// cuandoExista llama a `f` en cuanto la ventana nativa exista. Fyne la crea al enseñarla y
// no avisa: casi siempre es en la vuelta siguiente, pero una app que arranca en la bandeja
// puede tardar horas, y se vuelve a mirar cada segundo —lo que el bucle de Fyne ya se
// despierta de por sí—. Se deja de mirar cuando nadie la recuerda ya.
func cuandoExista(w fyne.Window, f func(*glfw.Window)) {
	if _, ok := w.(conContexto); !ok {
		return
	}
	var mirar func()
	mirar = func() {
		if recordadas[w] == nil {
			return
		}
		if gw := nativaDe(w); gw != nil {
			f(gw)
			return
		}
		time.AfterFunc(time.Second, func() { fyne.Do(mirar) })
	}
	// En otra rutina: antes de que corra la app, `fyne.Do` desde la principal no espera al
	// bucle, y la ventana todavía no está.
	go fyne.Do(mirar)
}

// seguir la maximiza si estaba maximizada —salvo donde el doble clic del sistema no sabría
// restaurarla después— y se queda escuchando cuándo pierde el foco y cuándo se cierra. Fyne tiene un solo receptor por app para lo primero y uno por ventana
// para lo segundo, y los dos están ocupados: aquí se encadenan los de GLFW.
func seguir(w fyne.Window, r *recordada) {
	cuandoExista(w, func(gw *glfw.Window) {
		if r.clave == Principal {
			escritorio.FijarVentana(Nativa(w))
		}
		if r.ultima.Maximizada && !escritorio.DobleClicRellena() {
			gw.Maximize()
		}
		var foco glfw.FocusCallback
		foco = gw.SetFocusCallback(func(x *glfw.Window, tiene bool) {
			if !tiene {
				guardar(w)
			}
			if foco != nil {
				foco(x, tiene)
			}
		})
		var cerrar glfw.CloseCallback
		cerrar = gw.SetCloseCallback(func(x *glfw.Window) {
			guardar(w)
			if cerrar != nil {
				cerrar(x)
			}
		})
		r.cerrar = func() {
			guardar(w)
			if cerrar != nil {
				cerrar(gw)
			}
		}
	})
}

// alPulsar le enseña a `f` cada tecla de la ventana antes que a Fyne; si dice que era suya,
// no sigue.
func alPulsar(w fyne.Window, f func(tecla) bool) {
	cuandoExista(w, func(gw *glfw.Window) {
		var teclas glfw.KeyCallback
		teclas = gw.SetKeyCallback(func(x *glfw.Window, k glfw.Key, codigo int, a glfw.Action, m glfw.ModifierKey) {
			if a == glfw.Press && f(pulsacionDe(k, codigo, m).cual()) {
				return
			}
			if teclas != nil {
				teclas(x, k, codigo, a, m)
			}
		})
	})
}

func pulsacionDe(k glfw.Key, codigo int, m glfw.ModifierKey) pulsacion {
	m &= glfw.ModControl | glfw.ModAlt | glfw.ModShift | glfw.ModSuper
	p := pulsacion{EsF11: k == glfw.KeyF11, EsW: k == glfw.KeyW, Ctrl: m == glfw.ModControl, Suelta: m == 0}
	if p.Ctrl {
		p.Nombre = glfw.GetKeyName(k, codigo)
	}
	return p
}

// monitores son los de ahora, el principal primero; vacío si aún no se pueden preguntar.
func monitores(w fyne.Window) []Rect {
	if _, ok := w.(conContexto); !ok {
		return nil // sin una ventana de Fyne creada, GLFW no está en marcha y esto aborta
	}
	todos := glfw.GetMonitors()
	r := make([]Rect, 0, len(todos))
	for _, m := range todos {
		x, y, ancho, alto := m.GetWorkarea()
		if ancho > 0 && alto > 0 {
			r = append(r, Rect{X: x, Y: y, Ancho: ancho, Alto: alto, Escala: escalaDe(m)})
		}
	}
	return r
}

// escalaDe es la que tendrá el lienzo en ese monitor, con las cuentas de Fyne
// (`calculatedScale`). En macOS y en Wayland las coordenadas ya vienen descontadas de la
// densidad de la pantalla.
func escalaDe(m *glfw.Monitor) float32 {
	e := escalaDeLaPersona()
	if runtime.GOOS != "darwin" && !enWayland() {
		sistema, _ := m.GetContentScale()
		e *= sistema
	}
	return float32(math.Round(float64(e*10)) / 10)
}

func enWayland() bool { return glfw.GetPlatform() == glfw.PlatformWayland }

// medir es cómo está la ventana ahora; false si está minimizada (ahí Windows la dice en
// -32000), a pantalla completa o si no existe.
func medir(w fyne.Window) (Marco, bool) {
	gw := nativaDe(w)
	e := w.Canvas().Scale()
	if gw == nil || e <= 0 || gw.GetMonitor() != nil || gw.GetAttrib(glfw.Iconified) == glfw.True {
		return Marco{}, false
	}
	ancho, alto := gw.GetSize()
	m := Marco{
		Ancho: float32(ancho) / e, Alto: float32(alto) / e,
		Maximizada: gw.GetAttrib(glfw.Maximized) == glfw.True,
	}
	if !enWayland() {
		m.X, m.Y = gw.GetPos()
		m.Situada = true
	}
	return m, true
}

func llamarAtencion(w fyne.Window) {
	if gw := nativaDe(w); gw != nil {
		gw.RequestAttention()
	}
}
