// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Ocultar los comentarios los quita de la vista, no del documento: ni se dibujan, ni se
// marcan ni se cogen. Ir a uno, o coger la goma, los vuelve a enseñar.
func TestOcultarLosComentarios(t *testing.T) {
	antes := esperaAlEscribir
	esperaAlEscribir = 0
	defer func() { esperaAlEscribir = antes }()
	p, _, w := abrirDeVerdad(t, anotado(t, paginasDeTexto(2, "x"), []motor.Anotacion{
		{Tipo: motor.AnotTinta, Trazos: [][][2]float64{{{100, 400}, {300, 400}}}, Grosor: 10},
		{Tipo: motor.AnotTextoLibre, Rect: [4]float64{100, 200, 300, 230}, Texto: "Escrito encima"},
	}, nil))
	// pintado es si se ve el trazo en el dibujo de la página.
	pintado := func() bool {
		t.Helper()
		hasta(t, func() bool { return p.imagenes[1] != nil })
		q := enHoja(p, 200, 400)
		r, g, b, _ := p.imagenes[1].At(int(q[0]*p.escala), int(q[1]*p.escala)).RGBA()
		return r&g&b != 0xffff
	}
	pag := p.Contenido.Paginas[0]
	if !pintado() || len(p.marcasDe(pag)) != 2 || p.comentarioEn(p.hojas[0], enHoja(p, 200, 400)) != 0 {
		t.Fatal("de entrada no se ven")
	}
	p.elegirComentario(0)
	datos := string(p.doc.datos)
	pulsarEnLaCinta(t, p, "Ocultar comentarios")
	if pintado() || len(p.marcasDe(pag)) != 0 || len(p.hojas[0].marcas) != 0 || len(p.comentarios) != 0 || p.comentarioEn(p.hojas[0], enHoja(p, 200, 400)) != -1 {
		t.Error("ocultos se siguen viendo o cogiendo")
	}
	if string(p.doc.datos) != datos {
		t.Error("ocultarlos cambia el documento")
	}

	// Poner uno avisa, y desde el aviso se vuelven a ver.
	c := p.Contenido
	p.comentar([]AnotacionNueva{{Tipo: "tinta", Trazos: [][][2]float64{{{100, 100}, {200, 100}}}, Opacidad: 1, Grosor: 2}})
	hasta(t, func() bool { return !p.Trabajando && p.Contenido != c })
	if !strings.Contains(p.Aviso, "ocultos") || !p.sinComentarios || pintado() {
		t.Fatalf("al poner uno dice %q", p.Aviso)
	}
	var mostrar *Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		if a, ok := o.(*Accion); ok && a.Texto == "Mostrar comentarios" {
			mostrar = a
		}
	})
	if mostrar == nil {
		t.Fatal("el aviso no los deja mostrar")
	}
	mostrar.Tapped(nil)
	if !pintado() || len(p.marcasDe(pag)) != 3 {
		t.Error("no vuelven")
	}

	vuelven := func(que string, f func()) {
		t.Helper()
		p.verComentarios(false)
		f()
		if p.sinComentarios {
			t.Errorf("%s no los enseña", que)
		}
	}
	vuelven("ir a uno desde la lista", func() { p.elegirComentario(1) })
	vuelven("la goma", func() { p.barra.Herramienta = Goma; p.barra.cambio() })
	p.verComentarios(false)
	if p.barra.Herramienta != Mano {
		t.Error("queda la goma sobre lo que no se ve")
	}
	vuelven("encontrar lo que hay escrito en uno", func() {
		p.resaltar("escrito encima")
		hasta(t, func() bool { return !p.halla.buscando })
		p.moverHallazgo(1)
	})
	p.verComentarios(false)
	if len(p.marcasDe(pag)) != 0 {
		t.Error("queda señalado lo encontrado en uno que no se ve")
	}
}

// pulsarEnLaCinta pulsa un botón de «Vista» por su nombre.
func pulsarEnLaCinta(t *testing.T, p *Pantalla, nombre string) {
	t.Helper()
	p.barra.Elegir(PestVer)
	for _, o := range p.barra.botonesDeLectura() {
		if b, ok := sinPista(o).(interface {
			AccessibilityLabel() string
			Tapped(*fyne.PointEvent)
		}); ok && b.AccessibilityLabel() == nombre {
			b.Tapped(nil)
			return
		}
	}
	t.Fatalf("no está «%s»", nombre)
}
