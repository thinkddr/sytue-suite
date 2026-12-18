// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

// tabular pulsa el tabulador (o Mayúsculas+Tab) hasta `pasos` veces y devuelve, en
// orden, las notas cuyas tarjetas se llevaron el foco, sin repetir la que lo conserva
// mientras el foco recorre sus botones. Por id: elegir repinta, y la tarjeta (y la
// columna) de una nota son otras tras cada repintado.
func tabular(p *Pantalla, atras bool, pasos int, hasta string) []string {
	c := p.win.Canvas()
	var out []string
	for range pasos {
		if atras {
			c.FocusPrevious()
		} else {
			c.FocusNext()
		}
		t, ok := c.Focused().(*Tarjeta)
		if !ok || (len(out) > 0 && out[len(out)-1] == t.nota.ID) {
			continue
		}
		out = append(out, t.nota.ID)
		if hasta == "" || t.nota.ID == hasta {
			break
		}
	}
	return out
}

func idsDeTarjetas(ts []*Tarjeta) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.nota.ID)
	}
	return out
}

// TestElTabuladorRecorreTodasLasTarjetas: con solo las tarjetas de la vista colgadas, el
// tabulador llegaba al final de lo colgado (una vista más allá) y saltaba fuera de la
// columna; en columnas, de la última de una pasaba a la primera COLGADA de la siguiente,
// que a media página no es su primera. Y antes de eso, enfocar una tarjeta la elegía, el
// repintado la rehacía y el foco se quedaba en la vieja: el siguiente Tab volvía al
// principio de la ventana. VISTO EN ROJO con cada una de las tres cosas quitada: sin
// pasar el foco a la tarjeta nueva no salía de la segunda; sin traer a la vista la
// enfocada se paraba en la ~10, y sin colgar siempre la primera de cada columna, de la
// última de la primera columna saltaba al principio.
func TestElTabuladorRecorreTodasLasTarjetas(t *testing.T) {
	t.Run("lista", func(t *testing.T) {
		p := montarBanco(t, 1280, 800, "list", 300)
		if len(p.lienzo.virtuales) != 1 {
			t.Fatalf("la lista tiene %d columnas", len(p.lienzo.virtuales))
		}
		orden := idsDeTarjetas(p.lienzo.virtuales[0].todas)
		p.win.Canvas().Focus(p.lienzo.virtuales[0].todas[0])
		vistas := append([]string{orden[0]}, tabular(p, false, 20*len(orden), orden[len(orden)-1])...)
		if !slices.Equal(vistas, orden) {
			i := 0
			for i < min(len(vistas), len(orden)) && vistas[i] == orden[i] {
				i++
			}
			t.Fatalf("el tabulador se desvió en la %d de %d: %v; quería %v", i, len(orden), vistas[i:min(i+3, len(vistas))], orden[i:min(i+3, len(orden))])
		}
		// La última, enfocada, se ve: el desplazador bajó con el foco.
		s, cv := p.desplazador, p.lienzo.virtuales[0]
		arriba, _ := dentroDe(s.Content, cv.c)
		y := arriba.Y + cv.ys[len(cv.ys)-1]
		if y+cv.altos[len(cv.altos)-1] <= s.Offset.Y || y >= s.Offset.Y+s.Size().Height {
			t.Errorf("la tarjeta enfocada (y=%v) no se ve: vista desde %v, %v de alto", y, s.Offset.Y, s.Size().Height)
		}
		// Y hacia atrás, de vuelta a la primera.
		atras := tabular(p, true, 20*len(orden), orden[0])
		want := slices.Clone(orden[:len(orden)-1])
		slices.Reverse(want)
		if !slices.Equal(atras, want) {
			t.Errorf("Mayúsculas+Tab volvió por %d tarjetas de %d", len(atras), len(orden)-1)
		}
	})

	t.Run("columnas", func(t *testing.T) {
		p := montarBanco(t, 1280, 800, "columns", 300)
		if len(p.lienzo.virtuales) < 2 {
			t.Fatalf("la vista en columnas tiene %d columnas", len(p.lienzo.virtuales))
		}
		a, b := p.lienzo.virtuales[0], p.lienzo.virtuales[1]
		ultima, primera := a.todas[len(a.todas)-1].nota.ID, b.todas[0].nota.ID
		p.win.Canvas().Focus(a.todas[len(a.todas)-1])
		if siguiente := tabular(p, false, 50, ""); !slices.Equal(siguiente, []string{primera}) {
			t.Fatalf("de la última de la primera columna el tabulador fue a %v; quiero %s", siguiente, primera)
		}
		if anterior := tabular(p, true, 50, ""); !slices.Equal(anterior, []string{ultima}) {
			t.Fatalf("Mayúsculas+Tab desde la primera de la segunda columna fue a %v; quiero %s", anterior, ultima)
		}
	})
}

// TestElegirUnaNotaNoSubeLaLista: elegir una nota repinta el lienzo, y el repintado
// devolvía la lista arriba del todo aunque el desplazador fuera el mismo (su contenido
// nuevo aún no tenía tamaño y Fyne daba el desplazamiento por imposible). VISTO EN ROJO
// sin dar tamaño al contenido antes de refrescar: quedaba en 0.
func TestElegirUnaNotaNoSubeLaLista(t *testing.T) {
	p := montarBanco(t, 1280, 800, "list", 300)
	s := p.desplazador
	s.ScrollToOffset(fyne.NewPos(0, 2000))
	s.OnScrolled(s.Offset)
	cv := p.lienzo.virtuales[0]
	var visible *Tarjeta
	for _, o := range cv.c.Objects {
		if tj := o.(*Tarjeta); !tj.fuera && cv.ys[slices.Index(cv.todas, tj)] > 2000 {
			visible = tj
			break
		}
	}
	if visible == nil {
		t.Fatal("no hay ninguna tarjeta colgada a la vista")
	}
	visible.Tapped(&fyne.PointEvent{})
	if s.Offset.Y != 2000 {
		t.Fatalf("elegir una nota a mitad de la lista la movió de 2000 a %v", s.Offset.Y)
	}
	if got := p.lienzo.Seleccionada; got != visible.nota.ID {
		t.Fatalf("elegida %q; quiero %q", got, visible.nota.ID)
	}
}

// TestUnTabRepintaUnaVez: pasar el foco a la tarjeta que sustituye a la enfocada no
// vuelve a elegirla, que ya nace elegida: cada Tab es un repintado y no dos (con mil
// notas, el doble de lo que cuesta moverse). VISTO EN ROJO eligiendo también la que ya
// estaba elegida: dos repintados por Tab.
func TestUnTabRepintaUnaVez(t *testing.T) {
	p := montarBanco(t, 1280, 800, "list", 100)
	p.win.Canvas().Focus(p.lienzo.virtuales[0].todas[0])
	antes := soltarArboles
	t.Cleanup(func() { soltarArboles = antes })
	repintados := 0
	soltarArboles = func(viejos []fyne.CanvasObject, conservar ...fyne.CanvasObject) {
		repintados++
		antes(viejos, conservar...)
	}
	segunda := p.lienzo.virtuales[0].todas[1].nota.ID
	if got := tabular(p, false, 10, segunda); !slices.Equal(got, []string{segunda}) {
		t.Fatalf("el tabulador fue a %v; quiero %s", got, segunda)
	}
	if repintados != 1 {
		t.Fatalf("un Tab repintó %d veces", repintados)
	}
}
