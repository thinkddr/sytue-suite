// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// dividida es un documento de doce páginas en dos ventanas, por la mitad de la segunda página.
func dividida(t *testing.T, como division) (*Pantalla, *ventana, *ventana, fyne.Window) {
	t.Helper()
	p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "texto"))
	p.IrA(2)
	p.mover(200)
	p.dividir(como)
	if len(p.ventanas) != 2 {
		t.Fatalf("hay %d ventanas", len(p.ventanas))
	}
	return p, p.ventanas[0], p.ventanas[1], w
}

// enMedioDe es un punto de esa ventana, en la del sistema.
func enMedioDe(v *ventana) fyne.Position {
	t := v.desplazar.Size()
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(v.desplazar).AddXY(t.Width/2, t.Height/2)
}

// Las dos empiezan donde se estaba, cada una ajustada a su sitio y con los mismos dibujos.
func TestLaVistaSeDivide(t *testing.T) {
	for _, como := range []division{ladoALado, arribaYAbajo} {
		p, una, otra, _ := dividida(t, como)
		if p.activa != una || una.PaginaActual != 2 || otra.PaginaActual != 2 {
			t.Fatalf("%d: se miran las páginas %d y %d", como, una.PaginaActual, otra.PaginaActual)
		}
		if a, b := una.desplazar.Offset.Y, otra.desplazar.Offset.Y; a == 0 || math.Abs(float64(a-b)) > 2 {
			t.Errorf("%d: una va por %v y la otra por %v", como, a, b)
		}
		ta, tb := una.desplazar.Size(), otra.desplazar.Size()
		if math.Abs(float64(ta.Width-tb.Width)) > 1 || math.Abs(float64(ta.Height-tb.Height)) > 1 || ta.Width < 200 || ta.Height < 200 {
			t.Errorf("%d: miden %v y %v", como, ta, tb)
		}
		for _, v := range p.ventanas {
			if quiero := float64(v.desplazar.Size().Width-margenAjuste) / p.Contenido.Paginas[1].Ancho; math.Abs(v.Zoom-quiero) > 0.01 {
				t.Errorf("%d: el zoom es %v; al ancho, %v", como, v.Zoom, quiero)
			}
		}
		if una.hojas[1].imagen == nil || una.hojas[1].imagen != otra.hojas[1].imagen {
			t.Errorf("%d: el dibujo de la página no es el mismo en las dos", como)
		}
		p.dividir(sinDividir)
		if len(p.ventanas) != 1 || p.PaginaActual != 2 || una.desplazar.Size().Width < 900 {
			t.Errorf("%d: al juntarlas quedan %d, en la página %d y con %v", como, len(p.ventanas), p.PaginaActual, una.desplazar.Size())
		}
	}
}

// Cada una se desplaza y se amplía por su cuenta, y la cinta y el teclado van a la activa.
func TestCadaVentanaVaPorSuCuenta(t *testing.T) {
	p, una, otra, w := dividida(t, ladoALado)
	antes, zoom := una.desplazar.Offset, una.Zoom

	test.Scroll(w.Canvas(), enMedioDe(otra), 0, -2500)
	if p.activa != una || otra.PaginaActual < 5 || una.desplazar.Offset != antes || una.PaginaActual != 2 || p.barra.Pagina != 2 {
		t.Fatalf("con la rueda en la otra: %d y %d; la cinta, %d", una.PaginaActual, otra.PaginaActual, p.barra.Pagina)
	}
	donde := otra.PaginaActual
	hasta(t, func() bool { return otra.hojas[donde-1].estado == HojaDibujada })

	test.TapCanvas(w.Canvas(), enMedioDe(otra))
	if p.activa != otra || p.ventana != otra || p.barra.Pagina != donde || p.panel.PaginaActual != donde {
		t.Fatalf("al pulsar en ella: la cinta va por la %d y el panel, por la %d", p.barra.Pagina, p.panel.PaginaActual)
	}
	p.CambiarZoom(pasoZoom)
	p.IrA(9)
	if una.Zoom != zoom || una.PaginaActual != 2 || una.desplazar.Offset != antes {
		t.Errorf("lo que se manda a una mueve la otra: %v, página %d", una.Zoom, una.PaginaActual)
	}
	if otra.PaginaActual != 9 || otra.Ajuste != AjusteLibre || una.Ajuste != AjusteAncho {
		t.Errorf("la activa va por la %d, con el ajuste %d", otra.PaginaActual, otra.Ajuste)
	}
	p.dividir(sinDividir)
	if p.activa != otra || p.PaginaActual != 9 {
		t.Errorf("no se queda la activa: página %d", p.PaginaActual)
	}
}

// Lo que se hace en una se ve en las dos, y cada una sigue por donde iba.
func TestLoQueSeHaceSeVeEnLasDosVentanas(t *testing.T) {
	p, una, otra, w := dividida(t, ladoALado)
	test.Scroll(w.Canvas(), enMedioDe(otra), 0, -2500)
	ya, suya := una.desplazar.Offset.Y, otra.desplazar.Offset.Y
	fyne.DoAndWait(func() {
		p.anotar([]AnotacionNueva{{Pagina: 1, Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Color: ColorARGB("#123456"), Grosor: 2}})
	})
	hasta(t, func() bool { return len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	for i, v := range []*ventana{una, otra} {
		if len(v.hojas[1].marcas) != 1 {
			t.Errorf("en la %d hay %d marcas", i, len(v.hojas[1].marcas))
		}
	}
	if a, b := una.desplazar.Offset.Y, otra.desplazar.Offset.Y; a != ya || b != suya {
		t.Errorf("van por %v y %v; iban por %v y %v", a, b, ya, suya)
	}
	p.IrA(2)
	p.elegirComentario(0)
	if una.hojas[1].marco == nil || otra.hojas[1].marco != nil {
		t.Error("lo elegido es solo de la activa")
	}
	p.activar(otra)
	if una.hojas[1].marco != nil || len(p.comentarios) != 0 {
		t.Error("al pasar a la otra sigue elegido")
	}
}

// Lo que se escribe en un campo se ve en la otra según se escribe.
func TestLosCamposEnDosVentanas(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	sitios := len(p.panel.rell.enPagina["nombre"])
	p.dividir(ladoALado)
	en := func(v *ventana) (z *campoHoja) {
		p.con(v, func() { z = zona(t, p, "nombre", 0) })
		return z
	}
	uno, otro := en(p.ventanas[0]), en(p.ventanas[1])
	test.Tap(uno)
	antes := otro.Size()
	teclear(w, " Pérez")
	if !otro.cambiado() || uno == otro || antes.IsZero() || !test.WidgetRenderer(otro).Objects()[0].Visible() {
		t.Error("lo escrito no llega a la otra")
	}
	if n := len(p.panel.rell.enPagina["nombre"]); n != 2*sitios {
		t.Errorf("se avisa a %d sitios y son %d en cada una", n, sitios)
	}
	p.dividir(sinDividir)
	if n := len(p.panel.rell.enPagina["nombre"]); n != sitios {
		t.Errorf("con una sola se avisa a %d sitios y son %d", n, sitios)
	}
}

// La barra se mueve con el teclado y con el puntero, sin dejar ninguna sin sitio.
func TestLaBarraQueSeparaLasVentanas(t *testing.T) {
	p, una, otra, _ := dividida(t, ladoALado)
	s, medio := p.separador, una.desplazar.Size().Width
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if a, b := una.desplazar.Size().Width, otra.desplazar.Size().Width; a <= medio || b >= medio || una.Zoom <= otra.Zoom {
		t.Errorf("con la flecha miden %v y %v", a, b)
	}
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	if p.parte != parteMinima {
		t.Errorf("Inicio la deja en %v", p.parte)
	}
	antes := una.desplazar.Size().Width
	s.Dragged(arrastre(0, 0, 100, 40))
	s.DragEnd()
	if a := una.desplazar.Size().Width; math.Abs(float64(a-antes-100)) > 1 {
		t.Errorf("al arrastrarla cien, crece %v", a-antes)
	}
	s.DoubleTapped(nil)
	if p.parte != 0.5 {
		t.Errorf("el doble clic la deja en %v", p.parte)
	}
}

// En una columna, en un teléfono y con otro documento no hay división.
func TestDondeNoSeDivideLaVista(t *testing.T) {
	p, _, _, w := dividida(t, arribaYAbajo)
	p.alternarColumna()
	if p.division != sinDividir || p.enColumna() == nil {
		t.Error("la columna no la quita")
	}
	p.dividir(ladoALado)
	if p.enColumna() != nil || p.Aviso != p.t("pdf.view.reflow.leave") {
		t.Errorf("al dividir se sigue en la columna: %q", p.Aviso)
	}
	w.Resize(fyne.NewSize(600, 800))
	hasta(t, func() bool { return p.division == sinDividir })
	if n := len(p.barra.botonesDeLectura()); n != 6 {
		t.Errorf("en estrecho se ofrecen %d botones", n)
	}
	w.Resize(fyne.NewSize(1280, 800))
	hasta(t, func() bool { return p.barra.Ancho == 1280 })
	p.dividir(ladoALado)
	p.Cargar()
	if len(p.ventanas) != 1 {
		t.Error("el documento siguiente empieza dividido")
	}
}

// Con las reglas puestas, cada ventana lleva las suyas.
func TestLasReglasDeCadaVentana(t *testing.T) {
	p, una, otra, _ := dividida(t, ladoALado)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas, v.Unidad = true, "pt" })
	p.activar(otra)
	p.IrA(7)
	p.Recomponer()
	origen := func(v *ventana) float64 {
		r, _ := test.WidgetRenderer(v.bandas[1]).(*reglaRenderer)
		return r.origen
	}
	for i, v := range []*ventana{una, otra} {
		if quiero := v.hojas[v.PaginaActual-1].Position().Y - v.desplazar.Offset.Y; math.Abs(origen(v)-float64(quiero)) > 0.5 {
			t.Errorf("la de la %d empieza en %v y su página, en %v", i, origen(v), quiero)
		}
	}
}

// Lo pintado de una página se tira al alejarse de ella; su dibujo, no.
func TestLoPintadoDeLejosSeTira(t *testing.T) {
	p, una, otra, w := dividida(t, ladoALado)
	w.Canvas().Capture()
	if una.hojas[1].hecha == nil || otra.hojas[1].hecha == nil {
		t.Fatal("no se ha pintado")
	}
	p.IrA(12)
	if una.hojas[1].hecha != nil || una.hojas[1].imagen == nil || otra.hojas[1].hecha == nil {
		t.Error("lo de lejos sigue pintado, o se ha tirado lo de la otra")
	}
}

// Al marcar un artículo, las zonas se ven en las dos y los números que las quitan, en la activa.
func TestMarcarUnArticuloConLaVistaDividida(t *testing.T) {
	p, una, otra, w := dividida(t, ladoALado)
	fyne.DoAndWait(func() {
		p.articulos.marcando = true
		p.articulos.zonas = []motor.CajaDeArticulo{{Pagina: 1, Rect: Rect{50, 50, 200, 150}}}
		p.refrescarMarcas()
	})
	mira := func(como string, activa, tapada *ventana) {
		t.Helper()
		if len(activa.hojas[1].marcas) != 1 || len(tapada.hojas[1].marcas) != 1 || len(activa.hojas[1].numeros) != 1 || len(tapada.hojas[1].numeros) != 0 {
			t.Errorf("%s: %d y %d marcas, %d y %d números", como, len(activa.hojas[1].marcas), len(tapada.hojas[1].marcas), len(activa.hojas[1].numeros), len(tapada.hojas[1].numeros))
		}
	}
	mira("al marcar", una, otra)
	test.TapCanvas(w.Canvas(), enMedioDe(otra))
	mira("al pasar a la otra", otra, una)
}
