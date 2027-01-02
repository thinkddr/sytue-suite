// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"path"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Importador OOXML SpreadsheetML (.xlsx) -> SheetModel -> doc:sheet. Reverso de
// export_sheet.go: lee xl/workbook.xml (hojas), xl/sharedStrings.xml (cadenas
// compartidas), xl/styles.xml (formatos de número) y cada xl/worksheets/sheetN.xml
// (valores, fórmulas, formatos). Clean-room sobre ECMA-376 con encoding/xml. Las
// celdas se guardan como HTML escapado (igual que el modelo del editor); las
// fórmulas con prefijo "=".

// importXlsx convierte los bytes de un .xlsx en (KindSpreadsheet, JSON SheetModel).
func importXlsx(data []byte, p *presupuesto) (Kind, string, error) {
	k, c, _, err := importXlsxComentarios(data, p)
	return k, c, err
}

// importXlsxComentarios es importXlsx con los comentarios y las notas de sus celdas
// (sheet_notas.go).
func importXlsxComentarios(data []byte, p *presupuesto) (Kind, string, []ImportedComment, error) {
	files, err := readZip(data)
	if err != nil {
		return "", "", nil, err
	}
	l, err := abrirLibroXlsx(files, p)
	if err != nil || p.agotado() {
		return KindSpreadsheet, "", nil, err // agotado: importar devuelve ErrDemasiadoGrande
	}
	model := l.modelo(p)
	if p.agotado() {
		return KindSpreadsheet, "", nil, nil
	}
	return KindSpreadsheet, marshalSheetModel(model), comentariosDeHojas(model), nil
}

// refHojaXlsx es un `<sheet>` del libro: su nombre, su parte y si está oculta.
type refHojaXlsx struct {
	Name  string `xml:"name,attr"`
	State string `xml:"state,attr"`
	RID   string `xml:"id,attr"`
}

// libroXlsx es lo que se lee una vez de un .xlsx: sus partes, la tabla de cadenas, los estilos
// y la lista de hojas. modelo lo convierte, y recortarLibro lo convierte varias veces, con
// distinto tope de filas, sin volver a leer nada de esto.
type libroXlsx struct {
	files     map[string][]byte
	principal string // la parte del libro: xl/workbook.xml casi siempre (partePrincipal)
	shared    cadenasXlsx
	estilos   *xlsxEstilos
	rels      map[string]string
	personas  map[string]string // autores de los comentarios en hilo (sheet_notas.go)
	macros    bool
	wb        struct {
		Sheets []refHojaXlsx     `xml:"sheets>sheet"`
		Names  []xlsxDefinedName `xml:"definedNames>definedName"`
		Pr     struct {
			Desde1904 string `xml:"date1904,attr"`
			Codigo    string `xml:"codeName,attr"`
		} `xml:"workbookPr"`
		Vistas []struct {
			Activa int `xml:"activeTab,attr"`
		} `xml:"bookViews>workbookView"`
	}
}

func abrirLibroXlsx(files map[string][]byte, p *presupuesto) (*libroXlsx, error) {
	principal := partePrincipal(files, "xl/workbook.xml")
	// Las cadenas, los estilos y el tema, donde dicen las relaciones del libro; si no las
	// tiene, donde los pone Excel.
	partes := map[string]string{"sharedStrings": "xl/sharedStrings.xml", "styles": "xl/styles.xml", "theme": "xl/theme/theme1.xml"}
	l := &libroXlsx{files: files, principal: principal, rels: map[string]string{}}
	var relHojas []string
	for _, r := range parseRelsTyped(files[relsPath(principal)]) {
		l.rels[r.ID] = r.Target
		base := path.Base(r.Type)
		if _, ok := partes[base]; ok {
			partes[base] = destinoRel(principal, r.Target)
		} else if base == "worksheet" {
			relHojas = append(relHojas, r.ID)
		}
	}
	if len(files[principal]) == 0 {
		// Un paquete sin xl/workbook.xml pero con las relaciones del libro y sus hojas (como
		// missing-bits.xlsx de exceljs) recupera la lista de hojas de esas relaciones o de
		// xl/worksheets/sheetN.xml; si tampoco hay ninguna hoja, no es un libro.
		for _, id := range relHojas {
			if len(files[destinoRel(principal, l.rels[id])]) > 0 {
				l.wb.Sheets = append(l.wb.Sheets, refHojaXlsx{RID: id})
			}
		}
		if len(l.wb.Sheets) == 0 {
			for i := 1; len(files["xl/worksheets/sheet"+strconv.Itoa(i)+".xml"]) > 0; i++ {
				l.wb.Sheets = append(l.wb.Sheets, refHojaXlsx{})
			}
		}
		if len(l.wb.Sheets) == 0 {
			return nil, wrapFormat("xlsx: falta el libro (" + principal + ")")
		}
	} else if xml.Unmarshal(files[principal], &l.wb) != nil {
		return nil, wrapFormat("xlsx: workbook.xml inválido")
	}
	if l.shared = parseSharedStrings(files[partes["sharedStrings"]], p); p.agotado() {
		return l, nil
	}
	l.estilos = parseXlsxStyles(files[partes["styles"]], files[partes["theme"]])
	if l.estilos != nil {
		l.estilos.desde1904 = verdad(l.wb.Pr.Desde1904, false)
	}
	l.personas = personasXlsx(files, principal)
	l.macros = macrosXlsx(files)
	return l, nil
}

// modelo convierte el libro con el presupuesto (y el tope de filas) de `p`; nil si se agota.
func (l *libroXlsx) modelo(p *presupuesto) *sheetModel {
	model := &sheetModel{}
	graficos := nombresDeGrafico(l.wb.Names)
	parts := make([]string, 0, len(l.wb.Sheets))
	for i, sh := range l.wb.Sheets {
		target := l.rels[sh.RID]
		if target == "" {
			target = "worksheets/sheet" + strconv.Itoa(i+1) + ".xml"
		}
		parte := destinoRel(l.principal, target)
		parts = append(parts, parte)
		name := sh.Name
		if name == "" {
			name = "Hoja" + strconv.Itoa(i+1)
		}
		sd, objetos := parseWorksheet(name, l.files[parte], l.shared, l.estilos, p)
		if p.agotado() {
			return nil
		}
		objetos.nombresGrafico = graficos
		objetosDeHojaXlsx(l.files, parte, &sd, objetos, l.estilos) // tablas, gráficos, minigráficos…
		sd.notas = notasDeHojaXlsx(l.files, parte, l.personas)
		sd.Hidden = sh.State == "hidden" || sh.State == "veryHidden"
		if len(l.wb.Vistas) > 0 && l.wb.Vistas[0].Activa == i {
			model.Active = len(model.Sheets)
		}
		model.Sheets = append(model.Sheets, sd)
	}
	if len(model.Sheets) == 0 {
		model.Sheets = []sheetData{{Name: "Hoja1", Cells: map[string]string{}}}
	}
	hojas := make([]string, len(model.Sheets))
	for i, sd := range model.Sheets {
		hojas[i] = sd.Name
	}
	model.Names = nombresDeXlsx(sinNombresDeSegmentador(l.wb.Names), hojas) // localSheetId = índice en <sheets>
	impresionesDeXlsx(model, l.wb.Names)
	resolverListas(model)
	model.mostrarAlguna()
	if bloqueado, h := lockDeXlsx(l.files[l.principal]); bloqueado {
		model.Protect = protectConClave(map[string]any{}, h)
	}
	attachXlsxPivots(l.files, model, parts)
	casarGraficos(model)
	attachXlsxSlicers(l.files, l.principal, model, parts) // segmentadores de Excel (x14/x15); tras las dinámicas
	attachXlsxEscalas(l.files, l.principal, model, parts) // y sus escalas de tiempo (sheet_escalas.go)
	tramosSinEscala(model)
	desgemelarHojas(model) // «Ventas» y «VENTAS»: la segunda, «VENTAS (2)»
	ajustarMatrices(model)
	if model.Lost = model.perdidas(l.macros); l.macros && macrosDevolubles(l.files, l.principal) {
		l.ponerCodigos(model, parts)
	}
	return model
}

// celdaXlsx es un `<c>` de la hoja.
type celdaXlsx struct {
	Ref     string `xml:"r,attr"`
	Type    string `xml:"t,attr"`
	Style   string `xml:"s,attr"`
	Formula struct {
		Texto string `xml:",chardata"`
		Tipo  string `xml:"t,attr"`
		Si    string `xml:"si,attr"`
		Ref   string `xml:"ref,attr"` // las celdas que cubre, si es de matriz
	} `xml:"f"`
	V  string `xml:"v"`
	Is struct {
		T string    `xml:"t"`
		R []runXlsx `xml:"r"`
	} `xml:"is"`
}

// formulaDeCelda es la fórmula de una celda, como la escribe el editor. Una compartida
// (`t="shared"`) lleva el texto solo en la maestra; las demás la heredan con las referencias
// relativas desplazadas.
func formulaDeCelda(c celdaXlsx, maestras map[string]maestraXlsx) string {
	f := c.Formula.Texto
	if strings.TrimSpace(f) != "" {
		f = formulaDeXlsx(f)
	}
	if c.Formula.Tipo != "shared" || c.Formula.Si == "" {
		return f
	}
	r1, c1, ok := ParseA1(c.Ref)
	if f != "" {
		if ok {
			maestras[c.Formula.Si] = maestraXlsx{f, r1, c1}
		}
		return f
	}
	m, hay := maestras[c.Formula.Si]
	if !ok || !hay {
		return ""
	}
	return formula.ShiftRefs("="+m.formula, c1-m.col, r1-m.fila)[1:]
}

// maestraXlsx es la fórmula de una compartida y la celda en la que está escrita.
type maestraXlsx struct {
	formula   string
	fila, col int
}

// matricesAbiertas son las matrices abiertas en la fila por la que va la lectura: de las celdas que
// cubren, el valor lo pone la fórmula.
type matricesAbiertas []rango

// maxMatricesAbiertas acota las matrices que se cruzan en una fila: un fichero hostil no puede
// hacer comparar cada celda con miles.
const maxMatricesAbiertas = 1024

func (m *matricesAbiertas) cubre(fila, col int) bool {
	vivas := (*m)[:0]
	dentro := false
	for _, r := range *m {
		if r.r2 >= fila {
			vivas = append(vivas, r)
			dentro = dentro || fila >= r.r1 && col >= r.c1 && col <= r.c2
		}
	}
	*m = vivas
	return dentro
}

func (m *matricesAbiertas) abrir(c celdaXlsx) {
	r, ok := leerRango(c.Formula.Ref)
	if c.Formula.Tipo == "array" && ok && (r.c1 != r.c2 || r.r1 != r.r2) && len(*m) < maxMatricesAbiertas {
		*m = append(*m, r)
	}
}

// verdadero lee un booleano de OOXML («1», «true»).
func verdadero(s string) bool { return s == "1" || strings.EqualFold(s, "true") }

// hojaXlsx es lo que se lee de una hoja fuera de sus celdas.
type hojaXlsx struct {
	Cols []struct {
		Min         string `xml:"min,attr"`
		Max         string `xml:"max,attr"`
		Width       string `xml:"width,attr"`
		CustomWidth string `xml:"customWidth,attr"`
		Outline     string `xml:"outlineLevel,attr"`
		Hidden      string `xml:"hidden,attr"`
	} `xml:"col"`
	Combinadas []struct {
		Ref string `xml:"ref,attr"`
	} `xml:"mergeCell"`
	Pestana *colorXlsx `xml:"tabColor"`
	// Resumen es el lado de los resúmenes del esquema.
	Resumen struct {
		Debajo  string `xml:"summaryBelow,attr"`
		Derecha string `xml:"summaryRight,attr"`
	} `xml:"outlinePr"`
	Validaciones  []validacionXlsxEntrada `xml:"dataValidation"`
	Escenarios    *xlsxEscenarios         `xml:"-"`
	Condicionales []formatoCondXlsx       `xml:"-"`
	Proteccion    *xlsxSheetProtection    `xml:"-"`
	Papel         papelXlsx               `xml:"-"`
	AjustePagina  *ajustePaginaXlsx       `xml:"pageSetUpPr"`
	// Vista es la primera vista de la hoja: si enseña la cuadrícula y los encabezados, y lo
	// inmovilizado.
	Vista []struct {
		Rejilla     string     `xml:"showGridLines,attr"`
		Encabezados string     `xml:"showRowColHeaders,attr"`
		Panel       *panelXlsx `xml:"pane"`
	} `xml:"sheetView"`
}

// objetosLeidosXlsx son los elementos de una hoja que apuntan a otras partes (el dibujo, las
// tablas) o que llevan extensiones (minigráficos, segmentaciones), y su autofiltro: los lee
// objetosDeHojaXlsx. Se recogen en la misma pasada que las celdas, en vez de volver a leer la
// hoja entera para ellos.
type objetosLeidosXlsx struct {
	Drawing struct {
		ID string `xml:"id,attr"`
	} `xml:"-"`
	Tablas []struct {
		ID string `xml:"id,attr"`
	} `xml:"tablePart"`
	AutoFilter *xlsxAutoFilter `xml:"-"`
	// Enlaces son los hipervínculos de las celdas (sheet_notas.go).
	Enlaces []enlaceXlsx `xml:"hyperlink"`
	// nombresGrafico son los del libro que hacen de referencia en sus gráficos.
	nombresGrafico map[string]string
	Ext            []struct {
		URI   string `xml:"uri,attr"`
		Inner []byte `xml:",innerxml"`
	} `xml:"ext"`
}

// finDeDatos es dónde termina el cierre de `sheetData` (con prefijo o sin él) en el XML de una
// hoja; 0 si no se encuentra. Una búsqueda de bytes, no una expresión regular: se hace en cada
// intento del recorte, sobre hojas de decenas de MB.
func finDeDatos(raw []byte) int {
	i := bytes.LastIndex(raw, []byte("sheetData>"))
	if i < 0 {
		return 0
	}
	j := i - 1
	for j >= 0 && (raw[j] == ':' || raw[j] == '_' || raw[j] == '-' || raw[j] == '.' ||
		raw[j] >= 'a' && raw[j] <= 'z' || raw[j] >= 'A' && raw[j] <= 'Z' || raw[j] >= '0' && raw[j] <= '9') {
		j--
	}
	if j < 1 || raw[j] != '/' || raw[j-1] != '<' {
		return 0
	}
	return i + len("sheetData>")
}

// parseWorksheet convierte una hoja OOXML en SheetData (celdas + formatos).
//
// La hoja se lee en flujo, celda a celda, cargando cada una al presupuesto: deshacerla
// entera en estructuras (xml.Unmarshal) multiplicaba por veinte lo que ocupa su XML antes
// de poder mirar si cabía (import_presupuesto.go). Del resto de la hoja solo se descodifican
// los hijos directos de <worksheet> que se usan; lo de `extLst` no se toca, como antes.
//
//nolint:gocognit,gocyclo // traductor de un formato a otro: un caso por tipo, y trocearlo reparte la tabla sin simplificarla
func parseWorksheet(name string, raw []byte, shared cadenasXlsx, estilos *xlsxEstilos, p *presupuesto) (sheetData, objetosLeidosXlsx) {
	sd := sheetData{Name: name, Cells: map[string]string{}}
	var objetos objetosLeidosXlsx
	if len(raw) == 0 {
		return sd, objetos
	}
	var ws hojaXlsx
	filaNivel, filaOculta := map[int]int{}, map[int]bool{}
	filasOcultas := map[int]bool{} // todas las `hidden="1"`, con esquema o sin él
	var formats map[string]numFmtSpec
	compartidas := map[string]maestraXlsx{} // fórmulas compartidas: la maestra por `si`
	var abiertas matricesAbiertas
	colocar := func(c celdaXlsx) {
		row, col, ok := ParseA1(c.Ref)
		if !ok || row > maxFilasHoja || col > maxColumnasHoja {
			return
		}
		if p.recorta(row) { // la celda dice otra fila que la suya (un fichero raro u hostil)
			sd.recortada = true
			return
		}
		isText := c.Is.T
		if isText == "" && len(c.Is.R) > 0 {
			var b strings.Builder
			for _, r := range c.Is.R {
				b.WriteString(r.T)
			}
			isText = b.String()
		}
		fx := formulaDeCelda(c, compartidas)
		text := xlsxCellText(c.Type, c.V, isText, fx, shared.textos)
		cubierta := fx == "" && abiertas.cubre(row, col)
		abiertas.abrir(c)
		xf, conEstilo := estilos.xf(c.Style)
		if conEstilo && estilos.desde1904 && fx == "" && (c.Type == "" || c.Type == "n") {
			text = xf.num.en1900(text)
		}
		if text == "" {
			// Una celda vacía que solo lleva un relleno o un borde: el estilo se conserva.
			if conEstilo && !xf.estilo.vacio() && len(sd.Styles) < maxEstilosHoja {
				if sd.Styles == nil {
					sd.Styles = map[string]cellStyle{}
				}
				sd.Styles[c.Ref] = xf.estilo
			}
			return
		}
		celda := envolverCelda(escaparCelda(text), xf.negrita, xf.cursiva, xf.alinear)
		conRuns := false
		if fx == "" {
			if h, st, ok := estilos.celdaConRuns(shared.runsDe(c), text, xf); ok {
				celda, xf.estilo, conRuns = h, st, true
			}
		}
		if conEstilo || conRuns {
			if !xf.estilo.vacio() && len(sd.Styles) < maxEstilosHoja {
				if sd.Styles == nil {
					sd.Styles = map[string]cellStyle{}
				}
				sd.Styles[c.Ref] = xf.estilo
			}
			if xf.num != nil {
				if formats == nil {
					formats = map[string]numFmtSpec{}
				}
				formats[c.Ref] = *xf.num
			}
		}
		if _, repetida := sd.Cells[c.Ref]; !repetida {
			p.gastar(len(c.Ref) + len(celda))
		}
		if cubierta {
			sd.cubierta(c.Ref, celda)
			return
		}
		if fx != "" && c.Formula.Tipo != "array" && c.V != "" {
			sd.mirarSuelta(c.Ref, fx)
		}
		sd.Cells[c.Ref] = celda
	}
	// fila lee una <row> ya abierta: su alto y su nivel de esquema, y sus celdas. false si
	// queda fuera del tope de filas de un libro recortado (y no la lee).
	n := 0
	fila := func(dec *xml.Decoder, f xml.StartElement) bool {
		// `r` es opcional en la fila y en la celda (ECMA-376 §18.3.1.73 y §18.3.1.4): sin él,
		// cada una va detrás de la anterior. Lo omiten escritores en flujo y los de .NET, y
		// sin esto la hoja se abría vacía.
		if r, err := strconv.Atoi(attrLocal(f, "r")); err == nil {
			n = r
		} else {
			n++
		}
		if p.recorta(n) {
			return false
		}
		if n >= 1 && n <= maxFilasHoja {
			if verdadero(attrLocal(f, "customHeight")) {
				if ht, err := strconv.ParseFloat(attrLocal(f, "ht"), 64); err == nil {
					sd.fijarAlto(n-1, ht*96/72)
				}
			}
			if l, err := strconv.Atoi(attrLocal(f, "outlineLevel")); err == nil && l > 0 && len(filaNivel) < maxFilasEsquema {
				filaNivel[n-1], filaOculta[n-1] = l, verdadero(attrLocal(f, "hidden"))
			}
			if verdadero(attrLocal(f, "hidden")) && len(filasOcultas) < maxFilasEsquema {
				filasOcultas[n-1] = true
			}
		}
		col := 0
		for {
			tok, err := dec.Token()
			if err != nil {
				return true
			}
			switch t := tok.(type) {
			case xml.StartElement:
				if t.Name.Local != "c" {
					_ = dec.Skip()
					continue
				}
				var c celdaXlsx
				if dec.DecodeElement(&c, &t) != nil {
					return true
				}
				if _, k, ok := ParseA1(c.Ref); ok {
					col = k
				} else {
					col++
					c.Ref = A1Ref(n, col)
				}
				colocar(c)
			case xml.EndElement:
				return true // </row>
			}
		}
	}
	fuente := raw
	dec := p.decodificador(fuente)
	nivel := 0 // 1 = hijos de <worksheet>
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if _, ok := tok.(xml.EndElement); ok {
			nivel--
			continue
		}
		t, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if nivel == 0 {
			nivel = 1 // <worksheet>
			continue
		}
		switch t.Name.Local {
		case "sheetData":
			for {
				tok, err := dec.Token()
				if err != nil {
					break
				}
				if r, ok := tok.(xml.StartElement); ok && r.Name.Local == "row" {
					if !fila(dec, r) {
						// Un libro recortado: las filas de más no se leen. Se sigue tras el cierre
						// de sheetData, que se busca en los bytes: leerlas para saltarlas costaba
						// tanto como importarlas, en cada intento del recorte.
						sd.recortada = true
						if fin := finDeDatos(raw); fin > 0 {
							fuente = raw[fin:]
							dec = p.decodificador(fuente)
						} else {
							_ = dec.Skip() // la fila
							_ = dec.Skip() // y el resto de sheetData
						}
						break
					}
				} else if ok {
					_ = dec.Skip()
				} else if _, fin := tok.(xml.EndElement); fin {
					break
				}
			}
		case "drawing":
			objetos.Drawing.ID = attrLocal(t, "id")
			_ = dec.Skip()
		case "tableParts", "hyperlinks":
			_ = dec.DecodeElement(&objetos, &t)
		case "extLst":
			_ = xml.Unmarshal(slices.Concat([]byte("<x>"), p.crudo(dec, fuente), []byte("</x>")), &objetos)
		case "autoFilter":
			objetos.AutoFilter = &xlsxAutoFilter{}
			_ = dec.DecodeElement(objetos.AutoFilter, &t)
		case "sheetProtection":
			ws.Proteccion = &xlsxSheetProtection{}
			_ = dec.DecodeElement(ws.Proteccion, &t)
		case "cols", "mergeCells", "sheetPr", "dataValidations", "sheetViews":
			_ = dec.DecodeElement(&ws, &t) // cada uno rellena sus campos de hojaXlsx
		case "pageMargins":
			ws.Papel.Margenes = &margenesXlsx{}
			_ = dec.DecodeElement(ws.Papel.Margenes, &t)
		case "pageSetup":
			ws.Papel.Pagina = &paginaXlsx{}
			_ = dec.DecodeElement(ws.Papel.Pagina, &t)
		case "headerFooter":
			ws.Papel.Encabezado = encabezadoDeXlsx(dec, t)
		case "legacyDrawingHF": // las imágenes del encabezado, que no se guardan
			sd.sinFiguras = true
			_ = dec.Skip()
		case "rowBreaks":
			ws.Papel.SaltosFilas = saltosDeXlsx(dec, t)
		case "colBreaks":
			ws.Papel.SaltosCols = saltosDeXlsx(dec, t)
		case "cellWatches":
			sd.Watches = vigiladasDeXlsx(dec, t)
		case "scenarios":
			ws.Escenarios = &xlsxEscenarios{}
			_ = dec.DecodeElement(ws.Escenarios, &t)
		case "conditionalFormatting":
			var cf formatoCondXlsx
			if dec.DecodeElement(&cf, &t) == nil {
				ws.Condicionales = append(ws.Condicionales, cf)
			}
		default:
			_ = dec.Skip()
		}
	}
	if p.agotado() {
		return sd, objetos
	}
	colNivel, colOculta := map[int]int{}, map[int]bool{}
	var colsOcultas []analisis.Tramo
	for _, c := range ws.Cols {
		lo, e1 := strconv.Atoi(c.Min)
		hi, e2 := strconv.Atoi(c.Max)
		if e1 != nil || e2 != nil || lo < 1 || hi < lo {
			continue
		}
		hi = min(hi, maxColumnasHoja)
		if w, err := strconv.ParseFloat(c.Width, 64); err == nil && verdadero(c.CustomWidth) {
			for col := lo; col <= hi && col <= maxColumnasConAncho; col++ {
				sd.fijarAncho(col-1, pxDeAnchoExcel(w))
			}
		}
		if l, err := strconv.Atoi(c.Outline); err == nil && l > 0 {
			for col := lo; col <= hi; col++ {
				colNivel[col-1], colOculta[col-1] = l, verdadero(c.Hidden)
			}
		}
		if verdadero(c.Hidden) {
			colsOcultas = append(colsOcultas, analisis.Tramo{Start: lo - 1, End: hi - 1})
		}
	}
	sd.RowGroups = gruposDeNiveles(filaNivel, filaOculta, maxFilasHoja)
	sd.ColGroups = gruposDeNiveles(colNivel, colOculta, maxColumnasHoja)
	sd.Summary = (&analisis.PosicionResumen{Above: !verdad(ws.Resumen.Debajo, true), Left: !verdad(ws.Resumen.Derecha, true)}).
		Para(len(sd.RowGroups) > 0, len(sd.ColGroups) > 0)
	// Lo oculto que no explica un grupo colapsado se ocultó a mano: se queda oculto, no se
	// convierte en un grupo que no existía. Las filas del autofiltro se quitan al leerlo.
	sd.HiddenRows = ocultasSueltas(tramosDeUnidades(filasOcultas), sd.RowGroups, maxFilasHoja)
	sd.HiddenCols = ocultasSueltas(colsOcultas, sd.ColGroups, maxColumnasHoja)
	if formats != nil {
		sd.Formats = formats
	}
	sd.Scenarios = escenariosDeXlsx(ws.Escenarios)
	ws.Papel.Ajustar = ws.AjustePagina != nil && verdadero(ws.AjustePagina.Ajustar)
	sd.papel = &ws.Papel
	if len(ws.Vista) > 0 {
		sd.HideGrid, sd.HideHeadings = !verdad(ws.Vista[0].Rejilla, true), !verdad(ws.Vista[0].Encabezados, true)
		sd.Freeze, sd.Split = ws.Vista[0].Panel.inmovil(), ws.Vista[0].Panel.partida()
	}
	if ws.Pestana != nil {
		sd.TabColor = estilos.resolver(*ws.Pestana) // con o sin hoja de estilos: tema e indexados
	}
	for _, m := range ws.Combinadas {
		sd.Merges = append(sd.Merges, m.Ref)
	}
	sd.Merges = combinadasDeRangos(sanearCombinadas(sd.Merges))
	sd.CondFormats = reglasDeXlsx(ws.Condicionales, estilos)
	sd.Validations = validacionesDeXlsx(ws.Validaciones)
	if protect, h := protectDeXlsx(ws.Proteccion); protect != nil {
		sd.Protect = protectConClave(protect, h)
	}
	return sd, objetos
}

// xlsxCellText resuelve el texto crudo de una celda: fórmula (prefijo "="),
// cadena compartida, cadena inline, booleano o número.
func xlsxCellText(typ, v, isText, fx string, shared []string) string {
	if strings.TrimSpace(fx) != "" {
		return "=" + strings.TrimSpace(fx)
	}
	switch typ {
	case "s":
		if idx, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && idx >= 0 && idx < len(shared) {
			return textoImportado(shared[idx])
		}
		return ""
	case "inlineStr":
		return textoImportado(sinEscapesOOXML(isText))
	case "str": // el resultado de una fórmula que ya no está
		return textoImportado(sinEscapesOOXML(v))
	case "b":
		if strings.TrimSpace(v) == "1" {
			return "TRUE"
		}
		return "FALSE"
	case "e":
		if formula.EsErrorLiteral(v) {
			return "=" + v // un #N/A escrito a mano es un error, no un texto que lo dice
		}
		return textoImportado(v)
	case "d": // una fecha ISO 8601, en vez de su número de serie
		if n, ok := serialDeODS("date", strings.TrimSuffix(strings.TrimSpace(v), "Z")); ok {
			return textoSerial(n)
		}
		return textoImportado(v)
	default: // "n" (número) o vacío
		return v
	}
}

// textoImportado es el texto de una celda que en el fichero es de texto, como se guarda en la
// del editor: con el apóstrofo que lo fuerza si se leería como un número o una fórmula («007»,
// «1.5», «=nota»), y los saltos de línea como «\n».
func textoImportado(t string) string {
	return formula.TextoForzado(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(t))
}

var reEscapeOOXML = expresion.Perezosa(`_x([0-9A-Fa-f]{4})_`)

// sinEscapesOOXML deshace el `_xHHHH_` con el que OOXML escribe lo que no cabe en un XML
// (ECMA-376 §22.9.2.19): Excel escribe así el retorno de carro («_x000D_»), y un «_x0041_» de
// verdad, como «_x005F_x0041_».
func sinEscapesOOXML(s string) string {
	if !strings.Contains(s, "_x") {
		return s
	}
	return reEscapeOOXML.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.ParseInt(m[2:6], 16, 32)
		if n < 0x20 && n != '\t' && n != '\n' && n != '\r' || n >= 0xD800 && n < 0xE000 {
			return ""
		}
		return string(rune(n))
	})
}

// parseSharedStrings lee xl/sharedStrings.xml a una tabla índice->texto. Concatena
// los runs de texto enriquecido de cada <si>; la guía fonética (`rPh`) no es texto de la
// celda. En flujo y con el presupuesto de la importación, como la hoja: deshecha en
// estructuras, una tabla de cadenas grande ocupaba varias veces su XML.
func parseSharedStrings(data []byte, p *presupuesto) (out cadenasXlsx) {
	if len(data) == 0 {
		return out
	}
	cuantos := 0
	dec := p.decodificador(data)
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		if si, ok := tok.(xml.StartElement); ok && si.Name.Local == "si" {
			texto, runs := cadenaCompartida(dec)
			out.textos = append(out.textos, texto)
			out.apuntar(runs, &cuantos)
		}
	}
}

// cadenaCompartida lee un <si> ya abierto: su texto, o el de sus runs si los tiene.
func cadenaCompartida(dec *xml.Decoder) (string, []runXlsx) {
	var t strings.Builder
	var runs []runXlsx
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if _, fin := tok.(xml.EndElement); fin {
			break // </si>
		}
		e, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch e.Name.Local {
		case "t":
			t.WriteString(readElementText(dec, "t"))
		case "r":
			var r runXlsx
			_ = dec.DecodeElement(&r, &e)
			runs = append(runs, r)
		default:
			_ = dec.Skip()
		}
	}
	if runs == nil {
		return sinEscapesOOXML(t.String()), nil
	}
	t.Reset()
	for _, r := range runs {
		t.WriteString(r.T)
	}
	return sinEscapesOOXML(t.String()), runs
}

// codigosXlsx son los formatos que un .xlsx cita solo por su número (ECMA-376 §18.8.30). Los de
// 5 a 8 y de 41 a 44 llevan la moneda de quien abre el libro: aquí, el euro.
var codigosXlsx = map[string]string{
	"1": "0", "2": "0.00", "3": "#,##0", "4": "#,##0.00", "9": "0%", "10": "0.00%",
	"5": `#,##0 "€";-#,##0 "€"`, "6": `#,##0 "€";[Red]-#,##0 "€"`,
	"7": `#,##0.00 "€";-#,##0.00 "€"`, "8": `#,##0.00 "€";[Red]-#,##0.00 "€"`,
	"11": "0.00E+00", "12": "# ?/?", "13": "# ??/??", "14": "dd/mm/yyyy", "15": "d-mmm-yy", "16": "d-mmm",
	"17": "mmm-yy", "18": "h:mm AM/PM", "19": "h:mm:ss AM/PM", "20": "h:mm", "21": "h:mm:ss",
	"22": "dd/mm/yyyy h:mm", "37": "#,##0;-#,##0", "38": "#,##0;[Red]-#,##0",
	"39": "#,##0.00;-#,##0.00", "40": "#,##0.00;[Red]-#,##0.00",
	"41": `_-* #,##0_-;-* #,##0_-;_-* "-"_-;_-@_-`, "42": `_-* #,##0 "€"_-;-* #,##0 "€"_-;_-* "-" "€"_-;_-@_-`,
	"43": `_-* #,##0.00_-;-* #,##0.00_-;_-* "-"??_-;_-@_-`,
	"44": `_-* #,##0.00 "€"_-;-* #,##0.00 "€"_-;_-* "-"?? "€"_-;_-@_-`,
	"45": "mm:ss", "46": "[h]:mm:ss", "47": "mm:ss.0", "48": "##0.0E+0", "49": "@",
}

// numFmtSpecFor es el formato del editor de un numFmtId estándar o de su código. Reverso de
// ooxmlNumFmtCode (export_sheet.go).
func numFmtSpecFor(numFmtID, code string) *numFmtSpec {
	if code == "" { // un libro puede redefinir los estándar
		code = codigosXlsx[numFmtID]
	}
	return codeToNumFmtSpec(code)
}

// maxMascara es lo que cabe en una máscara, que es lo que admite Excel.
const maxMascara = 255

var (
	reFmtNumero = expresion.Perezosa(`^0(?:\.(0{1,8}))?$`)
	reFmtMiles  = expresion.Perezosa(`^#,##0(?:\.(0{1,8}))?$`)
	reFmtPct    = expresion.Perezosa(`^0(?:\.(0{1,8}))?%$`)
	reFmtEuro   = expresion.Perezosa(`^#,##0(?:\.(0{1,8}))?[ \x{a0}]?€$`)
	reFmtFecha  = expresion.Perezosa(`(?i)^d{1,2}/m{1,2}/yyyy$`)
	// reLiteralFmt es un literal que dice lo mismo sin comillas ni barra.
	reLiteralFmt = expresion.Perezosa(`"([^"0-9#?.,%/@;\p{L}]*)"|\\([^0-9#?.,%/@;\p{L}])`)
	// reEuro es el símbolo con su idioma: «[$€-C0A]», «[$€]».
	reEuro = expresion.Perezosa(`\[\$€(?:-[0-9A-Fa-f]+)?\]`)
)

// codeToNumFmtSpec es el formato del editor de un código de Excel: el del menú que dice lo
// mismo o, si no lo hay, el propio código como formato personalizado. nil si es General.
func codeToNumFmtSpec(code string) *numFmtSpec {
	c := strings.TrimSpace(code)
	if c == "" || strings.EqualFold(c, "general") || strings.EqualFold(c, "standard") {
		return nil
	}
	n := reEuro.ReplaceAllString(strings.TrimSuffix(c, ";@"), "€")
	n = reLiteralFmt.ReplaceAllString(n, "$1$2")
	// «#,##0.00 €;-#,##0.00 €»: la segunda sección no dice nada que no diga la primera.
	if pos, neg, ok := strings.Cut(n, ";"); ok && neg == "-"+pos {
		n = pos
	}
	for id, re := range map[string]*expresion.Regexp{"number": reFmtNumero, "thousands": reFmtMiles, "percent": reFmtPct, "currency": reFmtEuro} {
		if m := re.FindStringSubmatch(n); m != nil {
			return &numFmtSpec{ID: id, Decimals: new(len(m[1]))}
		}
	}
	if reFmtFecha.MatchString(n) {
		return &numFmtSpec{ID: "date"}
	}
	if len([]rune(c)) > maxMascara {
		return nil
	}
	return &numFmtSpec{ID: "custom", Mask: c}
}
