// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Las FIGURAS de una hoja: imágenes, formas y cuadros de texto (`SheetData.figures`, de
// `sheets/figuras.ts`). Su aspecto es el de una caja de Diapos y se escribe con las mismas
// piezas (slides_estilo.go); lo propio de la hoja es que mide en px y que su texto es llano.

// sheetFigure es `SheetFigure`.
type sheetFigure struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"` // image, shape
	X           float64    `json:"x"`
	Y           float64    `json:"y"`
	W           float64    `json:"w"`
	H           float64    `json:"h"`
	Src         string     `json:"src,omitempty"`
	Alt         string     `json:"alt,omitempty"`
	Crop        *slideCrop `json:"crop,omitempty"`
	Tone        string     `json:"tone,omitempty"` // el de una caja
	Shape       string     `json:"shape,omitempty"`
	Fill        string     `json:"fill,omitempty"`
	Stroke      string     `json:"stroke,omitempty"`
	StrokeWidth float64    `json:"strokeWidth,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Dash        string     `json:"dash,omitempty"`
	Rot         float64    `json:"rot,omitempty"`
	FlipH       bool       `json:"flipH,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	FlipV       bool       `json:"flipV,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Opacity     *float64   `json:"opacity,omitempty"`
	Shadow      bool       `json:"shadow,omitempty"`
	Glow        string     `json:"glow,omitempty"` // los de una caja
	Soft        float64    `json:"soft,omitempty"`
	Reflect     string     `json:"reflect,omitempty"`
	Inner       string     `json:"inner,omitempty"`
	Bevel       string     `json:"bevel,omitempty"`
	Text        string     `json:"text,omitempty"`
	Size        float64    `json:"size,omitempty"` // de la letra, en px
	Bold        bool       `json:"bold,omitempty"`
	Color       string     `json:"color,omitempty"`
	Align       string     `json:"align,omitempty"`  // left, right; vacío, centrado
	VAlign      string     `json:"valign,omitempty"` // top, bottom; vacío, centrado
	Link        string     `json:"link,omitempty"`
}

const (
	figuraMin, figuraMax = 8.0, 4000.0
	maxTextoFigura       = 4000
	letraFigura          = 14.0
	letraMin, letraMax   = 6.0, 96.0
	aireFigura           = 6.0 // entre el borde de la forma y su texto
	// lienzoFigurasPx es el lado del lienzo con el que se usan las piezas de Diapos, que miden en
	// %: con 960 px de lado (25,4 cm), un punto de la diapositiva es un punto de la hoja.
	lienzoFigurasPx = 960.0
	pxPorCiento     = lienzoFigurasPx / 100
	lienzoFiguraCm  = 25.4
	lienzoFigura    = lienzoFigurasPx * emuPorPx

	relImagen = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
)

func (f sheetFigure) esLinea() bool {
	return f.Kind == "shape" && (f.Shape == "line" || f.Shape == "arrow")
}

// grosorSerie es `grosorDeSerie`: el del trazo de una forma que no dice el suyo.
func (f sheetFigure) grosorSerie() float64 {
	if f.esLinea() {
		return grosorLinea
	}
	return 2
}

func (f sheetFigure) grosor() float64 {
	if g := grosorPropio(f.StrokeWidth); g > 0 {
		return g
	}
	return f.grosorSerie()
}

// caja es la figura como caja de Diapos, para las piezas que la escriben.
func (f sheetFigure) caja() slideBox {
	return slideBox{
		Kind: f.Kind, X: f.X / pxPorCiento, Y: f.Y / pxPorCiento, W: f.W / pxPorCiento, H: f.H / pxPorCiento,
		Src: f.Src, Alt: f.Alt, Crop: f.Crop, Tone: f.Tone, Shape: f.Shape, Fill: f.Fill, Stroke: f.Stroke,
		StrokeWidth: f.grosor() * puntosPorPx, Dash: f.Dash, Rot: f.Rot, FlipH: f.FlipH, FlipV: f.FlipV, Opacity: f.Opacity, Shadow: f.Shadow, Glow: f.Glow, Soft: f.Soft, Reflect: f.Reflect, Inner: f.Inner, Bevel: f.Bevel, Link: f.Link,
	}
}

// saneada es la figura con sus medidas dentro de los topes; falso si no es de las que se saben
// escribir.
func (f sheetFigure) saneada() (sheetFigure, bool) {
	if f.Kind != "image" && (f.Kind != "shape" || prstDe(f.Shape) == "" && !escena.EsLibre(f.Shape)) {
		return f, false
	}
	f.X, f.Y = acotar(f.X, 0, posicionMaxPx), acotar(f.Y, 0, posicionMaxPx)
	f.W, f.H = acotar(f.W, figuraMin, figuraMax), acotar(f.H, figuraMin, figuraMax)
	return f, true
}

// colores son el relleno y el trazo («RRGGBB»); "" si no se pintan.
func (f sheetFigure) colores() (relleno, trazo string) {
	return shapeColor(f.Fill, shapeFillDefault), shapeColor(f.Stroke, shapeStrokeDefault)
}

// tinta es la del texto (`tintaDe`): la suya o, de blanco y negro, la que más se lee.
func (f sheetFigure) tinta() string {
	if c := normalizeColor(f.Color); c != "" {
		return c
	}
	relleno, _ := f.colores()
	if relleno == "" {
		return shapeStrokeDefault
	}
	blanco, _ := contrasteWCAG("FFFFFF", relleno)
	negro, _ := contrasteWCAG(shapeStrokeDefault, relleno)
	if blanco >= negro {
		return "FFFFFF"
	}
	return shapeStrokeDefault
}

func (f sheetFigure) letra() float64 {
	if f.Size <= 0 {
		return letraFigura
	}
	return acotar(math.Round(f.Size), letraMin, letraMax)
}

// extremos son los de una línea: va de lado a lado por el medio de su caja, girada con ella.
func (f sheetFigure) extremos() (a, b cpt) {
	return extremosDeLinea(crect{f.X, f.Y, f.W, f.H}, f.Rot, f.FlipH)
}

// ponerExtremos es lo contrario: la caja de una línea con esos extremos.
func (f *sheetFigure) ponerExtremos(a, b cpt) {
	var r crect
	r, f.Rot = cajaDeLinea(a, b, altoLinea)
	f.X, f.Y, f.W, f.H = r.x, r.y, r.w, r.h
}

// redondear deja la figura como la guarda el editor: posición y lados enteros entre sus topes, y
// sin decir lo que es de serie.
func (f *sheetFigure) redondear() {
	f.X, f.Y = acotar(math.Round(f.X), 0, posicionMaxPx), acotar(math.Round(f.Y), 0, posicionMaxPx)
	f.W, f.H = acotar(math.Round(f.W), figuraMin, figuraMax), acotar(math.Round(f.H), figuraMin, figuraMax)
	if f.Kind == "image" {
		return
	}
	if strings.EqualFold(f.Fill, "#"+shapeFillDefault) {
		f.Fill = ""
	}
	if strings.EqualFold(f.Stroke, "#"+shapeStrokeDefault) {
		f.Stroke = ""
	}
	if f.StrokeWidth = grosorPropio(f.StrokeWidth); f.StrokeWidth == f.grosorSerie() || f.Stroke == "transparent" {
		f.StrokeWidth = 0
	}
	if f.esLinea() {
		f.Text, f.Size, f.Bold, f.Color, f.Align, f.VAlign = "", 0, false, "", "", ""
		return
	}
	if r := []rune(f.Text); len(r) > maxTextoFigura {
		f.Text = string(r[:maxTextoFigura])
	}
	if strings.TrimSpace(f.Text) == "" {
		f.Text = ""
	}
	if f.Size > 0 {
		f.Size = f.letra()
	}
	if f.Size == letraFigura {
		f.Size = 0
	}
	propio := normalizeColor(f.Color)
	f.Color = ""
	// El negro de serie de Office y el de aquí son el mismo a la vista.
	if auto := f.tinta(); propio != "" && propio != auto && (propio != "000000" || auto != shapeStrokeDefault) {
		f.Color = "#" + propio
	}
}

// imagenParaOffice son los bytes de una imagen incrustada en uno de los formatos que se guardan
// en un fichero de Office: tal cual, o en PNG si es de otro que se sabe leer.
func imagenParaOffice(src string) (ext string, data []byte, ok bool) {
	if ext, data, ok = decodeDataURL(src); ok {
		return ext, data, true
	}
	cab, b64, _ := strings.Cut(src, ",")
	if !strings.HasPrefix(cab, "data:image/") || !strings.HasSuffix(cab, ";base64") {
		return "", nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", nil, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || int64(cfg.Width)*int64(cfg.Height) > maxImagenConversionPixeles {
		return "", nil, false
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", nil, false
	}
	var b bytes.Buffer
	if png.Encode(&b, img) != nil {
		return "", nil, false
	}
	return "png", b.Bytes(), true
}

// medio guarda una imagen en el paquete, una vez aunque se repita, y da su nombre.
func (c *contadorObjetos) medio(src string, p *partesObjetos) (string, bool) {
	if n, ok := c.medios[src]; ok {
		return n, true
	}
	ext, data, ok := imagenParaOffice(src)
	if !ok {
		return "", false
	}
	if c.medios == nil {
		c.medios, c.extensiones = map[string]string{}, map[string]bool{}
	}
	n := "image" + strconv.Itoa(len(c.medios)+1) + "." + ext
	c.medios[src] = n
	p.partes["xl/media/"+n] = string(data)
	if !c.extensiones[ext] {
		c.extensiones[ext] = true
		p.overrides = append(p.overrides, `<Default Extension="`+ext+`" ContentType="`+mediaTypeOf(n)+`"/>`)
	}
	return n, true
}

// deLado dice si con ese giro Excel ancla la caja como si estuviera tumbada: con el ancho y el
// alto cambiados alrededor de su centro.
func deLado(g float64) bool {
	g = math.Mod(normalizarGiro(g), 180)
	return g >= 45 && g < 135
}

// xlsx es la figura como la guarda Excel, con su ancla, y sus relaciones: la de su imagen y la de
// su enlace. "" si no se puede escribir.
func (f sheetFigure) xlsx(rejilla *geometriaHoja, id int, cuenta *contadorObjetos, p *partesObjetos) (pieza, rel string) {
	f, ok := f.saneada()
	if !ok {
		return "", ""
	}
	caja := f.caja()
	enlace, relEnlace := "/>", ""
	if href := htmltext.EnlaceWeb(f.Link); href != "" {
		rid := "rIdE" + strconv.Itoa(id)
		enlace = `><a:hlinkClick xmlns:r="` + nsRelX + `" r:id="` + rid + `"/></xdr:cNvPr>`
		relEnlace = `<Relationship Id="` + rid + `" Type="` + relHyperlink + `" Target="` + xmlEscape(href) + `" TargetMode="External"/>`
	}
	cab := func(nombre string) string {
		s := `<xdr:cNvPr id="` + strconv.Itoa(id) + `" name="` + nombre + ` ` + strconv.Itoa(id) + `"`
		if alt := altDiapo(f.Alt); alt != "" {
			s += ` descr="` + xmlEscape(alt) + `"`
		}
		return s + enlace
	}
	marco := func(x, y, w, h float64) string {
		emu := func(px float64) string { return strconv.FormatInt(pxAEmu(px), 10) }
		return `<a:off x="` + emu(x) + `" y="` + emu(y) + `"/><a:ext cx="` + emu(w) + `" cy="` + emu(h) + `"/></a:xfrm>`
	}
	const cierre = `<xdr:clientData/></xdr:oneCellAnchor>`
	if f.esLinea() {
		return f.lineaXlsx(rejilla, cab("Línea"), marco) + cierre, relEnlace
	}
	x, y, w, h := f.X, f.Y, f.W, f.H
	if deLado(f.Rot) {
		x, y, w, h = x+(w-h)/2, y+(h-w)/2, h, w
	}
	ancla := rejilla.anclaDeUnaCelda(x, y, w, h)
	xfrm := `<a:xfrm` + atributoGiroDML(f.Rot) + atributosVolteoDML(caja) + `>` + marco(f.X, f.Y, f.W, f.H)
	if f.Kind == "image" {
		medio, ok := cuenta.medio(f.Src, p)
		if !ok {
			return "", ""
		}
		rid := "rIdF" + strconv.Itoa(id)
		return ancla + `<xdr:pic><xdr:nvPicPr>` + cab("Imagen") + `<xdr:cNvPicPr><a:picLocks noChangeAspect="1"/></xdr:cNvPicPr></xdr:nvPicPr>` +
				`<xdr:blipFill xmlns:r="` + nsRelX + `">` + blipDML(rid, opacidadCaja(caja), f.Tone) + recorteDML(caja) +
				`<a:stretch><a:fillRect/></a:stretch></xdr:blipFill><xdr:spPr>` + xfrm +
				`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` + efectosDML(caja) + `</xdr:spPr></xdr:pic>` + cierre,
			`<Relationship Id="` + rid + `" Type="` + relImagen + `" Target="../media/` + medio + `"/>` + relEnlace
	}
	o := opacidadCaja(caja)
	nombre, cuadro := "Forma", ""
	if f.Shape == "rect" && f.Align == "left" && f.VAlign == "top" {
		nombre, cuadro = "Cuadro de texto", ` txBox="1"`
	}
	return ancla + `<xdr:sp macro="" textlink=""><xdr:nvSpPr>` + cab(nombre) + `<xdr:cNvSpPr` + cuadro + `/></xdr:nvSpPr><xdr:spPr>` + xfrm +
		geometriaDML(f.Shape) + rellenoFormaDML(f.Fill, o) + f.trazoXlsx(o, "") + efectosDML(caja) +
		`</xdr:spPr>` + f.textoXlsx(o) + `</xdr:sp>` + cierre, relEnlace
}

// trazoXlsx es el `a:ln` de la figura; `punta`, lo que lleva detrás.
func (f sheetFigure) trazoXlsx(o float64, punta string) string {
	cab := `<a:ln w="` + strconv.FormatInt(pxAEmu(f.grosor()), 10) + `">`
	_, trazo := f.colores()
	if trazo == "" {
		return cab + `<a:noFill/></a:ln>`
	}
	return cab + `<a:solidFill>` + colorHexDML(trazo, o) + `</a:solidFill>` + rayaDML(f.Dash) + punta + `</a:ln>`
}

// lineaXlsx es una línea o una flecha: un conector de Excel de extremo a extremo, sin giro.
func (f sheetFigure) lineaXlsx(rejilla *geometriaHoja, cab string, marco func(x, y, w, h float64) string) string {
	a, b := f.extremos()
	x, y, w, h := math.Max(math.Min(a.x, b.x), 0), math.Max(math.Min(a.y, b.y), 0), math.Abs(b.x-a.x), math.Abs(b.y-a.y)
	volteo, punta := "", ""
	if b.x < a.x-0.01 {
		volteo += ` flipH="1"`
	}
	if b.y < a.y-0.01 {
		volteo += ` flipV="1"`
	}
	if f.Shape == "arrow" {
		punta = `<a:tailEnd type="arrow"/>`
	}
	caja := f.caja()
	return rejilla.anclaDeUnaCelda(x, y, w, h) + `<xdr:cxnSp macro=""><xdr:nvCxnSpPr>` + cab + `<xdr:cNvCxnSpPr/></xdr:nvCxnSpPr><xdr:spPr><a:xfrm` + volteo + `>` +
		marco(x, y, w, h) + `<a:prstGeom prst="straightConnector1"><a:avLst/></a:prstGeom>` + f.trazoXlsx(opacidadCaja(caja), punta) + efectosDML(caja) +
		`</xdr:spPr></xdr:cxnSp>`
}

// textoXlsx es el `xdr:txBody`: un párrafo por línea, con la misma letra.
func (f sheetFigure) textoXlsx(o float64) string {
	algn := map[string]string{"left": "l", "right": "r"}[f.Align]
	if algn == "" {
		algn = "ctr"
	}
	anchor := map[string]string{"top": "t", "bottom": "b"}[f.VAlign]
	if anchor == "" {
		anchor = "ctr"
	}
	giro := ""
	if f.FlipV { // Excel pondría el texto del revés; el editor, no
		giro = ` rot="10800000"`
	}
	letra := ` sz="` + strconv.Itoa(int(math.Round(f.letra()*puntosPorPx*100))) + `"`
	if f.Bold {
		letra += ` b="1"`
	}
	tinta := `><a:solidFill>` + colorHexDML(f.tinta(), o) + `</a:solidFill></a:`
	aire := strconv.FormatInt(pxAEmu(aireFigura), 10)
	var b strings.Builder
	b.WriteString(`<xdr:txBody><a:bodyPr` + giro + ` wrap="square" lIns="` + aire + `" tIns="` + aire + `" rIns="` + aire + `" bIns="` + aire +
		`" rtlCol="0" anchor="` + anchor + `"/><a:lstStyle/>`)
	for linea := range strings.SplitSeq(f.Text, "\n") {
		b.WriteString(`<a:p><a:pPr algn="` + algn + `"/>`)
		if linea == "" {
			b.WriteString(`<a:endParaRPr` + letra + tinta + `endParaRPr>`)
		} else {
			b.WriteString(`<a:r><a:rPr` + letra + tinta + `rPr><a:t>` + xmlEscape(linea) + `</a:t></a:r>`)
		}
		b.WriteString(`</a:p>`)
	}
	return b.String() + `</xdr:txBody>`
}
