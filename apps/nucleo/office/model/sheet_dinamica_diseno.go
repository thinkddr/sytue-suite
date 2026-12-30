// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # El diseño, los elementos calculados y los filtros por fecha de una dinámica, hacia Excel y Calc
//
// El diseño va en Excel campo a campo (ECMA-376 Parte 1, §18.10.1.69): `compact` y `outline` dicen la
// forma, `subtotalTop` dónde está el subtotal, `insertBlankRow` la fila en blanco, y repetir los
// rótulos, la extensión `x14:pivotField` ([MS-XLSX] 2.6.50). En Sytue es de la tabla: al leer manda el
// campo de filas de fuera.
//
// Un elemento calculado es uno más de su campo, con `f="1"`, y su fórmula va en los
// `<calculatedItems>` de la caché. Un filtro por fecha es un `<filter>` de los `date…` o de los que se
// cuentan desde hoy.
//
// ponytail: Calc tiene el esquema, el subtotal arriba, la fila en blanco y repetir los rótulos; el
// compacto sale como esquema. No tiene estilos de dinámica ni elementos calculados, y un filtro por
// fecha sale como el del origen, con los días que toca hoy. En la extensión de Sytue viaja todo.

// Las formas de una dinámica; vacía es la tabular.
const (
	disenoCompacto = "compact"
	disenoEsquema  = "outline"
)

const (
	uriCampoX14 = "{2946ED86-A175-432a-8AC1-64E0C546D7DE}"
	repetirXlsx = `<extLst><ext uri="` + uriCampoX14 + `" xmlns:x14="` + nsX14 + `"><x14:pivotField fillDownLabels="1"/></ext></extLst>`
	// sinEstiloXlsx es el que Excel pone a una dinámica nueva: aquí, la que no tiene uno.
	sinEstiloXlsx = "PivotStyleLight16"
)

// estiloDinamicaXlsx es el estilo de Excel más parecido a cada uno del editor.
var estiloDinamicaXlsx = map[string]string{
	"": sinEstiloXlsx, "slate": "PivotStyleMedium1", "blue": "PivotStyleMedium2", "green": "PivotStyleMedium7",
	"amber": "PivotStyleMedium3", "plain": "PivotStyleLight1",
}

// estilosPorAcento es el del editor de cada uno de los siete colores —el neutro y los seis del
// tema— con los que Excel repite sus estilos.
var estilosPorAcento = [7]string{"slate", "blue", "amber", "slate", "amber", "blue", "green"}

// ---- OOXML ----

// formaXlsx son los atributos de la tabla: la compacta es la de por defecto.
func (p pivotSpec) formaXlsx() string {
	if p.Layout == disenoCompacto {
		return ""
	}
	return ` compact="0" compactData="0"`
}

// columnasDeRotulos es cuántas columnas ocupan los rótulos de las filas.
func (p pivotSpec) columnasDeRotulos() int {
	if p.Layout == disenoCompacto {
		return 1
	}
	return max(len(p.Rows), 1)
}

// campoXlsx son los atributos del diseño en un `<pivotField>`.
func (p pivotSpec) campoXlsx(fila bool) string {
	out := ""
	if p.Layout != disenoCompacto {
		out = ` compact="0"`
	}
	if p.Layout == "" {
		out += ` outline="0"`
	}
	if !fila {
		return out
	}
	if p.Layout != "" && !p.SubtotalsTop {
		out += ` subtotalTop="0"`
	}
	if p.Blank {
		out += ` insertBlankRow="1"`
	}
	return out
}

// estiloXlsx es el `<pivotTableStyleInfo>`.
func (p pivotSpec) estiloXlsx() string {
	uno := map[bool]string{true: "1", false: "0"}
	nombre := estiloDinamicaXlsx[p.Style]
	if nombre == "" {
		nombre = sinEstiloXlsx
	}
	return `<pivotTableStyleInfo name="` + nombre + `" showRowHeaders="1" showColHeaders="1" showRowStripes="` + uno[p.BandRows] +
		`" showColStripes="` + uno[p.BandCols] + `" showLastColumn="1"/>`
}

// formaCampoXML es el diseño de un `<pivotField>`. Lo que no se dice es que sí, salvo la fila en
// blanco.
type formaCampoXML struct {
	Compacto  string `xml:"compact,attr"`
	Esquema   string `xml:"outline,attr"`
	Arriba    string `xml:"subtotalTop,attr"`
	EnBlanco  string `xml:"insertBlankRow,attr"`
	Extension []struct {
		Campo struct {
			Repite string `xml:"fillDownLabels,attr"`
		} `xml:"pivotField"`
	} `xml:"extLst>ext"`
}

func siXlsx(s string) bool { return s == "1" || s == "true" }

func noXlsx(s string) bool { return s == "0" || s == "false" }

// disenoDeXlsx lee el diseño: el del campo de filas de fuera.
func (p *pivotSpec) disenoDeXlsx(t xlsxPivotXML) {
	p.Style = estiloDinamicaDeXlsx(t.Estilo.Nombre)
	p.BandRows, p.BandCols = siXlsx(t.Estilo.Filas), siXlsx(t.Estilo.Columnas)
	i := slices.IndexFunc(t.RowFieldsA, func(f struct {
		X int `xml:"x,attr"`
	},
	) bool {
		return f.X >= 0 && f.X < len(t.PivotFields)
	})
	if i < 0 {
		return
	}
	f := t.PivotFields[t.RowFieldsA[i].X]
	switch {
	case noXlsx(f.Esquema):
	case noXlsx(f.Compacto):
		p.Layout = disenoEsquema
	default:
		p.Layout = disenoCompacto
	}
	p.SubtotalsTop = p.Layout != "" && !noXlsx(f.Arriba)
	p.Blank = siXlsx(f.EnBlanco)
	for _, e := range f.Extension {
		p.Repeat = p.Repeat || siXlsx(e.Campo.Repite) && p.Layout != disenoCompacto
	}
}

var reEstiloDinamica = regexp.MustCompile(`^PivotStyle(Light|Medium|Dark)(\d+)$`)

// estiloDinamicaDeXlsx es el del editor de uno de Excel, por su color. Uno hecho por la persona, o
// ninguno, es sin estilo.
func estiloDinamicaDeXlsx(nombre string) string {
	m := reEstiloDinamica.FindStringSubmatch(nombre)
	if m == nil || nombre == sinEstiloXlsx {
		return ""
	}
	n, _ := strconv.Atoi(m[2])
	if n < 1 {
		return ""
	}
	if e := estilosPorAcento[(n-1)%len(estilosPorAcento)]; m[1] != "Light" || e != "slate" {
		return e
	}
	return "plain"
}

// ---- los elementos calculados ----

// elementoXlsx es un elemento calculado en la caché: su nombre y su fórmula como la escribe Excel.
type elementoXlsx struct{ nombre, formula string }

// calcular le da al campo sus elementos calculados, detrás de los del origen.
func (c *campoXlsx) calcular(calc []analisis.ElementoCalculado) {
	if len(c.calculados) > 0 {
		return
	}
	nombres := slices.Clone(c.claves)
	for _, x := range calc {
		f, ok := calculoCitado(x.Formula, nombres, func(k int) string {
			return nombreEnExcel(c.nombre) + "[" + nombreEnExcel(nombres[k]) + "]"
		}, funcionXlsx)
		if !ok {
			continue
		}
		nombres = append(nombres, x.Name)
		c.claves = append(c.claves, "c:"+x.Name)
		c.calculados = append(c.calculados, elementoXlsx{x.Name, f})
	}
}

// conElementosDeExcel deja los elementos calculados que Excel admite. Con ellos no se puede
// promediar, ni usar un campo del origen dos veces en los valores, ni ponerlo a la vez en un eje, ni
// agrupar el campo que los tiene; y los de uno de fechas aquí no se citan por como se leen.
func (p pivotSpec) conElementosDeExcel(cols [][]pivotItem) pivotSpec {
	usos, enValores := map[int]int{}, map[int]int{}
	agrupa, conCalc := map[int]bool{}, false
	ejes := slices.Concat(p.Rows, p.Cols, p.Filters, p.HiddenFilters)
	for _, f := range ejes {
		usos[f.Field]++
		agrupa[f.Field] = agrupa[f.Field] || f.Date != "" || f.Bin != nil || len(f.Groups) > 0
		conCalc = conCalc || len(f.Calc) > 0
	}
	if !conCalc {
		return p
	}
	vale := true
	for _, v := range p.Values {
		if v.Formula != "" {
			continue
		}
		enValores[v.Field]++
		vale = vale && enValores[v.Field] == 1 && usos[v.Field] == 0 && !slices.Contains(analisis.FuncionesSinCalculo, v.Fn)
	}
	for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols} {
		*l = slices.Clone(*l)
		for i := range *l {
			f := &(*l)[i]
			if !vale || agrupa[f.Field] || slices.ContainsFunc(cols[f.Field], func(it pivotItem) bool { return it.fecha }) {
				f.Calc = nil
			}
		}
	}
	return p
}

// sinElementosCalculados es la tabla sin ellos.
func (p pivotSpec) sinElementosCalculados() pivotSpec {
	for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols} {
		*l = slices.Clone(*l)
		for i := range *l {
			(*l)[i].Calc = nil
		}
	}
	return p
}

// elementosCalculadosXlsx son los `<calculatedItems>` de la caché; vacío si no hay ninguno.
func elementosCalculadosXlsx(campos []campoXlsx) string {
	var b strings.Builder
	n := 0
	for f, c := range campos {
		for i, x := range c.calculados {
			n++
			b.WriteString(`<calculatedItem formula="` + xmlEscape(x.formula) + `"><pivotArea cacheIndex="1" outline="0" fieldPosition="0"><references count="1">` +
				`<reference field="` + strconv.Itoa(f) + `" count="1"><x v="` + strconv.Itoa(len(c.claves)-len(c.calculados)+i) +
				`"/></reference></references></pivotArea></calculatedItem>`)
		}
	}
	if n == 0 {
		return ""
	}
	return `<calculatedItems count="` + strconv.Itoa(n) + `">` + b.String() + `</calculatedItems>`
}

// elementoCalculadoXML es un `<calculatedItem>`.
type elementoCalculadoXML struct {
	Formula string `xml:"formula,attr"`
	Refs    []struct {
		Campo int `xml:"field,attr"`
		X     []struct {
			V int `xml:"v,attr"`
		} `xml:"x"`
	} `xml:"pivotArea>references>reference"`
}

// reElementoDeCampo es «Campo[Elemento]», con comillas o sin ellas.
var reElementoDeCampo = regexp.MustCompile(`(?:'(?:[^']|'')*'|[\pL_][\pL\pN_.]*)\[\s*('(?:[^']|'')*'|[^\]'"]*?)\s*\]`)

// elementosCalculados son los de un campo de la caché, en su orden. Falta el que cita lo que aquí no
// se puede: un elemento por su sitio en la tabla, o uno calculado después.
func (c xlsxCacheXML) elementosCalculados(f int) []analisis.ElementoCalculado {
	if f < 0 || f >= len(c.Fields) || c.Fields[f].Group.Range != nil || len(c.Fields[f].Group.Discretos) > 0 {
		return nil
	}
	items := c.Fields[f].Shared.Items
	var nombres []string
	for _, it := range items {
		if !siXlsx(it.F) {
			nombres = append(nombres, it.clave())
		}
	}
	var out []analisis.ElementoCalculado
	for _, x := range c.Calculados {
		if len(x.Refs) != 1 || x.Refs[0].Campo != f || len(x.Refs[0].X) != 1 || len(x.Formula) > maxCalculo {
			continue
		}
		i := x.Refs[0].X[0].V
		if i < 0 || i >= len(items) || !siXlsx(items[i].F) {
			continue
		}
		texto := reElementoDeCampo.ReplaceAllStringFunc(formula.DeExcel(x.Formula), func(s string) string {
			e := reElementoDeCampo.FindStringSubmatch(s)[1]
			if strings.HasPrefix(e, "'") {
				return e
			}
			if _, err := strconv.Atoi(e); err == nil {
				return s // el que está en ese sitio, que depende de cómo se vea la tabla
			}
			return analisis.NombreEnFormula(e)
		})
		f, ok := calculoCitado(texto, nombres, func(k int) string { return analisis.NombreEnFormula(nombres[k]) },
			func(f string) string { return f })
		if ok {
			nombre := strings.TrimSpace(items[i].V)
			out = append(out, analisis.ElementoCalculado{Name: nombre, Formula: "=" + f})
			nombres = append(nombres, nombre)
		}
	}
	return out
}

// ---- los filtros por fecha ----

// fechasXlsx es el `type` de un filtro por fecha contra uno o dos días, con el operador de cada uno.
// Los que se cuentan desde hoy se llaman igual que aquí.
var fechasXlsx = map[string][]string{
	"on": {"dateEqual", ""}, "notOn": {"dateNotEqual", "notEqual"},
	"before": {"dateOlderThan", "lessThan"}, "beforeOn": {"dateOlderThanOrEqual", "lessThanOrEqual"},
	"after": {"dateNewerThan", "greaterThan"}, "afterOn": {"dateNewerThanOrEqual", "greaterThanOrEqual"},
	"between":    {"dateBetween", "greaterThanOrEqual", "lessThanOrEqual"},
	"notBetween": {"dateNotBetween", "lessThan", "greaterThan"},
}

// fechaDeFiltroXlsx son los atributos y la condición de un filtro por fecha.
func fechaDeFiltroXlsx(w analisis.FiltroDeFechas, campo string) (attrs, condicion string) {
	attrs = ` name="` + xmlEscape(campo) + `"`
	x := fechasXlsx[w.Op]
	if x == nil {
		a, b := analisis.TramoDePeriodo(w.Op, aspecto.SerialDeHoy())
		return ` type="` + w.Op + `"` + attrs, `<dynamicFilter type="` + w.Op + `" val="` + strconv.Itoa(a) + `" maxVal="` + strconv.Itoa(b+1) + `"/>`
	}
	y, dos := "", ""
	if len(x) == 3 {
		dos = clienteXlsx(x[2], strconv.Itoa(max(w.A, w.B)))
		w.A = min(w.A, w.B)
		if w.Op == "between" {
			y = ` and="1"`
		}
	}
	return ` type="` + x[0] + `"` + attrs, `<customFilters` + y + `>` + clienteXlsx(x[1], strconv.Itoa(w.A)) + dos + `</customFilters>`
}

// porFecha es un `<filter>` por fecha; nil si es de otra clase, o «es igual a» y «entre», que los
// lee tramosDeXlsx.
func (f filtroDinamicaXML) porFecha() *analisis.FiltroDeFechas {
	if slices.Contains(analisis.PeriodosFiltro, f.Type) {
		return &analisis.FiltroDeFechas{Op: f.Type}
	}
	var dias []int
	for _, c := range f.Custom {
		if n, err := strconv.ParseFloat(c.Val, 64); err == nil && esSerial(n) {
			dias = append(dias, int(n))
		}
	}
	for op, x := range fechasXlsx {
		if x[0] != f.Type || op == "on" || op == "between" || len(dias) != len(x)-1 {
			continue
		}
		if w := (analisis.FiltroDeFechas{Op: op, A: dias[0]}); len(dias) == 1 {
			return &w
		}
		return &analisis.FiltroDeFechas{Op: op, A: min(dias[0], dias[1]), B: max(dias[0], dias[1])}
	}
	return nil
}

// tramosSinEscala pasa a su campo, donde se ven y se quitan, los tramos de fechas que no son de
// ninguna escala de tiempo: un filtro «entre» o «es igual a» hecho en la tabla.
func tramosSinEscala(m *sheetModel) {
	for i := range m.Sheets {
		sd := &m.Sheets[i]
		for k := range sd.Pivots {
			p := &sd.Pivots[k]
			if len(p.raw) > 0 { // la de Sytue ya sabe de quién es cada uno
				continue
			}
			p.DateFilters = slices.DeleteFunc(p.DateFilters, func(t pivotDateFilter) bool {
				if slices.ContainsFunc(sd.Slicers, func(s sheetSlicer) bool { return s.Dates != "" && s.Pivot == p.Name && s.Col == t.Field }) {
					return false
				}
				return p.filtrarPorTramo(t)
			})
		}
	}
}

// filtrarPorTramo pone un tramo de fechas en los campos de sus ejes. false si no está en ninguno.
func (p *pivotSpec) filtrarPorTramo(t pivotDateFilter) bool {
	w := analisis.FiltroDeFechas{Op: "between", A: t.From, B: t.To}
	if t.From == t.To {
		w = analisis.FiltroDeFechas{Op: "on", A: t.From}
	}
	pasado := false
	for _, l := range [][]pivotFieldSpec{p.Rows, p.Cols} {
		for j := range l {
			if l[j].Field == t.Field && l[j].When == nil {
				l[j].When, pasado = &w, true
			}
		}
	}
	return pasado
}

// ---- ODF ----

// disenoOds es el `<table:data-pilot-layout-info>` de un campo de filas; vacío en el tabular sin
// filas en blanco, que es el de Calc.
func (p pivotSpec) disenoOds(orientacion string) string {
	if orientacion != "row" || p.Layout == "" && !p.Blank {
		return ""
	}
	modo := "tabular-layout"
	switch {
	case p.Layout != "" && p.SubtotalsTop:
		modo = "outline-subtotals-top"
	case p.Layout != "":
		modo = "outline-subtotals-bottom"
	}
	return `<table:data-pilot-layout-info table:layout-mode="` + modo + `" table:add-empty-lines="` + strconv.FormatBool(p.Blank) + `"/>`
}

// repetirOds es el atributo de LibreOffice para repetir los rótulos.
func (p pivotSpec) repetirOds(orientacion string) string {
	if orientacion != "row" || !p.Repeat || p.Layout == disenoCompacto {
		return ""
	}
	return ` xmlns:calcext="urn:org:documentfoundation:names:experimental:calc:xmlns:calcext:1.0" calcext:repeat-item-labels="true"`
}

// disenoDeOds lee el diseño del primer campo de filas.
func (p *pivotSpec) disenoDeOds(c campoOds) {
	if len(p.Rows) > 0 {
		return
	}
	p.Repeat = c.repite
	if c.diseno == nil {
		return
	}
	p.Blank = attrLocal(*c.diseno, "add-empty-lines") == "true"
	switch attrLocal(*c.diseno, "layout-mode") {
	case "outline-subtotals-top":
		p.Layout, p.SubtotalsTop = disenoEsquema, true
	case "outline-subtotals-bottom":
		p.Layout = disenoEsquema
	}
}

// fechasOds son los filtros por fecha de los campos, como condiciones del filtro del origen.
func (p pivotSpec) fechasOds(cond func(campo, valor int, op string) string) string {
	var b strings.Builder
	for _, f := range slices.Concat(p.Rows, p.Cols) {
		if f.When == nil {
			continue
		}
		op, desde, hasta := f.When.Op, f.When.A, f.When.B
		switch {
		case slices.Contains(analisis.PeriodosFiltro, op):
			desde, hasta = analisis.TramoDePeriodo(op, aspecto.SerialDeHoy())
			op = "between"
		case op != "between" && op != "notBetween":
			hasta = desde
		}
		antes := func(n int) string { return cond(f.Field, n, "<") }
		despues := func(n int) string { return cond(f.Field, n, ">=") }
		switch op {
		case "before":
			b.WriteString(antes(desde))
		case "beforeOn":
			b.WriteString(antes(desde + 1))
		case "after":
			b.WriteString(despues(desde + 1))
		case "afterOn":
			b.WriteString(despues(desde))
		case "notOn", "notBetween":
			b.WriteString(`<table:filter-or>` + antes(desde) + despues(hasta+1) + `</table:filter-or>`)
		default:
			b.WriteString(despues(desde) + antes(hasta+1))
		}
	}
	return b.String()
}
