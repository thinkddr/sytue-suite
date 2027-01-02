// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"errors"
	"image"
	"image/color"
	"net/http"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestSoloSinPermisoEsElCandado: un 403 con `sin_permiso` es el candado de «No tienes
// acceso»; otro 403 es un fallo con su motivo, traducido por el código, en la banda,
// que es `esSinPermiso` de la web.
//
// VISTO EN ROJO (frontal, 2026-09-23): leyendo todo 403 como `Prohibida`, el de una
// organización personal salía con el candado y sin decir por qué.
func TestSoloSinPermisoEsElCandado(t *testing.T) {
	tr := traductor(t)
	sin := &api.Error{Status: http.StatusForbidden, Body: `{"error":{"code":"sin_permiso","message":"You do not have access to this module."}}`}
	if f, aviso := FaseDeLista(sin, true, 0, tr); f != Prohibida || aviso != "" {
		t.Errorf("sin_permiso: %v, %q; quiero el candado y sin banda", f, aviso)
	}
	otro := &api.Error{Status: http.StatusForbidden, Body: `{"error":{"code":"forbidden","message":"You do not have permission to perform this action."}}`}
	if f, aviso := FaseDeLista(otro, true, 0, tr); f != Fallo || aviso != tr.T("error.code.forbidden", nil) {
		t.Errorf("otro 403: %v, %q; quiero un fallo con su motivo traducido", f, aviso)
	}
	if f, _ := FaseDeLista(errors.New("corte"), true, 0, tr); f != Fallo {
		t.Errorf("un corte: %v", f)
	}
}

// TestElSelectorDelLoteMideLoDeLaWeb: el `<select>` de «Cambiar estado» con los estados
// de una factura. area-apagada-278.json, metrics.lote (Figtree12, raíz16): 100×24.
func TestElSelectorDelLoteMideLoDeLaWeb(t *testing.T) {
	opciones := make([]string, 0, 1+len(facturaArnes().Estados))
	opciones = append(opciones, traductor(t).T("relation.choose", nil))
	for _, e := range facturaArnes().Estados {
		opciones = append(opciones, e.Etiqueta)
	}
	if a := AnchoSelectLote(opciones); a < 99 || a > 101 {
		t.Errorf("el selector del lote mide %.2f de ancho; la web 100", a)
	}
	if AltoSelectLote != 24 {
		t.Errorf("el selector del lote mide %.2f de alto; la web 24", AltoSelectLote)
	}
}

// TestLasTarjetasDeLaPortadaCambianDeBordeAlPasar: `hover:border-border-strong` en las
// tarjetas del resumen y de los recientes, que en reposo llevan el `border-subtle` de
// `.sytue-card`. La cifra que no tiene nada que abrir (ventas y cobros sin un modelo de
// factura) no lleva TARJETA_PULSABLE en ErpApp.tsx, y su borde no cambia al pasar.
//
// Se mira el canto izquierdo a media altura de una tarjeta de 285 pintada sobre el
// lienzo. Medido en Chromium (2026-12-13) con la hoja del ERP compilada de este árbol y
// Card y Badge reales, con el puntero encima (el método, en tarjetas_casa_test.go). La
// cuenta, a mano desde colors.css: source-over en sRGB sobre el `surface` de la tarjeta,
// con el alfa guardado en un byte (.09 → 23/255, .52 → 133/255, .42 → 107/255):
//
//	claro    surface (255,255,255), tinta (15,29,32): x + α·(tinta − x) = 255 − α·(240,226,223)
//	  reposo   255 − 23/255·(240,226,223) = (233,35 234,62 234,89) → (233,235,235);
//	           Chromium (233,235,235)
//	  encima   255 − 133/255·(240,226,223) = (129,82 137,13 138,69) → (130,137,139);
//	           Chromium (130,137,139)
//	oscuro   surface (29,34,36), tinta (229,235,236): (29,34,36) + α·(200,201,200)
//	  reposo   + 23/255·(200,201,200) = (47,04 52,13 54,04) → (47,52,54); Chromium (47,51,53)
//	  encima   + 107/255·(200,201,200) = (112,92 118,34 119,92) → (113,118,120);
//	           Chromium (112,118,119)
//
// La cifra sin nada que abrir, con el puntero encima, se queda en el de reposo: Chromium
// calcula `rgba(…, 0.09)` con `:hover` activo y pinta (233,235,235) y (47,51,53).
//
// VISTO EN ROJO (frontal, 2026-09-23): con el `Refresh` vacío de antes, el borde se
// queda en el de reposo con el puntero encima; visto otra vez el 2026-12-13, (233,235,235)
// y (47,52,54) donde va el `border-strong`. Y ese día, cada mutante en una copia con
// `go test -overlay`: con el `border` de antes en reposo (en la caja y en tokenBorde),
// (221,223,224) en claro y (57,62,64) en oscuro, en reposo y al salir; con la caja entera
// de antes (`surface-raised` y `border`), (63,68,70) en oscuro; con solo tokenBorde en
// `border`, lo mismo al salir; y con la cifra sin nada que abrir cambiando igual que las
// otras, (130,137,139) y (113,118,120) con el puntero encima.
func TestLasTarjetasDeLaPortadaCambianDeBordeAlPasar(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema           string
		reposo, encima [3]uint32
	}{
		{"claro", [3]uint32{233, 235, 235}, [3]uint32{130, 137, 139}},
		{"oscuro", [3]uint32{47, 52, 54}, [3]uint32{113, 118, 120}},
	} {
		// La caja se repinta con el tema de la app, no con el `v` de la tarjeta.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		const ancho = 285
		cifra := func(al func()) func() (fyne.CanvasObject, float32) {
			return func() (fyne.CanvasObject, float32) {
				return tarjetaKPI(v, "Ventas", "4406,96 €", "Facturas", "", ui.InsigniaNeutra, ancho, al, nil)
			}
		}
		for _, tarjeta := range []struct {
			que    string
			hacer  func() (fyne.CanvasObject, float32)
			cambia bool
		}{
			{"la cifra del resumen", cifra(func() {}), true},
			{"el reciente", func() (fyne.CanvasObject, float32) {
				c := b.reciente(v, b.Modulos[1].Modelos[0], ancho)
				return c.o, c.alto
			}, true},
			{"la cifra sin nada que abrir", cifra(nil), false},
		} {
			for _, paso := range []struct {
				que    string
				mover  func(*PulsableCon)
				encima bool
			}{
				{"en reposo", func(*PulsableCon) {}, false},
				{"con el puntero encima", func(p *PulsableCon) { p.MouseIn(&desktop.MouseEvent{}) }, true},
				{"al salir", func(p *PulsableCon) { p.MouseIn(&desktop.MouseEvent{}); p.MouseOut() }, false},
			} {
				o, alto := tarjeta.hacer()
				p, ok := o.(*PulsableCon)
				if !ok || p.caja == nil {
					t.Fatalf("%s no lleva la caja de su fondo: %T", tarjeta.que, o)
				}
				img := sobreLienzo(v, o, fyne.NewSize(ancho, alto), func() { paso.mover(p) })
				quiero := caso.reposo
				if paso.encima && tarjeta.cambia {
					quiero = caso.encima
				}
				m := margenLienzo
				mirarPixeles(t, caso.tema+", "+tarjeta.que+" "+paso.que, img, []puntoColor{
					{"el borde", m, m + int(alto/2), quiero[0], quiero[1], quiero[2]},
				})
			}
		}
	}
}

// TestSinFacturaLasCifrasNoSePulsan: en ErpApp.tsx, ventas y cobros llevan
// TARJETA_PULSABLE solo con un modelo de factura (`modeloFactura && TARJETA_PULSABLE`) y
// el libro, siempre. Sin él, las dos no tienen nada que abrir, y por eso no cambian de
// borde al pasar (TestLasTarjetasDeLaPortadaCambianDeBordeAlPasar).
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay`) con el `abrirFactura` de antes, que
// era siempre una función y sin factura no hacía nada: las tres cifras se pulsan.
func TestSinFacturaLasCifrasNoSePulsan(t *testing.T) {
	pulsables := func(b *Bienvenida) []bool {
		o, _ := b.resumen(tema.Claro, 854)
		var out []bool
		recorrer(o, func(x fyne.CanvasObject) {
			if p, ok := x.(*PulsableCon); ok {
				out = append(out, p.AlPulsar != nil)
			}
		})
		return out
	}
	b := portadaArnes(t, 1280)
	if got := pulsables(b); len(got) != 3 || !got[0] || !got[1] || !got[2] {
		t.Errorf("con factura, se pulsan %v; tendrían que ser las tres", got)
	}
	var sin []Modulo
	for _, m := range b.Modulos {
		if m.Clave != "facturacion" {
			sin = append(sin, m)
		}
	}
	b.Modulos = sin
	if _, hay := b.ModeloFactura(); hay {
		t.Fatal("el arnés sigue teniendo un modelo de factura")
	}
	if got := pulsables(b); len(got) != 3 || got[0] || !got[1] || got[2] {
		t.Errorf("sin factura, se pulsan %v; tendría que ser solo el libro, la del medio", got)
	}
}

// TestSinFacturaLasCifrasNoEntranEnElTab: sin modelo de factura, la cifra de ventas y la de
// cobros no tienen nada que abrir, y en la web no son botones: `tarjetaPulsable(null)` no les
// da `role` ni `tabIndex` («sin modelo de facturas, sus KPI no fingen ser botones ni entran
// en el Tab», ErpApp.test.tsx). Aquí, el Tab se las salta, pedirles el foco no se lo da y se
// anuncian como texto; el libro, que siempre abre algo, sigue siendo un botón y una parada.
// Con factura, las tres lo son.
//
// VISTO EN ROJO (2026-12-14, con `go test -overlay`) con la cáscara de antes: el Tab se
// paraba en las tres, las tres se anunciaban como botón y las dos sin nada que abrir tomaban
// el foco al pedírselo. Y con dos mutantes: apagada solo para el foco (`Disabled` sin cambiar
// el rol), las dos se anuncian como botón; y con el rol arreglado pero enfocable, el Tab se
// sigue parando en ellas y siguen tomando el foco.
func TestSinFacturaLasCifrasNoEntranEnElTab(t *testing.T) {
	b := portadaArnes(t, 1280)
	mirar := func(que string, quiero []bool) {
		t.Helper()
		o, _ := b.resumen(tema.Claro, 854)
		var cifras []*PulsableCon
		recorrer(o, func(x fyne.CanvasObject) {
			if p, ok := x.(*PulsableCon); ok {
				cifras = append(cifras, p)
			}
		})
		if len(cifras) != len(quiero) {
			t.Fatalf("%s: el resumen tiene %d cifras y la prueba espera %d", que, len(cifras), len(quiero))
		}
		w := test.NewTempWindow(t, o)
		paradas := map[fyne.Focusable]int{}
		for range 4 * len(cifras) {
			w.Canvas().FocusNext()
			if f := w.Canvas().Focused(); f != nil {
				paradas[f]++
			}
		}
		for i, p := range cifras {
			if got := paradas[p] > 0; got != quiero[i] {
				t.Errorf("%s: la cifra %d (%s) es una parada del Tab: %v; en la web, %v", que, i+1, p.Nombre, got, quiero[i])
			}
			if got := p.AccessibilityRole() == fyne.AccessibleRoleButton; got != quiero[i] {
				t.Errorf("%s: la cifra %d (%s) se anuncia como %q; en la web es un botón: %v", que, i+1, p.Nombre, p.AccessibilityRole(), quiero[i])
			}
			if quiero[i] {
				continue
			}
			w.Canvas().Focus(p)
			if w.Canvas().Focused() == fyne.Focusable(p) {
				t.Errorf("%s: la cifra %d (%s) toma el foco al pedírselo, y no tiene nada que hacer con él", que, i+1, p.Nombre)
			}
		}
	}
	mirar("con factura", []bool{true, true, true})
	var sin []Modulo
	for _, m := range b.Modulos {
		if m.Clave != "facturacion" {
			sin = append(sin, m)
		}
	}
	b.Modulos = sin
	if _, hay := b.ModeloFactura(); hay {
		t.Fatal("el arnés sigue teniendo un modelo de factura")
	}
	mirar("sin factura", []bool{false, true, false})
}

// TestLasCifrasVanASuAvanceFijo: `tabular-nums` como la variante `tnum` de la fuente,
// cada cifra centrada en su celda de 0,625 em. «2026» a text-sm13/500: Chromium
// medidas-vistas-extra-final.json, obligaciones-guia-calculo854, devuelve
// width40.5625 con padding0px4px: texto interior32.5625 y «1111» mide lo mismo que «8888».
//
// VISTO EN ROJO (frontal, 2026-09-23): con cada cifra a su avance propio, «1111» mide
// menos que «8888» y los importes del banco no quedan en columna.
func TestLasCifrasVanASuAvanceFijo(t *testing.T) {
	negro := color.NRGBA{A: 255}
	o, w := textoTabular("2026", tema.TextoSM, ui.Medio, negro)
	cerca(t, "el año con cifras tabulares", w, 31.2)
	_, unos := textoTabular("1111", tema.TextoSM, ui.Medio, negro)
	_, ochos := textoTabular("8888", tema.TextoSM, ui.Medio, negro)
	if unos != ochos {
		t.Errorf("«1111» mide %.2f y «8888» %.2f: las cifras no van a su avance fijo", unos, ochos)
	}
	c, ok := o.(*fyne.Container)
	if !ok || len(c.Objects) != 4 {
		t.Fatalf("«2026» tendría que ir en cuatro cifras colocadas: %T", o)
	}
	c.Resize(fyne.NewSize(w, tema.TextoSM.Linea))
	celda := CifraTabular * tema.TextoSM.Tam
	for i, x := range c.Objects {
		d := x.(*canvas.Text)
		quiero := float32(i)*celda + (celda-ui.Medir(d.Text, tema.TextoSM, ui.Medio).Width)/2
		cerca(t, "la cifra "+d.Text, d.Position().X, quiero)
	}
}

// TestUnAreaApagadaVaEnteraAlOchentaPorCiento: `opacity-80` de la tarjeta, que en la web
// atenúa también la insignia, los modelos y el botón. Los PUNTOS son los de Chromium,
// area-apagada-278.json (2026-10-04): Card real aislado a278×177 sobre el fondo
// de la página, CSS1Compat, raíz16 y Figtree; cada uno sale de su rectángulo DOM. El
// borde de la tarjeta (0,88) y el filete del pie (100,115) son de la misma tarjeta.
//
// El RELLENO de la apagada es `surface`, como el de la encendida: Card.tsx pone
// `bg-surface` y el `bg-bg-subtle/50` que le suma ErpApp.tsx pierde, porque la hoja
// construida (`astro build` del ERP) emite `.bg-surface` después en la capa de
// utilidades. Medido en Chromium (2026-12-13) con esa hoja y el colors.css de la suite,
// la tarjeta de ErpApp.tsx con Card, Badge y Button reales, en un `.erp-main` bajo
// `data-cromo="papel"`, a deviceScaleFactor 1: estilo calculado rgb(255, 255, 255) con
// opacity 0,8, y los píxeles «Chromium» de abajo.
//
// Los COLORES son esa composición rehecha a mano, sin pasar por el renderer nativo:
// source-over en sRGB, canal a canal, redondeando solo al final, y cada capa al 80 %
// sobre el lienzo `bg` (lo que hay detrás de la tarjeta). El borde y el filete van sobre
// el relleno de la tarjeta, y el del botón sobre su superficie, antes de la opacidad del
// grupo. Chromium compone la capa del `opacity` en 8 bits y se queda a un nivel en
// algún canal; la tolerancia (4 en la suma de los tres) lo absorbe.
//
// Claro: lienzo #f5f7f8, surface #ffffff, bg-subtle #eceeef, tinta (15,29,32).
//
//	tarjeta   surface·0,8 + lienzo·0,2 = (253 253,4 253,6) → (253,253,254); Chromium (253,253,253)
//	borde     border-subtle .09 sobre surface = (233,4 234,66 234,93);
//	          al 80 % (235,72 237,13 237,54) → (236,237,238); Chromium (235,237,237)
//	modelo    `bg/50` sobre surface = (250 251 251,5);
//	          al 80 % (249 250,2 250,8) → (249,250,251); Chromium (249,250,250)
//	botón     secundario de contorno: surface, como la tarjeta → (253,253,254)
//	          border-strong .52 sobre surface = (130,2 137,48 139,04);
//	          al 80 % (153,16 159,38 160,83) → (153,159,161); Chromium (152,158,160)
//	insignia  bg-subtle al 80 % = (237,8 239,8 240,8) → (238,240,241); Chromium (237,239,240)
//
// Oscuro: lienzo #161b1d, surface #1d2224, bg-subtle #2a2f31, tinta (229,235,236).
//
//	tarjeta   surface al 80 % = (27,6 32,6 34,6) → (28,33,35); Chromium (27,32,34)
//	borde     border-subtle .09 sobre surface = (47 52,09 54);
//	          al 80 % (42 47,07 49) → (42,47,49); Chromium (42,46,48)
//	modelo    `bg/50` sobre surface = (25,5 30,5 32,5);
//	          al 80 % (24,8 29,8 31,8) → (25,30,32); Chromium (24,30,32)
//	botón     surface → (28,33,35); border-strong .42 sobre surface = (113 118,42 120);
//	          al 80 % (94,8 100,14 101,8) → (95,100,102); Chromium (94,99,101)
//	insignia  bg-subtle al 80 % = (38 43 45) → (38,43,45); Chromium (38,43,45)
//
// La tarjeta, el borde, el filete y el modelo son los que dependen del relleno: con el
// `card-blue` que tuvo, se van a 16 o más niveles en los dos temas.
//
// VISTO EN ROJO con el relleno `card-blue`: en claro la tarjeta pinta (235,241,254), el
// modelo (240,244,250) y el borde y el filete (219,225,238); en oscuro, (24,38,65),
// (28,51,110) y (39,52,76).
func TestUnAreaApagadaVaEnteraAlOchentaPorCiento(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	type punto struct {
		que     string
		x, y    int
		r, g, b uint32
	}
	for _, caso := range []struct {
		tema   string
		puntos []punto
	}{
		{"claro", []punto{
			{"el fondo de la tarjeta", 2, 88, 253, 253, 254},
			{"el borde de la tarjeta", 0, 88, 236, 237, 238},
			{"el filete del pie", 100, 115, 236, 237, 238},
			{"el fondo del modelo", 20, 85, 249, 250, 251},
			{"el borde del botón", 219, 159, 153, 159, 161},
			{"el fondo del botón", 182, 144, 253, 253, 254},
			// Cuatro píxeles antes del borde derecho, en el centro vertical y fuera del texto.
			{"el fondo de la insignia", 257, 27, 238, 240, 241},
		}},
		{"oscuro", []punto{
			{"el fondo de la tarjeta", 2, 88, 28, 33, 35},
			{"el borde de la tarjeta", 0, 88, 42, 47, 49},
			{"el filete del pie", 100, 115, 42, 47, 49},
			{"el fondo del modelo", 20, 85, 25, 30, 32},
			{"el borde del botón", 219, 159, 95, 100, 102},
			{"el fondo del botón", 182, 144, 28, 33, 35},
			{"el fondo de la insignia", 257, 27, 38, 43, 45},
		}},
	} {
		// El modelo, el botón y la insignia se pintan con el tema de la app, no con el
		// `v` que recibe la tarjeta: sin elegirlo, el oscuro saldría con ellos en claro.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		c := b.tarjeta(v, b.Modulos[0], 278)
		w := test.NewWindow(c.o)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(278, c.alto))
		img := w.Canvas().Capture()
		w.Close()
		for _, p := range caso.puntos {
			r, g, bl, _ := img.At(p.x, p.y).RGBA()
			if dif(r>>8, p.r)+dif(g>>8, p.g)+dif(bl>>8, p.b) > 4 {
				t.Errorf("%s: %s pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, p.que, r>>8, g>>8, bl>>8, p.r, p.g, p.b)
			}
		}
	}
}

// TestLosModelosLlevanSuBorde: el botón de cada modelo lleva `border` con el área
// encendida (`border-border`) y apagada (`border-border-subtle`), y el navegador lo pinta
// sobre el fondo del propio botón: `bg` encendida; apagada, `bg/50` sobre el `surface`
// de la tarjeta, y todo al 80 %. El punto (17,85) es su canto izquierdo a media altura:
// el borde de la tarjeta y su `p-4` lo dejan en x=17, y el botón va de y=71 a y=98, en
// Chromium (tarjeta de ErpApp.tsx con la hoja construida del ERP, deviceScaleFactor 1)
// igual que en TestUnAreaApagadaVaEnteraAlOchentaPorCiento.
//
// La cuenta, source-over en sRGB canal a canal y redondeando al final; tinta
// (15,29,32) en claro y (229,235,236) en oscuro:
//
//	encendida, claro   border .14 sobre bg #f5f7f8 = (212,8 216,48 217,76) → (213,216,218); Chromium (212,216,218)
//	encendida, oscuro  border .14 sobre bg #161b1d = (50,98 56,12 57,98) → (51,56,58); Chromium (50,56,57)
//	apagada, claro     `bg/50` sobre surface = (250 251 251,5); border-subtle .09 encima =
//	                   (228,85 231,02 231,75); al 80 % sobre bg (232,08 234,22 235) → (232,234,235);
//	                   Chromium (231,234,234)
//	apagada, oscuro    `bg/50` sobre surface = (25,5 30,5 32,5); border-subtle .09 encima =
//	                   (43,82 48,91 50,82); al 80 % sobre bg (39,45 44,52 46,45) → (39,45,46);
//	                   Chromium (39,43,45)
//
// VISTO EN ROJO con la caja del modelo construida sin borde: `Pintar` no lo añade después
// y el canto sale del relleno, (245,247,248) y (249,250,250) en claro, (22,27,29) y
// (24,29,31) en oscuro.
func TestLosModelosLlevanSuBorde(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema, area string
		modulo     int
		r, g, b    uint32
	}{
		{"claro", "encendida", 1, 213, 216, 218},
		{"oscuro", "encendida", 1, 51, 56, 58},
		{"claro", "apagada", 0, 232, 234, 235},
		{"oscuro", "apagada", 0, 39, 45, 46},
	} {
		// El modelo se pinta con el tema de la app, no con el `v` de la tarjeta.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		c := b.tarjeta(v, b.Modulos[caso.modulo], 278)
		w := test.NewWindow(c.o)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(278, c.alto))
		img := w.Canvas().Capture()
		w.Close()
		r, g, bl, _ := img.At(17, 85).RGBA()
		if dif(r>>8, caso.r)+dif(g>>8, caso.g)+dif(bl>>8, caso.b) > 4 {
			t.Errorf("%s, %s: el borde del modelo pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, caso.area, r>>8, g>>8, bl>>8, caso.r, caso.g, caso.b)
		}
	}
}

// TestLaCasillaDeLaTablaEsLaDelNavegador: la del ERP es el `<input type="checkbox">` de
// Chromium (13×13), no la `Checkbox` de la suite (14). Píxeles de la web, tabla de
// facturas del arnés en claro (2026-09-24), relativos a la esquina de la casilla.
//
// VISTO EN ROJO (frontal, 2026-09-24): con el primario de la suite en vez del azul del
// navegador, la marcada sale (26, 53, 65) y no (0, 117, 255).
func TestLaCasillaDeLaTablaEsLaDelNavegador(t *testing.T) {
	pintar := func(marcada bool) image.Image {
		c := NuevaCasillaNativa("Ferretería Lobo", marcada, func() {})
		w := test.NewWindow(c)
		defer w.Close()
		w.SetPadded(false)
		w.Resize(c.MinSize())
		if s := c.MinSize(); s.Width != 13 || s.Height != 13 {
			t.Errorf("la casilla mide %v; la del navegador 13×13", s)
		}
		return w.Canvas().Capture()
	}
	mirar := func(que string, img image.Image, x, y int, r, g, b uint32) {
		t.Helper()
		cr, cg, cb, _ := img.At(x, y).RGBA()
		if dif(cr>>8, r)+dif(cg>>8, g)+dif(cb>>8, b) > 6 {
			t.Errorf("%s en (%d, %d) pinta (%d,%d,%d); la web (%d,%d,%d)", que, x, y, cr>>8, cg>>8, cb>>8, r, g, b)
		}
	}
	m := pintar(true)
	mirar("el relleno de la marcada", m, 1, 5, 0, 117, 255)
	mirar("el relleno de la marcada", m, 11, 11, 0, 117, 255)
	for _, p := range [][2]int{{9, 3}, {3, 7}, {6, 7}, {4, 8}, {5, 8}} {
		mirar("el tic", m, p[0], p[1], 255, 255, 255)
	}
	vacia := pintar(false)
	mirar("el borde de la vacía", vacia, 0, 6, 0x76, 0x76, 0x76)
	mirar("el borde de la vacía", vacia, 6, 0, 0x76, 0x76, 0x76)
	mirar("el fondo de la vacía", vacia, 6, 6, 255, 255, 255)
}

// TestLaCasillaSeCentraEnUnaFilaAlta: las celdas de la tabla van con `vertical-align:
// middle`, también la de la casilla. En una fila que crece porque una celda parte de
// línea (un cliente largo, la referencia en una tabla estrecha), la casilla bajaba
// con el centro en la web y en Fyne se quedaba arriba, a la altura de una fila de una
// línea, mientras el texto de al lado se centraba.
//
// Visto en ROJO el 2026-12-22: en una fila de 84 la casilla seguía en y = 12,38.
func TestLaCasillaSeCentraEnUnaFilaAlta(t *testing.T) {
	casilla := NuevaCasillaNativa("Ferretería Lobo", false, func() {})
	lay := &filaCeldas{anchos: []float32{40, 200}, casilla: casilla, casillaY: filaCasillaY}
	for _, alto := range []float32{AltoFilaERP, AltoFilaERP + 40} {
		lay.Layout(nil, fyne.NewSize(240, alto))
		if got, want := casilla.Position().Y, filaCasillaY+(alto-AltoFilaERP)/2; got != want {
			t.Errorf("en una fila de %v la casilla está en y = %v; centrada como la web, %v", alto, got, want)
		}
	}
	// La cabecera es más baja que una fila y no crece: su casilla no se mueve.
	cab := &filaCeldas{anchos: []float32{40, 200}, casilla: casilla, casillaY: cabeceraCasillaY}
	cab.Layout(nil, fyne.NewSize(240, AltoCabeceraERP))
	if got := casilla.Position().Y; got != cabeceraCasillaY {
		t.Errorf("la casilla de la cabecera está en y = %v; en la web %v", got, cabeceraCasillaY)
	}
}

// En una tableta la tabla se marca y se ordena con el dedo: la casilla y las cabeceras cogen
// 44 alrededor sin moverse de donde se ven.
func TestConElDedoLaTablaDaSitioParaPulsar(t *testing.T) {
	colocar := func() (casilla *CasillaNativa, orden *BotonOrden) {
		casilla, orden = NuevaCasillaNativa("Todas", false, func() {}), NuevoBotonOrden("Cliente", true, true, func() {})
		lay := &filaCeldas{
			anchos: []float32{40, 200}, casilla: casilla, casillaY: cabeceraCasillaY,
			piezas: []piezaEn{{obj: orden, col: 1, alto: tema.TextoXS.Linea}},
		}
		lay.Layout(nil, fyne.NewSize(240, AltoCabeceraERP))
		return casilla, orden
	}
	centro := func(o fyne.CanvasObject) fyne.Position {
		return o.Position().AddXY(o.Size().Width/2, o.Size().Height/2)
	}
	casilla, orden := colocar()
	if casilla.Size().Width != LadoCasillaNativa || orden.Size().Height != tema.TextoXS.Linea {
		t.Fatalf("con ratón miden %v y %v", casilla.Size(), orden.Size())
	}
	defer ui.TactilDePrueba(true)()
	conDedo, ordenDedo := colocar()
	if s := conDedo.Size(); s.Width < 44 || s.Height < 44 || ordenDedo.Size().Height < 44 {
		t.Errorf("con el dedo miden %v y %v", s, ordenDedo.Size())
	}
	if centro(conDedo) != centro(casilla) || centro(ordenDedo) != centro(orden) {
		t.Errorf("se mueven: %v y %v, de %v y %v", centro(conDedo), centro(ordenDedo), centro(casilla), centro(orden))
	}
	rotulo := test.WidgetRenderer(ordenDedo).(*ordenRenderer).flecha
	if y := rotulo.Position().Y; y <= 0 || y >= 44/2 {
		t.Errorf("la flecha está en %v", y)
	}
}

// TestConElDedoElBuscadorDeLaListaMideComoSusBotones: en el teléfono, la barra de la
// lista pone el buscador al lado de «Descargar» y «Nuevo», que con el dedo miden 44
// (`pointer-coarse:min-h-[max(44px,2.75rem)]`). El buscador se quedaba en 32 y la fila
// tenía dos alturas; en la web el `<input>` hecho a mano tampoco llevaba el suelo.
//
// Visto en ROJO el 2026-12-22: 32 con el dedo.
func TestConElDedoElBuscadorDeLaListaMideComoSusBotones(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	l := NuevaLista(traductor(t))
	if got, want := l.buscador.MinSize().Height, ui.SueloTactil(0); got != want {
		t.Errorf("con el dedo el buscador mide %v; los botones de al lado, %v", got, want)
	}
	restaurar := ui.TactilDePrueba(false)
	defer restaurar()
	if got, want := l.buscador.MinSize().Height, CampoBuscadorLista.Texto.Linea+2*CampoBuscadorLista.MargenY+2*tema.Borde; got != want {
		t.Errorf("con el ratón el buscador mide %v; el `py-1.5 text-sm` de la web, %v", got, want)
	}
}
