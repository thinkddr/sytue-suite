// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// Lo que DAN las fórmulas, para escribirlo con ellas: quien abre el fichero sin calcular (una
// vista previa, un guion de Python, el móvil) lee ese valor, y sin él, un cero o nada.

// hojaCalculada es una hoja dentro del motor con el libro entero.
type hojaCalculada struct {
	eng  *formula.Engine
	hoja string // como la conoce el motor
}

// motorDeExportar es el motor del libro, si hay algo que calcular: una fórmula, un autofiltro
// con criterios o un gráfico que calcula lo que pinta.
func motorDeExportar(m *sheetModel) (*formula.Engine, []string) {
	if m.necesitaMotor() {
		return motorDelLibro(m)
	}
	for _, sd := range m.Sheets {
		for _, h := range sd.Cells {
			if esFormulaCruda(cellRaw(h)) {
				return motorDelLibro(m)
			}
		}
	}
	return motorParaFiltros(m)
}

// calculoDe es la hoja i dentro del motor, con las celdas que las tablas ponen al exportar (sus
// totales) y el modelo no tiene.
func calculoDe(eng *formula.Engine, hojas []string, i int, conTablas, sin sheetData) *hojaCalculada {
	if eng == nil {
		return nil
	}
	for ref, h := range conTablas.Cells {
		if h != sin.Cells[ref] {
			_ = eng.SetCell(hojas[i], ref, cellRaw(h))
		}
	}
	return &hojaCalculada{eng, hojas[i]}
}

// esFormulaCruda dice si el texto crudo de una celda es una fórmula, normal o de matriz («{=…}»).
func esFormulaCruda(raw string) bool {
	return len(raw) > 1 && raw[0] == '=' || strings.HasPrefix(raw, "{=") && strings.HasSuffix(raw, "}")
}

// calculada es lo que da una fórmula.
type calculada struct {
	valor formula.Value
	// matriz: hace algo elemento a elemento o da varias celdas, y cols y filas, cuántas.
	matriz      bool
	cols, filas int
	texto       string // como se ve
}

// calcular apunta en cada fórmula lo que da y añade las celdas que derrama, que en el fichero
// van con su valor. Las celdas entran y salen ordenadas.
func (k *hojaCalculada) calcular(sd sheetData, cells []cellVal) []cellVal {
	if k == nil || k.eng == nil {
		return cells
	}
	donde := map[string]int{}
	for i := range cells {
		donde[cells[i].ref] = i
	}
	n := len(cells)
	for i := range n {
		c := &cells[i]
		if !c.isForm {
			continue
		}
		c.da = k.valorDe(sd, c.ref)
		c.da.cols, c.da.filas, c.da.matriz = k.eng.Extension(k.hoja, c.col-1, c.row-1)
		c.da.matriz = c.da.matriz || c.cse || c.da.valor == formula.Value(formula.ErrSpill)
		for f := range c.da.filas {
			for co := range c.da.cols {
				if f == 0 && co == 0 {
					continue
				}
				ref := A1Ref(c.row+f, c.col+co)
				j, hay := donde[ref]
				if !hay {
					j = len(cells)
					cells = append(cells, cellVal{ref: ref, row: c.row + f, col: c.col + co})
					c = &cells[i] // append puede haberlas movido
				}
				cells[j].soloFormato = false
				if fm, ok := sd.Formats[ref]; ok {
					cells[j].fmt = &fm
				}
				cells[j].da = k.valorDe(sd, ref)
				cells[j].derramada = true
			}
		}
	}
	if len(cells) > n {
		slices.SortFunc(cells, porPosicion)
	}
	return cells
}

func porPosicion(a, b cellVal) int {
	if a.row != b.row {
		return a.row - b.row
	}
	return a.col - b.col
}

func (k *hojaCalculada) valorDe(sd sheetData, ref string) *calculada {
	v, _ := k.eng.GetValue(k.hoja, ref)
	return &calculada{valor: v, texto: textoVisto(v, sd.Formats[ref])}
}

// textoVisto es un valor calculado como se ve en su celda.
func textoVisto(v formula.Value, f numFmtSpec) string {
	t, _ := textoYTinta(v, f)
	return t
}

// textoYTinta es textoVisto con el color que le pone su máscara (`[Rojo]`), o "".
func textoYTinta(v formula.Value, f numFmtSpec) (texto, color string) {
	if n, ok := v.(float64); ok && f.ID != "" && f.ID != "general" {
		return numfmt.Aplicar(f.ID, fmtDecimals(f), f.Mask, n)
	}
	return formula.Display(v), ""
}

// valorXlsx es el tipo (`t`) y el valor (`<v>`) de lo que da una fórmula.
func (d *calculada) valorXlsx() (tipo, v string) {
	if d == nil {
		return "", ""
	}
	switch x := d.valor.(type) {
	case float64:
		return "", `<v>` + strconv.FormatFloat(x, 'g', 17, 64) + `</v>`
	case bool:
		return ` t="b"`, `<v>` + unoOCero(x) + `</v>`
	case formula.Error:
		if x == formula.ErrCirc { // no es un error de Excel, que en una circular da 0
			return "", `<v>0</v>`
		}
		return ` t="e"`, `<v>` + xmlEscape(string(x)) + `</v>`
	case string:
		return ` t="str"`, `<v>` + xmlEscape(conEscapesOOXML(x)) + `</v>`
	}
	return "", ""
}

// formulaEnXlsx es el `<f>` de una fórmula y el atributo `cm` de su celda, que marca las
// matrices dinámicas (metadata.xml): sin él, Excel la abre como de matriz clásica, y sin
// `t="array"`, leyendo un solo valor de cada rango.
func (k *hojaCalculada) formulaEnXlsx(c cellVal, tabla string) (cm, f string) {
	if c.da == nil {
		return "", `<f>` + xmlEscape(formulaXlsx(c.formula, tabla)) + `</f>`
	}
	if !c.da.matriz {
		sin := k.eng.SinArrobas(k.hoja, c.col-1, c.row-1, "="+c.formula)
		return "", `<f>` + xmlEscape(formulaXlsx(sin[1:], tabla)) + `</f>`
	}
	ref := rango{c1: c.col, r1: c.row, c2: c.col + c.da.cols - 1, r2: c.row + c.da.filas - 1}.a1()
	if !c.cse {
		cm = ` cm="1"`
	}
	return cm, `<f t="array" ref="` + ref + `">` + xmlEscape(formulaXlsx(c.formula, tabla)) + `</f>`
}

// metadatosXlsx es xl/metadata.xml: el `cm="1"` de una celda dice que su matriz es dinámica.
const metadatosXlsx = xmlHeader +
	`<metadata xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:xda="http://schemas.microsoft.com/office/spreadsheetml/2017/dynamicarray">` +
	`<metadataTypes count="1"><metadataType name="XLDAPR" minSupportedVersion="120000" copy="1" pasteAll="1" pasteValues="1" merge="1" splitFirst="1" ` +
	`rowColShift="1" clearFormats="1" clearComments="1" assign="1" coerce="1" cellMeta="1"/></metadataTypes>` +
	`<futureMetadata name="XLDAPR" count="1"><bk><extLst><ext uri="{bdbb8cdc-fa1e-496e-a857-3c3f30c029c3}">` +
	`<xda:dynamicArrayProperties fDynamic="1" fCollapsed="0"/></ext></extLst></bk></futureMetadata>` +
	`<cellMetadata count="1"><bk><rc t="1" v="0"/></bk></cellMetadata></metadata>`

// tablaDe es el nombre de la tabla en la que cae una celda, o "".
func tablaDe(sd sheetData, fila, col int) string {
	for _, t := range sd.Tables {
		if r, ok := leerRango(t.Range); ok && fila >= r.r1 && fila <= r.r2 && col >= r.c1 && col <= r.c2 {
			return t.Name
		}
	}
	return ""
}

// valorODS son los atributos de tipo y valor de una celda de ODF con lo que da su fórmula, y su
// texto.
func (d *calculada) valorODS(f *numFmtSpec) (attrs, texto string) {
	switch x := d.valor.(type) {
	case float64:
		v := strconv.FormatFloat(x, 'g', 17, 64)
		switch {
		case f != nil && f.ID == "percent", f != nil && f.ID == "custom" && formula.ClaseDeMascara(f.Mask) == "porcentaje":
			return ` office:value-type="percentage" office:value="` + v + `"`, d.texto
		case f != nil && f.ID == "date":
			if dia, ok := fechaODS(x); ok {
				return ` office:value-type="date" office:date-value="` + dia + `"`, d.texto
			}
		}
		return ` office:value-type="float" office:value="` + v + `"`, d.texto
	case bool:
		return ` office:value-type="boolean" office:boolean-value="` + strconv.FormatBool(x) + `"`, d.texto
	case formula.Error:
		return ` office:value-type="string" office:string-value="" calcext:value-type="error"`, d.texto
	}
	return ` office:value-type="string"`, d.texto
}

// formulaEnODS son los atributos de la fórmula de una celda de ODF.
func (k *hojaCalculada) formulaEnODS(c cellVal) string {
	f := "=" + c.formula
	if k == nil || k.eng == nil || c.da == nil {
		return ` table:formula="` + xmlEscape(a1FormulaToODF(c.formula)) + `"`
	}
	matriz := ""
	if c.da.matriz {
		matriz = ` table:number-matrix-columns-spanned="` + strconv.Itoa(c.da.cols) + `" table:number-matrix-rows-spanned="` + strconv.Itoa(c.da.filas) + `"`
	} else {
		f = k.eng.SinArrobas(k.hoja, c.col-1, c.row-1, f)
	}
	f = k.eng.ConRangos(k.hoja, c.col-1, c.row-1, f)
	return matriz + ` table:formula="` + xmlEscape(a1FormulaToODF(f[1:])) + `"`
}

// matricesLeidas son las fórmulas de una hoja leída que hay que mirar con el libro entero.
type matricesLeidas struct {
	// sueltas son las que no van marcadas como matriz y podrían dar varias celdas aquí.
	sueltas []string
	// valores son, de las celdas que cubre una matriz, lo que daban: si la fórmula no las
	// cubre aquí, se quedan con él.
	valores map[string]string
}

func (sd *sheetData) mirarSuelta(ref, f string) {
	if !formula.PideMatriz(f) {
		return
	}
	if sd.matrices == nil {
		sd.matrices = &matricesLeidas{}
	}
	sd.matrices.sueltas = append(sd.matrices.sueltas, ref)
}

func (sd *sheetData) cubierta(ref, celda string) {
	if sd.matrices == nil {
		sd.matrices = &matricesLeidas{}
	}
	if sd.matrices.valores == nil {
		sd.matrices.valores = map[string]string{}
	}
	sd.matrices.valores[ref] = celda
}

// ajustarMatrices deja cada fórmula leída dando las mismas celdas que en su fichero.
func ajustarMatrices(m *sheetModel) {
	hay := false
	for i := range m.Sheets {
		hay = hay || m.Sheets[i].matrices != nil
	}
	if !hay {
		return
	}
	eng, nombres := motorDelLibro(m)
	for i := range m.Sheets {
		sd := &m.Sheets[i]
		if sd.matrices == nil {
			continue
		}
		for _, ref := range sd.matrices.sueltas {
			fila, col, ok := ParseA1(ref)
			antes := cellRaw(sd.Cells[ref])
			if !ok || !strings.HasPrefix(antes, "=") {
				continue
			}
			if f := eng.SinMatriz(nombres[i], col-1, fila-1, antes); f != antes {
				sd.Cells[ref] = strings.Replace(sd.Cells[ref], escaparCelda(antes), escaparCelda(f), 1)
			}
		}
		for ref, celda := range sd.matrices.valores {
			if v, _ := eng.GetValue(nombres[i], ref); v == nil || v == formula.Value("") || v == formula.Value(formula.Vacia{}) {
				sd.Cells[ref] = celda
			}
		}
		sd.matrices = nil
	}
}
