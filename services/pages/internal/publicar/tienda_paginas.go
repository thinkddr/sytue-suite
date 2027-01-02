// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package publicar

import (
	"bytes"
	"fmt"
	"html"
	"sort"
	"strings"

	xhtml "golang.org/x/net/html"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
)

const cssTienda = `.sp-store-main{max-width:var(--sp-container,1200px);margin-inline:auto;padding:2.5rem 1.5rem 4rem;display:flex;flex-direction:column;gap:2rem}` +
	`.sp-breadcrumb{display:inline-flex;align-items:center;gap:.4rem;color:var(--c-muted);text-decoration:none;width:fit-content}` +
	`.sp-breadcrumb:hover{color:var(--c-primary);text-decoration:underline}` +
	`.sp-test-banner{padding:.75rem 1rem;border-radius:var(--r-sm);border:1px solid var(--c-border);background:var(--c-surface,var(--c-background));color:var(--c-text)}` +
	`.sp-producto-enlace{text-decoration:none;color:inherit;display:block}` +
	`.sp-producto-acciones{display:flex;flex-wrap:wrap;gap:.5rem;margin-top:.5rem}` +
	`.sp-producto-acciones .sp-button{padding:.55rem .9rem;cursor:pointer}` +
	`.sp-cart-badge{display:inline-flex;align-items:center;justify-content:center;min-width:1.35rem;height:1.35rem;padding:0 .35rem;border-radius:999px;background:var(--c-primary);color:var(--c-on_primary);font-size:.75rem;font-weight:700;line-height:1}` +
	`.sp-cart-fab{position:fixed;right:1.25rem;bottom:1.25rem;z-index:30;box-shadow:0 6px 20px rgba(0,0,0,.18);cursor:pointer}` +
	`.sp-cart-fab .sp-cart-badge{background:var(--c-on_primary);color:var(--c-primary)}` +
	`.sp-drawer-backdrop{position:fixed;inset:0;background:rgba(0,0,0,.45);z-index:40}` +
	`.sp-drawer{position:fixed;top:0;right:0;bottom:0;width:min(420px,100vw);z-index:50;background:var(--c-background);color:var(--c-text);border-inline-start:1px solid var(--c-border);display:flex;flex-direction:column;box-shadow:-8px 0 32px rgba(0,0,0,.18)}` +
	`.sp-drawer[hidden],.sp-drawer-backdrop[hidden]{display:none}` +
	`.sp-drawer-head{display:flex;align-items:center;justify-content:space-between;padding:1.1rem 1.25rem;border-bottom:1px solid var(--c-border)}` +
	`.sp-drawer-body{flex:1 1 auto;overflow-y:auto;padding:1.25rem;display:flex;flex-direction:column;gap:1rem}` +
	`.sp-drawer-foot{padding:1.1rem 1.25rem;border-top:1px solid var(--c-border);display:flex;flex-direction:column;gap:.65rem}` +
	`.sp-btn-block{width:100%;justify-content:center;text-align:center}` +
	`.sp-link-btn{background:none;border:0;padding:0;color:var(--c-muted);cursor:pointer;text-decoration:underline;font:inherit}` +
	`.sp-muted{color:var(--c-muted)}` +
	`.sp-error-text{color:#b91c1c}` +
	`.sp-alert{padding:.85rem 1rem;border-radius:var(--r-sm);border:1px solid #b91c1c;background:#fef2f2;color:#991b1b}` +
	`.sp-alert[hidden]{display:none}` +
	`.sp-pdp{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:2.5rem;align-items:start}` +
	`.sp-pdp-gallery{display:flex;flex-direction:column;gap:.85rem}` +
	`.sp-pdp-main-img{width:100%;height:auto;aspect-ratio:1/1;object-fit:cover;border-radius:var(--r-md);border:1px solid var(--c-border)}` +
	`.sp-pdp-thumbs{display:flex;flex-wrap:wrap;gap:.5rem}` +
	`.sp-pdp-thumb{padding:0;border:2px solid transparent;border-radius:var(--r-sm);overflow:hidden;background:none;cursor:pointer;width:72px;height:72px}` +
	`.sp-pdp-thumb[aria-pressed="true"]{border-color:var(--c-primary)}` +
	`.sp-pdp-thumb img{width:100%;height:100%;object-fit:cover;display:block}` +
	`.sp-pdp-info{display:flex;flex-direction:column;gap:1rem}` +
	`.sp-pdp-price-row{display:flex;align-items:baseline;gap:.75rem;flex-wrap:wrap}` +
	`.sp-pdp-price{font-size:1.75rem;font-weight:700}` +
	`.sp-stock-badge{display:inline-flex;align-items:center;padding:.25rem .65rem;border-radius:999px;font-size:.82rem;font-weight:600;width:fit-content}` +
	`.sp-stock-in{background:#dcfce7;color:#166534}` +
	`.sp-stock-low{background:#fef3c7;color:#92400e}` +
	`.sp-stock-out{background:#fee2e2;color:#991b1b}` +
	`.sp-pdp-axis{border:0;margin:0;padding:0;display:flex;flex-direction:column;gap:.5rem}` +
	`.sp-pdp-axis legend{font-weight:600;padding:0}` +
	`.sp-pdp-options{display:flex;flex-wrap:wrap;gap:.5rem}` +
	`.sp-option-btn{padding:.5rem .9rem;border-radius:var(--r-sm);border:1.5px solid var(--c-border);background:var(--c-background);color:var(--c-text);cursor:pointer;font:inherit}` +
	`.sp-option-btn[aria-pressed="true"]{border-color:var(--c-primary);background:var(--c-primary);color:var(--c-on_primary)}` +
	`.sp-pdp-buy{display:flex;flex-wrap:wrap;align-items:center;gap:.85rem}` +
	`.sp-qty-stepper{display:inline-flex;align-items:center;border:1px solid var(--c-border);border-radius:var(--r-sm);overflow:hidden}` +
	`.sp-qty-btn{width:2.2rem;height:2.2rem;border:0;background:transparent;color:var(--c-text);cursor:pointer;font-size:1.1rem;line-height:1}` +
	`.sp-qty-btn:disabled{opacity:.4;cursor:not-allowed}` +
	`.sp-qty-input{width:3.2rem;height:2.2rem;border:0;border-inline:1px solid var(--c-border);text-align:center;font:inherit;background:var(--c-background);color:var(--c-text)}` +
	`.sp-qty-val{min-width:1.8rem;text-align:center;font-weight:600}` +
	`.sp-pdp-details{display:flex;flex-direction:column;gap:.75rem;padding-top:1rem;border-top:1px solid var(--c-border)}` +
	`.sp-pdp-box{padding:1rem;border:1px solid var(--c-border);border-radius:var(--r-sm);display:flex;flex-direction:column;gap:.4rem}` +
	`.sp-pdp-box dl{display:grid;grid-template-columns:auto 1fr;gap:.35rem .85rem;margin:0}` +
	`.sp-pdp-box dt{font-weight:600}` +
	`.sp-pdp-box dd{margin:0}` +
	`.sp-cart-list{display:flex;flex-direction:column;gap:1rem}` +
	`.sp-cart-item{display:flex;gap:.85rem;align-items:flex-start;padding-bottom:1rem;border-bottom:1px solid var(--c-border)}` +
	`.sp-cart-thumb{width:64px;height:64px;object-fit:cover;border-radius:var(--r-sm);flex:none}` +
	`.sp-cart-item-body{flex:1 1 auto;min-width:0;display:flex;flex-direction:column;gap:.35rem}` +
	`.sp-cart-item-name{font-weight:600;text-decoration:none}` +
	`.sp-cart-item-name:hover{text-decoration:underline}` +
	`.sp-cart-item-controls{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.5rem;margin-top:.25rem}` +
	`.sp-cart-item-price{font-weight:600}` +
	`.sp-shipping-bar{padding:.75rem 1rem;border-radius:var(--r-sm);border:1px solid var(--c-border);background:var(--c-surface,var(--c-background))}` +
	`.sp-shipping-unlocked{border-color:#16a34a;background:#f0fdf4;color:#166534}` +
	`.sp-checkout-grid{display:grid;grid-template-columns:minmax(0,1.25fr) minmax(0,.85fr);gap:2rem;align-items:start}` +
	`.sp-checkout-form{display:flex;flex-direction:column;gap:1.5rem}` +
	`.sp-checkout-card{padding:1.25rem;border:1px solid var(--c-border);border-radius:var(--r-md);display:flex;flex-direction:column;gap:1rem}` +
	`.sp-checkout-card fieldset{border:0;margin:0;padding:0;display:flex;flex-direction:column;gap:.85rem}` +
	`.sp-checkout-card legend{font-weight:700;padding:0;margin-bottom:.35rem}` +
	`.sp-field-row{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:.85rem}` +
	`.sp-radio-list{display:flex;flex-direction:column;gap:.6rem}` +
	`.sp-radio-card{display:flex;align-items:flex-start;gap:.65rem;padding:.75rem .9rem;border:1px solid var(--c-border);border-radius:var(--r-sm);cursor:pointer}` +
	`.sp-radio-text{display:flex;flex-direction:column;gap:.15rem}` +
	`.sp-summary-row{display:flex;align-items:center;justify-content:space-between;gap:1rem}` +
	`.sp-summary-total{padding-top:.65rem;border-top:1px solid var(--c-border);font-size:1.15rem}` +
	`.sp-empty-cart{display:flex;flex-direction:column;gap:1rem;align-items:flex-start;padding:1.5rem 0}` +
	`.sp-order-card{padding:1.5rem;border:1px solid var(--c-border);border-radius:var(--r-md);display:flex;flex-direction:column;gap:1rem;max-width:640px}` +
	`.sp-order-items{display:flex;flex-direction:column;gap:.5rem;padding:.75rem 0;border-block:1px solid var(--c-border)}` +
	`.sp-order-actions{display:flex;flex-wrap:wrap;gap:.75rem;margin-top:.5rem}` +
	`.sp-button[disabled]{opacity:.55;cursor:not-allowed}` +
	`@media (max-width:767.98px){.sp-pdp,.sp-checkout-grid,.sp-field-row{grid-template-columns:1fr}}`

type marcoPagina struct {
	header string
	footer string
	legal  string
}

func extraerMarcosPorIdioma(ficheros []FicheroSalida, idiomas []string) map[string]marcoPagina {
	res := make(map[string]marcoPagina, len(idiomas))
	for _, lang := range idiomas {
		rutaHome := lang + "/index.html"
		for i := range ficheros {
			if ficheros[i].Ruta == rutaHome {
				res[lang] = extraerMarcoHTML(ficheros[i].Contenido)
				break
			}
		}
	}
	return res
}

func extraerMarcoHTML(contenido []byte) marcoPagina {
	doc, err := xhtml.Parse(bytes.NewReader(contenido))
	if err != nil {
		return marcoPagina{}
	}
	var m marcoPagina
	var caminar func(*xhtml.Node)
	caminar = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "header":
				if m.header == "" {
					m.header = renderizarNodoHTML(n)
				}
				return
			case "footer":
				if m.footer == "" {
					m.footer = renderizarNodoHTML(n)
				}
				return
			case "nav":
				if m.legal == "" && attrVal(n, "aria-label") == "Legal" {
					m.legal = renderizarNodoHTML(n)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			caminar(c)
		}
	}
	caminar(doc)
	return m
}

func renderizarNodoHTML(n *xhtml.Node) string {
	var buf bytes.Buffer
	if err := xhtml.Render(&buf, n); err != nil {
		return ""
	}
	return buf.String()
}

func barraLegalHTML(lang string, ctx contextoTienda, marco marcoPagina) string {
	if marco.legal != "" {
		return marco.legal
	}
	tipos := []string{"notice", "privacy", "cookies"}
	if ctx.datos.Store != nil && ctx.datos.Store.Checkout {
		tipos = append(tipos, "terms", "withdrawal")
	}
	var b strings.Builder
	b.WriteString(`<nav aria-label="Legal"><ul>`)
	for _, tipo := range tipos {
		titulo := catalogoTienda.Texto(lang, "legal_"+tipo, nil)
		fmt.Fprintf(&b, `<li><a href="%s/%s/legal/%s/">%s</a></li>`,
			html.EscapeString(ctx.base), html.EscapeString(lang), html.EscapeString(tipo), html.EscapeString(titulo))
	}
	b.WriteString(`</ul></nav>`)
	return b.String()
}

func franjaPreviewHTML(lang string, ctx contextoTienda) string {
	if !ctx.vista {
		return ""
	}
	return `<div class="sp-vista" role="status">` + html.EscapeString(catalogoTienda.Texto(lang, "preview_banner", nil)) + `</div>`
}

func cabeceraPaginaTienda(
	lang, titulo, descripcion, canonicalSlug string,
	slugPorIdioma func(string) string,
	ogType, ogImage, jsonLD string,
	noindex bool,
	ctx contextoTienda,
) string {
	host := ctx.datos.Site.CanonicalHost
	canonical := fmt.Sprintf("https://%s/%s/%s", host, lang, canonicalSlug)
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="`)
	b.WriteString(html.EscapeString(lang))
	b.WriteString(`"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>`)
	b.WriteString(html.EscapeString(titulo))
	b.WriteString(`</title><meta name="description" content="`)
	b.WriteString(html.EscapeString(descripcion))
	b.WriteString(`"><link rel="canonical" href="`)
	b.WriteString(html.EscapeString(canonical))
	b.WriteString(`">`)
	for _, l := range ctx.idiomas {
		altURL := fmt.Sprintf("https://%s/%s/%s", host, l, slugPorIdioma(l))
		fmt.Fprintf(&b, `<link rel="alternate" hreflang="%s" href="%s">`, html.EscapeString(l), html.EscapeString(altURL))
	}
	fmt.Fprintf(&b, `<meta property="og:title" content="%s"><meta property="og:description" content="%s"><meta property="og:type" content="%s"><meta property="og:locale" content="%s">`,
		html.EscapeString(titulo), html.EscapeString(descripcion), html.EscapeString(ogType), html.EscapeString(lang))
	if ogImage != "" {
		fmt.Fprintf(&b, `<meta property="og:image" content="%s"><meta name="twitter:card" content="summary_large_image">`, html.EscapeString(ogImage))
	}
	fmt.Fprintf(&b, `<link rel="stylesheet" href="%s/_astro/%s.css">`, html.EscapeString(ctx.base), html.EscapeString(ctx.cssHash))
	if noindex || ctx.vista || ctx.sitio.SEO.Noindex {
		b.WriteString(`<meta name="robots" content="noindex">`)
	}
	fmt.Fprintf(&b, `<script type="module" src="%s"></script>`, html.EscapeString(RutaIslaTienda(ctx.base)))
	if jsonLD != "" {
		b.WriteString(`<script type="application/ld+json">`)
		b.WriteString(jsonLD)
		b.WriteString(`</script>`)
	}
	b.WriteString(`</head>`)
	return b.String()
}

func configTiendaPublica(lang string, ctx contextoTienda) map[string]any {
	st := ctx.datos.Store
	termsVersion := st.TermsVersion
	if termsVersion < 1 {
		termsVersion = 1
	}
	countries := st.Countries
	if len(countries) == 0 {
		countries = []string{"ES"}
	}
	return map[string]any{
		"site_id":         ctx.datos.Site.ID,
		"lang":            lang,
		"base":            ctx.base,
		"preview":         ctx.vista,
		"mode":            st.Mode,
		"checkout":        st.Checkout,
		"currency":        currencyOf(st.Currency),
		"countries":       countries,
		"shipping":        st.Shipping,
		"payment_options": st.PaymentOptions,
		"terms_version":   termsVersion,
		"withdrawal_days": st.WithdrawalDays,
	}
}

var clavesI18nCliente = []string{
	"add_to_cart", "added_to_cart", "sold_out", "in_stock", "low_stock",
	"lowest_30d", "cart_empty", "continue_shopping", "remove", "decrease_qty",
	"increase_qty", "subtotal", "shipping", "shipping_free", "free_shipping_remaining",
	"free_shipping_unlocked", "total", "proceed_to_checkout", "pickup_in_store",
	"pay_now", "processing_order", "error_generic", "error_out_of_stock",
	"error_tax_id", "error_terms_required", "error_empty_cart", "error_required_fields",
	"order_number", "order_status_pending_payment", "order_status_paid",
	"order_status_fulfilled", "order_status_canceled", "order_status_expired",
	"order_status_refunded", "order_status_partially_refunded", "order_status_disputed",
	"order_not_found", "order_retry_payment", "order_download_invoice",
	"withdrawal_14d", "back_to_shop",
}

func i18nCliente(lang string) map[string]string {
	m := make(map[string]string, len(clavesI18nCliente))
	for _, k := range clavesI18nCliente {
		m[k] = catalogoTienda.Texto(lang, k, nil)
	}
	return m
}

func renderizarBotonCarritoFlotante(lang string, ctx contextoTienda) string {
	etiqueta := catalogoTienda.Texto(lang, "cart", nil)
	return fmt.Sprintf(
		`<a class="sp-cart-fab sp-button sp-button-primary t-button" href="%s/%s/cart/" data-sp-cart-toggle="1" aria-label="%s">`+
			`<svg class="sp-icono" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path d="M6 6h15l-1.5 9h-12z"/><circle cx="9" cy="20" r="1"/><circle cx="18" cy="20" r="1"/></svg>`+
			`<span>%s</span><span class="sp-cart-badge" data-sp-cart-count="1" hidden>0</span></a>`,
		html.EscapeString(ctx.base), html.EscapeString(lang),
		html.EscapeString(catalogoTienda.Texto(lang, "open_cart", nil)),
		html.EscapeString(etiqueta),
	)
}

func renderizarCajonCarrito(lang string, ctx contextoTienda) string {
	cfgJSON := jsonParaAtributo(configTiendaPublica(lang, ctx))
	i18nJSON := jsonParaAtributo(i18nCliente(lang))
	return fmt.Sprintf(
		`<div id="sp-cart-backdrop" class="sp-drawer-backdrop" hidden></div>`+
			`<aside id="sp-cart-drawer" class="sp-drawer" role="dialog" aria-modal="true" aria-label="%s" data-sp-store="%s" data-sp-i18n="%s" hidden>`+
			`<div class="sp-drawer-head"><h2 class="t-h4">%s</h2><button type="button" class="sp-button sp-button-ghost t-button" data-sp-drawer-close="1" aria-label="%s">×</button></div>`+
			`<div class="sp-drawer-body"><div data-sp-drawer-shipping="1" hidden></div><div data-sp-drawer-body="1"></div></div>`+
			`<div class="sp-drawer-foot" data-sp-drawer-foot="1"></div>`+
			`</aside>`,
		html.EscapeString(catalogoTienda.Texto(lang, "cart_title", nil)),
		cfgJSON,
		i18nJSON,
		html.EscapeString(catalogoTienda.Texto(lang, "cart_title", nil)),
		html.EscapeString(catalogoTienda.Texto(lang, "close", nil)),
	)
}

func renderizarPaginaProducto(
	lang string,
	p *domain.ProductoRender,
	slug string,
	marco marcoPagina,
	ctx contextoTienda,
) []byte {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	nombre := textoMapa(p.Name, lang)
	desc := textoMapa(p.Description, lang)
	siteName := textoMapa(ctx.sitio.SEO.SiteName, lang)
	titulo := nombre
	if siteName != "" {
		titulo = nombre + " · " + siteName
	}

	imagenes := imagenesDeProducto(p, ctx)
	var ogImg string
	if len(imagenes) > 0 {
		ogImg = fmt.Sprintf("https://%s%s", ctx.datos.Site.CanonicalHost, imagenes[0].src)
	}

	variante := varianteInicial(p.Variants)
	jsonLD := schemaOrgProducto(lang, p, slug, imagenes, variante, ctx)

	var b strings.Builder
	b.WriteString(cabeceraPaginaTienda(
		lang, titulo, desc, "p/"+slug+"/",
		func(l string) string { return "p/" + ctx.slugs[l][p.ID] + "/" },
		"product", ogImg, jsonLD, false, ctx,
	))
	b.WriteString(`<body>`)
	b.WriteString(franjaPreviewHTML(lang, ctx))
	fmt.Fprintf(&b, `<a href="#contenido">%s</a>`, html.EscapeString(t("skip_to_content")))
	b.WriteString(marco.header)

	b.WriteString(`<main id="contenido" class="sp-store-main">`)
	fmt.Fprintf(&b, `<a class="sp-breadcrumb t-small" href="%s/%s/">← %s</a>`,
		html.EscapeString(ctx.base), html.EscapeString(lang), html.EscapeString(t("back_to_shop")))

	if ctx.datos.Store.Mode == "test" && ctx.datos.Store.Checkout {
		fmt.Fprintf(&b, `<p class="sp-test-banner t-small" role="status">%s</p>`, html.EscapeString(t("test_mode_banner")))
	}

	prodPayload := map[string]any{
		"id":            p.ID,
		"slug_current":  slug,
		"name_current":  nombre,
		"vat_rate":      p.VATRate,
		"max_per_order": maxPedidoProducto(p.MaxPerOrder),
		"primary_image": primeraImagenProducto(p, ctx),
		"options":       p.Options,
		"variants":      p.Variants,
	}

	fmt.Fprintf(&b, `<article class="sp-pdp" data-sp-product-page="1" data-sp-product="%s">`,
		jsonParaAtributo(prodPayload))

	escribirGaleriaProducto(&b, nombre, imagenes)
	escribirInfoProducto(&b, lang, p, variante, ctx)

	b.WriteString(`</article></main>`)
	b.WriteString(marco.footer)
	b.WriteString(barraLegalHTML(lang, ctx, marco))
	if ctx.datos.Store.Checkout && !strings.Contains(marco.header, "sp-cart_button") {
		b.WriteString(renderizarBotonCarritoFlotante(lang, ctx))
	}
	b.WriteString(renderizarCajonCarrito(lang, ctx))
	b.WriteString(`</body></html>`)
	return []byte(b.String())
}

type imagenProductoResuelta struct {
	src    string
	width  int
	height int
}

func imagenesDeProducto(p *domain.ProductoRender, ctx contextoTienda) []imagenProductoResuelta {
	var res []imagenProductoResuelta
	for _, id := range p.Images {
		if im, ok := ctx.datos.Images["a:"+id]; ok && im.File != "" {
			res = append(res, imagenProductoResuelta{
				src:    ctx.base + "/_astro/" + im.File,
				width:  im.Width,
				height: im.Height,
			})
		}
	}
	return res
}

func escribirGaleriaProducto(b *strings.Builder, nombre string, imagenes []imagenProductoResuelta) {
	b.WriteString(`<div class="sp-pdp-gallery">`)
	if len(imagenes) > 0 {
		first := imagenes[0]
		fmt.Fprintf(b, `<img class="sp-pdp-main-img" data-sp-main-img="1" src="%s" alt="%s" width="%d" height="%d" fetchpriority="high" decoding="async">`,
			html.EscapeString(first.src), html.EscapeString(nombre), first.width, first.height)
		if len(imagenes) > 1 {
			b.WriteString(`<div class="sp-pdp-thumbs">`)
			for i, im := range imagenes {
				pressed := "false"
				if i == 0 {
					pressed = "true"
				}
				fmt.Fprintf(b, `<button type="button" class="sp-pdp-thumb" data-sp-thumb="%s" aria-pressed="%s"><img src="%s" alt="" width="%d" height="%d" loading="lazy" decoding="async"></button>`,
					html.EscapeString(im.src), pressed, html.EscapeString(im.src), im.width, im.height)
			}
			b.WriteString(`</div>`)
		}
	} else {
		b.WriteString(`<svg class="sp-pdp-main-img" xmlns="http://www.w3.org/2000/svg" width="800" height="800" viewBox="0 0 800 800" role="img" aria-label="`)
		b.WriteString(html.EscapeString(nombre))
		b.WriteString(`"><rect width="800" height="800" fill="#e5e7eb"/><path d="M0 800L280 380L440 560L560 440L800 800z" fill="#cbd5e1"/><circle cx="600" cy="220" r="70" fill="#cbd5e1"/></svg>`)
	}
	b.WriteString(`</div>`)
}

func escribirInfoProducto(b *strings.Builder, lang string, p *domain.ProductoRender, v *domain.VarianteProducto, ctx contextoTienda) {
	t := func(clave string, datos map[string]string) string {
		return catalogoTienda.Texto(lang, clave, datos)
	}
	currency := currencyOf(ctx.datos.Store.Currency)

	b.WriteString(`<div class="sp-pdp-info">`)
	if p.Category != "" {
		fmt.Fprintf(b, `<p class="t-label sp-muted">%s</p>`, html.EscapeString(p.Category))
	}
	fmt.Fprintf(b, `<h1 class="t-h1">%s</h1>`, html.EscapeString(textoMapa(p.Name, lang)))

	if v != nil {
		onSale := v.CompareAtCents != nil && *v.CompareAtCents > v.PriceCents
		b.WriteString(`<div class="sp-pdp-price-row">`)
		fmt.Fprintf(b, `<span class="sp-pdp-price" data-sp-price="1">%s</span>`, html.EscapeString(formatearPrecio(v.PriceCents, lang, currency)))
		if onSale {
			fmt.Fprintf(b, `<del class="t-body sp-muted" data-sp-compare="1">%s</del>`, html.EscapeString(formatearPrecio(*v.CompareAtCents, lang, currency)))
		} else {
			b.WriteString(`<del class="t-body sp-muted" data-sp-compare="1" hidden></del>`)
		}
		b.WriteString(`</div>`)
		if onSale {
			fmt.Fprintf(b, `<p class="t-small sp-muted" data-sp-lowest="1">%s</p>`,
				html.EscapeString(t("lowest_30d", map[string]string{"price": formatearPrecio(v.Lowest30dCents, lang, currency)})))
		} else {
			b.WriteString(`<p class="t-small sp-muted" data-sp-lowest="1" hidden></p>`)
		}
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s (%.0f%%)</p>`, html.EscapeString(t("vat_included", nil)), p.VATRate)

		if v.Available {
			fmt.Fprintf(b, `<p class="sp-stock-badge sp-stock-in" data-sp-stock="1">%s</p>`, html.EscapeString(t("in_stock", nil)))
		} else {
			fmt.Fprintf(b, `<p class="sp-stock-badge sp-stock-out" data-sp-stock="1">%s</p>`, html.EscapeString(t("sold_out", nil)))
		}
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s: <span data-sp-sku="1">%s</span></p>`, html.EscapeString(t("sku", nil)), html.EscapeString(v.SKU))
	}

	escribirOpcionesProducto(b, lang, p, v)
	escribirControlesCompraProducto(b, lang, p, v, ctx)

	if desc := textoMapa(p.Description, lang); desc != "" {
		b.WriteString(`<div class="sp-pdp-details">`)
		for parrafo := range strings.SplitSeq(desc, "\n") {
			parrafo = strings.TrimSpace(parrafo)
			if parrafo != "" {
				fmt.Fprintf(b, `<p class="t-body">%s</p>`, html.EscapeString(parrafo))
			}
		}
		b.WriteString(`</div>`)
	}

	escribirMetadatosLegalesProducto(b, lang, p, ctx)
	b.WriteString(`</div>`)
}

func escribirOpcionesProducto(b *strings.Builder, lang string, p *domain.ProductoRender, inicial *domain.VarianteProducto) {
	for _, eje := range p.Options {
		axisName := textoMapa(eje.Name, lang)
		if axisName == "" {
			axisName = eje.Key
		}
		fmt.Fprintf(b, `<fieldset class="sp-pdp-axis"><legend class="t-label">%s</legend><div class="sp-pdp-options">`, html.EscapeString(axisName))
		for _, val := range eje.Values {
			label := textoMapa(val.Label, lang)
			if label == "" {
				label = val.Key
			}
			pressed := "false"
			if inicial != nil && inicial.Options[eje.Key] == val.Key {
				pressed = "true"
			}
			fmt.Fprintf(b, `<button type="button" class="sp-option-btn" data-sp-axis="%s" data-sp-val="%s" aria-pressed="%s">%s</button>`,
				html.EscapeString(eje.Key), html.EscapeString(val.Key), pressed, html.EscapeString(label))
		}
		b.WriteString(`</div></fieldset>`)
	}
}

func escribirControlesCompraProducto(b *strings.Builder, lang string, p *domain.ProductoRender, v *domain.VarianteProducto, ctx contextoTienda) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	maxOrder := maxPedidoProducto(p.MaxPerOrder)
	puedeComprar := v != nil && v.Available && ctx.datos.Store.Checkout && !ctx.vista

	b.WriteString(`<div class="sp-pdp-buy">`)
	b.WriteString(`<div class="sp-qty-stepper">`)
	fmt.Fprintf(b, `<button type="button" class="sp-qty-btn" data-sp-qty-dec="1" aria-label="%s"%s>−</button>`,
		html.EscapeString(t("decrease_qty")), disabledAttr(!puedeComprar))
	fmt.Fprintf(b, `<input type="number" class="sp-qty-input" data-sp-qty="1" min="1" max="%d" value="1" aria-label="%s"%s>`,
		maxOrder, html.EscapeString(t("quantity")), disabledAttr(!puedeComprar))
	fmt.Fprintf(b, `<button type="button" class="sp-qty-btn" data-sp-qty-inc="1" aria-label="%s"%s>+</button>`,
		html.EscapeString(t("increase_qty")), disabledAttr(!puedeComprar))
	b.WriteString(`</div>`)

	fmt.Fprintf(b, `<button type="button" class="sp-button sp-button-primary t-button" data-sp-pdp-add="1"%s>%s</button>`,
		disabledAttr(!puedeComprar), html.EscapeString(t("add_to_cart")))
	b.WriteString(`</div>`)
	b.WriteString(`<p class="t-small" data-sp-feedback="1" role="status" aria-live="polite"></p>`)

	if ctx.vista {
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t("preview_checkout_disabled")))
	} else if !ctx.datos.Store.Checkout {
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t("store_unavailable")))
	}
}

func escribirMetadatosLegalesProducto(b *strings.Builder, lang string, p *domain.ProductoRender, ctx contextoTienda) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	b.WriteString(`<div class="sp-pdp-details">`)

	if entrega := textoMapa(ctx.datos.Store.Terms.DeliveryTime, lang); entrega != "" {
		fmt.Fprintf(b, `<p class="t-small"><strong>%s:</strong> %s</p>`, html.EscapeString(t("delivery_time")), html.EscapeString(entrega))
	}

	claveDesist := "withdrawal_14d"
	switch p.WithdrawalExempt {
	case "perishable":
		claveDesist = "withdrawal_exempt_perishable"
	case "custom":
		claveDesist = "withdrawal_exempt_custom"
	case "sealed":
		claveDesist = "withdrawal_exempt_sealed"
	}
	fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t(claveDesist)))

	if p.Food != nil {
		escribirFichaAlimentaria(b, lang, p.Food)
	}
	if p.GPSR != nil {
		escribirFichaGPSR(b, lang, p.GPSR)
	}
	b.WriteString(`</div>`)
}

func escribirFichaAlimentaria(b *strings.Builder, lang string, food *domain.AlimentoProducto) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	ing := textoMapa(food.Ingredients, lang)
	if ing == "" && len(food.Allergens) == 0 && food.NetQuantity == "" {
		return
	}
	b.WriteString(`<section class="sp-pdp-box"><dl>`)
	if ing != "" {
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("ingredients")), html.EscapeString(ing))
	}
	if len(food.Allergens) > 0 {
		trad := make([]string, 0, len(food.Allergens))
		for _, a := range food.Allergens {
			clave := "allergen_" + a
			val := t(clave)
			if val == clave {
				val = a
			}
			trad = append(trad, val)
		}
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("allergens")), html.EscapeString(strings.Join(trad, ", ")))
	}
	if food.NetQuantity != "" {
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("net_quantity")), html.EscapeString(food.NetQuantity))
	}
	b.WriteString(`</dl></section>`)
}

func escribirFichaGPSR(b *strings.Builder, lang string, gpsr *domain.GPSRProducto) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	seg := textoMapa(gpsr.Safety, lang)
	if gpsr.ManufacturerName == "" && gpsr.EUResponsible == "" && seg == "" {
		return
	}
	b.WriteString(`<section class="sp-pdp-box"><h2 class="t-label">`)
	b.WriteString(html.EscapeString(t("product_safety")))
	b.WriteString(`</h2><dl>`)
	if gpsr.ManufacturerName != "" {
		fab := gpsr.ManufacturerName
		if gpsr.ManufacturerContact != "" {
			fab += " · " + gpsr.ManufacturerContact
		}
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("manufacturer")), html.EscapeString(fab))
	}
	if gpsr.EUResponsible != "" {
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("eu_responsible")), html.EscapeString(gpsr.EUResponsible))
	}
	if seg != "" {
		fmt.Fprintf(b, `<dt class="t-small">%s</dt><dd class="t-small">%s</dd>`, html.EscapeString(t("product_safety")), html.EscapeString(seg))
	}
	b.WriteString(`</dl></section>`)
}

func renderizarPaginaCarrito(lang string, marco marcoPagina, ctx contextoTienda) []byte {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	siteName := textoMapa(ctx.sitio.SEO.SiteName, lang)
	titulo := t("cart_title")
	if siteName != "" {
		titulo += " · " + siteName
	}
	cfgJSON := jsonParaAtributo(configTiendaPublica(lang, ctx))
	i18nJSON := jsonParaAtributo(i18nCliente(lang))

	var b strings.Builder
	b.WriteString(cabeceraPaginaTienda(
		lang, titulo, t("cart_title"), "cart/",
		func(string) string { return "cart/" },
		"website", "", "", true, ctx,
	))
	b.WriteString(`<body>`)
	b.WriteString(franjaPreviewHTML(lang, ctx))
	fmt.Fprintf(&b, `<a href="#contenido">%s</a>`, html.EscapeString(t("skip_to_content")))
	b.WriteString(marco.header)

	fmt.Fprintf(&b, `<main id="contenido" class="sp-store-main" data-sp-cart-page="1" data-sp-store="%s" data-sp-i18n="%s">`,
		cfgJSON, i18nJSON)
	fmt.Fprintf(&b, `<a class="sp-breadcrumb t-small" href="%s/%s/">← %s</a>`,
		html.EscapeString(ctx.base), html.EscapeString(lang), html.EscapeString(t("back_to_shop")))
	fmt.Fprintf(&b, `<h1 class="t-h1">%s</h1>`, html.EscapeString(t("cart_title")))

	if ctx.datos.Store.Mode == "test" && ctx.datos.Store.Checkout {
		fmt.Fprintf(&b, `<p class="sp-test-banner t-small" role="status">%s</p>`, html.EscapeString(t("test_mode_banner")))
	}

	b.WriteString(`<div id="sp-free-shipping" class="sp-shipping-bar" hidden></div>`)
	b.WriteString(`<div class="sp-checkout-grid">`)

	// Columna izquierda: artículos y formulario de checkout.
	b.WriteString(`<div class="sp-checkout-form">`)
	fmt.Fprintf(&b, `<section class="sp-checkout-card" aria-label="%s"><div id="sp-cart-items"></div></section>`,
		html.EscapeString(t("cart_title")))

	escribirFormularioCheckout(&b, lang, ctx)
	b.WriteString(`</div>`)

	// Columna derecha: resumen del pedido.
	escribirResumenPedido(&b, lang, ctx)

	b.WriteString(`</div></main>`)
	b.WriteString(marco.footer)
	b.WriteString(barraLegalHTML(lang, ctx, marco))
	b.WriteString(renderizarCajonCarrito(lang, ctx))
	b.WriteString(`</body></html>`)
	return []byte(b.String())
}

func escribirFormularioCheckout(b *strings.Builder, lang string, ctx contextoTienda) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	st := ctx.datos.Store
	if !st.Checkout || len(st.PaymentOptions) == 0 || len(st.Shipping) == 0 {
		fmt.Fprintf(b, `<section id="checkout" class="sp-checkout-card"><h2 class="t-h3">%s</h2><p class="t-body sp-muted">%s</p></section>`,
			html.EscapeString(t("checkout_title")), html.EscapeString(t("store_unavailable")))
		return
	}

	// En vista previa está prohibido <form> (permitido.json -> vista_previa.sin_elementos).
	if ctx.vista {
		b.WriteString(`<section id="checkout" class="sp-checkout-form">`)
	} else {
		b.WriteString(`<form id="sp-checkout-form" class="sp-checkout-form" action="/_pages/checkout" method="post" novalidate>`)
	}

	dis := disabledAttr(ctx.vista)

	// 1. Datos de contacto.
	fmt.Fprintf(b, `<div class="sp-checkout-card"><fieldset><legend class="t-h4">%s</legend>`, html.EscapeString(t("contact_details")))
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" name="buyer_name" autocomplete="name" required%s></label>`, html.EscapeString(t("full_name")), dis)
	b.WriteString(`<div class="sp-field-row">`)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="email" name="buyer_email" autocomplete="email" required%s></label>`, html.EscapeString(t("email")), dis)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="tel" name="buyer_phone" autocomplete="tel"%s></label>`, html.EscapeString(t("phone")), dis)
	b.WriteString(`</div></fieldset></div>`)

	// 2. País, método de envío y dirección.
	fmt.Fprintf(b, `<div class="sp-checkout-card"><fieldset><legend class="t-h4">%s</legend>`, html.EscapeString(t("shipping_method")))
	countries := st.Countries
	if len(countries) == 0 {
		countries = []string{"ES"}
	}
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><select id="sp-shipping-country" name="shipping_country" autocomplete="country"%s>`, html.EscapeString(t("country")), dis)
	for _, c := range countries {
		fmt.Fprintf(b, `<option value="%s">%s</option>`, html.EscapeString(c), html.EscapeString(c))
	}
	b.WriteString(`</select></label>`)
	b.WriteString(`<div id="sp-shipping-methods" class="sp-radio-list">`)
	currency := currencyOf(st.Currency)
	for i, m := range st.Shipping {
		checked := ""
		if i == 0 {
			checked = " checked"
		}
		precio := t("shipping_free")
		if m.PriceCents > 0 {
			precio = formatearPrecio(m.PriceCents, lang, currency)
		}
		fmt.Fprintf(b, `<label class="sp-radio-card"><input type="radio" name="shipping_method" value="%s"%s%s><span class="sp-radio-text"><strong>%s</strong><span class="t-small sp-muted">%s</span></span></label>`,
			html.EscapeString(m.ID), checked, dis, html.EscapeString(textoMapa(m.Name, lang)), html.EscapeString(precio))
	}
	b.WriteString(`</div></fieldset>`)

	fmt.Fprintf(b, `<fieldset id="sp-shipping-address-fields"><legend class="t-h4">%s</legend>`, html.EscapeString(t("shipping_address")))
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" name="shipping_street" autocomplete="street-address" data-sp-addr-req="1" required%s></label>`, html.EscapeString(t("street")), dis)
	b.WriteString(`<div class="sp-field-row">`)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" name="shipping_postal_code" autocomplete="postal-code" data-sp-addr-req="1" required%s></label>`, html.EscapeString(t("postal_code")), dis)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" name="shipping_city" autocomplete="address-level2" data-sp-addr-req="1" required%s></label>`, html.EscapeString(t("city")), dis)
	b.WriteString(`</div>`)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" name="shipping_region" autocomplete="address-level1"%s></label>`, html.EscapeString(t("region")), dis)
	b.WriteString(`</fieldset></div>`)

	// 3. Facturación (opcional o automática si > 3.000 €).
	fmt.Fprintf(b, `<div class="sp-checkout-card"><fieldset><legend class="t-h4">%s</legend>`, html.EscapeString(t("invoice_section")))
	fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t("invoice_required_hint")))
	fmt.Fprintf(b, `<label class="sp-campo sp-marca t-label"><input type="checkbox" id="sp-need-invoice" name="need_invoice"%s><span>%s</span></label>`, dis, html.EscapeString(t("request_invoice")))
	b.WriteString(`<div id="sp-invoice-fields" class="sp-field-row" hidden>`)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" id="sp-invoice-tax-id" name="invoice_tax_id"%s></label>`, html.EscapeString(t("tax_id")), dis)
	fmt.Fprintf(b, `<label class="sp-campo t-label"><span>%s</span><input type="text" id="sp-invoice-name" name="invoice_name"%s></label>`, html.EscapeString(t("invoice_name")), dis)
	b.WriteString(`</div></fieldset></div>`)

	// 4. Método de pago y aceptación legal.
	fmt.Fprintf(b, `<div class="sp-checkout-card"><fieldset><legend class="t-h4">%s</legend><div class="sp-radio-list">`, html.EscapeString(t("payment_method")))
	for i, opt := range st.PaymentOptions {
		checked := ""
		if i == 0 {
			checked = " checked"
		}
		claveGw := "gateway_" + opt.Gateway
		etiqueta := t(claveGw)
		if etiqueta == claveGw {
			etiqueta = textoMapa(opt.Label, lang)
		}
		if etiqueta == "" {
			etiqueta = opt.Gateway
		}
		fmt.Fprintf(b, `<label class="sp-radio-card"><input type="radio" name="payment_gateway" value="%s"%s%s><span class="sp-radio-text"><strong>%s</strong></span></label>`,
			html.EscapeString(opt.Gateway), checked, dis, html.EscapeString(etiqueta))
	}
	b.WriteString(`</div></fieldset>`)

	fmt.Fprintf(b, `<label class="sp-campo sp-marca t-small"><input type="checkbox" name="accept_terms" required%s><span>%s (<a href="%s/%s/legal/terms/">%s</a> · <a href="%s/%s/legal/privacy/">%s</a>)</span></label>`,
		dis, html.EscapeString(t("accept_terms")),
		html.EscapeString(ctx.base), html.EscapeString(lang), html.EscapeString(t("legal_terms")),
		html.EscapeString(ctx.base), html.EscapeString(lang), html.EscapeString(t("legal_privacy")))

	b.WriteString(`<div id="sp-checkout-error" class="sp-alert" role="alert" hidden></div>`)
	if ctx.vista {
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t("preview_checkout_disabled")))
		fmt.Fprintf(b, `<button type="button" id="sp-checkout-submit" class="sp-button sp-button-primary t-button sp-btn-block" disabled>%s</button>`, html.EscapeString(t("pay_now")))
		b.WriteString(`</div></section>`)
	} else {
		fmt.Fprintf(b, `<button type="submit" id="sp-checkout-submit" class="sp-button sp-button-primary t-button sp-btn-block">%s</button>`, html.EscapeString(t("pay_now")))
		b.WriteString(`</div></form>`)
	}
}

func escribirResumenPedido(b *strings.Builder, lang string, ctx contextoTienda) {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	cero := formatearPrecio(0, lang, currencyOf(ctx.datos.Store.Currency))
	fmt.Fprintf(b, `<aside class="sp-checkout-card" aria-label="%s">`, html.EscapeString(t("order_summary")))
	fmt.Fprintf(b, `<h2 class="t-h4">%s</h2>`, html.EscapeString(t("order_summary")))
	fmt.Fprintf(b, `<div class="sp-summary-row"><span>%s</span><span id="sp-summary-subtotal">%s</span></div>`, html.EscapeString(t("subtotal")), html.EscapeString(cero))
	fmt.Fprintf(b, `<div class="sp-summary-row"><span>%s</span><span id="sp-summary-shipping">%s</span></div>`, html.EscapeString(t("shipping")), html.EscapeString(t("shipping_free")))
	fmt.Fprintf(b, `<div class="sp-summary-row t-small sp-muted"><span>%s</span><span id="sp-summary-vat">%s</span></div>`, html.EscapeString(t("vat_included")), html.EscapeString(cero))
	fmt.Fprintf(b, `<div class="sp-summary-row sp-summary-total"><strong>%s</strong><strong id="sp-summary-total">%s</strong></div>`, html.EscapeString(t("total")), html.EscapeString(cero))
	fmt.Fprintf(b, `<p class="t-small sp-muted">%s</p>`, html.EscapeString(t("withdrawal_14d")))
	if entrega := textoMapa(ctx.datos.Store.Terms.DeliveryTime, lang); entrega != "" {
		fmt.Fprintf(b, `<p class="t-small sp-muted">%s: %s</p>`, html.EscapeString(t("delivery_time")), html.EscapeString(entrega))
	}
	b.WriteString(`</aside>`)
}

func renderizarPaginaPedido(lang string, marco marcoPagina, ctx contextoTienda) []byte {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	siteName := textoMapa(ctx.sitio.SEO.SiteName, lang)
	titulo := t("order_title")
	if siteName != "" {
		titulo += " · " + siteName
	}
	cfgJSON := jsonParaAtributo(configTiendaPublica(lang, ctx))
	i18nJSON := jsonParaAtributo(i18nCliente(lang))

	var b strings.Builder
	b.WriteString(cabeceraPaginaTienda(
		lang, titulo, t("order_title"), "order/",
		func(string) string { return "order/" },
		"website", "", "", true, ctx,
	))
	b.WriteString(`<body>`)
	b.WriteString(franjaPreviewHTML(lang, ctx))
	fmt.Fprintf(&b, `<a href="#contenido">%s</a>`, html.EscapeString(t("skip_to_content")))
	b.WriteString(marco.header)
	fmt.Fprintf(&b, `<main id="contenido" class="sp-store-main" data-sp-order-page="1" data-sp-store="%s" data-sp-i18n="%s">`,
		cfgJSON, i18nJSON)
	fmt.Fprintf(&b, `<h1 class="t-h1">%s</h1>`, html.EscapeString(t("order_title")))
	fmt.Fprintf(&b, `<div id="sp-order-status" role="status" aria-live="polite"><p class="t-body">%s</p></div>`, html.EscapeString(t("order_loading")))
	b.WriteString(`</main>`)
	b.WriteString(marco.footer)
	b.WriteString(barraLegalHTML(lang, ctx, marco))
	b.WriteString(renderizarCajonCarrito(lang, ctx))
	b.WriteString(`</body></html>`)
	return []byte(b.String())
}

func renderizarLegalTienda(lang, tipo string, marco marcoPagina, ctx contextoTienda) []byte {
	t := func(clave string) string { return catalogoTienda.Texto(lang, clave, nil) }
	titulo := t("legal_" + tipo)
	nombre := ctx.datos.Legal.HolderName
	if nombre == "" {
		nombre = ctx.datos.Site.Slug
	}
	var b strings.Builder
	b.WriteString(cabeceraPaginaTienda(
		lang, titulo, titulo, "legal/"+tipo+"/",
		func(string) string { return "legal/" + tipo + "/" },
		"website", "", "", ctx.vista, ctx,
	))
	b.WriteString(`<body>`)
	b.WriteString(franjaPreviewHTML(lang, ctx))
	b.WriteString(marco.header)
	b.WriteString(`<main id="contenido" class="sp-store-main">`)
	fmt.Fprintf(&b, `<h1 class="t-h1">%s</h1><p class="t-body">%s</p>`, html.EscapeString(titulo), html.EscapeString(nombre))
	fmt.Fprintf(&b, `<address class="t-small">%s, %s %s · <a href="mailto:%s">%s</a></address>`,
		html.EscapeString(ctx.datos.Legal.Address.Street),
		html.EscapeString(ctx.datos.Legal.Address.PostalCode),
		html.EscapeString(ctx.datos.Legal.Address.City),
		html.EscapeString(ctx.datos.Legal.Email),
		html.EscapeString(ctx.datos.Legal.Email))
	if tipo == "terms" {
		if entrega := textoMapa(ctx.datos.Store.Terms.DeliveryTime, lang); entrega != "" {
			fmt.Fprintf(&b, `<p class="t-body"><strong>%s:</strong> %s</p>`, html.EscapeString(t("delivery_time")), html.EscapeString(entrega))
		}
		if ctx.datos.Store.Terms.ReturnsAddress != "" {
			fmt.Fprintf(&b, `<p class="t-body"><strong>%s:</strong> %s</p>`, html.EscapeString(t("returns_address")), html.EscapeString(ctx.datos.Store.Terms.ReturnsAddress))
		}
	}
	if tipo == "withdrawal" {
		fmt.Fprintf(&b, `<p class="t-body">%s</p>`, html.EscapeString(t("withdrawal_14d")))
	}
	b.WriteString(`</main>`)
	b.WriteString(marco.footer)
	b.WriteString(barraLegalHTML(lang, ctx, marco))
	b.WriteString(renderizarCajonCarrito(lang, ctx))
	b.WriteString(`</body></html>`)
	return []byte(b.String())
}

func schemaOrgProducto(
	lang string,
	p *domain.ProductoRender,
	slug string,
	imagenes []imagenProductoResuelta,
	variante *domain.VarianteProducto,
	ctx contextoTienda,
) string {
	obj := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Product",
		"name":        textoMapa(p.Name, lang),
		"description": textoMapa(p.Description, lang),
	}
	if len(imagenes) > 0 {
		urls := make([]string, 0, len(imagenes))
		for _, im := range imagenes {
			urls = append(urls, fmt.Sprintf("https://%s%s", ctx.datos.Site.CanonicalHost, im.src))
		}
		obj["image"] = urls
	}
	if variante != nil {
		disp := "https://schema.org/OutOfStock"
		if variante.Available {
			disp = "https://schema.org/InStock"
		}
		obj["sku"] = variante.SKU
		obj["offers"] = map[string]any{
			"@type":         "Offer",
			"url":           fmt.Sprintf("https://%s/%s/p/%s/", ctx.datos.Site.CanonicalHost, lang, slug),
			"priceCurrency": currencyOf(ctx.datos.Store.Currency),
			"price":         fmt.Sprintf("%.2f", float64(variante.PriceCents)/100.0),
			"availability":  disp,
		}
	}
	return jsonSeguroHTML(obj)
}

func varianteInicial(vs []domain.VarianteProducto) *domain.VarianteProducto {
	if len(vs) == 0 {
		return nil
	}
	copia := make([]domain.VarianteProducto, len(vs))
	copy(copia, vs)
	sort.SliceStable(copia, func(i, j int) bool {
		if copia[i].Available != copia[j].Available {
			return copia[i].Available
		}
		return copia[i].PriceCents < copia[j].PriceCents
	})
	return &copia[0]
}

func maxPedidoProducto(v int) int {
	if v < 1 {
		return 10
	}
	return v
}

func currencyOf(c string) string {
	if strings.TrimSpace(c) == "" {
		return "EUR"
	}
	return strings.ToUpper(strings.TrimSpace(c))
}

func disabledAttr(disabled bool) string {
	if disabled {
		return " disabled"
	}
	return ""
}

func formatearPrecio(centimos int64, lang, currency string) string {
	neg := centimos < 0
	if neg {
		centimos = -centimos
	}
	euros := centimos / 100
	resto := centimos % 100
	simbolo := "€"
	if currency != "EUR" && currency != "" {
		simbolo = currency
	}
	signo := ""
	if neg {
		signo = "-"
	}
	switch lang {
	case "en", "ga", "mt":
		return fmt.Sprintf("%s%s%d.%02d", signo, simbolo, euros, resto)
	default:
		return fmt.Sprintf("%s%d,%02d %s", signo, euros, resto, simbolo)
	}
}
