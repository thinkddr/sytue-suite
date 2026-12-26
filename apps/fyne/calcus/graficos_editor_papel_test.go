// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	temafyne "fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLosControlesDelEditorDelGraficoSonDePapel: el editor del gráfico (ChartEditor) va
// dentro de `.sytue-papel`, así que sus campos, su selector, sus casillas y sus botones
// pintan los roles del papel en los DOS temas; lo que la clase no reasigna sigue al tema.
// Las cuentas son las de papel_test.go (`bordePapel`, `tintaPapel`, `sutilPapel`,
// `pasoPapel`), y además:
//
//	border-strong, accent-800 al 54 % sobre el blanco:
//	  0,54·255 = 137,7 → α = 138/255 = 0,5412
//	  255 + 0,5412·(26 − 255) = 131,07
//	  255 + 0,5412·(53 − 255) = 145,68
//	  255 + 0,5412·(65 − 255) = 152,18   → (131, 146, 152)
//	el `border` del botón apagado (`disabled:opacity-40`) sobre el blanco del papel:
//	  255 + 0,4·(227 − 255) = 243,8
//	  255 + 0,4·(230 − 255) = 245,0
//	  255 + 0,4·(232 − 255) = 245,8      → (244, 245, 246)
//	`danger` #c34134 = (195, 65, 52), el mismo en los dos temas; la casilla nativa de
//	Chromium, borde #767676 y fondo blanco en claro y #858585 sobre #3b3b3b en oscuro
//	(`color-scheme: dark`), con el acento `primary`: #0f7680 en claro y #3cc4cc en oscuro.
//
// Chromium 158 (Input, Select y Checkbox de @sytue/ui con las clases de Chart.tsx, dentro
// de la tarjeta `.sytue-papel`; superficie-hoja.css cargada), igual en claro y en oscuro
// salvo la casilla: el campo y el selector con relleno (255, 255, 255), borde (131, 146,
// 152), texto rgb(26, 53, 65), marca de agua rgb(84, 101, 105) y cursor (`caret-color`)
// rgb(26, 53, 65), el del texto; el campo con el puntero encima, borde (84, 101, 105); el
// rango malo, borde (195, 65, 52); la etiqueta de la casilla, rgb(26, 53, 65); los botones
// con relleno (255, 255, 255), borde (227, 230, 232) y texto rgb(26, 53, 65), con el
// puntero encima (240, 242, 243), y apagado el borde (243, 244, 245). La casilla: borde
// (118, 118, 118) y fondo (255, 255, 255) en claro; (133, 133, 133) y (59, 59, 59) en
// oscuro; marcada, (15, 118, 128) y (60, 196, 204).
//
// Se mira recién abierto y después de rehacerse —otro tipo de gráfico y luego el rango
// malo—, que es cuando el editor monta controles nuevos dentro de los roles.
//
// VISTO EN ROJO (2026-12-14), con `go test -overlay` y una copia tocada de cada fichero:
// el editor de antes, sin roles (bordes (130, 137, 139), los del tema claro); rehacer
// refrescando el cuerpo en vez del editor (los controles nuevos, (130, 137, 139) «con otro
// tipo»); los bordes crudos, sin aplanar sobre el blanco ((55, 69, 76)); el papel sin
// `text-subtle` (marca de agua y puntero encima en (163, 174, 177), en oscuro); TintasDe que
// no mira los roles; el `widget.Entry` sin ellos (su texto en (15, 29, 32) y (229, 235,
// 236)); el selector, la etiqueta de la casilla, el botón y el campo pidiendo cada uno al
// tema (texto (15, 29, 32), borde del botón (221, 223, 224)); el botón apagado compuesto
// sobre la superficie del tema ((108, 112, 114) en oscuro); la casilla nativa clara dentro
// del papel (en oscuro, borde (118, 118, 118) y fondo blanco); y la muestra de color con el
// filete del tema. Trece de trece. Y en la revisión, el cursor del `widget.Entry` con la
// tinta del tema, que en oscuro dejaba un cursor (229, 235, 236) invisible sobre el blanco
// del papel ((15, 29, 32) en claro): no lo veía ninguna comprobación, y ahora sí.
func TestLosControlesDelEditorDelGraficoSonDePapel(t *testing.T) {
	fuerte := color.NRGBA{R: 131, G: 146, B: 152, A: 255}
	apagado := color.NRGBA{R: 244, G: 245, B: 246, A: 255}
	peligro := color.NRGBA{R: 195, G: 65, B: 52, A: 255}
	for _, modo := range []struct {
		nombre                     string
		bordeCasilla, fondoCasilla color.NRGBA
		acento                     color.NRGBA
	}{
		{"claro", color.NRGBA{R: 118, G: 118, B: 118, A: 255}, blanco, color.NRGBA{R: 15, G: 118, B: 128, A: 255}},
		{"oscuro", color.NRGBA{R: 133, G: 133, B: 133, A: 255}, color.NRGBA{R: 59, G: 59, B: 59, A: 255}, color.NRGBA{R: 60, G: 196, B: 204, A: 255}},
	} {
		conModo(t, modo.nombre)
		c := lienzoDePrueba()
		if !c.Cargar(libroConGrafico) {
			t.Fatal("no se abrió el libro")
		}
		g, _ := nuevaTarjetaGrafico(c, "g1").grafico()
		g.Labels = true // una casilla marcada
		ed := nuevoEditorGrafico(c, g, []string{"Ventas", "Coste"}, func(map[string]any) {}, func() {})

		for _, paso := range []struct {
			que   string
			hacer func(controles)
		}{
			{"recién abierto", func(controles) {}},
			{"con otro tipo", func(x controles) { x.selectores[0].AlElegir(2) }}, // líneas: rehace
			{"con el rango malo", func(x controles) { x.entradas[1].PonerTexto("A1:") }},
		} {
			paso.hacer(controlesDe(ed))
			que := modo.nombre + ", " + paso.que
			img, x := pintaEditor(t, ed)
			if len(x.selectores) == 0 || len(x.entradas) < 3 || len(x.casillas) < 2 || len(x.botones) != 2 {
				t.Fatalf("%s: el editor tiene %d selectores, %d campos, %d casillas y %d botones: la prueba no mira lo que cree",
					que, len(x.selectores), len(x.entradas), len(x.casillas), len(x.botones))
			}
			caja := func(nombre string, o fyne.CanvasObject, relleno, borde color.NRGBA) {
				t.Helper()
				p, tam := x.pos[o], o.Size()
				for _, m := range []struct {
					que    string
					x, y   float32
					quiero color.NRGBA
				}{
					{"el borde izquierdo", p.X + 0.25, p.Y + tam.Height/2, borde},
					{"el borde de arriba", p.X + tam.Width/2, p.Y + 0.25, borde},
					{"el relleno", p.X + 3, p.Y + tam.Height/2, relleno},
				} {
					if got := px(img, m.x, m.y); !cerca(got, m.quiero) {
						t.Errorf("%s: %s, en %s, pinta %v y en la web %v", que, m.que, nombre, got, m.quiero)
					}
				}
			}
			caja("el selector de tipo", x.selectores[0], blanco, fuerte)
			caja("el campo del título", x.entradas[0], blanco, fuerte)
			rango := blanco
			bordeRango := fuerte
			if paso.que == "con el rango malo" {
				bordeRango = peligro
			}
			caja("el campo del rango", x.entradas[1], rango, bordeRango)
			aplicar, cancelar := x.botones[0], x.botones[1]
			caja("«Cancelar»", cancelar, blanco, bordePapel)
			if aplicar.Inerte {
				caja("«Aplicar», apagado", aplicar, blanco, apagado)
			} else {
				caja("«Aplicar»", aplicar, blanco, bordePapel)
			}
			if paso.que == "con el rango malo" && !aplicar.Inerte {
				t.Errorf("%s: con el rango malo «Aplicar» no se apaga", que)
			}

			// Las tintas: el texto del selector, la del campo y su marca de agua (que el
			// `widget.Entry` pide a su tema), la etiqueta de la casilla y la de los botones.
			for _, tinta := range []struct {
				que    string
				got    color.Color
				quiero color.NRGBA
			}{
				{"el texto del selector", rotuloSelector(t, x.selectores[0]), tintaPapel},
				{"el texto del campo", temafyne.CurrentForWidget(campoDe(t, x.entradas[1])).Color(temafyne.ColorNameForeground, temafyne.VariantLight), tintaPapel},
				{"la marca de agua del título", temafyne.CurrentForWidget(campoDe(t, x.entradas[0])).Color(temafyne.ColorNamePlaceHolder, temafyne.VariantLight), sutilPapel},
				// El cursor de Fyne es el `primary` de su tema; en la web, el color del texto.
				{"el cursor del campo", temafyne.CurrentForWidget(campoDe(t, x.entradas[1])).Color(temafyne.ColorNamePrimary, temafyne.VariantLight), tintaPapel},
				{"la etiqueta de la casilla", etiquetaCasilla(t, x.casillas[0]), tintaPapel},
				{"el rótulo de «Cancelar»", rotuloBoton(t, cancelar), tintaPapel},
			} {
				if got := color.NRGBAModel.Convert(tinta.got).(color.NRGBA); got != tinta.quiero {
					t.Errorf("%s: %s va en %v y en la web %v", que, tinta.que, got, tinta.quiero)
				}
			}

			// Las muestras del color de cada serie: su filete es el `border` del papel, el
			// `border-[var(--sytue-border)]` del `<select>` de la web. El píxel de dentro del
			// filete: el de fuera es el borde del círculo, a medias con el gris.
			if len(x.muestras) != 2 {
				t.Fatalf("%s: el editor tiene %d muestras de color y las series son dos", que, len(x.muestras))
			}
			for _, m := range x.muestras {
				p := x.pos[m]
				if got := px(img, p.X+0.75, p.Y+m.Size().Height/2); !cerca(got, bordePapel) {
					t.Errorf("%s: el filete de la muestra de color pinta %v y en la web %v", que, got, bordePapel)
				}
			}

			// La casilla es la nativa del TEMA: la clase no cambia el `color-scheme`.
			for _, cs := range x.casillas {
				p, tam := x.pos[cs], fyne.NewSize(ui.LadoEleccion, ui.LadoEleccion)
				y := p.Y + (cs.Size().Height-tam.Height)/2
				borde, relleno := modo.bordeCasilla, modo.fondoCasilla
				if cs.Marcada {
					borde, relleno = modo.acento, modo.acento
				}
				if got := px(img, p.X+0.25, y+tam.Height/2); !cerca(got, borde) {
					t.Errorf("%s: el borde de la casilla %q pinta %v y en la web %v", que, cs.Etiqueta, got, borde)
				}
				if !cs.Marcada {
					if got := px(img, p.X+3, y+3); !cerca(got, relleno) {
						t.Errorf("%s: el fondo de la casilla %q pinta %v y en la web %v", que, cs.Etiqueta, got, relleno)
					}
				}
			}
		}

		// Con el puntero encima: el borde del campo pasa al `text-subtle` del papel y el
		// relleno del botón a su `bg-subtle`.
		x := controlesDe(ed)
		x.entradas[0].MouseIn(&desktop.MouseEvent{})
		x.botones[1].MouseIn(&desktop.MouseEvent{})
		img, x := pintaEditor(t, ed)
		p := x.pos[x.entradas[0]]
		if got := px(img, p.X+0.25, p.Y+x.entradas[0].Size().Height/2); !cerca(got, sutilPapel) {
			t.Errorf("%s: el campo con el puntero encima tiene el borde %v y en la web %v", modo.nombre, got, sutilPapel)
		}
		p = x.pos[x.botones[1]]
		if got := px(img, p.X+3, p.Y+x.botones[1].Size().Height/2); !cerca(got, pasoPapel) {
			t.Errorf("%s: «Cancelar» con el puntero encima pinta %v y en la web %v", modo.nombre, got, pasoPapel)
		}
		x.entradas[0].MouseOut()
		x.botones[1].MouseOut()
	}
}

// controles son los del editor, en orden, con su posición en la captura de pintaEditor.
type controles struct {
	selectores []*ui.Selector
	entradas   []*ui.Entrada
	casillas   []*ui.Eleccion
	botones    []*editor.BotonPequeno
	muestras   []*ui.MuestraColor
	pos        map[fyne.CanvasObject]fyne.Position
}

// margenEditor es lo que el editor se separa del borde de la captura, sobre gris: lo que el
// editor no pinte se ve gris, no blanco.
const margenEditor = 10

func controlesDe(ed *editorGrafico) controles {
	x := controles{pos: map[fyne.CanvasObject]fyne.Position{}}
	var recorrer func(o fyne.CanvasObject, base fyne.Position)
	recorrer = func(o fyne.CanvasObject, base fyne.Position) {
		p := base.Add(o.Position())
		x.pos[o] = p
		switch w := o.(type) {
		case *ui.Selector:
			x.selectores = append(x.selectores, w)
		case *ui.Entrada:
			x.entradas = append(x.entradas, w)
		case *ui.Eleccion:
			x.casillas = append(x.casillas, w)
		case *editor.BotonPequeno:
			x.botones = append(x.botones, w)
		case *ui.MuestraColor:
			x.muestras = append(x.muestras, w)
		case *fyne.Container:
			for _, h := range w.Objects {
				recorrer(h, p)
			}
		}
	}
	recorrer(ed.cuerpo, ed.Position())
	return x
}

// pintaEditor pinta el editor al ancho de la tarjeta de la web (322) sobre gris, y devuelve
// la captura y sus controles ya colocados.
func pintaEditor(t *testing.T, ed *editorGrafico) (image.Image, controles) {
	t.Helper()
	const ancho = 322
	tam := fyne.NewSize(ancho, ed.MinSize().Height)
	ed.Resize(tam)
	ed.Move(fyne.NewPos(margenEditor, margenEditor))
	gris := fcanvas.NewRectangle(grisDeFondo)
	gris.Resize(fyne.NewSize(tam.Width+2*margenEditor, tam.Height+2*margenEditor))
	img := pinta(t, tam.Width+2*margenEditor, tam.Height+2*margenEditor, gris, ed)
	guarda(t, img)
	return img, controlesDe(ed)
}

// rotuloSelector es la tinta del texto del selector, tal como queda en su renderer.
func rotuloSelector(t *testing.T, s *ui.Selector) color.Color {
	t.Helper()
	for _, o := range test.WidgetRenderer(s).Objects() {
		if tx, ok := o.(*fcanvas.Text); ok && tx.Text == s.Valor() {
			return tx.Color
		}
	}
	t.Fatalf("el selector no pinta su valor %q", s.Valor())
	return nil
}

// campoDe es el `widget.Entry` de la entrada: el que pide al tema su tinta y su marca.
func campoDe(t *testing.T, e *ui.Entrada) fyne.CanvasObject {
	t.Helper()
	var campo fyne.CanvasObject
	var buscar func(o fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		if campo != nil {
			return
		}
		if _, ok := o.(fyne.Focusable); ok && o != fyne.CanvasObject(e) {
			campo = o
			return
		}
		switch w := o.(type) {
		case *fyne.Container:
			for _, h := range w.Objects {
				buscar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(w).Objects() {
				buscar(h)
			}
		}
	}
	buscar(e)
	if campo == nil {
		t.Fatal("la entrada no tiene editor dentro")
	}
	return campo
}

// etiquetaCasilla es la tinta de la etiqueta de la casilla.
func etiquetaCasilla(t *testing.T, e *ui.Eleccion) color.Color {
	t.Helper()
	for _, o := range test.WidgetRenderer(e).Objects() {
		if tx, ok := o.(*fcanvas.Text); ok && tx.Text == e.Etiqueta {
			return tx.Color
		}
	}
	t.Fatalf("la casilla no pinta su etiqueta %q", e.Etiqueta)
	return nil
}

// rotuloBoton es la tinta del rótulo del botón.
func rotuloBoton(t *testing.T, b *editor.BotonPequeno) color.Color {
	t.Helper()
	for _, o := range test.WidgetRenderer(b).Objects() {
		if tx, ok := o.(*fcanvas.Text); ok && tx.Text == b.Texto {
			return tx.Color
		}
	}
	t.Fatalf("el botón no pinta su rótulo %q", b.Texto)
	return nil
}
