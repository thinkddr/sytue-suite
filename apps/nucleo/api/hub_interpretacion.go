// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// En la web: apps/frontend/packages/shell/src/interpretacion.ts

package api

import (
	"strings"
	"time"
	"unicode/utf8"
)

// HubInterpretado es lo que la IA entendió de una frase (`domain.Interpreted`): el término
// que quedó y los filtros que sacó de ella.
type HubInterpretado struct {
	Text    string     `json:"text"`
	Sources []string   `json:"sources"`
	Kinds   []string   `json:"kinds"`
	From    *time.Time `json:"from"`
	To      *time.Time `json:"to"`
}

// Acota dice si dedujo algún filtro. Sin ninguno no hay nada que contar: el término ya
// está a la vista.
func (i *HubInterpretado) Acota() bool {
	return i != nil && (len(i.Sources) > 0 || len(i.Kinds) > 0 || i.From != nil || i.To != nil)
}

// Filtro es lo entendido dicho a mano: con él y con Text, la página siguiente es de la
// misma búsqueda y no gasta otra llamada al modelo, que podría entender otra cosa.
func (i *HubInterpretado) Filtro() HubFiltro {
	f := HubFiltro{Origenes: i.Sources, Tipos: i.Kinds}
	if i.From != nil {
		f.Desde = *i.From
	}
	if i.To != nil {
		f.Hasta = *i.To
	}
	return f
}

// Los límites de MereceInterpretarse: los del servicio (interpretar.go), que es la
// frontera de verdad; aquí ahorran el viaje.
const (
	minPalabrasInterpretar = 3
	maxConsultaInterpretar = 500
)

// MereceInterpretarse dice si una consulta da para preguntarle al modelo: una palabra
// suelta ya ES lo que hay que buscar, y cada pregunta cuesta dinero.
func MereceInterpretarse(q string) bool {
	return len(strings.Fields(q)) >= minPalabrasInterpretar && utf8.RuneCountInString(q) <= maxConsultaInterpretar
}

// BuscarEntendiendo es el `buscarConInterpretacion` de la web: busca y, SOLO si lo de
// siempre no encuentra nada, pide al Hub que entienda la frase y busca otra vez. Mientras
// buscar funciona no se gasta ni una llamada. `buscar` hace una petición con ese filtro;
// `alEntender` (nil vale) avisa de la segunda vuelta, que tarda más.
//
// Lo entendido va en `Interpretado`, y hay que ENSEÑARLO: una búsqueda acotada a unas
// fechas que nadie ha visto parece que ha perdido cosas.
func BuscarEntendiendo(texto string, f HubFiltro, buscar func(HubFiltro) (HubBusqueda, error), alEntender func()) (HubBusqueda, error) {
	res, err := buscar(f)
	if err != nil || len(res.Hits) > 0 || !MereceInterpretarse(texto) {
		return res, err
	}
	if alEntender != nil {
		alEntender()
	}
	f.IA = true
	// Un fallo aquí no estropea nada: la búsqueda de siempre ya había contestado.
	if conIA, err := buscar(f); err == nil && len(conIA.Hits) > 0 {
		return conIA, nil
	}
	return res, nil
}
