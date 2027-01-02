// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Las secciones de Diapos son una marca en la diapositiva que las empieza. En PowerPoint van en
// una extensión de presentation.xml con la lista de diapositivas de cada una; ODF no tiene, y en
// el .odp son un atributo propio de la página.

const topeNombreSeccion = 200

// primerIDDiapo es el p:sldId de la primera diapositiva que se exporta; las demás lo siguen.
const primerIDDiapo = 256

// seccionesPptx es el `p:extLst` de la presentación; "" sin secciones. PowerPoint quiere todas
// las diapositivas repartidas: las de antes de la primera marca van en una sin nombre propio.
func seccionesPptx(slides []slideT) string {
	var b strings.Builder
	n := 0
	for i, sl := range slides {
		if sl.Section != "" {
			n++
		}
		if sl.Section == "" && i > 0 {
			b.WriteString(sldIDSeccion(i))
			continue
		}
		if i > 0 {
			b.WriteString(`</p14:sldIdLst></p14:section>`)
		}
		nombre := sl.Section
		if nombre == "" {
			nombre = "—"
		}
		fmt.Fprintf(&b, `<p14:section name="%s" id="{%08X-0000-4000-8000-%012X}"><p14:sldIdLst>`, xmlEscape(nombre), i+1, i+1)
		b.WriteString(sldIDSeccion(i))
	}
	if n == 0 {
		return ""
	}
	return `<p:extLst><p:ext uri="{521415D9-36F7-43E2-AB2F-B90AF26B5E84}">` +
		`<p14:sectionLst xmlns:p14="http://schemas.microsoft.com/office/powerpoint/2010/main">` +
		b.String() + `</p14:sldIdLst></p14:section></p14:sectionLst></p:ext></p:extLst>`
}

func sldIDSeccion(i int) string { return `<p14:sldId id="` + strconv.Itoa(primerIDDiapo+i) + `"/>` }

// seccionPptx es una sección leída de presentation.xml.
type seccionPptx struct {
	Nombre string `xml:"name,attr"`
	Diapos []struct {
		ID string `xml:"id,attr"`
	} `xml:"sldIdLst>sldId"`
}

// lectorSecciones reparte las marcas según se van leyendo las diapositivas: una sección cuya
// primera diapositiva no se puede leer empieza en la siguiente, y una vacía no entra.
type lectorSecciones struct {
	de     map[string]int // p:sldId → sección, desde 1
	todas  []seccionPptx
	actual int
}

func leerSecciones(todas []seccionPptx) *lectorSecciones {
	l := &lectorSecciones{de: map[string]int{}, todas: todas}
	for i, s := range todas {
		for _, d := range s.Diapos {
			l.de[d.ID] = i + 1
		}
	}
	return l
}

func (l *lectorSecciones) marca(id string) string {
	n := l.de[id]
	if n == 0 || n == l.actual {
		return ""
	}
	l.actual = n
	return nombreDeSeccion(l.todas[n-1].Nombre)
}

func nombreDeSeccion(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "—"
	}
	if r := []rune(s); len(r) > topeNombreSeccion {
		s = string(r[:topeNombreSeccion])
	}
	return s
}

// idDeDiapo separa los dos `id` de un p:sldId: el suyo y el de su relación (r:id).
func idDeDiapo(attrs []xml.Attr) (id, rid string) {
	for _, a := range attrs {
		switch {
		case a.Name.Local != "id":
		case a.Name.Space == "":
			id = a.Value
		default:
			rid = a.Value
		}
	}
	return id, rid
}
