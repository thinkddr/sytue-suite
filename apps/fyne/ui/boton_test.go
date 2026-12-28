// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image"
	"image/color"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElBotonMideLoQueDiceMedir es EL guardián del patrón, y el que hay que copiar para
// cada widget nuevo.
//
// Comprueba tres cosas distintas, y las tres hacen falta:
//
//  1. El alto declarado es el de la web. El número viene de Button.tsx (`h-9` = 2,25rem
//     con el rem de 16 = 36 px) y no de esta implementación.
//  2. Lo declarado y lo que el widget le pide a Fyne son lo mismo (`MinSize`).
//  3. Lo declarado y lo PINTADO son lo mismo. Sin esto, un widget puede decir 32 y
//     dejar 33 filas de tinta, que es justo el fallo que nadie ve hasta comparar
//     capturas.
func TestElBotonMideLoQueDiceMedir(t *testing.T) {
	// `h-9` de Button.tsx son 2,25rem, y con el rem de 16 de esta suite, 36 px de
	// CSS. Sin redondear: a ×2 son 72 filas clavadas (TestLaGeometriaEsExactaADoble).
	const altoWeb = 2.25 * tema.Rem

	b := NuevoBoton("Guardar cambios", nil)
	declarada := MedidaBoton(b.Texto, b.Talla, b.Ancho)
	if declarada.Height != altoWeb {
		t.Errorf("MedidaBoton dice %v de alto y `h-9` con el rem de 16 son %v", declarada.Height, float32(altoWeb))
	}
	if got := b.MinSize(); got != declarada {
		t.Errorf("MinSize() = %v y MedidaBoton dice %v: hay dos cuentas donde tiene que haber una", got, declarada)
	}

	// Y lo PINTADO, a ×2, donde el medio píxel de `h-9` es exacto. El botón principal
	// es relleno opaco sobre blanco, así que se rastrea su color directamente.
	b.Resize(declarada)
	img := pinta(t, declarada.Width+20, declarada.Height+20, b)
	x0, x1, y0, y1 := caja(img, tema.Color("primary", tema.Claro))
	mismaCaja(t, "el botón", declarada, x0, x1, y0, y1)
}

// TestElBotonSecundarioEsDeContornoYNoDelColorDelPrincipal fija el `secondary` de
// Button.tsx: superficie, tinta del texto y borde de control. VISTO EN ROJO con el relleno
// primario de antes (auditoría del 2026-11-24: «Cancelar» y «Guardar» del mismo verde).
// Se mira el píxel del borde, el del relleno y, en claro y en oscuro, que el rótulo y el
// borde lleguen a AA (4,5:1 el texto, 3:1 el contorno de un control).
func TestElBotonSecundarioEsDeContornoYNoDelColorDelPrincipal(t *testing.T) {
	b := NuevoBoton("Cancelar", nil).Con(Secundario, TallaMD)
	m := b.MinSize()
	b.Resize(m)
	img := pinta(t, m.Width+10, m.Height+10, b)
	for _, c := range []struct {
		x     int
		token string
	}{{0, "border-strong"}, {int(tema.Borde*escala) + 1, "surface"}} {
		if got, quiero := px(img, c.x, int(m.Height*escala/2)), tema.Color(c.token, tema.Claro); !cerca(got, quiero) {
			t.Errorf("el secundario pinta %v en x=%d y Button.tsx pide `%s` (%v)", got, c.x, c.token, quiero)
		}
	}
	if relleno, _, _ := b.colores(tema.Claro); relleno == tema.Color("primary", tema.Claro) {
		t.Error("el secundario vuelve a ser del color del principal")
	}
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		relleno, texto, borde := b.colores(v)
		fondo := tema.Color("bg", v)
		if c := contraste(texto, relleno); c < 4.5 {
			t.Errorf("tema %v: el rótulo del secundario queda a %.2f:1 de su relleno", v, c)
		}
		if c := contraste(borde, fondo); c < 3 {
			t.Errorf("tema %v: el contorno del secundario queda a %.2f:1 del lienzo", v, c)
		}
	}
}

// TestElBotonInerteSePintaAMitadDeOpacidad es `disabled:opacity-50`, y de paso fija que
// un botón inerte no responde ni al puntero ni a la pulsación.
func TestElBotonInerteSePintaAMitadDeOpacidad(t *testing.T) {
	pulsado := false
	b := NuevoBoton("Enviar", func() { pulsado = true })
	b.Inerte = true
	m := MedidaBoton(b.Texto, b.Talla, b.Ancho)
	b.Resize(m)
	img := pinta(t, m.Width+10, m.Height+10, b)

	lleno := tema.Color("primary", tema.Claro)
	mitad := color.NRGBA{R: lleno.R, G: lleno.G, B: lleno.B, A: lleno.A / 2}
	sobreSuperficie := func(c color.NRGBA) color.NRGBA {
		a := float64(c.A) / 255
		fondo := tema.Color("surface", tema.Claro)
		m := func(v, f uint8) uint8 { return uint8(float64(f) + (float64(v)-float64(f))*a + 0.5) }
		return color.NRGBA{R: m(c.R, fondo.R), G: m(c.G, fondo.G), B: m(c.B, fondo.B), A: 255}
	}
	if got := px(img, int(m.Width*escala/2), int(m.Height*escala/2)); !cerca(got, sobreSuperficie(mitad)) {
		t.Errorf("el botón inerte pinta %v y al 50 %% sobre surface son %v", got, sobreSuperficie(mitad))
	}

	test.Tap(b)
	if pulsado {
		t.Error("un botón inerte ha llamado a AlPulsar")
	}
}

// TestSinRotuloElBotonNoCuentaElHuecoDelTexto: un rótulo en `sr-only` sale del flujo
// (`position: absolute`) y el `gap-2` deja de contarlo. Es la cabecera del lector de
// Sytue Mail en el móvil, donde «Responder a todos», «Etiquetar» y «Mover a» se quedan
// en su glifo. Hoja: `h-8 px-3 gap-2` con glifos de 16.
//
// VISTO EN ROJO (2026-09-22): con la cuenta de antes —un `gap` por glifo— salen 44 y 67
// donde la web pinta 37 y 60, y el chevron se pinta 7 px a la derecha.
func TestSinRotuloElBotonNoCuentaElHuecoDelTexto(t *testing.T) {
	px3, gap2 := tema.Espacio(3), tema.Espacio(2)
	if got := MedidaBotonCon("", TallaSM, 0, 1, false, 16).Width; got != 2*px3+16 {
		t.Errorf("un glifo sin rótulo mide %v y son %v (`px-3` y el glifo)", got, 2*px3+16)
	}
	if got := MedidaBotonCon("", TallaSM, 0, 2, false, 16).Width; got != 2*px3+16+gap2+16 {
		t.Errorf("dos glifos sin rótulo miden %v y son %v (un solo `gap-2` entre ellos)", got, 2*px3+16+gap2+16)
	}
	conTexto := MedidaBotonCon("Mover a", TallaSM, 0, 2, false, 16).Width
	if want := Medir("Mover a", tema.TextoSM, PesoRotulo).Width + 2*(16+gap2) + 2*px3; conTexto != want {
		t.Errorf("con rótulo y dos glifos mide %v y son %v: los dos `gap` siguen ahí", conTexto, want)
	}
}

// TestElSecundarioSumaSuBordeAlAncho: es la única variante con `border`, y con
// `box-sizing: border-box` el borde va fuera del `px-*`. Medido en el lector de Sytue
// Mail (arnés sin sesión, 2026-09-22): «Responder a todos» con su glifo en el móvil
// mide 39 como secundario —21 de `px-3`, 16 de glifo y 2 de borde— y «Etiquetar», que
// es fantasma, 60 sin borde.
//
// VISTO EN ROJO (2026-09-22): sin el borde, el secundario de solo glifo sale de 37.
func TestElSecundarioSumaSuBordeAlAncho(t *testing.T) {
	sec := NuevoBoton("", nil).Con(Secundario, TallaSM)
	sec.Glifo, sec.TamIcono = iconos.TrazoConTinta(iconos.Mas, 16, tema.Color("text", tema.Claro)), 16
	if got := sec.MinSize().Width; got != 42 {
		t.Errorf("el secundario de solo glifo mide %v y en la web 39", got)
	}
	fan := NuevoBoton("", nil).Con(Fantasma, TallaSM)
	fan.Glifo, fan.TamIcono = sec.Glifo, 16
	if got := fan.MinSize().Width; got != 40 {
		t.Errorf("el fantasma de solo glifo mide %v y son 37: el borde es solo del secundario", got)
	}
	cuadrado := NuevoBoton("Destacar", nil).Con(Secundario, TallaSM)
	cuadrado.SoloIcono = true
	if got := cuadrado.MinSize().Width; got != 32 {
		t.Errorf("un secundario `iconOnly` mide %v y `w-8` ya contiene el borde: 28", got)
	}
}

// TestElMargenDelIconoSeSuma: el ERP pone `<Icon class="mr-1" />` en el glifo de sus
// botones, y ese margen se SUMA al `gap` de la talla. Medido en la ficha del ERP (arnés
// del frontal, 2026-09-23): «UBL», fantasma `sm` con el icono de 14, 66,48; y sin rótulo
// («Rellenar con Sytue AI») el margen no cuenta: 35.
//
// VISTO EN ROJO (frontal, 2026-09-23): sin sumar `MargenIcono`, «UBL» mide 62,98.
func TestElMargenDelIconoSeSuma(t *testing.T) {
	b := NuevoBoton("", nil).Con(Fantasma, TallaSM)
	b.ConIcono(iconos.IA, 14)
	b.MargenIcono = 4
	casi(t, "icono sin rótulo", b.MinSize().Width, 38)

	u := NuevoBoton("UBL", nil).Con(Fantasma, TallaSM)
	u.ConIcono(iconos.Descargar, 14)
	u.MargenIcono = 4
	if d := u.MinSize().Width - 74.016; d < -0.5 || d > 0.5 {
		t.Errorf("«UBL» con `mr-1` mide %v; la web 66,48", u.MinSize().Width)
	}
}

// TestElBotonSeVePulsadoMientrasSeAprieta es `:active`, que nadie ponía: el estado
// existía en `colores` y en cuatro piezas más, y no se veía nunca. VISTO EN ROJO sin
// `MouseDown`: el primario seguía en `primary` con el botón apretado.
func TestElBotonSeVePulsadoMientrasSeAprieta(t *testing.T) {
	b := NuevoBoton("Guardar", nil)
	v := tema.Claro
	b.MouseDown(nil)
	if relleno, _, _ := b.colores(v); relleno != tema.Color("primary-active", v) {
		t.Errorf("apretado, el primario pinta %v y `active:` es `primary-active` %v", relleno, tema.Color("primary-active", v))
	}
	b.MouseUp(nil)
	if relleno, _, _ := b.colores(v); relleno != tema.Color("primary", v) {
		t.Errorf("soltado, el primario pinta %v y en reposo es `primary`", relleno)
	}
	f := NuevaFilaLateral("Recibidos", nil, nil)
	f.MouseDown(nil)
	if fondo, _ := f.colores(v); fondo.A == 0 {
		t.Error("apretada, la fila del menú no pinta el `active:bg-sidebar-active/60`")
	}
}

// TestConElDedoElBotonNoBajaDe44 es el `pointer-coarse:min-h-[max(44px,2.75rem)]` de
// Button.tsx en las cuatro tallas, y el `min-w` en los de solo icono: el botón de menú de
// la barra móvil de Notepads (`sm`, solo icono) mide 28×28 con ratón y 44×44 en un
// teléfono. VISTO EN ROJO sin el suelo: 28×28 también con el dedo.
func TestConElDedoElBotonNoBajaDe44(t *testing.T) {
	if got := MedidaBotonCon("", TallaSM, 0, 1, true, 18); got != fyne.NewSize(32, 32) {
		t.Fatalf("con ratón el `sm` de solo icono mide %v y es `h-8 w-8`, 28×28", got)
	}
	si := true
	tactilDePrueba = &si
	t.Cleanup(func() { tactilDePrueba = nil })
	if got := MedidaBotonCon("", TallaSM, 0, 1, true, 18); got != fyne.NewSize(44, 44) {
		t.Errorf("con el dedo el `sm` de solo icono mide %v y son 44×44", got)
	}
	for _, talla := range []Talla{TallaXS, TallaSM, TallaMD, TallaLG} {
		if got := MedidaBoton("Guardar", talla, 0).Height; got != 44 {
			t.Errorf("con el dedo la talla %d mide %v de alto y el suelo es 44", talla, got)
		}
	}
}

// TestElFantasmaAtenuadoTieneLaTintaDeLaWeb es `ACTION_BTN` de RevisionPanel.tsx (y
// `TEXT_BTN` de CommentsPanel.tsx): rótulo y glifo en `text-muted` en reposo y en `text`
// con el puntero (el glifo se mira en la variante de la app). Los dos roles son los que
// dio Chromium (`getComputedStyle`, color del botón y `stroke` del SVG) sobre `Button
// size="xs" variant="ghost"` con esa clase, medidos el 2026-09-25 en el frontal; los
// números, los que la hoja da hoy a esos dos tokens. Se vio en ROJO sin `Atenuado`: el
// reposo salía en `text`.
func TestElFantasmaAtenuadoTieneLaTintaDeLaWeb(t *testing.T) {
	for _, c := range []struct {
		v              tema.Variante
		reposo, encima color.NRGBA
	}{
		// `text-muted` y `text` de la hoja: #43555a / #0f1d20 en claro y #bcc6c8 / #e5ebec
		// en oscuro, a mano y no leídos del tema, que es de donde los saca el botón.
		{tema.Claro, color.NRGBA{67, 85, 90, 255}, color.NRGBA{15, 29, 32, 255}},
		{tema.Oscuro, color.NRGBA{188, 198, 200, 255}, color.NRGBA{229, 235, 236, 255}},
	} {
		b := NuevoBoton("Aceptar", nil).Con(Fantasma, TallaXS)
		b.Glifo, b.TamIcono, b.Atenuado = iconos.TrazoConTinta(iconos.Tic, 14, tema.Color("text-muted", c.v)), 14, true
		r := test.WidgetRenderer(b).(*botonRenderer)
		for _, fase := range []struct {
			nombre string
			quiero color.NRGBA
			hacer  func()
		}{
			{"reposo", c.reposo, func() {}},
			{"con el puntero", c.encima, func() { b.MouseIn(nil) }},
			{"de vuelta", c.reposo, func() { b.MouseOut() }},
		} {
			fase.hacer()
			_, texto, _ := b.colores(c.v)
			if texto != fase.quiero {
				t.Errorf("%v, %s: el rótulo pinta %v y la web %v", c.v, fase.nombre, texto, fase.quiero)
			}
			r.Refresh() // el renderer pinta con la variante de la app: el glifo, solo en esa
			if c.v != tema.De(fyne.CurrentApp().Settings().ThemeVariant()) {
				continue
			}
			if g := tintaDe(r.delante.Objeto().(*canvas.Raster)); g != fase.quiero {
				t.Errorf("%v, %s: el glifo pinta %v y la web %v", c.v, fase.nombre, g, fase.quiero)
			}
		}
	}
	if _, texto, _ := NuevoBoton("x", nil).Con(Fantasma, TallaXS).colores(tema.Claro); texto != tema.Color("primary-text", tema.Claro) {
		t.Errorf("sin Atenuado, el fantasma sigue en `text`: %v", texto)
	}
}

// TestElGlifoDeUnBotonDeColorVaEnLaTintaDelRotulo: sobre el relleno del primario y del
// de peligro el glifo es `currentColor`, como el rótulo, y se apaga con él. El secundario
// no: allí un glifo puede ir en su color (la estrella en `warning-text`).
//
// VISTO EN ROJO (2026-11-06): el glifo puesto a mano seguía en `text`, casi negro sobre
// el primario («Emitir ahora» de Cast).
func TestElGlifoDeUnBotonDeColorVaEnLaTintaDelRotulo(t *testing.T) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for _, variante := range []Variante{Primario, Peligro} {
		for _, inerte := range []bool{false, true} {
			b := NuevoBoton("Emitir", nil).Con(variante, TallaSM)
			b.Glifo, b.TamIcono, b.Inerte = iconos.TrazoConTinta(iconos.Mas, 16, tema.Color("text", v)), 16, inerte
			r := test.WidgetRenderer(b).(*botonRenderer)
			r.Refresh()
			_, texto, _ := b.colores(v)
			if g, quiero := tintaDe(r.delante.Objeto().(*canvas.Raster)), b.pintura(texto, v); g != quiero {
				t.Errorf("variante %v, inerte %v: el glifo pinta %v y el rótulo %v", variante, inerte, g, quiero)
			}
		}
	}
	estrella := tema.Color("warning-text", v)
	b := NuevoBoton("Destacar", nil).Con(Secundario, TallaSM)
	b.Glifo, b.TamIcono = iconos.TrazoConTinta(iconos.Mas, 16, estrella), 16
	r := test.WidgetRenderer(b).(*botonRenderer)
	r.Refresh()
	if g := tintaDe(r.delante.Objeto().(*canvas.Raster)); g != estrella {
		t.Errorf("en el secundario el glifo a mano pinta %v y es %v", g, estrella)
	}
}

// tintaDe es el color del píxel más opaco de un glifo: el trazo sin el antialias.
func tintaDe(r *canvas.Raster) color.NRGBA {
	img := r.Generator(28, 28)
	var mejor color.NRGBA
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); p.A > mejor.A {
				mejor = p
			}
		}
	}
	mejor.A = 255
	return mejor
}

// TestLaTallaDeTextoEsElBotonQueLaWebEscribeAMano: el «+ Añadir» del Solver es
// `text-2xs inline-flex h-5 items-center gap-0.5 rounded-sm px-1` con el «+» de 14:
// 17,5 de alto, el rótulo de peso normal y sin el suelo táctil de `Button`.
func TestLaTallaDeTextoEsElBotonQueLaWebEscribeAMano(t *testing.T) {
	b := NuevoBoton("Añadir", nil).Con(Fantasma, TallaTexto).ConIcono(iconos.Mas, 14)
	b.Atenuado = true
	quiero := fyne.NewSize(tema.Espacio(1)*2+14+tema.Espacio(0.5)+Medir("Añadir", tema.Texto2XS, Normal).Width, tema.Espacio(5))
	if got := b.MinSize(); got != quiero {
		t.Errorf("mide %v y la web %v", got, quiero)
	}
	si := true
	tactilDePrueba = &si
	defer func() { tactilDePrueba = nil }()
	if got := b.MinSize().Height; got != tema.Espacio(5) {
		t.Errorf("con el dedo sube a %v: el `<button>` a mano no lleva el `min-h` de Button", got)
	}
	if radioTalla(TallaTexto) != 4 || radioTalla(TallaXS) != 4 {
		t.Error("las dos tallas comparten la esquina de 4 px")
	}
}

// TestAlInicioElBotonArrancaEnSuRelleno es `justify-start`: en una columna de botones
// `w-full` —las carpetas de una cuenta externa en Mail— el glifo y el rótulo empiezan
// en el `px-4` de la izquierda y no en el centro, y el rótulo sigue a un `gap-2` del
// glifo. Sin AlInicio, el bloque va centrado como siempre.
//
// VISTO EN ROJO (2026-11-06): sin la rama de AlInicio en el Layout, el glifo cae en 105,76
// y no en el `px-4`.
func TestAlInicioElBotonArrancaEnSuRelleno(t *testing.T) {
	px4, gap2, lado := tema.Espacio(4), tema.Espacio(2), float32(18)
	pintar := func(alInicio bool) *botonRenderer {
		b := NuevoBoton("Recibidos", nil).Con(Fantasma, TallaMD)
		b.Glifo, b.TamIcono = iconos.TrazoConTinta(iconos.Mas, lado, tema.Color("primary-text", tema.Claro)), lado
		b.AlInicio = alInicio
		r := test.WidgetRenderer(b).(*botonRenderer)
		r.Layout(fyne.NewSize(300, b.MinSize().Height))
		return r
	}
	r := pintar(true)
	if x := r.delante.Objeto().Position().X; x != px4 {
		t.Errorf("el glifo empieza en %v y `justify-start px-4` lo pone en %v", x, px4)
	}
	if x := r.texto.Position().X; x != px4+lado+gap2 {
		t.Errorf("el rótulo empieza en %v y va a un `gap-2` del glifo: %v", x, px4+lado+gap2)
	}
	if x := pintar(false).delante.Objeto().Position().X; x <= px4 {
		t.Errorf("sin AlInicio el glifo empieza en %v: el bloque tenía que ir centrado", x)
	}
}

// TestElGalonDeDetrasCambiaDeDibujo: el botón que despliega («Mostrar texto citado» ▾)
// cambia el `trailingIcon` al abrirse, como el `<Icon name>` de la web. El renderer
// fijaba el dibujo al montar y el galón seguía apuntando abajo con la cita abierta.
func TestElGalonDeDetrasCambiaDeDibujo(t *testing.T) {
	b := NuevoBoton("Mostrar", func() {}).Con(Fantasma, TallaSM)
	b.IconoDetras = iconos.ChevronAbajo
	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	r := test.WidgetRenderer(b).(*botonRenderer)
	pinta := func() []uint8 {
		img := r.detras.Objeto().(*canvas.Raster).Generator(32, 32)
		px := make([]uint8, 0, 32*32)
		for y := range 32 {
			for x := range 32 {
				_, _, _, a := img.At(x, y).RGBA()
				px = append(px, uint8(a>>8))
			}
		}
		return px
	}
	abajo := pinta()
	b.IconoDetras = iconos.ChevronArriba
	fyne.DoAndWait(b.Refresh)
	if slices.Equal(abajo, pinta()) {
		t.Error("cambiar IconoDetras no cambia el dibujo del galón")
	}
}

// TestElFantasmaDestructivoVaEnLaTintaDePeligro: el `variant="danger-ghost"` de
// Button.tsx. Sin caja en reposo —no es el rojo macizo de Peligro—, con el velo de
// peligro con el puntero, y el rótulo AA sobre la superficie y sobre ese velo en los
// dos temas (medido: 6,8 y 5,9:1 en claro; 7,4 y 6,7:1 en oscuro).
//
// La web lo escribía a mano (`variant="ghost"` con `text-danger-text` encima) y no
// pintaba rojo: perdía ante el `text-primary-text` del fantasma. Ahora es una variante,
// y aquí se ata su cadena: si cambia de tokens, este botón cambia con ella.
func TestElFantasmaDestructivoVaEnLaTintaDePeligro(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/Button.tsx")
	if !strings.Contains(web, `'bg-transparent text-danger-text hover:bg-danger-bg active:bg-danger-bg-active'`) {
		t.Fatal("la variante `danger-ghost` de Button.tsx cambió: revisad `Boton.Destructivo`")
	}
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		b := NuevoBoton("Eliminar", nil).Con(Fantasma, TallaMD)
		b.Destructivo = true
		relleno, tinta, borde := b.colores(v)
		if relleno.A != 0 || borde.A != 0 {
			t.Errorf("tema %v: en reposo lleva caja (%v, %v) y el fantasma no tiene", v, relleno, borde)
		}
		if tinta != tema.Color("danger-text", v) {
			t.Errorf("tema %v: el rótulo es %v y tocaba `danger-text`", v, tinta)
		}
		if c := contraste(tinta, tema.Color("surface", v)); c < 4.5 {
			t.Errorf("tema %v: el rótulo queda a %.2f:1 de la superficie", v, c)
		}
		b.encima = true
		encima, tinta, _ := b.colores(v)
		if encima != tema.Color("danger-bg", v) {
			t.Errorf("tema %v: con el puntero pinta %v y tocaba `danger-bg`", v, encima)
		}
		if c := contraste(tinta, encima); c < 4.5 {
			t.Errorf("tema %v: con el puntero el rótulo queda a %.2f:1", v, c)
		}
		b.pulsado = true
		pulsado, tinta, _ := b.colores(v)
		if pulsado != tema.Color("danger-bg-active", v) {
			t.Errorf("tema %v: apretado pinta %v y tocaba `danger-bg-active`", v, pulsado)
		}
		if c := contraste(tinta, pulsado); c < 4.5 {
			t.Errorf("tema %v: apretado el rótulo queda a %.2f:1", v, c)
		}
	}
}

// TestElBotonMontadoSeRehaceSiCambiaLoQueLleva: el icono, la variante, «solo icono» y el
// texto se tocan en un botón que ya está en pantalla.
//
// VISTO EN ROJO (2026-12-28): al pasar a secundario no ganaba el borde; al dejar de ser solo
// icono seguía sin rótulo; un icono nuevo no salía; y con la caja del mismo ancho
// —«Guardar» que pasa a «Guardado»— el texto se quedaba en el sitio del anterior.
func TestElBotonMontadoSeRehaceSiCambiaLoQueLleva(t *testing.T) {
	caja := fyne.NewSize(220, 32)
	retrato := func(b *Boton) image.Image {
		w := test.NewTempWindow(t, container.NewWithoutLayout(b))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(240, 60))
		b.Resize(caja)
		return w.Canvas().Capture()
	}
	for nombre, c := range map[string]struct {
		nace   func() *Boton
		cambia func(*Boton)
	}{
		"variante": {
			func() *Boton { return NuevoBoton("Añadir", nil).Con(Primario, TallaSM) },
			func(b *Boton) { b.Variante = Secundario },
		},
		"solo icono": {
			func() *Boton {
				b := NuevoBoton("Llamar", nil).Con(Primario, TallaSM)
				b.Icono, b.SoloIcono = iconos.Mas, true
				return b
			},
			func(b *Boton) { b.SoloIcono = false },
		},
		"icono": {
			func() *Boton { return NuevoBoton("Guardar", nil).Con(Secundario, TallaSM) },
			func(b *Boton) { b.Icono = iconos.Mas },
		},
		"texto": {
			func() *Boton { return NuevoBoton("Guardar", nil).Con(Secundario, TallaSM) },
			func(b *Boton) { b.Texto = "Guardado hace un momento" },
		},
		"deja de cargar": {
			func() *Boton {
				b := NuevoBoton("Guardar", nil).Con(Secundario, TallaSM)
				b.Icono, b.Cargando = iconos.Mas, true
				return b
			},
			func(b *Boton) { b.Cargando = false },
		},
	} {
		b := c.nace()
		w := test.NewTempWindow(t, container.NewWithoutLayout(b))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(240, 60))
		b.Resize(caja)
		c.cambia(b)
		b.Refresh()
		nuevo := c.nace()
		c.cambia(nuevo)
		if !reflect.DeepEqual(w.Canvas().Capture(), retrato(nuevo)) {
			t.Errorf("%s: cambiado en pantalla no queda como uno que nace así", nombre)
		}
	}
}
