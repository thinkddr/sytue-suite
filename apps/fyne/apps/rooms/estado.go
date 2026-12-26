// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Contrapartida de StatusMenu.tsx dentro de la pantalla principal declarada en
// pantalla.go.
//
// El menú de «tu estado»: la presencia (En línea, Ausente, No molestar), el estado
// personalizado con su caducidad (`ui.BloqueEstado`, el mismo del menú de cuenta), y
// «Marcar todo como leído».
//
// «Activar/desactivar avisos de mensajes directos» es una preferencia del Hub, que es
// quien reparte los avisos a todas las apps y dispositivos (ver `avisosdirectos.go`).
// La presencia elegida se marca con el FONDO (`aria-current` con `bg-bg-subtle`), sin tic,
// como en StatusMenu.tsx.

// estadosElegibles son `SELECTABLE_STATES`, con su punto.
var estadosElegibles = []struct {
	estado api.EstadoPresencia
	punto  ui.Presencia
}{
	{api.EnLinea, ui.EnLinea}, {api.Ausente, ui.Ausente}, {api.NoMolestar, ui.NoMolestar},
}

// ---- En la Sala ----

// AbrirEstado despliega el menú de «tu estado» colgando de su disparador.
func (sa *Sala) AbrirEstado(disparador fyne.CanvasObject) {
	t := sa.P.T
	l := sa.P.Lateral
	var m *ui.Menu
	elementos := make([]fyne.CanvasObject, 0, 8)
	for _, e := range estadosElegibles {
		it := ui.NuevoElementoMenu(t.T(clavePresencia(e.punto), nil), iconos.Ninguno, func() {
			sa.CambiarPresencia(e.estado, l.EstadoPersonal, false, time.Time{})
		})
		it.Punto = e.punto.Token()
		it.Actual = l.Presencia == e.punto || (l.Presencia == ui.SinPresencia && e.punto == ui.EnLinea)
		elementos = append(elementos, it)
	}
	bloque := ui.NuevoBloqueEstado(t, l.EstadoPersonal, func(texto string, c ui.Caducidad) {
		m.Cerrar()
		sa.CambiarPresencia(presenciaAPI(l.Presencia), texto, true, ui.CaducaEn(c, sa.ahora()))
	})
	elementos = append(elementos, ui.NuevoSeparadorMenu(), bloque, ui.NuevoSeparadorMenu(),
		ui.NuevoElementoMenu(t.T("status.markAllRead", nil), iconos.Tic, sa.MarcarTodoLeido))
	if sa.PonerPrefAviso != nil {
		// La acción va en el TEXTO (activar/desactivar): el nombre accesible dice el efecto.
		clave := "status.dmAlertsOff"
		if sa.directosCallados {
			clave = "status.dmAlertsOn"
		}
		elementos = append(elementos, ui.NuevoElementoMenu(t.T(clave, nil), iconos.Campana, func() {
			m.Cerrar()
			sa.AlternarAvisosDirectos()
		}))
	}
	elementos = append(elementos, sa.entradasPausa(t, sa.P.Locale, func() { m.Cerrar() })...)
	elementos = append(elementos,
		ui.NuevoElementoMenu(t.T("notify.openSettings", nil), iconos.Ajustes, func() {
			m.Cerrar()
			sa.AbrirAjustesAviso()
		}))
	m = ui.NuevoMenu(elementos...)
	m.Rotulo = t.T("status.yours", nil)
	sa.bloqueEstado = bloque
	m.Mostrar(disparador)
}

// presenciaAPI es la vuelta de PresenciaDe: sin presencia cuenta como «en línea».
func presenciaAPI(p ui.Presencia) api.EstadoPresencia {
	for _, e := range estadosElegibles {
		if e.punto == p {
			return e.estado
		}
	}
	if p == ui.Desconectado {
		return api.Desconectado
	}
	return api.EnLinea
}

// CambiarPresencia es `changeMyPresence`: se pinta ya y se publica en el Hub, que es
// quien la reparte. Con `conPlazo`, `caduca` es cuándo se borra el estado (el cero, que
// no caduca); sin él se conserva la caducidad vigente. Guardarlo y quitarlo a su hora es
// de la sesión (`sesion.Suite.PonerEstado`), que lo comparte con el menú de cuenta.
func (sa *Sala) CambiarPresencia(e api.EstadoPresencia, texto string, conPlazo bool, caduca time.Time) {
	l := sa.P.Lateral
	antes, mensaje, plazo := l.Presencia, l.EstadoPersonal, l.EstadoCaduca
	if !conPlazo {
		caduca = plazo
	}
	l.Presencia, l.EstadoPersonal, l.EstadoCaduca = PresenciaDe(e), texto, caduca
	sa.P.Refrescar()
	if sa.AlPonerPresencia == nil || sa.AlPonerEstado == nil {
		return
	}
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		if !conPlazo && texto == mensaje { // no hace propio uno que se puso en otra app
			return struct{}{}, sa.AlPonerPresencia(ctx, e)
		}
		return struct{}{}, sa.AlPonerEstado(ctx, e, texto, caduca)
	}, func(_ struct{}, err error) {
		if err != nil {
			l.Presencia, l.EstadoPersonal, l.EstadoCaduca = antes, mensaje, plazo
			sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("account.presenceFailed", nil))
			sa.P.Refrescar()
		}
	})
}

// MarcarCanalLeido es el «Marcar como leído» de UNA fila (`marcarCanalLeido`): su
// contador a cero ya y el acuse al servicio. Uno que falle lo devuelve el siguiente
// recuento de no leídos.
func (sa *Sala) MarcarCanalLeido(c Canal) {
	delete(sa.pend, c.ID)
	if c.ID == sa.abierto {
		sa.noLeidoAbierto = false
	}
	sa.pintarCanales()
	sa.P.Refrescar()
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, sa.S.MarkRead(ctx, c.ID) },
		func(struct{}, error) {})
}

// MarcarTodoLeido es `marcarTodoLeido`: todos los contadores a cero de golpe, cada
// canal pendiente dado por leído, y el aviso con cuántos.
func (sa *Sala) MarcarTodoLeido() {
	var pendientes []string
	for id, p := range sa.pend {
		if p.Unread > 0 || p.Mentions > 0 {
			pendientes = append(pendientes, id)
		}
	}
	clear(sa.pend)
	sa.noLeidoAbierto = false
	sa.pintarCanales()
	sa.P.Refrescar()
	t := sa.P.T
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		for _, id := range pendientes {
			_ = sa.S.MarkRead(ctx, id) // `allSettled`: uno que falle no para a los demás
		}
		return struct{}{}, nil
	}, func(struct{}, error) {
		// Con nada pendiente, decirlo: «0 conversaciones» parecía un fallo.
		if len(pendientes) == 0 {
			sa.P.Avisar(ui.AvisoInfo, t.T("status.nothingUnread", nil))
			return
		}
		sa.P.Avisar(ui.AvisoExito, t.T("status.markedAllRead", i18n.Vars{"count": len(pendientes)}))
	})
}
