// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// La vista de una hoja —lo inmovilizado, la cuadrícula y los encabezados— y la hoja que se abre.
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
	Estado string  `xml:"state,attr"`
}

// inmovil son los paneles que no se mueven. Los de una ventana solo dividida van en puntos, y
// aquí no los hay.
func (p *panelXlsx) inmovil() *paneles {
	if p == nil || p.Estado != "frozen" && p.Estado != "frozenSplit" {
		return nil
	}
	return panelesDe(int(p.Cols), int(p.Filas))
}

// vistaHojaXlsx son los `sheetViews` de una hoja que no se ve como las de serie.
func vistaHojaXlsx(sd sheetData) string {
	if !sd.HideGrid && !sd.HideHeadings && sd.Freeze == nil {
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
		x += `><pane`
		activo := "bottomRight"
		if p.Cols > 0 {
			x += ` xSplit="` + strconv.Itoa(p.Cols) + `"`
		} else {
			activo = "bottomLeft"
		}
		if p.Rows > 0 {
			x += ` ySplit="` + strconv.Itoa(p.Rows) + `"`
		} else {
			activo = "topRight"
		}
		return x + ` topLeftCell="` + A1Ref(p.Rows+1, p.Cols+1) + `" activePane="` + activo +
			`" state="frozen"/><selection pane="` + activo + `"/></sheetView></sheetViews>`
	}
	return x + `/></sheetViews>`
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
		if p := sd.Freeze; p != nil {
			propia = true
			for _, eje := range []struct {
				modo, sitio, trozo string
				n                  int
			}{{"HorizontalSplitMode", "HorizontalSplitPosition", "PositionRight", p.Cols}, {"VerticalSplitMode", "VerticalSplitPosition", "PositionBottom", p.Rows}} {
				if eje.n > 0 {
					n := strconv.Itoa(eje.n)
					hojas.WriteString(item(eje.modo, "short", "2") + item(eje.sitio, "int", n) + item(eje.trozo, "int", n))
				}
			}
			cuadrante := "3" // abajo a la derecha
			if p.Cols == 0 {
				cuadrante = "2"
			} else if p.Rows == 0 {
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
		fijo := func(modo, sitio string) int {
			if h[modo] != "2" { // 1 es solo dividida
				return 0
			}
			n, _ := strconv.Atoi(h[sitio])
			return n
		}
		sd.Freeze = panelesDe(fijo("HorizontalSplitMode", "HorizontalSplitPosition"), fijo("VerticalSplitMode", "VerticalSplitPosition"))
		sd.HideGrid, sd.HideHeadings = h["ShowGrid"] == "false", h["HasColumnRowHeaders"] == "false"
	}
}

// Lo que un libro puede traer y aquí no se guarda: las claves de `lost`, que cada app dice en su
// idioma (`sheet.lost.*`).
const (
	perdidasMacros  = "macros"
	perdidasImagen  = "images"
	perdidasImprime = "print"
)

var (
	reRespaldo      = expresion.Perezosa(`(?s)<(?:\w+:)?Fallback\b.*?</(?:\w+:)?Fallback>`)
	reDibujoXlsx    = expresion.Perezosa(`<(?:\w+:)?(?:pic|sp|cxnSp)[ />]`)
	reImprimirXlsx  = expresion.Perezosa(`<(?:\w+:)?pageSetup\b[^>]*(?:orientation="landscape"|scale="(?:[1-9]\d|1[1-9]\d|10[1-9]|[2-4]\d\d)"|fitToHeight="0")`)
	reAjustarAXlsx  = expresion.Perezosa(`<(?:\w+:)?pageSetUpPr\b[^>]*fitToPage="(?:1|true)"`)
	reImprimirODS   = expresion.Perezosa(`style:print-orientation="landscape"|style:scale-to(?:-[XY]|-pages)?="`)
	finDatosXlsx    = []byte("sheetData>")
	dibujosSueltos  = [][]byte{[]byte("<draw:custom-shape"), []byte("<draw:line"), []byte("<draw:rect"), []byte("<draw:ellipse"), []byte("<draw:poly"), []byte("<draw:path"), []byte("<draw:connector"), []byte("<draw:text-box")}
	marcasDeImpresa = [][]byte{[]byte(`table:print-ranges="`), []byte("<table:table-header-rows>"), []byte("<table:table-header-columns>")}
)

// perdidasXlsx es lo que trae un .xlsx (o un .xlsm) y el modelo no guarda. Un gráfico o un
// segmentador sí se guardan, y el dibujo de respaldo que llevan no es un dibujo.
func perdidasXlsx(files map[string][]byte, nombres []xlsxDefinedName) []string {
	var macros, dibujos, imprime bool
	for ruta, datos := range files {
		switch {
		case strings.HasSuffix(ruta, "vbaProject.bin"), strings.Contains(ruta, "/macrosheets/"):
			macros = true
		case strings.Contains(ruta, "/drawings/") && strings.HasSuffix(ruta, ".xml") && !strings.Contains(ruta, "/_rels/"):
			dibujos = dibujos || reDibujoXlsx.Match(reRespaldo.ReplaceAll(datos, nil))
		case strings.Contains(ruta, "/worksheets/") && strings.HasSuffix(ruta, ".xml"):
			// Delante y detrás de los datos, que son casi todo el fichero.
			imprime = imprime || reAjustarAXlsx.Match(datos[:min(len(datos), 4096)]) ||
				reImprimirXlsx.Match(datos[max(bytes.LastIndex(datos, finDatosXlsx), 0):])
		}
	}
	imprime = imprime || slices.ContainsFunc(nombres, func(n xlsxDefinedName) bool {
		return n.Name == "_xlnm.Print_Area" || n.Name == "_xlnm.Print_Titles"
	})
	return perdidas(macros, dibujos, imprime)
}

// perdidasODS es lo mismo de un .ods.
func perdidasODS(files map[string][]byte) []string {
	macros := false
	for ruta := range files {
		macros = macros || strings.HasPrefix(ruta, "Scripts/") && !strings.HasSuffix(ruta, "/") ||
			strings.HasPrefix(ruta, "Basic/") && !strings.HasSuffix(ruta, "/") && !strings.Contains(ruta, "script-l")
	}
	contenido := files["content.xml"]
	trae := func(marca []byte) bool { return bytes.Contains(contenido, marca) }
	// Cada gráfico lleva además su imagen.
	imagenes := bytes.Count(contenido, []byte("<draw:image")) > bytes.Count(contenido, []byte("<draw:object "))
	return perdidas(macros, imagenes || slices.ContainsFunc(dibujosSueltos, trae),
		slices.ContainsFunc(marcasDeImpresa, trae) || reImprimirODS.Match(files["styles.xml"]))
}

func perdidas(macros, dibujos, imprime bool) []string {
	var out []string
	for _, x := range []struct {
		hay   bool
		clave string
	}{{macros, perdidasMacros}, {dibujos, perdidasImagen}, {imprime, perdidasImprime}} {
		if x.hay {
			out = append(out, x.clave)
		}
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
