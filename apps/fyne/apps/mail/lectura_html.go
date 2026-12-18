// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/base64"
	"maps"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// SanearHTMLLectura prepara el HTML de un correo RECIBIDO para pintarlo con `notes.Leer`:
//
//  1. Extrae las reglas CSS de los bloques `<style>` (en `<head>` y `<body>`) y las
//     incrusta en el `style` de cada elemento que encaja (`etiqueta`, `.clase`, `#id`,
//     `etiqueta.clase`, descendientes simples), respetando el orden y `!important`.
//  2. Traduce atributos y etiquetas clásicas de correo (`bgcolor`, `align`, `<center>`,
//     `<font>`, color sólido en `background:`, `<body>` con fondo/tinta) a propiedades CSS
//     que `notes.Leer` sí sabe pintar.
//  3. Descarta bloques ocultos (`display: none`, `mso-hide: all`, típicamente preheaders
//     duplicados) y todo contenido activo (`<script>`, `on*`, `javascript:`, `url(` en CSS).
//  4. Conserva imágenes `https:`, `cid:` (sin distinguir mayúsculas), `data:image/*`
//     rasterizadas (sin SVG) y promueve `http://` a `https://` para cargarlas tras el
//     permiso de «Mostrar imágenes».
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
	estiloCuerpo := estiloCalculadoLectura(cuerpo, nil, reglas)
	envolverCuerpo := estiloCuerpo != ""
	if envolverCuerpo {
		b.WriteString(`<div style="` + html.EscapeString(estiloCuerpo) + `">`)
	}
	sanearLecturaEn(&b, cuerpo, []*html.Node{cuerpo}, reglas, 0, false)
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
	tag   string
	id    string
	clase string
}

var (
	reComentariosCSS = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reHexSinAlmoh    = regexp.MustCompile(`^[0-9a-fA-F]{3}$|^[0-9a-fA-F]{6}$`)
	tamanosFontHTML  = map[string]string{
		"1": "10px", "2": "13px", "3": "16px", "4": "18px",
		"5": "24px", "6": "32px", "7": "48px",
	}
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
	encabezado := strings.ToLower(strings.TrimSpace(css[i:j]))
	cierre := buscarCierreBloque(css, j+1)
	// Solo expande `@media screen` / `@media all`; descarta `@media (max-width:...)`,
	// `@media print`, `@media (prefers-color-scheme:dark)`, `@font-face` y `@keyframes`.
	if (encabezado == "@media screen" || encabezado == "@media all") && len(*out) < 2000 {
		*out = append(*out, analizarCSS(css[j+1:cierre], ordenBase+len(*out))...)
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
		if val != "" {
			out = append(out, declCSS{prop: prop, val: val, importante: imp})
		}
	}
	return out
}

func analizarSelector(sel string) ([]selectorSimple, int, bool) {
	sel = strings.TrimSpace(sel)
	if sel == "" || strings.ContainsAny(sel, ":[>+~*") {
		return nil, 0, false
	}
	campos := strings.Fields(sel)
	if len(campos) == 0 || len(campos) > 4 {
		return nil, 0, false
	}
	partes := make([]selectorSimple, 0, len(campos))
	spec := 0
	for _, tok := range campos {
		s, sp, ok := analizarSelectorSimple(tok)
		if !ok {
			return nil, 0, false
		}
		partes = append(partes, s)
		spec += sp
	}
	return partes, spec, true
}

func analizarSelectorSimple(tok string) (selectorSimple, int, bool) {
	var s selectorSimple
	var spec int
	switch {
	case strings.HasPrefix(tok, "#"):
		s.id, spec = strings.ToLower(tok[1:]), 100
	case strings.HasPrefix(tok, "."):
		s.clase, spec = strings.ToLower(tok[1:]), 10
	case strings.Contains(tok, "#"):
		tag, id, _ := strings.Cut(tok, "#")
		s.tag, s.id, spec = strings.ToLower(tag), strings.ToLower(id), 101
	case strings.Contains(tok, "."):
		tag, cl, _ := strings.Cut(tok, ".")
		s.tag, s.clase, spec = strings.ToLower(tag), strings.ToLower(cl), 11
	default:
		s.tag, spec = strings.ToLower(tok), 1
	}
	if s.tag == "" && s.id == "" && s.clase == "" {
		return s, 0, false
	}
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
	if s.clase != "" {
		cl, _ := atributoDe(n, "class")
		encontrada := false
		for tok := range strings.FieldsSeq(cl) {
			if strings.EqualFold(tok, s.clase) {
				encontrada = true
				break
			}
		}
		if !encontrada {
			return false
		}
	}
	return true
}

func coincideRegla(n *html.Node, ancestros []*html.Node, r reglaCSS) bool {
	k := len(r.partes) - 1
	if !coincideSimple(n, r.partes[k]) {
		return false
	}
	k--
	for i := len(ancestros) - 1; i >= 0 && k >= 0; i-- {
		if coincideSimple(ancestros[i], r.partes[k]) {
			k--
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
	if strings.Contains(v, "url(") || strings.Contains(v, "expression") || strings.Contains(v, "javascript:") ||
		strings.Contains(v, "/*") || strings.Contains(v, `\`) {
		return "", ""
	}
	if prop == "background" {
		if col := extraerColorDeFondo(valor); col != "" {
			return "background-color", col
		}
		return "", ""
	}
	if prop == "display" || prop == "mso-hide" {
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
	if _, ok := tokens.ParseColor(valor); ok {
		return strings.TrimSpace(valor)
	}
	for tok := range strings.FieldsSeq(valor) {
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

func esOcultoLectura(m map[string]valorCSS) bool {
	if d, ok := m["display"]; ok && d.val == "none" {
		return true
	}
	if h, ok := m["mso-hide"]; ok && h.val == "all" {
		return true
	}
	return false
}

func serializarEstilosLectura(m map[string]valorCSS) string {
	if len(m) == 0 {
		return ""
	}
	claves := make([]string, 0, len(m))
	for k := range maps.Keys(m) {
		if k == "display" || k == "mso-hide" {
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

func estiloCalculadoLectura(n *html.Node, ancestros []*html.Node, reglas []reglaCSS) string {
	return serializarEstilosLectura(mapaEstilosLectura(n, ancestros, reglas))
}

func sanearLecturaEn(b *strings.Builder, n *html.Node, ancestros []*html.Node, reglas []reglaCSS, prof int, pre bool) {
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
		destino := etiqueta
		switch etiqueta {
		case "center":
			destino = "div"
		case "font":
			destino = "span"
		}
		if !etiquetasPegado[destino] {
			sanearLecturaEn(b, h, append(ancestros, h), reglas, prof+1, pre)
			continue
		}
		estilo := serializarEstilosLectura(m)
		atrs, ok := atributosLectura(destino, h, estilo)
		if !ok {
			continue
		}
		b.WriteString("<" + destino + atrs + ">")
		if vacias[destino] {
			continue
		}
		sanearLecturaEn(b, h, append(ancestros, h), reglas, prof+1, pre || destino == "pre")
		b.WriteString("</" + destino + ">")
	}
}

func atributosLectura(etiqueta string, n *html.Node, estilo string) (string, bool) {
	var b strings.Builder
	poner := func(k, v string) { b.WriteString(" " + k + `="` + html.EscapeString(v) + `"`) }
	switch etiqueta {
	case "a":
		if href, ok := atributoDe(n, "href"); ok && urlSegura(href) {
			poner("href", href)
			poner("rel", "noopener noreferrer")
		}
	case "img":
		src, _ := atributoDe(n, "src")
		limpia, ok := imagenSeguraLectura(src)
		if !ok {
			return "", false
		}
		poner("src", limpia)
	}
	for _, k := range atributosPegado[etiqueta] {
		if v, ok := atributoDe(n, k); ok && !strings.Contains(strings.ToLower(v), "javascript:") {
			poner(k, v)
		}
	}
	if estilo != "" {
		poner("style", estilo)
	}
	return b.String(), true
}

// imagenSeguraLectura admite `https:`, `cid:`, `data:image/*` rasterizada (sin SVG) y
// promueve `http://` a `https://` para cargarlas con seguridad tras «Mostrar imágenes».
func imagenSeguraLectura(u string) (string, bool) {
	s := strings.TrimSpace(u)
	v := strings.ToLower(s)
	switch {
	case strings.HasPrefix(v, "https://"):
		return s, true
	case strings.HasPrefix(v, "http://"):
		return "https://" + s[len("http://"):], true
	case strings.HasPrefix(v, "cid:"):
		return s, true
	case strings.HasPrefix(v, "data:"):
		if _, ok := imagenDeDatosLectura(s); ok {
			return s, true
		}
	}
	return "", false
}

// tiposEnLineaLectura amplía `tiposEnLinea` con alias comunes de correo (image/jpg, bmp).
var tiposEnLineaLectura = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/jpg": true,
	"image/pjpeg": true, "image/gif": true, "image/webp": true, "image/bmp": true,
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
