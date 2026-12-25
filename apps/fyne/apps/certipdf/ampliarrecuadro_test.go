// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// botonDeVer es ese de la pestaña «Vista».
func botonDeVer(t *testing.T, p *Pantalla, clave string) *ui.BotonIcono {
	t.Helper()
	p.barra.Elegir(PestVer)
	var b *ui.BotonIcono
	todos(p.barra.Objeto(), func(o fyne.CanvasObject) {
		if x, ok := sinPista(o).(*ui.BotonIcono); ok && x.Rotulo == p.t(clave) {
			b = x
		}
	})
	if b == nil {
		t.Fatalf("no está «%s»", p.t(clave))
	}
	return b
}

// loQueHayEn es qué página, y qué parte de ella, hay en ese punto de la ventana.
func loQueHayEn(v *ventana, en fyne.Position) (n int, x, y float64) {
	q := v.desplazar.Offset.Add(en)
	for _, h := range v.hojas {
		d, m := q.Subtract(h.Position()), h.Size()
		if d.X >= 0 && d.Y >= 0 && d.X <= m.Width && d.Y <= m.Height {
			return h.Numero(), float64(d.X / m.Width), float64(d.Y / m.Height)
		}
	}
	return 0, 0, 0
}

// Lo que se dibuja llena la ventana y queda en medio, se mire como se mire.
func TestAmpliarUnRecuadro(t *testing.T) {
	for _, c := range []struct {
		que     string
		como    division
		ventana int
		antes   func(*Pantalla)
	}{
		{"una", sinDividir, 0, nil},
		{"con reglas", sinDividir, 0, func(p *Pantalla) { p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas = true }) }},
		{"girada", sinDividir, 0, (*Pantalla).girarVista},
		{"dos páginas", sinDividir, 0, func(p *Pantalla) { p.barra.AlDosPaginas(true) }},
		{"la activa de dos", ladoALado, 0, nil},
		{"la otra", ladoALado, 1, func(p *Pantalla) { p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas = true }) }},
		{"la última de cuatro", enCuatro, 3, nil},
	} {
		t.Run(c.que, func(t *testing.T) {
			p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "texto"))
			if c.antes != nil {
				c.antes(p)
			}
			p.IrA(3)
			p.mover(60)
			p.dividir(c.como)
			botonDeVer(t, p, "pdf.zoom.marquee").Tapped(nil)
			v := p.ventanas[c.ventana]
			ve, zoom := v.desplazar.Size(), v.Zoom
			mide, en := fyne.NewSize(ve.Width/4, ve.Height/5), fyne.NewPos(ve.Width/3, ve.Height/4)
			medio := en.AddXY(mide.Width/2, mide.Height/2)
			n, x, y := loQueHayEn(v, medio)
			if n == 0 {
				t.Fatal("no se ha pulsado en una página")
			}

			origen := fyne.CurrentApp().Driver().AbsolutePositionForObject(v.desplazar)
			test.Drag(w.Canvas(), origen.Add(en).Add(mide), mide.Width, mide.Height)
			if p.activa != v || math.Abs(v.Zoom-zoom*4) > 0.01 || v.Ajuste != AjusteLibre {
				t.Fatalf("va al %v; iba al %v", v.Zoom, zoom)
			}
			n2, x2, y2 := loQueHayEn(v, fyne.NewPos(ve.Width/2, ve.Height/2))
			if n2 != n || math.Abs(x2-x) > 0.004 || math.Abs(y2-y) > 0.004 {
				t.Errorf("en medio hay %d, %.3f y %.3f; era %d, %.3f y %.3f", n2, x2, y2, n, x, y)
			}
			if p.PaginaActual != n || p.barra.Herramienta != Ampliar || p.hojas[0].Herramienta() != Mano {
				t.Errorf("en la %d, con la herramienta %d y, en la hoja, %d", p.PaginaActual, p.barra.Herramienta, p.hojas[0].Herramienta())
			}
			if c.como == enCuatro && (p.ventanas[2].desplazar.Offset.Y != v.desplazar.Offset.Y || p.ventanas[1].desplazar.Offset.X != v.desplazar.Offset.X || p.ventanas[0].Zoom != v.Zoom) {
				t.Error("las de su fila y su columna no van con ella")
			}
		})
	}
}

// Un toque amplía un paso en ese punto y, con Mayúsculas, lo reduce. La herramienta no toca nada:
// vale en un documento que no se deja anotar, y lo demás de la vista sigue como estaba.
func TestAmpliarConUnToque(t *testing.T) {
	antes, con := mayusculas, false
	mayusculas = func() bool { return con }
	t.Cleanup(func() { mayusculas = antes })
	p, _, w := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	p.barra.PuedeAnotar = false
	p.barra.ponerTrazo(cambioDeTrazo{Grosor: new(7)})
	p.girarVista()
	b := botonDeVer(t, p, "pdf.zoom.marquee")
	b.Tapped(nil)
	if p.giro != 90 || !botonDeVer(t, p, "pdf.zoom.marquee").Pulsado {
		t.Fatalf("al cogerla, el giro es %d", p.giro)
	}
	en := fyne.NewPos(p.desplazar.Size().Width*0.6, p.desplazar.Size().Height*0.7)
	pulsar := func() {
		test.TapCanvas(w.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(p.desplazar).Add(en))
	}
	zoom := p.Zoom
	n, x, y := loQueHayEn(p.ventana, en)
	for i, quiero := range []float64{zoom + pasoZoom, zoom + 2*pasoZoom, zoom + pasoZoom} {
		con = i == 2
		pulsar()
		if n2, x2, y2 := loQueHayEn(p.ventana, en); math.Abs(p.Zoom-quiero) > 1e-6 || n2 != n || math.Abs(x2-x) > 0.004 || math.Abs(y2-y) > 0.004 {
			t.Errorf("%d: va al %v, y en ese punto hay %d, %.3f y %.3f; era %d, %.3f y %.3f", i, p.Zoom, n2, x2, y2, n, x, y)
		}
	}
	con = false
	// Un temblor sigue siendo un toque.
	tapa := p.ampliar
	tapa.Dragged(arrastre(102, 102, 2, 2))
	tapa.DragEnd()
	if math.Abs(p.Zoom-zoom-2*pasoZoom) > 1e-6 {
		t.Errorf("con un temblor va al %v", p.Zoom)
	}
	p.ponerZoom(zoomMaximo - pasoZoom/2)
	pulsar()
	if p.Zoom != zoomMaximo {
		t.Errorf("se pasa del máximo: va al %v", p.Zoom)
	}

	p.girarVista()
	if p.barra.Herramienta != Ampliar || p.giro != 180 || p.Aviso != "" {
		t.Errorf("al girar queda la herramienta %d, a %d, y dice %q", p.barra.Herramienta, p.giro, p.Aviso)
	}
	botonDeVer(t, p, "pdf.zoom.marquee").Tapped(nil)
	if p.barra.Herramienta != Mano || p.barra.trazo().grosor != 7 {
		t.Errorf("queda la herramienta %d, con el grosor %d", p.barra.Herramienta, p.barra.trazo().grosor)
	}
}

// Escape a medias lo deja sin dibujar, y después, la herramienta. Lo de debajo no se mueve.
func TestEscapeDejaDeAmpliar(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	p.barra.coger(Ampliar)
	raya := func() *tapaDeAmpliarRenderer { return test.WidgetRenderer(p.ampliar).(*tapaDeAmpliarRenderer) }
	zoom, tapa := p.Zoom, p.ampliar
	tapa.Dragged(arrastre(300, 200, 100, 50))
	tapa.Dragged(arrastre(-40, 90, -340, -110))
	if r := raya().raya; r.Hidden || r.Position() != fyne.NewPos(0, 90) || r.Size() != fyne.NewSize(200, 60) {
		t.Errorf("se dibuja en %v, de %v", r.Position(), r.Size())
	}
	tapa.CancelarArrastre()
	tapa.Dragged(arrastre(500, 400, 100, 50))
	tapa.DragEnd()
	if p.Zoom != zoom || !raya().raya.Hidden {
		t.Errorf("cancelado, amplía al %v", p.Zoom)
	}
	tapa.Dragged(arrastre(500, 400, 100, 50))
	tapa.DragEnd()
	if p.Zoom <= zoom {
		t.Error("tras cancelar uno ya no amplía")
	}
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.barra.Herramienta != Mano {
		t.Error("Escape no vuelve a la mano")
	}
	p.barra.coger(Ampliar)
	if !p.atras() || p.barra.Herramienta != Mano {
		t.Error("ni «atrás»")
	}
}
