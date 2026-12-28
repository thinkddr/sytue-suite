// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"strings"
	"testing"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const correoParaElegir = "Hola, Ana:\n\nEl   presupuesto está aprobado y se puede empezar el lunes que viene, si a todo el mundo le va bien.\nMira https://ejemplo.eu/plan antes.\n\nUn saludo"

// tarjetaEnVentana pinta una tarjeta desplegada con ese cuerpo, en una ventana de verdad del
// driver de pruebas: los toques buscan a quién llegan, como en la app.
func tarjetaEnVentana(t *testing.T, l *Lector, c Cuerpo) (*TarjetaMensaje, fyne.Canvas) {
	t.Helper()
	l.Cuerpo = func(string) (Cuerpo, bool) { return c, true }
	m := MensajeDe(api.MailMessage{ID: "m1", MessageID: "<m1@ejemplo.eu>", Subject: "Presupuesto", From: "ana@ejemplo.eu", To: []string{"yo@ejemplo.eu"}})
	x := nuevaTarjetaMensaje(l, m, true)
	x.ancho = 480
	w := test.NewTempWindow(t, container.NewWithoutLayout(x))
	w.Resize(fyne.NewSize(500, 700))
	x.Resize(fyne.NewSize(480, MedidaTarjeta(x, 480)))
	x.Refresh()
	return x, w.Canvas()
}

// sitioDe es el centro de la letra i del texto elegible, en la ventana.
func sitioDe(t *testing.T, x *TarjetaMensaje, capa fyne.CanvasObject, letras string, alFinal bool) fyne.Position {
	t.Helper()
	antes, _, esta := strings.Cut(string(x.elegidos.texto), letras)
	if !esta {
		t.Fatalf("no está «%s»", letras)
	}
	i := len([]rune(antes))
	a, b := ui.Punto{O: i}, ui.Punto{O: i + len([]rune(letras))}
	fs := x.elegidos.Franjas(a, b)
	if len(fs) == 0 {
		t.Fatalf("«%s» no se pinta", letras)
	}
	d := fyne.CurrentApp().Driver().AbsolutePositionForObject(capa)
	if alFinal {
		f := fs[len(fs)-1]
		return d.Add(f.Pos).AddXY(f.Tam.Width-1, f.Tam.Height/2)
	}
	return d.Add(fs[0].Pos).AddXY(1, fs[0].Tam.Height/2)
}

// TestSeEligeElTextoDeUnCorreo: arrastrar elige; lo elegido es lo que decía el correo, con
// sus blancos y sus saltos, y no cómo se ha repartido en líneas.
func TestSeEligeElTextoDeUnCorreo(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	x, c := tarjetaEnVentana(t, l, Cuerpo{Texto: correoParaElegir})
	// Cada letra pintada apunta a la suya del correo: si se corrieran, se copiaría otra cosa.
	for _, li := range x.elegidos.lineas {
		for i, r := range li.letras {
			if o := li.original[i]; !unicode.IsSpace(r) && x.elegidos.texto[o] != r {
				t.Fatalf("«%s»: la letra %d (%c) apunta a %c", string(li.letras), i, r, x.elegidos.texto[o])
			}
		}
	}
	desde := sitioDe(t, x, x.capaElector, "El   presupuesto", false)
	hasta := sitioDe(t, x, x.capaElector, "Mira", true)
	d := hasta.Subtract(desde)
	test.Drag(c, hasta, d.X, d.Y)
	quiero := correoParaElegir[strings.Index(correoParaElegir, "El   "):strings.Index(correoParaElegir, " https")]
	if texto, _ := x.elector.Elegido(); texto != quiero {
		t.Fatalf("elegido %q, quiero %q", texto, quiero)
	}
	// Cambia el ancho: lo elegido es del texto, no de la línea.
	x.ancho = 360
	x.Resize(fyne.NewSize(360, MedidaTarjeta(x, 360)))
	x.Refresh()
	if texto, _ := x.elector.Elegido(); texto != quiero {
		t.Fatalf("al estrechar, elegido %q", texto)
	}
	if n := len(x.elegidos.Franjas(ui.Punto{}, ui.Punto{O: len(x.elegidos.texto)})); n < 6 {
		t.Fatalf("lo elegido se pinta en %d líneas", n)
	}
}

// TestDobleYTripleClicEnUnCorreo: la palabra y el párrafo; uno suelto quita lo elegido.
func TestDobleYTripleClicEnUnCorreo(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	x, c := tarjetaEnVentana(t, l, Cuerpo{Texto: correoParaElegir})
	p := sitioDe(t, x, x.capaElector, "Ana", false).AddXY(4, 0)
	test.TapCanvas(c, p)
	if x.elector.Hay() {
		t.Fatal("un clic suelto elige")
	}
	test.TapCanvas(c, p)
	if texto, _ := x.elector.Elegido(); texto != "Ana" {
		t.Fatalf("el doble clic elige %q", texto)
	}
	test.TapCanvas(c, p)
	if texto, _ := x.elector.Elegido(); texto != "Hola, Ana:" {
		t.Fatalf("el triple clic elige %q", texto)
	}
	test.TapCanvas(c, sitioDe(t, x, x.capaElector, "saludo", false))
	if x.elector.Hay() {
		t.Fatal("pulsar en otro sitio no quita lo elegido")
	}
}

// TestElegirNoTapaLosEnlaces: el toque sobre un enlace lo sigue y el puntero es la mano; fuera
// de él, el de texto.
func TestElegirNoTapaLosEnlaces(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	html := SanearHTML(`<p>Antes de <a href="https://ejemplo.eu/plan">el plan</a> va esto</p>`)
	for _, caso := range []struct {
		nombre string
		cuerpo Cuerpo
	}{{"texto", Cuerpo{Texto: correoParaElegir}}, {"formato", Cuerpo{Texto: "x", HTML: html, ConFormato: true}}} {
		l := NuevoLector(traductor(t), "es")
		abierto := ""
		l.AlAbrirEnlace = func(d string) { abierto = d }
		l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
		x, c := tarjetaEnVentana(t, l, caso.cuerpo)
		e := x.elegible()
		if e == nil {
			t.Fatalf("%s: no se puede elegir", caso.nombre)
		}
		// Se busca el enlace por el puntero, que es como lo encuentra la persona.
		capa := x.capaElector
		if caso.nombre == "formato" {
			capa = x.fmtc.prosa
		}
		o := fyne.CurrentApp().Driver().AbsolutePositionForObject(capa)
		var mano, texto fyne.Position
		for y := float32(4); y < capa.Size().Height; y += 8 {
			for px := float32(2); px < capa.Size().Width; px += 8 {
				p := fyne.NewPos(px, y)
				e.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: p}})
				if e.Cursor() == desktop.PointerCursor {
					mano = o.Add(p)
				} else if e.Cursor() == desktop.TextCursor && texto.IsZero() {
					texto = o.Add(p)
				}
			}
		}
		if mano.IsZero() || texto.IsZero() {
			t.Fatalf("%s: mano en %v, texto en %v", caso.nombre, mano, texto)
		}
		test.TapCanvas(c, mano)
		if abierto != "https://ejemplo.eu/plan" {
			t.Errorf("%s: pulsar el enlace abre %q", caso.nombre, abierto)
		}
	}
}

// TestSeEligeUnCorreoConFormato: la prosa se elige igual, y se copia con su formato.
func TestSeEligeUnCorreoConFormato(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
	html := SanearHTML(`<p>Está <b>aprobado</b> ya</p><p>Segundo</p>`)
	x, _ := tarjetaEnVentana(t, l, Cuerpo{Texto: "x", HTML: html, ConFormato: true})
	e := x.elegible()
	e.ElegirTodo()
	var gotHTML, gotTexto string
	antes := copiarElegido
	defer func() { copiarElegido = antes }()
	copiarElegido = func(html, texto string) error { gotHTML, gotTexto = html, texto; return nil }
	if !l.CopiarElegido() || gotTexto != "Está aprobado ya\nSegundo" || !strings.Contains(gotHTML, "<b>aprobado</b>") {
		t.Fatalf("copiado %q y %q", gotTexto, gotHTML)
	}
}

// TestSoloHayUnaSeleccionEnElHilo: empezar en un mensaje quita la del otro.
func TestSoloHayUnaSeleccionEnElHilo(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	uno, _ := tarjetaEnVentana(t, l, Cuerpo{Texto: correoParaElegir})
	otro, _ := tarjetaEnVentana(t, l, Cuerpo{Texto: correoParaElegir})
	uno.elector.ElegirTodo()
	otro.elector.ElegirTodo()
	if uno.elector.Hay() || !otro.elector.Hay() {
		t.Fatal("quedan dos selecciones")
	}
}

// TestResponderCitandoLoElegido: en el «⋯» del mensaje, inerte sin nada elegido; con algo, la
// respuesta cita solo eso.
func TestResponderCitandoLoElegido(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	x, _ := tarjetaEnVentana(t, b.P.Lector, Cuerpo{Texto: correoParaElegir})
	if c := x.elementoCitar(); c == nil || !c.Inerte {
		t.Fatal("sin nada elegido, citar tiene que verse y no hacer nada")
	}
	i := strings.Index(correoParaElegir, "https")
	a, z := x.elegidos.ParrafoEn(ui.Punto{O: len([]rune(correoParaElegir[:i]))})
	x.elector.Elegir(a, z)
	c := x.elementoCitar()
	if c.Inerte {
		t.Fatal("con algo elegido sigue inerte")
	}
	c.AlPulsar()
	if b.redaccion == nil {
		t.Fatal("no se abre la respuesta")
	}
	cuerpo := b.redaccion.r.B.Cuerpo
	if !strings.Contains(cuerpo, "> Mira https://ejemplo.eu/plan antes.") || strings.Contains(cuerpo, "presupuesto está") ||
		b.redaccion.r.B.EnRespuestaA != "<m1@ejemplo.eu>" {
		t.Fatalf("la respuesta cita %q", cuerpo)
	}
}

// TestEnElTelefonoSeEligeManteniendoPulsado: elige el párrafo, abre el menú y no se queda con
// el arrastre, que es de la página.
func TestEnElTelefonoSeEligeManteniendoPulsado(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	defer ui.TactilDePrueba(true)()
	l := NuevoLector(traductor(t), "es")
	l.AlCitar = func(Mensaje, string) {}
	x, c := tarjetaEnVentana(t, l, Cuerpo{Texto: correoParaElegir})
	if _, arrastra := x.capaElector.(fyne.Draggable); arrastra {
		t.Fatal("se queda con el arrastre de la página")
	}
	x.elector.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(5, 5)})
	if texto, _ := x.elector.Elegido(); texto != "Hola, Ana:" {
		t.Fatalf("mantener pulsado elige %q", texto)
	}
	if c.Overlays().Top() == nil {
		t.Fatal("no se abre el menú")
	}
}
