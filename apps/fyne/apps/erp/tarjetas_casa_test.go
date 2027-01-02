// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # La tarjeta de la casa en el ERP: `.sytue-card` y lo que le gana (2026-12-13)
//
// Card.tsx dejó de poner sus colores como utilidades (`border-border-subtle bg-surface
// text-text`) y los lleva en `.sytue-card`, en `@layer components` de styles.css. Desde
// ahí CEDEN ante cualquier utilidad de quien llama. Antes la hoja emitía `.bg-surface`
// después de `.bg-selected`, y `.border-border-subtle` después de `.border-border`, así
// que esos colores pedidos no se pintaban. En el ERP eso cambia dos cosas: la tarjeta
// elegida de la vista de tarjetas por fin va teñida, y las áreas de la portada se
// quedaron con los colores del Card porque ErpApp.tsx les quitó los que no se veían.
//
// Los valores «Chromium» se midieron con la hoja del ERP compilada con este árbol
// (`tailwindcss -i src/styles/app.css`, v4.3.3), Card con su cadena de clases real, en un
// `.erp-main` bajo `data-cromo="papel"`, a deviceScaleFactor 1, con `:hover` forzado por
// DevTools y el puntero declarado (`hover: hover`; sin él la variante no se aplica).
//
// Los ESPERADOS son la cuenta a mano desde colors.css, source-over en sRGB, canal a
// canal, redondeando solo al final: x + α·(tinta − x). Chromium compone en 8 bits y se
// queda a uno o dos niveles en algún canal; la tolerancia (4 en la suma de los tres) es
// la de huecos_test.go.
//
// Claro: bg #f5f7f8, surface #ffffff, tinta de los bordes (15,29,32) a .09 (subtle),
// .14 (border) y .52 (strong), primary #0f7680 y selected, el primary-600 al 16 %:
// rgba(15,118,128,.16).
// Oscuro: bg #161b1d, surface #1d2224, tinta (229,235,236) a .09, .14 y .42, primary
// #3cc4cc y selected rgba(60,196,204,.16).
// Sombra `xs` (theme.css, la misma en los dos temas): 0 1px 2px rgba(14,26,20,.04).
// En los dos temas: warning #8a5d0c, opaco. El panel de un diálogo, `panel-surface`:
// #ffffff en claro y #24292b en oscuro.
//
// Las tarjetas de la portada, la tabla del informe y la caja del contacto del asistente se
// midieron el 2026-12-13 con Chromium 158 sin ventana: Card, Badge, Button y Table del
// dist de @sytue/ui pintados con preact-render-to-string y las cadenas de clases de
// ErpApp.tsx, Esqueletos.tsx, FacturacionMes.tsx, Cartera.tsx, SytueIA.tsx y
// AsistenteFacturas.tsx, sobre la misma hoja y en el mismo `.erp-main`, con el puntero
// movido de verdad sobre las tarjetas que cambian al pasar. Las cuentas, como arriba,
// guardan el alfa en un byte (.09 → 23/255, .14 → 36/255, .42 → 107/255, .52 → 133/255,
// .04 → 10/255, el /40 de `border-primary/40` → 102/255): en estos colores redondea a lo
// mismo que el alfa exacto.

// puntoColor es un punto con su color esperado.
type puntoColor struct {
	que     string
	x, y    int
	r, g, b uint32
}

// mirarPixeles compara cada punto con la tolerancia de huecos_test.go.
func mirarPixeles(t *testing.T, caso string, img image.Image, ps []puntoColor) {
	t.Helper()
	for _, p := range ps {
		r, g, bl, _ := img.At(p.x, p.y).RGBA()
		if dif(r>>8, p.r)+dif(g>>8, p.g)+dif(bl>>8, p.b) > 4 {
			t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso, p.que, p.x, p.y, r>>8, g>>8, bl>>8, p.r, p.g, p.b)
		}
	}
}

// margenLienzo es lo que la tarjeta queda separada del borde de la ventana: deja
// ver su sombra, que se sale por debajo.
const margenLienzo = 20

// sobreLienzo pinta `o` de `tam` a margenLienzo del canto, sobre el `bg` de la hoja
// (`.erp-main`), que es lo que tienen detrás las dos rejillas de tarjetas.
func sobreLienzo(v tema.Variante, o fyne.CanvasObject, tam fyne.Size, antes func()) image.Image {
	return sobreFondo(v, "bg", o, tam, antes)
}

// sobreFondo es sobreLienzo sobre otro fondo: el `panel-surface` de un diálogo.
func sobreFondo(v tema.Variante, fondo string, o fyne.CanvasObject, tam fyne.Size, antes func()) image.Image {
	m := float32(margenLienzo)
	todo := fyne.NewSize(tam.Width+2*m, tam.Height+2*m)
	lienzo := canvas.NewRectangle(tema.Color(fondo, v))
	lienzo.Resize(todo)
	o.Move(fyne.NewPos(m, m))
	o.Resize(tam)
	w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{lienzo, o}})
	defer w.Close()
	w.SetPadded(false)
	w.Resize(todo)
	if antes != nil {
		antes()
	}
	return w.Canvas().Capture()
}

// hondura es cuánto oscurece la sombra el lienzo en un punto, sumando los tres canales.
func hondura(img image.Image, x, y int, lienzo [3]uint32) int {
	r, g, b, _ := img.At(x, y).RGBA()
	return int(lienzo[0]+lienzo[1]+lienzo[2]) - int(r>>8+g>>8+b>>8)
}

// TestLasAreasLlevanElBordeYLaSombraDelCard: encendida o apagada, un área de la portada
// es el Card de la casa. ErpApp.tsx le pasa solo `shadow-xs` (encendida) u `opacity-80`
// (apagada): el borde es el `border-subtle` de `.sytue-card` compuesto sobre su propio
// `surface`, y la sombra, la `xs` del Card en las dos. En la apagada, además, la
// `opacity-80` atenúa la sombra con todo lo demás (sombraDelGrupo).
//
// El borde se mira a media altura del canto izquierdo, (0,88) de la tarjeta, como en
// TestUnAreaApagadaVaEnteraAlOchentaPorCiento. La sombra, en la primera fila de debajo
// de la tarjeta, en mitad del ancho: la capa es la tarjeta bajada 1 px y desenfocada con
// σ = 2/2 = 1, así que el centro de esa fila (0,5 bajo el canto) queda 0,5 DENTRO del
// canto de la sombra, con una cobertura Φ(0,5) = 0,6915: alfa .04 · .6915 = .02766.
//
//	borde, claro    .09 sobre surface: 255 − .09·(240,226,223) = (233,4 234,66 234,93)
//	                → (233,235,235); Chromium (233,235,235)
//	borde, oscuro   (29,34,36) + .09·(200,201,200) = (47 52,09 54) → (47,52,54);
//	                Chromium (47,51,53)
//	sombra, claro   bg − .02766·(231,221,228) = (238,61 240,89 241,69) → (239,241,242);
//	                Chromium (238,240,241)
//	   apagada      al 80 %, .02213: bg − (5,11 4,89 5,05) = (239,89 242,11 242,95)
//	                → (240,242,243); Chromium (240,242,243)
//	sombra, oscuro  bg − .02766·(8,1,9) = (21,78 26,97 28,75) → (22,27,29); Chromium
//	                (21,26,28). La `xs` en oscuro no se ve: es tinta verdosa al 4 % sobre
//	                grafito. Lo que se ve es que NO es la `sm` (negro al 40 y al 30 %).
//	   apagada      (21,82 26,98 28,80) → (22,27,29); Chromium (21,26,28)
//
// Que la apagada va atenuada se ve solo en claro y por poco: en la fila de debajo la
// sombra de la encendida oscurece el lienzo 18,81 niveles sumando los tres canales
// (6,39 + 6,11 + 6,31) y la de la apagada 15,05 (el 80 %), 3,76 menos, que cabe en la
// tolerancia. Por eso se compara la una con la otra: la apagada tiene que quedarse al
// menos dos niveles por debajo. Chromium: 7 + 7 + 7 = 21 contra 5 + 5 + 5 = 15.
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`): con el
// borde `border` de antes en la encendida, (221,223,224) en claro y (57,62,64) en oscuro.
// Con la `sm` sin atenuar de antes en la apagada, su sombra sale (225,228,229) en claro y
// (13,16,17) en oscuro, y oscurece 58 contra 18. Con la `xs` sin atenuar, la apagada
// oscurece lo mismo que la encendida: 18 contra 18.
func TestLasAreasLlevanElBordeYLaSombraDelCard(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                 string
		borde, sombra, apag  [3]uint32
		lienzo               [3]uint32
		compararAtenuamiento bool
	}{
		{"claro", [3]uint32{233, 235, 235}, [3]uint32{239, 241, 242}, [3]uint32{240, 242, 243}, [3]uint32{245, 247, 248}, true},
		{"oscuro", [3]uint32{47, 52, 54}, [3]uint32{22, 27, 29}, [3]uint32{22, 27, 29}, [3]uint32{22, 27, 29}, false},
	} {
		// Los modelos y el botón se pintan con el tema de la app, no con el `v` de la
		// tarjeta: sin elegirlo, el oscuro saldría a medias.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		const ancho = 278
		m := margenLienzo
		var honduras [2]int
		for i, area := range []struct {
			que    string
			modulo int
			sombra [3]uint32
		}{
			{"encendida", 1, caso.sombra},
			{"apagada", 0, caso.apag},
		} {
			c := b.tarjeta(v, b.Modulos[area.modulo], ancho)
			img := sobreLienzo(v, c.o, fyne.NewSize(ancho, c.alto), nil)
			// La primera fila ENTERA bajo la tarjeta, aunque su alto no fuera entero.
			debajo := m + int(math.Ceil(float64(c.alto)))
			ps := []puntoColor{{"la sombra", m + ancho/2, debajo, area.sombra[0], area.sombra[1], area.sombra[2]}}
			if area.modulo == 1 {
				ps = append(ps, puntoColor{"el borde", m, m + 88, caso.borde[0], caso.borde[1], caso.borde[2]})
			}
			mirarPixeles(t, caso.tema+", "+area.que, img, ps)
			honduras[i] = hondura(img, m+ancho/2, debajo, caso.lienzo)
		}
		if caso.compararAtenuamiento && honduras[0]-honduras[1] < 2 {
			t.Errorf("%s: la sombra de la apagada oscurece %d y la de la encendida %d; al 80 %% tendría que quedarse unos 4 por debajo", caso.tema, honduras[1], honduras[0])
		}
	}
}

// TestObligacionesEsLaTarjetaDeLaCasa: la tarjeta de Obligaciones, encima de las áreas, es
// `Card` con `shadow-xs` y nada más (ErpApp.tsx), así que pinta lo de `.sytue-card`: el
// `surface` y el `border-subtle`, con la `xs`. Igual que un área encendida, y por eso la
// cuenta es la de TestLasAreasLlevanElBordeYLaSombraDelCard. Puntos, a 854 de ancho (la
// fila de `sm:`, 76 de alto): el relleno a 5 del canto izquierdo y el canto, a media
// altura, y la sombra en la primera fila de debajo, en mitad del ancho.
//
// Medido en Chromium (2026-12-13) con la hoja del ERP de `astro build` de este árbol, Card
// y Button reales en un `.erp-main` bajo `data-cromo="papel"`, deviceScaleFactor 1:
//
//	claro    relleno surface (255,255,255); Chromium (255,255,255)
//	         borde .09 sobre surface → (233,235,235); Chromium (233,235,235)
//	         sombra (239,241,242); Chromium (238,240,241)
//	oscuro   relleno surface #1d2224 = (29,34,36); Chromium (29,34,36)
//	         borde → (47,52,54); Chromium (47,51,53)
//	         sombra (22,27,29); Chromium (21,26,28)
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay`) con la caja de antes, `surface-raised`
// y `border`: en claro el borde sale (221,223,224); en oscuro el relleno (36,41,43), el
// `surface-raised` #24292b, y el borde (63,68,70), compuesto sobre él.
func TestObligacionesEsLaTarjetaDeLaCasa(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                   string
		relleno, borde, sombra [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{233, 235, 235}, [3]uint32{239, 241, 242}},
		{"oscuro", [3]uint32{29, 34, 36}, [3]uint32{47, 52, 54}, [3]uint32{22, 27, 29}},
	} {
		// La insignia y el botón se pintan con el tema de la app, no con el `v` de la tarjeta.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		const ancho = 854
		o, alto := portadaArnes(t, 1280).siempreActiva(v, ancho)
		img := sobreLienzo(v, o, fyne.NewSize(ancho, alto), nil)
		m := margenLienzo
		medio := m + int(alto/2)
		debajo := m + int(math.Ceil(float64(alto)))
		mirarPixeles(t, caso.tema, img, []puntoColor{
			{"el relleno", m + 5, medio, caso.relleno[0], caso.relleno[1], caso.relleno[2]},
			{"el borde", m, medio, caso.borde[0], caso.borde[1], caso.borde[2]},
			{"la sombra", m + ancho/2, debajo, caso.sombra[0], caso.sombra[1], caso.sombra[2]},
		})
	}
}

// TestLaTarjetaDeRegistroPintaSuEstado: la tarjeta de la vista de tarjetas es `Card` con
// `hover:border-border-strong` y, elegida, `border-primary bg-selected`. En reposo pinta
// lo del Card (`surface` y `border-subtle`); con el puntero, el borde `border-strong`;
// elegida, el tinte y el borde primario, y elegida con el puntero, `border-strong`: la
// variante `hover:` va detrás en la hoja y gana también a `border-primary`.
//
// El tinte es translúcido y SUSTITUYE al `surface` del Card, así que lo que se ve es
// `selected` sobre lo que hay detrás de la tarjeta, el `bg` de `.erp-main`; el borde y el
// filete del pie (`border-border border-t`) se componen sobre ese tinte. Puntos, sobre una
// tarjeta de 278×197 (tres campos): el canto izquierdo y el relleno a 40 de arriba, el
// filete en su fila, en mitad del ancho, y la sombra en la primera fila de debajo (la
// cuenta de la sombra, en TestLasAreasLlevanElBordeYLaSombraDelCard).
//
// Claro, tinte: bg + .16·(primary − bg) = (245,247,248) − .16·(230,129,120)
// = (208,2 226,36 228,8):
//
//	reposo    relleno surface (255,255,255); Chromium (255,255,255)
//	          borde .09 sobre surface (233,4 234,66 234,93) → (233,235,235); Chromium igual
//	          filete .14 sobre surface: 255 − .14·(240,226,223) = (221,4 223,36 223,78)
//	          → (221,223,224); Chromium (221,223,224)
//	encima    borde .52 sobre surface: 255 − .52·(240,226,223) = (130,2 137,48 139,04)
//	          → (130,137,139); Chromium (130,137,139)
//	elegida   relleno → (208,226,229); Chromium (207,226,229)
//	          borde primary (15,118,128); Chromium (15,118,128)
//	          filete .14 sobre el tinte: x − .14·(x − tinta) = (208,2 − 27,05 226,36 − 27,63
//	          228,8 − 27,55) = (181,15 198,73 201,25) → (181,199,201); Chromium (179,198,201)
//	elegida   borde .52 sobre el tinte: (208,2 − 100,46 226,36 − 102,63 228,8 − 102,34)
//	+ encima  = (107,74 123,73 126,46) → (108,124,126); Chromium (107,124,127)
//	sombra    (239,241,242); Chromium (238,240,241)
//
// Oscuro, tinte: (22,27,29) + .16·(38,169,175) = (28,08 54,04 57):
//
//	reposo    relleno surface (29,34,36); Chromium (29,34,36)
//	          borde (29,34,36) + .09·(200,201,200) = (47 52,09 54) → (47,52,54); Chromium (47,51,53)
//	          filete + .14·(200,201,200) = (57 62,14 64) → (57,62,64); Chromium (56,62,63)
//	encima    borde + .42·(200,201,200) = (113 118,42 120) → (113,118,120); Chromium (112,118,119)
//	elegida   relleno → (28,54,57); Chromium (28,54,57)
//	          borde primary (60,196,204); Chromium (60,196,204)
//	          filete x + .14·(tinta − x) = (28,08 + 28,13 54,04 + 25,33 57 + 25,06)
//	          = (56,21 79,37 82,06) → (56,79,82); Chromium (56,79,81)
//	elegida   borde x + .42·(200,92 180,96 179) = (112,47 130,04 132,18) → (112,130,132);
//	+ encima  Chromium (111,130,132)
//	sombra    (22,27,29), la del lienzo; Chromium (21,26,28)
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`): con el
// borde `border` de antes en reposo, (221,223,224) y (57,62,64). Sin pasarle la marca a
// la tarjeta, como estaba, la elegida sale como en reposo: (255,255,255) con borde
// (233,235,235) en claro. Con el tinte sobre `surface` y no sobre `bg`, el relleno sale
// (216,233,235) y (34,60,63). Con el filete del pie siempre sobre `surface`,
// (221,223,224) y (57,62,64) en la elegida. Con la elegida ganando al puntero, el
// primario en «elegida y encima»; sin mirar el puntero, el borde de reposo en «encima».
// Sin la sombra, el lienzo (245,247,248) debajo de la tarjeta en claro.
func TestLaTarjetaDeRegistroPintaSuEstado(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	type estado struct {
		que             string
		elegida, encima bool
		relleno, borde  [3]uint32
		filete          [3]uint32
	}
	for _, caso := range []struct {
		tema    string
		sombra  [3]uint32
		estados []estado
	}{
		{"claro", [3]uint32{239, 241, 242}, []estado{
			{"reposo", false, false, [3]uint32{255, 255, 255}, [3]uint32{233, 235, 235}, [3]uint32{221, 223, 224}},
			{"encima", false, true, [3]uint32{255, 255, 255}, [3]uint32{130, 137, 139}, [3]uint32{221, 223, 224}},
			{"elegida", true, false, [3]uint32{208, 226, 229}, [3]uint32{15, 118, 128}, [3]uint32{181, 199, 201}},
			{"elegida y encima", true, true, [3]uint32{208, 226, 229}, [3]uint32{108, 124, 126}, [3]uint32{181, 199, 201}},
		}},
		{"oscuro", [3]uint32{22, 27, 29}, []estado{
			{"reposo", false, false, [3]uint32{29, 34, 36}, [3]uint32{47, 52, 54}, [3]uint32{57, 62, 64}},
			{"encima", false, true, [3]uint32{29, 34, 36}, [3]uint32{113, 118, 120}, [3]uint32{57, 62, 64}},
			{"elegida", true, false, [3]uint32{28, 54, 57}, [3]uint32{60, 196, 204}, [3]uint32{56, 79, 82}},
			{"elegida y encima", true, true, [3]uint32{28, 54, 57}, [3]uint32{112, 130, 132}, [3]uint32{56, 79, 82}},
		}},
	} {
		// La caja de la tarjeta se pinta con el tema de la app, no con el `v` de la lista.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		l := NuevaLista(traductor(t))
		l.Modelo, l.Pagina, l.Fase = facturaArnes(), facturasArnes(), Exito
		l.AlDuplicar = func(Registro) {}
		r := l.Pagina.Registros[0]
		const ancho, alto = 278, 197
		m := margenLienzo
		filete := m + int(alto-tema.Borde-TarjetaRegP-ui.LadoIconoSM-TarjetaPiePT-tema.Borde)
		for _, e := range caso.estados {
			l.Marcadas = map[string]bool{r.ID: e.elegida}
			o := l.tarjeta(v, r)
			img := sobreLienzo(v, o, fyne.NewSize(ancho, alto), func() {
				if !e.encima {
					return
				}
				fondo, ok := o.(*fyne.Container).Objects[0].(*TarjetaReg)
				if !ok {
					t.Fatalf("la tarjeta no empieza por su fondo pulsable: %T", o.(*fyne.Container).Objects[0])
				}
				fondo.MouseIn(&desktop.MouseEvent{})
			})
			mirarPixeles(t, caso.tema+", "+e.que, img, []puntoColor{
				{"el relleno", m + 5, m + 40, e.relleno[0], e.relleno[1], e.relleno[2]},
				{"el borde", m, m + 40, e.borde[0], e.borde[1], e.borde[2]},
				{"el filete del pie", m + ancho/2, filete, e.filete[0], e.filete[1], e.filete[2]},
				{"la sombra", m + ancho/2, m + alto, caso.sombra[0], caso.sombra[1], caso.sombra[2]},
			})
		}
	}
}

// TestLaSombraDeLaTarjetaSigueASuTamano: la rejilla vuelve a medir las tarjetas cuando
// cambia el ancho de la ventana, y eso llega al renderer por su Layout, no por Refresh.
// La sombra tiene que crecer con la tarjeta: se pinta a 278×197, se estira a 278×240 y
// se mira la primera fila de debajo del canto NUEVO, en claro (la cuenta, en
// TestLasAreasLlevanElBordeYLaSombraDelCard): (239,241,242); Chromium (238,240,241).
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay`) sin ajustar la sombra en el Layout
// del renderer: se queda del tamaño de antes, tapada por el relleno, y debajo del canto
// nuevo asoma el lienzo, (245,247,248). TestLaTarjetaDeRegistroPintaSuEstado no lo ve:
// pinta cada tarjeta una sola vez y ya a su tamaño.
func TestLaSombraDeLaTarjetaSigueASuTamano(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("claro")
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Fase = facturaArnes(), facturasArnes(), Exito
	r := l.Pagina.Registros[0]
	const ancho, antes, despues = 278, 197, 240
	m := float32(margenLienzo)
	todo := fyne.NewSize(ancho+2*m, despues+2*m)
	lienzo := canvas.NewRectangle(tema.Color("bg", v))
	lienzo.Resize(todo)
	o := l.tarjeta(v, r)
	o.Move(fyne.NewPos(m, m))
	o.Resize(fyne.NewSize(ancho, antes))
	w := test.NewWindow(&fyne.Container{Objects: []fyne.CanvasObject{lienzo, o}})
	defer w.Close()
	w.SetPadded(false)
	w.Resize(todo)
	w.Canvas().Capture()
	o.Resize(fyne.NewSize(ancho, despues))
	mirarPixeles(t, "claro, estirada", w.Canvas().Capture(), []puntoColor{
		{"la sombra", margenLienzo + ancho/2, margenLienzo + despues, 239, 241, 242},
	})
}

// tarjetaEnLienzo es una tarjeta pintada sobre el lienzo con sus tres puntos: el relleno
// a 5 del canto izquierdo y el canto, los dos a media altura, y la sombra en la primera
// fila ENTERA de debajo, en mitad del ancho.
func tarjetaEnLienzo(t *testing.T, caso string, v tema.Variante, o fyne.CanvasObject, ancho, alto float32, relleno, borde, sombra [3]uint32) {
	t.Helper()
	img := sobreLienzo(v, o, fyne.NewSize(ancho, alto), nil)
	m := margenLienzo
	medio := m + int(alto/2)
	debajo := m + int(math.Ceil(float64(alto)))
	mirarPixeles(t, caso, img, []puntoColor{
		{"el relleno", m + 5, medio, relleno[0], relleno[1], relleno[2]},
		{"el borde", m, medio, borde[0], borde[1], borde[2]},
		{"la sombra", m + int(ancho/2), debajo, sombra[0], sombra[1], sombra[2]},
	})
}

// TestLosAvisosDeLaPortadaSonElCard: las cuatro tarjetas de arriba de la portada —las
// tareas y el banco de «esta semana», la de traer los datos y la del asistente del
// perfil— son `Card` (ErpApp.tsx ~4206-4252): el `surface` de `.sytue-card` y la
// `shadow-xs` del Card. Cambia el borde: las de esta semana le pasan `border-warning`, la
// del perfil `border-primary/40`, y las dos utilidades ganan al `border-subtle` de
// `.sytue-card`, que es el que lleva la de los datos. Puntos de tarjetaEnLienzo, sobre
// tarjetas de 600 (la fila de `sm:`): 74 de alto las de esta semana y 92 las otras dos,
// que llevan más texto.
//
// Medido en Chromium (2026-12-13; el método, arriba): estilo calculado
// `background-color` rgb(255,255,255) y rgb(29,34,36), `box-shadow` la `xs`, y los
// píxeles de abajo. La cuenta, a mano:
//
//	claro    relleno surface (255,255,255); Chromium (255,255,255)
//	         warning (138,93,12), opaco; Chromium (138,93,12)
//	         datos, .09 sobre surface: 255 − 23/255·(240,226,223) = (233,35 234,62 234,89)
//	         → (233,235,235); Chromium (233,235,235)
//	         perfil, primary (15,118,128) a 102/255 = .4 sobre surface: 255 − .4·(240,137,127)
//	         = (159 200,2 204,2) → (159,200,204); Chromium (159,200,204)
//	         sombra, la `xs` con σ = 1 en la fila de debajo, que cubre Φ(0,5) = ,6915:
//	         α = 10/255·,6915 = ,02712; bg − α·(bg − (14,26,20)) = (245,247,248) −
//	         ,02712·(231,221,228) = (238,74 241,01 241,82) → (239,241,242); Chromium
//	         (238,240,241)
//	oscuro   relleno surface (29,34,36); Chromium (29,34,36)
//	         warning (138,93,12); Chromium (138,93,12)
//	         datos, (29,34,36) + 23/255·(200,201,200) = (47,04 52,13 54,04) → (47,52,54);
//	         Chromium (47,51,53)
//	         perfil, (29,34,36) + .4·(31,162,168) = (41,4 98,8 103,2) → (41,99,103);
//	         Chromium (41,98,103)
//	         sombra, (22,27,29) − ,02712·(8,1,9) = (21,78 26,97 28,76) → (22,27,29);
//	         Chromium (21,26,28)
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`): con el
// relleno de antes (`surface-raised`), (36,41,43) en oscuro en las cuatro; con la
// `shadow-sm` de antes, la sombra (225,228,229) en claro y (13,16,17) en oscuro; con el
// `border` de antes en la de los datos, (221,223,224) y (57,62,64); y con el /40 del
// perfil compuesto sobre `surface-raised`, (46,103,107) en oscuro.
func TestLosAvisosDeLaPortadaSonElCard(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                 string
		relleno, sombra      [3]uint32
		aviso, datos, perfil [3]uint32
	}{
		{
			"claro",
			[3]uint32{255, 255, 255},
			[3]uint32{239, 241, 242},
			[3]uint32{138, 93, 12},
			[3]uint32{233, 235, 235},
			[3]uint32{159, 200, 204},
		},
		{
			"oscuro",
			[3]uint32{29, 34, 36},
			[3]uint32{22, 27, 29},
			[3]uint32{138, 93, 12},
			[3]uint32{47, 52, 54},
			[3]uint32{41, 99, 103},
		},
	} {
		// Los botones se pintan con el tema de la app, no con el `v` de la tarjeta.
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		b.SinJustificar, b.AlBanco = 2, func() {}
		b.AlImportar, b.PuedeImportar = func() {}, func() bool { return true }
		b.ConPerfil, b.AlConfigurar = false, func() {}
		const ancho = 600
		avisos := b.avisos(v, ancho)
		bordes := []struct {
			que   string
			borde [3]uint32
		}{{"las tareas", caso.aviso}, {"el banco", caso.aviso}, {"los datos", caso.datos}, {"el perfil", caso.perfil}}
		if len(avisos) != len(bordes) {
			t.Fatalf("%s: la portada lleva %d avisos y deberían ser %d", caso.tema, len(avisos), len(bordes))
		}
		for i, a := range avisos {
			tarjetaEnLienzo(t, caso.tema+", "+bordes[i].que, v, a.o, ancho, a.alto, caso.relleno, bordes[i].borde, caso.sombra)
		}
	}
}

// TestLasTarjetasDelResumenSonElCard: las tres cifras del resumen y su esqueleto, la
// facturación por mes, la cartera y los recientes son `Card` sin colores propios
// (ErpApp.tsx ~4329-4474, Esqueletos.tsx:68, FacturacionMes.tsx:92, Cartera.tsx:102),
// así que pintan lo de `.sytue-card` —`surface` y `border-subtle`— con la `shadow-xs`.
// Puntos de tarjetaEnLienzo; las cifras a 285 de ancho (la columna de `sm:grid-cols-3`)
// y las de a lo ancho a 880. La cuenta es la de la tarjeta de los datos en
// TestLosAvisosDeLaPortadaSonElCard:
//
//	claro    relleno (255,255,255), borde (233,235,235), sombra (239,241,242);
//	         Chromium, en las cinco: (255,255,255), (233,235,235) y (238,240,241)
//	oscuro   relleno (29,34,36), borde (47,52,54), sombra (22,27,29);
//	         Chromium, en las cinco: (29,34,36), (47,51,53) y (21,26,28)
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`): con la
// caja de antes en cada una de las cinco (`surface-raised`, `border` y `shadow-sm`), el
// borde (221,223,224) y la sombra (225,228,229) en claro; en oscuro, el relleno
// (36,41,43), el borde (63,68,70) —el `border`, compuesto sobre `surface-raised`— y la
// sombra (13,16,17). Con solo el relleno de fondoTarjeta en `surface-raised`, el borde
// sale (53,58,60) en oscuro: el `border-subtle` compuesto sobre él.
func TestLasTarjetasDelResumenSonElCard(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                   string
		relleno, borde, sombra [3]uint32
	}{
		{"claro", [3]uint32{255, 255, 255}, [3]uint32{233, 235, 235}, [3]uint32{239, 241, 242}},
		{"oscuro", [3]uint32{29, 34, 36}, [3]uint32{47, 52, 54}, [3]uint32{22, 27, 29}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b := portadaArnes(t, 1280)
		b.Facturacion = FacturacionMensual{Cargando: true}
		const cifra, ancha = 285, 880
		for _, tarjeta := range []struct {
			que   string
			ancho float32
			hacer func() (fyne.CanvasObject, float32)
		}{
			{"la cifra", cifra, func() (fyne.CanvasObject, float32) {
				return tarjetaKPI(v, "Ventas", "4406,96 €", "Facturas", "", ui.InsigniaNeutra, cifra, func() {}, nil)
			}},
			{"el esqueleto de la cifra", cifra, func() (fyne.CanvasObject, float32) {
				return tarjetaKPIEsqueleto(v, ui.NuevosBloquesEsqueleto(), cifra)
			}},
			{"la facturación por mes", ancha, func() (fyne.CanvasObject, float32) { return b.tarjetaFacturacion(v, ancha) }},
			{"la cartera", ancha, func() (fyne.CanvasObject, float32) {
				b.Antiguedad = &api.ERPAntiguedad{Total: 10000, Tramos: []api.ERPTramoAntiguedad{{Tramo: "al_dia", Centimos: 10000}}}
				return b.tarjetaAntiguedad(v, ancha)
			}},
			{"el reciente", cifra, func() (fyne.CanvasObject, float32) {
				c := b.reciente(v, b.Modulos[1].Modelos[0], cifra)
				return c.o, c.alto
			}},
		} {
			o, alto := tarjeta.hacer()
			if o == nil {
				t.Fatalf("%s: %s no se pinta", caso.tema, tarjeta.que)
			}
			tarjetaEnLienzo(t, caso.tema+", "+tarjeta.que, v, o, tarjeta.ancho, alto, caso.relleno, caso.borde, caso.sombra)
		}
	}
}

// TestMarcarUnaTarjetaLaPintaElegida: la marca llega a la tarjeta por el mismo camino que
// a su casilla. Pulsar con el botón secundario (o mantener) llama a `AlMarcar`, la
// pantalla repinta entera y la tarjeta se vuelve a construir elegida; otra vez, y vuelve
// a reposo.
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay`) sin pasarle `Marcadas` a la tarjeta
// (sale siempre en reposo) y con un `AlMarcar` que marca sin repintar (se queda la
// tarjeta de antes): «marcada, la tarjeta no sale elegida».
func TestMarcarUnaTarjetaLaPintaElegida(t *testing.T) {
	p, w := pantallaArnes(t, fyne.NewSize(1280, 710))
	defer w.Close()
	p.lista.Modo = ModoTarjetas
	p.Repintar()
	nombre := NombreDe(facturasArnes().Registros[0])
	buscar := func() *TarjetaReg {
		t.Helper()
		var hallada *TarjetaReg
		recorrer(w.Content(), func(o fyne.CanvasObject) {
			if tr, ok := o.(*TarjetaReg); ok && tr.Nombre == nombre {
				hallada = tr
			}
		})
		if hallada == nil {
			t.Fatalf("no está la tarjeta de «%s»", nombre)
		}
		return hallada
	}
	if buscar().Elegida {
		t.Fatal("la tarjeta sale elegida sin marcarla")
	}
	buscar().TappedSecondary(nil)
	if !buscar().Elegida {
		t.Error("marcada, la tarjeta no sale elegida")
	}
	buscar().TappedSecondary(nil)
	if buscar().Elegida {
		t.Error("desmarcada, la tarjeta sigue elegida")
	}
}

// capasShadowSM y capasShadowLG son las de la UTILIDAD `shadow-sm` y `shadow-lg` de
// Tailwind, escritas a mano del bloque `@theme` de theme.css —rgba(14,26,20,.06) y
// (…,.08) en `sm`, (…,.16) en `lg`, con el alfa en un byte: 15, 20 y 41—, que son las que
// pinta la web en los DOS temas (Tailwind copia en la utilidad los valores y no la
// variable).
var (
	capasShadowSM = []tema.CapaSombra{
		{DesplY: 1, Desenfoque: 2, Color: color.NRGBA{R: 14, G: 26, B: 20, A: 15}},
		{DesplY: 1, Desenfoque: 3, Color: color.NRGBA{R: 14, G: 26, B: 20, A: 20}},
	}
	capasShadowLG = []tema.CapaSombra{{DesplY: 16, Desenfoque: 40, Color: color.NRGBA{R: 14, G: 26, B: 20, A: 41}}}
)

// TestLasSombrasDeUtilidadDelERPNoSeVuelvenNegras: la barra de lote (ErpApp.tsx :2134,
// `bg-surface-raised … shadow-sm`) y el panel del selector de relación
// (SelectorRelacion.tsx :154, `sytue-menu-surface … shadow-lg`) llevan la utilidad, no
// el token: en oscuro Chromium 158 sigue calculando `rgba(14, 26, 20, 0.06) 0px 1px 2px,
// rgba(14, 26, 20, 0.08) 0px 1px 3px` y `rgba(14, 26, 20, 0.16) 0px 16px 40px`. Con
// `tema.SombraSM`/`SombraLG` salían el negro al 40/30 % y al 60 % del token. Lo que
// pinta una sombra con esas capas, contra Chromium, lo vigila
// `ui.TestLaSombraDeUtilidadNoCambiaConElTema`.
//
// VISTO EN ROJO (2026-12-14, `go test -overlay` con lista.go y relacion.go de antes,
// cada una de vuelta a `ui.NuevaSombra`): la barra sale con alfas 102 y 77 de negro, y
// el panel con 153.
func TestLasSombrasDeUtilidadDelERPNoSeVuelvenNegras(t *testing.T) {
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Ventana, l.Fase = facturas(), paginaEjemplo(), 1280, Exito
	l.Marcadas = map[string]bool{"1": true}
	barra, _ := l.barraLote(tema.Oscuro, anchoContenido)
	lote := barra.(*fyne.Container).Layout.(*barraLote).sombra

	sel := NuevoSelectorRelacion(traductor(t), "cliente", "", "", nil)
	sel.buscador = ui.NuevoEditorPlano(tema.TextoSM, nil) // lo pone Alternar, que pide un lienzo
	p := &panelRelacion{s: sel}
	p.ExtendBaseWidget(p)
	panel := test.WidgetRenderer(p).(*panelRelacionRenderer).sombra

	for _, c := range []struct {
		que  string
		s    *ui.Sombra
		want []tema.CapaSombra
	}{{"la barra de lote", lote, capasShadowSM}, {"el panel de relación", panel, capasShadowLG}} {
		for nombre, v := range map[string]tema.Variante{"claro": tema.Claro, "oscuro": tema.Oscuro} {
			if got := c.s.Capas(v); !slices.Equal(got, c.want) {
				t.Errorf("%s pinta en %s %+v y la web, en los dos temas, %+v", c.que, nombre, got, c.want)
			}
		}
	}
}

// TestElFileteDelBuscadorDeRelacionVaSobreElPanel: el buscador del selector de relación
// (SelectorRelacion.tsx :178, `border-border … border-b bg-transparent`) va dentro del
// panel `sytue-menu-surface`, así que su filete es la tinta de `border` sobre
// `menu-surface`, no el `border` aplanado sobre `surface` de tema.Color. A mano (alfa .14
// en un byte, 36/255 = .14118):
//
//	claro   (15,29,32) sobre menu-surface (255,255,255): 255 − .14118·(240,226,223)
//	        = (221,12 223,09 223,52) → (221,223,224); Chromium 158 (221,223,224)
//	oscuro  (229,235,236) sobre menu-surface (36,41,43): (36,41,43) + .14118·(193,194,193)
//	        = (63,25 68,39 70,25) → (63,68,70); Chromium (62,68,69)
//
// VISTO EN ROJO (2026-12-14, `go test -overlay` con el relacion.go de antes): en oscuro
// salía (57,62,64), el `border` sobre `surface`, seis niveles por debajo.
func TestElFileteDelBuscadorDeRelacionVaSobreElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		modo string
		want color.NRGBA
	}{
		{"claro", color.NRGBA{R: 221, G: 223, B: 224, A: 255}},
		{"oscuro", color.NRGBA{R: 63, G: 68, B: 70, A: 255}},
	} {
		tema.Elegir(caso.modo)
		sel := NuevoSelectorRelacion(traductor(t), "cliente", "", "", nil)
		sel.buscador = ui.NuevoEditorPlano(tema.TextoSM, nil) // lo pone Alternar, que pide un lienzo
		p := &panelRelacion{s: sel}
		p.ExtendBaseWidget(p)
		filete := test.WidgetRenderer(p).(*panelRelacionRenderer).filete
		if got := filete.FillColor; got != caso.want {
			t.Errorf("%s: el filete del buscador de relación pinta %v y la web %v", caso.modo, got, caso.want)
		}
	}
}
