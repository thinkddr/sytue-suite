// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// DesdeAviso hace lo que dice un botón del aviso de un correo nuevo —`ui.AccionArchivar`,
// `ui.AccionLeer` o `ui.AccionResponder`— con la conversación `hilo`, esté o no en la
// lista. Archivar y leer no traen la ventana; contestar llama a `traer` y deja el redactor
// abierto. Si no se puede ni leer la conversación, se trae la ventana y se abre: que nadie
// crea archivado lo que no lo está. false si el botón no es de estos.
func (b *Buzon) DesdeAviso(hilo, accion string, traer func()) bool {
	if hilo == "" || !slices.Contains([]string{ui.AccionArchivar, ui.AccionLeer, ui.AccionResponder}, accion) {
		return false
	}
	abrir := func() {
		traer()
		b.AbrirHilo(hilo)
	}
	if accion == ui.AccionResponder {
		abrir()
	}
	type leido struct {
		mensajes []Mensaje
		cuerpo   Cuerpo
	}
	pedir(b, func(ctx context.Context) (leido, error) {
		ms, err := b.S.Thread(ctx, hilo)
		if err != nil || len(ms) == 0 {
			return leido{}, err
		}
		var l leido
		for _, m := range ms {
			l.mensajes = append(l.mensajes, MensajeDe(m))
		}
		if accion == ui.AccionResponder {
			x, errCuerpo := b.leerMensaje(ctx, ms[0].ID)
			l.cuerpo = CuerpoDe(x, errCuerpo)
		}
		return l, nil
	}, func(l leido, err error) {
		if err != nil || len(l.mensajes) == 0 {
			if accion != ui.AccionResponder {
				abrir()
			}
			return
		}
		if !b.conHiloDelAviso(l.mensajes, l.cuerpo, accion) {
			abrir()
		}
	})
	return true
}

// conHiloDelAviso es DesdeAviso con la conversación ya leída; false si no ha podido.
func (b *Buzon) conHiloDelAviso(ms []Mensaje, cuerpo Cuerpo, accion string) bool {
	switch accion {
	case ui.AccionResponder:
		// La cita sale de lo ya leído. Si el lector aún no lo ha bajado, se le presta y no se
		// le deja: al leerlo él mira además si trae una invitación o de dónde darse de baja.
		if _, ya := b.cuerpos[ms[0].ID]; !ya && !cuerpo.Fallo {
			b.cuerpos[ms[0].ID] = cuerpo
			defer delete(b.cuerpos, ms[0].ID)
		}
		b.responder(ms[0], Responder)
	case ui.AccionLeer:
		b.marcarConvs(AgruparPorHilo(ms), api.MailFlagSeen, true, "error.seen")
	case ui.AccionArchivar:
		// Solo lo que está en Recibidos: lo que contestaste vive en Enviados y ahí se queda.
		entrada, hayEntrada := b.carpetaDeRol("inbox")
		archivo, hayArchivo := b.carpetaDeRol("archive")
		if !hayEntrada || !hayArchivo {
			return false
		}
		ms = slices.DeleteFunc(ms, func(m Mensaje) bool { return m.CarpetaID != entrada.ID })
		b.moverConvs(AgruparPorHilo(ms), archivo)
	}
	return true
}
