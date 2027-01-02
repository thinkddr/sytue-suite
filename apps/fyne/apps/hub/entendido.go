// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// En la web: apps/frontend/packages/shell/src/BandaInterpretacion.tsx

package hub

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// FichasDe son los filtros que la IA sacó de la frase, uno por ficha y en el orden en que
// se leen. El término no es una ficha: ya está en el campo.
func FichasDe(t *i18n.Translator, e *api.HubInterpretado) []string {
	if e == nil {
		return nil
	}
	var out []string
	for _, s := range e.Sources {
		nombre := s
		if p, ok := ProductoDe(s); ok {
			nombre = p.NombreCorto()
		}
		out = append(out, t.T("search.ai.source", i18n.Vars{"name": nombre}))
	}
	for _, k := range e.Kinds {
		out = append(out, t.T("search.ai.kind", i18n.Vars{"kind": t.T("search.kind."+k, nil)}))
	}
	switch {
	case e.From != nil && e.To != nil:
		out = append(out, t.T("search.ai.range", i18n.Vars{
			"from": i18n.FormatDayMonth(t.Locale(), e.From.Local()), "to": i18n.FormatDayMonth(t.Locale(), e.To.Local()),
		}))
	case e.From != nil:
		out = append(out, t.T("search.ai.since", i18n.Vars{"from": i18n.FormatDayMonth(t.Locale(), e.From.Local())}))
	case e.To != nil:
		out = append(out, t.T("search.ai.until", i18n.Vars{"to": i18n.FormatDayMonth(t.Locale(), e.To.Local())}))
	}
	return out
}

// bandaEntendido es el «Entendido como»: las fichas y la salida a las palabras exactas.
// Una búsqueda acotada a unas fechas que nadie ha visto parece que ha perdido cosas. Nil
// si no acotó nada.
func (r *buscarRenderer) bandaEntendido(v tema.Variante) bloque {
	b, t := r.b, r.b.T
	fichas := FichasDe(t, b.Entendido)
	if len(fichas) == 0 {
		return nil
	}
	banda := barraDeFiltros{controles: []fyne.CanvasObject{
		iconos.Trazo(iconos.IA, ladoIconoEntendido, "text-muted", v).Objeto(),
		ui.NuevoRotulo(t.T("search.ai.applied", nil), tema.TextoXS, ui.Normal, "text-muted"),
	}}
	for _, f := range fichas {
		banda.controles = append(banda.controles, ui.NuevaInsignia(f, ui.InsigniaNeutra))
	}
	if b.AlLiteral != nil {
		banda.controles = append(banda.controles,
			ui.NuevoBoton(t.T("search.ai.literal", nil), b.AlLiteral).Con(ui.Fantasma, ui.TallaSM))
	}
	return banda
}

// ladoIconoEntendido es el `size={14}` de su icono.
const ladoIconoEntendido float32 = 14
