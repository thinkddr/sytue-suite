// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// Las ESCALAS DE TIEMPO (timelines) de una hoja, en un .xlsx: hacia fuera y hacia dentro.
//
// Referencias (implementación original, sin tomar código de nadie):
//   - [MS-XLSX] «Extensions to SpreadsheetML»: CT_Timelines y CT_Timeline (`name`, `cache`,
//     `level`: 0 años, 1 trimestres, 2 meses, 3 días), CT_TimelineCacheDefinition (`name`,
//     `sourceName`, `pivotTables`, `state` con su `selection` y sus `bounds`), CT_TimelineRefs
//     en el extLst de la hoja ({7E03D99C-DC04-49d9-9315-930204A7B6E9}), CT_TimelineCacheRefs en
//     el del libro ({D0CA8CA8-9F24-4464-BF8E-62219DCF47F9}) y CT_PivotFilter@useWholeDay
//     ({0605FD5F-26C8-4aeb-8148-2DB25E43C511}).
//   - ECMA-376 Parte 1 §18.10.1.33 (`filter` de tipo `dateBetween` en la tabla dinámica) y
//     §18.10.1.90 (`sharedItems` con sus elementos `d`).
//
// En Excel una escala de tiempo solo segmenta una TABLA DINÁMICA, y por un campo de fechas: el
// tramo elegido es un filtro `dateBetween` de la dinámica. Las de un autofiltro viajan solo en
// la extensión de Sytue (`sy:slicers`), con su condición «entre» en el autofiltro.
//
// ponytail: escrito contra la especificación; falta abrirlo en Excel, como los segmentadores.

const (
	nsTsle         = "http://schemas.microsoft.com/office/drawing/2012/timeslicer"
	relEscala      = "http://schemas.microsoft.com/office/2011/relationships/timeline"
	relEscalaCache = "http://schemas.microsoft.com/office/2011/relationships/timelineCache"
	ctEscala       = "application/vnd.ms-excel.timeline+xml"
	ctEscalaCache  = "application/vnd.ms-excel.timelineCache+xml"

	uriEscalasHoja  = "{7E03D99C-DC04-49d9-9315-930204A7B6E9}"
	uriEscalasLibro = "{D0CA8CA8-9F24-4464-BF8E-62219DCF47F9}"
	uriFiltroX15    = "{0605FD5F-26C8-4aeb-8148-2DB25E43C511}"

	// La tarjeta de una escala nueva en Excel: 9,26 × 3,81 cm a 96 ppp (en px).
	anchoEscalaPx = 350.0
	altoEscalaPx  = 144.0
)

// nivelesEscala son las unidades de tiempo en el orden de `level`.
var nivelesEscala = []string{"years", "quarters", "months", "days"}

// pivotDateFilter es `PivotDateFilter`: los días enteros de un tramo, los dos incluidos.
type pivotDateFilter struct {
	Field int `json:"field"`
	From  int `json:"from"`
	To    int `json:"to"`
}

// esSerial dice si un número vale como fecha.
func esSerial(n float64) bool { return n >= 1 && n < 2_958_466 }

// tiene dice si el valor es una fecha de dentro del tramo.
func (t pivotDateFilter) tiene(it pivotItem) bool {
	return it.isNum && it.num >= float64(t.From) && math.Floor(it.num) <= float64(t.To)
}

// enFecha dice si la celda enseña una fecha.
func (sd sheetData) enFecha(ref string) bool {
	f, ok := sd.Formats[ref]
	return ok && f.ensenaFecha()
}

// limitesDeFechas son la primera y la última fecha de una columna; false si lleva algo que no
// sea una fecha (o si no lleva ninguna): Excel no la trataría como un campo de fechas.
func limitesDeFechas(col []pivotItem) (desde, hasta float64, ok bool) {
	for _, it := range col {
		if !it.isNum && it.text == "" {
			continue
		}
		if !it.fecha || !esSerial(it.num) {
			return 0, 0, false
		}
		if !ok {
			desde, hasta, ok = it.num, it.num, true
		}
		desde, hasta = min(desde, it.num), max(hasta, it.num)
	}
	return desde, hasta, ok
}

// fechaXlsx es un número de serie como `xsd:dateTime`.
func fechaXlsx(n float64) string {
	t, _ := fechaDeSerial(n)
	return t.Add(time.Duration(math.Round((n-math.Floor(n))*86400)) * time.Second).Format("2006-01-02T15:04:05")
}

// serialDeXlsx es lo contrario.
func serialDeXlsx(s string) (float64, bool) {
	t, err := time.Parse("2006-01-02T15:04:05", strings.TrimSuffix(s, "Z"))
	if err != nil {
		return 0, false
	}
	n := serialDeFecha(t.Year(), int(t.Month()), t.Day())
	return n + float64(t.Hour()*3600+t.Minute()*60+t.Second())/86400, n > 0
}

// conTramos es la dinámica con sus tramos de fechas como Excel los sabe decir: los de un campo
// de fechas se quedan (un filtro `dateBetween`); los de una columna con otras cosas, que Excel no
// filtra por fechas, pasan a ser los elementos ocultos de su campo.
func (p pivotSpec) conTramos(cols [][]pivotItem) pivotSpec {
	p = p.conFechas(cols)
	var tramos []pivotDateFilter
	for _, t := range p.DateFilters {
		if _, _, ok := limitesDeFechas(cols[t.Field]); ok {
			tramos = append(tramos, t)
			continue
		}
		fuera := clavesFuera(cols[t.Field], t.tiene)
		enTabla := false
		for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols, &p.Filters, &p.HiddenFilters} {
			*l = slices.Clone(*l)
			for i := range *l {
				if f := &(*l)[i]; f.Field == t.Field {
					f.Hidden, enTabla = slices.Concat(f.Hidden, fuera), true
				}
			}
		}
		if !enTabla && len(fuera) > 0 {
			p.HiddenFilters = append(p.HiddenFilters, pivotFieldSpec{Field: t.Field, Hidden: fuera})
		}
	}
	p.DateFilters = tramos
	return p
}

// clavesFuera son las de los elementos de una columna que no pasan un filtro.
func clavesFuera(col []pivotItem, pasa func(pivotItem) bool) (fuera []string) {
	items, claves := distinctItems(col)
	for i, it := range items {
		if !pasa(it) {
			fuera = append(fuera, claves[i])
		}
	}
	return fuera
}

// conFechas es lo mismo con los filtros por fecha de los campos: se queda el de una columna de
// fechas que no lleva otro filtro de los que Excel cuenta como «de etiqueta»; los demás, como sus
// elementos ocultos.
func (p pivotSpec) conFechas(cols [][]pivotItem) pivotSpec {
	vistos := map[int]bool{}
	for _, t := range p.DateFilters {
		vistos[t.Field] = true
	}
	for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols} {
		*l = slices.Clone(*l)
		for i := range *l {
			f := &(*l)[i]
			if f.When == nil {
				continue
			}
			_, _, fechas := limitesDeFechas(cols[f.Field])
			if fechas && f.Text == nil && !vistos[f.Field] {
				vistos[f.Field] = true
				continue
			}
			w := *f.When
			f.When = nil
			f.Hidden = slices.Concat(f.Hidden, clavesFuera(cols[f.Field], func(it pivotItem) bool {
				if !it.isNum {
					return w.Pasa(it.text, aspecto.SerialDeHoy())
				}
				return w.Pasa(it.num, aspecto.SerialDeHoy())
			}))
		}
	}
	return p
}

// filtrosDeFechasXlsx son los `<filter>` de los tramos de fechas de una dinámica.
func filtrosDeFechasXlsx(p pivotSpec, names []string) []string {
	out := make([]string, 0, len(p.DateFilters))
	for i, t := range p.DateFilters {
		out = append(out, `<filter fld="`+strconv.Itoa(t.Field)+`" type="dateBetween" evalOrder="-1" id="`+strconv.Itoa(i+1)+
			`" name="`+xmlEscape(names[t.Field])+`"><autoFilter ref="A1"><filterColumn colId="0"><customFilters and="1">`+
			clienteXlsx("greaterThanOrEqual", strconv.Itoa(t.From))+clienteXlsx("lessThanOrEqual", strconv.Itoa(t.To))+
			`</customFilters></filterColumn></autoFilter><extLst><ext uri="`+uriFiltroX15+`" xmlns:x15="`+nsX15+
			`"><x15:pivotFilter useWholeDay="1"/></ext></extLst></filter>`)
	}
	return out
}

// filtroOds son los tramos de fechas de una dinámica como el filtro de su origen, que es como
// Calc los sabe decir.
func (p pivotSpec) filtroOds() string {
	cond := func(campo, valor int, op string) string {
		return `<table:filter-condition table:field-number="` + strconv.Itoa(campo) + `" table:value="` + strconv.Itoa(valor) +
			`" table:operator="` + xmlEscape(op) + `" table:data-type="number"/>`
	}
	var b strings.Builder
	for _, t := range p.DateFilters {
		b.WriteString(cond(t.Field, t.From, ">=") + cond(t.Field, t.To+1, "<")) // el último día entra entero
	}
	b.WriteString(p.fechasOds(cond))
	if b.Len() == 0 {
		return ""
	}
	return `<table:filter><table:filter-and>` + b.String() + `</table:filter-and></table:filter>`
}

// escalaXlsx es una escala de tiempo que sale a Excel, con lo que citan sus partes.
type escalaXlsx struct {
	nombre, cache, fuente string // la tarjeta, su caché `NativeTimeline_*` y el campo
	x, y                  float64
	nivel                 int
	dinamica              string
	tabID, pivotCacheID   int
	desde, hasta          float64 // las fechas que hay
	tramo                 *pivotDateFilter
}

// planEscalas decide qué escalas de cada hoja salen a Excel: las de un campo de fechas de una
// dinámica que se exporta. Marca en `pivotes` qué campos van como fechas y qué cachés se citan.
func planEscalas(m *sheetModel, pivotes []pivotePlaneado) [][]escalaXlsx {
	out := make([][]escalaXlsx, len(m.Sheets))
	nombres, caches := map[string]bool{}, map[string]bool{}
	for i, sd := range m.Sheets {
		for _, sl := range sd.Slicers {
			nivel := slices.Index(nivelesEscala, sl.Dates)
			k := slices.IndexFunc(pivotes, func(pv pivotePlaneado) bool { return pv.hoja == i && pv.p.Name == sl.Pivot })
			if nivel < 0 || sl.Pivot == "" || k < 0 || sl.Col < 0 || sl.Col >= len(pivotes[k].names) || len(out[i]) >= maxSegmentadores {
				continue
			}
			pv := &pivotes[k]
			desde, hasta, ok := limitesDeFechas(pv.cols[sl.Col])
			if !ok {
				continue
			}
			pv.fechas[sl.Col], pv.citada = true, true
			e := escalaXlsx{
				fuente: pv.names[sl.Col], nivel: nivel, dinamica: pv.p.Name, tabID: i + 1, pivotCacheID: pv.cacheID,
				desde: desde, hasta: hasta,
			}
			e.nombre = unico(e.fuente, nombres, " ")
			e.cache = unico("NativeTimeline_"+nombreDefinible(e.fuente), caches, "")
			if t := slices.IndexFunc(pv.p.DateFilters, func(t pivotDateFilter) bool { return t.Field == sl.Col }); t >= 0 {
				e.tramo = &pv.p.DateFilters[t]
			}
			if r1, _, _, c2, ok := parseA1Range(strings.ToUpper(pv.p.Range)); ok {
				e.x, e.y = geometriaDe(sd).px(c2+1, r1-1, 0, 0)
			}
			if sl.X != nil && sl.Y != nil {
				e.x, e.y = max(*sl.X, 0), max(*sl.Y, 0)
			}
			out[i] = append(out[i], e)
		}
	}
	return out
}

// listaEscalasXlsx añade a la hoja la parte de sus escalas y su relación; devuelve su `<ext>`.
func listaEscalasXlsx(escalas []escalaXlsx, cuenta *contadorObjetos, p *partesObjetos, rid func(tipo, destino string) string) string {
	if len(escalas) == 0 {
		return ""
	}
	cuenta.escalas++
	n := strconv.Itoa(cuenta.escalas)
	var b strings.Builder
	b.WriteString(xmlHeader + `<timelines xmlns="` + nsX15 + `" xmlns:mc="` + nsMC + `" mc:Ignorable="x" xmlns:x="` + nsMainX + `">`)
	for _, e := range escalas {
		desde := e.desde
		if e.tramo != nil {
			desde = float64(e.tramo.From)
		}
		nivel := strconv.Itoa(e.nivel)
		b.WriteString(`<timeline name="` + xmlEscape(e.nombre) + `" cache="` + xmlEscape(e.cache) + `" caption="` + xmlEscape(e.fuente) +
			`" level="` + nivel + `" selectionLevel="` + nivel + `" scrollPosition="` + fechaXlsx(math.Floor(desde)) + `"/>`)
	}
	b.WriteString(`</timelines>`)
	ruta := "xl/timelines/timeline" + n + ".xml"
	p.partes[ruta] = b.String()
	p.overrides = append(p.overrides, `<Override PartName="/`+ruta+`" ContentType="`+ctEscala+`"/>`)
	return `<ext uri="` + uriEscalasHoja + `" xmlns:x15="` + nsX15 + `"><x15:timelineRefs><x15:timelineRef r:id="` +
		rid(relEscala, "../timelines/timeline"+n+".xml") + `"/></x15:timelineRefs></ext>`
}

// anclasEscalasXlsx son las tarjetas de las escalas en el dibujo de la hoja.
func anclasEscalasXlsx(escalas []escalaXlsx, primerID int, rejilla *geometriaHoja) string {
	var b strings.Builder
	for i, e := range escalas {
		b.WriteString(tarjetaXlsx("tsle", nsTsle, nsTsle, "timeslicer", e.nombre, primerID+i,
			rejilla.anclaDeUnaCelda(e.x, e.y, anchoEscalaPx, altoEscalaPx)))
	}
	return b.String()
}

// cachesEscalasXlsx añade al libro las cachés de las escalas. Va después de addXlsxPivots, como
// las de los segmentadores.
func cachesEscalasXlsx(files map[string]string, plan [][]escalaXlsx) {
	var c cachesLibro
	var refs strings.Builder
	for n, e := range slices.Concat(plan...) {
		k := strconv.Itoa(n + 1)
		id := "rIdTc" + k
		c.parte(files, "xl/timelineCaches/timelineCache"+k+".xml", cacheEscalaXlsx(e), ctEscalaCache, id, relEscalaCache, e.cache)
		refs.WriteString(`<x15:timelineCacheRef r:id="` + id + `"/>`)
	}
	if refs.Len() > 0 {
		c.alLibro(files, `<ext uri="`+uriEscalasLibro+`" xmlns:x15="`+nsX15+`"><x15:timelineCacheRefs>`+refs.String()+`</x15:timelineCacheRefs></ext>`)
	}
}

// cacheEscalaXlsx es la parte de la caché de una escala.
func cacheEscalaXlsx(e escalaXlsx) string {
	filtro, seleccion := "unknown", ""
	if e.tramo != nil {
		filtro = "dateBetween"
		seleccion = `<selection startDate="` + fechaXlsx(float64(e.tramo.From)) + `" endDate="` + fechaXlsx(float64(e.tramo.To)) + `"/>`
	}
	// La regla va por años enteros, y llega también hasta donde llegue lo elegido.
	desde, hasta := e.desde, e.hasta
	if e.tramo != nil {
		desde, hasta = min(desde, float64(e.tramo.From)), max(hasta, float64(e.tramo.To))
	}
	primero, _ := fechaDeSerial(desde)
	ultimo, _ := fechaDeSerial(hasta)
	enero := func(ano int) string { return strconv.Itoa(min(ano, 9999)) + "-01-01T00:00:00" }
	return xmlHeader + `<timelineCacheDefinition xmlns="` + nsX15 + `" xmlns:mc="` + nsMC + `" mc:Ignorable="x" xmlns:x="` + nsMainX +
		`" name="` + xmlEscape(e.cache) + `" sourceName="` + xmlEscape(e.fuente) + `"><pivotTables><pivotTable tabId="` + strconv.Itoa(e.tabID) +
		`" name="` + xmlEscape(e.dinamica) + `"/></pivotTables><state minimalRefreshVersion="6" lastRefreshVersion="6" pivotCacheId="` +
		strconv.Itoa(e.pivotCacheID) + `" filterType="` + filtro + `">` + seleccion + `<bounds startDate="` + enero(primero.Year()) +
		`" endDate="` + enero(ultimo.Year()+1) + `"/></state></timelineCacheDefinition>`
}

// ---- hacia dentro ----

// attachXlsxEscalas añade a las hojas las escalas de tiempo de Excel. Va tras los segmentadores, y
// no pisa ninguna que ya traiga la extensión de Sytue. Lo elegido ya viene en la dinámica
// (tramosDeXlsx).
func attachXlsxEscalas(files map[string][]byte, libro string, model *sheetModel, sheetParts []string) {
	var wb struct {
		Caches []struct {
			RID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"extLst>ext>timelineCacheRefs>timelineCacheRef"`
	}
	if xml.Unmarshal(files[libro], &wb) != nil || len(wb.Caches) == 0 {
		return
	}
	wbRels := parseRels(files[relsPath(libro)])
	caches := map[string]cacheSegmentador{} // la misma forma: nombre, campo y dinámicas
	for _, c := range wb.Caches[:min(len(wb.Caches), maxSegmentadores)] {
		var def cacheSegmentador
		raw := parteAcotada(files, destinoRel(libro, wbRels[c.RID]))
		if len(raw) > 0 && xml.Unmarshal(raw, &def) == nil && def.Name != "" {
			caches[def.Name] = def
		}
	}
	pivotes := partesDeDinamicas(files, sheetParts)
	total := 0
	for i, part := range sheetParts[:min(len(sheetParts), len(model.Sheets))] {
		sd := &model.Sheets[i]
		for _, n := range escalasDeHoja(files, part, caches, sd, pivotes) {
			if total < maxSegmentadores && !existeSegmentador(sd.Slicers, n) {
				sd.Slicers = append(sd.Slicers, n)
				total++
			}
		}
	}
}

// escalasDeHoja lee las de la hoja `part` (sus `timelineRefs`).
func escalasDeHoja(files map[string][]byte, part string, caches map[string]cacheSegmentador, sd *sheetData, pivotes map[string]string) []sheetSlicer {
	var ws struct {
		Drawing struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"drawing"`
		Listas []struct {
			RID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"extLst>ext>timelineRefs>timelineRef"`
	}
	raw := files[part]
	if len(raw) == 0 || xml.Unmarshal(raw, &ws) != nil || len(ws.Listas) == 0 {
		return nil
	}
	rels := relsDe(files, part)
	pos := map[string][2]float64{}
	if ws.Drawing.ID != "" {
		_, pos = posicionesDeSegmentadores(files, destinoRel(part, rels[ws.Drawing.ID]), geometriaDe(*sd))
	}
	var out []sheetSlicer
	for _, l := range ws.Listas {
		var lista struct {
			Escalas []struct {
				Name  string `xml:"name,attr"`
				Cache string `xml:"cache,attr"`
				Level int    `xml:"level,attr"`
			} `xml:"timeline"`
		}
		b := parteAcotada(files, destinoRel(part, rels[l.RID]))
		if len(b) == 0 || xml.Unmarshal(b, &lista) != nil {
			continue
		}
		for _, e := range lista.Escalas {
			c := caches[e.Cache]
			c.Tabla = nil // una escala solo segmenta dinámicas
			seg, ok := segmentadorDeCache(files, c, sd, nil, pivotes)
			if !ok || len(out) >= maxSegmentadores {
				continue
			}
			seg.ID, seg.Dates = idNuevo(), nivelesEscala[min(max(e.Level, 0), len(nivelesEscala)-1)]
			if p, ok := pos[e.Name]; ok {
				seg.X, seg.Y = &p[0], &p[1]
			}
			out = append(out, seg)
		}
	}
	return out
}

// filtroDinamicaXML es un `<filter>` de una dinámica.
type filtroDinamicaXML struct {
	Fld    int    `xml:"fld,attr"`
	Type   string `xml:"type,attr"`
	Medida int    `xml:"iMeasureFld,attr"`
	Texto  string `xml:"stringValue1,attr"`
	Custom []struct {
		Operator string `xml:"operator,attr"`
		Val      string `xml:"val,attr"`
	} `xml:"autoFilter>filterColumn>customFilters>customFilter"`
	Top *struct {
		Top string  `xml:"top,attr"`
		Val float64 `xml:"val,attr"`
	} `xml:"autoFilter>filterColumn>top10"`
}

// tramosDeXlsx son los tramos de fechas de una dinámica de Excel: sus filtros «entre» y «es igual
// a» de fechas, los de una escala de tiempo.
//
// Los demás filtros de fechas (antes, después, los que van con el calendario) son del campo
// (`porFecha`), y también estos dos si no los cita ninguna escala (`tramosSinEscala`).
func tramosDeXlsx(filtros []filtroDinamicaXML) []pivotDateFilter {
	var out []pivotDateFilter
	for _, f := range filtros {
		if f.Type != "dateBetween" && f.Type != "dateEqual" || f.Fld < 0 {
			continue
		}
		var v []float64
		for _, c := range f.Custom {
			if n, err := strconv.ParseFloat(c.Val, 64); err == nil && esSerial(n) {
				v = append(v, math.Floor(n))
			}
		}
		if len(v) == 0 || f.Type == "dateBetween" && len(v) != 2 {
			continue
		}
		out = append(out, pivotDateFilter{Field: f.Fld, From: int(slices.Min(v)), To: int(slices.Max(v))})
	}
	return out
}
