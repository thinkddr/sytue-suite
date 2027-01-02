// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// impresionHoja es el `print` de una hoja, con lo que hace falta para llevarla al papel, a Excel
// y a Calc.
type impresionHoja struct{ analisis.Impresion }

// papelesXlsx es el `paperSize` de cada papel (ECMA-376 §18.3.1.63).
var papelesXlsx = map[string]string{"": "9", "A3": "8", "A5": "11", "letter": "1", "legal": "5"}

const (
	puntosPorPx  = 0.75
	mmPorPulgada = 25.4
)

// sana deja solo lo que se entiende; nil si no queda nada que decir.
func (p *impresionHoja) sana() *impresionHoja {
	if p == nil {
		return nil
	}
	if q := p.Sana(); q != nil {
		return &impresionHoja{*q}
	}
	return nil
}

// folio es el papel en puntos.
func (p *impresionHoja) folio() pdfdoc.Folio {
	const k = analisis.PuntosPorMm
	ancho, alto, m := p.Papel()
	return pdfdoc.Folio{Ancho: ancho * k, Alto: alto * k, Arriba: m[0] * k, Derecha: m[1] * k, Abajo: m[2] * k, Izquierda: m[3] * k}
}

// --- PDF ---

// uaHoja pinta cada hoja como se ve: sus medidas, sus rellenos, sus bordes y su formato. Lo
// oculto (a mano, en un grupo contraído o por un filtro) no se imprime.
func uaHoja(d *pdfdoc.Doc, idioma string, m *sheetModel) error {
	l := nuevoLibroImpreso(m, idioma, d)
	visible := m.primeraVisible()
	for i, sd := range m.Sheets {
		if sd.Hidden && i != visible {
			continue
		}
		if err := l.imprimir(l.nombres[i], *l.filtrada(i)); err != nil {
			return err
		}
	}
	return nil
}

// SeleccionImpresa es lo que se imprime en vez del libro: un rango de una hoja, contada desde 0. Sin
// rango, toda ella.
type SeleccionImpresa struct {
	Hoja  int    `json:"sheet"`
	Rango string `json:"range"`
}

// PDFDeSeleccion es el PDF de esa parte de un libro, con el papel, los títulos, los saltos y el
// encabezado de su hoja. No toca el área de impresión que tenga guardada.
func PDFDeSeleccion(ahora time.Time, titulo, idioma string, s *State, que SeleccionImpresa) ([]byte, InformePDF, error) {
	return pdfDeSeleccion(ahora, titulo, idioma, sheetModelOrEmpty(s), que)
}

// PDFDeSeleccionDe es lo mismo del modelo de un libro, como lo tiene abierto la app nativa.
func PDFDeSeleccionDe(ahora time.Time, titulo, idioma, contenido string, que SeleccionImpresa) ([]byte, error) {
	var m sheetModel
	if err := json.Unmarshal([]byte(contenido), &m); err != nil {
		return nil, err
	}
	datos, _, err := pdfDeSeleccion(ahora, titulo, idioma, &m, que)
	return datos, err
}

func pdfDeSeleccion(ahora time.Time, titulo, idioma string, m *sheetModel, que SeleccionImpresa) ([]byte, InformePDF, error) {
	area, ok := "", true
	if que.Rango != "" {
		area, ok = analisis.AreaDeImpresion(que.Rango)
	}
	if !ok || que.Hoja < 0 || que.Hoja >= len(m.Sheets) {
		return nil, InformePDF{}, ErrInvalidFormat
	}
	idioma = cmp.Or(idioma, "es")
	d := pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: titulo, Idioma: idioma, Fecha: ahora})
	l := nuevoLibroImpreso(m, idioma, d)
	sd := l.filtrada(que.Hoja)
	var p impresionHoja
	if q := sd.Print.sana(); q != nil {
		p = *q
	}
	p.Area = area
	sd.Print = &p
	if err := l.imprimir(l.nombres[que.Hoja], *sd); err != nil {
		return nil, InformePDF{}, err
	}
	datos, err := d.Bytes()
	return datos, InformePDF{ImagenesSinAlt: d.SinAlt(), Sustituidos: d.Avisos()}, err
}

// PaginasDeHoja es en qué páginas sale la hoja i de un libro (su modelo, como se guarda); ninguna si
// no hay nada que imprimir o la hoja no cabe. Es lo que enseña la vista de saltos de página de la
// app nativa.
func PaginasDeHoja(contenido string, i int) analisis.Paginas {
	var m sheetModel
	if json.Unmarshal([]byte(contenido), &m) != nil || i < 0 || i >= len(m.Sheets) {
		return analisis.Paginas{}
	}
	l := nuevoLibroImpreso(&m, "", pdfdoc.Nuevo(pdfdoc.Opciones{}))
	h, err := l.hoja(l.nombres[i], l.filtrada(i))
	if err != nil {
		return analisis.Paginas{}
	}
	return h.p.Paginar(h.areas, h.filasFijas, h.colsFijas)
}

// libroImpreso es un libro que se está llevando al papel.
type libroImpreso struct {
	modelo  *sheetModel
	motor   *formula.Engine
	nombres []string
	idioma  string
	doc     *pdfdoc.Doc
}

// hojaImpresa es lo que hace falta para repartir una hoja en páginas.
type hojaImpresa struct {
	p                     *impresionHoja
	areas                 []analisis.AreaImpresa
	filasFijas, colsFijas []analisis.Eje
	flotan                []flotante
}

func (l *libroImpreso) hoja(nombre string, sd *sheetData) (hojaImpresa, error) {
	h := hojaImpresa{p: sd.Print.sana(), flotan: l.flotantes(nombre, sd)}
	if h.p == nil {
		h.p = &impresionHoja{}
	}
	var err error
	if h.areas, err = areasDeImpresion(h.p, *sd, h.flotan); err != nil {
		return h, err
	}
	fijas := func(ref string, medida func(int) float64) (out []analisis.Eje) {
		if t, ok := leerRangoEditable(ref); ok {
			for n := max(t.f1, t.c1); n <= max(t.f2, t.c2) && len(out) < 100; n++ {
				if px := medida(n); px > 0 {
					out = append(out, analisis.Eje{N: n, Medida: px})
				}
			}
		}
		return out
	}
	h.filasFijas, h.colsFijas = fijas(h.p.Rows, sd.altoImpreso), fijas(h.p.Cols, sd.anchoImpreso)
	return h, nil
}

func nuevoLibroImpreso(m *sheetModel, idioma string, d *pdfdoc.Doc) *libroImpreso {
	l := &libroImpreso{modelo: m, idioma: idioma, doc: d}
	l.motor, l.nombres = motorDelLibro(m)
	return l
}

// filtrada es la hoja i con las filas que esconde su filtro ya sabidas.
func (l *libroImpreso) filtrada(i int) *sheetData {
	sd := l.modelo.Sheets[i]
	if sd.AutoFilter != nil {
		sd.filtro = calcularFiltro(sd.AutoFilter, sd, l.motor, l.nombres[i], filasDeTotales(sd))
	}
	return &sd
}

func (l *libroImpreso) imprimir(nombre string, sd sheetData) error {
	h, err := l.hoja(nombre, &sd)
	if err != nil || len(h.areas) == 0 {
		return err
	}
	p, areas := h.p, h.areas
	r := pdfdoc.Rejilla{Folio: p.folio(), Cuadricula: !sd.HideGrid, Pie: nombre + "   ", SaltosFilas: p.RowBreaks, SaltosCols: p.ColBreaks, Marginales: l.marginales(p.HeaderFooter, nombre)}
	for _, c := range sanearCombinadas(sd.Merges) {
		r.Combinadas = append(r.Combinadas, [4]int{c.r1, c.c1, c.r2, c.c2})
	}
	k := p.Escala(areas, h.filasFijas, h.colsFijas)
	r.FilasFijas, r.ColsFijas = analisis.AEscala(h.filasFijas, k), analisis.AEscala(h.colsFijas, k)
	topeF, topeC := 0, 0
	for _, a := range areas {
		topeF, topeC = max(topeF, a.Filas[len(a.Filas)-1].N), max(topeC, a.Cols[len(a.Cols)-1].N)
	}
	a := aspectoDe(l.motor, nombre, &sd, l.idioma, topeF, topeC)
	r.Celda = func(f, c int) pdfdoc.CeldaRejilla {
		out := celdaImpresa(l.motor, nombre, sd, f, c, k)
		a.vestir(&out, f, c, k)
		out.Tramos = tramosImpresos(sd.Cells[A1Ref(f, c)], &out, k)
		return out
	}
	for _, f := range h.flotan {
		r.Objetos = append(r.Objetos, f.aEscala(k))
	}
	for i, a := range areas {
		r.Inicio = i == 0
		r.Filas, r.Cols = analisis.AEscala(a.Filas, k), analisis.AEscala(a.Cols, k)
		l.doc.Rejilla(r)
	}
	return nil
}

// areasDeImpresion son las filas y columnas que se ven de cada área: las que se piden o, si no,
// desde A1 hasta lo último escrito, pintado o puesto encima.
func areasDeImpresion(p *impresionHoja, sd sheetData, flotan []flotante) ([]analisis.AreaImpresa, error) {
	celdas := sortedCells(sd)
	for ref, e := range sd.Styles {
		if r, c, ok := ParseA1(ref); ok && (e.Fill != "" || e.Border != nil) {
			celdas = append(celdas, cellVal{row: r, col: c})
		}
	}
	for _, m := range sanearCombinadas(sd.Merges) {
		celdas = append(celdas, cellVal{row: m.r2, col: m.c2})
	}
	for _, t := range tablasDeAspecto(&sd) {
		celdas = append(celdas, cellVal{row: t.Rect.R2 + 1, col: t.Rect.C2 + 1})
	}
	for k := range minigraficosDe(&sd) {
		celdas = append(celdas, cellVal{row: k.F + 1, col: k.C + 1})
	}
	for _, r := range casillasDe(&sd) {
		celdas = append(celdas, cellVal{row: r.R2 + 1, col: r.C2 + 1})
	}
	geo := geometriaCon(sd, anchoSeriePx, altoSeriePx)
	for _, o := range flotan {
		c, f, _, _ := geo.celda(o.x+o.w-0.01, o.y+o.h-0.01)
		celdas = append(celdas, cellVal{row: f + 1, col: c + 1})
	}
	if len(celdas) == 0 && p.Area == "" {
		return nil, nil
	}
	// Como Excel, desde A1 aunque lo primero escrito esté más allá.
	filas, cols, err := ejesDeRejilla(append(celdas, cellVal{row: 1, col: 1}))
	if err != nil {
		return nil, err
	}
	if p.Area == "" {
		return sinVacias(analisis.AreaImpresa{Filas: ejesImpresos(filas, sd.altoImpreso, &geo.filas), Cols: ejesImpresos(cols, sd.anchoImpreso, &geo.cols)}), nil
	}
	var out []analisis.AreaImpresa
	for a := range strings.SplitSeq(p.Area, ",") {
		t, ok := leerRangoEditable(a)
		if !ok {
			continue
		}
		// Unas columnas o unas filas enteras llegan hasta lo último escrito.
		if t.f1 == 0 {
			t.f1, t.f2 = 1, filas[len(filas)-1]
		}
		if t.c1 == 0 {
			t.c1, t.c2 = 1, cols[len(cols)-1]
		}
		if int64(t.f2-t.f1+1)*int64(t.c2-t.c1+1) > maxCeldasRejilla {
			return nil, ErrDemasiadoGrande
		}
		out = append(out, sinVacias(analisis.AreaImpresa{Filas: ejesImpresos(consecutivos(t.f1, t.f2), sd.altoImpreso, &geo.filas), Cols: ejesImpresos(consecutivos(t.c1, t.c2), sd.anchoImpreso, &geo.cols)})...)
	}
	return out, nil
}

func sinVacias(a analisis.AreaImpresa) []analisis.AreaImpresa {
	if len(a.Filas) == 0 || len(a.Cols) == 0 {
		return nil
	}
	return []analisis.AreaImpresa{a}
}

func ejesImpresos(ns []int, medida func(int) float64, bordes *ejeHoja) []pdfdoc.Eje {
	out := make([]pdfdoc.Eje, 0, len(ns))
	for _, n := range ns {
		if m := medida(n); m > 0 {
			out = append(out, pdfdoc.Eje{N: n, Medida: m, Ini: bordes.borde(n-1) * puntosPorPx})
		}
	}
	return out
}

// altoImpreso y anchoImpreso son la medida de una fila y de una columna (1-based) en puntos; 0
// si no se ve.
func (sd sheetData) altoImpreso(f int) float64 {
	if ocultaUnidad(sd.RowGroups, sd.HiddenRows, f-1) || sd.filtro != nil && sd.filtro.ocultas[f] {
		return 0
	}
	if px, ok := medidaValida(sd.RowHeights[strconv.Itoa(f-1)], maxAltoPx); ok {
		return px * puntosPorPx
	}
	return altoSeriePx * puntosPorPx
}

func (sd sheetData) anchoImpreso(c int) float64 {
	if ocultaUnidad(sd.ColGroups, sd.HiddenCols, c-1) {
		return 0
	}
	if px, ok := medidaValida(sd.ColWidths[strconv.Itoa(c-1)], maxAnchoPx); ok {
		return px * puntosPorPx
	}
	return anchoSeriePx * puntosPorPx
}

// celdaImpresa es el VALOR de una celda con su formato, a escala k.
func celdaImpresa(eng *formula.Engine, hoja string, sd sheetData, f, c int, k float64) pdfdoc.CeldaRejilla {
	ref := A1Ref(f, c)
	est := sd.Styles[ref]
	html := sd.Cells[ref]
	out := pdfdoc.CeldaRejilla{Tam: hojaTamLetra * puntosPorPx * k, Vertical: pdfdoc.Centro, Fondo: sinAlmohadilla(colorHex(est.Fill))}
	if b := est.Border; b != nil {
		out.Bordes = [4]pdfdoc.Borde{bordeImpreso(b.T, b.TC, b.TS, k), bordeImpreso(b.R, b.RC, b.RS, k), bordeImpreso(b.B, b.BC, b.BS, k), bordeImpreso(b.L, b.LC, b.LS, k)}
	}
	if html == "" {
		return out
	}
	partes := formula.LeerCelda(html)
	texto := cellShown(eng, hoja, sd, ref)
	if est.Hidden && sd.Protect != nil && strings.TrimSpace(texto) == "" {
		return out
	}
	out.Fragmento = pdfdoc.Fragmento{
		Texto: texto, Negrita: partes.Negrita, Cursiva: partes.Cursiva, Subrayado: est.U, Tachado: est.S,
		Color: sinAlmohadilla(colorHex(est.Color)), Familia: familiaPDF(est.Font, ""),
	}
	if est.subrayadoDoble() {
		out.Raya.Clase = efectos.RayaDoble
	}
	switch {
	case est.Sup:
		out.Indice = 1
	case est.Sub:
		out.Indice = -1
	}
	if est.Size > 0 {
		out.Tam = float64(est.Size) * k
	}
	v, _ := eng.GetValue(hoja, ref)
	_, numero := v.(float64)
	switch {
	case partes.Alinear == "center":
		out.Alinear = pdfdoc.Centro
	case partes.Alinear == "right", partes.Alinear == "" && numero:
		out.Alinear = pdfdoc.Derecha
	default:
		out.Desborda = true
	}
	switch est.Valign {
	case "top":
		out.Vertical = pdfdoc.Izquierda
	case "bottom":
		out.Vertical = pdfdoc.Derecha
	}
	out.Ajustar = est.Wrap
	out.Reducir = est.Shrink || numero // un número cortado es otro número
	out.Giro = float64(est.Rot)
	out.Sangria = float64(min(est.Indent, maxSangria)) * 9 * puntosPorPx * k
	return out
}

func bordeImpreso(hay bool, color, trazo string, k float64) pdfdoc.Borde {
	if !hay {
		return pdfdoc.Borde{}
	}
	b := pdfdoc.Borde{Grosor: 0.75, Color: sinAlmohadilla(colorHex(color))}
	switch trazo {
	case "medium":
		b.Grosor = 1.5
	case "thick", "double": // el doble, en papel, como uno grueso
		b.Grosor = 2.25
	case "dashed":
		b.Trazo = "3 2"
	case "dotted":
		b.Trazo = "1 1"
	}
	b.Grosor = max(b.Grosor*min(k, 1), 0.3)
	return b
}

// --- Excel ---

const (
	nombreAreaXlsx    = "_xlnm.Print_Area"
	nombreTitulosXlsx = "_xlnm.Print_Titles"
)

// ajusteXlsx es el `pageSetUpPr` de sheetPr: sin él Excel no mira a cuántas páginas se ajusta.
func (p *impresionHoja) ajusteXlsx() string {
	if p == nil || p.Scale > 0 {
		return ""
	}
	return `<pageSetUpPr fitToPage="1"/>`
}

// paginaXlsx son los `pageMargins` y el `pageSetup` de la hoja; "" sin nada que decir.
func (p *impresionHoja) paginaXlsx() string {
	if p == nil {
		return ""
	}
	m := p.Margenes()
	pulgadas := func(mm float64) string {
		return strconv.FormatFloat(math.Round(mm/mmPorPulgada*1000)/1000, 'f', -1, 64)
	}
	x := `<pageMargins left="` + pulgadas(m[3]) + `" right="` + pulgadas(m[1]) + `" top="` + pulgadas(m[0]) + `" bottom="` + pulgadas(m[2]) +
		`" header="0.3" footer="0.3"/><pageSetup paperSize="` + papelesXlsx[p.Paper] + `"`
	if p.Scale > 0 {
		x += ` scale="` + strconv.Itoa(p.Scale) + `"`
	} else {
		w, h := p.Ajuste()
		x += ` fitToWidth="` + strconv.Itoa(w) + `" fitToHeight="` + strconv.Itoa(h) + `"`
	}
	if p.Landscape {
		x += ` orientation="landscape"`
	}
	return x + `/>`
}

// saltosXlsx son los `rowBreaks` y los `colBreaks` de la hoja (ECMA-376 §18.3.1.74 y §18.3.1.14): el
// `id` de cada uno cuenta las filas o columnas que tiene delante.
func (p *impresionHoja) saltosXlsx() string {
	if p == nil {
		return ""
	}
	lista := func(tag string, saltos []int, tope int) string {
		if len(saltos) == 0 {
			return ""
		}
		n := strconv.Itoa(len(saltos))
		var b strings.Builder
		b.WriteString(`<` + tag + ` count="` + n + `" manualBreakCount="` + n + `">`)
		for _, s := range saltos {
			b.WriteString(`<brk id="` + strconv.Itoa(s-1) + `" max="` + strconv.Itoa(tope-1) + `" man="1"/>`)
		}
		return b.String() + `</` + tag + `>`
	}
	return lista("rowBreaks", p.RowBreaks, maxColumnasHoja) + lista("colBreaks", p.ColBreaks, maxFilasHoja)
}

// saltosDeXlsx lee los de un eje, sin los que Excel calculó él.
func saltosDeXlsx(dec *xml.Decoder, se xml.StartElement) (out []int) {
	var x struct {
		Brk []struct {
			ID  int    `xml:"id,attr"`
			Man string `xml:"man,attr"`
		} `xml:"brk"`
	}
	_ = dec.DecodeElement(&x, &se)
	for _, b := range x.Brk {
		if b.Man == "1" || b.Man == "true" {
			out = append(out, b.ID+1)
		}
	}
	return out
}

// nombresImpresionXlsx son los nombres reservados con el área y los títulos de la hoja i.
func (p *impresionHoja) nombresImpresionXlsx(i int, hoja string) string {
	if p == nil {
		return ""
	}
	nombre := func(n string, rangos ...string) string {
		var refs []string
		for _, r := range rangos {
			if t, ok := leerRangoEditable(r); ok {
				refs = append(refs, hojaCitada(hoja)+"!"+absolutoDe(t))
			}
		}
		if len(refs) == 0 {
			return ""
		}
		return `<definedName name="` + n + `" localSheetId="` + strconv.Itoa(i) + `">` + xmlEscape(strings.Join(refs, ",")) + `</definedName>`
	}
	return nombre(nombreAreaXlsx, strings.Split(p.Area, ",")...) + nombre(nombreTitulosXlsx, p.Cols, p.Rows)
}

func absolutoDe(r rangoEditable) string {
	switch {
	case r.f1 == 0:
		return "$" + ColumnToLetters(r.c1) + ":$" + ColumnToLetters(r.c2)
	case r.c1 == 0:
		return fmt.Sprintf("$%d:$%d", r.f1, r.f2)
	}
	return celdaAbs(r.f1, r.c1) + ":" + celdaAbs(r.f2, r.c2)
}

// papelXlsx son los elementos de una hoja que dicen cómo se imprime.
type papelXlsx struct {
	Ajustar  bool
	Margenes *margenesXlsx
	Pagina   *paginaXlsx

	SaltosFilas, SaltosCols []int
	Encabezado              *analisis.EncabezadoHoja
}

type ajustePaginaXlsx struct {
	Ajustar string `xml:"fitToPage,attr"`
}

type margenesXlsx struct {
	Izquierda float64 `xml:"left,attr"`
	Derecha   float64 `xml:"right,attr"`
	Arriba    float64 `xml:"top,attr"`
	Abajo     float64 `xml:"bottom,attr"`
}

type paginaXlsx struct {
	Papel       string `xml:"paperSize,attr"`
	Escala      int    `xml:"scale,attr"`
	Ancho       *int   `xml:"fitToWidth,attr"`
	Alto        *int   `xml:"fitToHeight,attr"`
	Orientacion string `xml:"orientation,attr"`
}

// impresionesDeXlsx pone en cada hoja lo que ella y los nombres reservados del libro dicen.
func impresionesDeXlsx(m *sheetModel, nombres []xlsxDefinedName) {
	for i := range m.Sheets {
		area, titulos := "", ""
		for _, n := range nombres {
			if n.Local == nil || *n.Local != i {
				continue
			}
			switch n.Name {
			case nombreAreaXlsx:
				area = n.Ref
			case nombreTitulosXlsx:
				titulos = n.Ref
			}
		}
		if x := m.Sheets[i].papel; x != nil {
			m.Sheets[i].Print = impresionDeXlsx(*x, area, titulos)
		}
	}
}

// impresionDeXlsx lee lo que la hoja y los nombres reservados dicen. Una hoja que solo trae lo
// de serie de Excel se queda sin nada: así se ajusta a lo ancho en vez de partirse.
func impresionDeXlsx(x papelXlsx, area, titulos string) *impresionHoja {
	var p impresionHoja
	if m := x.Margenes; m != nil {
		p.Margins = margenesLeidos(m.Arriba*mmPorPulgada, m.Derecha*mmPorPulgada, m.Abajo*mmPorPulgada, m.Izquierda*mmPorPulgada)
	}
	escala := 0
	if g := x.Pagina; g != nil {
		p.Landscape = g.Orientacion == "landscape"
		for n, t := range papelesXlsx {
			if t == g.Papel {
				p.Paper = n
			}
		}
		escala = g.Escala
		if x.Ajustar {
			p.FitW, p.FitH = 1, 1
			if g.Ancho != nil {
				p.FitW = *g.Ancho
			}
			if g.Alto != nil {
				p.FitH = *g.Alto
			}
		}
	} else if x.Ajustar {
		p.FitW, p.FitH = 1, 1
	}
	p.Area = strings.Join(rangosSinHoja(area), ",")
	p.RowBreaks, p.ColBreaks, p.HeaderFooter = x.SaltosFilas, x.SaltosCols, x.Encabezado
	for _, r := range rangosSinHoja(titulos) {
		p.titulo(r)
	}
	if p.FitW == 0 && p.FitH == 0 && escala != 0 && escala != 100 {
		p.Scale = escala
	}
	return p.leida()
}

// leida cierra lo leído de un fichero: si dice algo y no cómo se ajusta, va a tamaño real.
func (p *impresionHoja) leida() *impresionHoja {
	out := p.sana()
	if out != nil && out.Scale == 0 && out.FitW == 0 && out.FitH == 0 {
		out.Scale = 100
	}
	if out != nil && out.FitW == 1 && out.FitH == 0 {
		out.FitW = 0 // lo de serie
		if out.Vacia() {
			return nil
		}
	}
	return out
}

func (p *impresionHoja) titulo(r string) {
	if t, ok := leerRangoEditable(r); ok {
		if t.c1 == 0 {
			p.Rows = r
		} else if t.f1 == 0 {
			p.Cols = r
		}
	}
}

// margenesLeidos son nil si se parecen a los de serie de Excel o de Calc.
func margenesLeidos(m ...float64) []float64 {
	propios := false
	for i := range m {
		m[i] = math.Round(m[i]*10) / 10
		propios = propios || math.Abs(m[i]-analisis.MargenesDeSerie[i]) > 2.5
	}
	if !propios {
		return nil
	}
	return m
}

// rangosSinHoja son los rangos de una lista de Excel (`'Hoja 1'!$A$1:$B$2,…`) o de ODF
// (`'Hoja 1'.A1:'Hoja 1'.B2 …`), ya sin la hoja.
func rangosSinHoja(lista string) []string {
	var out []string
	citado := false
	fuera := func(sep string) func(rune) bool {
		citado = false
		return func(r rune) bool {
			if r == '\'' {
				citado = !citado
			}
			return !citado && strings.ContainsRune(sep, r)
		}
	}
	for _, trozo := range strings.FieldsFunc(lista, fuera(", ")) {
		extremos := strings.FieldsFunc(trozo, fuera(":"))
		for i, e := range extremos {
			extremos[i] = strings.ReplaceAll(e[strings.LastIndexAny(e, "!.")+1:], "$", "")
		}
		if r, ok := leerRangoEditable(strings.Join(extremos, ":")); ok {
			out = append(out, analisis.Rango{C1: r.c1, F1: r.f1, C2: r.c2, F2: r.f2}.A1())
		}
	}
	return out
}

// --- ODF ---

// areaODS es el `table:print-ranges` de una hoja.
func (p *impresionHoja) areaODS(hoja string) string {
	if p == nil {
		return ""
	}
	var out []string
	for a := range strings.SplitSeq(p.Area, ",") {
		r, ok := leerRangoEditable(a)
		if !ok {
			continue
		}
		if r.f1 == 0 { // ODF no tiene columnas ni filas enteras aquí
			r.f1, r.f2 = 1, maxFilasHoja
		}
		if r.c1 == 0 {
			r.c1, r.c2 = 1, maxColumnasHoja
		}
		out = append(out, hojaODS(hoja)+"."+A1Ref(r.f1, r.c1)+":"+hojaODS(hoja)+"."+A1Ref(r.f2, r.c2))
	}
	if len(out) == 0 {
		return ""
	}
	return ` table:print-ranges="` + xmlEscape(strings.Join(out, " ")) + `"`
}

// titulosDe son las filas o las columnas que se repiten; el rango vacío si ninguna.
func (p *impresionHoja) titulosDe(cols bool) rangoEditable {
	if p == nil {
		return rangoEditable{}
	}
	ref := p.Rows
	if cols {
		ref = p.Cols
	}
	r, _ := leerRangoEditable(ref)
	return r
}

// saltos son los puestos a mano en las columnas o en las filas.
func (p *impresionHoja) saltos(cols bool) []int {
	switch {
	case p == nil:
		return nil
	case cols:
		return p.ColBreaks
	}
	return p.RowBreaks
}

func ultimoSalto(saltos []int) int {
	if len(saltos) == 0 {
		return 0
	}
	return slices.Max(saltos)
}

// corteODS es el `fo:break-before` de una fila o de una columna (ODF 1.3 §20.182).
func corteODS(salto bool) string {
	if salto {
		return "page"
	}
	return "auto"
}

// cortesDeSaltos separa de sus vecinas la que lleva el salto: su estilo es solo suyo.
func cortesDeSaltos(cs, saltos []int) []int {
	for _, s := range saltos {
		cs = append(cs, s, s+1)
	}
	slices.Sort(cs)
	return slices.Compact(cs)
}

// conSaltosODS añade los de unas filas o columnas repetidas, desde n.
func conSaltosODS(saltos []int, n, veces int) []int {
	for i := range min(veces, maxFilasConAlto-len(saltos)) {
		saltos = append(saltos, n+i)
	}
	return saltos
}

// cabeceraODS envuelve en `table-header-rows` (o `-columns`) las unidades que se repiten.
type cabeceraODS struct {
	ini, fin int
	tag      string
	abierta  bool
}

// titulosODS no pone la cabecera si un grupo del esquema la cruza: ODF no deja abrir uno dentro.
func titulosODS(r rangoEditable, grupos []grupoODS, tag string) *cabeceraODS {
	c := &cabeceraODS{ini: max(r.f1, r.c1), fin: max(r.f2, r.c2), tag: tag}
	if slices.ContainsFunc(grupos, func(g grupoODS) bool { return g.ini <= c.fin && g.fin >= c.ini }) {
		c.ini, c.fin = 0, 0
	}
	return c
}

func (c *cabeceraODS) cortes(cs []int) []int {
	if c.ini > 0 {
		cs = append(cs, c.ini, c.fin+1)
		slices.Sort(cs)
	}
	return slices.Compact(cs)
}

// avanzar cierra la cabecera antes que los grupos que empiezan en u, y la abre después.
func (c *cabeceraODS) avanzar(u int, b *strings.Builder, pila *pilaODS) {
	if u > c.fin {
		c.cerrar(b)
	}
	pila.avanzar(u, b)
	if u == c.ini {
		c.abierta = true
		b.WriteString(`<table:` + c.tag + `>`)
	}
}

func (c *cabeceraODS) cerrar(b *strings.Builder) {
	if c.abierta {
		c.abierta = false
		b.WriteString(`</table:` + c.tag + `>`)
	}
}

// maestraDe registra la página maestra de una hoja y dice cómo se llama.
func (o *odsStyles) maestraDe(p *impresionHoja) string {
	if p == nil {
		return ""
	}
	t := analisis.MedidasPapel[p.Paper]
	orientacion := "portrait"
	if p.Landscape {
		t[0], t[1], orientacion = t[1], t[0], "landscape"
	}
	m := p.Margenes()
	mm := func(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) + "mm" }
	altos := ""
	if p.HeaderFooter != nil {
		m[0], m[2], altos = disenoMarginales(m, mm)
	}
	x := `fo:page-width="` + mm(t[0]) + `" fo:page-height="` + mm(t[1]) + `" style:print-orientation="` + orientacion +
		`" fo:margin-top="` + mm(m[0]) + `" fo:margin-right="` + mm(m[1]) + `" fo:margin-bottom="` + mm(m[2]) + `" fo:margin-left="` + mm(m[3]) + `"`
	if p.Scale > 0 {
		x += ` style:scale-to="` + strconv.Itoa(p.Scale) + `%"`
	} else {
		w, h := p.Ajuste()
		x += ` style:scale-to-X="` + strconv.Itoa(w) + `" style:scale-to-Y="` + strconv.Itoa(h) + `"`
	}
	marginales := o.marginalesODS(p.HeaderFooter)
	clave := "mp:" + x + altos + marginales
	if n, ok := o.seen[clave]; ok {
		return n
	}
	o.n++
	n := "Pagina" + strconv.Itoa(o.n)
	o.seen[clave] = n
	o.paginas.WriteString(`<style:page-layout style:name="pm` + n + `"><style:page-layout-properties ` + x + `/>` + altos + `</style:page-layout>`)
	o.maestras.WriteString(`<style:master-page style:name="` + n + `" style:page-layout-name="pm` + n + `">` + marginales + `</style:master-page>`)
	return n
}

func (o *odsStyles) paginasODS() string {
	if o.maestras.Len() == 0 {
		return ""
	}
	return `<office:automatic-styles>` + o.paginas.String() + `</office:automatic-styles><office:master-styles>` + o.maestras.String() + `</office:master-styles>`
}

func mmDeODS(v string) float64 { return longitudPx(v) * mmPorPulgada / 96 }

// impresionDeODS lee un `style:page-layout-properties`.
func impresionDeODS(se xml.StartElement) *disenoODS {
	mm := func(attr string) float64 { return mmDeODS(attrLocal(se, attr)) }
	p := &disenoODS{impresionHoja: impresionHoja{analisis.Impresion{Landscape: attrLocal(se, "print-orientation") == "landscape"}}}
	ancho, alto := mm("page-width"), mm("page-height")
	if p.Landscape {
		ancho, alto = alto, ancho
	}
	for n, t := range analisis.MedidasPapel {
		if math.Abs(t[0]-ancho) < 1 && math.Abs(t[1]-alto) < 1 {
			p.Paper = n
		}
	}
	if attrLocal(se, "margin-top") != "" {
		p.propios, p.margenes = true, [4]float64{mm("margin-top"), mm("margin-right"), mm("margin-bottom"), mm("margin-left")}
	}
	p.FitW, _ = strconv.Atoi(attrLocal(se, "scale-to-X"))
	p.FitH, _ = strconv.Atoi(attrLocal(se, "scale-to-Y"))
	if n, err := strconv.Atoi(strings.TrimSuffix(attrLocal(se, "scale-to"), "%")); err == nil && n != 100 {
		p.Scale = n
	}
	return p
}

// impresionDe es cómo se imprime una hoja de un .ods: su página maestra, su área, sus cabeceras y
// sus saltos.
func (e *odsEstilos) impresionDe(estilo, area string, sd *sheetData) *impresionHoja {
	p, titulos := impresionHoja{}, sd.titulos
	if e != nil {
		if m := e.maestras[estilo]; e.papeles[e.paginas[m]] != nil {
			p = e.papeles[e.paginas[m]].conMarginales(e.encabezados[m])
		}
	}
	areas := rangosSinHoja(area)
	for i, a := range areas { // lo que llega al borde de la hoja son columnas o filas enteras
		if r, ok := leerRangoEditable(a); ok && r.c1 > 0 && r.f1 > 0 {
			if r.f1 == 1 && r.f2 >= maxFilasHoja {
				r.f1, r.f2 = 0, 0
			} else if r.c1 == 1 && r.c2 >= maxColumnasHoja {
				r.c1, r.c2 = 0, 0
			}
			areas[i] = analisis.Rango{C1: r.c1, F1: r.f1, C2: r.c2, F2: r.f2}.A1()
		}
	}
	p.Area = strings.Join(areas, ",")
	p.RowBreaks, p.ColBreaks = sd.saltosFilas, sd.saltosCols
	if titulos.f1 > 0 && titulos.f2 >= titulos.f1 {
		p.Rows = analisis.Rango{F1: titulos.f1, F2: titulos.f2}.A1()
	}
	if titulos.c1 > 0 && titulos.c2 >= titulos.c1 {
		p.Cols = analisis.Rango{C1: titulos.c1, C2: titulos.c2}.A1()
	}
	return p.leida()
}
