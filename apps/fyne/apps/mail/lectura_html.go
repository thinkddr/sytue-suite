// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"encoding/base64"
	"maps"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// SanearHTMLLectura prepara el HTML de un correo RECIBIDO para pintarlo con `notes.Leer`:
//
//  1. Extrae las reglas CSS de los bloques `<style>` (en `<head>` y `<body>`) y las
//     incrusta en el `style` de cada elemento que encaja (`etiqueta`, `.clase`, `.a.b`,
//     `#id`, `etiqueta.clase`, descendientes y `>` hijo directo, `:link`/`:visited`),
//     respetando el orden y `!important`.
//  2. Traduce atributos y etiquetas clásicas de correo (`bgcolor`, `align`, `<center>`,
//     `<font>`, color sólido de `background:` aunque lleve `url(...)`, atajo `font:`,
//     `<body>` con fondo/tinta) a propiedades CSS que `notes.Leer` sí sabe pintar, y
//     propaga la tipografía y el color heredados a través de tablas anidadas.
//  3. Descarta bloques ocultos (`display: none`, `mso-hide: all`, `visibility: hidden`,
//     preheaders `max-height: 0; overflow: hidden` / `opacity: 0`), píxeles espía de
//     1×1 o 0×0 y todo contenido activo (`<script>`, `on*`, `javascript:`, `url(` en CSS).
//  4. Conserva imágenes `https:`, `cid:` (sin distinguir mayúsculas), `data:image/*`
//     rasterizadas (sin SVG), promueve `http://` y `//` a `https://` y usa `srcset` si
//     falta `src`, para cargarlas tras el permiso de «Mostrar imágenes».
//
// `SanearHTML` (pegar.go) no se toca: sigue siendo exactamente `sanitizeHtml` de la web
// para el portapapeles del redactor.
func SanearHTMLLectura(entrada string) string { return (&saneadorLectura{}).sanear(entrada) }

// sanearParaPantalla es SanearHTMLLectura para `notes.LeerCorreo`, que maqueta el correo con
// sus cajas: el estilo sale con todo lo que ese lector entiende y en el orden de la cascada,
// el `align` va aparte del `text-align` (centra también las tablas) y no se le añade nada a
// las tablas. Pasan además los fondos con imagen (lectura_fondo.go) y los SVG (lectura_svg.go).
// `medio` contesta a las `@media` del correo.
func sanearParaPantalla(entrada string, medio medioLectura) string {
	return (&saneadorLectura{cajas: true, medio: medio}).sanear(entrada)
}

// saneadorLectura es un saneado en marcha.
type saneadorLectura struct {
	reglas []reglaCSS
	cajas  bool // para pantalla: ver sanearParaPantalla
	medio  medioLectura
}

func (s *saneadorLectura) sanear(entrada string) string {
	// Sin guiones: el marco de la web no los corre, así que ahí un `<noscript>` se lee.
	doc, err := html.ParseWithOptions(strings.NewReader(entrada), html.ParseOptionEnableScripting(false))
	if err != nil {
		return ""
	}
	s.reglas = extraerReglasCSS(doc, s.medio)
	cuerpo := cuerpoDe(doc)
	if cuerpo == nil {
		return ""
	}
	var b strings.Builder
	mapaCuerpo := s.mapaEstilos(cuerpo, nil)
	estiloCuerpo := s.serializar(mapaCuerpo)
	envolverCuerpo := estiloCuerpo != ""
	if envolverCuerpo {
		b.WriteString(`<div style="` + html.EscapeString(estiloCuerpo) + `">`)
	}
	heredado := heredarDesdeMapa(nil, mapaCuerpo, true)
	s.en(&b, cuerpo, []*html.Node{cuerpo}, heredado, 0, false)
	if envolverCuerpo {
		b.WriteString("</div>")
	}
	return b.String()
}

type declCSS struct {
	prop, val  string
	importante bool
}

type reglaCSS struct {
	partes []selectorSimple
	decls  []declCSS
	orden  int
	spec   int
}

type selectorSimple struct {
	tag         string
	id          string
	clases      []string
	hijoDirecto bool // relación `>` con la parte anterior
}

var (
	reComentariosCSS = expresion.Perezosa(`(?s)/\*.*?\*/`)
	reHexSinAlmoh    = expresion.Perezosa(`^[0-9a-fA-F]{3}$|^[0-9a-fA-F]{6}$`)
	reFuncionRGB     = expresion.Perezosa(`(?i)rgba?\([^)]*\)`)
	reTamanoFont     = expresion.Perezosa(`(?i)^([0-9]+(?:\.[0-9]+)?(?:px|pt|em|rem|%)|xx-small|x-small|small|medium|large|x-large|xx-large|xxx-large)(?:/([^\s]+))?$`)
	tamanosFontHTML  = map[string]string{
		"1": "10px", "2": "13px", "3": "16px", "4": "18px",
		"5": "24px", "6": "32px", "7": "48px",
	}
	// propiedadesSoloControl se conservan en el mapa de estilos para detectar bloques
	// ocultos (preheaders), pero no se emiten en el atributo `style` saneado.
	propiedadesSoloControl = conjunto("display", "mso-hide", "visibility", "opacity", "max-height", "overflow", "position", "left", "top")
	// estilosCajas y atributosCajas son lo que, además, entiende `notes.LeerCorreo`, y
	// etiquetasCajas, las que no están en la lista del redactor y él lee tal cual.
	estilosCajas = conjunto("display", "float", "text-transform", "list-style", "list-style-type",
		"background-size", "background-position", "background-repeat", "background-clip", "-webkit-background-clip",
		"min-height", "word-spacing", "flex", "flex-direction", "flex-wrap", "flex-flow", "flex-grow", "flex-shrink", "flex-basis", "order",
		"gap", "row-gap", "column-gap", "grid-gap", "grid-row-gap", "grid-column-gap", "grid-template-columns", "grid-column",
		"justify-content", "justify-items", "justify-self", "align-items", "align-self", "place-items", "place-content",
		"border-spacing", "box-sizing", "text-decoration-line",
		"border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
		"border-top-style", "border-right-style", "border-bottom-style", "border-left-style",
		"border-top-color", "border-right-color", "border-bottom-color", "border-left-color")
	atributosCajas = map[string][]string{
		"img": {"align"}, "table": {"height"}, "tr": {"height"}, "td": {"nowrap"}, "th": {"nowrap"},
		"ol": {"start"}, "li": {"value"}, "hr": {"width"},
	}
	etiquetasCajas = conjunto("small", "big", "tt", "kbd", "samp", "var", "cite", "dfn", "ins", "del", "mark",
		"dl", "dt", "dd")
	// cajasSueltas son las que solo son una caja: van como `<div>`, con su estilo.
	cajasSueltas = conjunto("section", "article", "main", "header", "footer", "nav", "aside", "address", "form",
		"fieldset", "details", "summary", "center")
	// abiertasAlLeer son las que el redactor tira con lo de dentro y un correo recibido no: el
	// navegador enseña lo que lleva un formulario, un botón o un `<noscript>`.
	abiertasAlLeer        = conjunto("form", "button", "noscript")
	propiedadesHeredables = []string{"color", "font-family", "font-size", "font-weight", "font-style", "text-align"}
)

// extraerReglasCSS recoge todas las reglas simples de los `<style>` del documento.
func extraerReglasCSS(doc *html.Node, medio medioLectura) []reglaCSS {
	var hojas []string
	var buscar func(*html.Node, int)
	buscar = func(n *html.Node, prof int) {
		if n == nil || prof > 200 || len(hojas) >= 32 {
			return
		}
		if n.Type == html.ElementNode && n.Data == "style" {
			if q, ok := atributoDe(n, "media"); ok && !medio.casa(q) {
				return
			}
			var sb strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.TextNode {
					sb.WriteString(c.Data)
				}
			}
			if sb.Len() > 0 {
				hojas = append(hojas, sb.String())
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			buscar(c, prof+1)
		}
	}
	buscar(doc, 0)
	var out []reglaCSS
	for _, hoja := range hojas {
		out = append(out, analizarCSS(hoja, len(out), medio)...)
		if len(out) >= 2000 {
			break
		}
	}
	return out
}

func analizarCSS(hoja string, ordenBase int, medio medioLectura) []reglaCSS {
	limpia := reComentariosCSS.ReplaceAllString(hoja, "")
	var out []reglaCSS
	i, n := 0, len(limpia)
	for i < n && len(out) < 2000 {
		for i < n && (limpia[i] <= ' ' || limpia[i] == ';') {
			i++
		}
		if i >= n {
			break
		}
		if limpia[i] == '@' {
			i = saltarOEntrarArroba(limpia, i, &out, ordenBase, medio)
			continue
		}
		llave := strings.IndexByte(limpia[i:], '{')
		if llave < 0 {
			break
		}
		selectores := limpia[i : i+llave]
		cierre := buscarCierreBloque(limpia, i+llave+1)
		cuerpo := limpia[i+llave+1 : cierre]
		i = min(cierre+1, n)
		decls := analizarDeclaracionesCSS(cuerpo)
		if len(decls) == 0 {
			continue
		}
		for sel := range strings.SplitSeq(selectores, ",") {
			if partes, spec, ok := analizarSelector(sel); ok {
				out = append(out, reglaCSS{partes: partes, decls: decls, orden: ordenBase + len(out), spec: spec})
			}
		}
	}
	return out
}

func saltarOEntrarArroba(css string, i int, out *[]reglaCSS, ordenBase int, medio medioLectura) int {
	n := len(css)
	j := i
	for j < n && css[j] != '{' && css[j] != ';' {
		j++
	}
	if j >= n {
		return n
	}
	if css[j] == ';' {
		return j + 1
	}
	cierre := buscarCierreBloque(css, j+1)
	// Entra en las `@media` que casan; `@font-face`, `@keyframes` y lo demás se saltan.
	if consulta, ok := strings.CutPrefix(strings.ToLower(css[i:j]), "@media"); ok && medio.casa(consulta) && len(*out) < 2000 {
		*out = append(*out, analizarCSS(css[j+1:cierre], ordenBase+len(*out), medio)...)
	}
	return min(cierre+1, n)
}

func buscarCierreBloque(s string, desde int) int {
	prof := 1
	for i := desde; i < len(s); i++ {
		switch s[i] {
		case '{':
			prof++
		case '}':
			prof--
			if prof == 0 {
				return i
			}
		}
	}
	return len(s)
}

func analizarDeclaracionesCSS(bloque string) []declCSS {
	var out []declCSS
	for _, decl := range notes.PartirCSS(bloque, ';') {
		prop, val, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		prop = strings.ToLower(strings.TrimSpace(prop))
		val = strings.TrimSpace(val)
		if prop == "" || val == "" {
			continue
		}
		imp := false
		if sinImp, ok := strings.CutSuffix(strings.ToLower(val), "!important"); ok {
			imp = true
			val = strings.TrimSpace(val[:len(sinImp)])
		}
		if val == "" {
			continue
		}
		if prop == "font" {
			out = append(out, expandirAtajoFont(val, imp)...)
			continue
		}
		out = append(out, declCSS{prop: prop, val: val, importante: imp})
	}
	return out
}

func expandirAtajoFont(val string, imp bool) []declCSS {
	campos := strings.Fields(val)
	var out []declCSS
	idxTam := -1
	for i, tok := range campos {
		low := strings.ToLower(tok)
		switch low {
		case "italic", "oblique":
			out = append(out, declCSS{prop: "font-style", val: low, importante: imp})
			continue
		case "bold", "bolder", "600", "700", "800", "900", "normal", "300", "400", "500":
			out = append(out, declCSS{prop: "font-weight", val: low, importante: imp})
			continue
		}
		if m := reTamanoFont.FindStringSubmatch(tok); m != nil {
			out = append(out, declCSS{prop: "font-size", val: m[1], importante: imp})
			if m[2] != "" {
				out = append(out, declCSS{prop: "line-height", val: m[2], importante: imp})
			}
			idxTam = i
			break
		}
	}
	if idxTam >= 0 && idxTam+1 < len(campos) {
		fam := strings.TrimSpace(strings.Join(campos[idxTam+1:], " "))
		if fam != "" {
			out = append(out, declCSS{prop: "font-family", val: fam, importante: imp})
		}
	}
	return out
}

func analizarSelector(sel string) ([]selectorSimple, int, bool) {
	sel = strings.TrimSpace(sel)
	if sel == "" || strings.ContainsAny(sel, "[+~*") {
		return nil, 0, false
	}
	// Normaliza `>` con espacios alrededor para aceptar `div>p` y `div > p`.
	sel = strings.ReplaceAll(sel, ">", " > ")
	campos := strings.Fields(sel)
	if len(campos) == 0 {
		return nil, 0, false
	}
	partes := make([]selectorSimple, 0, len(campos))
	spec := 0
	hijoDirecto := false
	for _, tok := range campos {
		if tok == ">" {
			if len(partes) == 0 || hijoDirecto {
				return nil, 0, false
			}
			hijoDirecto = true
			continue
		}
		if len(partes) >= 5 {
			return nil, 0, false
		}
		s, sp, ok := analizarSelectorSimple(tok)
		if !ok {
			return nil, 0, false
		}
		s.hijoDirecto = hijoDirecto
		hijoDirecto = false
		partes = append(partes, s)
		spec += sp
	}
	if len(partes) == 0 || hijoDirecto {
		return nil, 0, false
	}
	return partes, spec, true
}

func analizarSelectorSimple(tok string) (selectorSimple, int, bool) {
	// Admite `:link` y `:visited` (resets típicos de boletines) y rechaza otros pseudo-selectores.
	if idx := strings.IndexByte(tok, ':'); idx >= 0 {
		pseudo := strings.ToLower(tok[idx:])
		if pseudo != ":link" && pseudo != ":visited" {
			return selectorSimple{}, 0, false
		}
		tok = tok[:idx]
		if tok == "" {
			return selectorSimple{}, 0, false
		}
	}
	var s selectorSimple
	var spec int
	// Divide en partes por `.` y `#`: admite `etiqueta`, `.a.b`, `#id`, `td.a.b`, `a#id.btn`.
	if hash := strings.IndexByte(tok, '#'); hash >= 0 {
		antes, despues := tok[:hash], tok[hash+1:]
		if antes != "" {
			s.tag, spec = strings.ToLower(antes), 1
		}
		idPart, restoClases, tieneClases := strings.Cut(despues, ".")
		if idPart == "" {
			return selectorSimple{}, 0, false
		}
		s.id, spec = strings.ToLower(idPart), spec+100
		if tieneClases {
			for cl := range strings.SplitSeq(restoClases, ".") {
				if cl == "" {
					return selectorSimple{}, 0, false
				}
				s.clases = append(s.clases, strings.ToLower(cl))
				spec += 10
			}
		}
		return s, spec, true
	}
	if dot := strings.IndexByte(tok, '.'); dot >= 0 {
		antes, restoClases := tok[:dot], tok[dot+1:]
		if antes != "" {
			s.tag, spec = strings.ToLower(antes), 1
		}
		for cl := range strings.SplitSeq(restoClases, ".") {
			if cl == "" {
				return selectorSimple{}, 0, false
			}
			s.clases = append(s.clases, strings.ToLower(cl))
			spec += 10
		}
		return s, spec, true
	}
	s.tag, spec = strings.ToLower(tok), 1
	return s, spec, true
}

func coincideSimple(n *html.Node, s selectorSimple) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	if s.tag != "" && n.Data != s.tag {
		return false
	}
	if s.id != "" {
		id, _ := atributoDe(n, "id")
		if !strings.EqualFold(strings.TrimSpace(id), s.id) {
			return false
		}
	}
	if len(s.clases) > 0 {
		cl, _ := atributoDe(n, "class")
		for _, buscada := range s.clases {
			encontrada := false
			for tok := range strings.FieldsSeq(cl) {
				if strings.EqualFold(tok, buscada) {
					encontrada = true
					break
				}
			}
			if !encontrada {
				return false
			}
		}
	}
	return true
}

func coincideRegla(n *html.Node, ancestros []*html.Node, r reglaCSS) bool {
	k := len(r.partes) - 1
	if !coincideSimple(n, r.partes[k]) {
		return false
	}
	directo := r.partes[k].hijoDirecto
	k--
	for i := len(ancestros) - 1; i >= 0 && k >= 0; i-- {
		if coincideSimple(ancestros[i], r.partes[k]) {
			directo = r.partes[k].hijoDirecto
			k--
			continue
		}
		if directo {
			return false
		}
	}
	return k < 0
}

type valorCSS struct {
	val        string
	importante bool
	spec       int
	orden      int
}

func (s *saneadorLectura) aplicar(mapa map[string]valorCSS, d declCSS, spec, orden int) {
	prop, val := s.normalizar(d.prop, d.val)
	if prop == "" || val == "" {
		return
	}
	if prev, existe := mapa[prop]; existe {
		if prev.importante && !d.importante {
			return
		}
		if prev.importante == d.importante && (spec < prev.spec || (spec == prev.spec && orden < prev.orden)) {
			return
		}
	}
	mapa[prop] = valorCSS{val: val, importante: d.importante, spec: spec, orden: orden}
}

func (s *saneadorLectura) normalizar(prop, valor string) (string, string) {
	if s.cajas && (prop == "background" || prop == "background-image") {
		return prop, fondoSeguro(prop, valor)
	}
	v := strings.ToLower(valor)
	if strings.Contains(v, "expression") || strings.Contains(v, "javascript:") ||
		strings.Contains(v, "/*") || strings.Contains(v, `\`) {
		return "", ""
	}
	if prop == "background" {
		// Fuera de la pantalla no se emite ningún `url(...)`, pero sí su color de respaldo: si no,
		// se pierde el fondo de los banners con texto blanco.
		if col := extraerColorDeFondo(valor); col != "" {
			return "background-color", col
		}
		return "", ""
	}
	if strings.Contains(v, "url(") {
		return "", ""
	}
	if prop == "display" {
		// `-webkit-flex` es `flex`; `-ms-flexbox` y los demás son para otros navegadores, y no
		// pisan al que esté bien dicho.
		if v = strings.TrimPrefix(v, "-webkit-"); strings.HasPrefix(v, "-") || v == "box" {
			return "", ""
		}
	}
	if propiedadesSoloControl[prop] {
		return prop, v
	}
	if !estilosPegado[prop] && (!s.cajas || !estilosCajas[prop]) {
		return "", ""
	}
	if prop == "color" || prop == "background-color" {
		valor = normalizarColorHTML(valor)
	}
	return prop, valor
}

func extraerColorDeFondo(valor string) string {
	if _, ok := tokens.ParseColor(valor); ok && !strings.EqualFold(strings.TrimSpace(valor), "transparent") {
		return strings.TrimSpace(valor)
	}
	if m := reFuncionRGB.FindString(valor); m != "" {
		if _, ok := tokens.ParseColor(m); ok {
			return strings.TrimSpace(m)
		}
	}
	for tok := range strings.FieldsSeq(valor) {
		low := strings.ToLower(tok)
		if strings.Contains(low, "url(") || strings.Contains(low, "gradient(") {
			continue
		}
		c := normalizarColorHTML(tok)
		if _, ok := tokens.ParseColor(c); ok && !strings.EqualFold(c, "transparent") {
			return c
		}
	}
	return ""
}

func normalizarColorHTML(s string) string {
	s = strings.TrimSpace(s)
	if reHexSinAlmoh.MatchString(s) {
		return "#" + s
	}
	return s
}

func (s *saneadorLectura) mapaEstilos(n *html.Node, ancestros []*html.Node) map[string]valorCSS {
	m := map[string]valorCSS{}
	s.atributosDePresentacion(m, n)
	for _, r := range s.reglas {
		if coincideRegla(n, ancestros, r) {
			for idx, d := range r.decls {
				s.aplicar(m, d, r.spec, r.orden*1000+idx)
			}
		}
	}
	if crudo, ok := atributoDe(n, "style"); ok && crudo != "" {
		for idx, d := range analizarDeclaracionesCSS(crudo) {
			s.aplicar(m, d, 10000, 1e7+idx)
		}
	}
	return m
}

func (s *saneadorLectura) atributosDePresentacion(m map[string]valorCSS, n *html.Node) {
	// Atributos de presentación HTML (especificidad 0: los pisa CSS y el `style` en línea).
	if bg, ok := atributoDe(n, "bgcolor"); ok && strings.TrimSpace(bg) != "" {
		s.aplicar(m, declCSS{prop: "background-color", val: bg}, 0, -3)
	}
	if bg, ok := atributoDe(n, "background"); ok && s.cajas && conFondoDeAtributo[n.Data] {
		s.aplicar(m, declCSS{prop: "background-image", val: `url("` + direccionEnCSS.Replace(bg) + `")`}, 0, -3)
	}
	if al, ok := atributoDe(n, "align"); ok {
		if a := strings.ToLower(strings.TrimSpace(al)); a == "left" || a == "center" || a == "right" || a == "justify" {
			s.alinear(m, n, a)
		}
	}
	switch n.Data {
	case "body":
		if txt, ok := atributoDe(n, "text"); ok && strings.TrimSpace(txt) != "" {
			s.aplicar(m, declCSS{prop: "color", val: txt}, 0, -3)
		}
	case "center":
		s.alinear(m, n, "center")
	case "font":
		s.atributosFont(m, n)
	}
}

// alinear es el `align` de un elemento. En pantalla es el `-webkit-center` del navegador, que
// centra también las tablas de dentro; y el de una tabla o una imagen coloca a ellas y no a su
// texto, así que va como atributo (notes/correo_css.go).
func (s *saneadorLectura) alinear(m map[string]valorCSS, n *html.Node, a string) {
	if s.cajas {
		if n.Data == "table" || n.Data == "img" || n.Data == "hr" {
			return
		}
		if a != "justify" {
			a = "-webkit-" + a
		}
	}
	s.aplicar(m, declCSS{prop: "text-align", val: a}, 0, -3)
}

func (s *saneadorLectura) atributosFont(m map[string]valorCSS, n *html.Node) {
	if col, ok := atributoDe(n, "color"); ok && strings.TrimSpace(col) != "" {
		s.aplicar(m, declCSS{prop: "color", val: col}, 0, -3)
	}
	if face, ok := atributoDe(n, "face"); ok && strings.TrimSpace(face) != "" {
		s.aplicar(m, declCSS{prop: "font-family", val: face}, 0, -3)
	}
	if sz, ok := atributoDe(n, "size"); ok {
		if px, ok2 := tamanosFontHTML[strings.TrimSpace(sz)]; ok2 {
			s.aplicar(m, declCSS{prop: "font-size", val: px}, 0, -3)
		}
	}
}

func esCeroCSS(v string) bool {
	s := strings.TrimSpace(strings.ToLower(v))
	return s == "0" || s == "0px" || s == "0em" || s == "0rem" || s == "0%"
}

// fueraDeLaVista dice si una caja con `position` se ha mandado fuera de la página, que es otra
// manera de esconder un texto. Las demás se quedan en su sitio del flujo: puestas encima de otras
// no saldrían bien, porque los fondos van todos debajo de las imágenes y de la letra.
func fueraDeLaVista(m map[string]valorCSS) bool {
	if p := m["position"].val; p == "" || p == "static" {
		return false
	}
	for _, lado := range [2]string{"left", "top"} {
		v := strings.ToLower(m[lado].val)
		por := 1.0
		if n, ok := strings.CutSuffix(v, "em"); ok {
			v, por = strings.TrimSuffix(n, "r"), 16
		}
		if n, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64); err == nil && n*por <= -900 {
			return true
		}
	}
	return false
}

func esOcultoLectura(m map[string]valorCSS) bool {
	if fueraDeLaVista(m) {
		return true
	}
	if d, ok := m["display"]; ok && d.val == "none" {
		return true
	}
	if h, ok := m["mso-hide"]; ok && h.val == "all" {
		return true
	}
	if vis, ok := m["visibility"]; ok && vis.val == "hidden" {
		return true
	}
	altoCero := (m["max-height"].val != "" && esCeroCSS(m["max-height"].val)) ||
		(m["height"].val != "" && esCeroCSS(m["height"].val))
	if altoCero && m["overflow"].val == "hidden" {
		return true
	}
	if op, ok := m["opacity"]; ok && (op.val == "0" || op.val == "0.0") {
		if altoCero || m["overflow"].val == "hidden" || (m["font-size"].val != "" && esCeroCSS(m["font-size"].val)) {
			return true
		}
	}
	return false
}

// enCascada escribe las declaraciones de menos a más fuerte: un `padding: 0` que gana tiene que
// ir detrás del `padding-top` al que pisa.
func enCascada(m map[string]valorCSS) string {
	claves := make([]string, 0, len(m))
	for k := range m {
		if !propiedadesSoloControl[k] || k == "display" {
			claves = append(claves, k)
		}
	}
	slices.SortFunc(claves, func(a, b string) int {
		x, y := m[a], m[b]
		if x.importante != y.importante {
			if y.importante {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(x.spec, y.spec), cmp.Compare(x.orden, y.orden), strings.Compare(a, b))
	})
	for i, k := range claves {
		claves[i] = k + ": " + m[k].val
	}
	return strings.Join(claves, "; ")
}

func (s *saneadorLectura) serializar(m map[string]valorCSS) string {
	if s.cajas {
		return enCascada(m)
	}
	return serializarEstilosLectura(m)
}

func serializarEstilosLectura(m map[string]valorCSS) string {
	if len(m) == 0 {
		return ""
	}
	claves := make([]string, 0, len(m))
	for k := range maps.Keys(m) {
		if propiedadesSoloControl[k] {
			continue
		}
		claves = append(claves, k)
	}
	if len(claves) == 0 {
		return ""
	}
	// Orden determinista para tests y claves de caché.
	ordenarCadenas(claves)
	out := make([]string, 0, len(claves))
	for _, k := range claves {
		out = append(out, k+": "+m[k].val)
	}
	return strings.Join(out, "; ")
}

func ordenarCadenas(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

func heredarDesdeMapa(padre map[string]string, actual map[string]valorCSS, incluirFondo bool) map[string]string {
	out := make(map[string]string, len(propiedadesHeredables)+1)
	maps.Copy(out, padre)
	for _, k := range propiedadesHeredables {
		if v, ok := actual[k]; ok && v.val != "" {
			out[k] = v.val
		}
	}
	if incluirFondo {
		if bg, ok := actual["background-color"]; ok && bg.val != "" {
			out["background-color"] = bg.val
		}
	}
	return out
}

func aplicarHeredadoATabla(m map[string]valorCSS, heredado map[string]string, incluirFondo bool) {
	for _, k := range propiedadesHeredables {
		if _, ya := m[k]; !ya {
			if v := heredado[k]; v != "" {
				m[k] = valorCSS{val: v, spec: -1, orden: -10}
			}
		}
	}
	if incluirFondo {
		if _, ya := m["background-color"]; !ya {
			if bg := heredado["background-color"]; bg != "" {
				m["background-color"] = valorCSS{val: bg, spec: -1, orden: -10}
			}
		}
	}
}

func (s *saneadorLectura) en(b *strings.Builder, n *html.Node, ancestros []*html.Node, heredado map[string]string, prof int, pre bool) {
	if n == nil || prof > 200 {
		return
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		switch h.Type {
		case html.TextNode:
			t := h.Data
			if !pre {
				t = blancos.ReplaceAllString(t, " ")
			}
			b.WriteString(html.EscapeString(t))
			continue
		case html.ElementNode:
		default:
			continue
		}
		etiqueta := h.Data
		if s.aparte(b, h, ancestros) {
			continue
		}
		m := s.mapaEstilos(h, ancestros)
		if esOcultoLectura(m) {
			continue
		}
		if etiqueta == "img" && esPixelSeguimiento(h, m) {
			continue
		}
		s.medirSVG(h, m)
		destino := s.destino(etiqueta, m)
		siguienteHeredado := heredarDesdeMapa(heredado, m, false)
		if !etiquetasPegado[destino] && (!s.cajas || !etiquetasCajas[destino]) {
			s.en(b, h, append(ancestros, h), siguienteHeredado, prof+1, pre)
			continue
		}
		// `notes.Leer` lee cada tabla (y cada tabla anidada opaca) en aislamiento: inyectamos
		// el estilo heredado de `<body>`/ancestros en `<table>` para que no se pierda ni color
		// ni alineación ni tipografía en boletines con múltiples tablas anidadas.
		if destino == "table" && !s.cajas {
			aplicarHeredadoATabla(m, heredado, !enTablaAncestro(ancestros))
		}
		atrs, ok := s.atributos(destino, h, m, s.serializar(m))
		if !ok {
			continue
		}
		b.WriteString("<" + destino + atrs + ">")
		if vacias[destino] {
			continue
		}
		s.en(b, h, append(ancestros, h), siguienteHeredado, prof+1, pre || destino == "pre")
		b.WriteString("</" + destino + ">")
	}
}

// aparte dice si `n` no se lee como los demás: se suelta con todo, o es un `<svg>`, que en pantalla
// sale como imagen.
func (s *saneadorLectura) aparte(b *strings.Builder, n *html.Node, ancestros []*html.Node) bool {
	if n.Data == "svg" && s.cajas {
		s.svgEnLinea(b, n, ancestros)
		return true
	}
	return soltarConTodo[n.Data] && !abiertasAlLeer[n.Data]
}

// destino es la etiqueta con la que sale un elemento.
func (s *saneadorLectura) destino(etiqueta string, m map[string]valorCSS) string {
	switch {
	case etiqueta == "center":
		return "div"
	case etiqueta == "font":
		return "span"
	case s.cajas && cajasSueltas[etiqueta]:
		return "div"
	case s.cajas && etiqueta == "button":
		if _, ya := m["display"]; !ya {
			m["display"] = valorCSS{val: "inline-block", spec: -1}
		}
		return "span"
	case s.cajas && etiqueta == "label":
		return "span"
	}
	return etiqueta
}

func enTablaAncestro(ancestros []*html.Node) bool {
	for _, a := range ancestros {
		if a != nil && a.Type == html.ElementNode && a.Data == "table" {
			return true
		}
	}
	return false
}

func dimensionExplicita(n *html.Node, m map[string]valorCSS, prop string) (int, bool) {
	raw, ok := atributoDe(n, prop)
	if !ok || strings.TrimSpace(raw) == "" {
		if v, has := m[prop]; has {
			raw, ok = v.val, true
		}
	}
	if !ok {
		return 0, false
	}
	s := strings.TrimSpace(strings.ToLower(raw))
	s = strings.TrimSuffix(s, "px")
	if s == "" || strings.HasSuffix(s, "%") {
		return 0, false
	}
	var val int
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		val = val*10 + int(r-'0')
		if val > 10000 {
			return val, true
		}
	}
	return val, true
}

// esPixelSeguimiento descarta imágenes de seguimiento 1×1 o espaciadores 0×0 para no
// disparar avisos de imágenes bloqueadas ni pintar cajas vacías en el lector.
func esPixelSeguimiento(n *html.Node, m map[string]valorCSS) bool {
	w, hasW := dimensionExplicita(n, m, "width")
	h, hasH := dimensionExplicita(n, m, "height")
	if (hasW && w == 0) || (hasH && h == 0) {
		return true
	}
	return hasW && hasH && w <= 1 && h <= 1
}

func tieneBordeExplicitoTabla(n *html.Node, m map[string]valorCSS) bool {
	if b, ok := atributoDe(n, "border"); ok {
		s := strings.TrimSpace(b)
		if s != "" && s != "0" {
			return true
		}
	}
	if b, ok := m["border"]; ok {
		low := strings.ToLower(strings.TrimSpace(b.val))
		if low != "" && low != "0" && low != "0px" && low != "none" && !strings.HasPrefix(low, "0 ") && !strings.HasPrefix(low, "0px ") {
			return true
		}
	}
	return false
}

func (s *saneadorLectura) atributos(etiqueta string, n *html.Node, m map[string]valorCSS, estilo string) (string, bool) {
	var b strings.Builder
	poner := func(k, v string) { b.WriteString(" " + k + `="` + html.EscapeString(v) + `"`) }
	switch etiqueta {
	case "a":
		if href, ok := atributoDe(n, "href"); ok && urlSegura(href) {
			poner("href", href)
			poner("rel", "noopener noreferrer")
		}
	case "img":
		limpia, ok := s.srcDeImagen(n)
		if !ok {
			return "", false
		}
		poner("src", limpia)
	}
	tieneBorderAttr, tieneCellpaddingAttr := false, false
	admitidos := atributosPegado[etiqueta]
	if s.cajas {
		admitidos = slices.Concat(admitidos, atributosCajas[etiqueta])
	}
	for _, k := range admitidos {
		if v, ok := atributoDe(n, k); ok && !strings.Contains(strings.ToLower(v), "javascript:") {
			poner(k, v)
			if k == "border" {
				tieneBorderAttr = true
			}
			if k == "cellpadding" {
				tieneCellpaddingAttr = true
			}
		}
	}
	// En HTML de correo las tablas de maquetación no tienen bordes por defecto; en
	// `notes/tabla.go` una tabla sin `border="0"` dibuja la rejilla de Notepads.
	if etiqueta == "table" && !s.cajas {
		if !tieneBorderAttr && !tieneBordeExplicitoTabla(n, m) {
			poner("border", "0")
		}
		if !tieneCellpaddingAttr {
			poner("cellpadding", "0")
		}
	}
	if estilo != "" {
		poner("style", estilo)
	}
	return b.String(), true
}

func (s *saneadorLectura) srcDeImagen(n *html.Node) (string, bool) {
	segura := imagenSeguraLectura
	if s.cajas {
		segura = imagenDePantalla
	}
	if src, ok := atributoDe(n, "src"); ok {
		if limpia, ok2 := segura(src); ok2 {
			return limpia, true
		}
	}
	if srcset, ok := atributoDe(n, "srcset"); ok {
		for _, candidata := range urlsDeSrcset(srcset) {
			if limpia, ok2 := segura(candidata); ok2 {
				return limpia, true
			}
		}
	}
	return "", false
}

// urlsDeSrcset extrae las URL candidatas de un `srcset` respetando comas dentro de rutas
// de CDN (Cloudinary, Akamai, Zalando: `w_600,q_auto,f_auto`).
func urlsDeSrcset(valor string) []string {
	var out []string
	for i, n := 0, len(valor); i < n; {
		for i < n && (valor[i] <= ' ' || valor[i] == ',') {
			i++
		}
		if i >= n {
			break
		}
		inicio := i
		for i < n && valor[i] > ' ' {
			i++
		}
		u := valor[inicio:i]
		if strings.HasSuffix(u, ",") {
			u = strings.TrimRight(u, ",")
		} else {
			i = saltarDescriptorSrcset(valor, i)
		}
		if u != "" {
			out = append(out, u)
		}
	}
	return out
}

func saltarDescriptorSrcset(valor string, i int) int {
	n := len(valor)
	for i < n && valor[i] <= ' ' {
		i++
	}
	parens := 0
	for i < n {
		switch valor[i] {
		case '(':
			parens++
		case ')':
			if parens > 0 {
				parens--
			}
		case ',':
			if parens == 0 {
				return i + 1
			}
		}
		i++
	}
	return i
}

// imagenSeguraLectura admite `https:`, `cid:`, `data:image/*` rasterizada (sin SVG) y
// promueve `http://` y `//` a `https://` para cargarlas con seguridad tras «Mostrar imágenes».
func imagenSeguraLectura(u string) (string, bool) {
	s := strings.TrimSpace(u)
	v := strings.ToLower(s)
	switch {
	case strings.HasPrefix(v, "https://"):
		return s, true
	case strings.HasPrefix(v, "http://"):
		return "https://" + s[len("http://"):], true
	case strings.HasPrefix(v, "//") && len(s) > 2:
		return "https:" + s, true
	case strings.HasPrefix(v, "cid:"):
		return s, true
	case strings.HasPrefix(v, "data:"):
		if _, ok := imagenDeDatosLectura(s); ok {
			return s, true
		}
	}
	return "", false
}

// tiposEnLineaLectura amplía `tiposEnLinea` con alias comunes de correo (image/jpg, x-png, bmp).
var tiposEnLineaLectura = map[string]bool{
	"image/png": true, "image/x-png": true, "image/jpeg": true, "image/jpg": true,
	"image/pjpeg": true, "image/gif": true, "image/webp": true, "image/bmp": true,
	"image/x-icon": true, "image/vnd.microsoft.icon": true, "image/avif": true,
}

func imagenDeDatosLectura(src string) ([]byte, bool) {
	cabeza, datos, ok := strings.Cut(strings.TrimSpace(src), ",")
	cabeza = strings.ToLower(cabeza)
	tipo, b64 := strings.CutSuffix(strings.TrimPrefix(cabeza, "data:"), ";base64")
	tipo = strings.TrimSpace(strings.Split(tipo, ";")[0])
	if !ok || !b64 || !tiposEnLineaLectura[tipo] || !strings.HasPrefix(cabeza, "data:") {
		return nil, false
	}
	limpio := strings.Join(strings.Fields(datos), "")
	crudo, err := base64.StdEncoding.DecodeString(limpio)
	if err != nil {
		crudo, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(limpio, "="))
	}
	if err != nil || len(crudo) == 0 {
		return nil, false
	}
	return crudo, true
}

// tieneContenidoVisibleHTML indica si el HTML saneado contiene al menos texto legible o
// alguna imagen; si queda vacío (p. ej. solo preheaders ocultos), el lector cae al texto.
func tieneContenidoVisibleHTML(saneado string) bool {
	if strings.TrimSpace(saneado) == "" {
		return false
	}
	z := html.NewTokenizer(strings.NewReader(saneado))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return false
		case html.TextToken:
			if strings.TrimSpace(string(z.Text())) != "" {
				return true
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			nombre, _ := z.TagName()
			if string(nombre) == "img" {
				return true
			}
		default:
		}
	}
}
