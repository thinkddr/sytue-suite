// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la carga tiene la forma de la vista que va a llegar, como
// en la web (`components/GridSkeleton.test.tsx`). La semana, el día y la agenda cargaban
// con la rejilla del MES —seis semanas de círculos— y, al llegar los eventos, todo
// saltaba de sitio.

// cargaDe busca, en lo que pinta la pantalla cargando, el layout de su esqueleto.
func cargaDe(t *testing.T, p *Pantalla) fyne.Layout {
	t.Helper()
	p.Estado = ui.EstadoCargando
	w := pintarVentana(t, p)
	var hallado fyne.Layout
	buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool {
		if c, ok := o.(*fyne.Container); ok {
			switch c.Layout.(type) {
			case *cargaMes, *cargaHoraria, *cargaAgenda:
				hallado = c.Layout
				return true
			}
		}
		return false
	})
	if hallado == nil {
		t.Fatal("cargando no se pinta ningún esqueleto")
	}
	return hallado
}

// pintarVentana monta la pantalla en una ventana de producción, como `pintar`, y la
// devuelve para recorrer lo que pinta.
func pintarVentana(t *testing.T, p *Pantalla) fyne.Window {
	t.Helper()
	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ventana, altoUtil))
	return w
}

func TestLaCargaTieneLaFormaDeLaVista(t *testing.T) {
	p := pantallaDeMuestra(t)
	if _, ok := cargaDe(t, p).(*cargaMes); !ok {
		t.Error("el mes no carga con su rejilla")
	}

	p = pantallaDeMuestra(t)
	p.Vista = VistaSemana
	c, ok := cargaDe(t, p).(*cargaHoraria)
	if !ok {
		t.Fatal("la semana carga con la rejilla del mes")
	}
	if len(c.dias) != 7 || len(c.bloques) != 7 {
		t.Errorf("la semana carga con %d columnas", len(c.dias))
	}

	p = pantallaDeMuestra(t)
	p.Vista = VistaSemana
	p.Ajustes = AjustesPorDefecto()
	p.Ajustes.FinesDeSemana = false
	if c := cargaDe(t, p).(*cargaHoraria); len(c.dias) != 5 {
		t.Errorf("sin fines de semana la semana carga con %d columnas y no 5", len(c.dias))
	}

	p = pantallaDeMuestra(t)
	p.Vista = VistaDia
	if c := cargaDe(t, p).(*cargaHoraria); len(c.dias) != 1 {
		t.Errorf("el día carga con %d columnas", len(c.dias))
	}

	p = pantallaDeMuestra(t)
	p.Vista = VistaAgenda
	a, ok := cargaDe(t, p).(*cargaAgenda)
	if !ok {
		t.Fatal("la agenda carga con la rejilla del mes")
	}
	filas := 0
	for _, d := range a.dias {
		filas += len(d.filas)
	}
	if len(a.dias) != 4 || filas != 8 {
		t.Errorf("la agenda carga con %d días y %d filas, y la web con 4 y 8", len(a.dias), filas)
	}
}

// TestLaCargaHorariaCaeEnSuSitio: las columnas de la carga son las de la rejilla (el eje
// de `w-14` a la izquierda y el resto repartido), y los bloques no se salen de su columna.
func TestLaCargaHorariaCaeEnSuSitio(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Vista = VistaSemana
	c, ok := cargaDe(t, p).(*cargaHoraria)
	if !ok {
		t.Fatal("la semana carga con la rejilla del mes")
	}
	if x := c.dias[0].Position().X; x < AnchoEje {
		t.Errorf("el primer día de la carga empieza en %v, dentro del eje de horas", x)
	}
	for i, par := range c.bloques {
		if i+1 < len(c.bloques) {
			if fin, sig := par[0].Position().X+par[0].Size().Width, c.bloques[i+1][0].Position().X; fin > sig {
				t.Errorf("el bloque de la columna %d se mete en la siguiente (%v > %v)", i, fin, sig)
			}
		}
		if par[1].Size().Width >= par[0].Size().Width {
			t.Errorf("el segundo bloque de la columna %d no va al 80 %%", i)
		}
	}
	if h := c.horas[0]; h.Position().X+h.Size().Width > AnchoEje {
		t.Error("las horas de la carga se salen del eje")
	}
}

// TestCapturaDeLaCargaPorVista deja, con SYTUE_CAPTURAS, la carga de la semana y la de la
// agenda, para mirarlas al lado de la web.
func TestCapturaDeLaCargaPorVista(t *testing.T) {
	for _, c := range []struct {
		nombre string
		vista  Vista
	}{{"esqueleto-semana", VistaSemana}, {"esqueleto-agenda", VistaAgenda}} {
		p := pantallaDeMuestra(t)
		p.Vista, p.Estado = c.vista, ui.EstadoCargando
		img := pintar(t, p)
		if !hayTinta(img, int(tema.AnchoLateral)+20, filaFileteCab+20, int(ventana)-20, int(altoUtil)-20) {
			t.Errorf("la carga de %s deja el contenido en blanco", c.nombre)
		}
		guardar(t, img, c.nombre)
	}
}
