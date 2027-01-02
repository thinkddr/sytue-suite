// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// errSinEquipos: ni equipo ni conversaciones de fuera; no hay nada que enseñar.
var errSinEquipos = errors.New("fuentes: rooms sin equipos")

// Salas es de dónde lee Rooms: el servicio (api.Rooms) o, sin cuenta, las notas de este equipo
// y las cuentas de mensajería que la persona haya puesto (local/chat).
type Salas interface {
	Teams(ctx context.Context) ([]api.RoomsTeam, error)
	Channels(ctx context.Context, equipo string) ([]api.RoomsChannel, error)
	ExternalChannels(ctx context.Context) ([]api.RoomsChannel, []api.RoomsUnread, error)
	Unread(ctx context.Context, equipo string) ([]api.RoomsUnread, error)
}

// Rooms cuenta los canales y lo pendiente con la regla de la lista (api.PendientesRooms:
// un canal silenciado o con «nada» no suma; con «menciones», solo las menciones) y enseña los
// canales públicos de la casa; sin cuenta, también las notas de la persona, que son privadas
// porque son solo suyas (EsNota). Nunca descifra ni enseña con quién es un directo.
// Peticiones: 2-4.
func Rooms(_ Comunes, r Salas) widgets.Fuente {
	propio := sinNotas
	if n, ok := r.(interface{ EsNota(canal string) bool }); ok {
		propio = n.EsNota
	}
	return func(ctx context.Context) (widgets.Detail, error) {
		equipos, err := r.Teams(ctx)
		if err != nil {
			return widgets.Detail{}, err
		}
		fuera, pendFuera, errFuera := r.ExternalChannels(ctx)
		canales := make([]api.RoomsChannel, 0, len(fuera))
		var pend []api.RoomsUnread
		pendientesCompletos := errFuera == nil
		switch {
		case len(equipos) > 0:
			if canales, err = r.Channels(ctx, equipos[0].ID); err != nil {
				return widgets.Detail{}, err
			}
			pendEquipo, errPend := r.Unread(ctx, equipos[0].ID)
			pend = pendEquipo
			pendientesCompletos = pendientesCompletos && errPend == nil
		case errFuera != nil || len(fuera) == 0:
			return widgets.Detail{}, errors.Join(errSinEquipos, errFuera)
		}
		if errFuera != nil {
			// Sin las de fuera, el número de conversaciones mentiría.
			return widgets.Detail{}, errFuera
		}
		return detalleRooms(append(canales, fuera...), append(pend, pendFuera...), pendientesCompletos, propio), nil
	}
}

// sinNotas: con cuenta, un canal privado tiene más gente dentro.
func sinNotas(string) bool { return false }

// detalleRooms: los canales públicos de la casa y las notas propias, delante los que te mencionan y los que
// tienen algo pendiente. En el orden del servicio, lo pendiente se quedaba fuera de las
// filas en cuanto había más canales que sitio.
func detalleRooms(canales []api.RoomsChannel, pend []api.RoomsUnread, pendientesCompletos bool, propio func(canal string) bool) widgets.Detail {
	porCanal := make(map[string]api.RoomsUnread, len(pend))
	for _, p := range pend {
		porCanal[p.ChannelID] = p
	}
	visto := make(map[string]bool, len(canales))
	var sinLeer int64
	var items []widgets.Item
	peso := map[string]int{} // por ruta: lo pendiente, y encima de todo las menciones
	for _, c := range canales {
		if c.Archived || c.ID == "" || visto[c.ID] {
			continue
		}
		visto[c.ID] = true
		p := porCanal[c.ID]
		n := api.PendientesRooms(c.Muted, c.NotifyLevel, p.Unread, p.Mentions)
		sinLeer += int64(n)
		if (c.Kind == "public" || propio(c.ID)) && !c.External && c.Name != "" {
			insignia := ""
			if pendientesCompletos && n > 0 {
				insignia = strconv.Itoa(n)
				peso[RutaCanal(c.ID)] = n
				if p.Mentions > 0 {
					peso[RutaCanal(c.ID)] += 1 << 30
				}
			}
			items = append(items, widgets.Item{
				Title: "#" + c.Name, Subtitle: c.Topic, Badge: insignia, Unread: pendientesCompletos && n > 0,
				Route: RutaCanal(c.ID),
			})
		}
	}
	slices.SortStableFunc(items, func(a, b widgets.Item) int { return cmp.Compare(peso[b.Route], peso[a.Route]) })
	contadores := []widgets.Counter{{Kind: "channels", Value: int64(len(visto))}}
	if pendientesCompletos {
		contadores = append([]widgets.Counter{{Kind: "unread", Value: min(sinLeer, 1_000_000_000_000)}}, contadores...)
	}
	return widgets.Detail{Counters: contadores, Items: widgets.SanitizeItems(items)}
}
