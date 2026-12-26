// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestConRolesMandaEnSuSubarbol: lo que hace una clase como `.sytue-papel` en la web
// —reasignar tokens para todo lo de dentro— con los roles del papel de Calcus escritos a
// mano, en OSCURO, que es donde se nota. Dentro, el campo pinta los roles, a cualquier
// profundidad; fuera, el tema; lo que la caja no reasigna (`danger`, `primary`) sigue siendo
// del tema dentro; el campo, el selector y la etiqueta de la casilla apagados se componen
// sobre la superficie de la caja; y un control montado dentro DESPUÉS los toma al refrescar
// el envoltorio.
//
// Los roles de prueba (superficie-hoja.css sobre los escalones de colors.css):
//
//	surface      neutral-0   #ffffff
//	text         accent-800  #1a3541 = (26, 53, 65)
//	border-strong accent-800 al 54 % sobre el blanco:
//	  0,54·255 = 137,7 → α = 138/255 = 0,5412
//	  255 + 0,5412·(26 − 255) = 131,07
//	  255 + 0,5412·(53 − 255) = 145,68
//	  255 + 0,5412·(65 − 255) = 152,18      → (131, 146, 152)
//	apagado (`disabled:opacity-50`), ese borde al 50 % sobre el blanco, α = 128/255 = 0,502:
//	  255 + 0,502·(131 − 255) = 192,76
//	  255 + 0,502·(146 − 255) = 200,29
//	  255 + 0,502·(152 − 255) = 203,30      → (193, 200, 203)
//	la etiqueta apagada (`has-[:disabled]:opacity-50`), la tinta al 50 % sobre el blanco:
//	  255 + 0,502·(26 − 255) = 140,05
//	  255 + 0,502·(53 − 255) = 153,60
//	  255 + 0,502·(65 − 255) = 159,63       → (140, 154, 160)
//
// Y el tema oscuro de colors.css:
//
//	surface #1d2224 = (29, 34, 36); text #e5ebec = (229, 235, 236)
//	border-strong rgba(229, 235, 236, .42) sobre esa superficie:
//	  0,42·255 = 107,1 → α = 107/255 = 0,4196
//	  29 + 0,4196·(229 − 29) = 112,92
//	  34 + 0,4196·(235 − 34) = 118,34
//	  36 + 0,4196·(236 − 36) = 119,92        → (113, 118, 120)
//	danger #c34134 = (195, 65, 52); primary #3cc4cc = (60, 196, 204)
//
// Chromium 158, en oscuro, con el Input de Form.tsx dentro de la tarjeta `.sytue-papel`:
// borde (131, 146, 152) y relleno (255, 255, 255); con `invalid`, borde (195, 65, 52);
// apagado, borde (192, 200, 203). El Select apagado, igual: borde (192, 200, 203) sobre
// (255, 255, 255); y la etiqueta del Checkbox apagado, rgb(26, 53, 65) con `opacity: 0.5`.
// Fuera del papel: borde (112, 118, 119) y relleno (29, 34, 36).
//
// VISTO EN ROJO (2026-12-14), con `go test -overlay`: TintasDe que no mira los roles, o
// ConRoles que no avisa de que los hay, o TintasDe preguntando al tema de la app en vez del
// del control (los tres: dentro, borde (113, 118, 120) y relleno (29, 34, 36), los del tema);
// los roles que reasignan TODO, también lo que no conocen (`danger` blanco, `primary` vacío);
// el fondo de las Tintas y el del campo sacados del tema (el apagado, (80, 90, 94) sobre
// (142, 144, 145)); y el selector pidiendo al tema (el montado después, (113, 118, 120)).
// En la revisión, el selector apagado y la etiqueta de la casilla apagada compuestos sobre
// la superficie del tema en vez de la de la caja: el borde del selector (80, 90, 94) sobre
// (142, 144, 145) y la etiqueta (28, 43, 50), que nada miraba.
func TestConRolesMandaEnSuSubarbol(t *testing.T) {
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir("") })
	v := tema.Oscuro

	blanco := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	tinta := color.NRGBA{R: 26, G: 53, B: 65, A: 255}
	fuerte := color.NRGBA{R: 131, G: 146, B: 152, A: 255}
	apagado := color.NRGBA{R: 193, G: 200, B: 203, A: 255}
	papel := func(nombre string, _ tema.Variante) (color.NRGBA, bool) {
		switch nombre {
		case "surface":
			return blanco, true
		case "text":
			return tinta, true
		case "border-strong":
			return fuerte, true
		}
		return color.NRGBA{}, false
	}
	superficie := color.NRGBA{R: 29, G: 34, B: 36, A: 255}
	bordeOscuro := color.NRGBA{R: 113, G: 118, B: 120, A: 255}
	peligro := color.NRGBA{R: 195, G: 65, B: 52, A: 255}

	const ancho, alto = 160, 24
	campo := func() *Entrada {
		e := NuevaEntrada("").Con(CampoSM)
		e.PonerTexto("A1")
		return e
	}
	dentro, malo, inerte, fuera := campo(), campo(), campo(), campo()
	malo.Invalida = true
	inerte.Inerte(true)
	selApagado := NuevoSelector([]string{"Uno"}, nil).Con(CampoSM)
	selApagado.Inerte(true)
	casApagada := NuevaCasilla("Etiquetas", nil)
	casApagada.Disable()
	// Dos niveles de contenedor por debajo del envoltorio: la herencia no es solo la del hijo.
	honda := container.New(Columna{Hueco: 8}, malo, inerte, selApagado, casApagada)
	caja := container.New(Columna{Hueco: 8}, dentro, honda)
	env := ConRoles(caja, papel)
	env.Resize(fyne.NewSize(ancho, env.MinSize().Height))
	fuera.Move(fyne.NewPos(0, env.MinSize().Height+8))
	fuera.Resize(fyne.NewSize(ancho, alto))

	var nuevo *Selector
	pintar := func() func(fyne.CanvasObject) (borde, relleno color.NRGBA) {
		img := pintaA(t, escala, ancho, env.MinSize().Height+8+alto, env, fuera)
		return func(e fyne.CanvasObject) (color.NRGBA, color.NRGBA) {
			// El envoltorio va en el origen y su contenido a todo su tamaño.
			p := e.Position()
			if e == malo || e == inerte || e == selApagado || e == nuevo {
				p = p.Add(honda.Position())
			}
			medio := int((p.Y + e.Size().Height/2) * escala)
			return px(img, int(p.X*escala), medio), px(img, int((p.X+3)*escala), medio)
		}
	}
	mirar := pintar()
	for _, c := range []struct {
		que            string
		e              fyne.CanvasObject
		borde, relleno color.NRGBA
	}{
		{"el campo de dentro", dentro, fuerte, blanco},
		{"el campo con error, dos niveles más abajo", malo, peligro, blanco},
		{"el campo apagado, dos niveles más abajo", inerte, apagado, blanco},
		{"el selector apagado, dos niveles más abajo", selApagado, apagado, blanco},
		{"el campo de fuera", fuera, bordeOscuro, superficie},
	} {
		borde, relleno := mirar(c.e)
		if !cerca(borde, c.borde) || !cerca(relleno, c.relleno) {
			t.Errorf("%s pinta el borde %v y el relleno %v; en la web, %v y %v", c.que, borde, relleno, c.borde, c.relleno)
		}
	}

	// Lo que la caja no reasigna es del tema, también dentro.
	for _, c := range []struct {
		que    string
		got    color.NRGBA
		quiero color.NRGBA
	}{
		{"el `text` de dentro", TintasDe(dentro, v).Color("text"), tinta},
		{"el `text` de fuera", TintasDe(fuera, v).Color("text"), color.NRGBA{R: 229, G: 235, B: 236, A: 255}},
		{"el `primary` de dentro", TintasDe(dentro, v).Color("primary"), color.NRGBA{R: 60, G: 196, B: 204, A: 255}},
		{"el fondo de dentro", TintasDe(malo, v).Fondo(""), blanco},
	} {
		if c.got != c.quiero {
			t.Errorf("%s es %v y tendría que ser %v", c.que, c.got, c.quiero)
		}
	}

	// La etiqueta de la casilla apagada, a medias con el blanco de la caja.
	etiquetaApagada := color.NRGBA{R: 140, G: 154, B: 160, A: 255}
	if got := color.NRGBAModel.Convert(test.WidgetRenderer(casApagada).(*eleccionRenderer).texto.Color).(color.NRGBA); !cerca(got, etiquetaApagada) {
		t.Errorf("la etiqueta de la casilla apagada va en %v; en la web, %v", got, etiquetaApagada)
	}

	// Un selector que entra después: con el envoltorio refrescado, es de la caja.
	nuevo = NuevoSelector([]string{"Uno"}, nil).Con(CampoSM)
	honda.Add(nuevo)
	env.Refresh()
	env.Resize(fyne.NewSize(ancho, env.MinSize().Height))
	fuera.Move(fyne.NewPos(0, env.MinSize().Height+8))
	mirar = pintar()
	if borde, relleno := mirar(nuevo); !cerca(borde, fuerte) || !cerca(relleno, blanco) {
		t.Errorf("el selector montado después pinta el borde %v y el relleno %v; dentro de la caja, %v y %v", borde, relleno, fuerte, blanco)
	}
}
