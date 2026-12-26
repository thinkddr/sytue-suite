// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// lector mira lo que se ve del modo lectura.
type lector struct {
	*testing.T
	p *Pantalla
	w fyne.Window
}

func (l lector) mando(clave string) *mandoDePase {
	l.Helper()
	return unoDe(l.T, l.w.Content(), func(m *mandoDePase) bool { return m.Nombre == l.p.t(clave) })
}

// seVen son la barrita, la cinta y el panel.
func (l lector) seVen() [3]bool {
	var out [3]bool
	todos(l.w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *mandoDePase:
			out[0] = true
		case *fyne.Container:
			switch x.Layout.(type) {
			case *marcoPantalla:
				out[1] = x.Objects[0].Visible()
			case *conPanel:
				out[2] = x.Objects[0].Visible()
			}
		}
	})
	return out
}

func (l lector) espera(quiero [3]bool, que string) {
	l.Helper()
	if hay := l.seVen(); hay != quiero {
		l.Errorf("%s: barrita, cinta y panel, %v y no %v", que, hay, quiero)
	}
}

func (l lector) cuenta(quiero string) {
	l.Helper()
	unoDe(l.T, l.w.Content(), func(x *canvas.Text) bool { return x.Text == quiero })
}

func TestModoLectura(t *testing.T) {
	defer func(antes bool) { enMac = antes }(enMac)
	enMac = false // en macOS ⌘H esconde la aplicación y no es atajo
	p, _, w := abrirDeVerdad(t, paginasDeTexto(4, "texto"))
	p.Atajos(w.Canvas())
	l := lector{t, p, w}
	solo, todo := [3]bool{true, false, false}, [3]bool{false, true, true}
	l.espera(todo, "al abrir")
	ancho := p.desplazar.Size().Width

	p.barra.Herramienta = Resaltar
	pulsarEnLaCinta(t, p, p.t("pdf.view.read"))
	l.espera(solo, "con su botón")
	if p.barra.Herramienta != Mano {
		t.Error("no suelta la herramienta")
	}
	if a := p.desplazar.Size(); a.Width != ancho+AnchoPanel || a.Height != w.Canvas().Size().Height {
		t.Errorf("al documento se le deja %v", a)
	}
	// Debajo de la última página queda sitio para que la barrita no la tape.
	ultima := p.rejilla.Objects[3]
	if quedan := p.rejilla.MinSize().Height - ultima.Position().Y - ultima.Size().Height; diferentes(quedan, rellenoVisor+sitioDeBarrita) || quedan < 44+tema.Espacio(3) {
		t.Errorf("debajo de la última quedan %v", quedan)
	}

	l.cuenta("1 / 4")
	if !l.mando("pdf.page.prev").Inerte || l.mando("pdf.page.next").Inerte {
		t.Error("en la primera solo se puede seguir")
	}
	m := l.mando("pdf.page.next")
	w.Canvas().Focus(m)
	test.Tap(m)
	l.cuenta("2 / 4")
	if w.Canvas().Focused() != nil {
		t.Error("el teclado se queda en un botón que ya no está")
	}
	test.Tap(l.mando("pdf.page.prev"))
	l.cuenta("1 / 4")
	// Con un mando enfocado, las teclas que no son suyas son del documento.
	l.mando("pdf.zoom.in").TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	l.cuenta("4 / 4")
	if l.mando("pdf.page.prev").Inerte || !l.mando("pdf.page.next").Inerte {
		t.Error("en la última solo se puede volver")
	}
	test.Tap(l.mando("pdf.page.prev"))
	l.cuenta("3 / 4")
	// La pastilla, en medio de la ventana: tanto aire a un lado como al otro.
	primero, ultimo := l.mando("pdf.page.prev"), l.mando("pdf.view.read.leave")
	izq, der := absoluta(primero).X, w.Canvas().Size().Width-absoluta(ultimo).X-ultimo.Size().Width
	if diferentes(izq, der) {
		t.Errorf("la barrita queda a %v de la izquierda y a %v de la derecha", izq, der)
	}
	zoom := p.Zoom
	test.Tap(l.mando("pdf.zoom.in"))
	if p.Zoom <= zoom {
		t.Errorf("acercar deja el zoom en %v", p.Zoom)
	}
	test.Tap(l.mando("pdf.zoom.out"))
	if diferentes(float32(100*p.Zoom), float32(100*zoom)) {
		t.Errorf("alejar deja el zoom en %v", p.Zoom)
	}

	// Se sale con su botón, con Escape, con el «atrás» del teléfono o con lo que pide el panel u
	// otra herramienta.
	test.Tap(l.mando("pdf.view.read.leave"))
	l.espera(todo, "con salir")
	entrar := p.atajos[fyne.KeyH]
	entrar()
	l.espera(solo, "con Ctrl+H")
	entrar()
	l.espera(todo, "con Ctrl+H otra vez")
	for que, sale := range map[string]func(){
		"Escape":           func() { p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape}) },
		"atrás":            func() { p.atras() },
		"buscar":           p.atajos[fyne.KeyF],
		"otra herramienta": func() { p.barra.Herramienta = Lapiz; p.Recomponer() },
	} {
		entrar()
		l.espera(solo, "antes de "+que)
		sale()
		l.espera(todo, "con "+que)
	}

	// Es de este documento.
	entrar()
	p.dejarDocumento()
	if p.soloLaHoja {
		t.Error("el siguiente se abre en modo lectura")
	}
}

// En un teléfono, el panel que estuviera abierto se cierra y no vuelve; y leyendo en una columna
// también queda sitio para la barrita.
func TestModoLecturaEnEstrecho(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, w := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	w.Resize(fyne.NewSize(390, 780))
	hasta(t, func() bool { return p.ancho == 390 })
	p.abrirPanel(PanelBuscar)
	hasta(t, p.enCajon)
	p.alternarLectura()
	if p.PanelAbierto || !p.soloLaHoja || p.hayAlgoDelante() {
		t.Fatalf("con el cajón abierto: panel %v, lectura %v", p.PanelAbierto, p.soloLaHoja)
	}
	l := lector{t, p, w}
	m := l.mando("pdf.view.read.leave")
	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject(m)
	if s := m.Size(); s.Width < 44 || s.Height < 44 || donde.X+s.Width > 390 || donde.Y+s.Height > 780-11 {
		t.Errorf("salir mide %v y está en %v", s, donde)
	}
	test.Tap(m)
	if p.PanelAbierto || p.soloLaHoja {
		t.Error("al salir vuelve el cajón encima de la página")
	}

	p.alternarColumna()
	c := p.enColumna()
	hasta(t, func() bool { return len(c.arribas) > 0 && c.pedidas == 0 && len(c.leidas) > 0 })
	antes := c.alto()
	p.alternarLectura()
	if c.alto() != antes+sitioDeBarrita {
		t.Errorf("la columna mide %v y medía %v", c.alto(), antes)
	}
	// Con un diálogo delante no se cambia nada.
	p.abrirDialogo(DialogoRecuento)
	p.alternarLectura()
	if !p.soloLaHoja {
		t.Error("cambia lo que hay debajo de un diálogo")
	}
}

// ⌘H esconde la aplicación en un Mac: allí ni se engancha ni se anuncia.
func TestElModoLecturaNoTieneTeclaEnUnMac(t *testing.T) {
	antes := enMac
	defer func() { enMac = antes }()
	for _, mac := range []bool{true, false} {
		enMac = mac
		p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
		c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
		p.Atajos(c)
		s := &desktop.CustomShortcut{KeyName: fyne.KeyH, Modifier: fyne.KeyModifierShortcutDefault}
		if f := c.atajos[s.ShortcutName()]; f != nil {
			f(s)
		}
		enLaHoja := slices.ContainsFunc(p.gruposDeAtajos(), func(g ui.GrupoDeAtajos) bool {
			return slices.ContainsFunc(g.Atajos, func(a ui.AtajoDeTeclado) bool { return a.Descripcion == p.t("pdf.view.read") })
		})
		if p.soloLaHoja == mac || enLaHoja == mac {
			t.Errorf("en un Mac %v: lo pone %v y se anuncia %v", mac, p.soloLaHoja, enLaHoja)
		}
	}
}
