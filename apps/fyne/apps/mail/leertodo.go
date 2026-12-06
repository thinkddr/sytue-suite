// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Marcar todo como leído» es `marcarCarpetaLeida` de MailApp.tsx: pone leída la
// carpeta ENTERA, no solo la página que la lista tiene cargada.
//
// En la web lo hace el servicio de una vez (`readAllIn`), pero esta app trabaja sobre
// el buzón privado de la bóveda (`api.Mail.WithPrivateData`), que no tiene esa orden y
// solo acepta UN mensaje por cambio (`changeMessage` del núcleo rechaza los lotes
// hasta que haya transacciones de varios objetos). Así que se recorre la carpeta
// página a página y cada no leído se marca por su lado.

// topePaginasLeerTodo es lo más que se recorre: un cursor que no avanza no puede
// dejar la orden dando vueltas para siempre.
const topePaginasLeerTodo = 1000

// leerCarpeta marca leídos todos los no leídos de una carpeta y dice cuántos han sido.
// Si algo falla a medias, lo ya marcado se queda así (es idempotente) y se devuelve
// cuántos iban con el error.
func leerCarpeta(ctx context.Context, s Servicio, carpeta string) (int, error) {
	marcados := 0
	cursor := ""
	for range topePaginasLeerTodo {
		pagina, siguiente, err := s.Messages(ctx, carpeta, cursor, PorPagina)
		if err != nil {
			return marcados, err
		}
		for _, m := range pagina {
			if m.Has(api.MailFlagSeen) {
				continue
			}
			if err := s.SetFlagMany(ctx, []string{m.ID}, api.MailFlagSeen, true); err != nil {
				return marcados, err
			}
			marcados++
		}
		if siguiente == "" || siguiente == cursor {
			break
		}
		cursor = siguiente
	}
	return marcados, nil
}

// leerTodoVisible dice si la cabecera ofrece «Marcar todo como leído»: una carpeta
// PROPIA (ni una cuenta externa, ni un buzón compartido, ni una etiqueta, ni una
// búsqueda) que aún tenga no leídos según su contador.
func (b *Buzon) leerTodoVisible() bool {
	c, hay := b.carpetaActual()
	return hay && !b.P.Bandeja.SoloLectura && b.externa == nil && b.compartido == nil && c.SinLeer > 0
}

// leerTodo atiende el botón. Mientras va, otro clic no lanza otra pasada.
func (b *Buzon) leerTodo() {
	c, hay := b.carpetaActual()
	if !hay || b.leyendoTodo {
		return
	}
	b.leyendoTodo = true
	pedir(b, func(ctx context.Context) (int, error) {
		return leerCarpeta(ctx, b.S, c.ID)
	}, func(n int, err error) {
		b.leyendoTodo = false
		// Lo cargado de esa carpeta se pone al día al momento; el resto ya está leído
		// y llega así al paginar. Con un fallo a medias no se sabe cuáles fueron: los
		// trae el sondeo del delta, sin recargar la lista ni cerrar lo que se lee.
		if err == nil && b.carpetaVista() == c.ID {
			var ids []string
			for _, m := range b.mensajes {
				if !m.Has(api.MailFlagSeen) {
					ids = append(ids, m.ID)
				}
			}
			if len(ids) > 0 {
				b.marcar(ids, api.MailFlagSeen, true)
			}
		}
		b.refrescarContadores()
		if err != nil {
			b.avisar(ui.AvisoPeligro, "error.seen", nil)
			return
		}
		b.avisar(ui.AvisoExito, "list.markedAllRead", i18n.Vars{"count": n})
	})
}
