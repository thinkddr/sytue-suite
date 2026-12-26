// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Recordármelo
//
// Posponer mueve el correo y lo devuelve el servicio, así que en el buzón privado no existe.
// Un recordatorio es de este dispositivo y no mueve nada: ese día la conversación sale encima
// de Recibidos.

// isoConMilesimas es el `toISOString()` de la web, para que lo guardado sea lo mismo.
const isoConMilesimas = "2006-01-02T15:04:05.000Z07:00"

// AvisoDeRecordatorio es uno que ya ha llegado, con el asunto leído del buzón.
type AvisoDeRecordatorio struct {
	Recordatorio
	Asunto string
}

// recordar pone (o cambia de fecha) el recordatorio de un hilo.
func (b *Buzon) recordar(hilo string, cuando time.Time) {
	antes := b.recordatorios()
	if !FechaDePosponerValida(cuando, b.P.Bandeja.ahora()) {
		b.avisar(ui.AvisoPeligro, "snooze.invalid", nil)
		return
	}
	otros := slices.DeleteFunc(slices.Clone(antes), func(r Recordatorio) bool { return r.Hilo == hilo })
	if len(otros) >= TopeRecordatorios {
		b.avisar(ui.AvisoInfo, "remind.limit", i18n.Vars{"count": TopeRecordatorios})
		return
	}
	r := Recordatorio{Hilo: hilo, Cuando: cuando.UTC().Format(isoConMilesimas)}
	b.guardarRecordatorios(append([]Recordatorio{r}, otros...))
	b.avisarConDeshacer(b.P.T.T("remind.saved", i18n.Vars{"date": FechaLarga(b.P.Locale, cuando.In(time.Local))}),
		func() { b.guardarRecordatorios(antes) })
}

// quitarRecordatorio es el botón de la franja y el aspa del grupo.
func (b *Buzon) quitarRecordatorio(hilo string) {
	antes := b.recordatorios()
	b.guardarRecordatorios(slices.DeleteFunc(slices.Clone(antes), func(r Recordatorio) bool { return r.Hilo == hilo }))
	b.avisarConDeshacer(b.P.T.T("remind.removed", nil), func() { b.guardarRecordatorios(antes) })
}

func (b *Buzon) guardarRecordatorios(rs []Recordatorio) {
	b.guardarAqui(ClaveRecordatorios, rs)
	b.ponerSeguimientoDelHilo()
	b.pintarLista()
}

// ponerVencidos deja los recordatorios que ya han llegado, con su asunto. El hilo que ya no
// existe se olvida.
func (b *Buzon) ponerVencidos(rs []Recordatorio, leidos map[string][]api.MailMessage) {
	b.recordados = nil
	olvidar := map[string]bool{}
	for _, r := range rs {
		ms, leido := leidos[r.Hilo]
		switch {
		case !leido: // sin red no se sabe: ni sale ni se olvida
		case len(ms) == 0:
			olvidar[r.Hilo] = true
		default:
			ultimo := slices.MaxFunc(ms, func(a, x api.MailMessage) int { return a.ReceivedAt.Compare(x.ReceivedAt) })
			b.recordados = append(b.recordados, AvisoDeRecordatorio{Recordatorio: r, Asunto: ultimo.Subject})
		}
	}
	if len(olvidar) > 0 {
		b.guardarAqui(ClaveRecordatorios, slices.DeleteFunc(b.recordatorios(), func(r Recordatorio) bool { return olvidar[r.Hilo] }))
	}
}

// avisarConDeshacer es el aviso de algo hecho en este dispositivo, con su vuelta atrás.
func (b *Buzon) avisarConDeshacer(titulo string, deshacer func()) {
	b.avisarConAccion(ui.AvisoExito, titulo, "", "compose.undo", deshacer)
}

// avisarConAccion es un aviso con un botón; `rotulo` es su clave.
func (b *Buzon) avisarConAccion(tono ui.TonoAviso, titulo, desc, rotulo string, accion func()) {
	t := b.P.T
	a := ui.NuevoAviso(tono, titulo, desc)
	a.RotuloCerrar = t.T("ui.dismissNotification", nil)
	a.RotuloAccion = t.T(rotulo, nil)
	a.AlPulsarAccion = accion
	b.P.Notificar(a)
}
