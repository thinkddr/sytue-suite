// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package avisos

import (
	"cmp"
	"fmt"
	"net/url"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Los recordatorios de Calendar y Notepads los programa cada app y, en Linux con la
// app cerrada, los avisa el Hub leyendo sus almacenes (HU-06). Tienen que ser los
// MISMOS —clave, texto y enlace—: si no, el Hub avisaría otra vez lo que la app ya
// avisó, o abriría otra cosa. Por eso se forman aquí, una vez (R-NO-COPIAR).

// IDDeEvento es el identificador del recordatorio de una ocurrencia, por lo que mandan el
// servicio y el Hub: el evento, el inicio de la repetición y cuándo toca. Es el mismo lo
// ponga el sistema o llegue por el Hub, y por eso no suena dos veces.
func IDDeEvento(evento string, inicio, toca time.Time) string {
	return escritorio.ClaveDeAviso("calendar.reminder", evento, inicio.UTC().Format(time.RFC3339), toca.UTC().Format(time.RFC3339))
}

// IDDeNota es el de una nota que vence en `vence`.
func IDDeNota(nota string, vence time.Time) string {
	return escritorio.ClaveDeAviso("notes.reminder", nota, vence.UTC().Format(time.RFC3339))
}

// DeEvento es el recordatorio de una ocurrencia de un evento, `minutos` antes de su
// inicio. Lleva la hora (o la fecha, si es de todo el día) y el lugar; pulsado, abre el
// evento en Calendar. `esquema` es el de la app que lo abre (espacio.Esquema).
func DeEvento(esquema, id, titulo, lugar string, inicio time.Time, todoElDia bool, minutos int) Aviso {
	cuerpo := inicio.Local().Format("15:04")
	if todoElDia {
		cuerpo = inicio.UTC().Format("2006-01-02")
	}
	if lugar != "" {
		cuerpo += " · " + lugar
	}
	cuando := inicio.Add(-time.Duration(minutos) * time.Minute)
	if todoElDia {
		cuando = api.Reminder{AllDay: true, TriggerAt: cuando}.Suena(time.Local)
	}
	return Aviso{
		Clave:  fmt.Sprintf("%s/%s/%d", id, inicio.UTC().Format(time.RFC3339), minutos),
		Titulo: titulo,
		Cuerpo: cuerpo,
		Cuando: cuando,
		Enlace: esquema + ":/abrir?" + url.Values{"clase": {"evento"}, "id": {id}}.Encode(),
	}
}

// DeNotaRepetida son los de una nota en los próximos días ([Ventana]): el que toca y, si
// repite por calendario, los siguientes.
func DeNotaRepetida(esquema string, r api.NoteReminder, titulo string, ahora time.Time) []Aviso {
	veces := r.Vencimientos(ahora, ahora.Add(Ventana))
	out := make([]Aviso, 0, len(veces))
	for _, vence := range veces {
		out = append(out, DeNota(esquema, r.NoteID, titulo, vence, r.AllDay))
	}
	return out
}

// DeNota es el recordatorio de una nota que vence en `vence`; pulsado, abre la nota en
// Notepads. Sin título, el de la app.
func DeNota(esquema, id, titulo string, vence time.Time, todoElDia bool) Aviso {
	cuerpo := vence.Local().Format("15:04")
	if todoElDia {
		cuerpo = vence.UTC().Format("2006-01-02")
	}
	return Aviso{
		Clave:  id + "/" + vence.UTC().Format(time.RFC3339),
		Titulo: cmp.Or(titulo, "Sytue Notepads"),
		Cuerpo: cuerpo,
		Cuando: vence,
		Enlace: esquema + ":/abrir?" + url.Values{"clase": {"nota"}, "id": {id}}.Encode(),
	}
}
