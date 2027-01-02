// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"
)

// # Mostrar, ordenar y filtrar por valor en una tabla dinámica, hacia Excel y Calc y de vuelta
//
// Los «mostrar valores como» de siempre van en `showDataAs` (ECMA-376 Parte 1, §18.18.70); los que
// llegaron con Excel 2010 (del total principal, el acumulado en % y los puestos), en la extensión
// `x14:dataField` ([MS-XLSX] 2.6.51), y entonces `showDataAs` no va. El campo y el elemento base se
// citan por su sitio en la caché y en los elementos del campo. Ordenar por un valor es un
// `<autoSortScope>` que cita el pseudocampo «Valores», y filtrar por uno, un `<filter>`.
//
// En OpenDocument (§9.6) son `data-pilot-field-reference`, `data-pilot-sort-info` y
// `data-pilot-display-info`, que solo sabe de los N superiores o inferiores.
//
// ponytail: Calc no tiene puestos, ni acumulado en %, ni % del total principal, ni los demás
// filtros por valor: ahí viajan en la extensión de Sytue y las celdas llevan lo calculado.

// pivotWhere es un filtro por valor (`PivotWhere`): por cuál, cómo y con qué cifras.
type pivotWhere struct {
	By int      `json:"by"`
	Op string   `json:"op"`
	N  float64  `json:"n"`
	M  *float64 `json:"m,omitempty"`
}

// pivotBase es contra qué se calcula un valor (`PivotBase`). Sin elemento, el de al lado: el
// siguiente con To == "next" y, si no, el anterior.
type pivotBase struct {
	Field int     `json:"field"`
	Date  string  `json:"date,omitempty"`
	Item  *string `json:"item,omitempty"`
	To    string  `json:"to,omitempty"`
	Group bool    `json:"group,omitempty"` // el campo con sus grupos hechos a mano
}

var (
	// pivotShowX14 son los «mostrar como» que van en la extensión de Excel 2010.
	pivotShowX14 = map[string]string{
		"pctParent": "percentOfParentRow", "pctParentCol": "percentOfParentCol", "pctParentOf": "percentOfParent",
		"pctRunning": "percentOfRunningTotal", "rankAsc": "rankAscending", "rankDesc": "rankDescending",
	}
	pivotShowOds = map[string]string{
		"pctGrand": "total-percentage", "pctCol": "column-percentage", "pctRow": "row-percentage", "index": "index",
		"diff": "member-difference", "pctOf": "member-percentage", "pctDiff": "member-percentage-difference",
		"running": "running-total",
	}
	// showsConBase se calculan sobre un campo base (PIVOT_SHOWS_BASE) y showsConElemento, los
	// primeros, además contra uno de sus elementos.
	showsConBase     = []string{"diff", "pctOf", "pctDiff", "running", "pctParentOf", "pctRunning", "rankAsc", "rankDesc"}
	showsConElemento = showsConBase[:3]
	// filtrosTopXlsx y filtrosValorXlsx son el `type` de cada filtro por valor; los segundos, con
	// los operadores de sus cifras.
	filtrosTopXlsx   = map[string]string{"top": "count", "bottom": "count", "topPct": "percent", "bottomPct": "percent", "topSum": "sum", "bottomSum": "sum"}
	filtrosValorXlsx = map[string][]string{
		"gt": {"valueGreaterThan", "greaterThan"}, "ge": {"valueGreaterThanOrEqual", "greaterThanOrEqual"},
		"lt": {"valueLessThan", "lessThan"}, "le": {"valueLessThanOrEqual", "lessThanOrEqual"},
		"eq": {"valueEqual", ""}, "ne": {"valueNotEqual", "notEqual"},
		"between":    {"valueBetween", "greaterThanOrEqual", "lessThanOrEqual"},
		"notBetween": {"valueNotBetween", "lessThan", "greaterThan"},
	}
)

const (
	// El `baseItem` del elemento anterior y del siguiente (ECMA-376 Parte 1, §18.10.1.22).
	elementoAnterior  = 1048828
	elementoSiguiente = 1048829
	// campoValores es el pseudocampo «Valores» (−2) como lo cita un `<reference>`.
	campoValores = "4294967294"
	// uriDatoX14 es la extensión de un campo de valores. [MS-XLSX] no la escribe junto al elemento;
	// es la que usan los ficheros de Excel. Si no la conociera, se saltaría la extensión.
	uriDatoX14 = "{E15A36E0-9728-4e99-A89B-3F7291B0FE68}"
)

// conValores es la tabla con los valores que dice orden (sus sitios de ahora): el orden y el
// filtro por valor de cada campo siguen al suyo, y se van con él.
func (p pivotSpec) conValores(orden []int) pivotSpec {
	valores := make([]pivotValueSpec, 0, len(orden))
	for _, i := range orden {
		valores = append(valores, p.Values[i])
	}
	p.Values = valores
	for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols} {
		*l = slices.Clone(*l)
		for i := range *l {
			f := &(*l)[i]
			if f.By != nil {
				k := slices.Index(orden, *f.By)
				if f.By = nil; k >= 0 {
					f.By = &k
				}
			}
			if f.Where != nil {
				w := *f.Where
				w.By = slices.Index(orden, w.By)
				if f.Where = nil; w.By >= 0 {
					f.Where = &w
				}
			}
		}
	}
	return p
}

// usosDeBase es, por valor, el campo de filas o de columnas que cita su base; nil si no lo pide o
// no está en la tabla.
func (p pivotSpec) usosDeBase() []*pivotFieldSpec {
	out := make([]*pivotFieldSpec, len(p.Values))
	for i, v := range p.Values {
		if v.Base == nil || !slices.Contains(showsConBase, v.Show) {
			continue
		}
		for _, l := range [][]pivotFieldSpec{p.Rows, p.Cols} {
			for k := range l {
				if f := &l[k]; out[i] == nil && f.base() == (pivotBase{Field: v.Base.Field, Date: v.Base.Date, Group: v.Base.Group}) {
					out[i] = f
				}
			}
		}
	}
	return out
}

// conBases son los valores con su base ya en los campos de la caché. Sin base en la tabla, o con un
// elemento que ya no está, el valor va sin «mostrar como»: citar uno que no existe rompería el fichero.
func conBases(valores []pivotValueSpec, usos []*pivotFieldSpec, campos []campoXlsx, cols [][]pivotItem) []pivotValueSpec {
	out := slices.Clone(valores)
	for i := range out {
		v := &out[i]
		if !slices.Contains(showsConBase, v.Show) {
			v.Base = nil
			continue
		}
		if usos[i] == nil || usos[i].Field < 0 {
			v.Show, v.Base = "", nil
			continue
		}
		b := pivotBase{Field: usos[i].Field, To: v.Base.To}
		if v.Base.Item != nil && slices.Contains(showsConElemento, v.Show) {
			k := *v.Base.Item
			if c := campos[b.Field]; c.nivel == "" {
				dias := diasSueltos([]string{k}, cols[c.base])
				k = dias[len(dias)-1]
			}
			if k == "" && campos[b.Field].porTramos() || !slices.Contains(campos[b.Field].claves, k) {
				v.Show, v.Base = "", nil
				continue
			}
			b.Item = &k
		}
		v.Base = &b
	}
	return out
}

// ---- OOXML ----

// mostrarXlsx es cómo se muestra un valor: los atributos de su `<dataField>` y su extensión.
func (v pivotValueSpec) mostrarXlsx(campos []campoXlsx) (attrs, ext string) {
	campo, elemento := 0, 0
	if v.Base != nil {
		campo = v.Base.Field
		switch {
		case !slices.Contains(showsConElemento, v.Show):
		case v.Base.Item != nil:
			elemento = slices.Index(campos[campo].claves, *v.Base.Item)
		case v.Base.To == "next":
			elemento = elementoSiguiente
		default:
			elemento = elementoAnterior
		}
	}
	if s := pivotShowXlsx[v.Show]; s != "" {
		attrs = ` showDataAs="` + s + `"`
	}
	if s := pivotShowX14[v.Show]; s != "" {
		ext = `<extLst><ext uri="` + uriDatoX14 + `" xmlns:x14="` + nsX14 + `"><x14:dataField pivotShowAs="` + s + `"/></ext></extLst>`
	}
	return attrs + ` baseField="` + strconv.Itoa(campo) + `" baseItem="` + strconv.Itoa(elemento) + `"`, ext
}

// ordenXlsx es el `<autoSortScope>` de un campo que se ordena por un valor.
func (f pivotFieldSpec) ordenXlsx() string {
	if f.By == nil {
		return ""
	}
	return `<autoSortScope><pivotArea dataOnly="0" outline="0" fieldPosition="0"><references count="1"><reference field="` +
		campoValores + `" count="1" selected="0"><x v="` + strconv.Itoa(*f.By) + `"/></reference></references></pivotArea></autoSortScope>`
}

// filtrosXlsx son los `<filters>` de una dinámica: los tramos de fechas y los filtros por rótulo,
// por fecha y por valor.
func filtrosXlsx(p pivotSpec, names []string, campos []campoXlsx) string {
	filtros := filtrosDeFechasXlsx(p, names)
	for _, f := range slices.Concat(p.Rows, p.Cols) {
		if f.Text != nil {
			attrs, x := rotuloXlsx(*f.Text)
			filtros = append(filtros, filtroXlsx(f.Field, len(filtros)+1, attrs, x))
		}
		if f.When != nil {
			attrs, x := fechaDeFiltroXlsx(*f.When, names[campos[f.Field].base])
			filtros = append(filtros, filtroXlsx(campos[f.Field].base, len(filtros)+1, attrs, x))
		}
		if f.Where == nil {
			continue
		}
		if x := f.Where.xlsx(); x != "" {
			filtros = append(filtros, filtroXlsx(f.Field, len(filtros)+1, ` type="`+f.Where.tipoXlsx()+`" iMeasureFld="`+strconv.Itoa(f.Where.By)+`"`, x))
		}
	}
	if len(filtros) == 0 {
		return ""
	}
	return `<filters count="` + strconv.Itoa(len(filtros)) + `">` + strings.Join(filtros, "") + `</filters>`
}

// variosFiltros dice si algún campo se filtra de dos maneras a la vez, que en Excel es una opción
// de la tabla.
func (p pivotSpec) variosFiltros() bool {
	return slices.ContainsFunc(slices.Concat(p.Rows, p.Cols), func(f pivotFieldSpec) bool {
		n := 0
		for _, hay := range []bool{
			f.Where != nil, f.Text != nil, f.When != nil, len(f.Hidden) > 0,
			slices.ContainsFunc(p.DateFilters, func(t pivotDateFilter) bool { return t.Field == f.Field }),
		} {
			if hay {
				n++
			}
		}
		return n > 1
	})
}

func (w pivotWhere) tipoXlsx() string {
	if v := filtrosValorXlsx[w.Op]; v != nil {
		return v[0]
	}
	return filtrosTopXlsx[w.Op]
}

// xlsx es la condición de un filtro por valor; vacía si no es de las que hay.
func (w pivotWhere) xlsx() string {
	num := func(n float64) string { return strconv.FormatFloat(n, 'g', -1, 64) }
	if filtrosTopXlsx[w.Op] != "" {
		attrs := ""
		if strings.HasPrefix(w.Op, "bottom") {
			attrs = ` top="0"`
		}
		if strings.HasSuffix(w.Op, "Pct") {
			attrs += ` percent="1"`
		}
		return `<top10` + attrs + ` val="` + num(w.N) + `" filterVal="` + num(w.N) + `"/>`
	}
	x := filtrosValorXlsx[w.Op]
	switch {
	case x == nil || len(x) == 3 && w.M == nil:
		return ""
	case len(x) == 2:
		return `<customFilters>` + clienteXlsx(x[1], num(w.N)) + `</customFilters>`
	}
	y := ""
	if w.Op == "between" {
		y = ` and="1"`
	}
	return `<customFilters` + y + `>` + clienteXlsx(x[1], num(min(w.N, *w.M))) + clienteXlsx(x[2], num(max(w.N, *w.M))) + `</customFilters>`
}

// ordenPorValorXML es un `<reference>` del `<autoSortScope>` de un campo.
type ordenPorValorXML struct {
	Field string `xml:"field,attr"`
	X     []struct {
		V int `xml:"v,attr"`
	} `xml:"x"`
}

// porValorDeXlsx es el valor por el que se ordena un campo, por su sitio entre los que se leen
// (datos). nil si no es por uno, o si lo es dentro de una columna concreta, que aquí no se puede.
func porValorDeXlsx(refs []ordenPorValorXML, datos []int) *int {
	if len(refs) != 1 || refs[0].Field != campoValores || len(refs[0].X) != 1 {
		return nil
	}
	return datoDe(refs[0].X[0].V, datos)
}

// datoDe es el sitio de un `<dataField>` entre los valores que se leen; nil si ese no se lee.
func datoDe(i int, datos []int) *int {
	if i < 0 || i >= len(datos) || datos[i] < 0 {
		return nil
	}
	return &datos[i]
}

// porValor es un `<filter>` por valor; nil si es de otra clase.
func (f filtroDinamicaXML) porValor(datos []int) *pivotWhere {
	by := datoDe(f.Medida, datos)
	if by == nil {
		return nil
	}
	w := pivotWhere{By: *by}
	finito := func(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
	if f.Top != nil {
		base := "top"
		if f.Top.Top == "0" || f.Top.Top == "false" {
			base = "bottom"
		}
		sufijo, ok := map[string]string{"count": "", "percent": "Pct", "sum": "Sum"}[f.Type]
		if w.Op, w.N = base+sufijo, f.Top.Val; !ok || !finito(w.N) {
			return nil
		}
		return &w
	}
	var v []float64
	for _, c := range f.Custom {
		if n, err := strconv.ParseFloat(c.Val, 64); err == nil && finito(n) {
			v = append(v, n)
		}
	}
	for op, x := range filtrosValorXlsx {
		if x[0] != f.Type || len(v) != len(x)-1 {
			continue
		}
		if w.Op, w.N = op, v[0]; len(v) == 2 {
			w.M = &v[1]
		}
		return &w
	}
	return nil
}

// filtrar pone en sus campos los filtros por valor, por rótulo y por fecha de una dinámica de Excel.
func (p *pivotSpec) filtrar(filtros []filtroDinamicaXML, c xlsxCacheXML, datos []int) {
	for _, f := range filtros {
		w, r, d := f.porValor(datos), f.porRotulo(), f.porFecha()
		x, ok := c.campoDe(f.Fld, nil)
		if w == nil && r == nil && d == nil || !ok {
			continue
		}
		for _, l := range [][]pivotFieldSpec{p.Rows, p.Cols} {
			for i := range l {
				switch {
				case d != nil && l[i].Field == x.Field: // mira la fecha del origen, se agrupe como se agrupe
					l[i].When = d
				case d != nil || !l[i].mismoUso(x):
				case w != nil:
					l[i].Where = w
				default:
					l[i].Text = r
				}
			}
		}
	}
}

// datoXML es un `<dataField>`.
type datoXML struct {
	Name       string `xml:"name,attr"`
	Fld        int    `xml:"fld,attr"`
	Subtotal   string `xml:"subtotal,attr"`
	ShowDataAs string `xml:"showDataAs,attr"`
	BaseField  int    `xml:"baseField,attr"`
	BaseItem   int    `xml:"baseItem,attr"`
	Ext        []struct {
		Dato struct {
			Como string `xml:"pivotShowAs,attr"`
		} `xml:"dataField"`
	} `xml:"extLst>ext"`
}

// mostrar le da a un valor el «mostrar como» de su `<dataField>`. El que compara con algo que
// Sytue no tiene se queda en normal. elemento es el del campo base en ese sitio.
func (d datoXML) mostrar(v *pivotValueSpec, c xlsxCacheXML, elemento func(campo, i int) (int, bool)) {
	for k, x := range pivotShowXlsx {
		if x == d.ShowDataAs {
			v.Show = k
		}
	}
	for _, e := range d.Ext {
		for k, x := range pivotShowX14 {
			if x == e.Dato.Como {
				v.Show = k
			}
		}
	}
	if !slices.Contains(showsConBase, v.Show) {
		return
	}
	f, ok := c.campoDe(d.BaseField, nil)
	b := f.base()
	if ok && slices.Contains(showsConElemento, v.Show) {
		switch d.BaseItem {
		case elementoAnterior:
		case elementoSiguiente:
			b.To = "next"
		default:
			var i int
			if i, ok = elemento(d.BaseField, d.BaseItem); ok {
				f, _ = c.campoDe(d.BaseField, []int{i})
				if ok = len(f.Hidden) == 1; ok {
					b.Item = &f.Hidden[0]
				}
			}
		}
	}
	if !ok {
		v.Show = ""
		return
	}
	v.Base = &b
}

// ---- ODF ----

// refOds es un `<table:data-pilot-field-reference>`; vacío si el valor se muestra tal cual o Calc
// no sabe mostrarlo así.
func (v pivotValueSpec) refOds(campos []campoXlsx) string {
	tipo := pivotShowOds[v.Show]
	if tipo == "" {
		return ""
	}
	campo, miembro := "", ""
	if v.Base != nil {
		c := campos[v.Base.Field]
		campo = c.nombre
		switch {
		case !slices.Contains(showsConElemento, v.Show):
		case v.Base.Item != nil:
			nombre := *v.Base.Item
			if c.nivel != "" {
				nombre = c.rotulos[slices.Index(c.claves, nombre)]
			}
			miembro = ` table:member-type="named" table:member-name="` + xmlEscape(nombre) + `"`
		case v.Base.To == "next":
			miembro = ` table:member-type="next"`
		default:
			miembro = ` table:member-type="previous"`
		}
	}
	return `<table:data-pilot-field-reference table:field-name="` + xmlEscape(campo) + `"` + miembro + ` table:type="` + tipo + `"/>`
}

// nivelOds son el filtro y el orden por valor de un campo, dentro de su `data-pilot-level`.
func (f pivotFieldSpec) nivelOds(valores []pivotValueSpec, names []string) string {
	out := ""
	if w := f.Where; w != nil && (w.Op == "top" || w.Op == "bottom") {
		out = `<table:data-pilot-display-info table:enabled="true" table:data-field="` + xmlEscape(names[valores[w.By].Field]) +
			`" table:member-count="` + strconv.FormatFloat(max(math.Floor(w.N), 0), 'f', -1, 64) + `" table:display-member-mode="from-` + w.Op + `"/>`
	}
	orden := `ascending"/>`
	if f.Order == "desc" {
		orden = `descending"/>`
	}
	switch {
	case f.By != nil:
		out += `<table:data-pilot-sort-info table:sort-mode="data" table:data-field="` + xmlEscape(names[valores[*f.By].Field]) + `" table:order="` + orden
	case f.Order == "desc":
		out += `<table:data-pilot-sort-info table:sort-mode="name" table:order="` + orden
	}
	return out
}

// citasOds son los nombres que cita un campo de una dinámica de Calc: se resuelven con la tabla ya
// leída, porque los valores van detrás de los ejes.
type citasOds struct {
	nombre, orden string // el suyo y el del valor por el que se ordena
	filtro, ref   *xml.StartElement
}

// resolverOds pone el orden, el filtro y la base que citan esos nombres. `citas` va por campo de la
// tabla, como `ejes`; las de los valores, como `p.Values`.
func (p *pivotSpec) resolverOds(ejes map[string]citasEjeOds, datos []citasOds) {
	valor := func(nombre string) int {
		return slices.IndexFunc(datos, func(d citasOds) bool { return strings.EqualFold(d.nombre, nombre) })
	}
	for i, d := range datos {
		if d.ref != nil {
			p.Values[i].mostrarDeOds(d.ref, ejes)
		}
	}
	for _, l := range [][]pivotFieldSpec{p.Rows, p.Cols} {
		for i := range l {
			for _, e := range ejes {
				if !l[i].mismoUso(e.campo) {
					continue
				}
				if k := valor(e.citas.orden); k >= 0 && e.citas.orden != "" {
					l[i].By = &k
				}
				l[i].Where = filtroDeOds(e.citas.filtro, valor)
			}
		}
	}
}

// mostrarDeOds es un `<table:data-pilot-field-reference>`. Si su base no se entiende, el valor se
// queda como normal.
func (v *pivotValueSpec) mostrarDeOds(ref *xml.StartElement, ejes map[string]citasEjeOds) {
	for k, x := range pivotShowOds {
		if x == attrLocal(*ref, "type") {
			v.Show = k
		}
	}
	if !slices.Contains(showsConBase, v.Show) {
		return
	}
	e, ok := ejes[strings.ToUpper(attrLocal(*ref, "field-name"))]
	b := e.campo.base()
	if slices.Contains(showsConElemento, v.Show) {
		switch attrLocal(*ref, "member-type") {
		case "next":
			b.To = "next"
		case "named":
			k := attrLocal(*ref, "member-name")
			if e.campo.Date != "" || e.campo.Bin != nil || b.Group {
				k = e.campo.claveDeRotulo(k)
				ok = ok && k != ""
			}
			b.Item = &k
		}
	}
	if v.Base = &b; !ok {
		v.Show, v.Base = "", nil
	}
}

// citasEjeOds es un campo de filas o de columnas de Calc, con lo que cita.
type citasEjeOds struct {
	campo pivotFieldSpec
	citas citasOds
}

// filtroDeOds es un `<table:data-pilot-display-info>` encendido.
func filtroDeOds(e *xml.StartElement, valor func(string) int) *pivotWhere {
	if e == nil || attrLocal(*e, "enabled") != "true" {
		return nil
	}
	k := valor(attrLocal(*e, "data-field"))
	n, err := strconv.Atoi(attrLocal(*e, "member-count"))
	if k < 0 || err != nil || n < 0 {
		return nil
	}
	w := pivotWhere{By: k, Op: "top", N: float64(n)}
	if attrLocal(*e, "display-member-mode") == "from-bottom" {
		w.Op = "bottom"
	}
	return &w
}
