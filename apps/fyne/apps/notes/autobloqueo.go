// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// EL BLOQUEO POR INACTIVIDAD: un cuaderno cifrado abierto se cierra solo, como con «Bloquear
// ahora», tras los minutos que se elijan en este equipo. Antes se guarda lo pendiente, y si no
// se puede no se cierra: se vuelve a intentar.
//
// Fyne no avisa de toda tecla ni de todo clic: se los da a quien los atiende. Así que cada poco
// se mira si ha cambiado algo que solo cambia la persona (`huella`), y se compara la HORA de lo
// último: un contador se pararía con el equipo suspendido, que es cuando más falta hace.

// minutosAutobloqueo son las opciones; cero, nunca.
var minutosAutobloqueo = []int{0, 5, 15, 60}

const (
	// cadaInactividad es cada cuánto se mira, y reintentoBloqueo cuánto se espera cuando no se
	// ha podido cerrar.
	cadaInactividad  = 5 * time.Second
	reintentoBloqueo = time.Minute
)

// inactividad es el estado de la vigilancia. Solo se toca en el hilo de la interfaz.
type inactividad struct {
	reloj *time.Timer
	// visto es lo que había la última vez que se miró, y cuando; ultima, la última actividad.
	visto          huella
	mirado, ultima time.Time
	// espera es hasta cuándo no se vuelve a intentar, y cerrando, que hay un intento en marcha.
	espera   time.Time
	cerrando bool
}

// huella es lo que hay en pantalla que solo cambia quien usa la app.
type huella struct {
	foco                  fyne.Focusable
	capa                  fyne.CanvasObject
	texto, captura        string
	cursor, ancla         Pos
	posicion              int
	desplazado, propio    fyne.Position
	vista                 Vista
	cuaderno, nota, nueva string
	cajon                 bool
}

// ahoraDePared es la hora sin el reloj monótono, que no corre con el equipo suspendido.
func ahoraDePared() time.Time { return time.Now().Round(0) }

func (p *Pantalla) huellaDeAhora() huella {
	h := huella{
		captura: p.capturaTexto, vista: p.vista, cuaderno: p.activo.ID, nota: p.lienzo.Seleccionada,
		nueva: p.lienzo.Renombrando, cajon: p.cajon,
	}
	if s := p.desplazador; s != nil {
		h.desplazado = s.Offset
	}
	if s := p.propia.scroll; s != nil {
		h.propio = s.Offset
	}
	if s := p.pagina.scroll; s != nil {
		h.propio = s.Offset
	}
	if s := p.edicion; s != nil {
		h.texto, h.cursor, h.ancla = s.html, s.editor.cur, s.editor.ancla
	}
	if p.win == nil {
		return h
	}
	c := p.win.Canvas()
	h.foco, h.capa = c.Focused(), c.Overlays().Top()
	if e := ui.CampoDe(h.foco); e != nil {
		h.texto, h.posicion = h.texto+"\x00"+e.Texto(), e.PosicionDelCursor()
	}
	return h
}

// vigila dice si hay algo que cerrar.
func (p *Pantalla) vigilaInactividad() bool {
	return p.recuerdos.autobloqueo > 0 && p.activo.Cifrado && !p.bloqueado && p.clave != nil
}

// vigilarInactividad arranca la vigilancia si hace falta. La llama cada repintado; se para sola.
func (p *Pantalla) vigilarInactividad() {
	i := &p.inactivo
	if i.reloj != nil || !p.vigilaInactividad() {
		return
	}
	i.ultima, i.mirado, i.visto, i.espera = ahoraDePared(), ahoraDePared(), p.huellaDeAhora(), time.Time{}
	p.citarInactividad()
}

func (p *Pantalla) citarInactividad() {
	p.inactivo.reloj = time.AfterFunc(cadaInactividad, func() {
		p.enHilo(func() {
			p.inactivo.reloj = nil
			if !p.vigilaInactividad() {
				return
			}
			p.mirarInactividad(ahoraDePared(), true)
			p.citarInactividad()
		})
	})
}

// ComprobarInactividad mira en el acto. La llama quien monta la app al volver de segundo plano,
// antes de que lo que hubiera en pantalla cuente como actividad.
func (p *Pantalla) ComprobarInactividad() {
	if p.vigente() && p.vigilaInactividad() && p.inactivo.reloj != nil {
		p.mirarInactividad(ahoraDePared(), false)
	}
}

// mirarInactividad apunta la actividad o, si ya hace demasiado de la última, cierra. Con
// `cuenta`, lo que haya cambiado desde la última vez es actividad; si entre las dos ha pasado
// mucho más de lo que tarda en mirarse, el equipo ha estado suspendido y no lo es.
func (p *Pantalla) mirarInactividad(ahora time.Time, cuenta bool) {
	i := &p.inactivo
	h := p.huellaDeAhora()
	if h != i.visto {
		if cuenta && ahora.Sub(i.mirado) < 4*cadaInactividad {
			i.ultima, i.espera = ahora, time.Time{}
		}
		i.visto = h
	}
	i.mirado = ahora
	if ahora.Sub(i.ultima) < time.Duration(p.recuerdos.autobloqueo)*time.Minute || i.cerrando || ahora.Before(i.espera) {
		return
	}
	p.cerrarPorInactividad(ahora)
}

// cerrarPorInactividad guarda lo que se estaba escribiendo y, si se ha guardado, bloquea.
func (p *Pantalla) cerrarPorInactividad(ahora time.Time) {
	i := &p.inactivo
	i.espera = ahora.Add(reintentoBloqueo)
	if p.migrando || p.conflicto != nil || p.guardandoCaptura || p.creando || p.subiendo.Load() > 0 {
		return
	}
	if p.lienzo.Renombrando != "" {
		// Un título a medio escribir se guarda al perder el foco: el próximo intento lo
		// encuentra guardado.
		if p.win != nil {
			ui.Enfocar(p.win.Canvas(), nil)
		}
		i.espera = time.Time{}
		return
	}
	s := p.edicion
	if s == nil {
		p.bloquearSolo()
		return
	}
	if s.fallido.Load() {
		s.guardado = "" // el último no llegó: se manda otra vez
	}
	if s.html != s.guardado && !p.hayRed() {
		return
	}
	i.cerrando = true
	if !p.iniciar(func() {
		p.enHiloEsperar(func() { p.guardarEdicion(s) })
		guardada := p.esperarGuardado(s)
		p.enHilo(func() {
			i.cerrando = false
			// Lo que se haya hecho mientras tanto es actividad: ya no toca cerrar.
			if guardada && p.edicion == s && p.vigilaInactividad() && p.huellaDeAhora() == i.visto {
				p.bloquearSolo()
			}
		})
	}) {
		i.cerrando = false
	}
}

// bloquearSolo cierra también los diálogos: detrás de uno, lo descifrado seguiría a la vista.
func (p *Pantalla) bloquearSolo() {
	for _, d := range p.dialogos {
		d.Cerrar()
	}
	p.dialogos = nil
	if p.menu != nil {
		p.menu.Cerrar()
	}
	p.bloquear()
	if p.bloqueado {
		p.avisoSuelto(p.tr.T("crypto.autoLocked", nil))
	}
}

// dialogoAutobloqueo elige los minutos.
func (p *Pantalla) dialogoAutobloqueo() {
	rotulos := make([]string, len(minutosAutobloqueo))
	for i, m := range minutosAutobloqueo {
		if m == 0 {
			rotulos[i] = p.tr.T("crypto.autoLockNever", nil)
		} else {
			rotulos[i] = p.tr.T("crypto.autoLockAfter", i18n.Vars{"count": strconv.Itoa(m)})
		}
	}
	p.dialogoEleccion("crypto.autoLock", rotulos, max(slices.Index(minutosAutobloqueo, p.recuerdos.autobloqueo), 0), func(i int) {
		p.recuerdos.autobloqueo = minutosAutobloqueo[i]
		p.guardarRecuerdo("autobloqueo", p.recuerdos.autobloqueo)
		p.vigilarInactividad()
	})
}
