// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package publicar

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
	"git.sytue.eu/sytue/one/services/pages/internal/ir"
)

var idiomasOficiales26 = []string{
	"bg", "cs", "da", "de", "el", "en", "es", "et", "fi", "fr",
	"ga", "hr", "hu", "is", "it", "lt", "lv", "mt", "nb", "nl",
	"pl", "pt", "ro", "sk", "sl", "sv",
}

func TestCatalogoTiendaPublicar_TieneLos26Idiomas(t *testing.T) {
	cat := TextosTienda()
	idiomas := cat.Idiomas()
	for _, id := range idiomasOficiales26 {
		if !slices.Contains(idiomas, id) {
			t.Errorf("falta el idioma oficial %q en publicar/textos", id)
		}
		for _, clave := range []string{"add_to_cart", "cart_title", "checkout_title", "pay_now", "order_title"} {
			v := cat.Texto(id, clave, nil)
			if v == "" || v == clave {
				t.Errorf("idioma %q clave %q vacía o sin traducir", id, clave)
			}
		}
		for alergeno := range domain.AlergenosUE {
			clave := "allergen_" + alergeno
			v := cat.Texto(id, clave, nil)
			if v == "" || v == clave {
				t.Errorf("idioma %q alérgeno %q sin traducir", id, clave)
			}
		}
	}
}

func TestIslaTiendaRegistradaYSegura(t *testing.T) {
	hash := HashIslaTienda()
	if len(hash) != 16 {
		t.Fatalf("HashIslaTienda = %q; quiero 16 hex", hash)
	}
	js, ok := BuscarIsla(hash)
	if !ok || len(js) == 0 {
		t.Fatalf("BuscarIsla(%q) no encontró la isla embebida", hash)
	}
	codigo := string(js)
	for _, prohibido := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "eval(", "new Function"} {
		if strings.Contains(codigo, prohibido) {
			t.Errorf("la isla JS usa %q (riesgo XSS/CSP)", prohibido)
		}
	}
	for _, rutaAPI := range []string{"/_pages/altcha", "/_pages/catalog", "/_pages/checkout", "/_pages/pay/", "/_pages/orders/"} {
		if !strings.Contains(codigo, rutaAPI) {
			t.Errorf("la isla JS no cablea el endpoint real %q", rutaAPI)
		}
	}
}

func fixtureTiendaPublicacion(t *testing.T, idiomas []string, conCartBtn, checkout, vista bool, base string) ([]FicheroSalida, ir.Sitio, domain.DatosRender) {
	t.Helper()
	css := []byte(`:root{--c-background:#fff;--c-text:#111;--c-primary:#2563eb;--c-on_primary:#fff;--c-muted:#666;--c-border:#ddd;--r-sm:4px;--r-md:8px;--f-heading:system-ui;--f-body:system-ui;--sp-container:1200px}`)
	cssSum := sha256.Sum256(css)
	cssHash := hex.EncodeToString(cssSum[:8])

	gratis := int64(5000)
	tachado := int64(2500)
	sitioIR := ir.Sitio{
		Version: ir.VersionIR,
		Languages: ir.IdiomasSitio{
			Default: idiomas[0],
			Others:  idiomas[1:],
		},
		SEO: ir.SeoSitio{
			SiteName: ir.Textos{"es": "Tienda Demo", "en": "Demo Shop", "fr": "Boutique Démo", "de": "Demo-Shop"},
		},
		Pages: []ir.Pagina{{
			ID: "page000001",
			Sections: []ir.Nodo{{
				ID:   "sec0000001",
				Type: "section",
				Children: []ir.Nodo{{
					ID:            "grid000001",
					Type:          "product_grid",
					Source:        &ir.FuenteProductos{All: true},
					Limit:         12,
					Columns:       3,
					ShowPrice:     true,
					ShowAddToCart: true,
				}},
			}},
		}},
	}

	datos := domain.DatosRender{
		Site: domain.SitioRender{
			ID:            "11111111-1111-4111-8111-111111111111",
			Slug:          "demo",
			SitesHost:     "demo.sites.example.test",
			CanonicalHost: "demo.example.test",
			Hosts:         []string{"demo.sites.example.test", "demo.example.test"},
		},
		Images: map[string]domain.ImagenRender{
			"a:img-1": {File: "foto1.jpg", Ext: "jpg", Width: 800, Height: 800},
			"a:img-2": {File: "foto2.jpg", Ext: "jpg", Width: 800, Height: 800},
		},
		Legal: domain.DatosLegales{
			HolderName: "Tienda Demo SL",
			TaxID:      "B12345678",
			Country:    "ES",
			Address:    domain.DireccionLegal{Street: "Calle Mayor 10", PostalCode: "28013", City: "Madrid"},
			Email:      "hola@demo.example.test",
			Registry:   "RM Madrid Tomo 1",
		},
		Store: &domain.DatosTienda{
			Mode:      "test",
			Checkout:  checkout,
			Currency:  "EUR",
			Countries: []string{"ES", "FR", "DE"},
			PaymentOptions: []domain.OpcionPagoRender{
				{Gateway: "mollie", Label: map[string]string{"es": "Tarjeta y pago online (Mollie)", "en": "Card and online payment (Mollie)"}},
				{Gateway: "redsys", Label: map[string]string{"es": "Tarjeta bancaria (Redsys)", "en": "Bank card (Redsys)"}},
			},
			Shipping: []domain.EnvioRender{
				{ID: "std", Name: map[string]string{"es": "Envío estándar", "en": "Standard shipping"}, PriceCents: 490, VATRate: 21, FreeOverCents: &gratis, Countries: []string{"ES", "FR", "DE"}},
				{ID: "pickup", Name: map[string]string{"es": "Recogida en tienda", "en": "Store pickup"}, PriceCents: 0, VATRate: 21, Pickup: true},
			},
			Terms: domain.TerminosTienda{
				DeliveryTime:   map[string]string{"es": "24-48 h laborables", "en": "1-2 working days"},
				ReturnsAddress: "Calle Mayor 10, 28013 Madrid",
			},
			TermsVersion:   2,
			WithdrawalDays: 14,
			Products: []domain.ProductoRender{
				{
					ID:          "prod-1",
					Slug:        map[string]string{"es": "camiseta-algodon", "en": "cotton-tshirt", "fr": "t-shirt-coton", "de": "baumwoll-tshirt"},
					Name:        map[string]string{"es": "Camiseta orgánica", "en": "Organic T-shirt", "fr": "T-shirt bio", "de": "Bio-T-Shirt"},
					Description: map[string]string{"es": "Algodón 100%.\nLavable a 30 °C.", "en": "100% cotton."},
					Category:    "ropa",
					Images:      []string{"img-1", "img-2"},
					VATRate:     21,
					Kind:        "general",
					MaxPerOrder: 5,
					Options: []domain.OpcionProducto{{
						Key:  "talla",
						Name: map[string]string{"es": "Talla", "en": "Size"},
						Values: []domain.ValorOpcionProducto{
							{Key: "m", Label: map[string]string{"es": "M", "en": "M"}},
							{Key: "l", Label: map[string]string{"es": "L", "en": "L"}},
						},
					}},
					GPSR: &domain.GPSRProducto{
						ManufacturerName:    "Textil Norte SL",
						ManufacturerContact: "calidad@textil.example",
						EUResponsible:       "Textil Norte SL, Madrid",
						Safety:              map[string]string{"es": "Mantener alejado del fuego.", "en": "Keep away from fire."},
					},
					Variants: []domain.VarianteProducto{
						{SKU: "CAM-M", Options: map[string]string{"talla": "m"}, PriceCents: 1990, CompareAtCents: &tachado, Lowest30dCents: 2100, Available: true},
						{SKU: "CAM-L", Options: map[string]string{"talla": "l"}, PriceCents: 1990, Lowest30dCents: 1990, Available: true},
					},
				},
				{
					ID:               "prod-2",
					Slug:             map[string]string{"es": "miel-artesana", "en": "artisan-honey", "fr": "miel-artisanal", "de": "honig"},
					Name:             map[string]string{"es": "Miel de romero", "en": "Rosemary honey", "fr": "Miel de romarin", "de": "Rosmarinhonig"},
					Description:      map[string]string{"es": "Cosecha local.", "en": "Local harvest."},
					Category:         "despensa",
					Images:           []string{"img-1"},
					VATRate:          10,
					Kind:             "food",
					WithdrawalExempt: "perishable",
					MaxPerOrder:      10,
					Food: &domain.AlimentoProducto{
						Ingredients: map[string]string{"es": "Miel pura de romero", "en": "Pure rosemary honey"},
						Allergens:   []string{"frutos_cascara"},
						NetQuantity: "500 g",
					},
					Variants: []domain.VarianteProducto{
						{SKU: "MIEL-500", PriceCents: 1250, Lowest30dCents: 1250, Available: true},
					},
				},
				{
					ID:       "prod-3",
					Slug:     map[string]string{"es": "edicion-agotada", "en": "sold-out-edition"},
					Name:     map[string]string{"es": "Edición limitada", "en": "Limited edition"},
					VATRate:  21,
					Kind:     "general",
					Variants: []domain.VarianteProducto{{SKU: "LIM-1", PriceCents: 4500, Lowest30dCents: 4500, Available: false}},
				},
			},
		},
		Now: "2026-12-25T10:00:00Z",
	}

	ficheros := make([]FicheroSalida, 0, 1+len(idiomas)+2)
	ficheros = append(ficheros, FicheroSalida{Ruta: "_astro/" + cssHash + ".css", Contenido: css})
	urlsSitemap := make([]string, 0, len(idiomas))
	for _, lang := range idiomas {
		franja := ""
		if vista {
			franja = `<div class="sp-vista" role="status">Vista previa</div>`
		}
		cartBtn := ""
		if conCartBtn {
			cartBtn = `<a class="sp-cart_button sp-button-secondary t-button" href="/` + lang + `/cart/">Carrito</a>`
		}
		home := `<!DOCTYPE html><html lang="` + lang + `"><head><meta charset="utf-8"><title>Demo</title>` +
			`<link rel="stylesheet" href="` + base + `/_astro/` + cssHash + `.css"></head><body>` + franja +
			`<header class="sp-section"><a href="` + base + `/` + lang + `/">Demo</a>` + cartBtn + `</header>` +
			`<main id="contenido"><a href="` + base + `/` + lang + `/p/prod-1/">Enlace directo</a>` +
			`<section class="sp-product_grid sp-cols-3" data-node="grid000001" aria-label="Productos">` +
			`<article class="sp-producto"><img src="` + base + `/_astro/foto1.jpg" alt="" width="800" height="800"><h3 class="t-h4">Camiseta orgánica</h3></article>` +
			`<article class="sp-producto"><img src="` + base + `/_astro/foto1.jpg" alt="" width="800" height="800"><h3 class="t-h4">Miel de romero</h3></article>` +
			`<article class="sp-producto"><h3 class="t-h4">Edición limitada</h3></article>` +
			`</section></main><footer>Pie</footer><nav aria-label="Legal"><ul><li><a href="` + base + `/` + lang + `/legal/notice/">Aviso</a></li></ul></nav></body></html>`
		ficheros = append(ficheros, FicheroSalida{Ruta: lang + "/index.html", Contenido: []byte(home)})
		urlsSitemap = append(urlsSitemap, `<url><loc>https://demo.example.test/`+lang+`/</loc><lastmod>2026-12-25</lastmod></url>`)
	}
	ficheros = append(ficheros,
		FicheroSalida{
			Ruta:      "sitemap.xml",
			Contenido: []byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + strings.Join(urlsSitemap, "") + `</urlset>`),
		},
		FicheroSalida{
			Ruta:      "robots.txt",
			Contenido: []byte("User-agent: *\nAllow: /\nSitemap: https://demo.example.test/sitemap.xml\n"),
		},
	)
	return ficheros, sitioIR, datos
}

func mapaFicheros(ficheros []FicheroSalida) map[string]string {
	m := make(map[string]string, len(ficheros))
	for _, f := range ficheros {
		m[f.Ruta] = string(f.Contenido)
	}
	return m
}

func TestEnriquecerConTienda_LiveValidoYCompleto(t *testing.T) {
	p, err := CargarPermitido()
	if err != nil {
		t.Fatal(err)
	}
	ficheros, sitioIR, datos := fixtureTiendaPublicacion(t, []string{"es", "en"}, true, true, false, "")
	enriquecidos, err := EnriquecerConTienda(ficheros, sitioIR, datos, OpcionesTienda{Kind: "live", Base: ""})
	if err != nil {
		t.Fatalf("EnriquecerConTienda: %v", err)
	}

	opts := OpcionesValidacion{
		Kind:            "live",
		HostsPermitidos: []string{"demo.example.test", "demo.sites.example.test"},
		Idiomas:         []string{"es", "en"},
		RecursosValidos: map[string]bool{
			"/_astro/foto1.jpg": true,
			"/_astro/foto2.jpg": true,
		},
	}
	if err := ValidarSalida(p, enriquecidos, opts); err != nil {
		t.Fatalf("la publicación enriquecida con tienda no pasa ValidarSalida: %v", err)
	}

	// El CSS renombrado debe coincidir con su SHA-256[:8].
	var cssRuta string
	for _, f := range enriquecidos {
		if strings.HasPrefix(f.Ruta, "_astro/") && strings.HasSuffix(f.Ruta, ".css") {
			cssRuta = f.Ruta
			sum := sha256.Sum256(f.Contenido)
			esperado := "_astro/" + hex.EncodeToString(sum[:8]) + ".css"
			if f.Ruta != esperado {
				t.Fatalf("ruta CSS = %q; quiero %q", f.Ruta, esperado)
			}
		}
	}
	if cssRuta == "" {
		t.Fatal("falta fichero CSS")
	}

	porRuta := mapaFicheros(enriquecidos)

	// 1. Portada enriquecida: rejilla enlazada, quick-add en producto simple, cajón y script embebido.
	homeES := porRuta["es/index.html"]
	for _, quiero := range []string{
		`href="/es/p/camiseta-algodon/"`,
		`href="/es/p/miel-artesana/"`,
		`data-sp-quick-add="1"`,
		`data-sku="MIEL-500"`,
		`data-sp-cart-toggle="1"`,
		`data-sp-cart-count="1"`,
		`id="sp-cart-drawer"`,
		RutaIslaTienda(""),
		`href="/` + cssRuta + `"`,
		"Elegir opciones",
	} {
		if !strings.Contains(homeES, quiero) {
			t.Errorf("es/index.html no contiene %q", quiero)
		}
	}
	// Enlace directo por ID de producto reescrito a su slug.
	if strings.Contains(homeES, `/es/p/prod-1/`) {
		t.Errorf("el enlace por ID prod-1 no se reescribió al slug en es/index.html")
	}

	// 2. Fichas de producto en ambos idiomas.
	pdpES := porRuta["es/p/camiseta-algodon/index.html"]
	for _, quiero := range []string{
		"Camiseta orgánica",
		"19,90 €",
		"25,00 €",
		"Precio más bajo de los 30 días anteriores: 21,00 €",
		"IVA incluido",
		`data-sp-thumb="/_astro/foto2.jpg"`,
		`data-sp-axis="talla"`,
		`data-sp-pdp-add="1"`,
		"Añadir al carrito",
		"Textil Norte SL",
		`"@type":"Product"`,
		`hreflang="en" href="https://demo.example.test/en/p/cotton-tshirt/"`,
	} {
		if !strings.Contains(pdpES, quiero) {
			t.Errorf("ficha ES no contiene %q", quiero)
		}
	}

	pdpEN := porRuta["en/p/cotton-tshirt/index.html"]
	for _, quiero := range []string{"Organic T-shirt", "€19.90", "Add to cart", "VAT included", "Lowest price in the previous 30 days: €21.00"} {
		if !strings.Contains(pdpEN, quiero) {
			t.Errorf("ficha EN no contiene %q", quiero)
		}
	}

	// Producto alimentario con alérgeno localizado y exención de desistimiento.
	mielES := porRuta["es/p/miel-artesana/index.html"]
	for _, quiero := range []string{"Miel pura de romero", "Frutos de cáscara", "500 g", "perecedero"} {
		if !strings.Contains(mielES, quiero) {
			t.Errorf("ficha alimentaria ES no contiene %q", quiero)
		}
	}

	// Producto agotado tiene botón deshabilitado.
	agotadoES := porRuta["es/p/edicion-agotada/index.html"]
	if !strings.Contains(agotadoES, "Agotado") || !strings.Contains(agotadoES, `data-sp-pdp-add="1" disabled`) {
		t.Errorf("producto agotado no aparece deshabilitado")
	}

	// 3. Carrito y checkout cableados a /_pages/checkout.
	cartES := porRuta["es/cart/index.html"]
	for _, quiero := range []string{
		`<meta name="robots" content="noindex">`,
		`id="sp-checkout-form"`,
		`action="/_pages/checkout"`,
		`name="buyer_email"`,
		`name="shipping_method"`,
		`value="std"`,
		`value="pickup"`,
		`name="payment_gateway"`,
		`value="mollie"`,
		`value="redsys"`,
		`name="accept_terms"`,
		`/es/legal/terms/`,
		`/es/legal/privacy/`,
		`id="sp-free-shipping"`,
		`id="sp-invoice-fields"`,
	} {
		if !strings.Contains(cartES, quiero) {
			t.Errorf("es/cart/index.html no contiene %q", quiero)
		}
	}

	// El JSON embebido en data-sp-store va escapado como atributo HTML; al decodificarlo debe ser JSON válido con free_over_cents y terms_version.
	storeAttr := extraerAtributoElemento(t, cartES, "main", "data-sp-store")
	for _, quiero := range []string{`"free_over_cents":5000`, `"terms_version":2`} {
		if !strings.Contains(storeAttr, quiero) {
			t.Errorf("data-sp-store en es/cart/index.html no contiene %q (valor: %s)", quiero, storeAttr)
		}
	}
	var cfgTienda struct {
		TermsVersion int `json:"terms_version"`
		Shipping     []struct {
			ID            string `json:"id"`
			FreeOverCents *int64 `json:"free_over_cents"`
		} `json:"shipping"`
	}
	if err := json.Unmarshal([]byte(storeAttr), &cfgTienda); err != nil {
		t.Fatalf("data-sp-store no es JSON válido: %v", err)
	}
	if cfgTienda.TermsVersion != 2 {
		t.Errorf("data-sp-store terms_version = %d; quiero 2", cfgTienda.TermsVersion)
	}
	if len(cfgTienda.Shipping) == 0 || cfgTienda.Shipping[0].FreeOverCents == nil || *cfgTienda.Shipping[0].FreeOverCents != 5000 {
		t.Errorf("data-sp-store shipping[0].free_over_cents = %+v; quiero 5000", cfgTienda.Shipping)
	}

	// 4. Página de estado del pedido y páginas legales de tienda.
	orderES := porRuta["es/order/index.html"]
	if !strings.Contains(orderES, `data-sp-order-page="1"`) || !strings.Contains(orderES, `<meta name="robots" content="noindex">`) {
		t.Errorf("es/order/index.html incompleta")
	}
	if _, ok := porRuta["es/legal/terms/index.html"]; !ok {
		t.Error("falta es/legal/terms/index.html con checkout activo")
	}
	if _, ok := porRuta["es/legal/withdrawal/index.html"]; !ok {
		t.Error("falta es/legal/withdrawal/index.html con checkout activo")
	}

	// 5. Sitemap incluye fichas de producto y excluye cart y order.
	sitemap := porRuta["sitemap.xml"]
	if !strings.Contains(sitemap, "https://demo.example.test/es/p/camiseta-algodon/") {
		t.Errorf("sitemap.xml no incluye la ficha ES")
	}
	if !strings.Contains(sitemap, "https://demo.example.test/en/p/cotton-tshirt/") {
		t.Errorf("sitemap.xml no incluye la ficha EN")
	}
	if strings.Contains(sitemap, "/cart/") || strings.Contains(sitemap, "/order/") {
		t.Errorf("sitemap.xml no debe incluir /cart/ ni /order/: %s", sitemap)
	}
}

func TestEnriquecerConTienda_PreviewSinFormYConFranja(t *testing.T) {
	p, err := CargarPermitido()
	if err != nil {
		t.Fatal(err)
	}
	base := "/_vista/0123456789abcdef0123456789abcdef"
	ficheros, sitioIR, datos := fixtureTiendaPublicacion(t, []string{"es"}, true, true, true, base)
	enriquecidos, err := EnriquecerConTienda(ficheros, sitioIR, datos, OpcionesTienda{Kind: "preview", Base: base})
	if err != nil {
		t.Fatalf("EnriquecerConTienda preview: %v", err)
	}

	opts := OpcionesValidacion{
		Kind:            "preview",
		PreviewBase:     base,
		HostsPermitidos: []string{"demo.example.test"},
		Idiomas:         []string{"es"},
		RecursosValidos: map[string]bool{
			"/_astro/foto1.jpg": true,
			"/_astro/foto2.jpg": true,
		},
	}
	if err := ValidarSalida(p, enriquecidos, opts); err != nil {
		t.Fatalf("preview enriquecida con tienda rechazada por ValidarSalida: %v", err)
	}

	porRuta := mapaFicheros(enriquecidos)
	cart := porRuta["es/cart/index.html"]
	if strings.Contains(cart, "<form") {
		t.Error("es/cart/index.html en preview no puede contener <form>")
	}
	if !strings.Contains(cart, `class="sp-vista" role="status"`) {
		t.Error("es/cart/index.html en preview debe llevar la franja sp-vista")
	}
	if !strings.Contains(cart, RutaIslaTienda(base)) {
		t.Error("es/cart/index.html en preview debe cargar la isla bajo PreviewBase")
	}
}

func TestEnriquecerConTienda_EscapaXSSYSlugsHostiles(t *testing.T) {
	p, err := CargarPermitido()
	if err != nil {
		t.Fatal(err)
	}
	ficheros, sitioIR, datos := fixtureTiendaPublicacion(t, []string{"es"}, false, true, false, "")
	datos.Store.Products = []domain.ProductoRender{
		{
			ID:          "xss-1",
			Slug:        map[string]string{"es": "../../<script>alert(1)</script>"},
			Name:        map[string]string{"es": `Taza <script>alert(1)</script> "maliciosa"`},
			Description: map[string]string{"es": `"><img src=x onerror=alert(2)>`},
			VATRate:     21,
			Kind:        "food",
			Food: &domain.AlimentoProducto{
				Ingredients: map[string]string{"es": `Azúcar <svg onload=alert(3)>`},
				Allergens:   []string{"huevos"},
			},
			GPSR: &domain.GPSRProducto{
				ManufacturerName: `Fab </script><script>alert(4)</script>`,
				Safety:           map[string]string{"es": `Aviso </script><script>alert(5)</script>`},
			},
			Variants: []domain.VarianteProducto{{SKU: `SKU-"<b>1</b>"`, PriceCents: 1000, Lowest30dCents: 1000, Available: true}},
		},
		{
			ID:       "xss-2",
			Slug:     map[string]string{"es": "../../<script>alert(1)</script>"},
			Name:     map[string]string{"es": "Duplicado"},
			VATRate:  21,
			Kind:     "general",
			Variants: []domain.VarianteProducto{{SKU: "DUP-1", PriceCents: 500, Lowest30dCents: 500, Available: true}},
		},
	}

	enriquecidos, err := EnriquecerConTienda(ficheros, sitioIR, datos, OpcionesTienda{Kind: "live", Base: ""})
	if err != nil {
		t.Fatalf("EnriquecerConTienda XSS: %v", err)
	}
	if err := ValidarSalida(p, enriquecidos, OpcionesValidacion{
		Kind:            "live",
		HostsPermitidos: []string{"demo.example.test"},
		Idiomas:         []string{"es"},
		RecursosValidos: map[string]bool{"/_astro/foto1.jpg": true},
	}); err != nil {
		t.Fatalf("XSS escapado debería pasar ValidarSalida: %v", err)
	}

	// Ningún HTML generado puede contener etiquetas inyectadas ni atributos de evento on*.
	var rutasProd []string
	for _, f := range enriquecidos {
		if strings.HasPrefix(f.Ruta, "es/p/") {
			rutasProd = append(rutasProd, f.Ruta)
		}
		if !strings.HasSuffix(f.Ruta, ".html") {
			continue
		}
		htmlStr := string(f.Contenido)
		for _, peligro := range []string{"<script>alert", `</script><script>`, "<img src=x", "<svg onload", "<b>1</b>"} {
			if strings.Contains(htmlStr, peligro) {
				t.Errorf("%s contiene payload sin escapar %q", f.Ruta, peligro)
			}
		}
		verificarDOMSinXSS(t, f.Ruta, f.Contenido)
	}
	if len(rutasProd) != 2 {
		t.Fatalf("esperaba 2 rutas deduplicadas de producto, obtuve: %v", rutasProd)
	}
	pdpXSS := mapaFicheros(enriquecidos)["es/p/script-alert-1-script/index.html"]
	for _, escapado := range []string{
		`&lt;script&gt;alert(1)&lt;/script&gt;`,
		`&lt;img src=x onerror=alert(2)&gt;`,
		`&lt;svg onload=alert(3)&gt;`,
	} {
		if !strings.Contains(pdpXSS, escapado) {
			t.Errorf("es/p/script-alert-1-script/index.html no conserva el texto escapado %q", escapado)
		}
	}
}

func extraerAtributoElemento(t *testing.T, htmlDoc, tag, attr string) string {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(htmlDoc))
	if err != nil {
		t.Fatalf("parseando HTML: %v", err)
	}
	var encontrado string
	var caminar func(*html.Node)
	caminar = func(n *html.Node) {
		if encontrado != "" {
			return
		}
		if n.Type == html.ElementNode && n.Data == tag {
			if v := attrVal(n, attr); v != "" {
				encontrado = v
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			caminar(c)
		}
	}
	caminar(doc)
	if encontrado == "" {
		t.Fatalf("no se encontró <%s %s=...> en el HTML", tag, attr)
	}
	return encontrado
}

func verificarDOMSinXSS(t *testing.T, ruta string, contenido []byte) {
	t.Helper()
	doc, err := html.Parse(bytes.NewReader(contenido))
	if err != nil {
		t.Fatalf("%s: error parseando HTML: %v", ruta, err)
	}
	var caminar func(*html.Node)
	caminar = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if strings.HasPrefix(strings.ToLower(a.Key), "on") {
					t.Errorf("%s contiene atributo de evento inyectado <%s %s=%q>", ruta, n.Data, a.Key, a.Val)
				}
			}
			switch n.Data {
			case "b":
				t.Errorf("%s contiene etiqueta <b> inyectada", ruta)
			case "img":
				if attrVal(n, "src") == "x" {
					t.Errorf("%s contiene <img src=x> inyectado", ruta)
				}
			case "script":
				verificarScriptSeguro(t, ruta, n)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			caminar(c)
		}
	}
	caminar(doc)
}

func verificarScriptSeguro(t *testing.T, ruta string, n *html.Node) {
	t.Helper()
	tipo := attrVal(n, "type")
	src := attrVal(n, "src")
	if tipo == "module" && src == RutaIslaTienda("") {
		return
	}
	if tipo == "application/ld+json" && src == "" {
		var cuerpo strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				cuerpo.WriteString(c.Data)
			}
		}
		if strings.Contains(cuerpo.String(), "</") || !json.Valid([]byte(cuerpo.String())) {
			t.Errorf("%s contiene JSON-LD inseguro o inválido: %q", ruta, cuerpo.String())
		}
		return
	}
	t.Errorf("%s contiene <script> inesperado (type=%q src=%q)", ruta, tipo, src)
}

func TestEnriquecerConTienda_LocalizacionYBotonFlotante(t *testing.T) {
	ficheros, sitioIR, datos := fixtureTiendaPublicacion(t, []string{"fr", "de"}, false, true, false, "")
	enriquecidos, err := EnriquecerConTienda(ficheros, sitioIR, datos, OpcionesTienda{Kind: "live", Base: ""})
	if err != nil {
		t.Fatalf("EnriquecerConTienda fr/de: %v", err)
	}
	porRuta := mapaFicheros(enriquecidos)

	// Sin cart_button en la cabecera se inyecta el botón flotante del carrito.
	if !strings.Contains(porRuta["fr/index.html"], "sp-cart-fab") {
		t.Error("sin cart_button en cabecera debería inyectarse sp-cart-fab")
	}
	if !strings.Contains(porRuta["fr/p/t-shirt-coton/index.html"], "Ajouter au panier") {
		t.Error("ficha FR no localizada")
	}
	if !strings.Contains(porRuta["de/p/baumwoll-tshirt/index.html"], "In den Warenkorb") {
		t.Error("ficha DE no localizada")
	}
	if !strings.Contains(porRuta["de/cart/index.html"], "Jetzt bezahlen") {
		t.Error("checkout DE no localizado")
	}
}

func TestEnriquecerConTienda_SinProductosNoTocaNada(t *testing.T) {
	original := []FicheroSalida{{Ruta: "es/index.html", Contenido: []byte("<html><body>Hola</body></html>")}}
	res, err := EnriquecerConTienda(original, ir.Sitio{}, domain.DatosRender{Store: nil}, OpcionesTienda{Kind: "live"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(res) != 1 || !bytes.Equal(res[0].Contenido, original[0].Contenido) {
		t.Fatalf("sitio sin productos fue modificado: %+v", res)
	}
}

func TestJSONParaAtributo_NadaCierraElAtributo(t *testing.T) {
	v := map[string]any{"texto": `"><script>alert('x')</script>&amp;`, "raro": "a\u2028b"}
	got := jsonParaAtributo(v)
	if strings.ContainsAny(got, `"'<>`) {
		t.Fatalf("queda un carácter que cierra el atributo: %s", got)
	}
	// Lo que lee el navegador (y luego JSON.parse) es el JSON de origen.
	if html.UnescapeString(got) != jsonSeguroHTML(v) {
		t.Fatalf("el atributo no devuelve el JSON de origen: %s", got)
	}
	if want := html.EscapeString(jsonSeguroHTML(v)); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
