// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElCursorSeQuedaALaVista: en una nota más larga que la ventana, escribir al final, bajar
// con las flechas o buscar llevan el lienzo al cursor, como el navegador en la web; y desplazar
// la nota a mano no la devuelve al cursor hasta que se escribe.
//
// VISTO EN ROJO: solo Mail seguía al cursor. Al final de una nota larga se escribía a ciegas, a
// dos mil píxeles por debajo de la ventana, y buscar algo de ese final no lo enseñaba.
func TestElCursorSeQuedaALaVista(t *testing.T) {
	if conRaza {
		t.Skip("con -race el barrido de cursor y capturas corre sin instrumentar en la pasada 1")
	}
	for _, vista := range []string{"list", "tree", "columns"} {
		t.Run(vista, func(t *testing.T) {
			p, w := montarCaptura(t, 1280, 700, vista)
			n := p.notas[0]
			n.Crudo.Content = strings.Repeat("<p>una línea</p>", 80) + "<p>aguja</p>"
			p.notas[0] = p.deNota(n.Crudo)
			p.lienzo.Seleccionada = n.ID
			p.Repintar()
			w.Canvas().Capture()
			p.abrirEditor(p.notas[0])
			w.Canvas().Capture()
			ed, s := p.edicion.editor, p.desplazador
			drv := fyne.CurrentApp().Driver()
			// dentro es si el cursor se ve entero, y a qué altura de la ventana está.
			dentro := func() (bool, float32) {
				w.Canvas().Capture()
				_, arriba, alto := ed.zona.cajaCursor()
				y := drv.AbsolutePositionForObject(ed.zona).Y + PYZonaEd + arriba
				desde := drv.AbsolutePositionForObject(s).Y
				return y >= desde && y+alto <= desde+s.Size().Height, y
			}
			ed.ancla, ed.cur = ed.fin(), ed.fin()
			ed.escribir(" y más")
			if ok, y := dentro(); !ok {
				t.Errorf("al escribir al final, el cursor queda a %.0f", y)
			}
			for range 30 {
				tecla(ed.zona, fyne.KeyReturn)
			}
			if ok, y := dentro(); !ok {
				t.Errorf("tras treinta Intros, el cursor queda a %.0f", y)
			}
			for range 100 {
				tecla(ed.zona, fyne.KeyUp)
			}
			if ok, y := dentro(); !ok {
				t.Errorf("subiendo con las flechas, el cursor queda a %.0f", y)
			}
			s.ScrollToOffset(fyne.NewPos(0, 900))
			ed.repintar()
			p.Repintar()
			if s.Offset.Y != 900 {
				t.Errorf("desplazada a mano a 900, repintar la lleva a %.0f", s.Offset.Y)
			}
			s.ScrollToTop()
			ed.abrirBuscador()
			ed.buscarEnNota("aguja", 0)
			if s.Offset.Y < 500 {
				t.Errorf("buscar algo del final deja la nota en %.0f", s.Offset.Y)
			}
		})
	}
}

// TestPulsarUnaNotaPoneElCursorAhi: pulsar en mitad de una nota la abre con el cursor en la letra
// pulsada y sin moverla de sitio; lo siguiente que se escribe entra ahí.
//
// VISTO EN ROJO: el cursor iba siempre al final, así que en una nota larga se escribía donde no
// se veía.
func TestPulsarUnaNotaPoneElCursorAhi(t *testing.T) {
	for _, vista := range []string{"list", "tree", "columns"} {
		t.Run(vista, func(t *testing.T) {
			p, w := montarCaptura(t, 1280, 700, vista)
			n := p.notas[0]
			n.Crudo.Content = strings.Repeat("<p>una línea #casa</p>", 80)
			p.notas[0] = p.deNota(n.Crudo)
			p.lienzo.Seleccionada = n.ID
			p.Repintar()
			w.Canvas().Capture()
			p.desplazador.ScrollToOffset(fyne.NewPos(0, 600))
			p.lienzo.alDesplazar()
			w.Canvas().Capture()
			var prosa *Prosa
			recorrerInterno(p.lienzo.vivas[n.ID], func(o fyne.CanvasObject) {
				if x, es := o.(*Prosa); es {
					prosa = x
				}
			})
			l := prosa.maq.Lineas[30]
			prosa.Tapped(&fyne.PointEvent{Position: fyne.NewPos(l.XDe(3), l.Y+l.Alto/2)})
			w.Canvas().Capture()
			if p.edicion == nil {
				t.Fatal("no se ha abierto el editor")
			}
			ed := p.edicion.editor
			if ed.cur != (Pos{l.Bloque, 3}) || ed.haySeleccion() {
				t.Errorf("el cursor está en %v y se ha pulsado el %v", ed.cur, Pos{l.Bloque, 3})
			}
			if p.desplazador.Offset.Y != 600 {
				t.Errorf("abrirla la ha llevado de 600 a %.0f", p.desplazador.Offset.Y)
			}
			if p.lienzo.pulsado != nil {
				t.Error("lo pulsado se queda para la siguiente que se abra")
			}
		})
	}
}

// TestElCursorNoSeQuedaDebajoDelTeclado: en el teléfono, al salir el teclado y al escribir, el
// cursor queda por encima de la barra que va pegada a él.
func TestElCursorNoSeQuedaDebajoDelTeclado(t *testing.T) {
	test.NewTempApp(t)
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	ed := editorNotas(t, strings.Repeat("<p>Una línea de la nota que se alarga</p>", 60))
	ed.portal = nuevoPortal()
	s := container.NewVScroll(ed)
	w := test.NewWindow(container.NewStack(s, ed.portal.c))
	defer w.Close()
	w.Resize(fyne.NewSize(390, 800))
	ed.AlCrecer = s.Refresh
	ed.Pagina = func() fyne.Scrollable { return s }
	// Se pulsa una línea de la mitad de abajo, que el teclado va a tapar.
	q, _ := ed.zona.posEn(fyne.NewPos(100, 700-arribaDe(ed.zona)))
	ed.ponerCursorEn(&q)
	ed.zona.enfocado = true
	visto := func(cuando string) {
		t.Helper()
		_, arriba, alto := ed.zona.cajaCursor()
		if abajo, barra := arribaDe(ed.zona)+PYZonaEd+arriba+alto, arribaDe(ed.barra); abajo > barra {
			t.Errorf("%s, el cursor acaba en %.0f y la barra del teclado empieza en %.0f", cuando, abajo, barra)
		}
	}
	ed.ponerTeclado(300)
	visto("al salir el teclado")
	for range 12 {
		tecla(ed.zona, fyne.KeyReturn)
	}
	visto("tras doce Intros")
}
