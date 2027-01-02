// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// Cast lee de `cl` lo mío, lo publicado en la organización y lo que está en directo, sin
// búsqueda, aunque la app esté en otra sección, y la cuota de la cuenta de `cuenta`, el
// cliente del servidor (con la cuenta en Matrix, `cl` es el repositorio privado y la cuota
// sigue siendo del servicio, como en Drive). Si una de las cuatro falla (salvo un 403/404
// o lo que el repositorio privado no tiene), se conserva lo publicado: un directo no
// desaparece por un fallo puntual. Sin cuenta (DeEquipo), `cuenta` es nil y no hay cuota.
// Peticiones: 4.
func Cast(c Comunes, cl, cuenta *api.Cast) widgets.Fuente {
	return func(ctx context.Context) (widgets.Detail, error) {
		mios, err := cl.Videos(ctx, api.CastMine, "", "", "", 24)
		if err != nil {
			return widgets.Detail{}, err
		}
		org, err := cl.Videos(ctx, api.CastOrgScope, api.CastStatusReady, "", "", 12)
		if err := secundaria(err); err != nil {
			return widgets.Detail{}, err
		}
		vivos, err := cl.Videos(ctx, api.CastOrgScope, api.CastStatusLive, "", "", 8)
		if err := secundaria(err); err != nil {
			return widgets.Detail{}, err
		}
		var d widgets.Detail
		if cuenta != nil {
			q, err := cuenta.Quota(ctx)
			if err := secundaria(err); err != nil {
				return widgets.Detail{}, err
			}
			// Un backend viejo no distingue el plan de un almacén externo (nil): no hay
			// porcentaje que publicar.
			if err == nil && q.ExternalStorage != nil && !*q.ExternalStorage {
				if contador, valido := widgets.StoragePercent(q.UsedBytes, q.LimitBytes); valido {
					d.Counters = append(d.Counters, contador)
				}
			}
		}
		if mios.NextCursor == "" {
			d.Counters = append(d.Counters, widgets.Counter{Kind: "episodes", Value: int64(len(mios.Videos))})
		}
		d.Items = itemsDeCast(c, vivos.Videos, mios.Videos, sinRepetir(org.Videos, mios.Videos, vivos.Videos))
		return d, nil
	}
}

func sinRepetir(vs []api.CastVideo, otras ...[]api.CastVideo) []api.CastVideo {
	visto := map[string]bool{}
	for _, l := range otras {
		for _, x := range l {
			visto[x.ID] = true
		}
	}
	var out []api.CastVideo
	for _, x := range vs {
		if !visto[x.ID] {
			out = append(out, x)
		}
	}
	return out
}

// coloresDeEstado son los de un vídeo mío que aún no está listo: ámbar mientras sube o se
// procesa, rojo con error, azul programado. Lo listo va sin color (el de la marca).
var coloresDeEstado = map[string]string{
	api.CastStatusUploading:  "#d97706",
	api.CastStatusProcessing: "#d97706",
	api.CastStatusFailed:     "#dc2626",
	api.CastStatusScheduled:  "#2563eb",
}

// itemsDeCast: primero lo que está en directo (con «LIVE» de marcador: el widget lo dice
// «En directo» en su idioma), después lo mío y después lo publicado en la organización.
// Lo mío no repite mi nombre: si aún no está listo, dice en qué está («Procesando»); lo
// demás lleva el nombre de quien lo subió. La fecha es la útil: cuándo empezó el directo y
// cuándo se publicó un vídeo (o se subió, si no se ha publicado).
func itemsDeCast(c Comunes, vivos, mios, org []api.CastVideo) []widgets.Item {
	items := make([]widgets.Item, 0, widgets.MaxItems)
	anadir := func(lista []api.CastVideo, directo, propios bool) {
		for _, v := range lista {
			if llenos(items) {
				return
			}
			titulo := strings.TrimSpace(v.Title)
			if titulo == "" {
				continue
			}
			it := widgets.Item{
				Title: titulo, Subtitle: v.Owner.Name, Badge: duracion(v.DurationMS),
				StartAt: unix(fechaDeVideo(v)), Route: RutaVideo(v.ID),
			}
			if directo || v.Status == api.CastStatusLive {
				it.Badge, it.Color, it.Unread = "LIVE", "#dc2626", true
				if v.Live != nil && v.Live.StartedAt != nil {
					it.StartAt = unix(*v.Live.StartedAt)
				}
			} else if propios {
				it.Subtitle, it.Color = estadoDeVideo(c, v.Status), coloresDeEstado[v.Status]
			}
			items = append(items, it)
		}
	}
	anadir(vivos, true, false)
	anadir(mios, false, true)
	anadir(org, false, false)
	return widgets.SanitizeItems(items)
}

// fechaDeVideo es cuándo se publicó o, sin publicar, cuándo se subió.
func fechaDeVideo(v api.CastVideo) time.Time {
	if v.PublishedAt != nil && !v.PublishedAt.IsZero() {
		return *v.PublishedAt
	}
	return v.CreatedAt
}

// estadoDeVideo es el estado de un vídeo mío, traducido con el catálogo de Cast
// («Procesando», «Con error»…); listo, nada. Sin traducción, nada: la clave en crudo no.
func estadoDeVideo(c Comunes, estado string) string {
	if estado == "" || estado == api.CastStatusReady {
		return ""
	}
	return c.traducido("status." + estado)
}

func duracion(ms int64) string {
	if ms <= 0 {
		return ""
	}
	seg := ms / 1000
	minutos, resto := seg/60, seg%60
	if minutos >= 60 {
		return strconv.FormatInt(minutos/60, 10) + ":" + dosCifras(minutos%60) + ":" + dosCifras(resto)
	}
	return strconv.FormatInt(minutos, 10) + ":" + dosCifras(resto)
}

func dosCifras(v int64) string {
	if v < 10 {
		return "0" + strconv.FormatInt(v, 10)
	}
	return strconv.FormatInt(v, 10)
}
