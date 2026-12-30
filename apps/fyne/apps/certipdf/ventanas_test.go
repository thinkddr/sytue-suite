// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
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
	p.con(otra, p.Recomponer)
	if p.activa != una || otra.PaginaActual < 5 || una.desplazar.Offset != antes || una.PaginaActual != 2 || p.barra.Pagina != 2 || p.panel.PaginaActual != 2 {
		t.Fatalf("con la rueda en la otra: %d y %d; la cinta, %d, y el panel, %d", una.PaginaActual, otra.PaginaActual, p.barra.Pagina, p.panel.PaginaActual)
	}
	donde := otra.PaginaActual
	hasta(t, func() bool { return otra.hojas[donde-1].estado == HojaDibujada })

	test.TapCanvas(w.Canvas(), enMedioDe(otra))
	if p.activa != otra || p.ventana != otra || p.barra.Pagina != donde || !p.panel.miniaturas[donde].actual || p.panel.desplazador.Offset.Y == 0 {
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
		p.comentar([]AnotacionNueva{{Pagina: 1, Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Color: ColorARGB("#123456"), Grosor: 2}})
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
	// Al volver a leerlo, ninguna de las dos se queda en blanco mientras llega lo nuevo.
	fyne.DoAndWait(func() {
		c := *p.Contenido
		p.PonerContenido(&c)
		if una.hojas[1].imagen == nil || otra.hojas[1].imagen == nil || otra.hojas[1].marco != nil {
			t.Error("al volver a leer el documento, la otra se queda sin dibujo, o con lo elegido")
		}
	})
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
	p.dividir(enCuatro)
	p.dividir(ladoALado)
	if n := len(p.panel.rell.enPagina["nombre"]); n != 2*sitios {
		t.Errorf("de cuatro a dos se avisa a %d sitios y son %d en cada una", n, sitios)
	}
	p.dividir(sinDividir)
	if n := len(p.panel.rell.enPagina["nombre"]); n != sitios {
		t.Errorf("con una sola se avisa a %d sitios y son %d", n, sitios)
	}
}

// La barra se mueve con el teclado y con el puntero, sin dejar ninguna sin sitio.
func TestLaBarraQueSeparaLasVentanas(t *testing.T) {
	p, una, otra, _ := dividida(t, ladoALado)
	s, medio := p.separadores[0], una.desplazar.Size().Width
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if a, b := una.desplazar.Size().Width, otra.desplazar.Size().Width; a <= medio || b >= medio || una.Zoom <= otra.Zoom {
		t.Errorf("con la flecha miden %v y %v", a, b)
	}
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	if p.partes[0] != parteMinima {
		t.Errorf("Inicio la deja en %v", p.partes[0])
	}
	antes := una.desplazar.Size().Width
	s.Dragged(arrastre(0, 0, 100, 40))
	s.DragEnd()
	if a := una.desplazar.Size().Width; math.Abs(float64(a-antes-100)) > 1 {
		t.Errorf("al arrastrarla cien, crece %v", a-antes)
	}
	s.DoubleTapped(nil)
	if p.partes[0] != 0.5 {
		t.Errorf("el doble clic la deja en %v", p.partes[0])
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
	if n := len(p.barra.botonesDeLectura()); n != 7 {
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

// La copia girada de una página se tira al alejarse de ella; su dibujo, no.
func TestLaGiradaDeLejosSeTira(t *testing.T) {
	p, una, otra, w := dividida(t, ladoALado)
	p.ponerGiro(90)
	otra.hojas[1].ponerGiro(90)
	w.Canvas().Capture()
	if una.hojas[1].girada == nil || otra.hojas[1].girada == nil {
		t.Fatal("no se ha pintado")
	}
	p.IrA(12)
	if una.hojas[1].girada != nil || una.hojas[1].imagen == nil || otra.hojas[1].girada == nil {
		t.Error("la girada de lejos sigue ahí, o se ha tirado la de la otra")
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

// En cuatro, las de una fila van a la misma altura, las de una columna al mismo ancho, y el zoom es
// de todas.
func TestLaVistaSeDivideEnCuatro(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "texto"))
	zoom := p.Zoom
	p.dividir(enCuatro)
	if len(p.ventanas) != 4 || p.Ajuste != AjusteLibre || p.Zoom != zoom {
		t.Fatalf("hay %d ventanas, con el ajuste %d y al %v; iba al %v", len(p.ventanas), p.Ajuste, p.Zoom, zoom)
	}
	v := slices.Clone(p.ventanas)
	en := func(i int) fyne.Position { return v[i].desplazar.Offset }
	p.CambiarZoom(1.5)
	for i := range v {
		if v[i].Zoom != p.Zoom || v[i].hojas[0].Size() != v[0].hojas[0].Size() {
			t.Fatalf("la %d va al %v y la activa, al %v", i, v[i].Zoom, p.Zoom)
		}
	}
	test.Scroll(w.Canvas(), enMedioDe(v[3]), 0, -3000)
	if a := en(3).Y; a == 0 || en(2).Y != a || en(0).Y != 0 || en(1).Y != 0 || p.activa != v[0] {
		t.Errorf("a lo alto van por %v, %v, %v y %v", en(0), en(1), en(2), en(3))
	}
	if v[2].PaginaActual != v[3].PaginaActual || v[2].PaginaActual == v[0].PaginaActual {
		t.Errorf("la que va con ella está en la %d, y ella, en la %d", v[2].PaginaActual, v[3].PaginaActual)
	}
	izquierda := en(0).X
	test.Scroll(w.Canvas(), enMedioDe(v[1]), -120, 0)
	if a := en(1).X; a == izquierda || en(3).X != a || en(0).X != izquierda || en(2).X != izquierda {
		t.Errorf("a lo ancho van por %v, %v, %v y %v", en(0), en(1), en(2), en(3))
	}
	// Con las flechas no avisa el desplazador.
	p.desplazarConTeclado(fyne.KeyRight)
	if en(0).X == izquierda || en(2).X != en(0).X {
		t.Errorf("con la flecha van por %v y %v", en(0), en(2))
	}

	antes := [2]float32{en(2).Y / v[2].rejilla.MinSize().Height, en(0).Y}
	p.CambiarZoom(-0.5)
	if a := en(2).Y / v[2].rejilla.MinSize().Height; en(3).Y != en(2).Y || math.Abs(float64(a-antes[0])) > 0.01 || en(0).Y != antes[1] {
		t.Errorf("al cambiar el zoom, la de abajo pasa del %v al %v", antes[0], a)
	}
	p.PonerAjuste(AjusteAncho)
	if quiero := float64(v[0].desplazar.Size().Width-margenAjuste) / p.Contenido.Paginas[0].Ancho; math.Abs(v[3].Zoom-quiero) > 0.01 || p.Ajuste != AjusteLibre || p.barra.Ajuste != AjusteLibre {
		t.Errorf("ajustadas a la activa van al %v, y son %v", v[3].Zoom, quiero)
	}
	p.PonerAjuste(AjusteAncho)
	if p.Ajuste != AjusteLibre {
		t.Error("al pedirlo otra vez, la activa se queda ajustada y las demás no")
	}

	p.separadores[1].TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if a, b := v[0].desplazar.Size(), v[2].desplazar.Size(); a.Height <= b.Height || a.Width != b.Width || a.Height != v[1].desplazar.Size().Height {
		t.Errorf("la de arriba mide %v y la de abajo, %v", a, b)
	}

	// Al volver a dos queda la activa y la que iba por otro sitio.
	p.activar(v[1])
	p.dividir(ladoALado)
	if len(p.ventanas) != 2 || p.ventanas[0] != v[1] || p.ventanas[1] != v[2] {
		t.Errorf("quedan %d", len(p.ventanas))
	}
}

// hojaEn coincide con el barrido lineal (también en vista doble) y desplazar en cuatro ventanas
// sincroniza la fila de la activa (cinta y miniaturas) y evita trabajo vertical al desplazarse a lo ancho.
func TestHojaEnBiseccionYDesplazamientoEnCuatro(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "texto"))
	p.dividir(enCuatro)
	v := slices.Clone(p.ventanas)
	// Comprobar bisección en cada página.
	for _, h := range v[0].hojas {
		centro := h.Position().Y + h.Size().Height/2
		if got := hojaEn(v[0].hojas, centro, 1); got == nil || got.Numero() != h.Numero() {
			t.Fatalf("hojaEn(%v) = %v; quería página %d", centro, got, h.Numero())
		}
	}
	// Desplazar la pareja de fila de la activa (v[1]) arrastra a v[0] (activa) y actualiza la cinta.
	test.Scroll(w.Canvas(), enMedioDe(v[1]), 0, -2500)
	if v[0].PaginaActual != v[1].PaginaActual || v[0].PaginaActual == 1 {
		t.Fatalf("fila activa en página %d y pareja en %d", v[0].PaginaActual, v[1].PaginaActual)
	}
	if p.barra.Pagina != v[0].PaginaActual || p.panel.PaginaActual != v[0].PaginaActual {
		t.Errorf("cinta=%d panel=%d; activa=%d", p.barra.Pagina, p.panel.PaginaActual, v[0].PaginaActual)
	}
	if p.llevando {
		t.Error("p.llevando quedó activo tras el desplazamiento")
	}
	// Desplazar solo en horizontal sincroniza la columna sin cambiar páginas.
	p.CambiarZoom(1.5)
	pag0, pag2 := v[0].PaginaActual, v[2].PaginaActual
	antesX := v[0].desplazar.Offset.X
	test.Scroll(w.Canvas(), enMedioDe(v[0]), -100, 0)
	if v[0].desplazar.Offset.X == antesX || v[2].desplazar.Offset.X != v[0].desplazar.Offset.X {
		t.Errorf("columna no sincronizada en horizontal: %v vs %v", v[0].desplazar.Offset.X, v[2].desplazar.Offset.X)
	}
	if v[0].PaginaActual != pag0 || v[2].PaginaActual != pag2 {
		t.Errorf("el desplazamiento horizontal cambió páginas: (%d,%d) -> (%d,%d)", pag0, pag2, v[0].PaginaActual, v[2].PaginaActual)
	}
}
