// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// Importación de los objetos de una hoja ODF: el reverso de export_ods_objetos.go, y lo
// que escribe LibreOffice (los gráficos colgados de una celda o de la hoja, los
// minigráficos de calcext y los rangos de base de datos).

// refODSRango lee `'Hoja 1'.A1:'Hoja 1'.C5` (o `$Hoja.$A$1`) como rango sin hoja.
func refODSRango(ref string) (rango, bool) {
	partes := strings.Split(ref, ":")
	if len(partes) > 2 {
		return rango{}, false
	}
	for i, p := range partes {
		if j := strings.LastIndex(p, "."); j >= 0 {
			p = p[j+1:]
		}
		partes[i] = p
	}
	return leerRango(strings.Join(partes, ":"))
}

// partirRefsODS separa una lista de referencias de ODF por los espacios que NO van
// entre comillas (un nombre de hoja puede llevarlos: `'Ventas 2026'.A1`).
func partirRefsODS(s string) []string {
	var out []string
	var b strings.Builder
	comillas := false
	for _, c := range s {
		switch {
		case c == '\'':
			comillas = !comillas
			b.WriteRune(c)
		case c == ' ' && !comillas:
			if b.Len() > 0 {
				out = append(out, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(c)
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// longitudPx lee una longitud de ODF (in, cm, mm, pt, px) en px de la rejilla.
func longitudPx(v string) float64 {
	unidades := map[string]float64{"in": 96, "cm": 96 / 2.54, "mm": 96 / 25.4, "pt": 96.0 / 72, "pc": 16, "px": 1}
	for u, f := range unidades {
		if n, ok := strings.CutSuffix(strings.TrimSpace(v), u); ok {
			x, err := strconv.ParseFloat(n, 64)
			if err != nil {
				return 0
			}
			return math.Round(x*f*100) / 100
		}
	}
	return 0
}

// deDibujoODF dice si un elemento es de dibujo. Una tabla se lee como un trozo de content.xml, sin
// las declaraciones de su raíz: entonces el espacio es el prefijo, tal cual.
func deDibujoODF(se xml.StartElement) bool {
	return se.Name.Space == nsDrawO || se.Name.Space == "draw"
}

// objetosODS recorre content.xml y devuelve, por hoja y en orden, sus objetos.
//
//nolint:gocyclo,gocognit // un recorrido del XML con una rama por elemento que interesa
func objetosODS(files map[string][]byte) []objetosHoja {
	raw := files["content.xml"]
	if !bytes.Contains(raw, []byte("<draw:")) &&
		!bytes.Contains(raw, []byte("sparkline-group")) &&
		!bytes.Contains(raw, []byte("slicers")) &&
		!bytes.Contains(raw, []byte("database-range")) {
		return nil
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var hojas []objetosHoja
	var nombres []string
	fila, col := 0, 0
	figuras := lectorFigurasODS{odfDec: odfDec{files: files}}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			if fin, ok := tok.(xml.EndElement); ok && fin.Name.Local == "a" {
				figuras.enlace = ""
			}
			continue
		}
		switch se.Name.Local {
		case "table":
			if se.Name.Space != "urn:oasis:names:tc:opendocument:xmlns:table:1.0" {
				continue
			}
			hojas = append(hojas, objetosHoja{})
			nombres = append(nombres, attrLocal(se, "name"))
			fila, col = 0, 0
		case "table-row":
			fila += atoiDefault(attrLocal(se, "number-rows-repeated"), 1)
			col = 0
		case "table-cell", "covered-table-cell":
			col += atoiDefault(attrLocal(se, "number-columns-repeated"), 1)
		case "a": // un enlace: lo que lleva dentro, con él
			if deDibujoODF(se) {
				figuras.enlace = htmltext.EnlaceWeb(attrLocal(se, "href"))
			}
		case "g", "shapes": // un grupo o lo anclado a la hoja: lo que llevan dentro
		case "frame", "custom-shape", "rect", "ellipse", "circle", "line", "connector",
			"polyline", "polygon", "path", "regular-polygon", "measure", "caption", "control":
			if len(hojas) == 0 || !deDibujoODF(se) {
				continue
			}
			ini := dec.InputOffset()
			var n xnode
			if dec.DecodeElement(&n, &se) != nil {
				continue
			}
			h := &hojas[len(hojas)-1]
			if o := n.kid("object"); o != nil && o.attr("href") != "" {
				h.graficoODS(&n, o.attr("href"), files, [2]int{fila, col})
				continue
			}
			dentro := raw[ini:dec.InputOffset()]
			h.figuraODS(&figuras, &n, dentro[:max(bytes.LastIndex(dentro, []byte("</")), 0)], [2]int{fila, col})
		case "sparkline-group":
			if len(hojas) == 0 {
				continue
			}
			tipo := map[string]string{"": "line", "line": "line", "column": "column", "stacked": "winloss"}[attrLocal(se, "type")]
			color := strings.ToUpper(attrLocal(se, "color-series"))
			if color == "#2563EB" {
				color = ""
			}
			var gr struct {
				Lineas []struct {
					Celda string `xml:"cell-address,attr"`
					Datos string `xml:"data-range,attr"`
				} `xml:"sparklines>sparkline"`
			}
			if dec.DecodeElement(&gr, &se) != nil || tipo == "" {
				continue
			}
			for _, l := range gr.Lineas {
				celda, ok1 := refODSRango(l.Celda)
				datos, ok2 := refODSRango(l.Datos)
				if ok1 && ok2 {
					i := len(hojas) - 1
					hojas[i].Sparklines = append(hojas[i].Sparklines, sheetSparkline{Cell: celda.a1(), Range: datos.a1(), Type: tipo, Color: color})
				}
			}
		case "slicers":
			if se.Name.Space != nsSytue || len(hojas) == 0 {
				continue
			}
			var s struct {
				JSON string `xml:",chardata"`
			}
			if dec.DecodeElement(&s, &se) == nil {
				var lista []sheetSlicer
				if json.Unmarshal([]byte(s.JSON), &lista) == nil {
					hojas[len(hojas)-1].Slicers = lista
				}
			}
		case "database-range":
			t, hoja, ok := tablaDeODS(se)
			if !ok {
				continue
			}
			if i := slices.Index(nombres, hoja); i >= 0 {
				hojas[i].Tables = append(hojas[i].Tables, t)
			}
		}
	}
	for i := range hojas {
		// En content.xml salen en el orden de sus celdas, y el del editor es el de apilado.
		h := &hojas[i]
		slices.SortStableFunc(h.Charts, func(a, b sheetChart) int { return h.capas[a.ID] - h.capas[b.ID] })
		slices.SortStableFunc(h.Figures, func(a, b sheetFigure) int { return h.capas[a.ID] - h.capas[b.ID] })
	}
	return hojas
}

// colgar anota la capa de un objeto y la celda de la que cuelga ([0, 0]: de la hoja).
func (h *objetosHoja) colgar(id string, n *xnode, celda [2]int) {
	if h.capas == nil {
		h.capas, h.celdas = map[string]int{}, map[string][2]int{}
	}
	h.capas[id], h.celdas[id] = atoiDefault(n.attr("z-index"), 0), celda
}

// graficoODS añade el gráfico incrustado de un marco.
func (h *objetosHoja) graficoODS(n *xnode, href string, files map[string][]byte, celda [2]int) {
	g, ok := graficoDeODS(files[strings.TrimSuffix(strings.TrimPrefix(href, "./"), "/")+"/content.xml"])
	if !ok { // una ecuación, un objeto de otro programa…
		h.sinFiguras = true
		return
	}
	if d := n.kid("desc"); d != nil {
		g.ID = d.Text
	}
	if _, repetido := h.celdas[g.ID]; repetido || !reUUID.MatchString(g.ID) {
		g.ID = idNuevo()
	}
	ponerMedidas(&g, longitudPx(n.attr("x")), longitudPx(n.attr("y")), longitudPx(n.attr("width")), longitudPx(n.attr("height")))
	h.colgar(g.ID, n, celda)
	h.Charts = append(h.Charts, g)
}

// figuraODS añade la figura de un elemento de dibujo, o anota que no se sabe leer.
func (h *objetosHoja) figuraODS(l *lectorFigurasODS, n *xnode, dentro []byte, celda [2]int) {
	f, ok := l.figura(n, dentro)
	if !ok || len(h.Figures) >= maxFigurasHoja {
		h.sinFiguras = true
		return
	}
	h.colgar(f.ID, n, celda)
	h.Figures = append(h.Figures, f)
}

// colocar pone cada gráfico y cada figura en su sitio de la hoja, ahora que se saben sus medidas:
// hasta aquí su posición es lo que se apartan de la celda de la que cuelgan. No toca los que se
// leyeron: un libro que no cabe se convierte varias veces.
func (h *objetosHoja) colocar(sd sheetData) {
	r := geometriaDe(sd)
	en := func(id string, x, y float64) (float64, float64) {
		c := h.celdas[id]
		return r.px(max(c[1]-1, 0), max(c[0]-1, 0), x, y)
	}
	h.Charts, h.Figures = slices.Clone(h.Charts), slices.Clone(h.Figures)
	for i := range h.Charts {
		x, y := en(h.Charts[i].ID, *h.Charts[i].X, *h.Charts[i].Y)
		x, y = math.Round(x), math.Round(y)
		h.Charts[i].X, h.Charts[i].Y = &x, &y
	}
	for i := range h.Figures {
		f := &h.Figures[i]
		f.X, f.Y = en(f.ID, f.X, f.Y)
		f.redondear()
	}
}

// tablaDeODS lee un rango de base de datos: la tabla con cabecera si la tiene y lo que
// ODF no dice (estilo y totales) de los atributos propios, si los hay.
func tablaDeODS(se xml.StartElement) (sheetTable, string, bool) {
	nombre := attrLocal(se, "name")
	destino := attrLocal(se, "target-range-address")
	r, ok := refODSRango(destino)
	// Un rango anónimo de LibreOffice (`__Anonymous_Sheet_DB__0`) es un autofiltro, no una tabla.
	if !ok || nombre == "" || strings.HasPrefix(nombre, "__Anonymous") {
		return sheetTable{}, "", false
	}
	hoja := destino
	if before, _, ok := strings.Cut(destino, "."); ok {
		hoja = strings.ReplaceAll(strings.Trim(before, "'$"), "''", "'")
	}
	t := sheetTable{Name: nombre, Range: r.a1()}
	if attrLocal(se, "contains-header") == "false" {
		no := false
		t.Headers = &no
	}
	for _, a := range se.Attr {
		if a.Name.Space != nsSytue {
			continue
		}
		switch a.Name.Local {
		case "style":
			if _, ok := estiloTablaExcel[a.Value]; ok {
				t.Style = a.Value
			}
		case "totals":
			t.TotalsRow = true
			var tot map[string]string
			if json.Unmarshal([]byte(a.Value), &tot) == nil && len(tot) > 0 {
				t.Totals = tot
			}
		}
	}
	return t, hoja, true
}

// graficoDeODS lee el `office:chart` de un objeto incrustado.
//
//nolint:gocyclo,gocognit // una rama por cada cosa que el editor sabe de un gráfico
func graficoDeODS(raw []byte) (sheetChart, bool) {
	type serie struct {
		Estilo  string `xml:"style-name,attr"`
		Valores string `xml:"values-cell-range-address,attr"`
		Nombre  string `xml:"label-cell-address,attr"`
		Clase   string `xml:"class,attr"`
		Eje     string `xml:"attached-axis,attr"`
		analisisSerieODS
		Dominio []struct {
			Rango string `xml:"cell-range-address,attr"`
		} `xml:"domain"`
		Puntos []struct {
			Estilo string `xml:"style-name,attr"`
		} `xml:"data-point"`
	}
	type eje struct {
		Dim    string    `xml:"dimension,attr"`
		Nombre string    `xml:"name,attr"`
		Estilo string    `xml:"style-name,attr"`
		Titulo []string  `xml:"title>p"`
		Grid   *struct{} `xml:"grid"`
		Cat    struct {
			Rango string `xml:"cell-range-address,attr"`
		} `xml:"categories"`
	}
	var doc struct {
		Estilos []struct {
			Nombre string `xml:"name,attr"`
			Props  struct {
				Apilado  string `xml:"stacked,attr"`
				Vertical string `xml:"vertical,attr"`
				Etiqueta string `xml:"data-label-number,attr"`
				propsAnalisisODS
			} `xml:"chart-properties"`
			Grafico struct {
				Relleno string `xml:"fill-color,attr"`
				Trazo   string `xml:"stroke-color,attr"`
			} `xml:"graphic-properties"`
		} `xml:"automatic-styles>style"`
		Chart struct {
			Clase string `xml:"class,attr"`
			// Lo nuestro y la tabla dinámica que pinta (propiosODS).
			Propio   string   `xml:"urn:sytue:calcus chart,attr"`
			Dinamica string   `xml:"data-pilot-source,attr"`
			Titulo   []string `xml:"title>p"`
			Leyenda  *struct {
				Pos string `xml:"legend-position,attr"`
			} `xml:"legend"`
			Area struct {
				Estilo string  `xml:"style-name,attr"`
				Rango  string  `xml:"cell-range-address,attr"`
				Ejes   []eje   `xml:"axis"`
				Series []serie `xml:"series"`
				Sube   struct {
					Estilo string `xml:"style-name,attr"`
				} `xml:"stock-gain-marker"`
				Baja struct {
					Estilo string `xml:"style-name,attr"`
				} `xml:"stock-loss-marker"`
			} `xml:"plot-area"`
		} `xml:"body>chart>chart"`
	}
	if len(raw) == 0 || xml.Unmarshal(raw, &doc) != nil || doc.Chart.Clase == "" {
		return sheetChart{}, false
	}
	estilo := func(n string) (apilado, vertical bool, etiqueta, relleno, trazo string) {
		for _, e := range doc.Estilos {
			if e.Nombre == n {
				return e.Props.Apilado == "true", e.Props.Vertical == "true", e.Props.Etiqueta, e.Grafico.Relleno, e.Grafico.Trazo
			}
		}
		return false, false, "", "", ""
	}
	deEstilo := func(n string) propsAnalisisODS {
		for _, e := range doc.Estilos {
			if e.Nombre == n {
				return e.Props.propsAnalisisODS
			}
		}
		return propsAnalisisODS{}
	}
	g := sheetChart{Title: strings.Join(doc.Chart.Titulo, " ")}
	apilado, vertical, etiquetaArea, _, _ := estilo(doc.Chart.Area.Estilo)
	g.Labels = etiquetaArea != "" && etiquetaArea != "none"
	switch strings.TrimPrefix(doc.Chart.Clase, "chart:") {
	case "bar":
		g.Type = "bar"
		if vertical {
			g.Type = "hbar"
		}
	case "line":
		g.Type = "line"
	case "area":
		g.Type = "area"
	case "circle":
		g.Type = "pie"
	case "ring":
		g.Type = "donut"
	case "scatter":
		g.Type = "scatter"
	case "bubble":
		g.Type = "bubble"
	case "stock":
		g.Type = "stock"
		if len(doc.Chart.Area.Series) > 4 || slices.ContainsFunc(doc.Chart.Area.Series, func(s serie) bool { return s.Clase == "chart:bar" }) {
			g.Type = "line" // con el volumen
		}
	case "radar", "filled-radar", "net", "filled-net":
		g.Type = "radar"
	default:
		return sheetChart{}, false
	}
	if apilado && (g.Type == "bar" || g.Type == "hbar" || g.Type == "area") {
		g.Stacked = true
	}
	hayBarras, hayLineas := false, false
	analizadas := make([]serieAnalizada, len(doc.Chart.Area.Series))
	var caja *rango
	sumar := func(ref string) {
		for _, parte := range partirRefsODS(ref) {
			h, _ := partirRefODF(strings.SplitN(parte, ":", 2)[0])
			r, ok := refODSRango(parte)
			if !ok || h != "" && g.Sheet != "" && h != g.Sheet {
				continue
			}
			g.Sheet = cmp.Or(g.Sheet, h)
			if caja == nil {
				caja = &r
				continue
			}
			caja.c1, caja.r1, caja.c2, caja.r2 = min(caja.c1, r.c1), min(caja.r1, r.r1), max(caja.c2, r.c2), max(caja.r2, r.r2)
		}
	}
	for k, s := range doc.Chart.Area.Series {
		clase := strings.TrimPrefix(s.Clase, "chart:")
		if clase == "" {
			clase = strings.TrimPrefix(doc.Chart.Clase, "chart:")
		}
		hayBarras = hayBarras || clase == "bar"
		if clase == "line" {
			hayLineas = true
			g.LineSeries = append(g.LineSeries, k)
		}
		if s.Eje == "secondary-y" {
			g.SecondaryAxis = append(g.SecondaryAxis, k)
		}
		analizadas[k].deODS(s.analisisSerieODS, deEstilo)
		sumar(s.Valores)
		sumar(s.Nombre)
		for _, d := range s.Dominio {
			sumar(d.Rango)
		}
		if r, ok := refODSRango(s.Valores); ok && r.r1 == r.r2 && r.c2 > r.c1 {
			g.ByRow = true
		}
		_, _, etiqueta, relleno, trazo := estilo(s.Estilo)
		if etiqueta != "" && etiqueta != "none" {
			g.Labels = true
		}
		color := relleno
		if color == "" {
			color = trazo
		}
		if g.Type == "pie" || g.Type == "donut" {
			for i, p := range s.Puntos {
				_, _, et, rell, _ := estilo(p.Estilo)
				if et != "" && et != "none" {
					g.Labels = true
				}
				g.Colors = ponerColor(g.Colors, i, rell)
			}
			continue
		}
		if g.Type == "stock" {
			if len(doc.Chart.Area.Series) == 3 && k == 2 { // el del cierre
				g.Colors = ponerColor(nil, 0, color)
			}
			continue
		}
		g.Colors = ponerColor(g.Colors, k, color)
	}
	if g.Type == "stock" && len(doc.Chart.Area.Series) == 4 {
		for k, n := range []string{doc.Chart.Area.Sube.Estilo, doc.Chart.Area.Baja.Estilo} {
			_, _, _, relleno, _ := estilo(n)
			g.Colors = ponerColor(g.Colors, k, relleno)
		}
	}
	if !hayBarras || !hayLineas || g.Type != "bar" {
		g.LineSeries = nil
	}
	if hayBarras && hayLineas && g.Type == "bar" {
		g.Type = "combo"
	}
	for _, e := range doc.Chart.Area.Ejes {
		sumar(e.Cat.Rango)
		switch e.Nombre {
		case "primary-x":
			g.XTitle = strings.Join(e.Titulo, " ")
		case "primary-y":
			g.YTitle = strings.Join(e.Titulo, " ")
			p := deEstilo(e.Estilo)
			g.Min, g.Max, g.Log = valXlsx{p.Min}.numero(), valXlsx{p.Max}.numero(), p.Log == "true"
			if e.Grid == nil && g.Type != "pie" && g.Type != "donut" && g.Type != "radar" {
				no := false
				g.Grid = &no
			}
		case "secondary-y":
			p := deEstilo(e.Estilo)
			g.SecMin, g.SecMax, g.SecLog = valXlsx{p.Min}.numero(), valXlsx{p.Max}.numero(), p.Log == "true"
		}
	}
	g.analizar(analizadas, func(ref string) (rango, bool) {
		if h, _ := partirRefODF(strings.SplitN(ref, ":", 2)[0]); h != "" && h != g.Sheet {
			return rango{}, false
		}
		return refODSRango(ref)
	})
	if doc.Chart.Area.Rango != "" {
		caja = nil
		sumar(doc.Chart.Area.Rango)
	}
	switch {
	case doc.Chart.Leyenda == nil:
		g.Legend = "none"
	case doc.Chart.Leyenda.Pos == "top":
		g.Legend = "top"
	case doc.Chart.Leyenda.Pos == "end" || doc.Chart.Leyenda.Pos == "start":
		g.Legend = "right"
	}
	if caja == nil {
		return sheetChart{}, false
	}
	g.Range = caja.a1()
	g.Pivot = doc.Chart.Dinamica
	area := deEstilo(doc.Chart.Area.Estilo)
	g.Percent, g.Blanks = area.Porcentaje == "true", queDa(huecosODS, area.Vacias)
	g.ajustarAlTipo()
	var propio propioODS
	if json.Unmarshal([]byte(doc.Chart.Propio), &propio) == nil && propio.Type != "" {
		if graficosEx[propio.Type].forma != "" {
			g.Type, g.Totals, g.Bins, g.Colors = propio.Type, propio.Totals, propio.Bins, propio.Colors
		}
		g.analisisGrafico = propio.analisisGrafico
		g.ajustarAlTipo()
	}
	return g, true
}

// ponerColor guarda el color k si no es el de su puesto.
func ponerColor(colores []string, k int, hex string) []string {
	hex = strings.ToUpper(hex)
	if hex == "" || k >= len(coloresSerie) || hex == coloresSerie[k] {
		return colores
	}
	for len(colores) <= k {
		colores = append(colores, "")
	}
	colores[k] = hex
	return colores
}
