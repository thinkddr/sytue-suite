// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package publicar

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
	"git.sytue.eu/sytue/one/services/pages/internal/ir"
	"git.sytue.eu/sytue/one/services/pages/internal/textos"
)

//go:embed textos/*.json
var textosTiendaFS embed.FS

var catalogoTienda = func() *textos.Catalogo {
	cat, err := textos.Cargar(textosTiendaFS, "textos")
	if err != nil {
		panic(fmt.Sprintf("publicar: cargar textos de tienda: %v", err))
	}
	return cat
}()

// TextosTienda devuelve el catálogo localizado de la tienda publicada (26 idiomas UE + ca/eu/gl).
func TextosTienda() *textos.Catalogo {
	return catalogoTienda
}

// OpcionesTienda controla si las páginas de tienda salen para live o para vista previa.
type OpcionesTienda struct {
	Kind string // "live" | "preview"
	Base string // "" en live, "/_vista/<token>" en preview
}

// EnriquecerConTienda añade a la salida publicada las fichas de producto, el carrito,
// el flujo de checkout, la página de estado de pedido, los enlaces de rejilla, el cajón
// del carrito, el CSS de tienda y la referencia al script embebido de islas.
//
// Si el sitio no tiene productos visibles (`datos.Store == nil || len(datos.Store.Products) == 0`),
// devuelve `ficheros` sin cambios.
func EnriquecerConTienda(
	ficheros []FicheroSalida,
	sitio ir.Sitio,
	datos domain.DatosRender,
	opts OpcionesTienda,
) ([]FicheroSalida, error) {
	if datos.Store == nil || len(datos.Store.Products) == 0 {
		return ficheros, nil
	}

	idiomas := idiomasDeSitio(sitio)
	slugsPorIdioma := calcularSlugsProductos(datos.Store.Products, idiomas)
	rejillas := buscarRejillas(sitio)
	vista := opts.Kind == "preview"

	salida := make([]FicheroSalida, len(ficheros))
	copy(salida, ficheros)

	salida, cssOld, cssNew := enriquecerCSSTienda(salida)
	existentes := make(map[string]bool, len(salida))

	ctxTienda := contextoTienda{
		sitio:    sitio,
		datos:    datos,
		idiomas:  idiomas,
		slugs:    slugsPorIdioma,
		rejillas: rejillas,
		cssHash:  cssNew,
		base:     opts.Base,
		vista:    vista,
	}

	for i := range salida {
		f := &salida[i]
		existentes[f.Ruta] = true
		if !strings.HasSuffix(f.Ruta, ".html") {
			continue
		}
		if cssOld != "" && cssOld != cssNew {
			f.Contenido = bytes.ReplaceAll(f.Contenido, []byte("/_astro/"+cssOld+".css"), []byte("/_astro/"+cssNew+".css"))
		}
		lang := idiomaDeRuta(f.Ruta, idiomas)
		if lang == "" {
			continue
		}
		enriquecido, err := enriquecerHTMLPagina(f.Contenido, lang, ctxTienda)
		if err != nil {
			return nil, fmt.Errorf("publicar: enriquecer %s: %w", f.Ruta, err)
		}
		f.Contenido = enriquecido
	}

	marcos := extraerMarcosPorIdioma(salida, idiomas)

	var rutasSitemap []string
	sinIndexar := vista || sitio.SEO.Noindex
	for _, lang := range idiomas {
		marco := marcos[lang]
		for i := range datos.Store.Products {
			prod := &datos.Store.Products[i]
			slug := slugsPorIdioma[lang][prod.ID]
			rutaProd := fmt.Sprintf("%s/p/%s/index.html", lang, slug)
			contenido := renderizarPaginaProducto(lang, prod, slug, marco, ctxTienda)
			salida = agregarOReemplazar(salida, existentes, rutaProd, contenido)
			if !sinIndexar {
				rutasSitemap = append(rutasSitemap, fmt.Sprintf("https://%s/%s/p/%s/", datos.Site.CanonicalHost, lang, slug))
			}
		}

		rutaCarrito := fmt.Sprintf("%s/cart/index.html", lang)
		salida = agregarOReemplazar(salida, existentes, rutaCarrito, renderizarPaginaCarrito(lang, marco, ctxTienda))

		rutaPedido := fmt.Sprintf("%s/order/index.html", lang)
		salida = agregarOReemplazar(salida, existentes, rutaPedido, renderizarPaginaPedido(lang, marco, ctxTienda))

		if datos.Store.Checkout {
			for _, tipo := range []string{"terms", "withdrawal"} {
				rutaLegal := fmt.Sprintf("%s/legal/%s/index.html", lang, tipo)
				if !existentes[rutaLegal] {
					salida = agregarOReemplazar(salida, existentes, rutaLegal, renderizarLegalTienda(lang, tipo, marco, ctxTienda))
				}
			}
		}
	}

	if len(rutasSitemap) > 0 {
		salida = actualizarSitemapTienda(salida, rutasSitemap, datos.Now)
	}

	return salida, nil
}

type contextoTienda struct {
	sitio    ir.Sitio
	datos    domain.DatosRender
	idiomas  []string
	slugs    map[string]map[string]string // lang -> productID -> slug
	rejillas map[string]ir.Nodo
	cssHash  string
	base     string
	vista    bool
}

func idiomasDeSitio(sitio ir.Sitio) []string {
	def := sitio.Languages.Default
	if def == "" {
		def = "es"
	}
	res := []string{def}
	for _, otro := range sitio.Languages.Others {
		if otro != "" && !slices.Contains(res, otro) {
			res = append(res, otro)
		}
	}
	return res
}

func idiomaDeRuta(ruta string, idiomas []string) string {
	seg, _, ok := strings.Cut(ruta, "/")
	if !ok {
		return ""
	}
	if slices.Contains(idiomas, seg) {
		return seg
	}
	return ""
}

func enriquecerCSSTienda(ficheros []FicheroSalida) (out []FicheroSalida, oldHash, newHash string) {
	cssIdx := -1
	for i := range ficheros {
		if strings.HasPrefix(ficheros[i].Ruta, "_astro/") && strings.HasSuffix(ficheros[i].Ruta, ".css") {
			cssIdx = i
			oldHash = strings.TrimSuffix(strings.TrimPrefix(ficheros[i].Ruta, "_astro/"), ".css")
			break
		}
	}

	var combinado []byte
	if cssIdx >= 0 {
		combinado = make([]byte, 0, len(ficheros[cssIdx].Contenido)+len(cssTienda))
		combinado = append(combinado, ficheros[cssIdx].Contenido...)
		combinado = append(combinado, cssTienda...)
	} else {
		combinado = []byte(cssTienda)
	}

	sum := sha256.Sum256(combinado)
	newHash = hex.EncodeToString(sum[:8])
	nuevaRuta := "_astro/" + newHash + ".css"
	if cssIdx >= 0 {
		ficheros[cssIdx].Ruta = nuevaRuta
		ficheros[cssIdx].Contenido = combinado
	} else {
		ficheros = append([]FicheroSalida{{Ruta: nuevaRuta, Contenido: combinado}}, ficheros...)
	}
	return ficheros, oldHash, newHash
}

func agregarOReemplazar(ficheros []FicheroSalida, existentes map[string]bool, ruta string, contenido []byte) []FicheroSalida {
	if existentes[ruta] {
		for i := range ficheros {
			if ficheros[i].Ruta == ruta {
				ficheros[i].Contenido = contenido
				return ficheros
			}
		}
	}
	existentes[ruta] = true
	return append(ficheros, FicheroSalida{Ruta: ruta, Contenido: contenido})
}

func buscarRejillas(sitio ir.Sitio) map[string]ir.Nodo {
	rejillas := make(map[string]ir.Nodo)
	var caminar func([]ir.Nodo)
	caminar = func(nodos []ir.Nodo) {
		for i := range nodos {
			n := nodos[i]
			if n.Type == "product_grid" && n.ID != "" {
				rejillas[n.ID] = n
			}
			if len(n.Children) > 0 {
				caminar(n.Children)
			}
		}
	}
	if sitio.Header != nil {
		caminar(sitio.Header.Children)
	}
	if sitio.Footer != nil {
		caminar(sitio.Footer.Children)
	}
	for i := range sitio.Pages {
		caminar(sitio.Pages[i].Sections)
	}
	for i := range sitio.Components {
		caminar([]ir.Nodo{sitio.Components[i].Root})
	}
	return rejillas
}

func productosDeRejilla(n ir.Nodo, productos []domain.ProductoRender) []domain.ProductoRender {
	var elegidos []domain.ProductoRender
	switch {
	case n.Source != nil && len(n.Source.Products) > 0:
		porID := make(map[string]domain.ProductoRender, len(productos))
		for i := range productos {
			porID[productos[i].ID] = productos[i]
		}
		for _, id := range n.Source.Products {
			if p, ok := porID[id]; ok {
				elegidos = append(elegidos, p)
			}
		}
	case n.Source != nil && n.Source.Category != nil && *n.Source.Category != "":
		cat := *n.Source.Category
		for i := range productos {
			if productos[i].Category == cat {
				elegidos = append(elegidos, productos[i])
			}
		}
	default:
		elegidos = append(elegidos, productos...)
	}
	limit := n.Limit
	if limit < 0 {
		limit = 0
	}
	if limit > 0 && len(elegidos) > limit {
		elegidos = elegidos[:limit]
	}
	return elegidos
}

func calcularSlugsProductos(productos []domain.ProductoRender, idiomas []string) map[string]map[string]string {
	porIdioma := make(map[string]map[string]string, len(idiomas))
	for _, lang := range idiomas {
		mapa := make(map[string]string, len(productos))
		usados := make(map[string]int, len(productos))
		for i := range productos {
			p := &productos[i]
			raw := textoMapa(p.Slug, lang)
			if raw == "" {
				raw = textoMapa(p.Name, lang)
			}
			base := normalizarSlugProducto(raw, p.ID)
			slug := base
			if n := usados[base]; n > 0 {
				slug = fmt.Sprintf("%s-%d", base, n+1)
			}
			usados[base]++
			mapa[p.ID] = slug
		}
		porIdioma[lang] = mapa
	}
	return porIdioma
}

func normalizarSlugProducto(raw, fallbackID string) string {
	var b strings.Builder
	prevGuion := true
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		r = quitarAcento(r)
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevGuion = false
		case !prevGuion:
			b.WriteByte('-')
			prevGuion = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > 80 {
		slug = strings.TrimRight(slug[:80], "-")
	}
	if slug != "" {
		return slug
	}
	limpio := normalizarHexSlug(fallbackID)
	if limpio != "" {
		return "p-" + limpio
	}
	return "producto"
}

func normalizarHexSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			if b.Len() >= 12 {
				break
			}
		}
	}
	return b.String()
}

func quitarAcento(r rune) rune {
	if r < 128 {
		return r
	}
	switch unicode.ToLower(r) {
	case 'á', 'à', 'ä', 'â', 'ã', 'å', 'ā', 'ă', 'ą':
		return 'a'
	case 'é', 'è', 'ë', 'ê', 'ē', 'ĕ', 'ę', 'ě':
		return 'e'
	case 'í', 'ì', 'ï', 'î', 'ĩ', 'ī', 'į':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ', 'ø', 'ō', 'ő':
		return 'o'
	case 'ú', 'ù', 'ü', 'û', 'ũ', 'ū', 'ů', 'ű', 'ų':
		return 'u'
	case 'ñ', 'ń', 'ň':
		return 'n'
	case 'ç', 'ć', 'č':
		return 'c'
	case 'ý', 'ÿ':
		return 'y'
	case 'ž', 'ź', 'ż':
		return 'z'
	case 'š', 'ś', 'ş':
		return 's'
	case 'ł':
		return 'l'
	case 'đ':
		return 'd'
	case 'ř':
		return 'r'
	case 'ť':
		return 't'
	default:
		return r
	}
}

func textoMapa(m map[string]string, lang string) string {
	if v := strings.TrimSpace(m[lang]); v != "" {
		return v
	}
	if v := strings.TrimSpace(m["es"]); v != "" {
		return v
	}
	if v := strings.TrimSpace(m["en"]); v != "" {
		return v
	}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if v := strings.TrimSpace(m[k]); v != "" {
			return v
		}
	}
	return ""
}

type estadoEnriquecimientoHTML struct {
	head         *html.Node
	body         *html.Node
	tieneCartBtn bool
	tieneIsla    bool
	scriptSrc    string
}

func enriquecerHTMLPagina(contenido []byte, lang string, ctx contextoTienda) ([]byte, error) {
	doc, err := html.Parse(bytes.NewReader(contenido))
	if err != nil {
		return nil, err
	}

	est := estadoEnriquecimientoHTML{scriptSrc: RutaIslaTienda(ctx.base)}
	recorrerNodoTienda(doc, lang, ctx, &est)

	if est.head != nil && !est.tieneIsla {
		est.head.AppendChild(&html.Node{
			Type: html.ElementNode,
			Data: "script",
			Attr: []html.Attribute{
				{Key: "type", Val: "module"},
				{Key: "src", Val: est.scriptSrc},
			},
		})
	}

	if est.body != nil {
		if !est.tieneCartBtn && ctx.datos.Store.Checkout {
			agregarFragmentoHTML(est.body, renderizarBotonCarritoFlotante(lang, ctx))
		}
		agregarFragmentoHTML(est.body, renderizarCajonCarrito(lang, ctx))
	}

	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func recorrerNodoTienda(n *html.Node, lang string, ctx contextoTienda, est *estadoEnriquecimientoHTML) {
	if n.Type == html.ElementNode {
		procesarElementoTienda(n, lang, ctx, est)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		recorrerNodoTienda(c, lang, ctx, est)
	}
}

func procesarElementoTienda(n *html.Node, lang string, ctx contextoTienda, est *estadoEnriquecimientoHTML) {
	switch n.Data {
	case "head":
		est.head = n
	case "body":
		est.body = n
	case "script":
		if attrVal(n, "src") == est.scriptSrc {
			est.tieneIsla = true
		}
	case "a":
		if tieneClase(n, "sp-cart_button") {
			est.tieneCartBtn = true
			actualizarBotonCarrito(n, lang, ctx)
		}
		reescribirEnlaceProductoPorID(n, lang, ctx)
	case "section":
		if tieneClase(n, "sp-product_grid") {
			enriquecerRejillaProductos(n, lang, ctx)
		}
	}
}

func agregarFragmentoHTML(padre *html.Node, fragmento string) {
	for _, nodo := range parseFragmento(fragmento, padre) {
		padre.AppendChild(nodo)
	}
}

func actualizarBotonCarrito(a *html.Node, lang string, ctx contextoTienda) {
	setAttr(a, "href", fmt.Sprintf("%s/%s/cart/", ctx.base, lang))
	setAttr(a, "data-sp-cart-toggle", "1")
	badge := &html.Node{
		Type: html.ElementNode,
		Data: "span",
		Attr: []html.Attribute{
			{Key: "class", Val: "sp-cart-badge"},
			{Key: "data-sp-cart-count", Val: "1"},
			{Key: "hidden", Val: ""},
		},
	}
	badge.AppendChild(&html.Node{Type: html.TextNode, Data: "0"})
	a.AppendChild(badge)
}

func reescribirEnlaceProductoPorID(a *html.Node, lang string, ctx contextoTienda) {
	href := attrVal(a, "href")
	prefijo := fmt.Sprintf("%s/%s/p/", ctx.base, lang)
	if !strings.HasPrefix(href, prefijo) {
		return
	}
	resto := strings.TrimSuffix(strings.TrimPrefix(href, prefijo), "/")
	if slug, ok := ctx.slugs[lang][resto]; ok && slug != resto {
		setAttr(a, "href", prefijo+slug+"/")
	}
}

func enriquecerRejillaProductos(sec *html.Node, lang string, ctx contextoTienda) {
	nodeID := attrVal(sec, "data-node")
	nodo, ok := ctx.rejillas[nodeID]
	var productos []domain.ProductoRender
	showAdd := true
	if ok {
		productos = productosDeRejilla(nodo, ctx.datos.Store.Products)
		showAdd = nodo.ShowAddToCart
	} else {
		productos = ctx.datos.Store.Products
	}

	idx := 0
	for c := sec.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "article" || !tieneClase(c, "sp-producto") {
			continue
		}
		if idx >= len(productos) {
			break
		}
		enriquecerTarjetaProducto(c, &productos[idx], lang, showAdd, ctx)
		idx++
	}
}

func enriquecerTarjetaProducto(card *html.Node, p *domain.ProductoRender, lang string, showAdd bool, ctx contextoTienda) {
	slug := ctx.slugs[lang][p.ID]
	if slug == "" {
		return
	}
	urlProd := fmt.Sprintf("%s/%s/p/%s/", ctx.base, lang, slug)

	// Enlazar la imagen y el título de la tarjeta a la ficha del producto.
	for c := card.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || (c.Data != "img" && c.Data != "h3") {
			continue
		}
		enlace := &html.Node{
			Type: html.ElementNode,
			Data: "a",
			Attr: []html.Attribute{
				{Key: "class", Val: "sp-producto-enlace"},
				{Key: "href", Val: urlProd},
			},
		}
		card.InsertBefore(enlace, c)
		card.RemoveChild(c)
		enlace.AppendChild(c)
		c = enlace
	}

	acciones := &html.Node{
		Type: html.ElementNode,
		Data: "div",
		Attr: []html.Attribute{{Key: "class", Val: "sp-producto-acciones"}},
	}

	varDisponibles := variantesDisponibles(p.Variants)
	if showAdd && ctx.datos.Store.Checkout && !ctx.vista && len(varDisponibles) == 1 && len(p.Options) == 0 {
		v := varDisponibles[0]
		imgURL := primeraImagenProducto(p, ctx)
		maxOrder := p.MaxPerOrder
		if maxOrder < 1 {
			maxOrder = 10
		}
		btn := &html.Node{
			Type: html.ElementNode,
			Data: "button",
			Attr: []html.Attribute{
				{Key: "type", Val: "button"},
				{Key: "class", Val: "sp-button sp-button-primary t-button sp-quick-add"},
				{Key: "data-sp-quick-add", Val: "1"},
				{Key: "data-sku", Val: v.SKU},
				{Key: "data-product-id", Val: p.ID},
				{Key: "data-slug", Val: slug},
				{Key: "data-name", Val: textoMapa(p.Name, lang)},
				{Key: "data-price", Val: strconv.FormatInt(v.PriceCents, 10)},
				{Key: "data-vat", Val: strconv.FormatFloat(p.VATRate, 'f', -1, 64)},
				{Key: "data-max", Val: strconv.Itoa(maxOrder)},
				{Key: "data-image", Val: imgURL},
			},
		}
		btn.AppendChild(&html.Node{Type: html.TextNode, Data: catalogoTienda.Texto(lang, "add_to_cart", nil)})
		acciones.AppendChild(btn)
	}

	claveEnlace := "view_product"
	if showAdd && ctx.datos.Store.Checkout && len(varDisponibles) > 0 && len(p.Options) > 0 {
		claveEnlace = "choose_options"
	}
	link := &html.Node{
		Type: html.ElementNode,
		Data: "a",
		Attr: []html.Attribute{
			{Key: "class", Val: "sp-button sp-button-secondary t-button"},
			{Key: "href", Val: urlProd},
		},
	}
	link.AppendChild(&html.Node{Type: html.TextNode, Data: catalogoTienda.Texto(lang, claveEnlace, nil)})
	acciones.AppendChild(link)
	card.AppendChild(acciones)
}

func variantesDisponibles(vs []domain.VarianteProducto) []domain.VarianteProducto {
	var out []domain.VarianteProducto
	for i := range vs {
		if vs[i].Available {
			out = append(out, vs[i])
		}
	}
	return out
}

func primeraImagenProducto(p *domain.ProductoRender, ctx contextoTienda) string {
	for _, imgID := range p.Images {
		if im, ok := ctx.datos.Images["a:"+imgID]; ok && im.File != "" {
			return ctx.base + "/_astro/" + im.File
		}
	}
	return ""
}

func actualizarSitemapTienda(ficheros []FicheroSalida, urlsNuevas []string, now string) []FicheroSalida {
	fecha := now
	if len(fecha) >= 10 {
		fecha = fecha[:10]
	}
	for i := range ficheros {
		if ficheros[i].Ruta != "sitemap.xml" {
			continue
		}
		actual := string(ficheros[i].Contenido)
		const cierre = "</urlset>"
		pos := strings.LastIndex(actual, cierre)
		if pos == -1 {
			return ficheros
		}
		var b strings.Builder
		b.WriteString(actual[:pos])
		for _, u := range urlsNuevas {
			if strings.Contains(actual, "<loc>"+u+"</loc>") {
				continue
			}
			b.WriteString("<url><loc>")
			b.WriteString(html.EscapeString(u))
			b.WriteString("</loc>")
			if fecha != "" {
				b.WriteString("<lastmod>")
				b.WriteString(html.EscapeString(fecha))
				b.WriteString("</lastmod>")
			}
			b.WriteString("</url>")
		}
		b.WriteString(cierre)
		ficheros[i].Contenido = []byte(b.String())
		return ficheros
	}
	return ficheros
}

func attrVal(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func setAttr(n *html.Node, key, val string) {
	for i := range n.Attr {
		if n.Attr[i].Key == key {
			n.Attr[i].Val = val
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: val})
}

func tieneClase(n *html.Node, clase string) bool {
	return slices.Contains(strings.Fields(attrVal(n, "class")), clase)
}

func parseFragmento(fragmento string, contexto *html.Node) []*html.Node {
	nodos, err := html.ParseFragment(strings.NewReader(fragmento), contexto)
	if err != nil {
		return nil
	}
	return nodos
}

func jsonSeguroHTML(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	s := string(b)
	s = strings.ReplaceAll(s, "<", `\u003c`)
	s = strings.ReplaceAll(s, ">", `\u003e`)
	s = strings.ReplaceAll(s, "&", `\u0026`)
	s = strings.ReplaceAll(s, "\u2028", `\u2028`)
	s = strings.ReplaceAll(s, "\u2029", `\u2029`)
	return s
}

// jsonParaAtributo es el JSON de v listo para ir entre comillas en un atributo HTML.
// jsonSeguroHTML ya deja fuera <, > y &; aquí se escapan las dos comillas, que son lo
// único que podría cerrar el atributo.
func jsonParaAtributo(v any) string {
	s := strings.ReplaceAll(jsonSeguroHTML(v), `"`, "&#34;")
	return strings.ReplaceAll(s, "'", "&#39;")
}
