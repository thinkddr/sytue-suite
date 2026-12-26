// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// arrastrableMovilEn replica `findObjectAtPositionMatching` de
// `internal/driver/mobile/canvas.go`: recorre en preorden lo visible dentro del
// recorte de cada contenedor desplazable, conserva el descendiente más profundo que
// implemente `fyne.Draggable` o `mobile.Touchable` y devuelve el `fyne.Draggable`
// resultante (nil si el más profundo solo era `Touchable` o ninguno coincidió).
func arrastrableMovilEn(raiz fyne.CanvasObject, pos fyne.Position) fyne.Draggable {
	var hallado fyne.CanvasObject
	var caminar func(o fyne.CanvasObject, origen, clipPos fyne.Position, clipTam fyne.Size)
	caminar = func(o fyne.CanvasObject, origen, clipPos fyne.Position, clipTam fyne.Size) {
		if o == nil || !o.Visible() {
			return
		}
		p := origen.Add(o.Position())
		tam := o.Size()
		if pos.X < clipPos.X || pos.Y < clipPos.Y || pos.X >= clipPos.X+clipTam.Width || pos.Y >= clipPos.Y+clipTam.Height {
			return
		}
		dentro := pos.X >= p.X && pos.Y >= p.Y && pos.X < p.X+tam.Width && pos.Y < p.Y+tam.Height
		recorta := false
		if _, ok := o.(fyne.Scrollable); ok {
			recorta = true
		}
		var hijos []fyne.CanvasObject
		switch x := o.(type) {
		case fyne.Widget:
			r := test.WidgetRenderer(x)
			if _, ok := r.(interface{ IsClip() }); ok {
				recorta = true
			}
			hijos = r.Objects()
		case *fyne.Container:
			hijos = x.Objects
		}
		if recorta && !dentro {
			return
		}
		if dentro {
			switch o.(type) {
			case fyne.Draggable, mobile.Touchable:
				hallado = o
			}
		}
		sigClipPos, sigClipTam := clipPos, clipTam
		if recorta {
			x0 := max(clipPos.X, p.X)
			y0 := max(clipPos.Y, p.Y)
			x1 := min(clipPos.X+clipTam.Width, p.X+tam.Width)
			y1 := min(clipPos.Y+clipTam.Height, p.Y+tam.Height)
			sigClipPos = fyne.NewPos(x0, y0)
			sigClipTam = fyne.NewSize(max(x1-x0, 0), max(y1-y0, 0))
		}
		for _, h := range hijos {
			caminar(h, p, sigClipPos, sigClipTam)
		}
	}
	caminar(raiz, fyne.NewPos(0, 0), fyne.NewPos(0, 0), raiz.Size())
	d, _ := hallado.(fyne.Draggable)
	return d
}

// TestDesplazaLadoArrastraConElDedoYCedeElVertical: en el móvil el driver táctil solo
// busca `fyne.Draggable` (nunca llama a `Scrolled` con un dedo). Arrastrar sobre un
// botón interior alcanza `DesplazaLado`, corre el contenido en horizontal con aviso a
// `AlDesplazar` y sin pulsar el botón, y cede el gesto vertical al desplazador exterior.
func TestDesplazaLadoArrastraConElDedoYCedeElVertical(t *testing.T) {
	defer TactilDePrueba(true)()
	pulsado := false
	botones := make([]fyne.CanvasObject, 0, 8)
	for range 8 {
		b := NuevoBoton("Acción larga", func() { pulsado = true })
		botones = append(botones, b)
	}
	alto := canvas.NewRectangle(color.Black)
	alto.SetMinSize(fyne.NewSize(200, 900))
	var pag *container.Scroll
	avisos := 0
	lado := NuevoDesplazaLado(container.New(Fila{Hueco: 4}, botones...), 0, func() fyne.Scrollable { return pag })
	lado.AlDesplazar = func() { avisos++ }
	pag = container.NewVScroll(container.New(Columna{Hueco: 8}, lado, alto))
	w := test.NewTempWindow(t, pag)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(240, 300))

	if lado.AnchoContenido() <= 240 {
		t.Fatalf("la fila cabe entera (%g <= 240): la prueba no mide desplazamiento", lado.AnchoContenido())
	}
	d := arrastrableMovilEn(w.Canvas().Content(), fyne.NewPos(60, 22))
	if d != lado {
		t.Fatalf("sobre un botón de la tira el driver móvil alcanza %T y no *DesplazaLado", d)
	}
	d.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-90, 6)})
	d.DragEnd()
	if lado.X() != 90 || avisos == 0 || pulsado {
		t.Fatalf("tras arrastrar -90 px: X=%g, avisos=%d, pulsado=%v", lado.X(), avisos, pulsado)
	}
	// En vertical manda la página exterior (`Afuera`).
	d.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-4, -120)})
	d.DragEnd()
	if pag.Offset.Y != 120 || lado.X() != 90 {
		t.Fatalf("el gesto vertical dejó pag.Offset.Y=%g y lado.X=%g", pag.Offset.Y, lado.X())
	}
}

// TestDesplazaLadoSinAfueraEncuentraLaPagina: sin `Afuera` —las categorías del TPV, las
// cintas de los editores— el arrastre vertical del dedo mueve la página que hay debajo; con
// ratón, donde se desplaza con la rueda, no cambia nada.
//
// EN ROJO, deducido leyendo y sin ejecutar: sin `ceder`, la página se queda en 0.
func TestDesplazaLadoSinAfueraEncuentraLaPagina(t *testing.T) {
	for _, tactil := range []bool{true, false} {
		restaurar := TactilDePrueba(tactil)
		ancho, alto := canvas.NewRectangle(color.Black), canvas.NewRectangle(color.Black)
		ancho.SetMinSize(fyne.NewSize(900, 44))
		alto.SetMinSize(fyne.NewSize(100, 900))
		lado := NuevoDesplazaLado(ancho, 0, nil)
		pag := container.NewVScroll(container.New(Columna{Hueco: 8}, lado, alto))
		w := test.NewTempWindow(t, pag)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(240, 300))
		en := fyne.PointEvent{AbsolutePosition: fyne.NewPos(60, 22)}
		lado.Dragged(&fyne.DragEvent{PointEvent: en, Dragged: fyne.NewDelta(-4, -120)})
		lado.DragEnd()
		quiero := float32(0)
		if tactil {
			quiero = 120
		}
		if pag.Offset.Y != quiero {
			t.Errorf("con tactil %v la página va a %v; quiero %v", tactil, pag.Offset.Y, quiero)
		}
		if lado.pagina != nil || lado.buscada {
			t.Error("al soltar sigue apuntando a la página")
		}
		restaurar()
	}
}

// TestDesplazaLadoDejaElArrastreDelRatonARaton: en el escritorio, con Raton, arrastrar
// encima es de Raton —un editor que selecciona—, en SU sistema y con su DragEnd, y el
// contenido no se corre; la rueda de lado lo sigue corriendo. En el teléfono el dedo
// desplaza aunque haya Raton.
// VISTO EN ROJO sin pasarle el arrastre (el contenido se corría), sin llevar la posición a
// su sistema y pasándoselo también en el teléfono.
func TestDesplazaLadoDejaElArrastreDelRatonARaton(t *testing.T) {
	ancho := canvas.NewRectangle(color.Black)
	ancho.SetMinSize(fyne.NewSize(600, 40))
	lado := NuevoDesplazaLado(ancho, 0, nil)
	raton := &arrastreApuntado{}
	raton.ExtendBaseWidget(raton)
	lado.Raton = raton
	lado.Move(fyne.NewPos(30, 50))
	lado.Resize(fyne.NewSize(200, 40))
	w := test.NewTempWindow(t, container.NewStack(raton, container.NewWithoutLayout(lado)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(300, 200))

	lado.Dragged(&fyne.DragEvent{Position: fyne.NewPos(10, 5), Dragged: fyne.NewDelta(-40, 0)})
	lado.DragEnd()
	if lado.X() != 0 || len(raton.en) != 1 || raton.en[0] != fyne.NewPos(40, 55) || !raton.fin {
		t.Fatalf("con el ratón: X=%g, Raton recibió %v (fin %v)", lado.X(), raton.en, raton.fin)
	}
	lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-50, 0)})
	if lado.X() != 50 {
		t.Fatalf("la rueda de lado deja X=%g", lado.X())
	}
	defer TactilDePrueba(true)()
	lado.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-30, 0)})
	if lado.X() != 80 || len(raton.en) != 1 {
		t.Fatalf("con el dedo: X=%g, Raton recibió %v", lado.X(), raton.en)
	}
}

// arrastreApuntado apunta dónde le llega cada arrastre.
type arrastreApuntado struct {
	widget.BaseWidget
	en  []fyne.Position
	fin bool
}

func (a *arrastreApuntado) Dragged(e *fyne.DragEvent) { a.en = append(a.en, e.Position) }
func (a *arrastreApuntado) DragEnd()                  { a.fin = true }
func (a *arrastreApuntado) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// TestDesplazaLadoAvisaSiCambiaLoQueEsconde: AlDesplazar avisa también cuando el
// contenido o la ventana cambian de ancho sin que cambie el desplazamiento. La cinta del
// editor rehace sus pestañas al elegir otra —la elegida, en negrita, es más ancha— en una
// tira del mismo tamaño, y el difuminado de ui.ConFundidos se quedaba con lo que
// escondía la fila de antes: encendido sobre una tira que ya cabía, o apagado sobre una
// que ya no.
func TestDesplazaLadoAvisaSiCambiaLoQueEsconde(t *testing.T) {
	relleno := canvas.NewRectangle(color.Black)
	relleno.SetMinSize(fyne.NewSize(100, 20))
	d := NuevoDesplazaLado(relleno, 0, nil)
	avisos := 0
	d.AlDesplazar = func() { avisos++ }
	w := test.NewTempWindow(t, container.NewWithoutLayout(d))
	d.Resize(fyne.NewSize(200, 20))
	antes := avisos
	relleno.SetMinSize(fyne.NewSize(300, 20))
	d.Refresh()
	if d.X() != 0 || avisos == antes {
		t.Fatalf("el contenido pasó de caber a no caber sin aviso (x=%g, avisos %d→%d)", d.X(), antes, avisos)
	}
	antes = avisos
	d.Resize(fyne.NewSize(400, 20))
	if avisos == antes {
		t.Fatal("la tira se ensanchó hasta caber sin aviso")
	}
	_ = w
}
