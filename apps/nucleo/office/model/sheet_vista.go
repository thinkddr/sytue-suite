// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// La vista de una hoja —lo inmovilizado o partido, la cuadrícula y los encabezados— y la hoja que
// se abre.
// En un .xlsx va con cada hoja; en un .ods, en settings.xml. Y lo que un libro trae y aquí no se
// guarda, que se dice en vez de callarlo.

// paneles son las columnas y las filas inmovilizadas.
type paneles struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// panelesDe son los de un fichero, dentro de la rejilla; nil si no hay.
func panelesDe(cols, filas int) *paneles {
	p := paneles{Cols: min(max(cols, 0), maxColumnasHoja-1), Rows: min(max(filas, 0), maxFilasHoja-1)}
	if p == (paneles{}) {
		return nil
	}
	return &p
}

// panelXlsx es el `<pane>` de una vista.
type panelXlsx struct {
	Cols   float64 `xml:"xSplit,attr"`
	Filas  float64 `xml:"ySplit,attr"`
	Abre   string  `xml:"topLeftCell,attr"`
	Estado string  `xml:"state,attr"`
}

// Una ventana dividida se guarda por lo que miden los primeros paneles, y ahí el fichero cuenta
// también sus encabezados: lo que ocupan de serie los de Excel y los de LibreOffice, en px. Un
// .xlsx lo dice en vigésimos de punto (ECMA-376 §18.3.1.66) y un .ods, en px.
const (
	anchoNumerosFila  = 26
	altoLetrasColumna = 20
	twipsPorPx        = 15
)

// partida es la ventana solo dividida; nil si no lo está.
func (p *panelXlsx) partida() *analisis.Division {
	if p == nil || p.Estado != "split" && p.Estado != "" {
		return nil
	}
	fila, col, _ := ParseA1(p.Abre)
	return divisionDe(p.Cols/twipsPorPx, p.Filas/twipsPorPx, col-1, fila-1)
}

// divisionDe es la de un fichero que cuenta los encabezados.
func divisionDe(x, y float64, col, fila int) *analisis.Division {
	quitar := func(px, cabecera float64) float64 {
		if px <= 0 {
			return 0
		}
		return max(px-cabecera, analisis.PanelMin)
	}
	return analisis.SanearDivision(map[string]any{
		"x": quitar(x, anchoNumerosFila), "col": float64(col), "y": quitar(y, altoLetrasColumna), "row": float64(fila),
	})
}

// dividida es la ventana dividida de la hoja, si manda: lo inmovilizado gana.
func (s sheetData) dividida() *analisis.Division {
	if s.Freeze != nil && *s.Freeze != (paneles{}) || !s.Split.Hay() {
		return nil
	}
	return s.Split
}

// inmovil son los paneles que no se mueven.
func (p *panelXlsx) inmovil() *paneles {
	if p == nil || p.Estado != "frozen" && p.Estado != "frozenSplit" {
		return nil
	}
	return panelesDe(int(p.Cols), int(p.Filas))
}

// vistaHojaXlsx son los `sheetViews` de una hoja que no se ve como las de serie.
func vistaHojaXlsx(sd sheetData) string {
	if !sd.HideGrid && !sd.HideHeadings && sd.Freeze == nil && sd.dividida() == nil {
		return ""
	}
	x := `<sheetViews><sheetView`
	if sd.HideGrid {
		x += ` showGridLines="0"`
	}
	if sd.HideHeadings {
		x += ` showRowColHeaders="0"`
	}
	x += ` workbookViewId="0"`
	if p := sd.Freeze; p != nil && *p != (paneles{}) {
		return x + `>` + paneXlsx(p.Cols, p.Rows, p.Cols, p.Rows, "frozen") + `</sheetView></sheetViews>`
	}
	if d := sd.dividida(); d != nil {
		xs, ys := 0, 0
		if d.X > 0 {
			xs = (d.X + anchoNumerosFila) * twipsPorPx
		}
		if d.Y > 0 {
			ys = (d.Y + altoLetrasColumna) * twipsPorPx
		}
		return x + `>` + paneXlsx(xs, ys, d.Col, d.Row, "split") + `</sheetView></sheetViews>`
	}
	return x + `/></sheetViews>`
}

// paneXlsx es el `<pane>` de una vista partida en (xs, ys), con la celda que abre el último panel.
func paneXlsx(xs, ys, col, fila int, estado string) string {
	x, activo := `<pane`, "bottomRight"
	if xs > 0 {
		x += ` xSplit="` + strconv.Itoa(xs) + `"`
	} else {
		activo = "bottomLeft"
	}
	if ys > 0 {
		x += ` ySplit="` + strconv.Itoa(ys) + `"`
	} else {
		activo = "topRight"
	}
	return x + ` topLeftCell="` + A1Ref(fila+1, col+1) + `" activePane="` + activo +
		`" state="` + estado + `"/><selection pane="` + activo + `"/>`
}

// ejeODS es cómo se parte un eje de la vista en settings.xml: `modo` 2 si es lo inmovilizado y 1
// si solo está dividido, por dónde, y qué columna o fila abre el segundo trozo.
type ejeODS struct {
	modo        string
	corte, abre int
}

// ejesODS son los dos de una hoja, a lo ancho y a lo alto; nil si no está partida.
func ejesODS(sd sheetData) []ejeODS {
	eje := func(modo string, n, corte, abre int) ejeODS {
		if n <= 0 {
			return ejeODS{}
		}
		return ejeODS{modo: modo, corte: corte, abre: abre}
	}
	if p := sd.Freeze; p != nil && *p != (paneles{}) {
		return []ejeODS{eje("2", p.Cols, p.Cols, p.Cols), eje("2", p.Rows, p.Rows, p.Rows)}
	}
	if d := sd.dividida(); d != nil {
		return []ejeODS{eje("1", d.X, d.X+anchoNumerosFila, d.Col), eje("1", d.Y, d.Y+altoLetrasColumna, d.Row)}
	}
	return nil
}

// ajustesODS es settings.xml: la hoja que se abre y la vista de cada una. "" si todo es lo de
// serie.
func ajustesODS(m *sheetModel) string {
	item := func(nombre, tipo, valor string) string {
		return `<config:config-item config:name="` + nombre + `" config:type="` + tipo + `">` + valor + `</config:config-item>`
	}
	activa := m.primeraVisible()
	propia := activa > 0
	var hojas strings.Builder
	for i, sd := range m.Sheets {
		if sd.Name == "" {
			sd.Name = "Hoja" + strconv.Itoa(i+1)
		}
		hojas.WriteString(`<config:config-item-map-entry config:name="` + xmlEscape(sd.Name) + `">`)
		if ejes := ejesODS(sd); ejes != nil {
			propia = true
			for i, eje := range ejes {
				if eje.modo == "" {
					continue
				}
				nombre, trozo := "Horizontal", "PositionRight"
				if i > 0 {
					nombre, trozo = "Vertical", "PositionBottom"
				}
				hojas.WriteString(item(nombre+"SplitMode", "short", eje.modo) +
					item(nombre+"SplitPosition", "int", strconv.Itoa(eje.corte)) + item(trozo, "int", strconv.Itoa(eje.abre)))
			}
			cuadrante := "3" // abajo a la derecha
			if ejes[0].modo == "" {
				cuadrante = "2"
			} else if ejes[1].modo == "" {
				cuadrante = "1"
			}
			hojas.WriteString(item("ActiveSplitRange", "short", cuadrante))
		}
		propia = propia || sd.HideGrid || sd.HideHeadings
		hojas.WriteString(item("ShowGrid", "boolean", strconv.FormatBool(!sd.HideGrid)) +
			item("HasColumnRowHeaders", "boolean", strconv.FormatBool(!sd.HideHeadings)) + `</config:config-item-map-entry>`)
	}
	if !propia {
		return ""
	}
	nombre := m.Sheets[activa].Name
	if nombre == "" {
		nombre = "Hoja" + strconv.Itoa(activa+1)
	}
	return xmlHeader + `<office:document-settings xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
		`xmlns:config="urn:oasis:names:tc:opendocument:xmlns:config:1.0" xmlns:ooo="http://openoffice.org/2004/office" office:version="1.3">` +
		`<office:settings><config:config-item-set config:name="ooo:view-settings"><config:config-item-map-indexed config:name="Views">` +
		`<config:config-item-map-entry>` + item("ViewId", "string", "view1") +
		`<config:config-item-map-named config:name="Tables">` + hojas.String() + `</config:config-item-map-named>` +
		item("ActiveTable", "string", xmlEscape(nombre)) +
		`</config:config-item-map-entry></config:config-item-map-indexed></config:config-item-set></office:settings></office:document-settings>`
}

// vistasODS es lo que dice settings.xml.
type vistasODS struct {
	activa string
	hojas  map[string]map[string]string // por hoja, sus ajustes por nombre
}

type itemODS struct {
	Nombre string `xml:"name,attr"`
	Valor  string `xml:",chardata"`
}

func leerVistasODS(raw []byte) vistasODS {
	var x struct {
		Vistas []struct {
			Nombre string `xml:"name,attr"`
			Items  []struct {
				Items  []itemODS `xml:"config-item"`
				Tablas []struct {
					Nombre string `xml:"name,attr"`
					Hojas  []struct {
						Nombre string    `xml:"name,attr"`
						Items  []itemODS `xml:"config-item"`
					} `xml:"config-item-map-entry"`
				} `xml:"config-item-map-named"`
			} `xml:"config-item-map-entry"`
		} `xml:"settings>config-item-set>config-item-map-indexed"`
	}
	v := vistasODS{hojas: map[string]map[string]string{}}
	if xml.Unmarshal(raw, &x) != nil {
		return v
	}
	for _, vista := range x.Vistas {
		if vista.Nombre != "Views" || len(vista.Items) == 0 {
			continue
		}
		for _, it := range vista.Items[0].Items {
			if it.Nombre == "ActiveTable" {
				v.activa = it.Valor
			}
		}
		for _, t := range vista.Items[0].Tablas {
			for _, h := range t.Hojas {
				v.hojas[h.Nombre] = map[string]string{}
				for _, it := range h.Items {
					v.hojas[h.Nombre][it.Nombre] = it.Valor
				}
			}
		}
	}
	return v
}

// poner deja en el modelo la vista de cada hoja. Las hojas van con el nombre del fichero.
func (v vistasODS) poner(m *sheetModel) {
	for i := range m.Sheets {
		sd := &m.Sheets[i]
		if sd.Name == v.activa {
			m.Active = i
		}
		h := v.hojas[sd.Name]
		numero := func(k string) int { n, _ := strconv.Atoi(h[k]); return n }
		corte := func(eje, modo string) int { // 2 es inmovilizada; 1, solo dividida
			if h[eje+"SplitMode"] != modo {
				return 0
			}
			return numero(eje + "SplitPosition")
		}
		sd.Freeze = panelesDe(corte("Horizontal", "2"), corte("Vertical", "2"))
		if sd.Freeze == nil {
			sd.Split = divisionDe(float64(corte("Horizontal", "1")), float64(corte("Vertical", "1")), numero("PositionRight"), numero("PositionBottom"))
		}
		sd.HideGrid, sd.HideHeadings = h["ShowGrid"] == "false", h["HasColumnRowHeaders"] == "false"
	}
}

// Lo que un libro puede traer y aquí no se guarda: las claves de `lost`, que cada app dice en su
// idioma (`sheet.lost.*`).
const (
	perdidasMacros = "macros"
	perdidasImagen = "images"
)

var reDibujoXlsx = expresion.Perezosa(`<(?:\w+:)?(?:pic|sp|cxnSp|contentPart|relIds)[ />]`)

// macrosXlsx dice si un .xlsx (o un .xlsm) trae macros.
func macrosXlsx(files map[string][]byte) bool {
	for ruta := range files {
		if strings.HasSuffix(ruta, "vbaProject.bin") || strings.Contains(ruta, "/macrosheets/") {
			return true
		}
	}
	return false
}

// macrosODS es lo mismo de un .ods.
func macrosODS(files map[string][]byte) bool {
	for ruta := range files {
		if strings.HasPrefix(ruta, "Scripts/") && !strings.HasSuffix(ruta, "/") ||
			strings.HasPrefix(ruta, "Basic/") && !strings.HasSuffix(ruta, "/") && !strings.Contains(ruta, "script-l") {
			return true
		}
	}
	return false
}

// perdidas es lo que traía el fichero y el modelo no guarda: las macros y los dibujos que no se
// han podido leer.
func (m *sheetModel) perdidas(macros bool) (out []string) {
	if macros {
		out = append(out, perdidasMacros)
	}
	if slices.ContainsFunc(m.Sheets, func(s sheetData) bool { return s.sinFiguras }) {
		out = append(out, perdidasImagen)
	}
	return out
}

// perdidasDelLibro son las que lleva dentro el modelo de un libro recién convertido.
func perdidasDelLibro(kind Kind, content string) []string {
	if kind != KindSpreadsheet || !strings.Contains(content, `"lost":[`) {
		return nil
	}
	var m struct {
		Lost []string `json:"lost"`
	}
	if json.Unmarshal([]byte(content), &m) != nil {
		return nil
	}
	return m.Lost
}

// maxVigiladas son las celdas que caben en la ventana de inspección, como en los editores.
const maxVigiladas = 200

// sanearVigiladas deja las celdas sueltas de la hoja, sin repetir.
func sanearVigiladas(refs []string) (out []string) {
	for _, x := range refs {
		r, ok := formula.ParseRangeRef(x)
		if !ok || r.C1 != r.C2 || r.R1 != r.R2 || r.C1 >= maxColumnasHoja || r.R1 >= maxFilasHoja || len(out) >= maxVigiladas {
			continue
		}
		if ref := formula.NumToCol(r.C1) + strconv.Itoa(r.R1+1); !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	return out
}

// vigiladasXlsx son las `cellWatches` (ECMA-376 §18.3.1.8), que van tras los saltos de página.
func vigiladasXlsx(refs []string) string {
	refs = sanearVigiladas(refs)
	if len(refs) == 0 {
		return ""
	}
	return `<cellWatches><cellWatch r="` + strings.Join(refs, `"/><cellWatch r="`) + `"/></cellWatches>`
}

func vigiladasDeXlsx(dec *xml.Decoder, se xml.StartElement) []string {
	var x struct {
		Celdas []struct {
			R string `xml:"r,attr"`
		} `xml:"cellWatch"`
	}
	_ = dec.DecodeElement(&x, &se)
	refs := make([]string, len(x.Celdas))
	for i, c := range x.Celdas {
		refs[i] = c.R
	}
	return sanearVigiladas(refs)
}
