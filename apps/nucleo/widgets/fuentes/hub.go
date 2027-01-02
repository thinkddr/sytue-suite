// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// maxRecientes es lo que el Hub pide de la actividad reciente.
const maxRecientes = 8

// ProductosDeHub son los productos cuya señal de cambios mueve el widget de One: Mail y
// Calendar por sus contadores y la agenda, y los que llenan la actividad reciente del Hub
// (`/api/v1/recent`: Bases, ERP, Notes y Drive, donde viven los ficheros de Docus,
// Calcus, Diapos, certiDocs y Photos). Contacts, Rooms y Cast no dan actividad reciente.
// Con la app abierta, One republica con ellos; con la app cerrada, el Hub la despierta
// con los mismos (services/hub/internal/despertar, `deOne`, que una prueba ata a esta
// lista).
var ProductosDeHub = []string{"mail", "calendar", "bases", "drive", "erp", "notes", "docs", "sheets", "slides", "pdf", "photos"}

// Recientes es de donde lee el widget de One la actividad reciente: el Hub (api.Hub) o,
// con repositorios privados abiertos en el dispositivo, el Hub con lo de ellos
// (api.HubConPrivados), que es lo que One monta (DeOne).
type Recientes interface {
	RecentDe(ctx context.Context, origenes []string, limite int) (api.HubBusqueda, error)
}

// DeOne es lo que One monta para su widget (Privados("one", …)): el calendario de su
// agenda, por la API o por su repositorio privado, y la actividad reciente con la de los
// repositorios privados que One ha abierto. Sin esto, con Notes, Bases, el ERP o Drive
// fuera del servidor, su actividad no salía en el widget (ADR 0078, enmienda del
// 2026-12-06).
type DeOne struct {
	Calendario *api.Calendars
	Recientes  Recientes
}

// Hub (One) junta lo de hoy de la suite: el correo sin leer, los eventos de hoy de
// todos los calendarios y la actividad reciente. La agenda es api.Calendars.Hoy, la
// MISMA que lee la tarjeta «Hoy» (seis como mucho, un calendario caído no la tumba), y
// el correo, api.MailInboxUnread. Cada parte falla por su lado, como en la tarjeta;
// solo si fallan las tres se conserva lo publicado.
func Hub(c Comunes, hub Recientes, cal *api.Calendars, correo *api.Mail) widgets.Fuente {
	return func(ctx context.Context) (widgets.Detail, error) {
		var (
			lecturas                sync.WaitGroup
			buzones                 []api.Mailbox
			errCorreo, errRecientes error
			recientes               api.HubBusqueda
		)
		lecturas.Go(func() { buzones, errCorreo = correo.Mailboxes(ctx) })
		lecturas.Go(func() { recientes, errRecientes = hub.RecentDe(ctx, nil, maxRecientes) })
		ahora := c.ahora()
		desde, hasta := api.LimitesDelDia(ahora)
		eventos, errEventos := cal.Hoy(ctx, desde, hasta)
		lecturas.Wait()
		if err := todoFalla(errCorreo, errEventos, errRecientes); err != nil {
			return widgets.Detail{}, err
		}
		var d widgets.Detail
		var agenda, reciente []widgets.Item
		if errCorreo == nil {
			d.Counters = append(d.Counters, widgets.Counter{Kind: "unread", Value: int64(max(api.MailInboxUnread(buzones), 0))})
		}
		if errEventos == nil {
			d.Counters = append(d.Counters, widgets.Counter{Kind: "events", Value: int64(len(eventos))})
			agenda = agendaDeHoy(eventos, ahora)
		}
		if errRecientes == nil {
			reciente = actividadReciente(c, recientes.Hits)
		}
		d.Items = widgets.SanitizeItems(append(agenda, reciente...))
		return d, nil
	}
}

// agendaDeHoy: la agenda ya viene ordenada y cortada (api.RecortarHoy); los ya
// terminados siguen, sin marcar, como en la tarjeta (api.EventoDeHoy.HaTerminado), y el
// widget los apaga cuando terminan. Cada fila abre su día en Calendar, desde One
// (RutaAgenda), como la de la tarjeta «Hoy». La hora NO va en la insignia: la pinta el
// widget desde StartAt en el formato del teléfono (12 o 24 h), y «Todo el día» en su
// idioma con AllDay (antes, «15:04» y «HOY» fijos). Debajo, el lugar, como la tarjeta.
func agendaDeHoy(eventos []api.EventoDeHoy, ahora time.Time) []widgets.Item {
	out := make([]widgets.Item, 0, len(eventos))
	for _, e := range eventos {
		titulo := strings.TrimSpace(e.Resumen)
		if titulo == "" {
			continue
		}
		dia := e.Inicio.In(ahora.Location())
		if e.TodoElDia {
			// Flotante: su fecha es la del día, sin pasarla a la zona (hub.RutaDelEvento).
			dia = e.Inicio
		}
		out = append(out, widgets.Item{
			Title: titulo, Subtitle: strings.TrimSpace(e.Lugar),
			StartAt: unix(e.Inicio), EndAt: unix(e.Fin), AllDay: e.TodoElDia,
			Unread: !e.HaTerminado(ahora), Route: RutaAgenda(dia, e.TodoElDia),
		})
	}
	return out
}

// appsDeActividad es el nombre corto de cada origen de la actividad reciente, el de las
// teselas del lanzador y la columna de origen de One (hub.Producto.NombreCorto); el color
// sale del token `--sytue-product-<origen>`. Un origen que no está aquí va con su clave.
var appsDeActividad = map[string]string{
	"mail": "Mail", "calendar": "Calendar", "drive": "Drive", "notes": "Notepads",
	"docs": "Docus", "sheets": "Calcus", "slides": "Diapos", "pdf": "CertiPDF",
	"photos": "Photos", "bases": "Dashboards", "erp": "ERP", "contacts": "Contacts",
	"rooms": "Rooms", "cast": "Cast",
}

// NombreApp es el nombre corto de la app de `producto`, el de la actividad de One; sin
// uno, la clave.
func NombreApp(producto string) string { return cmp.Or(appsDeActividad[producto], producto) }

// actividadReciente: cada fila dice de qué app es (su nombre en la insignia y su color,
// para que el widget le ponga su icono) y, debajo, el tamaño del fichero o el fragmento,
// como la actividad de One (ui.DetalleHit); antes iba el tipo en crudo («file»).
func actividadReciente(c Comunes, hits []api.HubHit) []widgets.Item {
	out := make([]widgets.Item, 0, min(len(hits), widgets.MaxItems))
	for _, h := range hits {
		titulo := strings.TrimSpace(h.Title)
		if titulo == "" {
			continue
		}
		var cuando int64
		if h.Timestamp != nil {
			cuando = unix(*h.Timestamp)
		}
		detalle := strings.TrimSpace(h.Snippet)
		if h.SizeBytes != nil {
			detalle = i18n.FormatBytes(c.idioma(), float64(*h.SizeBytes))
		}
		out = append(out, widgets.Item{
			Title: titulo, Subtitle: detalle, Badge: NombreApp(h.Source), Color: colorDeApp(h.Source), StartAt: cuando,
			Route: RutaActividad(),
		})
		if llenos(out) {
			break
		}
	}
	return out
}

// colorDeApp es el color de marca de un origen conocido, en «#rrggbb»; nada si no lo es.
func colorDeApp(origen string) string {
	if _, ok := appsDeActividad[origen]; !ok {
		return ""
	}
	col := tokens.Crudo("product-"+origen, tokens.Light)
	return fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
}
