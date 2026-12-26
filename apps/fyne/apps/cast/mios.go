// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"cmp"
	"slices"

	"golang.org/x/text/collate"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Ordenar y filtrar «Mis vídeos», sobre lo que ya se ha cargado (el servicio los da por
// fecha y a páginas). Es la pareja de lib/mios.ts, con los mismos casos
// (testdata/mios.json).

// Los órdenes, con los nombres de la web; "" es el de siempre.
const (
	ordenRecientes = "recientes"
	ordenAntiguos  = "antiguos"
	ordenTitulo    = "titulo"
	ordenVistas    = "vistas"
	ordenDuracion  = "duracion"
)

// FiltroMios es lo elegido encima de la lista; vacío, todo y lo reciente primero.
type FiltroMios struct {
	Orden, Estado, Visibilidad string
}

// Activo dice si cambia algo de lo que se vería sin él.
func (f FiltroMios) Activo() bool {
	return f.Estado != "" || f.Visibilidad != "" || (f.Orden != "" && f.Orden != ordenRecientes)
}

// OrdenarVideos es una copia de la lista, filtrada y en ese orden.
func OrdenarVideos(lista []api.CastVideo, f FiltroMios, l i18n.Locale) []api.CastVideo {
	out := slices.DeleteFunc(slices.Clone(lista), func(v api.CastVideo) bool {
		return (f.Estado != "" && v.Status != f.Estado) || (f.Visibilidad != "" && v.Visibility != f.Visibilidad)
	})
	cotejo := collate.New(l.Tag(), collate.Loose, collate.Numeric)
	slices.SortStableFunc(out, func(x, y api.CastVideo) int {
		switch f.Orden {
		case ordenAntiguos:
			return x.Fecha().Compare(y.Fecha())
		case ordenTitulo:
			return cotejo.CompareString(x.Title, y.Title)
		case ordenVistas:
			return cmp.Compare(y.Views, x.Views)
		case ordenDuracion:
			return cmp.Compare(y.DurationMS, x.DurationMS)
		default:
			return y.Fecha().Compare(x.Fecha())
		}
	})
	return out
}
