// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/base64"
	"maps"
	"strings"

	"golang.org/x/net/html"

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
func SanearHTMLLectura(entrada string) string {
	doc, err := html.Parse(strings.NewReader(entrada))
	if err != nil {
		return ""
	}
	reglas := extraerReglasCSS(doc)
	cuerpo := cuerpoDe(doc)
	if cuerpo == nil {
		return ""
	}
	var b strings.Builder
	mapaCuerpo := mapaEstilosLectura(cuerpo, nil, reglas)
	estiloCuerpo := serializarEstilosLectura(mapaCuerpo)
	envolverCuerpo := estiloCuerpo != ""
	if envolverCuerpo {
		b.WriteString(`<div style="` + html.EscapeString(estiloCuerpo) + `">`)
	}
	heredado := heredarDesdeMapa(nil, mapaCuerpo, true)
	sanearLecturaEn(&b, cuerpo, []*html.Node{cuerpo}, reglas, heredado, 0, false)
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
	propiedadesSoloControl = conjunto("display", "mso-hide", "visibility", "opacity", "max-height", "overflow")
	propiedadesHeredables  = []string{"color", "font-family", "font-size", "font-weight", "font-style", "text-align"}
)

// extraerReglasCSS recoge todas las reglas simples de los `<style>` del documento.
func extraerReglasCSS(doc *html.Node) []reglaCSS {
	var hojas []string
	var buscar func(*html.Node, int)
	buscar = func(n *html.Node, prof int) {
		if n == nil || prof > 200 || len(hojas) >= 32 {
			return
		}
		if n.Type == html.ElementNode && n.Data == "style" {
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
		out = append(out, analizarCSS(hoja, len(out))...)
		if len(out) >= 2000 {
			break
		}
	}
	return out
}

func analizarCSS(hoja string, ordenBase int) []reglaCSS {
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
			i = saltarOEntrarArroba(limpia, i, &out, ordenBase)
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

func saltarOEntrarArroba(css string, i int, out *[]reglaCSS, ordenBase int) int {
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
	encabezado := strings.Join(strings.Fields(strings.ToLower(css[i:j])), " ")
	cierre := buscarCierreBloque(css, j+1)
	// Expande `@media screen`, `@media only screen`, `@media all` y `@media only all`;
	// descarta `@media (max-width:...)`, `@media print`, `@media (prefers-color-scheme:dark)`,
	// `@font-face` y `@keyframes`.
	switch encabezado {
	case "@media screen", "@media only screen", "@media all", "@media only all":
		if len(*out) < 2000 {
			*out = append(*out, analizarCSS(css[j+1:cierre], ordenBase+len(*out))...)
		}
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
	for decl := range strings.SplitSeq(bloque, ";") {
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

func aplicarDeclLectura(mapa map[string]valorCSS, d declCSS, spec, orden int) {
	prop, val := normalizarPropLectura(d.prop, d.val)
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

func normalizarPropLectura(prop, valor string) (string, string) {
	v := strings.ToLower(valor)
	if strings.Contains(v, "expression") || strings.Contains(v, "javascript:") ||
		strings.Contains(v, "/*") || strings.Contains(v, `\`) {
		return "", ""
	}
	if prop == "background" {
		// Extrae el color sólido de respaldo incluso si el atajo trae `url(...)`:
		// nunca se emite `url(...)`, pero no se pierde el fondo de banners con texto blanco.
		if col := extraerColorDeFondo(valor); col != "" {
			return "background-color", col
		}
		return "", ""
	}
	if strings.Contains(v, "url(") {
		return "", ""
	}
	if propiedadesSoloControl[prop] {
		return prop, v
	}
	if !estilosPegado[prop] {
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

func mapaEstilosLectura(n *html.Node, ancestros []*html.Node, reglas []reglaCSS) map[string]valorCSS {
	m := map[string]valorCSS{}
	aplicarAtributosPresentacion(m, n)
	for _, r := range reglas {
		if coincideRegla(n, ancestros, r) {
			for _, d := range r.decls {
				aplicarDeclLectura(m, d, r.spec, r.orden)
			}
		}
	}
	if crudo, ok := atributoDe(n, "style"); ok && crudo != "" {
		for idx, d := range analizarDeclaracionesCSS(crudo) {
			aplicarDeclLectura(m, d, 10000, 10000+idx)
		}
	}
	return m
}

func aplicarAtributosPresentacion(m map[string]valorCSS, n *html.Node) {
	// Atributos de presentación HTML (especificidad 0: los pisa CSS y el `style` en línea).
	if bg, ok := atributoDe(n, "bgcolor"); ok && strings.TrimSpace(bg) != "" {
		aplicarDeclLectura(m, declCSS{prop: "background-color", val: bg}, 0, -3)
	}
	if al, ok := atributoDe(n, "align"); ok {
		if a := strings.ToLower(strings.TrimSpace(al)); a == "left" || a == "center" || a == "right" || a == "justify" {
			aplicarDeclLectura(m, declCSS{prop: "text-align", val: a}, 0, -3)
		}
	}
	switch n.Data {
	case "body":
		if txt, ok := atributoDe(n, "text"); ok && strings.TrimSpace(txt) != "" {
			aplicarDeclLectura(m, declCSS{prop: "color", val: txt}, 0, -3)
		}
	case "center":
		aplicarDeclLectura(m, declCSS{prop: "text-align", val: "center"}, 0, -3)
	case "font":
		aplicarAtributosFont(m, n)
	}
}

func aplicarAtributosFont(m map[string]valorCSS, n *html.Node) {
	if col, ok := atributoDe(n, "color"); ok && strings.TrimSpace(col) != "" {
		aplicarDeclLectura(m, declCSS{prop: "color", val: col}, 0, -3)
	}
	if face, ok := atributoDe(n, "face"); ok && strings.TrimSpace(face) != "" {
		aplicarDeclLectura(m, declCSS{prop: "font-family", val: face}, 0, -3)
	}
	if sz, ok := atributoDe(n, "size"); ok {
		if px, ok2 := tamanosFontHTML[strings.TrimSpace(sz)]; ok2 {
			aplicarDeclLectura(m, declCSS{prop: "font-size", val: px}, 0, -3)
		}
	}
}

func esCeroCSS(v string) bool {
	s := strings.TrimSpace(strings.ToLower(v))
	return s == "0" || s == "0px" || s == "0em" || s == "0rem" || s == "0%"
}

func esOcultoLectura(m map[string]valorCSS) bool {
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

func sanearLecturaEn(b *strings.Builder, n *html.Node, ancestros []*html.Node, reglas []reglaCSS, heredado map[string]string, prof int, pre bool) {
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
		if soltarConTodo[etiqueta] {
			continue
		}
		m := mapaEstilosLectura(h, ancestros, reglas)
		if esOcultoLectura(m) {
			continue
		}
		if etiqueta == "img" && esPixelSeguimiento(h, m) {
			continue
		}
		destino := etiqueta
		switch etiqueta {
		case "center":
			destino = "div"
		case "font":
			destino = "span"
		}
		siguienteHeredado := heredarDesdeMapa(heredado, m, false)
		if !etiquetasPegado[destino] {
			sanearLecturaEn(b, h, append(ancestros, h), reglas, siguienteHeredado, prof+1, pre)
			continue
		}
		// `notes.Leer` lee cada tabla (y cada tabla anidada opaca) en aislamiento: inyectamos
		// el estilo heredado de `<body>`/ancestros en `<table>` para que no se pierda ni color
		// ni alineación ni tipografía en boletines con múltiples tablas anidadas.
		if destino == "table" {
			aplicarHeredadoATabla(m, heredado, !enTablaAncestro(ancestros))
		}
		estilo := serializarEstilosLectura(m)
		atrs, ok := atributosLectura(destino, h, m, estilo)
		if !ok {
			continue
		}
		b.WriteString("<" + destino + atrs + ">")
		if vacias[destino] {
			continue
		}
		sanearLecturaEn(b, h, append(ancestros, h), reglas, siguienteHeredado, prof+1, pre || destino == "pre")
		b.WriteString("</" + destino + ">")
	}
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

func atributosLectura(etiqueta string, n *html.Node, m map[string]valorCSS, estilo string) (string, bool) {
	var b strings.Builder
	poner := func(k, v string) { b.WriteString(" " + k + `="` + html.EscapeString(v) + `"`) }
	switch etiqueta {
	case "a":
		if href, ok := atributoDe(n, "href"); ok && urlSegura(href) {
			poner("href", href)
			poner("rel", "noopener noreferrer")
		}
	case "img":
		limpia, ok := srcDeImagenLectura(n)
		if !ok {
			return "", false
		}
		poner("src", limpia)
	}
	tieneBorderAttr, tieneCellpaddingAttr := false, false
	for _, k := range atributosPegado[etiqueta] {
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
	if etiqueta == "table" {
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

func srcDeImagenLectura(n *html.Node) (string, bool) {
	if src, ok := atributoDe(n, "src"); ok {
		if limpia, ok2 := imagenSeguraLectura(src); ok2 {
			return limpia, true
		}
	}
	if srcset, ok := atributoDe(n, "srcset"); ok {
		for _, candidata := range urlsDeSrcset(srcset) {
			if limpia, ok2 := imagenSeguraLectura(candidata); ok2 {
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
	"image/x-icon": true, "image/vnd.microsoft.icon": true,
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
