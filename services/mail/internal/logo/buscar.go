// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package logo

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	// Formatos que se aceptan, registrados para image.Decode.
	_ "image/gif"
	_ "image/jpeg"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
)

const (
	// presupuesto es el tiempo TOTAL de una búsqueda: una web lenta no retiene la
	// petición del cliente.
	presupuesto = 8 * time.Second
	// topePortada: los `<link>` van en el `<head>`, al principio.
	topePortada = 512 << 10
	// topeManifest: un `site.webmanifest` o `manifest.json` típico pesa pocos KiB.
	topeManifest = 64 << 10
	// topeIcono: acepta iconos corporativos nítidos (p. ej. PNG 512–1024 px) sin abrir
	// descargas arbitrarias.
	topeIcono = 1 << 20
	// LadoMinimo: un icono menor, ampliado a la fila, se ve borroso; mejor iniciales.
	LadoMinimo = 32
	// LadoMaximo es a lo que se reduce lo que llega: el avatar más grande que lo
	// pinta es el `lg` del lector (48), y 128 aguanta pantallas de densidad 2,5.
	LadoMaximo = 128
	// ladoEntradaMax acota la resolución de entrada antes de decodificar (anti-bomba).
	ladoEntradaMax = 2048
	// maxDeclarados es cuántos iconos de la portada o del manifiesto se prueban como mucho.
	maxDeclarados = 6
	maxSaltos     = 3
)

// ErrSinLogo: el dominio no tiene un icono aprovechable.
var ErrSinLogo = errors.New("logo: sin icono aprovechable")

// Respuesta es lo que trae una descarga: los bytes, su tipo y la URL FINAL tras las
// redirecciones, contra la que se resuelven las rutas relativas de una portada.
type Respuesta struct {
	Cuerpo []byte
	Tipo   string
	URL    string
}

// Traer descarga una URL con un tope de bytes. La de serie sale por ssrfhttp; los
// tests ponen la suya.
type Traer func(ctx context.Context, url string, tope int64) (Respuesta, error)

var clienteSeguro = &http.Client{
	Timeout:   presupuesto,
	Transport: ssrfhttp.Transport(), // barrera 2: valida en el connect
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxSaltos {
			return errors.New("logo: demasiadas redirecciones")
		}
		if req.URL.Scheme != "https" {
			return errors.New("logo: redirección sin https")
		}
		return ssrfhttp.ValidateURL(req.Context(), req.URL.String()) // barrera 1 en cada salto
	},
}

// TraerSeguro es la Traer de producción: solo https, barrera SSRF en la URL inicial,
// en cada salto y en el connect, sin cookies ni referer, y cuerpo capado.
func TraerSeguro(ctx context.Context, raw string, tope int64) (Respuesta, error) {
	if !strings.HasPrefix(raw, "https://") {
		return Respuesta{}, errors.New("logo: solo https")
	}
	if err := ssrfhttp.ValidateURL(ctx, raw); err != nil {
		return Respuesta{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return Respuesta{}, err
	}
	req.Header.Set("User-Agent", "Sytue-Mail-Logo/1")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/manifest+json,application/json;q=0.7,image/png,image/webp,image/x-icon,image/*;q=0.8,*/*;q=0.1")
	resp, err := clienteSeguro.Do(req)
	if err != nil {
		return Respuesta{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return Respuesta{}, fmt.Errorf("logo: estado %d", resp.StatusCode)
	}
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, tope+1))
	if err != nil {
		return Respuesta{}, err
	}
	if int64(len(cuerpo)) > tope {
		return Respuesta{}, errors.New("logo: demasiado grande")
	}
	tipo, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";")
	return Respuesta{Cuerpo: cuerpo, Tipo: strings.ToLower(strings.TrimSpace(tipo)), URL: resp.Request.URL.String()}, nil
}

var (
	reLink     = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	reMeta     = regexp.MustCompile(`(?i)<meta\b[^>]*>`)
	reAtributo = map[string]*regexp.Regexp{}
)

func init() {
	for _, n := range []string{"rel", "href", "sizes", "type", "name", "content"} {
		reAtributo[n] = regexp.MustCompile(`(?i)\s` + n + `\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	}
}

func atributo(etiqueta, nombre string) string {
	m := reAtributo[nombre].FindStringSubmatch(etiqueta)
	if m == nil {
		return ""
	}
	return m[1] + m[2] + m[3]
}

func rangoIcono(l int) int {
	if l >= 64 {
		return l
	}
	return 100_000 - l
}

// Declarados son los iconos que declara una portada (`<link rel="icon|apple-touch-icon|fluid-icon">`
// y `<meta name="msapplication-TileImage">`), resueltos contra `base` y de mejor a peor:
// primero el más pequeño de los que llegan a 64 px, después los menores de mayor a menor.
// Fuera SVG, `mask-icon` (monocromo) y `data:`.
func Declarados(portada, base string) []string {
	b, err := url.Parse(base)
	if err != nil {
		return nil
	}
	lados := map[string]int{}
	var orden []string
	anadir := func(k string, lado int) {
		if _, visto := lados[k]; !visto {
			orden = append(orden, k)
		}
		lados[k] = max(lados[k], lado)
	}
	for _, et := range reLink.FindAllString(portada, -1) {
		if k, lado, ok := icono(et, b); ok {
			anadir(k, lado)
		}
	}
	for _, et := range reMeta.FindAllString(portada, -1) {
		if k, lado, ok := iconoMeta(et, b); ok {
			anadir(k, lado)
		}
	}
	sort.SliceStable(orden, func(i, j int) bool { return rangoIcono(lados[orden[i]]) < rangoIcono(lados[orden[j]]) })
	return orden
}

// icono lee un `<link>`: su URL absoluta y el lado que declara, u ok falso si no es un
// icono raster en https.
func icono(et string, b *url.URL) (string, int, bool) {
	esTouch, esIcono := false, false
	for r := range strings.FieldsSeq(strings.ToLower(atributo(et, "rel"))) {
		esTouch = esTouch || strings.HasPrefix(r, "apple-touch-icon") || r == "fluid-icon"
		esIcono = esIcono || r == "icon"
	}
	href := strings.TrimSpace(html.UnescapeString(atributo(et, "href")))
	if (!esTouch && !esIcono) || href == "" || strings.HasPrefix(href, "data:") ||
		strings.Contains(strings.ToLower(atributo(et, "type")), "svg") || esSVG(href) {
		return "", 0, false
	}
	u, err := b.Parse(href)
	if err != nil || u.Scheme != "https" {
		return "", 0, false
	}
	// Sin `sizes`: el apple-touch-icon / fluid-icon es de 180 por definición; un favicon, de 16.
	lado := 16
	if esTouch {
		lado = 180
	}
	if mayor := mayorLado(atributo(et, "sizes")); mayor > 0 {
		lado = mayor
	}
	return u.String(), lado, true
}

// iconoMeta lee `<meta name="msapplication-TileImage" content="...">`, muy frecuente en
// banca y webs corporativas cuando el favicon es pequeño o SVG.
func iconoMeta(et string, b *url.URL) (string, int, bool) {
	if !strings.EqualFold(strings.TrimSpace(atributo(et, "name")), "msapplication-tileimage") {
		return "", 0, false
	}
	href := strings.TrimSpace(html.UnescapeString(atributo(et, "content")))
	if href == "" || strings.HasPrefix(href, "data:") || esSVG(href) {
		return "", 0, false
	}
	u, err := b.Parse(href)
	if err != nil || u.Scheme != "https" {
		return "", 0, false
	}
	return u.String(), 144, true
}

func mayorLado(sizes string) int {
	mayor := 0
	for s := range strings.FieldsSeq(strings.ToLower(sizes)) {
		w, _, _ := strings.Cut(s, "x")
		if n, err := strconv.Atoi(w); err == nil && n > mayor {
			mayor = n
		}
	}
	return mayor
}

// ManifestURL extrae la URL absoluta en https de `<link rel="manifest" href="...">`.
func ManifestURL(portada, base string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	for _, et := range reLink.FindAllString(portada, -1) {
		esManifest := false
		for r := range strings.FieldsSeq(strings.ToLower(atributo(et, "rel"))) {
			if r == "manifest" {
				esManifest = true
				break
			}
		}
		if !esManifest {
			continue
		}
		href := strings.TrimSpace(html.UnescapeString(atributo(et, "href")))
		if href == "" || strings.HasPrefix(href, "data:") {
			continue
		}
		u, err := b.Parse(href)
		if err == nil && u.Scheme == "https" {
			return u.String()
		}
	}
	return ""
}

// IconosDeManifest lee los iconos raster en https declarados en un Web App Manifest
// (`site.webmanifest` / `manifest.json`), ordenados por calidad como `Declarados`.
func IconosDeManifest(datos []byte, base string) []string {
	b, err := url.Parse(base)
	if err != nil {
		return nil
	}
	var m struct {
		Icons []struct {
			Src     string `json:"src"`
			Sizes   string `json:"sizes"`
			Type    string `json:"type"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(datos, &m); err != nil {
		return nil
	}
	lados := map[string]int{}
	var orden []string
	for _, ic := range m.Icons {
		href := strings.TrimSpace(ic.Src)
		if href == "" || strings.HasPrefix(href, "data:") ||
			strings.Contains(strings.ToLower(ic.Type), "svg") || esSVG(href) {
			continue
		}
		// Un icono solo monocromo (`purpose: "monochrome"`) es una silueta plana.
		if strings.EqualFold(strings.TrimSpace(ic.Purpose), "monochrome") {
			continue
		}
		u, err := b.Parse(href)
		if err != nil || u.Scheme != "https" {
			continue
		}
		lado := mayorLado(ic.Sizes)
		if lado == 0 {
			lado = 192
		}
		k := u.String()
		if _, visto := lados[k]; !visto {
			orden = append(orden, k)
		}
		lados[k] = max(lados[k], lado)
	}
	sort.SliceStable(orden, func(i, j int) bool { return rangoIcono(lados[orden[i]]) < rangoIcono(lados[orden[j]]) })
	return orden
}

func esSVG(href string) bool {
	h := strings.ToLower(href)
	if i := strings.IndexAny(h, "?#"); i >= 0 {
		h = h[:i]
	}
	return strings.HasSuffix(h, ".svg")
}

func esHTML(tipo string) bool {
	return tipo == "text/html" || tipo == "application/xhtml+xml"
}

// Buscar busca el logo de `dominio` (ya validado) y lo devuelve como PNG de
// LadoMaximo como mucho. ErrSinLogo si no hay uno aprovechable.
func Buscar(ctx context.Context, dominio string, traer Traer) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, presupuesto)
	defer cancel()
	raiz := "https://" + dominio + "/"
	var candidatos []string
	base := raiz
	manifestURL := ""

	leerPortada := func(u string) bool {
		p, err := traer(ctx, u, topePortada)
		if err != nil || !esHTML(p.Tipo) {
			return false
		}
		base = cmp.Or(p.URL, u)
		htmlStr := string(p.Cuerpo)
		d := Declarados(htmlStr, base)
		candidatos = append(candidatos, d[:min(len(d), maxDeclarados)]...)
		manifestURL = ManifestURL(htmlStr, base)
		return true
	}

	portadaOK := leerPortada(raiz)
	if !portadaOK && !strings.HasPrefix(dominio, "www.") && ctx.Err() == nil {
		portadaOK = leerPortada("https://www." + dominio + "/")
	}
	candidatos = anadirIconosManifest(ctx, manifestURL, traer, candidatos)
	candidatos = anadirRutasEstandar(candidatos, dominio, base, portadaOK)

	for _, u := range candidatos {
		if ctx.Err() != nil {
			break
		}
		r, err := traer(ctx, u, topeIcono)
		if err != nil {
			continue
		}
		if p, err := Normalizar(r.Cuerpo); err == nil {
			return p, nil
		}
	}
	return nil, ErrSinLogo
}

func anadirIconosManifest(ctx context.Context, manifestURL string, traer Traer, candidatos []string) []string {
	// Si hay Web App Manifest, sus iconos raster (192/512 PNG) suelen ser los más nítidos
	// cuando la portada solo enlaza un favicon SVG o de 16 px.
	if manifestURL == "" || ctx.Err() != nil {
		return candidatos
	}
	mr, err := traer(ctx, manifestURL, topeManifest)
	if err != nil {
		return candidatos
	}
	mBase := cmp.Or(mr.URL, manifestURL)
	ms := IconosDeManifest(mr.Cuerpo, mBase)
	for _, u := range ms[:min(len(ms), maxDeclarados)] {
		if !contiene(candidatos, u) {
			candidatos = append(candidatos, u)
		}
	}
	return candidatos
}

func anadirRutasEstandar(candidatos []string, dominio, base string, portadaOK bool) []string {
	anadir := func(baseURL *url.URL, rutas ...string) {
		if baseURL == nil {
			return
		}
		for _, ruta := range rutas {
			u := baseURL.ResolveReference(&url.URL{Path: ruta}).String()
			if !contiene(candidatos, u) {
				candidatos = append(candidatos, u)
			}
		}
	}
	b, _ := url.Parse(base)
	anadir(b, "/apple-touch-icon.png", "/apple-touch-icon-precomposed.png", "/favicon.ico")
	// Si ni el dominio raíz ni `www.` dieron portada HTML (p. ej. WAF en `/`), probar las
	// rutas estándar de icono también en `www.` (suelen ir servidas como estáticos).
	if !portadaOK && !strings.HasPrefix(dominio, "www.") {
		wwwURL, _ := url.Parse("https://www." + dominio + "/")
		anadir(wwwURL, "/apple-touch-icon.png", "/favicon.ico")
	}
	return candidatos
}

func contiene(xs []string, x string) bool {
	return slices.Contains(xs, x)
}

// Normalizar decodifica un icono (PNG, JPEG, GIF, WebP o ICO), descarta los menores
// de LadoMinimo y lo devuelve como PNG de LadoMaximo como mucho.
//
// Reescribirlo no es solo por el tamaño: lo que sale hacia los clientes es siempre un
// PNG que hemos generado nosotros, nunca los bytes que mandó un tercero. Y el cliente
// nativo no sabe decodificar ICO ni WebP.
func Normalizar(datos []byte) ([]byte, error) {
	img, err := decodificar(datos)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	lado := max(b.Dx(), b.Dy())
	if lado < LadoMinimo {
		return nil, fmt.Errorf("logo: icono de %d px", lado)
	}
	if lado > LadoMaximo {
		escala := float64(LadoMaximo) / float64(lado)
		w := max(1, int(math.Round(float64(b.Dx())*escala)))
		h := max(1, int(math.Round(float64(b.Dy())*escala)))
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodificar(datos []byte) (image.Image, error) {
	if len(datos) >= 4 && datos[0] == 0 && datos[1] == 0 && datos[2] == 1 && datos[3] == 0 {
		return decodificarICO(datos)
	}
	// Los límites del formato van ANTES de decodificar: una cabecera que anuncia
	// 30 000 × 30 000 en 256 KiB es una bomba de memoria, no un logo.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	if cfg.Width > ladoEntradaMax || cfg.Height > ladoEntradaMax {
		return nil, errors.New("logo: imagen demasiado grande")
	}
	img, _, err := image.Decode(bytes.NewReader(datos))
	return img, err
}

// decodificarICO saca la imagen MAYOR de un .ico: las que van en PNG por dentro (lo
// normal desde Windows Vista) o en DIB de 32, 24, 8 o 4 bits (de abajo arriba).
func decodificarICO(d []byte) (image.Image, error) {
	if len(d) < 6 {
		return nil, errors.New("logo: ico corto")
	}
	n := int(binary.LittleEndian.Uint16(d[4:6]))
	var mejor image.Image
	mejorLado := 0
	for i := range n {
		e := 6 + i*16
		if e+16 > len(d) {
			break
		}
		tam := int(binary.LittleEndian.Uint32(d[e+8:]))
		off := int(binary.LittleEndian.Uint32(d[e+12:]))
		if off < 0 || tam <= 0 || off+tam > len(d) || off+tam < off {
			continue
		}
		var img image.Image
		if trozo := d[off : off+tam]; bytes.HasPrefix(trozo, []byte("\x89PNG")) {
			img, _ = decodificar(trozo) // con el mismo tope de dimensiones
		} else {
			img = dibICO(trozo)
		}
		if img == nil {
			continue
		}
		if l := max(img.Bounds().Dx(), img.Bounds().Dy()); l > mejorLado && l <= ladoEntradaMax {
			mejor, mejorLado = img, l
		}
	}
	if mejor == nil {
		return nil, errors.New("logo: ico sin imagen legible")
	}
	return mejor, nil
}

// dibICO lee un BITMAPINFOHEADER sin comprimir de 32, 24, 8 o 4 bits dentro de un .ico,
// aplicando la máscara AND de transparencia de 1 bit cuando corresponde. El alto del
// .ico es el doble (lleva debajo la máscara AND) y las filas van de abajo arriba.
type cabeceraDIB struct {
	w, h, bits, cab, clrUsed int
}

func dibCabecera(t []byte) (cabeceraDIB, bool) {
	if len(t) < 40 || binary.LittleEndian.Uint32(t) < 40 {
		return cabeceraDIB{}, false
	}
	// Sin signo: un alto negativo (DIB de arriba abajo) sale enorme y se rechaza.
	c := cabeceraDIB{
		w:       int(binary.LittleEndian.Uint32(t[4:])),
		h:       int(binary.LittleEndian.Uint32(t[8:])) / 2,
		bits:    int(binary.LittleEndian.Uint16(t[14:])),
		clrUsed: int(binary.LittleEndian.Uint32(t[32:])),
		cab:     int(binary.LittleEndian.Uint32(t)),
	}
	comp := binary.LittleEndian.Uint32(t[16:])
	if c.w <= 0 || c.h <= 0 || c.w > 256 || c.h > 256 {
		return cabeceraDIB{}, false
	}
	switch c.bits {
	case 32, 24, 8, 4:
	default:
		return cabeceraDIB{}, false
	}
	if comp != 0 && (comp != 3 || c.bits != 32) {
		return cabeceraDIB{}, false
	}
	return c, true
}

func dibICO(t []byte) image.Image {
	c, ok := dibCabecera(t)
	if !ok {
		return nil
	}
	w, h, bits := c.w, c.h, c.bits
	paleta, xorOff, ok := dibPaleta(t, c.cab, bits, c.clrUsed)
	if !ok {
		return nil
	}
	xorStride := ((w*bits + 31) / 32) * 4
	xorSize := xorStride * h
	if xorOff < 0 || xorOff+xorSize > len(t) {
		return nil
	}
	andOff := xorOff + xorSize
	andStride := ((w + 31) / 32) * 4
	conMascara := andOff+andStride*h <= len(t)
	transparente := func(x, y int) bool {
		if !conMascara {
			return false
		}
		fila := t[andOff+(h-1-y)*andStride:]
		return (fila[x/8] & (0x80 >> (x % 8))) != 0
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	xor := t[xorOff : xorOff+xorSize]
	switch bits {
	case 32:
		dibPintar32(img, xor, xorStride, w, h, transparente)
	case 24:
		dibPintar24(img, xor, xorStride, w, h, transparente)
	case 8:
		dibPintar8(img, xor, xorStride, w, h, paleta, transparente)
	case 4:
		dibPintar4(img, xor, xorStride, w, h, paleta, transparente)
	}
	return img
}

func dibPaleta(t []byte, cab, bits, clrUsed int) ([]color.NRGBA, int, bool) {
	if bits > 8 {
		return nil, cab, true
	}
	nCol := clrUsed
	if nCol == 0 {
		nCol = 1 << bits
	}
	if nCol <= 0 || nCol > 256 || cab+nCol*4 > len(t) {
		return nil, 0, false
	}
	paleta := make([]color.NRGBA, nCol)
	for i := range nCol {
		p := t[cab+i*4:]
		paleta[i] = color.NRGBA{R: p[2], G: p[1], B: p[0], A: 0xff}
	}
	return paleta, cab + nCol*4, true
}

func dibPintar32(img *image.NRGBA, xor []byte, stride, w, h int, transparente func(int, int) bool) {
	tieneAlfa := false
	for y := range h {
		fila := xor[(h-1-y)*stride:]
		for x := range w {
			p := fila[x*4:]
			if p[3] != 0 {
				tieneAlfa = true
			}
			img.SetNRGBA(x, y, color.NRGBA{R: p[2], G: p[1], B: p[0], A: p[3]})
		}
	}
	if tieneAlfa {
		return
	}
	for y := range h {
		for x := range w {
			c := img.NRGBAAt(x, y)
			if transparente(x, y) {
				c.A = 0
			} else {
				c.A = 0xff
			}
			img.SetNRGBA(x, y, c)
		}
	}
}

func dibPintar24(img *image.NRGBA, xor []byte, stride, w, h int, transparente func(int, int) bool) {
	for y := range h {
		fila := xor[(h-1-y)*stride:]
		for x := range w {
			p := fila[x*3:]
			a := uint8(0xff)
			if transparente(x, y) {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{R: p[2], G: p[1], B: p[0], A: a})
		}
	}
}

func dibPintar8(img *image.NRGBA, xor []byte, stride, w, h int, paleta []color.NRGBA, transparente func(int, int) bool) {
	for y := range h {
		fila := xor[(h-1-y)*stride:]
		for x := range w {
			idx := int(fila[x])
			if idx >= len(paleta) {
				continue
			}
			c := paleta[idx]
			if transparente(x, y) {
				c.A = 0
			}
			img.SetNRGBA(x, y, c)
		}
	}
}

func dibPintar4(img *image.NRGBA, xor []byte, stride, w, h int, paleta []color.NRGBA, transparente func(int, int) bool) {
	for y := range h {
		fila := xor[(h-1-y)*stride:]
		for x := range w {
			b := fila[x/2]
			idx := int(b & 0x0f)
			if x%2 == 0 {
				idx = int(b >> 4)
			}
			if idx >= len(paleta) {
				continue
			}
			c := paleta[idx]
			if transparente(x, y) {
				c.A = 0
			}
			img.SetNRGBA(x, y, c)
		}
	}
}
