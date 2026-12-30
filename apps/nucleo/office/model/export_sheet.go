// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"html"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Exportadores de HOJA DE CÁLCULO (xlsx/ods) a partir del modelo doc:sheet del
// editor (SheetModel: hojas, celdas HTML, formatos de número). Cada celda se
// clasifica en número / fórmula / texto y se mapea con FIDELIDAD: valores
// tipados, fórmulas (<f> en OOXML, table:formula en ODF) y formatos de número
// (styles.xml en OOXML, estilos de datos en ODF). Obra original de Sytue sobre
// ECMA-376 (SpreadsheetML) y OASIS ODF.

// --- Modelo doc:sheet (espejo de packages/office/src/editor/types.ts) ---

type sheetModel struct {
	Active int         `json:"active"`
	Sheets []sheetData `json:"sheets"`
	// Names son los nombres definidos del libro (sheet_nombres.go).
	Names []definedName `json:"names,omitempty"`
	// Protect es la protección de estructura del libro (proteccion_fichero.go).
	Protect json.RawMessage `json:"protect,omitempty"`
	// Lost es lo que traía el fichero y no se guarda (sheet_vista.go).
	Lost []string `json:"lost,omitempty"`
	// Macros: el fichero del que salió las tiene, y se le devuelven al guardar en él
	// (macros_xlsm.go). CodeName es cómo se llama el libro en su código.
	Macros   bool   `json:"macros,omitempty"`
	CodeName string `json:"codeName,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// indiceTabla es, por hoja, su posición entre las `table:table` de un .ods leído (las hojas
	// de escenario no son hojas del editor y se saltan).
	indiceTabla []int
}

type sheetData struct {
	Name string `json:"name"`
	// CodeName es cómo se llama la hoja en el código de las macros de su fichero (macros_xlsm.go).
	CodeName string                `json:"codeName,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Cells    map[string]string     `json:"cells"`
	Formats  map[string]numFmtSpec `json:"formats"`
	// TabColor es el color de la pestaña de la hoja (#RRGGBB); vacío = sin color.
	TabColor string `json:"tabColor,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Hidden es una hoja oculta; HideGrid y HideHeadings esconden su cuadrícula y sus
	// encabezados de fila y columna.
	Hidden       bool `json:"hidden,omitempty"`
	HideGrid     bool `json:"hideGrid,omitempty"`     //nolint:tagliatelle // el nombre lo fija la web
	HideHeadings bool `json:"hideHeadings,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	// Watches son las celdas de la ventana de inspección (sheet_vista.go).
	Watches []string `json:"watches,omitempty"`
	// Freeze son sus filas y columnas inmovilizadas (sheet_vista.go).
	Freeze *paneles `json:"freeze,omitempty"`
	// Split es la ventana dividida (sheet_vista.go); con algo inmovilizado no cuenta.
	Split *analisis.Division `json:"split,omitempty"`
	// Print es cómo se imprime (sheet_impresion.go).
	Print *impresionHoja `json:"print,omitempty"`
	// anclasHoja es la identidad de la hoja, de sus filas y de sus columnas (sheet_notas.go).
	anclasHoja
	objetosHoja
	formatoHoja
	proteccionHoja
	// Pivots son las tablas dinámicas (export_pivot.go).
	Pivots []pivotSpec `json:"pivots,omitempty"`
	// Forma es la marca para las apps nativas sin actualizar (forma.go).
	Forma int `json:"forma,omitempty"`
	// AutoFilter es el autofiltro con sus condiciones (sheet_filtro.go).
	AutoFilter *sheetAutoFilter `json:"autofilter,omitempty"`
	// filtro es el autofiltro ya evaluado, solo al exportar a .xlsx.
	filtro *filtroCalculado
	// escenarioODS es lo que dice el `table:scenario` de una hoja de escenario de ODF leída.
	escenarioODS *escenarioODS
	// recortada: al leerla para un libro recortado, tenía más filas que el tope.
	recortada bool
	// notas son los comentarios de sus celdas: los leídos del fichero o los que se exportan
	// (sheet_notas.go).
	notas []notaCelda
	// segXlsx son sus segmentadores tal como salen a Excel, solo al exportar a .xlsx
	// (export_sheet_segmentadores.go).
	segXlsx []segmentadorXlsx
	escXlsx []escalaXlsx // y sus escalas de tiempo (sheet_escalas.go)
	// calculo es la hoja dentro del motor, solo al exportar (formulas_calculo.go).
	calculo *hojaCalculada
	// otraHoja es otra del libro, con su cálculo, solo al exportar (sheet_graficos_ex.go).
	otraHoja func(nombre string) (sheetData, bool)
	// matrices es lo que falta por mirar de sus fórmulas, solo al importar.
	matrices *matricesLeidas
	// papel es lo que la hoja de un .xlsx dice de su impresión, solo al importar.
	papel *papelXlsx
	// titulos son las filas y columnas de cabecera de un .ods, solo al importar.
	titulos rangoEditable
	// saltosFilas y saltosCols son los saltos de página de un .ods, solo al importar.
	saltosFilas, saltosCols []int
}

// primeraVisible es la hoja que se abre: la activa, o la primera sin ocultar.
func (m *sheetModel) primeraVisible() int {
	if m.Active >= 0 && m.Active < len(m.Sheets) && !m.Sheets[m.Active].Hidden {
		return m.Active
	}
	return max(slices.IndexFunc(m.Sheets, func(s sheetData) bool { return !s.Hidden }), 0)
}

// mostrarAlguna deja a la vista la primera hoja de un libro que las trae todas ocultas, y
// activa una visible.
func (m *sheetModel) mostrarAlguna() {
	if !slices.ContainsFunc(m.Sheets, func(s sheetData) bool { return !s.Hidden }) && len(m.Sheets) > 0 {
		m.Sheets[0].Hidden = false
	}
	m.Active = m.primeraVisible()
}

type numFmtSpec struct {
	ID       string `json:"id"`
	Decimals *int   `json:"decimals"`
	Mask     string `json:"mask"` // solo con id "custom"
}

// sheetModelOf obtiene el SheetModel del registro doc:sheet (JSON.stringify en
// una cadena LWW). Si no existe, reconstruye un modelo desde los registros de
// celda "cell:<hoja>!<f>:<c>" (representación CRDT de bajo nivel / compat tests).
func sheetModelOf(s *State) *sheetModel {
	if raw := s.ContentString("doc:sheet"); raw != "" {
		var m sheetModel
		if json.Unmarshal([]byte(raw), &m) == nil && len(m.Sheets) > 0 {
			return &m
		}
	}
	return sheetModelFromRegisters(s)
}

// sheetModelFromRegisters agrupa los registros LWW de celda por hoja.
func sheetModelFromRegisters(s *State) *sheetModel {
	bySheet := map[string]map[string]string{}
	var order []string
	for k, r := range s.Registers {
		sheet, row, col, ok := ParseCellKey(k)
		if !ok {
			continue
		}
		var v any
		_ = json.Unmarshal(r.Value, &v)
		if _, seen := bySheet[sheet]; !seen {
			bySheet[sheet] = map[string]string{}
			order = append(order, sheet)
		}
		bySheet[sheet][A1Ref(row, col)] = html.EscapeString(anyToString(v))
	}
	if len(order) == 0 {
		return nil
	}
	sort.Strings(order)
	m := &sheetModel{}
	for _, name := range order {
		m.Sheets = append(m.Sheets, sheetData{Name: name, Cells: bySheet[name]})
	}
	return m
}

func anyToString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "TRUE"
		}
		return "FALSE"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// --- Clasificación de celda ---

type cellVal struct {
	ref     string // A1
	row     int
	col     int
	raw     string      // texto crudo (sin HTML)
	fmt     *numFmtSpec // formato de número (o nil)
	isNum   bool
	isForm  bool
	isBool  bool   // VERDADERO o FALSO, que es lo que ve el motor en «TRUE» y «FALSE»
	numText string // representación numérica canónica (si isNum)
	formula string // expresión sin '=' (si isForm)
	cse     bool   // de matriz clásica, «{=…}»
	// da es lo que da la fórmula, y derramada, que lo que da es de la de otra celda.
	da        *calculada
	derramada bool
	// soloMarco es una celda vacía que solo existe para colgar el marco de un gráfico.
	soloMarco bool
	// soloFormato es una celda vacía que solo existe por su estilo (un relleno, un borde).
	soloFormato bool
	// validacion es el nombre de la validación de ODF que cubre la celda.
	validacion string
	// cubierta es una celda tapada por una combinada (ODF: `table:covered-table-cell`) y span, el
	// rango que combina un ancla.
	cubierta bool
	span     *rango
	// estilo, negrita, cursiva y alinear son el formato visual de la celda: lo primero del
	// mapa `styles` de la hoja, y lo demás del HTML de la propia celda.
	estilo           cellStyle
	negrita, cursiva bool
	alinear          string
	// tramos son las partes de su texto con otra letra, si las lleva (sheet_tramos.go).
	tramos []formula.TramoCelda
}

// stripHTML reduce el HTML de una celda a su texto en una línea y sin blancos en los extremos,
// que es lo que se compara con un nombre (el de una columna de tabla).
func stripHTML(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(formula.TextoDeLiteral(textoDeCelda(s)), "\n", " "))
}

// textoDeCelda es el texto de una celda tal como se ve: con sus saltos de línea y sus espacios.
func textoDeCelda(s string) string {
	return html.UnescapeString(reAnyTag.ReplaceAllString(reLineBreak.ReplaceAllString(s, "\n"), ""))
}

// classifyCell dice qué hay en una celda —fórmula, número, booleano o texto— igual que el
// motor de fórmulas, que es quien lo decide en el editor.
func classifyCell(ref, cellHTML string, fmtSpec *numFmtSpec) cellVal {
	row, col, _ := ParseA1(ref)
	c := cellVal{ref: ref, row: row, col: col, raw: textoDeCelda(cellHTML), fmt: fmtSpec}
	if f, ok := strings.CutPrefix(c.raw, "="); ok && strings.TrimSpace(f) != "" {
		c.isForm, c.formula = true, f
		return c
	}
	if esFormulaCruda(c.raw) {
		c.isForm, c.cse, c.formula = true, true, c.raw[2:len(c.raw)-1]
		return c
	}
	switch v := formula.ValorLiteral(c.raw).(type) {
	case float64:
		c.numero(v)
	case bool:
		c.isBool = true
	case string:
		c.raw = v // sin el apóstrofo que lo fuerza a ser texto
		if strings.TrimSpace(v) == "" {
			c.raw = "" // en blanco, como para el editor
		}
	}
	return c
}

// numero apunta el número de una celda. Lo que se ve en ella y un número no sabe decir pasa al
// formato: los ceros de «007» y el «%» de «5%».
func (c *cellVal) numero(v float64) {
	t := strings.TrimSpace(c.raw)
	general := c.fmt == nil || c.fmt.ID == "general"
	switch {
	case general && esCifrasDeMas(t):
		return // una tarjeta o una cuenta: como número perdería las últimas cifras
	case general && strings.HasSuffix(t, "%"):
		c.fmt = &numFmtSpec{ID: "percent", Decimals: new(min(max(len(t)-2-strings.IndexByte(t+".", '.'), 0), 8))}
	case general && len(t) > 1 && t[0] == '0' && strings.Trim(t, "0123456789") == "":
		c.fmt = &numFmtSpec{ID: "custom", Mask: strings.Repeat("0", min(len(t), maxMascara))}
	}
	c.isNum = true
	c.numText = strconv.FormatFloat(v, 'f', -1, 64)
}

// esCifrasDeMas dice si son más cifras de las que guarda un número.
func esCifrasDeMas(t string) bool {
	if len(t) < 16 || strings.Trim(t, "0123456789") != "" {
		return false
	}
	n, _ := strconv.ParseFloat(t, 64)
	return strconv.FormatFloat(n, 'f', -1, 64) != strings.TrimLeft(t, "0")
}

// sortedCells devuelve las celdas no vacías de una hoja ordenadas por fila/col.
func sortedCells(sd sheetData) []cellVal {
	out := make([]cellVal, 0, len(sd.Cells))
	for ref, cellHTML := range sd.Cells {
		row, col, ok := ParseA1(ref)
		if !ok {
			continue
		}
		var fmtp *numFmtSpec
		if f, ok := sd.Formats[ref]; ok {
			fc := f
			fmtp = &fc
		}
		c := classifyCell(ref, cellHTML, fmtp)
		c.row, c.col = row, col
		if c.raw == "" {
			continue
		}
		partes := formula.LeerCelda(cellHTML)
		c.negrita, c.cursiva, c.alinear = partes.Negrita, partes.Cursiva, partes.Alinear
		c.estilo = sd.Styles[ref]
		c.conTramos(cellHTML)
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].row != out[j].row {
			return out[i].row < out[j].row
		}
		return out[i].col < out[j].col
	})
	return out
}

// --- OOXML: xlsx ---

func buildXlsx(s *State) ([]byte, error) { return buildXlsxComentado(s, nil) }

// buildXlsxComentado es buildXlsx con los comentarios del libro, que salen como notas de sus
// celdas (sheet_notas.go).
func buildXlsxComentado(s *State, comments []Comment) ([]byte, error) {
	model := sheetModelOf(s)
	if model == nil || len(model.Sheets) == 0 {
		model = &sheetModel{Sheets: []sheetData{{Name: "Hoja1", Cells: map[string]string{}}}}
	}
	model.listasAparte()
	notas := notasDeComentarios(model, comments, true)

	styles := newXlsxStyles()
	files := map[string]string{
		"[Content_Types].xml": "",
		"_rels/.rels":         relsRootWorkbook,
	}

	var sheetsXML, wbRels strings.Builder
	var overrides, basesDeFiltro strings.Builder
	var cuenta contadorObjetos
	hojas := make([]string, len(model.Sheets))
	eng, nombresHoja := motorDeExportar(model)
	visible := model.primeraVisible()
	model.codigosUnicos()
	// Las dinámicas que salen, con su caché, y los segmentadores que las citan a ellas o a
	// una tabla (export_sheet_segmentadores.go).
	pivotes := planDePivotes(model)
	segmentadores := planSegmentadores(model, pivotes)
	escalas := planEscalas(model, pivotes)
	for i, sd := range model.Sheets {
		sd.sanearEsquema()
		sd.Print = sd.Print.sana()
		if notas != nil {
			sd.notas = notas[i]
		}
		sd.segXlsx, sd.escXlsx = segmentadores[i], escalas[i]
		n := i + 1
		part := "xl/worksheets/sheet" + strconv.Itoa(n) + ".xml"
		name := sd.Name
		if name == "" {
			name = "Hoja" + strconv.Itoa(n)
		}
		hojas[i] = name
		// Las tablas, los minigráficos, los gráficos y las segmentaciones (ver
		// export_sheet_objetos.go): sus partes, sus relaciones y su cola en la hoja.
		if sd.AutoFilter != nil {
			nombreMotor := name // el motor conoce la hoja por el nombre con el que se cargó
			if eng != nil {
				nombreMotor = nombresHoja[i]
			}
			sd.filtro = calcularFiltro(sd.AutoFilter, sd, eng, nombreMotor, filasDeTotales(sd)).conColores(sd.AutoFilter, styles)
		}
		conTablas := sd
		conTablas.Cells = celdasConTablas(sd, false)
		sd.calculo = calculoDe(eng, nombresHoja, i, conTablas, model.Sheets[i])
		sd.otraHoja = model.hojaConCalculo(eng, nombresHoja, false)
		obj := objetosXlsx(sd, name, &cuenta)
		sd.Cells = conTablas.Cells
		filtroHoja := autoFilterHoja(sd)
		if filtroHoja != "" {
			basesDeFiltro.WriteString(baseDeFiltroXlsx(i, name, sd.filtro.ref))
		}
		basesDeFiltro.WriteString(sd.Print.nombresImpresionXlsx(i, name))
		// La protección va justo tras los datos y antes de los escenarios y del autofiltro, en el
		// orden del esquema.
		proteccion := sheetProtectionXlsx(sd.Protect)
		files[part] = strings.Replace(xlsxSheet(sd, styles), `</sheetData></worksheet>`, `</sheetData>`+proteccion+escenariosXlsx(sd)+filtroHoja+formatoHojaXlsx(sd, styles)+sd.Print.paginaXlsx()+sd.Print.encabezadoXlsx()+sd.Print.saltosXlsx()+vigiladasXlsx(sd.Watches)+obj.colaHoja.String()+`</worksheet>`, 1)
		maps.Copy(files, obj.partes)
		for _, o := range obj.overrides {
			overrides.WriteString(o)
		}
		if len(obj.rels) > 0 {
			files["xl/worksheets/_rels/sheet"+strconv.Itoa(n)+".xml.rels"] = xmlHeader +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + strings.Join(obj.rels, "") + `</Relationships>`
		}
		oculta := ""
		if sd.Hidden && i != visible {
			oculta = ` state="hidden"`
		}
		sheetsXML.WriteString(`<sheet name="` + xmlEscape(name) + `" sheetId="` + strconv.Itoa(n) + `"` + oculta +
			` r:id="rId` + strconv.Itoa(n) + `"/>`)
		wbRels.WriteString(`<Relationship Id="rId` + strconv.Itoa(n) +
			`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet` +
			strconv.Itoa(n) + `.xml"/>`)
		overrides.WriteString(`<Override PartName="/` + part +
			`" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`)
	}
	stylesRel := "rId" + strconv.Itoa(len(model.Sheets)+1)
	if len(cuenta.personas.nombres) > 0 {
		// Los autores de los hilos (sheet_notas.go) cuelgan del libro.
		files["xl/persons/person.xml"] = cuenta.personas.xml()
		wbRels.WriteString(`<Relationship Id="rIdPersonas" Type="` + relPersonasXlsx + `" Target="persons/person.xml"/>`)
		overrides.WriteString(`<Override PartName="/xl/persons/person.xml" ContentType="` + ctPersonasXlsx + `"/>`)
	}

	files["xl/workbook.xml"] = xmlHeader +
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		libroDeMacrosXlsx(model.CodeName) +
		workbookProtectionXlsx(model.Protect) +
		vistaLibroXlsx(visible) +
		`<sheets>` + sheetsXML.String() + `</sheets>` + nombresXlsx(model.Names, hojas, basesDeFiltro.String()) +
		`<calcPr calcId="0" fullCalcOnLoad="1"/></workbook>`

	files["xl/styles.xml"] = styles.xml()
	if styles.dinamicas {
		files["xl/metadata.xml"] = metadatosXlsx
		wbRels.WriteString(`<Relationship Id="rIdMetadatos" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sheetMetadata" Target="metadata.xml"/>`)
		overrides.WriteString(`<Override PartName="/xl/metadata.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheetMetadata+xml"/>`)
	}

	files["xl/_rels/workbook.xml.rels"] = xmlHeader +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		wbRels.String() +
		`<Relationship Id="` + stylesRel + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`</Relationships>`

	files["[Content_Types].xml"] = xmlHeader +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
		overrides.String() +
		`</Types>`

	addXlsxPivots(files, pivotes, camposSegmentados(segmentadores))
	cachesSegmentadoresXlsx(files, segmentadores)
	cachesEscalasXlsx(files, escalas)
	return zipPackage(files)
}

// propiedadesHojaXlsx es el `sheetPr` con el color de la pestaña, el lado de los resúmenes y el
// ajuste a página (va antes que todo lo demás de la hoja).
func propiedadesHojaXlsx(sd sheetData) string {
	x := ""
	if c := colorHex(sd.TabColor); c != "" {
		x = `<tabColor rgb="` + argb(c) + `"/>`
	}
	codigo := atributoCodigo(sd.CodeName)
	if x += ladoResumenXlsx(sd.Summary) + sd.Print.ajusteXlsx(); x == "" && codigo == "" {
		return ""
	}
	return `<sheetPr` + codigo + `>` + x + `</sheetPr>`
}

// vistaLibroXlsx dice qué hoja se abre: sin ella Excel abre la primera, que puede estar oculta.
func vistaLibroXlsx(activa int) string {
	if activa <= 0 {
		return ""
	}
	return `<bookViews><workbookView activeTab="` + strconv.Itoa(activa) + `"/></bookViews>`
}

func xlsxSheet(sd sheetData, styles *xlsxStyles) string {
	var rows strings.Builder
	cells := celdasConFormato(sd)
	altos := filasExtra(sd)
	i, k := 0, 0 // la celda y la fila vacía por las que se va
	for i < len(cells) || k < len(altos) {
		fila := maxFilasHoja + 1
		if i < len(cells) {
			fila = cells[i].row
		}
		if k < len(altos) && altos[k] < fila {
			fila = altos[k]
		}
		rows.WriteString(`<row r="` + strconv.Itoa(fila) + `"` + altoFilaXlsx(sd, fila) + atributosFilaXlsx(sd, fila) + `>`)
		for ; i < len(cells) && cells[i].row == fila; i++ {
			rows.WriteString(xlsxCell(sd, cells[i], styles))
		}
		rows.WriteString(`</row>`)
		for k < len(altos) && altos[k] <= fila {
			k++
		}
	}
	// La rejilla de serie de Calcus (96 × 24 px) es la que declara el libro: lo que no dice
	// su medida se ve igual en Excel que en el editor.
	return xmlHeader +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		propiedadesHojaXlsx(sd) + vistaHojaXlsx(sd) + `<sheetFormatPr defaultColWidth="` + strconv.FormatFloat(anchoExcel(anchoSeriePx), 'f', -1, 64) +
		`" defaultRowHeight="` + strconv.FormatFloat(altoSeriePx*0.75, 'f', -1, 64) + `" customHeight="1"` + niveles(sd) + `/>` +
		colsXlsx(sd) + `<sheetData>` + rows.String() + `</sheetData></worksheet>`
}

func xlsxCell(sd sheetData, c cellVal, styles *xlsxStyles) string {
	sAttr := ""
	if idx := styles.xfFor(c); idx != 0 {
		sAttr = ` s="` + strconv.Itoa(idx) + `"`
	}
	ref := ` r="` + xmlEscape(c.ref) + `"`
	switch {
	case c.soloFormato:
		return `<c` + ref + sAttr + `/>`
	case c.derramada:
		tipo, v := c.da.valorXlsx()
		return `<c` + ref + sAttr + tipo + `>` + v + `</c>`
	case c.isForm:
		// Excel la recalcula al abrir (calcPr fullCalcOnLoad="1"); el valor es para los demás.
		cm, f := sd.calculo.formulaEnXlsx(c, tablaDe(sd, c.row, c.col))
		styles.dinamicas = styles.dinamicas || cm != ""
		tipo, v := c.da.valorXlsx()
		return `<c` + ref + sAttr + tipo + cm + `>` + f + v + `</c>`
	case c.isNum:
		return `<c` + ref + sAttr + `><v>` + c.numText + `</v></c>`
	case c.isBool:
		return `<c` + ref + sAttr + ` t="b"><v>` + unoOCero(strings.EqualFold(c.raw, "TRUE")) + `</v></c>`
	default:
		return `<c` + ref + sAttr + ` t="inlineStr"><is>` + cadenaXlsx(c) + `</is></c>`
	}
}

// conEscapesOOXML escribe un «_x0041_» de verdad de modo que no se lea como la letra que
// nombra (ver sinEscapesOOXML).
func conEscapesOOXML(s string) string {
	if !strings.Contains(s, "_x") {
		return s
	}
	return reEscapeOOXML.ReplaceAllString(s, "_x005F_x${1}_")
}

// defaultDecimals refleja los presets del editor (sheets/format.ts).
func fmtDecimals(spec numFmtSpec) int {
	if spec.Decimals != nil {
		d := min(max(*spec.Decimals, 0), 8)
		return d
	}
	switch spec.ID {
	case "number", "thousands", "currency":
		return 2
	default: // percent, date, general
		return 0
	}
}

func decZeros(d int) string {
	if d > 0 {
		return "." + strings.Repeat("0", d)
	}
	return ""
}

// ooxmlNumFmtCode traduce el preset del editor al código de formato ECMA-376
// (convención es-ES: € tras el número, fecha dd/mm/yyyy). "" = General (sin estilo).
func ooxmlNumFmtCode(spec numFmtSpec) string {
	d := fmtDecimals(spec)
	switch spec.ID {
	case "number":
		return "0" + decZeros(d)
	case "thousands":
		return "#,##0" + decZeros(d)
	case "currency":
		return "#,##0" + decZeros(d) + `" €"`
	case "percent":
		return "0" + decZeros(d) + "%"
	case "date":
		return "dd/mm/yyyy"
	case "custom":
		return spec.Mask
	default:
		return ""
	}
}

// --- ODF: ods ---

// odsBody devuelve (estilos automáticos, cuerpo, styles.xml) de la hoja para content.xml, y los
// objetos incrustados (los gráficos) que van en el paquete.
// odsBody es el cuerpo de un .ods; los comentarios del libro salen como la nota
// (office:annotation) de sus celdas (sheet_notas.go).
func odsBody(s *State, comments []Comment) (string, string, string, map[string][]byte) {
	model := sheetModelOf(s)
	if model == nil || len(model.Sheets) == 0 {
		model = &sheetModel{Sheets: []sheetData{{Name: "Hoja1", Cells: map[string]string{}}}}
	}
	notas := notasDeComentarios(model, comments, false)
	styles := newOdsStyles()
	validaciones := &validacionesODS{}
	media := map[string][]byte{}
	eng, nombresHoja := motorDeExportar(model)
	visible := model.primeraVisible()
	nombresUsados := map[string]bool{} // los de todas las hojas, para que un escenario no repita ninguno
	for i, sd := range model.Sheets {
		n := sd.Name
		if n == "" {
			n = "Hoja" + strconv.Itoa(i+1)
		}
		nombresUsados[strings.ToLower(n)] = true
	}
	objetos := 0
	var body strings.Builder
	primera := ""
	for i, sd := range model.Sheets {
		sd.sanearEsquema()
		sd.Print = sd.Print.sana()
		if notas != nil {
			sd.notas = notas[i]
		}
		name := sd.Name
		if name == "" {
			name = "Hoja" + strconv.Itoa(i+1)
		}
		if i == 0 {
			primera = name
		}
		// Los objetos de la hoja (export_ods_objetos.go): los gráficos cuelgan de su
		// celda, y los minigráficos y las segmentaciones van al final de la tabla.
		if sd.AutoFilter != nil {
			nombreMotor := name
			if eng != nil {
				nombreMotor = nombresHoja[i]
			}
			sd.filtro = calcularFiltro(sd.AutoFilter, sd, eng, nombreMotor, filasDeTotales(sd))
			model.Sheets[i].filtro = sd.filtro
		}
		conTablas := sd
		conTablas.Cells = celdasConTablas(sd, true)
		sd.calculo = calculoDe(eng, nombresHoja, i, conTablas, model.Sheets[i])
		sd.otraHoja = model.hojaConCalculo(eng, nombresHoja, true)
		marcos := marcosODS(sd, name, &objetos, media, styles)
		sd.Cells = conTablas.Cells
		body.WriteString(`<table:table table:name="` + xmlEscape(name) + `"` + styles.atributoPestana(sd.TabColor, sd.Hidden && i != visible, styles.maestraDe(sd.Print)) + sd.Print.areaODS(name) + atributosTablaODS(sd.Protect) + `>`)
		odsTable(&body, sd, styles, marcos, validaciones.registrar(sd, name))
		body.WriteString(colaTablaODS(sd, name, styles) + nombresODS(model.Names, name, name) + `</table:table>`)
		hojasEscenarioODS(sd, nombresUsados, styles, &body)
	}
	// El esquema de ODF pide los nombres antes que los rangos de base de datos, y estos
	// antes que las tablas dinámicas.
	body.WriteString(nombresODS(model.Names, "", primera) + rangosODS(model.Sheets) + odsPivots(model) + `</office:spreadsheet>`)
	if ajustes := ajustesODS(model); ajustes != "" {
		media["settings.xml"] = []byte(ajustes)
	}
	if len(media) == 0 {
		media = nil
	}
	// Las validaciones van antes de las tablas, a las que sus celdas apuntan por nombre.
	return styles.defs.String(), `<office:spreadsheet` + atributosLibroODS(model.Protect) + `>` + calculoODS + validaciones.cabecera() + body.String(), styles.documentoEstilos(), media
}

// calculoODS dice con qué reglas se calcula el libro, que son las de Excel: ODF, si no se le
// dice, distingue mayúsculas al comparar y lee los criterios como expresiones regulares
// («b*» no encuentra nada).
const calculoODS = `<table:calculation-settings table:case-sensitive="false" table:automatic-find-labels="false" ` +
	`table:use-regular-expressions="false" table:use-wildcards="true"/>`

//nolint:gocognit,gocyclo // recorre filas, celdas, medidas y marcos a la vez en el orden en que ODF los pide
func odsTable(b *strings.Builder, sd sheetData, styles *odsStyles, marcos map[[2]int]string, validas map[string]string) {
	cells := celdasConFormato(sd)
	hay := map[string]bool{}
	for i := range cells {
		hay[cells[i].ref] = true
		cells[i].validacion = validas[cells[i].ref]
	}
	// Las celdas vacías que solo llevan una validación también se escriben.
	for ref, nombre := range validas {
		if row, col, ok := ParseA1(ref); ok && !hay[ref] {
			cells = append(cells, cellVal{ref: ref, row: row, col: col, soloFormato: true, validacion: nombre})
		}
	}
	// La nota de una celda va dentro de ella; la de una celda vacía la hace existir.
	notas := map[string]string{}
	for _, n := range sd.notas {
		notas[n.ref] = anotacionODS(n)
		row, col, ok := ParseA1(n.ref)
		if _, marco := marcos[[2]int{row, col}]; ok && !hay[n.ref] && validas[n.ref] == "" && !marco {
			hay[n.ref] = true
			cells = append(cells, cellVal{ref: n.ref, row: row, col: col, soloFormato: true})
		}
	}
	cells = combinarODS(cells, sanearCombinadas(sd.Merges))
	// Una celda que solo lleva el marco de un gráfico entra vacía en el recorrido; la que ya está, aunque
	// sea sin texto (con formato, una validación o tapada por una combinada), no.
	puestas := map[[2]int]bool{}
	for _, c := range cells {
		puestas[[2]int{c.row, c.col}] = true
	}
	for pos := range marcos {
		if !puestas[pos] {
			cells = append(cells, cellVal{ref: A1Ref(pos[0], pos[1]), row: pos[0], col: pos[1], soloMarco: true})
		}
	}
	slices.SortFunc(cells, func(a, b cellVal) int {
		if a.row != b.row {
			return a.row - b.row
		}
		return a.col - b.col
	})
	maxCol := 1
	for _, c := range cells {
		maxCol = max(maxCol, c.col)
	}
	for _, i := range medidasOrdenadas(sd.ColWidths, maxColumnasHoja) {
		maxCol = max(maxCol, i+1)
	}
	grupos := gruposAnidados(sd.RowGroups, maxFilasHoja)
	maxCol = max(maxCol, ultimaDe(gruposAnidados(sd.ColGroups, maxColumnasHoja)), ultimaOculta(sd.HiddenCols, maxColumnasHoja), sd.Print.titulosDe(true).c2, ultimoSalto(sd.Print.saltos(true)))
	pila := nuevaPilaODS(grupos, "table-row-group")
	titulos := titulosODS(sd.Print.titulosDe(false), grupos, "table-header-rows")
	saltos := sd.Print.saltos(false)
	cs := cortesDeSaltos(titulos.cortes(cortesOcultas(cortes(grupos), sd.HiddenRows)), saltos)
	finGrupos := max(ultimaDe(grupos), ultimaOculta(sd.HiddenRows, maxFilasHoja), titulos.fin, ultimoSalto(saltos))
	b.WriteString(columnasODS(sd, maxCol, styles))
	altos := filasConAlto(sd)
	i, k := 0, 0 // la celda y el alto por los que se va
	prevRow := 0
	vacias := func(desde, hasta int) { // filas vacías de serie, partidas donde cambia el esquema
		for _, t := range trozos(desde, hasta, cs) {
			titulos.avanzar(t[0], b, pila)
			b.WriteString(`<table:table-row table:style-name="` + styles.estiloFila(altoSeriePx, slices.Contains(saltos, t[0])) + `"` + colapsoODS(sd.RowGroups, sd.HiddenRows, t[0]-1) +
				` table:number-rows-repeated="` + strconv.Itoa(t[1]-t[0]+1) + `"/>`)
		}
	}
	for i < len(cells) || k < len(altos) {
		row := maxFilasHoja + 1
		if i < len(cells) {
			row = cells[i].row
		}
		if k < len(altos) && altos[k] < row {
			row = altos[k]
		}
		if row-prevRow > 1 {
			vacias(prevRow+1, row-1)
		}
		titulos.avanzar(row, b, pila)
		alto := altoSeriePx
		if px, ok := medidaValida(sd.RowHeights[strconv.Itoa(row-1)], maxAltoPx); ok {
			alto = px
		}
		b.WriteString(`<table:table-row table:style-name="` + styles.estiloFila(alto, slices.Contains(saltos, row)) + `"` + colapsoODS(sd.RowGroups, sd.HiddenRows, row-1) + filtradaODS(sd, row) + `>`)
		nextCol := 1
		for ; i < len(cells) && cells[i].row == row; i++ {
			if cells[i].col > nextCol {
				b.WriteString(`<table:table-cell table:number-columns-repeated="` + strconv.Itoa(cells[i].col-nextCol) + `"/>`)
			}
			celda := odsCell(sd, cells[i], styles)
			if m := marcos[[2]int{cells[i].row, cells[i].col}]; m != "" {
				celda = conMarcoODS(celda, m, cells[i].soloMarco)
			}
			b.WriteString(conAnotacionODS(celda, notas[cells[i].ref]))
			nextCol = cells[i].col + 1
		}
		b.WriteString(`</table:table-row>`)
		prevRow = row
		for k < len(altos) && altos[k] <= row {
			k++
		}
	}
	if finGrupos > prevRow {
		vacias(prevRow+1, finGrupos)
	}
	titulos.cerrar(b)
	pila.cerrar(b)
}

// conMarcoODS mete un marco dentro de su celda, delante de su texto, como lo escribe Calc.
func conMarcoODS(celda, marco string, sola bool) string {
	if sola {
		return `<table:table-cell>` + marco + `</table:table-cell>`
	}
	if vacia, ok := strings.CutSuffix(celda, `/>`); ok && strings.Count(celda, `<`) == 1 {
		nombre, _, _ := strings.Cut(vacia[1:], ` `)
		return vacia + `>` + marco + `</` + nombre + `>`
	}
	return strings.Replace(celda, `>`, `>`+marco, 1)
}

func odsCell(sd sheetData, c cellVal, styles *odsStyles) string {
	attrs := ""
	if name := styles.styleFor(c); name != "" {
		attrs = ` table:style-name="` + name + `"`
	}
	if c.validacion != "" {
		attrs += ` table:content-validation-name="` + c.validacion + `"`
	}
	if c.cubierta {
		return `<table:covered-table-cell/>`
	}
	if c.span != nil {
		attrs += ` table:number-columns-spanned="` + strconv.Itoa(c.span.c2-c.span.c1+1) + `" table:number-rows-spanned="` + strconv.Itoa(c.span.r2-c.span.r1+1) + `"`
	}
	switch {
	case c.soloFormato:
		return `<table:table-cell` + attrs + `/>`
	case c.derramada, c.isForm && c.da != nil:
		if c.isForm {
			attrs += sd.calculo.formulaEnODS(c)
		}
		valor, texto := c.da.valorODS(c.fmt)
		return `<table:table-cell` + attrs + valor + `>` + parrafosODS(texto) + `</table:table-cell>`
	case c.isForm:
		return `<table:table-cell` + attrs + sd.calculo.formulaEnODS(c) +
			` office:value-type="float" office:value="0"><text:p>` + xmlEscape(c.raw) + `</text:p></table:table-cell>`
	case c.isNum && c.fmt != nil && c.fmt.ID == "date":
		// Un día es una fecha de ODF (Calc la trata como tal); si el número no es un día, float.
		if n, err := strconv.ParseFloat(c.numText, 64); err == nil {
			if f, ok := fechaODS(n); ok {
				return `<table:table-cell` + attrs + ` office:value-type="date" office:date-value="` + f +
					`"><text:p>` + xmlEscape(c.raw) + `</text:p></table:table-cell>`
			}
		}
		return `<table:table-cell` + attrs + ` office:value-type="float" office:value="` + c.numText +
			`"><text:p>` + xmlEscape(c.raw) + `</text:p></table:table-cell>`
	case c.isNum:
		return `<table:table-cell` + attrs + ` office:value-type="float" office:value="` + c.numText +
			`"><text:p>` + xmlEscape(c.raw) + `</text:p></table:table-cell>`
	case c.isBool:
		// Del valor y no del texto: EqualFold da por buenas letras que ODF no admite («FALſE»).
		valor := strconv.FormatBool(strings.EqualFold(c.raw, "TRUE"))
		return `<table:table-cell` + attrs + ` office:value-type="boolean" office:boolean-value="` + valor + `"><text:p>` +
			strings.ToUpper(valor) + `</text:p></table:table-cell>`
	default:
		return `<table:table-cell` + attrs + ` office:value-type="string">` + styles.textoDeCelda(c) + `</table:table-cell>`
	}
}

var reEspaciosODF = expresion.Perezosa(`^ +|  +| +$`)

// parrafosODS es el texto de una celda en ODF: un párrafo por línea, y los espacios que un
// lector de XML juntaría, contados con `text:s`.
func parrafosODS(t string) string {
	var b strings.Builder
	for l := range strings.SplitSeq(t, "\n") {
		b.WriteString(`<text:p>` + espaciosODF(l) + `</text:p>`)
	}
	return b.String()
}

func espaciosODF(l string) string {
	l = reEspaciosODF.ReplaceAllStringFunc(xmlEscape(l), func(e string) string {
		return `<text:s text:c="` + strconv.Itoa(len(e)) + `"/>`
	})
	return strings.ReplaceAll(l, "\t", `<text:tab/>`)
}

// odfDataStyle genera el <number:*-style> ODF para el preset dado.
func odfDataStyle(name string, spec numFmtSpec) string {
	d := fmtDecimals(spec)
	num := `<number:number number:decimal-places="` + strconv.Itoa(d) + `" number:min-integer-digits="1"`
	switch spec.ID {
	case "number":
		return `<number:number-style style:name="` + name + `">` + num + `/></number:number-style>`
	case "thousands":
		return `<number:number-style style:name="` + name + `">` + num + ` number:grouping="true"/></number:number-style>`
	case "currency":
		return `<number:currency-style style:name="` + name + `">` + num + ` number:grouping="true"/>` +
			`<number:text> </number:text><number:currency-symbol number:language="es" number:country="ES">€</number:currency-symbol>` +
			`</number:currency-style>`
	case "percent":
		return `<number:percentage-style style:name="` + name + `">` + num + `/><number:text>%</number:text></number:percentage-style>`
	case "date":
		return `<number:date-style style:name="` + name + `">` +
			`<number:day number:style="long"/><number:text>/</number:text>` +
			`<number:month number:style="long"/><number:text>/</number:text>` +
			`<number:year number:style="long"/></number:date-style>`
	case "custom":
		return formula.EstiloODF(name, spec.Mask)
	default:
		return ""
	}
}

// --- Lo que se VE: Markdown, HTML y PDF ---

// sheetGrid es una hoja tal y como se ve: el rectángulo que va de la primera celda usada
// a la última, con el texto de cada celda ya CALCULADO y con su formato de número. Una
// fórmula sale por su valor, no por «=SUM(…)»: estas tres descargas son de lectura.
type sheetGrid struct {
	name string
	rows [][]string
	// estilos es, celda a celda, la alineación, la negrita y la cursiva del HTML de la
	// celda (su `Dentro` no se usa: el texto es el de rows).
	estilos [][]formula.PartesCelda
}

// cellRaw es lo que el motor ve de una celda. No es textoDeCelda, que decodifica todas las
// entidades: el valor saldría distinto del que calcula la web.
func cellRaw(cellHTML string) string { return formula.TextoCelda(cellHTML) }

// motorDelLibro es el motor con el libro ENTERO cargado (tablas, nombres y celdas), y los
// nombres de hoja con los que se cargó.
func motorDelLibro(m *sheetModel) (*formula.Engine, []string) {
	names := make([]string, len(m.Sheets))
	for i := range m.Sheets {
		names[i] = sheetName(m, i) // el de reserva si viene vacío
	}
	tablas := tablasResolubles(m, names)
	eng := formula.New(formula.Options{Sheets: names, ResolveTable: func(q formula.TableQuery, aqui formula.Here) (*formula.RefRange, formula.Error) {
		return formula.ResolverEstructurada(tablas, q, aqui)
	}})
	definirNombres(eng, m.Names)
	for i, sd := range m.Sheets {
		for ref, h := range sd.Cells {
			if _, _, ok := ParseA1(ref); ok {
				_ = eng.SetCell(names[i], ref, cellRaw(h))
			}
		}
	}
	return eng, names
}

// sheetGrids evalúa el libro ENTERO con el motor de Sytue Sheets —el de Calcus, en
// `apps/nucleo/formula`— y devuelve cada hoja como se ve. Todas las hojas van al motor
// aunque se pinte una: una fórmula puede leer de otra.
// Las referencias estructuradas (`Tabla[Columna]`) se resuelven con las tablas del libro,
// como en el lienzo.
// Falla con ErrDemasiadoGrande si una hoja no cabe (ejesDeRejilla).
func sheetGrids(m *sheetModel) ([]sheetGrid, error) {
	eng, names := motorDelLibro(m)
	out := make([]sheetGrid, 0, len(m.Sheets))
	visible := m.primeraVisible()
	for i, sd := range m.Sheets {
		if sd.Hidden && i != visible {
			continue // lo que no se ve en el libro no sale en una descarga de lectura
		}
		g := sheetGrid{name: names[i]}
		filas, cols, err := ejesDeRejilla(sortedCells(sd))
		if err != nil {
			return nil, err
		}
		for _, r := range filas {
			row := make([]string, len(cols))
			estilos := make([]formula.PartesCelda, len(cols))
			for j, c := range cols {
				row[j] = cellShown(eng, names[i], sd, A1Ref(r, c))
				estilos[j] = formula.LeerCelda(sd.Cells[A1Ref(r, c)])
			}
			g.rows = append(g.rows, row)
			g.estilos = append(g.estilos, estilos)
		}
		out = append(out, g)
	}
	return out, nil
}

// maxCeldasRejilla acota las celdas de una hoja pintada entera, vacías incluidas. La
// ruta de una celda la escribe quien edita y ParseA1 no la acota: con «1» en A1 y en
// ZZZZZZZZZZ1 exportar a PDF tiraba el proceso, y con A3000000 pedía más de 1 GB.
const maxCeldasRejilla = 1_000_000

// ejesDeRejilla son las filas y columnas que se pintan de una hoja: el rectángulo usado
// o, si con sus huecos no cabe, solo las que tienen algo. Una hoja con más datos que el
// tope cabe mientras no sea casi todo hueco; lo demás es ErrDemasiadoGrande. Lo que cae
// fuera de la hoja no se pinta.
func ejesDeRejilla(cells []cellVal) (filas, cols []int, err error) {
	for _, c := range cells {
		if c.row >= 1 && c.row <= maxFilasHoja && c.col >= 1 && c.col <= maxColumnasHoja {
			filas, cols = append(filas, c.row), append(cols, c.col)
		}
	}
	if len(filas) == 0 {
		return nil, nil, nil
	}
	tope := max(maxCeldasRejilla, 2*len(filas))
	slices.Sort(filas)
	slices.Sort(cols)
	filas, cols = slices.Compact(filas), slices.Compact(cols)
	f1, f2, c1, c2 := filas[0], filas[len(filas)-1], cols[0], cols[len(cols)-1]
	// Los lados ya están dentro de la hoja: el producto cabe de sobra en 64 bits.
	switch {
	case int64(f2-f1+1)*int64(c2-c1+1) <= int64(tope):
		return consecutivos(f1, f2), consecutivos(c1, c2), nil
	case int64(len(filas))*int64(len(cols)) <= int64(tope):
		return filas, cols, nil
	}
	return nil, nil, ErrDemasiadoGrande
}

func consecutivos(desde, hasta int) (out []int) {
	for i := desde; i <= hasta; i++ {
		out = append(out, i)
	}
	return out
}

// tablasResolubles son las tablas con formato de todas las hojas, con los nombres de sus
// columnas sacados del texto crudo de la cabecera.
func tablasResolubles(m *sheetModel, names []string) []formula.TablaResoluble {
	var out []formula.TablaResoluble
	for i, sd := range m.Sheets {
		for _, t := range sd.Tables {
			tr, ok := formula.NuevaTablaResoluble(t.Name, names[i], t.Range, t.Headers == nil || *t.Headers, t.TotalsRow,
				func(c, f int) string { return formula.TextoDeLiteral(cellRaw(sd.Cells[A1Ref(f+1, c+1)])) }) // Rect va en base 0
			if ok {
				out = append(out, tr)
			}
		}
	}
	return out
}

// cellShown es `cellHtml` de SheetCanvas sin el HTML: una fórmula, por su valor con el
// formato de número; un literal que es un número y tiene formato, formateado; lo demás,
// el literal TAL CUAL —un «007» tecleado se ve «007», no el 7 que el motor lee de él—.
func cellShown(eng *formula.Engine, sheet string, sd sheetData, ref string) string {
	raw := cellRaw(sd.Cells[ref])
	f, conFmt := sd.Formats[ref]
	if !strings.HasPrefix(raw, "=") && (!conFmt || f.ID == "general") {
		return formula.TextoDeLiteral(raw)
	}
	v, _ := eng.GetValue(sheet, ref)
	n, esNum := v.(float64)
	switch {
	case esNum && conFmt:
		return textoVisto(n, f)
	case strings.HasPrefix(raw, "="):
		return formula.Display(v)
	}
	return formula.TextoDeLiteral(raw) // el formato solo re-pinta números
}

// sheetModelOrEmpty es el modelo de la hoja, o uno vacío.
func sheetModelOrEmpty(s *State) *sheetModel {
	if m := sheetModelOf(s); m != nil {
		return m
	}
	return &sheetModel{}
}

// markdownCell escapa lo que rompería una celda de una tabla de Markdown.
var markdownCell = strings.NewReplacer("|", `\|`, "\n", " ", "\r", "")

// sheetMarkdown es una tabla por hoja, con su nombre de título. La primera fila del
// rectángulo usado hace de cabecera, que es lo que Markdown exige.
func sheetMarkdown(b *strings.Builder, s *State) error {
	rejillas, err := sheetGrids(sheetModelOrEmpty(s))
	if err != nil {
		return err
	}
	for _, g := range rejillas {
		b.WriteString("## " + g.name + "\n\n")
		if len(g.rows) == 0 {
			continue
		}
		for i, row := range g.rows {
			b.WriteString("|")
			for j, c := range row {
				b.WriteString(" " + markdownEnfasis(markdownCell.Replace(c), g.estilos[i][j]) + " |")
			}
			b.WriteString("\n")
			if i == 0 {
				b.WriteString("|")
				for j := range row {
					b.WriteString(" " + markdownSeparador(g, j) + " |")
				}
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}
	return nil
}

// markdownEnfasis envuelve el texto en `**` y `*` según la negrita y la cursiva de la
// celda. Markdown no admite el énfasis con espacios por dentro: se envuelve lo recortado.
func markdownEnfasis(texto string, p formula.PartesCelda) string {
	t := strings.TrimSpace(texto)
	if t == "" {
		return texto
	}
	if p.Cursiva {
		t = "*" + t + "*"
	}
	if p.Negrita {
		t = "**" + t + "**"
	}
	return t
}

// markdownSeparador es la alineación de la columna j. Markdown la fija por COLUMNA, no por
// celda: se usa la de las celdas con texto del cuerpo si todas llevan la misma, y la de
// la cabecera si el cuerpo no tiene ninguna.
func markdownSeparador(g sheetGrid, j int) string {
	alinear, hay, mixta := "", false, false
	for i := 1; i < len(g.rows); i++ {
		if strings.TrimSpace(g.rows[i][j]) == "" {
			continue
		}
		a := g.estilos[i][j].Alinear
		if hay && a != alinear {
			mixta = true
		}
		alinear, hay = a, true
	}
	if !hay {
		alinear = g.estilos[0][j].Alinear
	}
	switch {
	case mixta:
		return "---"
	case alinear == "center":
		return ":---:"
	case alinear == "right":
		return "---:"
	}
	return "---"
}

// sheetHTML es una `<table>` por hoja, con su nombre de título y la primera fila del
// rectángulo usado en `<thead>`.
func sheetHTML(b *strings.Builder, s *State) error {
	rejillas, err := sheetGrids(sheetModelOrEmpty(s))
	if err != nil {
		return err
	}
	for _, g := range rejillas {
		b.WriteString("<h2>" + html.EscapeString(g.name) + "</h2>\n")
		if len(g.rows) == 0 {
			continue
		}
		b.WriteString("<table>\n")
		for i, row := range g.rows {
			tag := "td"
			if i == 0 {
				tag = "th"
				b.WriteString("<thead>")
			}
			b.WriteString("<tr>")
			for j, c := range row {
				b.WriteString(htmlCelda(tag, c, g.estilos[i][j]))
			}
			b.WriteString("</tr>")
			if i == 0 {
				b.WriteString("</thead>\n<tbody>")
			}
			b.WriteString("\n")
		}
		b.WriteString("</tbody></table>\n")
	}
	return nil
}

// htmlCelda es la celda con su alineación en `style` y su negrita y cursiva en `<b>` e
// `<i>`, como las escribe el editor.
func htmlCelda(tag, texto string, p formula.PartesCelda) string {
	t := html.EscapeString(texto)
	if p.Cursiva {
		t = "<i>" + t + "</i>"
	}
	if p.Negrita {
		t = "<b>" + t + "</b>"
	}
	if ts := formula.TramosVistos(p.HTML(), texto); ts != nil {
		t = formula.HTMLDeTramos("", ts)
	}
	abre := "<" + tag
	if p.Alinear != "" {
		abre += ` style="text-align: ` + p.Alinear + `;"`
	}
	return abre + ">" + t + "</" + tag + ">"
}
