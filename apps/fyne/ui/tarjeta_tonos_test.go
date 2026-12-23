// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"regexp"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

func TestElOrdenDeTonosEsElQueDistribuyeElLanzadorWeb(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/Card.tsx")
	bloque := regexp.MustCompile(`(?s)export const CARD_TONES = \[(.*?)\]`).FindStringSubmatch(web)
	if len(bloque) != 2 {
		t.Fatal("Card.tsx ya no declara CARD_TONES; revisar el contrato de distribución")
	}
	valores := regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(bloque[1], -1)
	tonos := TonosTarjeta()
	if len(valores) != len(tonos) {
		t.Fatalf("Card.tsx distribuye %d tonos, la interfaz nativa %d", len(valores), len(tonos))
	}
	for i, valor := range valores {
		if tonos[i] != TonoTarjeta(valor[1]) {
			t.Errorf("posición %d: nativa=%q web=%q", i, tonos[i], valor[1])
		}
	}
}

// Los colores literales proceden de branding/tokens/colors.css: los tres bloques
// :root, [data-theme='dark'] y [data-theme='translucent']. Los alfa de rgba se
// expresan en bytes; no se obtienen del resolver que debe proteger esta prueba. La
// superficie es opaca en los tres: la del traslúcido fue blanca al 66 % hasta el ADR 0092.
func TestLosNueveTonosDeTarjetaSiguenLosTresTemas(t *testing.T) {
	hex := func(rgb uint32) color.NRGBA {
		return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
	}
	rgba := func(r, g, b, a uint8) color.NRGBA {
		return color.NRGBA{R: r, G: g, B: b, A: a}
	}
	// `normal` y `solida` van por apariencia, en el orden claro, oscuro, traslúcido: el
	// oscuro aclara el azul y el violeta sólidos y baja la menta, que es el primario; y
	// aclara la pizarra, que a #202832 se fundía con su superficie (1,08:1).
	// `normal` es el PASTEL del tono, que la tarjeta ya no pinta —sin `Solida` es la
	// superficie blanca, como Card.tsx—; el token `card-<tono>` sigue en la hoja y lo
	// usan el Hub y el ERP, así que su vector se sigue comprobando.
	// `surface`, el papel de cada bloque; más abajo, por apariencia, su `text`.
	superficie := [3]color.NRGBA{hex(0xffffff), hex(0x1d2224), hex(0xffffff)}
	todas := func(rgb uint32) [3]uint32 { return [3]uint32{rgb, rgb, rgb} }
	tonos := []struct {
		tono   TonoTarjeta
		normal [3]color.NRGBA
		solida [3]uint32
		tinta  uint32
	}{
		{TarjetaAzul, [3]color.NRGBA{hex(0xe8efff), rgba(36, 87, 232, 56), rgba(36, 87, 232, 41)}, [3]uint32{0x2457e8, 0x3d6cf0, 0x2457e8}, 0xffffff},
		{TarjetaVioleta, [3]color.NRGBA{hex(0xeeebf8), rgba(101, 70, 197, 64), rgba(101, 70, 197, 43)}, [3]uint32{0x6546c5, 0x7559d6, 0x6546c5}, 0xffffff},
		{TarjetaMenta, [3]color.NRGBA{hex(0xe5f0ea), rgba(37, 118, 91, 56), rgba(37, 118, 91, 43)}, [3]uint32{0x0f7680, 0x0f7680, 0x0f7680}, 0xffffff},
		{TarjetaRosa, [3]color.NRGBA{hex(0xf6e5ed), rgba(182, 64, 104, 56), rgba(182, 64, 104, 41)}, todas(0xb64068), 0xffffff},
		{TarjetaAmbar, [3]color.NRGBA{hex(0xf5efca), rgba(234, 214, 65, 31), rgba(234, 214, 65, 66)}, todas(0xf2c230), 0x10141a},
		{TarjetaCian, [3]color.NRGBA{hex(0xdff0f3), rgba(21, 122, 146, 56), rgba(21, 122, 146, 43)}, todas(0x157a92), 0xffffff},
		{TarjetaCoral, [3]color.NRGBA{hex(0xf5e1dc), rgba(206, 105, 105, 51), rgba(206, 105, 105, 51)}, todas(0xce6969), 0x10141a},
		{TarjetaLima, [3]color.NRGBA{hex(0xedf1d6), rgba(175, 201, 77, 36), rgba(175, 201, 77, 66)}, todas(0xafc94d), 0x10141a},
		{TarjetaPizarra, [3]color.NRGBA{hex(0xe5e9ef), rgba(131, 162, 219, 33), rgba(32, 40, 50, 31)}, [3]uint32{0x202832, 0x617086, 0x202832}, 0xffffff},
	}
	apariencias := []struct {
		nombre   string
		variante tema.Variante
		tinta    uint32
	}{
		{"claro", tema.Claro, 0x0f1d20},
		{"oscuro", tema.Oscuro, 0xe5ebec},
		{"traslucido", tema.Translucido, 0x0f1d20},
	}
	t.Cleanup(func() { tema.Elegir("") })
	for i, apariencia := range apariencias {
		t.Run(apariencia.nombre, func(t *testing.T) {
			tema.Elegir(apariencia.nombre)
			cuerpo := canvas.NewRectangle(hex(0xff00ff))
			cuerpo.SetMinSize(fyne.NewSize(120, 40))
			tarjeta := NuevaTarjeta("Resumen", cuerpo)
			tarjeta.Plana = true
			r := test.WidgetRenderer(tarjeta).(*tarjetaRenderer)
			tarjeta.Resize(fyne.NewSize(154, 125))
			for _, caso := range tonos {
				for _, solida := range []bool{false, true} {
					tarjeta.Tono, tarjeta.Solida = caso.tono, solida
					tarjeta.Refresh()
					fondo, tinta := superficie[i], hex(apariencia.tinta)
					if got := tema.Color("card-"+string(caso.tono), apariencia.variante); got != caso.normal[i] {
						t.Errorf("%s: el token card-%s = %v, CSS = %v", apariencia.nombre, caso.tono, got, caso.normal[i])
					}
					if solida {
						fondo, tinta = hex(caso.solida[i]), hex(caso.tinta)
					}
					if got := r.caja.dentro.FillColor; got != color.Color(fondo) {
						t.Errorf("%s solid=%v: fondo = %v, CSS = %v", caso.tono, solida, got, fondo)
					}
					if got := r.titulo.Color; got != color.Color(tinta) {
						t.Errorf("%s solid=%v: tinta del título = %v, CSS = %v", caso.tono, solida, got, tinta)
					}
					if got := tarjeta.ColorTexto(apariencia.variante); got != tinta {
						t.Errorf("%s solid=%v: tinta disponible para el cuerpo = %v, CSS = %v", caso.tono, solida, got, tinta)
					}
					if got := tarjeta.MinSize(); got != fyne.NewSize(154, 125) {
						t.Errorf("%s solid=%v: tamaño = %v, px-4, py-4 y cabecera web requieren 154×125", caso.tono, solida, got)
					}
					if got := cuerpo.Position(); got != fyne.NewPos(17, 68) {
						t.Errorf("%s solid=%v: cuerpo empieza en %v, debe conservar (17,68)", caso.tono, solida, got)
					}
					if got := cuerpo.FillColor; got != color.Color(hex(0xff00ff)) {
						t.Errorf("%s solid=%v: cambió el color explícito del cuerpo: %v", caso.tono, solida, got)
					}
				}
			}
		})
	}
}

// El valor cero de Go es tone='blue' y fill='tinted', como Card.tsx, y `tinted` es la
// superficie blanca: el tono solo pinta con `Solida`. Neutral sigue la superficie de la
// apariencia; solid neutral usa slate, como solidClass.neutral.
func TestElTonoCeroYNeutralDeLaTarjeta(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		nombre     string
		variante   tema.Variante
		superficie color.NRGBA
		tinta      color.NRGBA
	}{
		{"claro", tema.Claro, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{R: 15, G: 29, B: 32, A: 255}},
		// `surface` #1d2224 y `text` #e5ebec del bloque oscuro.
		{"oscuro", tema.Oscuro, color.NRGBA{R: 29, G: 34, B: 36, A: 255}, color.NRGBA{R: 229, G: 235, B: 236, A: 255}},
		{"traslucido", tema.Translucido, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{R: 15, G: 29, B: 32, A: 255}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			tema.Elegir(caso.nombre)
			tarjeta := NuevaTarjeta("Resumen", nil)
			r := test.WidgetRenderer(tarjeta).(*tarjetaRenderer)
			if tarjeta.Solida || tarjeta.rolFondo() != "surface" || tarjeta.tono() != TarjetaAzul {
				t.Fatalf("la tarjeta cero resuelve solid=%v, fondo=%q, tono=%q; el defecto web es la superficie blanca con tone blue",
					tarjeta.Solida, tarjeta.rolFondo(), tarjeta.tono())
			}
			for _, solida := range []bool{false, true} {
				tarjeta.Tono, tarjeta.Solida = TarjetaNeutra, solida
				tarjeta.Refresh()
				fondo, tinta := caso.superficie, caso.tinta
				if solida {
					fondo = color.NRGBA{R: 32, G: 40, B: 50, A: 255}
					if caso.variante == tema.Oscuro {
						fondo = color.NRGBA{R: 0x61, G: 0x70, B: 0x86, A: 255} // la pizarra del oscuro
					}
					tinta = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
				}
				if got := r.caja.dentro.FillColor; got != color.Color(fondo) {
					t.Errorf("neutral solid=%v: fondo = %v, CSS = %v", solida, got, fondo)
				}
				if got := r.titulo.Color; got != color.Color(tinta) {
					t.Errorf("neutral solid=%v: título = %v, CSS = %v", solida, got, tinta)
				}
				if got := tarjeta.ColorTexto(caso.variante); got != tinta {
					t.Errorf("neutral solid=%v: ColorTexto = %v, CSS = %v", solida, got, tinta)
				}
			}
		})
	}
}

// Los filetes sólidos se componen sobre el fondo de recurso. Estos vectores son la
// mezcla CSS, hecha a mano, de `border` (la tinta al 14 %) y `border-subtle` (al 9 %)
// sobre cada relleno: fondo + α·(tinta − fondo), con la tinta 15, 29, 32 en claro y en
// traslúcido y 229, 235, 236 en oscuro; no llaman BordeSobre. La tarjeta blanca lleva
// `border-subtle` también en el contorno (la sombra ya dibuja el canto); la sólida,
// `border`.
func TestLosFiletesDeTarjetaSeComponenSobreSuTono(t *testing.T) {
	hex := func(rgb uint32) color.NRGBA {
		return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
	}
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		nombre    string
		tono      TonoTarjeta
		solida    bool
		borde     uint32
		linea     uint32
		alfaBorde uint8
		alfaLinea uint8
	}{
		// Sobre la superficie #ffffff: 255 − .09·(255 − tinta), con la tinta 15, 29, 32.
		{"claro", TarjetaAzul, false, 0xe9ebeb, 0xe9ebeb, 255, 255},
		// Sobre la superficie #1d2224: fondo + .09·(tinta − fondo), con la tinta 229, 235, 236.
		{"oscuro", TarjetaAzul, false, 0x2f3436, 0x2f3436, 255, 255},
		// Sobre la superficie #ffffff del traslúcido, opaca desde el ADR 0092 (fue blanca
		// al 66 % y el filete salía con alfa). Lleva la tinta y el 9 % del claro, así que
		// sale su mismo color macizo, en el contorno y en la línea de cabecera.
		{"traslucido", TarjetaAzul, false, 0xe9ebeb, 0xe9ebeb, 255, 255},
		// Sobre el sólido #2457e8 (claro y traslúcido) y #3d6cf0 (oscuro): el contorno al
		// 14 % y la línea de cabecera al 9 %.
		{"claro", TarjetaAzul, true, 0x214fcc, 0x2252d6, 255, 255},
		{"oscuro", TarjetaAzul, true, 0x557eef, 0x4c77f0, 255, 255},
		{"traslucido", TarjetaAzul, true, 0x214fcc, 0x2252d6, 255, 255},
		// Sobre el ámbar sólido #f2c230.
		{"claro", TarjetaAmbar, true, 0xd2ab2e, 0xdeb32f, 255, 255},
		{"oscuro", TarjetaAmbar, true, 0xf0c84a, 0xf1c641, 255, 255},
		{"traslucido", TarjetaAmbar, true, 0xd2ab2e, 0xdeb32f, 255, 255},
	} {
		t.Run(caso.nombre+"/"+string(caso.tono), func(t *testing.T) {
			tema.Elegir(caso.nombre)
			tarjeta := NuevaTarjeta("Resumen", nil)
			tarjeta.Tono, tarjeta.Solida = caso.tono, caso.solida
			r := test.WidgetRenderer(tarjeta).(*tarjetaRenderer)
			borde, linea := hex(caso.borde), hex(caso.linea)
			borde.A, linea.A = caso.alfaBorde, caso.alfaLinea
			if got := r.caja.colorBorde(); !cercaDe(got, borde, 1) || got.A != borde.A {
				t.Errorf("borde = %v; source-over CSS sobre su recurso = %v", got, borde)
			}
			if got := color.NRGBAModel.Convert(r.linea.FillColor).(color.NRGBA); !cercaDe(got, linea, 1) || got.A != linea.A {
				t.Errorf("filete = %v; tinta CSS sobre el relleno ya pintado = %v", got, linea)
			}
		})
	}
}

func TestLosTonosDeTarjetaConservanElRellenoYLaSombra(t *testing.T) {
	tema.Elegir("claro")
	t.Cleanup(func() { tema.Elegir("") })
	cuerpo := canvas.NewRectangle(color.NRGBA{A: 255})
	cuerpo.SetMinSize(fyne.NewSize(120, 40))
	tarjeta := NuevaTarjeta("Resumen", cuerpo)
	tarjeta.Tono, tarjeta.Solida = TarjetaPizarra, true
	tarjeta.SinRelleno = true
	r := test.WidgetRenderer(tarjeta).(*tarjetaRenderer)
	// `rounded-card` (8) por fuera y, descontado el borde de 1, 7 por dentro.
	if r.sombra == nil || r.caja.fuera.CornerRadius != 8 || r.caja.dentro.CornerRadius != 7 {
		t.Errorf("el tono cambió la sombra o los radios: sombra=%v radios=%v/%v", r.sombra, r.caja.fuera.CornerRadius, r.caja.dentro.CornerRadius)
	}
	if got := tarjeta.MinSize(); got != fyne.NewSize(122, 93) {
		t.Errorf("sin relleno mide %v; cuerpo 120×40, cabecera 51 y dos bordes requieren 122×93", got)
	}
	tarjeta.Resize(fyne.NewSize(122, 93))
	if got := cuerpo.Position(); got != fyne.NewPos(1, 52) {
		t.Errorf("sin relleno el cuerpo empieza en %v, debe conservar (1,52)", got)
	}
	if got := cuerpo.Size(); got != fyne.NewSize(120, 40) {
		t.Errorf("sin relleno el cuerpo mide %v, debe conservar 120×40", got)
	}
	plana := NuevaTarjeta("Resumen", nil)
	plana.Tono, plana.Solida, plana.Plana = TarjetaPizarra, true, true
	if test.WidgetRenderer(plana).(*tarjetaRenderer).sombra != nil {
		t.Error("el acabado sólido perdió Plana y añadió sombra")
	}
}

// TestLaTarjetaTapaLoQueTieneDetras es el guardián de «nada de transparencias» (ADR 0092)
// en la pieza que más se repite: en las TRES apariencias el interior de una tarjeta es el
// color de su superficie, y no una mezcla con el lienzo. Hasta entonces la del traslúcido
// era blanca al 66 % y dejaba ver el FondoSuite: aquí se pinta sobre un lienzo magenta, que
// no es de ningún tema, para que cualquier alfa que vuelva a la superficie se vea.
//
// Compara contra los colores de la hoja escritos a mano, no contra `tema.Color`. VISTO EN
// ROJO con la superficie del traslúcido al 66 %: el interior sale rosa.
func TestLaTarjetaTapaLoQueTieneDetras(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		nombre     string
		superficie color.NRGBA
	}{
		{"claro", color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{"oscuro", color.NRGBA{R: 29, G: 34, B: 36, A: 255}}, // `surface` #1d2224
		{"traslucido", color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			tema.Elegir(caso.nombre)
			detras := canvas.NewRectangle(color.NRGBA{R: 255, B: 255, A: 255})
			detras.Resize(fyne.NewSize(300, 180))
			for _, plana := range []bool{false, true} {
				tarjeta := NuevaTarjeta("", nil)
				tarjeta.Plana = plana
				tarjeta.Move(fyne.NewPos(40, 40))
				tarjeta.Resize(fyne.NewSize(220, 100))
				img := pinta(t, 300, 180, detras, tarjeta)
				for _, punto := range []fyne.Position{{X: 60, Y: 65}, {X: 150, Y: 90}, {X: 230, Y: 115}} {
					if got := px(img, int(punto.X*escala), int(punto.Y*escala)); got != caso.superficie {
						t.Errorf("plana=%v, %v: interior = %v; la superficie es %v, opaca", plana, punto, got, caso.superficie)
					}
				}
			}
		})
	}
}

// TestLaCajaConTrazoConservaElBordeInteriorYAdmiteCambiarRelleno: con relleno translúcido
// la caja ConTrazo es hueca —el rectángulo de fuera no pinta y el borde lo llevan las
// cuatro franjas del anillo, dentro de la caja—; con relleno opaco vuelve a los dos
// rectángulos con la misma medida, y de vuelta, hueca otra vez, sin cambiar de objetos.
// Lo que se ve lo vigila TestLaCajaHuecaPintaElBordeDeLaWebAUnoYADos; esto, la geometría.
//
// Hasta el 2026-12-13 el borde de la caja hueca era el trazo del rectángulo de fuera a
// medio píxel del canto (en (0,5; 0,5), de 99×59 y radio 7,5), y esto lo comprobaba.
func TestLaCajaConTrazoConservaElBordeInteriorYAdmiteCambiarRelleno(t *testing.T) {
	tema.Elegir("claro")
	t.Cleanup(func() { tema.Elegir("") })
	relleno := color.NRGBA{R: 36, G: 87, B: 232, A: 41}
	borde := color.NRGBA{R: 20, G: 30, B: 40, A: 255}
	caja := NuevaCaja(relleno, borde, 8).ConTrazo()
	objetos := caja.Objetos()
	caja.Redimensionar(fyne.NewSize(100, 60))
	// Las franjas: arriba y abajo con las esquinas (8 de alto), los lados entre ellas.
	// Los cortes van en múltiplos de tramoFilete (4), así que los lados son de 4 de
	// ancho —el borde y lo de dentro, que no pintan— y el de la derecha empieza en 96.
	franjas := []struct{ pos, tam fyne.Size }{
		{fyne.NewSize(0, 0), fyne.NewSize(100, 8)},
		{fyne.NewSize(0, 52), fyne.NewSize(100, 8)},
		{fyne.NewSize(0, 8), fyne.NewSize(4, 44)},
		{fyne.NewSize(96, 8), fyne.NewSize(4, 44)},
	}
	hueca := func(que string) {
		t.Helper()
		if caja.fuera.Visible() || caja.fuera.FillColor != color.Transparent || caja.fuera.StrokeWidth != 0 {
			t.Errorf("%s: el rectángulo de fuera pinta (visible=%v, fill=%v, trazo=%v)", que, caja.fuera.Visible(), caja.fuera.FillColor, caja.fuera.StrokeWidth)
		}
		if got := caja.colorBorde(); got != borde {
			t.Errorf("%s: el anillo es %v y el borde, %v", que, got, borde)
		}
		for i, f := range caja.filete {
			p, tam := f.Position(), f.Size()
			if !f.Visible() || p != fyne.NewPos(franjas[i].pos.Width, franjas[i].pos.Height) || tam != franjas[i].tam {
				t.Errorf("%s: la franja %d está en %v, mide %v y visible=%v; va en %v y mide %v", que, i, p, tam, f.Visible(), franjas[i].pos, franjas[i].tam)
			}
		}
	}
	hueca("translúcida")
	if caja.dentro.Position() != fyne.NewPos(1, 1) || caja.dentro.Size() != fyne.NewSize(98, 58) || caja.dentro.CornerRadius != 7 {
		t.Errorf("el relleno no conserva su geometría: pos=%v tamaño=%v radio=%v", caja.dentro.Position(), caja.dentro.Size(), caja.dentro.CornerRadius)
	}
	caja.Pintar(color.NRGBA{R: 255, G: 255, B: 255, A: 255}, borde)
	if caja.fuera.FillColor != color.Color(borde) || !caja.fuera.Visible() || caja.fuera.StrokeWidth != 0 || caja.fuera.CornerRadius != 8 || caja.fuera.Position() != fyne.NewPos(0, 0) || caja.fuera.Size() != fyne.NewSize(100, 60) {
		t.Error("el relleno opaco no volvió a la caja de dos rectángulos con la misma medida")
	}
	for i, f := range caja.filete {
		if f.Visible() {
			t.Errorf("con relleno opaco la franja %d sigue a la vista", i)
		}
	}
	caja.Pintar(relleno, borde)
	hueca("al volver a rgba")
	caja.CambiarRadio(16)
	if caja.dentro.CornerRadius != 15 || caja.fuera.CornerRadius != 16 || caja.filete[0].Size() != fyne.NewSize(100, 16) || caja.filete[2].Size() != fyne.NewSize(4, 28) {
		t.Errorf("a radio 16 los radios son %v/%v y las franjas miden %v y %v", caja.fuera.CornerRadius, caja.dentro.CornerRadius, caja.filete[0].Size(), caja.filete[2].Size())
	}
	caja.CambiarRadio(0)
	// Sin esquinas, la franja de arriba es un tramo: el borde y tres de aire.
	if caja.dentro.CornerRadius != 0 || caja.fuera.CornerRadius != 0 || caja.filete[0].Size() != fyne.NewSize(100, 4) {
		t.Error("un panel pegado al borde no perdió las esquinas al pedir radio 0")
	}
	for i, o := range caja.Objetos() {
		if o != objetos[i] {
			t.Fatalf("Pintar o CambiarRadio cambiaron el objeto %d de la caja", i)
		}
	}
	caja.Redimensionar(fyne.NewSize(0, 0))
	for i, o := range caja.Objetos() {
		if s := o.Size(); s.Width < 0 || s.Height < 0 || (s != fyne.NewSize(0, 0) && i > 0) {
			t.Errorf("una caja todavía sin layout deja el objeto %d en %v", i, s)
		}
	}
	pinta(t, 20, 20, caja.Objetos()...)
	defecto := NuevaCaja(relleno, borde, 8)
	defecto.Redimensionar(fyne.NewSize(100, 60))
	if defecto.fuera.FillColor != color.Color(borde) || defecto.fuera.StrokeWidth != 0 || defecto.fuera.Size() != fyne.NewSize(100, 60) || len(defecto.Objetos()) != 2 {
		t.Error("ConTrazo cambió el comportamiento de las cajas que no lo piden")
	}
}

func TestLaSombraSinInteriorConservaSuAlcanceYCache(t *testing.T) {
	tema.Elegir("claro")
	t.Cleanup(func() { tema.Elegir("") })
	sinRecorte := NuevaSombra(tema.SombraSM, 8)
	recortada := NuevaSombra(tema.SombraSM, 8).SinInterior()
	for _, sombra := range []*Sombra{sinRecorte, recortada} {
		sombra.Ajustar(fyne.NewPos(0, 0), fyne.NewSize(100, 60), tema.Claro)
	}
	if sinRecorte.Objeto().Position() != recortada.Objeto().Position() || sinRecorte.Objeto().Size() != recortada.Objeto().Size() {
		t.Error("recortar el interior cambió el alcance exterior de la sombra")
	}
	x, y := int(recortada.margen+50), int(recortada.margen+30)
	if p := px(sinRecorte.img.Image, x, y); p.A == 0 {
		t.Fatal("la sombra por defecto ya no conserva su interior")
	}
	if p := px(recortada.img.Image, x, y); p.A != 0 {
		t.Errorf("la sombra recortada conserva alfa %v dentro del panel", p.A)
	}
	x, y = int(recortada.margen+50), int(recortada.margen+62)
	if got, antes := px(recortada.img.Image, x, y), px(sinRecorte.img.Image, x, y); got != antes || got.A == 0 {
		t.Errorf("la sombra exterior cambió o desapareció: recortada=%v, original=%v", got, antes)
	}
	imagen := recortada.img.Image
	recortada.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(100, 60), tema.Claro)
	if recortada.img.Image != imagen {
		t.Error("mover la sombra regeneró la imagen, aunque tamaño y apariencia no cambiaron")
	}
	recortada.CambiarRadio(0)
	recortada.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(100, 60), tema.Claro)
	if recortada.img.Image == imagen {
		t.Error("cambiar el radio no invalidó la sombra recortada")
	}
	imagen = recortada.img.Image
	recortada.CambiarRadio(0)
	recortada.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(100, 60), tema.Claro)
	if recortada.img.Image != imagen {
		t.Error("pedir otra vez el mismo radio invalidó innecesariamente la caché")
	}
	recortada.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(120, 80), tema.Oscuro)
	if recortada.img.Image == imagen {
		t.Error("cambiar tamaño y apariencia no invalidó la sombra recortada")
	}
}

// El contorno y el filete de la cabecera son `border-subtle` (9 % de la tinta) compuesto
// sobre la superficie de la tarjeta, que es opaca en las tres apariencias: el resultado no
// depende de lo que haya detrás. Las opacidades, la tinta y la superficie son las de CSS:
// #1d2224 con la tinta 229, 235, 236 en oscuro, y blanco con 15, 29, 32 en traslúcido.
func TestLosFiletesDeTarjetaNoDependenDelFondo(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		nombre  string
		relleno color.NRGBA
		ink     color.NRGBA
		alfa    float64
	}{
		{"oscuro", color.NRGBA{R: 29, G: 34, B: 36, A: 255}, color.NRGBA{R: 229, G: 235, B: 236, A: 255}, .09},
		{"traslucido", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{R: 15, G: 29, B: 32, A: 255}, .09},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			tema.Elegir(caso.nombre)
			canal := func(relleno, ink uint8) uint8 {
				return uint8(float64(ink)*caso.alfa + float64(relleno)*(1-caso.alfa) + .5)
			}
			css := color.NRGBA{R: canal(caso.relleno.R, caso.ink.R), G: canal(caso.relleno.G, caso.ink.G), B: canal(caso.relleno.B, caso.ink.B), A: 255}
			var pintado [2][3]color.NRGBA
			for i, detras := range []color.NRGBA{{R: 255, B: 255, A: 255}, {G: 255, A: 255}} {
				fondo := canvas.NewRectangle(detras)
				fondo.Resize(fyne.NewSize(300, 180))
				tarjeta := NuevaTarjeta("Resumen", nil)
				tarjeta.Plana = true
				tarjeta.Move(fyne.NewPos(40, 40))
				tarjeta.Resize(fyne.NewSize(220, 100))
				img := pinta(t, 300, 180, fondo, tarjeta)
				// El contorno a izquierda y derecha y la línea de la cabecera.
				for j, punto := range [][2]int{{80, 160}, {519, 160}, {300, 182}} {
					pintado[i][j] = px(img, punto[0], punto[1])
					// A 1 nivel: el 9 % son 23/255 y no 0,09 exactos.
					if !cercaDe(pintado[i][j], css, 1) {
						t.Errorf("filete (%v,%v) sobre %v = %v; `border-subtle` sobre la superficie = %v", punto[0], punto[1], detras, pintado[i][j], css)
					}
				}
			}
			if pintado[0] != pintado[1] {
				t.Errorf("el filete cambia con lo que tiene detrás: %v sobre magenta y %v sobre verde", pintado[0], pintado[1])
			}
		})
	}
}
