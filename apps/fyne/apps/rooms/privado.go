// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Convertir en canal privado»: un canal público pasa a privado, y solo en ese sentido
// (docs/decisions.md, enmienda de 2026-12-06 al ADR 0077). Es el gemelo de
// lib/hacerPrivado.ts y de `pedirHacerPrivado` de `ChatApp.tsx`.

// HacedorPrivado es un servicio que sabe pasar un canal público a privado. Lo cumplen
// *api.Rooms y el Agregador de Sytue Office; un servicio sin el método no lo ofrece.
type HacedorPrivado interface {
	MakeChannelPrivate(ctx context.Context, canal string) (api.RoomsChannel, error)
}

// DecidePrivado es un servicio que decide él, canal a canal, si se ofrece. Es Sytue
// Office: allí los permisos viven en cada proveedor (el nivel de Matrix), no en un
// roster de Rooms, y en Slack, Teams, Google Chat o Notas no se ofrece nunca.
type DecidePrivado interface {
	PuedeHacerPrivado(canal string) bool
}

var _ HacedorPrivado = (*api.Rooms)(nil)

// OfreceHacerPrivado es `ofreceHacerPrivado`: un canal público y quien lo administra.
// Los archivados no llegan al carril, así que aquí no hace falta mirarlos.
func OfreceHacerPrivado(c Canal, administra bool) bool {
	return administra && c.Clase == Publico
}

// ClaveErrorPrivado es `claveErrorPrivado`: un canal por defecto del equipo tiene su
// explicación; lo demás (sin permiso, sin red) es un «no se pudo».
func ClaveErrorPrivado(err error) string {
	if api.EsCanalPorDefecto(err) {
		return "channel.makePrivateDefault"
	}
	return "channel.makePrivateFailed"
}

// puedeHacerPrivado dice si los menús lo ofrecen: el servicio sabe hacerlo y, o lo
// decide él (Sytue Office), o es un público que quien mira podría borrar (admin del
// canal o del equipo), que es la verja del servicio.
func (sa *Sala) puedeHacerPrivado(c Canal) bool {
	if _, ok := sa.S.(HacedorPrivado); !ok || c.Clase != Publico {
		return false
	}
	if d, ok := sa.S.(DecidePrivado); ok {
		return d.PuedeHacerPrivado(c.ID)
	}
	return OfreceHacerPrivado(c, sa.puedeBorrar(c))
}

// PedirHacerPrivado confirma diciendo qué cambia y que no tiene vuelta atrás, y lo hace.
func (sa *Sala) PedirHacerPrivado(c Canal) {
	t := sa.P.T
	sa.confirmar(t.T("channel.confirmMakePrivate", i18n.Vars{"name": c.Nombre}), t.T("channel.makePrivate", nil), true,
		func() { sa.HacerPrivado(c) })
}

// HacerPrivado pone el candado ya y lo quita, con su aviso, si el servicio dice que no.
func (sa *Sala) HacerPrivado(c Canal) {
	h, ok := sa.S.(HacedorPrivado)
	if !ok {
		return
	}
	sa.marcarPrivado(c.ID, "private")
	pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) { return h.MakeChannelPrivate(ctx, c.ID) },
		func(_ api.RoomsChannel, err error) {
			if err == nil {
				return
			}
			sa.marcarPrivado(c.ID, "public")
			sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T(ClaveErrorPrivado(err), nil))
		})
}

// alHacersePrivado es la trama `channel_made_private`: el candado sin recargar y, en
// el canal abierto, el aviso de que ha pasado, que es la constancia que queda (el
// servidor no puede escribir en un canal cifrado). Quien no es miembro no lo tiene en
// el carril, y el servidor le corta la suscripción justo después.
func (sa *Sala) alHacersePrivado(canal string) {
	i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal })
	if i < 0 || sa.canales[i].Kind != "public" {
		return
	}
	sa.marcarPrivado(canal, "private")
	if canal == sa.abierto {
		sa.P.Avisar(ui.AvisoInfo, sa.P.T.T("channel.nowPrivate", i18n.Vars{"name": sa.canalDe(sa.canales[i]).Nombre}))
	}
}

// marcarPrivado pone esa clase al canal en el carril y, si es el abierto, en la
// cabecera, que es donde se pinta la píldora de «Privado».
func (sa *Sala) marcarPrivado(canal, clase string) {
	i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal })
	if i < 0 {
		return
	}
	sa.canales[i].Kind = clase
	sa.pintarCanales()
	if canal == sa.abierto {
		sa.P.Canal.Cabecera.Canal.Clase = sa.canalDe(sa.canales[i]).Clase
	}
	sa.P.Refrescar()
}
