// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Cada efecto empieza en la página de antes, avanza y acaba en la nueva: se cuentan los píxeles.
func TestCadaTransicionVaDeUnaPaginaALaOtra(t *testing.T) {
	rojo, azul := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	liso := func(c color.Color) *image.RGBA {
		m := image.NewRGBA(image.Rect(0, 0, 160, 100))
		draw.Draw(m, m.Rect, image.NewUniform(c), image.Point{}, draw.Src)
		return m
	}
	entra, sale, m := liso(azul), liso(rojo), liso(color.Black)
	var todas []motor.Transicion
	for _, e := range estilosDeTransicion[1:] {
		sentidos := sentidosDe(e.id, motor.Transicion{Grados: -1})
		if sentidos == nil {
			sentidos = []sentidoDePaso{{}}
		}
		for _, s := range sentidos {
			todas = append(todas, motor.Transicion{Estilo: e.id, Vertical: s.vertical, HaciaFuera: s.haciaFuera, Grados: s.grados})
		}
	}
	if len(todas) != 29 {
		t.Fatalf("hay %d", len(todas))
	}
	for _, tr := range todas {
		antes := -1
		for i, x := range []float64{0, 0.25, 0.5, 0.75, 1} {
			pintarFotograma(m, entra, sale, fotogramaDe(tr, x))
			var rojos, azules int
			for p := 0; p < len(m.Pix); p += 4 {
				rojos += int(m.Pix[p])
				azules += int(m.Pix[p+2])
			}
			const llena = 160 * 100 * 255
			if rojos+azules < llena*99/100 || rojos+azules > llena || azules <= antes || i == 0 && azules > 0 || i == 4 && azules < llena {
				t.Errorf("%+v en %v: %d de la de antes y %d de la nueva", tr, x, rojos, azules)
			}
			antes = azules
		}
	}
}

// Las mismas cifras que `efectosDePagina.test.ts`.
func TestLasTransicionesVanHaciaDondeDicen(t *testing.T) {
	for _, c := range []struct {
		tr     motor.Transicion
		quiero string
	}{
		{motor.Transicion{Estilo: "Wipe"}, "[[0 0 0.25 1]]"},
		{motor.Transicion{Estilo: "Wipe", Grados: 90}, "[[0 0.75 1 0.25]]"},
		{motor.Transicion{Estilo: "Wipe", Grados: 180}, "[[0.75 0 0.25 1]]"},
		{motor.Transicion{Estilo: "Wipe", Grados: 270}, "[[0 0 1 0.25]]"},
		{motor.Transicion{Estilo: "Split", HaciaFuera: true}, "[[0 0.375 1 0.25]]"},
		{motor.Transicion{Estilo: "Split", Vertical: true}, "[[0 0 0.125 1] [0.875 0 0.125 1]]"},
	} {
		if hay := fmt.Sprint(fotogramaDe(c.tr, 0.25).recorte); hay != c.quiero {
			t.Errorf("%+v: %s", c.tr, hay)
		}
	}
	if f := fotogramaDe(motor.Transicion{Estilo: "Push", Grados: 270}, 0.25); f.entra.dy != -0.75 || f.sale.dy != 0.25 || f.entra.dx != 0 {
		t.Errorf("empujar hacia abajo: %+v", f)
	}
	if f := fotogramaDe(motor.Transicion{Estilo: "Uncover"}, 0.25); !f.saleDelante || f.sale.dx != 0.25 || f.entra.dx != 0 {
		t.Errorf("descubrir: %+v", f)
	}
	if f := fotogramaDe(motor.Transicion{Estilo: "Fly", Grados: -1, Escala: 0.5}, 0.5); f.entra.escala != 0.75 || f.entra.dx != 0 {
		t.Errorf("volar sin moverse: %+v", f)
	}
	// Encogida, se ve entera: con su franja del borde derecho.
	conFranja, fondo, m := image.NewRGBA(image.Rect(0, 0, 160, 100)), image.NewRGBA(image.Rect(0, 0, 160, 100)), image.NewRGBA(image.Rect(0, 0, 160, 100))
	draw.Draw(conFranja, image.Rect(140, 0, 160, 100), image.White, image.Point{}, draw.Src)
	pintarFotograma(m, conFranja, fondo, fotogramaDe(motor.Transicion{Estilo: "Fly", Grados: -1, Escala: 0.5}, 0))
	if m.RGBAAt(116, 50).R != 255 || m.RGBAAt(130, 50).R != 0 {
		t.Error("volar: no encoge la página")
	}
	diagonal := fotogramaDe(motor.Transicion{Estilo: "Glitter", Grados: 315}, 0.25).recorte
	esquina := func(lejos float64) bool {
		return slices.ContainsFunc(diagonal, func(r trozoVisto) bool {
			if lejos > 0 {
				return r[0] > lejos && r[1] > lejos
			}
			return r[0] < 0.1 && r[1] < 0.1
		})
	}
	if !esquina(0) || esquina(0.6) {
		t.Error("la diagonal no empieza arriba a la izquierda")
	}
}

// conTransicion es ese PDF con esa transición en todas sus páginas.
func conTransicion(t *testing.T, datos []byte, tr motor.Transicion) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	todas := make([]int, doc.NumPaginas())
	for i := range todas {
		todas[i] = i
	}
	if datos, err = motor.CambiarTransicionesPDF(doc, todas, tr); err != nil {
		t.Fatal(err)
	}
	return datos
}

func TestPresentarConTransiciones(t *testing.T) {
	antes := ui.SinMovimiento
	t.Cleanup(func() { ui.SinMovimiento = antes })
	datos := conTransicion(t, paginasDeTexto(3, "texto"), motor.Transicion{Estilo: "Wipe", Segundos: 600e-3, Espera: 0.05})
	for _, quieto := range []bool{false, true} {
		ui.SinMovimiento = quieto
		p, _, _ := abrirDeVerdad(t, datos)
		p.presentar()
		x := p.presenta
		x.parada = true
		x.w.Resize(fyne.NewSize(800, 600))
		listas := func() bool { return x.dibujos[1] != nil && x.dibujos[2] != nil }
		hasta(t, listas)
		if (x.pausa == nil) != quieto {
			t.Errorf("quieto %v: ¿hay pausa? %v", quieto, x.pausa != nil)
		}
		x.ir(2) // el lienzo de pruebas salta cada animación a su final
		if x.n != 2 || x.va != nil || x.foto.Hidden || !x.efecto.Hidden {
			t.Errorf("quieto %v: al acabar no queda la página sola", quieto)
		}
		if x.conEfecto() == quieto {
			t.Errorf("quieto %v: ¿entra con su efecto? %v", quieto, x.conEfecto())
		}
		x.parada = false
		x.contarEspera()
		if quieto {
			time.Sleep(200 * time.Millisecond)
			fyne.DoAndWait(func() {})
			if x.n != 2 {
				t.Errorf("con menos movimiento pasa sola a la %d", x.n)
			}
		} else {
			hasta(t, func() bool { return x.n == 3 })
		}
		x.salir()
	}
}

// Se empieza a contar cuando la página se ve entera, y no mientras está parada, entrando, sin
// dibujar o ya cerrada.
func TestCuandoPasaSolaUnaPagina(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conTransicion(t, paginasDeTexto(2, "texto"), motor.Transicion{Estilo: "Wipe", Segundos: 1, Espera: 60}))
	x := nuevaPresentacion(p)
	dibujo := recortado(image.White)
	for _, c := range []struct {
		que    string
		cambia func()
		cuenta bool
	}{
		{"dibujada", func() {}, true},
		{"parada", func() { x.parada = true }, false},
		{"entrando", func() { x.va = &paso{} }, false},
		{"sin dibujar", func() { delete(x.dibujos, 1) }, false},
		{"cerrada", x.parar, false},
	} {
		x.parada, x.va, x.dibujos[1] = false, nil, dibujo
		c.cambia()
		x.contarEspera()
		if (x.reloj != nil) != c.cuenta {
			t.Errorf("%s: ¿cuenta? %v", c.que, x.reloj != nil)
		}
	}
	x.paginas[1].Transicion, x.va, x.dibujos[2] = nil, &paso{anim: fyne.NewAnimation(time.Second, func(float32) {})}, dibujo
	x.ir(2)
	if x.va != nil || x.conEfecto() {
		t.Error("sigue el efecto de la página que ya no está")
	}
	x.n = 1
	delete(x.dibujos, 1)
	if x.conEfecto() {
		t.Error("con efecto, sin nada que enseñar")
	}
}

// A mitad de camino se ven las dos, cada una en su sitio de la pantalla.
func TestElFotogramaDeLaPresentacion(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	x := nuevaPresentacion(p)
	t.Cleanup(x.parar)
	liso := func(c color.Color) image.Image { return image.NewUniform(c) }
	roja, azul := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	x.n, x.dibujos[2] = 2, recortado(liso(azul))
	x.va = &paso{de: motor.Transicion{Estilo: "Wipe"}, sale: 1, antes: recortado(liso(roja)), hecho: 0.5}
	m := x.generarPaso(800, 400)
	for _, c := range []struct {
		x      int
		quiero color.NRGBA
	}{{10, color.NRGBA{A: 255}}, {390, azul}, {410, roja}, {790, color.NRGBA{A: 255}}} {
		if hay := color.NRGBAModel.Convert(m.At(c.x, 200)); hay != c.quiero {
			t.Errorf("en %d se ve %v", c.x, hay)
		}
	}
}

func recortado(m image.Image) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, 60, 80))
	draw.Draw(out, out.Rect, m, image.Point{}, draw.Src)
	return out
}

// Lo que el diálogo no ofrece —el tamaño con que entra volando— se queda si no se cambia de estilo.
func TestElDialogoRespetaLoQueNoOfrece(t *testing.T) {
	suya := motor.Transicion{Estilo: "Fly", Segundos: 1.5, Grados: -1, Escala: 0.5, HaciaFuera: true}
	p, _, w := abrirDeVerdad(t, conTransicion(t, paginasDeTexto(1, "texto"), suya))
	p.barra.Elegir(PestOrganizar)
	accionesDe(objetosDe(w.Content()))["Transiciones al presentar"][0].AlPulsar()
	d := nuevoDialogoTransiciones(p.dialogo)
	if hay, ok := d.elegida(); !ok || hay != suya {
		t.Errorf("sin tocar nada: %+v", hay)
	}
}

func TestElDialogoDeTransiciones(t *testing.T) {
	p, _, w := abrirDeVerdad(t, conTransicion(t, paginasDeTexto(3, "texto"), motor.Transicion{Estilo: "Wipe", Segundos: 2, Grados: 270, Espera: 5}))
	p.barra.Elegir(PestOrganizar)
	accionesDe(objetosDe(w.Content()))["Transiciones al presentar"][0].AlPulsar()
	a := p.dialogo
	if e, s := selectorDe(t, a, "Estilo"), selectorDe(t, a, "Dirección"); e.Valor() != "Barrer" || s.Valor() != "Hacia abajo" {
		t.Errorf("sale %q, %q", e.Valor(), s.Valor())
	}
	estilo := selectorDe(t, a, "Estilo")
	estilo.AlElegir(slices.Index(estilo.Opciones, "Volar"))
	if s := selectorDe(t, a, "Dirección"); len(s.Opciones) != 4 {
		t.Errorf("para volar da a elegir %q", s.Opciones)
	}
	estilo = selectorDe(t, a, "Estilo")
	estilo.AlElegir(slices.Index(estilo.Opciones, "Dividir en dos"))
	if s := selectorDe(t, a, "Dirección"); !slices.Equal(s.Opciones, []string{"Horizontal · Hacia dentro", "Horizontal · Hacia fuera", "Vertical · Hacia dentro", "Vertical · Hacia fuera"}) {
		t.Errorf("da a elegir %q", s.Opciones)
	} else {
		s.AlElegir(3)
	}
	espera := entradaLlamada(objetosDe(a.cuerpo), "Tiempo en pantalla (s)")
	espera.PonerTexto("mucho")
	if !a.botonAplicar.Inerte {
		t.Error("se manda un tiempo que no se entiende")
	}
	entradaLlamada(objetosDe(a.cuerpo), "Tiempo en pantalla (s)").PonerTexto("")
	entradaLlamada(objetosDe(a.cuerpo), p.t("pdf.dialog.organizar.pages")).PonerTexto("2")
	pulsarDelPie(t, a)
	deAntes := p.Contenido
	hasta(t, func() bool { return p.Contenido != nil && p.Contenido != deAntes && !p.Trabajando })
	if tr := p.Contenido.Paginas[1].Transicion; tr == nil || *tr != (motor.Transicion{Estilo: "Split", Segundos: 2, Vertical: true, HaciaFuera: true}) {
		t.Errorf("queda %+v", tr)
	}
	if tr := p.Contenido.Paginas[0].Transicion; tr == nil || tr.Estilo != "Wipe" {
		t.Errorf("la primera cambia: %+v", tr)
	}
}
