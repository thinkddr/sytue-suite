// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"path"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Las TABLAS DINÁMICAS de un .xlsx o un .ods, hacia dentro: su definición pasa a la
// hoja (`pivots`) para que se pueda actualizar y editar. Las celdas ya vienen como
// celdas. Si el fichero lo hizo Sytue, la definición entera está en su extensión y
// manda; si no, se reconstruye de las partes normalizadas (export_pivot.go).

// fieldIndex es el índice de un campo por su nombre en el origen (la fila de
// encabezados), o -1.
func fieldIndex(sd sheetData, source, name string) int {
	r1, c1, _, c2, ok := parseA1Range(source)
	if !ok {
		return -1
	}
	for c := c1; c <= c2; c++ {
		if strings.EqualFold(strings.TrimSpace(stripHTML(sd.Cells[A1Ref(r1, c)])), strings.TrimSpace(name)) {
			return c - c1
		}
	}
	return -1
}

// ---- OOXML ----

type xlsxPivotXML struct {
	Name     string `xml:"name,attr"`
	RowGrand string `xml:"rowGrandTotals,attr"`
	ColGrand string `xml:"colGrandTotals,attr"`
	Estilo   struct {
		Nombre   string `xml:"name,attr"`
		Filas    string `xml:"showRowStripes,attr"`
		Columnas string `xml:"showColStripes,attr"`
	} `xml:"pivotTableStyleInfo"`
	Location struct {
		Ref          string `xml:"ref,attr"`
		RowPageCount int    `xml:"rowPageCount,attr"`
	} `xml:"location"`
	PivotFields []struct {
		DefaultSubtotal string `xml:"defaultSubtotal,attr"`
		SortType        string `xml:"sortType,attr"`
		formaCampoXML
		Items []struct {
			X int    `xml:"x,attr"`
			H string `xml:"h,attr"`
			T string `xml:"t,attr"`
			N string `xml:"n,attr"` // el nombre que le dio la persona
		} `xml:"items>item"`
		Orden []ordenPorValorXML `xml:"autoSortScope>pivotArea>references>reference"`
	} `xml:"pivotFields>pivotField"`
	RowFieldsA []struct {
		X int `xml:"x,attr"`
	} `xml:"rowFields>field"`
	ColFieldsA []struct {
		X int `xml:"x,attr"`
	} `xml:"colFields>field"`
	PageFields []struct {
		Fld int `xml:"fld,attr"`
	} `xml:"pageFields>pageField"`
	DataFields []datoXML           `xml:"dataFields>dataField"`
	Filters    []filtroDinamicaXML `xml:"filters>filter"`
	Ext        []struct {
		URI   string `xml:"uri,attr"`
		Inner []byte `xml:",innerxml"`
	} `xml:"extLst>ext"`
}

type xlsxCacheXML struct {
	Source struct {
		Ref   string `xml:"ref,attr"`
		Sheet string `xml:"sheet,attr"`
	} `xml:"cacheSource>worksheetSource"`
	Fields []struct {
		Name     string `xml:"name,attr"`
		Database string `xml:"databaseField,attr"` // "0" = no es del origen: otra agrupación o un cálculo
		Formula  string `xml:"formula,attr"`
		Shared   struct {
			Items []elementoCacheXML `xml:",any"`
		} `xml:"sharedItems"`
		Group struct {
			Base  *int           `xml:"base,attr"`
			Range *rangoGrupoXML `xml:"rangePr"`
			// Discretos es, en una agrupación hecha a mano, a qué elemento va cada uno del campo base.
			Discretos []struct {
				V int `xml:"v,attr"`
			} `xml:"discretePr>x"`
			Lista struct {
				Items []elementoCacheXML `xml:",any"`
			} `xml:"groupItems"`
		} `xml:"fieldGroup"`
	} `xml:"cacheFields>cacheField"`
	Calculados []elementoCalculadoXML `xml:"calculatedItems>calculatedItem"`
}

// elementoCacheXML es un elemento de un campo: su tipo es el nombre de la etiqueta.
type elementoCacheXML struct {
	XMLName xml.Name
	V       string `xml:"v,attr"`
	F       string `xml:"f,attr"` // "1" = es un elemento calculado
}

// attachXlsxPivots lee las tablas dinámicas de cada hoja del paquete. `sheetParts`
// es la parte de cada hoja del modelo, en su orden.
func attachXlsxPivots(files map[string][]byte, model *sheetModel, sheetParts []string) {
	for i, part := range sheetParts {
		dir, base := path.Split(part)
		rels := parseRelsTyped(files[dir+"_rels/"+base+".rels"])
		for _, r := range rels {
			if !strings.HasSuffix(r.Type, "/pivotTable") {
				continue
			}
			tab := path.Clean(dir + r.Target)
			if p, ok := xlsxPivotFrom(files, tab, model, i); ok {
				model.Sheets[i].Pivots = append(model.Sheets[i].Pivots, p)
			}
		}
	}
}

type relTyped struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

func parseRelsTyped(data []byte) []relTyped {
	var rels struct {
		Rel []relTyped `xml:"Relationship"`
	}
	_ = xml.Unmarshal(data, &rels)
	return rels.Rel
}

// xlsxPivotFrom lee una pivotTableDefinition (y su caché) como tabla de la hoja i.
func xlsxPivotFrom(files map[string][]byte, part string, model *sheetModel, i int) (pivotSpec, bool) {
	var t xlsxPivotXML
	if xml.Unmarshal(files[part], &t) != nil {
		return pivotSpec{}, false
	}
	if p, ok := xlsxPivotFromExt(t); ok {
		return p, true
	}
	c, ok := xlsxPivotCacheOf(files, part)
	if !ok {
		return pivotSpec{}, false
	}
	p := pivotSpec{Name: t.Name, Source: strings.ToUpper(c.Source.Ref)}
	if c.Source.Sheet != "" && c.Source.Sheet != sheetName(model, i) {
		p.SourceSheet = c.Source.Sheet
	}
	// La esquina: la de la ubicación, más arriba si hay filtros del informe.
	r1, c1, r2, c2, ok := parseA1Range(t.Location.Ref)
	if !ok {
		return pivotSpec{}, false
	}
	if n := len(t.PageFields); n > 0 {
		r1 = max(1, r1-n-1)
	}
	p.Anchor, p.Range = A1Ref(r1, c1), A1Ref(r1, c1)+":"+A1Ref(r2, c2)
	no := false
	if t.RowGrand == "0" {
		p.GrandRows = &no
	}
	if t.ColGrand == "0" {
		p.GrandCols = &no
	}
	c.renombrar(t)
	datos := xlsxPivotValues(&p, t, c)
	xlsxPivotAxes(&p, t, c, datos)
	p.disenoDeXlsx(t)
	p.DateFilters = tramosDeXlsx(t.Filters)
	p.filtrar(t.Filters, c, datos)
	return p, p.Name != ""
}

// xlsxPivotFromExt es la definición de Sytue de la extensión, si el fichero la lleva.
func xlsxPivotFromExt(t xlsxPivotXML) (pivotSpec, bool) {
	for _, e := range t.Ext {
		if e.URI != pivotExtURI {
			continue
		}
		var inner struct {
			Def string `xml:"pivot"`
		}
		if xml.Unmarshal(append(append([]byte("<x>"), e.Inner...), "</x>"...), &inner) != nil || inner.Def == "" {
			continue
		}
		var p pivotSpec
		if json.Unmarshal([]byte(inner.Def), &p) == nil && p.Name != "" {
			return p, true
		}
	}
	return pivotSpec{}, false
}

// xlsxPivotCacheOf es la caché de la tabla, por su relación.
func xlsxPivotCacheOf(files map[string][]byte, part string) (xlsxCacheXML, bool) {
	dir, base := path.Split(part)
	var c xlsxCacheXML
	for _, r := range parseRelsTyped(files[dir+"_rels/"+base+".rels"]) {
		if strings.HasSuffix(r.Type, "/pivotCacheDefinition") {
			ok := xml.Unmarshal(files[path.Clean(dir+r.Target)], &c) == nil && c.Source.Ref != ""
			return c, ok
		}
	}
	return c, false
}

// xlsxPivotAxes son los campos de filas, columnas y filtros con sus elementos ocultos,
// y si lleva subtotales.
func xlsxPivotAxes(p *pivotSpec, t xlsxPivotXML, c xlsxCacheXML, datos []int) {
	campo := func(f int) (pivotFieldSpec, bool) {
		var ocultos []int
		var by *int
		desc := false
		if f >= 0 && f < len(t.PivotFields) {
			for _, it := range t.PivotFields[f].Items {
				if it.H == "1" && it.T == "" {
					ocultos = append(ocultos, it.X)
				}
			}
			desc = t.PivotFields[f].SortType == "descending"
			by = porValorDeXlsx(t.PivotFields[f].Orden, datos)
		}
		out, ok := c.campoDe(f, ocultos)
		out.By, out.Calc = by, c.elementosCalculados(f)
		if desc {
			out.Order = "desc"
		}
		return out, ok
	}
	enEje := map[int]bool{}
	eje := func(l []pivotFieldSpec, f int) []pivotFieldSpec {
		x, ok := campo(f) // -2 es el pseudocampo «Valores»
		if !ok {
			return l
		}
		enEje[x.Field] = true
		return anadirCampo(l, x)
	}
	for _, f := range t.RowFieldsA {
		p.Rows = eje(p.Rows, f.X)
	}
	for _, f := range t.ColFieldsA {
		p.Cols = eje(p.Cols, f.X)
	}
	for _, f := range t.PageFields {
		p.Filters = eje(p.Filters, f.Fld)
	}
	for i := range p.Filters {
		p.Filters[i].By, p.Filters[i].Calc = nil, nil // un filtro no se ordena por valor ni calcula
	}
	// Un campo sin eje con elementos ocultos también filtra: el de una segmentación.
	for f := range t.PivotFields {
		if x, ok := campo(f); ok && !enEje[x.Field] && len(x.Hidden) > 0 {
			x.By, x.Calc = nil, nil
			p.HiddenFilters = anadirCampo(p.HiddenFilters, x)
		}
	}
	for i, f := range t.PivotFields {
		// Un campo calculado nunca los tiene, y no dice nada de la tabla.
		if f.DefaultSubtotal == "0" && (i >= len(c.Fields) || c.Fields[i].Formula == "") {
			no := false
			p.Subtotals = &no
		}
	}
}

// xlsxPivotValues son los campos de valores. Un nombre que es el del campo del origen
// (con el espacio que pide Excel) es el de por defecto. Devuelve el sitio de cada uno; -1, el de
// uno que no se lee.
func xlsxPivotValues(p *pivotSpec, t xlsxPivotXML, c xlsxCacheXML) []int {
	datos, calculos := make([]int, len(t.DataFields)), c.calculos()
	for i, d := range t.DataFields {
		v := pivotValueSpec{Field: c.delOrigen(d.Fld), Fn: "sum", Name: d.Name, Formula: calculos[d.Fld]}
		if v.Formula != "" {
			v.Field, v.Name = 0, strings.TrimSpace(d.Name)
		}
		if datos[i] = -1; v.Field < 0 {
			continue // un campo calculado que no se entiende
		}
		datos[i] = len(p.Values)
		for k, x := range pivotFnXlsx {
			if x == d.Subtotal {
				v.Fn = k
			}
		}
		d.mostrar(&v, c, t.elemento)
		if v.Formula == "" && d.Fld >= 0 && d.Fld < len(c.Fields) && strings.TrimSpace(d.Name) == c.Fields[d.Fld].Name {
			v.Name = ""
		}
		p.Values = append(p.Values, v)
	}
	return datos
}

// elemento es el de la caché que está en el sitio i de un campo de la tabla.
func (t xlsxPivotXML) elemento(campo, i int) (int, bool) {
	if campo < 0 || campo >= len(t.PivotFields) || i < 0 || i >= len(t.PivotFields[campo].Items) || t.PivotFields[campo].Items[i].T != "" {
		return 0, false
	}
	return t.PivotFields[campo].Items[i].X, true
}

// clave es la de Sytue de un elemento de la caché.
func (e elementoCacheXML) clave() string {
	if e.F == "1" || e.F == "true" {
		return "c:" + e.V
	}
	return xlsxSharedKey(e.XMLName.Local, e.V)
}

// xlsxSharedKey es la clave de Sytue de un elemento compartido de la caché.
func xlsxSharedKey(tipo, v string) string {
	switch tipo {
	case "n":
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	case "d":
		if n, ok := serialDeXlsx(v); ok {
			return strconv.FormatFloat(n, 'f', -1, 64)
		}
	case "m":
		return ""
	}
	return v
}

// ---- ODF ----

// attachOdsPivots lee las <table:data-pilot-table> de content.xml.
func attachOdsPivots(content []byte, model *sheetModel) {
	if !bytes.Contains(content, []byte("data-pilot-table")) {
		return
	}
	dec := xml.NewDecoder(bytes.NewReader(content))
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "data-pilot-table" {
			continue
		}
		p, hoja, ok := odsPivotFrom(dec, se, model)
		if !ok {
			continue
		}
		for i := range model.Sheets {
			if sheetName(model, i) == hoja {
				model.Sheets[i].Pivots = append(model.Sheets[i].Pivots, p)
			}
		}
	}
}

// odsSplitAddress parte «Hoja.A1:Hoja.C10» (o «'Mi hoja'.A1») en hoja y rango A1.
func odsSplitAddress(a string) (hoja, rng string) {
	parte := func(s string) (string, string) {
		s = strings.TrimPrefix(s, "$")
		i := strings.LastIndex(s, ".")
		if i < 0 {
			return "", strings.ReplaceAll(s, "$", "")
		}
		h := strings.ReplaceAll(s[:i], "$", "")
		if strings.HasPrefix(h, "'") && strings.HasSuffix(h, "'") {
			h = strings.ReplaceAll(h[1:len(h)-1], "''", "'")
		}
		return h, strings.ReplaceAll(s[i+1:], "$", "")
	}
	a1, a2, hay := strings.Cut(a, ":")
	hoja, r1 := parte(a1)
	if !hay {
		return hoja, r1
	}
	_, r2 := parte(a2)
	return hoja, r1 + ":" + r2
}

// odsPivotFrom lee una tabla del piloto de datos (consume el elemento).
func odsPivotFrom(dec *xml.Decoder, se xml.StartElement, model *sheetModel) (pivotSpec, string, bool) {
	hoja, destino := odsSplitAddress(attrLocal(se, "target-range-address"))
	if def := attrLocal(se, "pivot"); def != "" {
		var p pivotSpec
		if json.Unmarshal([]byte(def), &p) == nil && p.Name != "" {
			_ = dec.Skip()
			return p, hoja, true
		}
	}
	p := pivotSpec{Name: attrLocal(se, "name")}
	odsReadGrandTotal(&p, attrLocal(se, "grand-total"))
	var origen sheetData
	var fuente string
	ejes, datos := map[string]citasEjeOds{}, []citasOds(nil)
	for {
		tok, err := dec.Token()
		if err != nil {
			return pivotSpec{}, "", false
		}
		switch e := tok.(type) {
		case xml.StartElement:
			switch e.Name.Local {
			case "source-cell-range":
				fuente, origen = odsReadSource(&p, e, hoja, model)
			case "data-pilot-field":
				campo, citas := odsPivotField(dec, e, &p, origen)
				switch attrLocal(e, "orientation") {
				case "row", "column":
					ejes[strings.ToUpper(citas.nombre)] = citasEjeOds{campo, citas}
				case "data":
					if len(p.Values) > len(datos) {
						datos = append(datos, citas)
					}
				}
				continue
			}
		case xml.EndElement:
			if e.Name.Local == "data-pilot-table" {
				r1, c1, _, _, ok := parseA1Range(destino)
				if !ok || fuente == "" || p.Name == "" {
					return pivotSpec{}, "", false
				}
				p.Anchor, p.Range = A1Ref(r1, c1), strings.ToUpper(destino)
				p.resolverOds(ejes, datos)
				return p, hoja, true
			}
		}
	}
}

// odsReadGrandTotal es lo inverso de odsGrandTotal.
func odsReadGrandTotal(p *pivotSpec, g string) {
	no := false
	switch g {
	case "none":
		p.GrandRows, p.GrandCols = &no, &no
	case "row":
		p.GrandCols = &no
	case "column":
		p.GrandRows = &no
	}
}

// odsReadSource lee el origen: su rango, su hoja (si no es la de la tabla) y la hoja
// del modelo con la que se resuelven los nombres de los campos.
func odsReadSource(p *pivotSpec, e xml.StartElement, hoja string, model *sheetModel) (string, sheetData) {
	h, r := odsSplitAddress(attrLocal(e, "cell-range-address"))
	p.Source = strings.ToUpper(r)
	if h != hoja {
		p.SourceSheet = h
	}
	for i := range model.Sheets {
		if sheetName(model, i) == h {
			return h, model.Sheets[i]
		}
	}
	return h, sheetData{}
}

// campoOds es lo que dice un <table:data-pilot-field> de cómo se ve el campo.
type campoOds struct {
	diseno              *xml.StartElement // su <table:data-pilot-layout-info>
	repite              bool
	ocultos             []string
	desc, sinSubtotales bool
	grupo               *xml.StartElement // su <table:data-pilot-groups>
	aMano               []analisis.GrupoDinamica
	citas               citasOds
}

// leerCampoOds consume el elemento, ya abierto.
func leerCampoOds(dec *xml.Decoder) (c campoOds, ok bool) {
	for depth := 1; depth > 0; {
		tok, err := dec.Token()
		if err != nil {
			return c, false
		}
		e, abre := tok.(xml.StartElement)
		if _, cierra := tok.(xml.EndElement); cierra {
			depth--
		}
		if !abre {
			continue
		}
		depth++
		switch e.Name.Local {
		case "data-pilot-level":
			c.repite = attrLocal(e, "repeat-item-labels") == "true"
		case "data-pilot-layout-info":
			x := e.Copy()
			c.diseno = &x
		case "data-pilot-member":
			if attrLocal(e, "display") == "false" {
				c.ocultos = append(c.ocultos, attrLocal(e, "name"))
			}
		case "data-pilot-subtotals":
			c.sinSubtotales = true // si trae alguno, se vuelve a poner abajo
		case "data-pilot-subtotal":
			c.sinSubtotales = false
		case "data-pilot-sort-info":
			// En «manual» el orden no dice nada, y Calc lo escribe descendente.
			modo := attrLocal(e, "sort-mode")
			c.desc = attrLocal(e, "order") == "descending" && modo != "manual"
			if modo == "data" {
				c.citas.orden = attrLocal(e, "data-field")
			}
		case "data-pilot-display-info":
			x := e.Copy()
			c.citas.filtro = &x
		case "data-pilot-field-reference":
			x := e.Copy()
			c.citas.ref = &x
		case "data-pilot-groups":
			g := e.Copy()
			c.grupo = &g
		case "data-pilot-group":
			c.aMano = append(c.aMano, analisis.GrupoDinamica{Name: attrLocal(e, "name")})
		case "data-pilot-group-member":
			if n := len(c.aMano); n > 0 {
				c.aMano[n-1].Items = append(c.aMano[n-1].Items, attrLocal(e, "name"))
			}
		}
	}
	return c, true
}

// odsPivotField lee un <table:data-pilot-field> en la tabla (consume el elemento) y devuelve el
// campo con lo que cita.
func odsPivotField(dec *xml.Decoder, se xml.StartElement, p *pivotSpec, origen sheetData) (campo pivotFieldSpec, citas citasOds) {
	nombre, orientacion := attrLocal(se, "source-field-name"), attrLocal(se, "orientation")
	c, ok := leerCampoOds(dec)
	if !ok {
		return campo, citas
	}
	c.citas.nombre = nombre
	campo = pivotFieldSpec{Field: fieldIndex(origen, p.Source, nombre), Hidden: c.ocultos}
	if c.grupo != nil {
		if fuente := attrLocal(*c.grupo, "source-field-name"); fuente != "" {
			campo.Field = fieldIndex(origen, p.Source, fuente)
		}
		campo.agruparOds(*c.grupo, c.aMano)
	}
	if c.desc {
		campo.Order = "desc"
	}
	if campo.Field < 0 {
		return campo, c.citas
	}
	no := false
	if c.sinSubtotales && orientacion != "data" {
		p.Subtotals = &no
	}
	switch orientacion {
	case "row":
		p.disenoDeOds(c)
		p.Rows = anadirCampo(p.Rows, campo)
	case "column":
		p.Cols = anadirCampo(p.Cols, campo)
	case "page":
		p.Filters = anadirCampo(p.Filters, campo)
	case "hidden":
		if len(campo.Hidden) > 0 { // el de una segmentación: filtra sin estar en la tabla
			p.HiddenFilters = append(p.HiddenFilters, campo)
		}
	case "data":
		v := pivotValueSpec{Field: campo.Field, Fn: "sum"}
		fn := attrLocal(se, "function")
		for k, x := range pivotFnOds {
			if x == fn {
				v.Fn = k
			}
		}
		p.Values = append(p.Values, v)
	}
	return campo, c.citas
}
