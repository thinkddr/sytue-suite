// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"image"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// El estilo de los objetos de una diapositiva: grosor y tipo de trazo, opacidad, sombra,
// volteo, margen y alineación del texto, recorte de una imagen, imagen de fondo, enlace web y
// tiempos. Todo es opcional: una presentación que no los usa se escribe igual que antes, byte a
// byte. Las reglas son las de `slides/estilo.ts` de la web y `apps/fyne/diapos/estilo.go`; aquí
// está, además, cómo se dicen en DrawingML y se leen de vuelta.
//
// 1 px del escenario del editor es 1 pt de la diapositiva de 13,333 pulgadas que se exporta
// (escalaTexto): los grosores, los márgenes y la sombra van tal cual.

// slideCrop es el recorte de una imagen: lo que se quita por cada lado, en fracción (0 a 0,9).
type slideCrop struct {
	T float64 `json:"t"`
	R float64 `json:"r"`
	B float64 `json:"b"`
	L float64 `json:"l"`
}

const (
	grosorMin, grosorMax = 0.5, 24
	margenCajaMax        = 120
	durMin, durMax       = 100, 20000
	transicionMax        = 5000
	avanceMax            = 3600
	// anchoLineaPptx es el grosor que lleva un trazo que no dice el suyo (1,5 pt): el de
	// siempre. Al leer, ese grosor es «sin grosor propio».
	anchoLineaPptx = 19050
)

func acotar(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }

func redondeo(v float64, decimales int) float64 {
	k := math.Pow(10, float64(decimales))
	return math.Round(v*k) / k
}

// grosorPropio es el grosor del trazo en px si el objeto dice uno; 0 si es el de serie.
func grosorPropio(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return acotar(v, grosorMin, grosorMax)
}

// opacidadCaja es la opacidad de una caja, de 0 a 1 (1 si no la dice).
func opacidadCaja(b slideBox) float64 {
	if b.Opacity == nil {
		return 1
	}
	return acotar(*b.Opacity, 0, 1)
}

// seVoltea: solo las imágenes y las formas; un texto del revés no se lee.
func seVoltea(b slideBox) bool { return b.Kind == "image" || b.Kind == "shape" }

// recorteCaja es el recorte saneado (`clampCrop`): cada lado de 0 a 0,9 y al menos un 10 % a la
// vista por eje. ok es false si no quita nada.
func recorteCaja(b slideBox) (c slideCrop, ok bool) {
	if b.Crop == nil {
		return slideCrop{}, false
	}
	eje := func(x, y float64) (float64, float64) {
		x, y = acotar(x, 0, 0.9), acotar(y, 0, 0.9)
		if s := x + y; s > 0.9 {
			x, y = x*0.9/s, y*0.9/s
		}
		return redondeo(x, 3), redondeo(y, 3)
	}
	c.T, c.B = eje(b.Crop.T, b.Crop.B)
	c.L, c.R = eje(b.Crop.L, b.Crop.R)
	return c, c != slideCrop{}
}

// reImagenIncrustada es lo que se admite de imagen de fondo: un mapa de bits en base64. Nada
// que descargar.
var reImagenIncrustada = expresion.Perezosa(`^data:image/(?:png|jpeg|webp|gif);base64,[A-Za-z0-9+/]+={0,2}$`)

func fondoImagen(sl slideT) string {
	if reImagenIncrustada.MatchString(sl.BgImage) {
		return sl.BgImage
	}
	return ""
}

func enMS(v, lo, hi float64) int {
	if v <= 0 || math.IsNaN(v) {
		return 0
	}
	return int(math.Round(acotar(v, lo, hi)))
}

// duracionAnim, retardoAnim y transicionMS son en ms; 0 es «lo de serie».
func duracionAnim(a slideAnim) int { return enMS(a.Dur, durMin, durMax) }
func retardoAnim(a slideAnim) int  { return enMS(a.Delay, 1, durMax) }
func transicionMS(sl slideT) int   { return enMS(sl.TransitionMS, durMin, transicionMax) }

// avanceSeg son los segundos ensayados de una diapositiva, en décimas; 0 si no tiene.
func avanceSeg(v float64) float64 {
	if v <= 0 || math.IsNaN(v) {
		return 0
	}
	return redondeo(acotar(v, 0.1, avanceMax), 1)
}

// aspectoDeMarcador deja en `dst` el aspecto que un marcador de un diseño puede llevar, saneado
// (`aspectoDeMarcador` de la web): lo hereda la diapositiva que nace de él.
func aspectoDeMarcador(dst *slideBox, b slideBox) {
	if b.VAlign == "middle" || b.VAlign == "bottom" {
		dst.VAlign = b.VAlign
	}
	if b.Pad != nil {
		p := acotar(*b.Pad, 0, margenCajaMax)
		dst.Pad = &p
	}
	if o := opacidadCaja(b); o < 1 {
		dst.Opacity = &o
	}
	dst.Shadow = b.Shadow
}

// --- DrawingML: escribir ---

func emuPx(px float64) string { return strconv.Itoa(int(math.Round(px * emuPorPunto))) }

// alfaDML es el `a:alpha` de un color con esa opacidad; "" si es opaco.
func alfaDML(o float64) string {
	if o >= 1 {
		return ""
	}
	return `<a:alpha val="` + strconv.Itoa(int(math.Round(o*100000))) + `"/>`
}

// colorHexDML es `a:srgbClr` con su opacidad.
func colorHexDML(hex string, o float64) string {
	if a := alfaDML(o); a != "" {
		return `<a:srgbClr val="` + hex + `">` + a + `</a:srgbClr>`
	}
	return `<a:srgbClr val="` + hex + `"/>`
}

// anchoLinea es el atributo `w` de un `a:ln`.
func anchoLinea(grosor float64) string {
	if g := grosorPropio(grosor); g > 0 {
		return emuPx(g)
	}
	return strconv.Itoa(anchoLineaPptx)
}

// rayaDML es el `a:prstDash` de un tipo de trazo (raya y hueco en múltiplos del grosor, los
// mismos que pinta el editor); "" si es continuo.
func rayaDML(d string) string {
	switch d {
	case "dash", "dot", "dashDot":
		return `<a:prstDash val="` + d + `"/>`
	}
	return ""
}

// atributosVolteoDML son `flipH`/`flipV` del `a:xfrm`; "" sin volteo.
func atributosVolteoDML(b slideBox) string {
	s := ""
	if seVoltea(b) && b.FlipH {
		s += ` flipH="1"`
	}
	if seVoltea(b) && b.FlipV {
		s += ` flipV="1"`
	}
	return s
}

// atributosTextoDML son la alineación vertical y los márgenes de `a:bodyPr` de una caja de
// texto; "" si son los de serie.
func atributosTextoDML(b slideBox) string {
	s := ""
	if b.Pad != nil {
		v := emuPx(acotar(*b.Pad, 0, margenCajaMax))
		s = ` lIns="` + v + `" tIns="` + v + `" rIns="` + v + `" bIns="` + v + `"`
	}
	switch b.VAlign {
	case "middle":
		s += ` anchor="ctr"`
	case "bottom":
		s += ` anchor="b"`
	}
	return s
}

// recorteDML es el `a:srcRect` de una imagen recortada; "" sin recorte.
func recorteDML(b slideBox) string {
	c, ok := recorteCaja(b)
	if !ok {
		return ""
	}
	return srcRectDML(c)
}

func srcRectDML(c slideCrop) string {
	s := `<a:srcRect`
	for _, l := range []struct {
		n string
		v float64
	}{{"l", c.L}, {"t", c.T}, {"r", c.R}, {"b", c.B}} {
		if l.v > 0 {
			s += ` ` + l.n + `="` + strconv.Itoa(int(math.Round(l.v*100000))) + `"`
		}
	}
	return s + `/>`
}

// blipDML es el `a:blip` de una imagen con la opacidad de su caja y sus correcciones.
func blipDML(embed string, o float64, tono string) string {
	dentro := tonoDML(tono)
	if o < 1 {
		dentro = `<a:alphaModFix amt="` + strconv.Itoa(int(math.Round(o*100000))) + `"/>` + dentro
	}
	if dentro == "" {
		return `<a:blip r:embed="` + embed + `"/>`
	}
	return `<a:blip r:embed="` + embed + `">` + dentro + `</a:blip>`
}

// adornoDML es la marca de adorno de un objeto, como la escribe PowerPoint desde 2019.
const adornoDML = `<a:extLst><a:ext uri="{C183D7F6-B498-43B3-948B-1728B52AA6E4}">` +
	`<adec:decorative xmlns:adec="http://schemas.microsoft.com/office/drawing/2017/decorative" val="1"/></a:ext></a:extLst>`

// cNvPr es el `p:cNvPr` de una caja: su texto alternativo en `descr` (lo que PowerPoint enseña y
// lee como tal) o su marca de adorno, y el enlace web que se abre al pulsarla si lo lleva.
func cNvPr(id int, nombre string, b slideBox, rels *relSet) string {
	sid := strconv.Itoa(id)
	cab := `<p:cNvPr id="` + sid + `" name="` + nombre + ` ` + sid + `"`
	if alt := altDiapo(b.Alt); alt != "" {
		cab += ` descr="` + xmlEscape(alt) + `"`
	}
	dentro := ""
	if href := htmltext.EnlaceWeb(b.Link); href != "" && rels != nil {
		dentro = `<a:hlinkClick r:id="` + rels.add(relHyperlink, href, "External") + `"/>`
	}
	if b.adorno() {
		dentro += adornoDML
	}
	if dentro == "" {
		return cab + `/>`
	}
	return cab + `>` + dentro + `</p:cNvPr>`
}

// fondoDML es el `p:bg` de una diapositiva: su imagen, su color o "" si usa el del tema. La
// imagen llena la diapositiva sin deformarse, como en el editor: lo que sobra se recorta.
func (pb *pptxBuild) fondoDML(sl slideT, rels *relSet) string {
	src := fondoImagen(sl)
	if src == "" {
		return pptxBg(sl.Bg)
	}
	embed, ok := pb.embedImage(rels, src)
	if !ok {
		return pptxBg(sl.Bg)
	}
	recorte := ""
	if _, data, ok := decodeDataURL(src); ok {
		if c, hay := recorteParaCubrir(data, float64(pb.w)/float64(pb.h)); hay {
			recorte = srcRectDML(c)
		}
	}
	return `<p:bg><p:bgPr><a:blipFill dpi="0" rotWithShape="1"><a:blip r:embed="` + embed + `"/>` + recorte +
		`<a:stretch><a:fillRect/></a:stretch></a:blipFill><a:effectLst/></p:bgPr></p:bg>`
}

// recorteParaCubrir es lo que hay que quitar a una imagen, por igual de cada lado, para que
// tenga la proporción del lienzo.
func recorteParaCubrir(data []byte, proporcion float64) (slideCrop, bool) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || proporcion <= 0 {
		return slideCrop{}, false
	}
	k := float64(cfg.Width) / float64(cfg.Height) / proporcion
	switch {
	case k > 1.001:
		s := redondeo((1-1/k)/2, 5)
		return slideCrop{L: s, R: s}, true
	case k < 0.999:
		s := redondeo((1-k)/2, 5)
		return slideCrop{T: s, B: s}, true
	}
	return slideCrop{}, false
}

// --- DrawingML: leer ---

// lineaDML es lo que dice un `a:ln` de su aspecto, además del color.
type lineaDML struct {
	w              float64 // en EMU; 0 = no lo dice
	raya           string
	principio, fin bool // si llevan punta
}

// poner deja en un trazo su grosor (en px del escenario) y su tipo.
func (l lineaDML) poner(wEMU float64) (grosor float64, raya string) {
	if l.w > 0 && math.Round(l.w) != anchoLineaPptx {
		grosor = acotar(redondeo(l.w/emuPorPunto*escalaTexto(wEMU), 2), grosorMin, grosorMax)
	}
	return grosor, l.raya
}

// rayaDeDML es el tipo de trazo del editor para un `a:prstDash`; los del sistema y los de raya
// larga son el mismo dibujo con otras medidas.
func rayaDeDML(v string) string {
	switch v {
	case "dash", "lgDash", "sysDash":
		return "dash"
	case "dot", "sysDot":
		return "dot"
	case "dashDot", "lgDashDot", "lgDashDotDot", "sysDashDot", "sysDashDotDot":
		return "dashDot"
	}
	return ""
}

// cuerpoDML es lo que cuenta de un `a:bodyPr` para el editor.
type cuerpoDML struct {
	anchor string
	ins    [4]string // lIns, tIns, rIns, bIns
}

func leerCuerpoDML(n *xnode) cuerpoDML {
	return cuerpoDML{anchor: n.attr("anchor"), ins: [4]string{n.attr("lIns"), n.attr("tIns"), n.attr("rIns"), n.attr("bIns")}}
}

// poner deja en una caja de texto su alineación vertical y su margen. El editor tiene un margen
// para los cuatro lados: solo se lee si el fichero dice los cuatro y son el mismo.
func (c cuerpoDML) poner(b *slideBox, wEMU float64) {
	b.VAlign = map[string]string{"ctr": "middle", "b": "bottom"}[c.anchor]
	if c.ins[0] == "" || c.ins[0] != c.ins[1] || c.ins[0] != c.ins[2] || c.ins[0] != c.ins[3] {
		return
	}
	if v, err := strconv.ParseFloat(c.ins[0], 64); err == nil {
		p := acotar(redondeo(v/emuPorPunto*escalaTexto(wEMU), 1), 0, margenCajaMax)
		b.Pad = &p
	}
}

// ponerTiempos lee de un `p:transition` lo que dura y cuándo avanza sola la diapositiva. La
// duración es la de `p14:dur`: la reserva de un AlternateContent no la lleva, y no la pisa.
func (sl *slideT) ponerTiempos(se xml.StartElement) {
	if v := coordenada(attrLocal(se, "dur")); v > 0 {
		sl.TransitionMS = float64(enMS(v, durMin, transicionMax))
	}
	if v := coordenada(attrLocal(se, "advTm")); v > 0 {
		sl.Advance = avanceSeg(v / 1000)
	}
}

// milesimas lee un porcentaje de DrawingML: milésimas de punto («50000») o, en OOXML estricto,
// «50%». Devuelve la fracción.
func milesimas(s string) float64 {
	if p, ok := strings.CutSuffix(strings.TrimSpace(s), "%"); ok {
		v, _ := strconv.ParseFloat(p, 64)
		return v / 100
	}
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v / 100000
}

// recorteDeDML lee un `a:srcRect`; nil si no quita nada (un lado negativo, que agranda el
// marco, tampoco cuenta).
func recorteDeDML(se xml.StartElement) *slideCrop {
	c := slideCrop{
		T: milesimas(attrLocal(se, "t")), R: milesimas(attrLocal(se, "r")),
		B: milesimas(attrLocal(se, "b")), L: milesimas(attrLocal(se, "l")),
	}
	if out, ok := recorteCaja(slideBox{Crop: &c}); ok {
		return &out
	}
	return nil
}

// opacidadUniforme es la opacidad de una forma entera (`p:sp`), si la tiene: su relleno, su
// trazo y todo su texto dicen la misma transparencia. Es como la escribe el exportador. Con una
// transparencia distinta en cada pieza —un velo con el texto opaco encima— no es de la caja, y
// los colores se mezclan con el fondo como siempre. Devuelve 1 si no la hay.
func opacidadUniforme(sp *xnode) float64 {
	pr := sp.kid("spPr")
	if pr == nil || sp.kid("style") != nil || pr.kid("gradFill") != nil || pr.kid("pattFill") != nil || pr.kid("blipFill") != nil {
		return 1
	}
	var piezas []*xnode // los rellenos que tienen que decir lo mismo; nil si uno no dice nada
	if f := pr.kid("solidFill"); f != nil {
		piezas = append(piezas, f)
	}
	if ln := pr.kid("ln"); ln != nil && ln.kid("noFill") == nil {
		piezas = append(piezas, ln.kid("solidFill"))
	}
	if tx := sp.kid("txBody"); tx != nil {
		for i := range tx.Kids {
			for _, r := range tx.Kids[i].tramos() {
				piezas = append(piezas, r.first("solidFill"))
			}
		}
	}
	alfa := -1.0
	for _, p := range piezas {
		v, ok := p.alfa()
		if !ok || alfa >= 0 && math.Abs(v-alfa) > 0.0005 {
			return 1
		}
		alfa = v
	}
	if alfa < 0 {
		return 1
	}
	return acotar(redondeo(alfa, 3), 0, 1)
}

// alfa es la transparencia que dice un `a:solidFill`.
func (n *xnode) alfa() (float64, bool) {
	if n == nil || len(n.Kids) != 1 {
		return 0, false
	}
	a := n.Kids[0].kid("alpha")
	if a == nil {
		return 0, false
	}
	return milesimas(a.attr("val")), true
}

// tramos son los `a:r` y `a:fld` con texto de un párrafo.
func (n *xnode) tramos() []*xnode {
	var out []*xnode
	for i := range n.Kids {
		k := &n.Kids[i]
		if l := k.XMLName.Local; l != "r" && l != "fld" {
			continue
		}
		if t := k.kid("t"); t != nil && t.Text != "" {
			out = append(out, k)
		}
	}
	return out
}

// opacidadDeSp busca la opacidad uniforme de la forma que empieza donde está el decodificador,
// sin moverlo: se mira aparte el trozo de la parte que ocupa. 1 si no la hay.
func (p *pptxDec) opacidadDeSp() float64 {
	if p.lector == nil {
		return 1
	}
	ini := int(p.lector.InputOffset())
	if ini > len(p.crudo) {
		return 1
	}
	dentro, _, ok := bytes.Cut(p.crudo[ini:], []byte(":sp>"))
	if !ok || !bytes.Contains(dentro, []byte("alpha")) {
		return 1
	}
	dentro = dentro[:bytes.LastIndexByte(dentro, '<')+1] // sin el prefijo del cierre («</p»)
	var sp xnode
	if xml.Unmarshal([]byte("<sp>"+string(dentro)+"/sp>"), &sp) != nil {
		return 1
	}
	return opacidadUniforme(&sp)
}
