// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// # Sin cuenta (ADR 0116)
//
// Una app sin cuenta enseña en su widget lo de este equipo: la misma Fuente de siempre sobre
// la fachada que su app acaba de montar encima de su almacén local, y sin lo que solo tiene
// el servicio (la cuota, las peticiones de firma). No construye ningún cliente de Sytue. Solo
// se puede releer con la app abierta, y así lo dice (SoloConLaApp).

// DeEquipo es la Fuente de `producto` sobre `datos`, lo que su app abre sin cuenta. `correo`
// es el de la persona si lo ha puesto en Ajustes: Calendar no cuenta las invitaciones que
// rechazó. false si `datos` no es de ese producto. One no lee de una fachada: HoyDeEquipo.
func DeEquipo(producto string, c Comunes, datos any, correo string) (widgets.Fuente, bool) {
	var f widgets.Fuente
	switch d := datos.(type) {
	case *api.Bases:
		f = siEs(producto == "bases", func() widgets.Fuente { return Bases(c, d) })
	case *api.Calendars:
		f = siEs(producto == "calendar", func() widgets.Fuente {
			return calendarDe(c, d, func(context.Context) (string, error) { return correo, nil })
		})
	case *api.Cast:
		f = siEs(producto == "cast", func() widgets.Fuente { return Cast(c, d, nil) })
	case *api.Contacts:
		f = siEs(producto == "contacts", func() widgets.Fuente { return Contacts(c, d) })
	case *api.Docs:
		switch producto {
		case "docs":
			f = Docs(c, d, api.DocText)
		case "sheets":
			f = Docs(c, d, api.DocSheet)
		}
	case *api.Drive:
		f = siEs(producto == "drive", func() widgets.Fuente { return Drive(c, d, nil) })
	case *api.ERP:
		f = siEs(producto == "erp", func() widgets.Fuente { return ERP(c, d) })
	case *api.Notes:
		f = siEs(producto == "notes", func() widgets.Fuente { return Notes(c, d) })
	case *api.PDF:
		f = siEs(producto == "pdf", func() widgets.Fuente { return CertiPDF(c, d, nil) })
	case *api.Photos:
		// Las fotos de este equipo no tienen original en Drive: se abren por la suya.
		f = siEs(producto == "photos", func() widgets.Fuente {
			return fotosDe(c, d, func(x api.Photo) string { return x.ID })
		})
	case *api.Slides:
		f = siEs(producto == "slides", func() widgets.Fuente { return Docs(c, d.Docs(), api.DocSlides) })
	case Buzones:
		f = siEs(producto == "mail", func() widgets.Fuente { return Mail(c, d) })
	case Salas:
		f = siEs(producto == "rooms", func() widgets.Fuente { return Rooms(c, d) })
	}
	return soloConLaApp(f), f != nil
}

// EjecutorDeEquipo es el de las acciones del widget de `producto` sobre `datos`, o nil si no
// ofrece ninguna. Sin cuenta el ERP también tiene sus tareas en el equipo.
func EjecutorDeEquipo(producto string, datos any) widgets.Ejecutor {
	if e, ok := datos.(*api.ERP); ok && producto == "erp" {
		return CompletarActividad(e)
	}
	return EjecutorPrivado(producto, datos)
}

// Hoy es lo que One enseña sin cuenta: lo que hay en los almacenes de las apps de este equipo.
type Hoy struct {
	// SinLeer es el correo por leer; nil si Mail no se usa aquí: «0 sin leer» diría que sí.
	SinLeer *int64
	// Eventos son los de hoy, y Recientes lo último tocado, con Source el producto que lo abre.
	Eventos   []api.EventoDeHoy
	Recientes []api.HubHit
}

// HoyDeEquipo es la Fuente de One sin cuenta, con la forma de Hub.
func HoyDeEquipo(c Comunes, leer func(ahora time.Time) (Hoy, error)) widgets.Fuente {
	return soloConLaApp(func(context.Context) (widgets.Detail, error) {
		ahora := c.ahora()
		h, err := leer(ahora)
		if err != nil {
			return widgets.Detail{}, err
		}
		var d widgets.Detail
		if h.SinLeer != nil {
			d.Counters = append(d.Counters, widgets.Counter{Kind: "unread", Value: max(*h.SinLeer, 0)})
		}
		eventos, _ := api.RecortarHoy(h.Eventos)
		d.Counters = append(d.Counters, widgets.Counter{Kind: "events", Value: int64(len(eventos))})
		d.Items = widgets.SanitizeItems(append(agendaDeHoy(eventos, ahora), actividadReciente(c, h.Recientes)...))
		return d, nil
	})
}

func soloConLaApp(f widgets.Fuente) widgets.Fuente {
	if f == nil {
		return nil
	}
	return func(ctx context.Context) (widgets.Detail, error) {
		d, err := f(ctx)
		d.SoloConLaApp = err == nil
		return d, err
	}
}
