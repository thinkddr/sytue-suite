// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// Las presentaciones personalizadas de Diapos: listas con nombre de diapositivas de la misma
// presentación, en el orden que se quiera y repetidas si hace falta. En PowerPoint son el
// `p:custShowLst` de presentation.xml (ECMA-376 §19.2.1.7) y en ODF los `presentation:show` de
// `presentation:settings` (ODF 1.3 §10.9.3.4).

type slidePase struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Slides []string `json:"slides"`
}

const (
	topePases      = 100
	topeDiaposPase = 2000
	topeNombrePase = topeNombreSeccion
	// paginaODP es como empieza el nombre de cada página del .odp; sigue su número.
	paginaODP = "Diapositiva "
)

// indicesDePase son los índices de las diapositivas de un pase, sin las que ya no están.
func (m *slidesModel) indicesDePase(p slidePase) []int {
	de := make(map[string]int, len(m.Slides))
	for i, sl := range m.Slides {
		de[sl.ID] = i
	}
	var out []int
	for _, id := range p.Slides {
		if i, ok := de[id]; ok {
			out = append(out, i)
		}
	}
	return out
}

// pasesPptx es el `p:custShowLst`; "" sin pases. `rids` son las relaciones de las diapositivas.
func (m *slidesModel) pasesPptx(rids []string) string {
	var b strings.Builder
	for i, p := range m.Shows {
		var ds strings.Builder
		for _, k := range m.indicesDePase(p) {
			ds.WriteString(`<p:sld r:id="` + rids[k] + `"/>`)
		}
		if ds.Len() > 0 && strings.TrimSpace(p.Name) != "" {
			b.WriteString(`<p:custShow name="` + xmlEscape(p.Name) + `" id="` + strconv.Itoa(i) + `"><p:sldLst>` + ds.String() + `</p:sldLst></p:custShow>`)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<p:custShowLst>` + b.String() + `</p:custShowLst>`
}

// pasePptx es un `p:custShow` leído.
type pasePptx struct {
	Nombre string `xml:"name,attr"`
	Diapos []struct {
		Attrs []xml.Attr `xml:",any,attr"`
	} `xml:"sldLst>sld"`
}

// ponerPase añade un pase al modelo si le queda algo que enseñar.
func (m *slidesModel) ponerPase(nombre string, ids []string) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" || len(ids) == 0 || len(m.Shows) >= topePases {
		return
	}
	if r := []rune(nombre); len(r) > topeNombrePase {
		nombre = string(r[:topeNombrePase])
	}
	m.Shows = append(m.Shows, slidePase{ID: "p" + strconv.Itoa(len(m.Shows)+1), Name: nombre, Slides: ids[:min(len(ids), topeDiaposPase)]})
}

// leerPasesPptx pone los pases de presentation.xml; `idDe` dice qué diapositiva es cada relación.
func (m *slidesModel) leerPasesPptx(pases []pasePptx, idDe map[string]string) {
	for _, p := range pases {
		var ids []string
		for _, d := range p.Diapos {
			if _, rid := idDeDiapo(d.Attrs); idDe[rid] != "" {
				ids = append(ids, idDe[rid])
			}
		}
		m.ponerPase(p.Nombre, ids)
	}
}

// pasesODP es el `presentation:settings`; "" sin pases.
func (m *slidesModel) pasesODP() string {
	var b strings.Builder
	for _, p := range m.Shows {
		var ds []string
		for _, k := range m.indicesDePase(p) {
			ds = append(ds, paginaODP+strconv.Itoa(k+1))
		}
		if len(ds) > 0 && strings.TrimSpace(p.Name) != "" {
			b.WriteString(`<presentation:show presentation:name="` + xmlEscape(p.Name) + `" presentation:pages="` + xmlEscape(strings.Join(ds, ",")) + `"/>`)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<presentation:settings>` + b.String() + `</presentation:settings>`
}

// leerPaseODP lee un `presentation:show`; `idDe` dice qué diapositiva es cada nombre de página.
// La lista va separada por comas, y un nombre de página puede llevar alguna: se prueba con el
// trozo más largo que sea una página.
func (m *slidesModel) leerPaseODP(se xml.StartElement, idDe map[string]string) {
	trozos := strings.Split(attrLocal(se, "pages"), ",")
	var ids []string
	for i := 0; i < len(trozos) && len(ids) < topeDiaposPase; {
		fin := i + 1
		for j := min(len(trozos), i+8); j > i; j-- {
			if id := idDe[strings.TrimSpace(strings.Join(trozos[i:j], ","))]; id != "" {
				ids, fin = append(ids, id), j
				break
			}
		}
		i = fin
	}
	m.ponerPase(attrLocal(se, "name"), ids)
}
