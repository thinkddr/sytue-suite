// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// pantallaConAtras es una pantalla de teléfono con un «atrás» marcado arriba.
func pantallaConAtras(t *testing.T, resto ...fyne.CanvasObject) (fyne.Canvas, *BotonIcono, *int) {
	t.Helper()
	veces := new(int)
	b := EsAtras(NuevoBotonIcono(iconos.ChevronIzquierda, "Atrás", func() { *veces++ }))
	objs := append([]fyne.CanvasObject{container.NewHBox(b, layout.NewSpacer())}, resto...)
	w := test.NewWindow(container.NewVBox(objs...))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(390, 700))
	return w.Canvas(), b, veces
}

func TestElBordePulsaElBotonDeAtras(t *testing.T) {
	c, _, veces := pantallaConAtras(t)
	if !VolverDePrueba(c, 400) || *veces != 1 {
		t.Fatalf("el gesto ha vuelto %d veces, quería 1", *veces)
	}
}

func TestElBordeSoloVuelveConUnArrastreDecididoHaciaLaDerecha(t *testing.T) {
	for _, tc := range []struct {
		nombre                  string
		x, dx, dy               float32
		quieto, inerte, cancela bool
		otra                    bool
	}{
		{nombre: "desde el centro", x: 200, dx: 120},
		{nombre: "corto", x: 10, dx: 40},
		{nombre: "hacia abajo", x: 10, dx: 30, dy: 150},
		{nombre: "vuelve a la izquierda", x: 10, dx: -8},
		{nombre: "botón apagado", x: 10, dx: 120, inerte: true},
		{nombre: "cancelado por el sistema", x: 10, dx: 120, cancela: true},
		{nombre: "la pantalla ha cambiado", x: 10, dx: 120, otra: true},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			c, b, veces := pantallaConAtras(t)
			b.Inerte = tc.inerte
			g := &gestosMoviles{canvas: c}
			g.filtrar(eventoGesto(mobile.FilterBegin, tc.x, 300))
			g.filtrar(eventoGesto(mobile.FilterMove, tc.x+max(tc.dx, 70)/2, 300+tc.dy/2))
			if tc.cancela {
				g.filtrar(eventoGesto(mobile.FilterCancel, tc.x+tc.dx, 300))
			}
			if tc.otra {
				b.Hide()
			}
			g.filtrar(eventoGesto(mobile.FilterEnd, tc.x+tc.dx, 300+tc.dy))
			if *veces != 0 {
				t.Fatal("ha vuelto sin que se le pida")
			}
			if g.arrastreX != 0 || g.atras != nil {
				t.Fatal("el gesto terminado deja el disco puesto")
			}
		})
	}
}

// Un toque en el borde sigue siendo un toque: el filtro se lo devuelve al control.
func TestTocarElBordeNoEsVolver(t *testing.T) {
	c, _, veces := pantallaConAtras(t)
	g := &gestosMoviles{canvas: c}
	comprobarFiltro(t, g, eventoGesto(mobile.FilterBegin, 10, 300), mobile.FilterDefer)
	comprobarFiltro(t, g, eventoGesto(mobile.FilterEnd, 12, 301), mobile.FilterPass)
	if *veces != 0 {
		t.Fatal("un toque ha vuelto atrás")
	}
}

// El caso de siempre en Notepads: el cursor en la nota, que llega hasta el borde.
func TestSeVuelveTambienEscribiendo(t *testing.T) {
	campo := NuevaEntrada("Nota")
	c, b, veces := pantallaConAtras(t, campo)
	c.Focus(campo)
	escribiendo := c.Focused()
	al := b.AlPulsar
	b.AlPulsar = func() {
		if c.Focused() == escribiendo {
			t.Error("cambia de pantalla sin confirmar antes el campo")
		}
		al()
	}
	g := &gestosMoviles{canvas: c}
	comprobarFiltro(t, g, eventoGesto(mobile.FilterBegin, 10, 80, campo), mobile.FilterDefer)
	comprobarFiltro(t, g, eventoGesto(mobile.FilterMove, 90, 82), mobile.FilterClaim)
	comprobarFiltro(t, g, eventoGesto(mobile.FilterEnd, 100, 82), mobile.FilterClaim)
	if escribiendo == nil || *veces != 1 {
		t.Fatalf("vueltas %d, quería 1 (foco inicial: %v)", *veces, escribiendo)
	}
}

func TestUnDeslizadorPegadoAlBordeSeQuedaElArrastre(t *testing.T) {
	d := NuevoDeslizador(0, 1, 0, nil)
	c, _, veces := pantallaConAtras(t, d)
	g := &gestosMoviles{canvas: c}
	comprobarFiltro(t, g, eventoGesto(mobile.FilterBegin, 10, 80, d), mobile.FilterPass)
	if *veces != 0 {
		t.Fatal("mover el deslizador ha vuelto atrás")
	}
}

func TestConUnDialogoDelanteElBordeNoVuelve(t *testing.T) {
	c, _, veces := pantallaConAtras(t)
	c.Overlays().Add(widget.NewLabel("diálogo"))
	if VolverDePrueba(c, 400) || *veces != 0 {
		t.Fatal("ha vuelto la pantalla de detrás del diálogo")
	}
}

func TestConDosAtrasVuelveElDeMasAdentro(t *testing.T) {
	c, fuera, veces := pantallaConAtras(t)
	dentro := 0
	b := EsAtras(NuevoBoton("Álbumes", func() { dentro++ }))
	raiz, es := c.Content().(*fyne.Container)
	if !es {
		t.Fatal("la raíz no es un contenedor")
	}
	raiz.Add(b)
	if !VolverDePrueba(c, 400) || dentro != 1 || *veces != 0 {
		t.Fatalf("dentro %d, fuera %d; quería 1 y 0", dentro, *veces)
	}
	b.Hide()
	if !VolverDePrueba(c, 400) || *veces != 1 {
		t.Fatal("sin el de dentro, manda el que queda")
	}
	fuera.Hide()
	if VolverDePrueba(c, 400) {
		t.Fatal("sin ningún «atrás» a la vista, no hay a dónde volver")
	}
}

// La flecha de la barra móvil sustituye al menú: el borde cambia con ella.
func TestLaBarraMovilDecideSiElBordeVuelveOAbreElMenu(t *testing.T) {
	sinAnimacionDelMenu(t)
	menus, vueltas := 0, 0
	a := NuevoArmazon(widget.NewLabel("nota"))
	a.Menu, a.Panel = NuevoLateral("Cuadernos", nil), widget.NewLabel("lista")
	b := NuevaBarraMovil()
	b.AlMenu, b.AlVolver = func() { menus++ }, func() { vueltas++ }
	a.BarraMovil = b
	w := test.NewWindow(a)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(390, 700))

	a.DetalleAbierto, b.EnDetalle = true, true
	a.Refresh()
	if !VolverDePrueba(w.Canvas(), 400) || vueltas != 1 || menus != 0 {
		t.Fatalf("en el detalle: vueltas %d, menús %d", vueltas, menus)
	}
	a.DetalleAbierto, b.EnDetalle = false, false
	a.Refresh()
	if VolverDePrueba(w.Canvas(), 400) || vueltas != 1 || menus != 1 {
		t.Fatalf("en la lista: vueltas %d, menús %d", vueltas, menus)
	}
	// En una ventana ancha la lista está al lado y no hay flecha.
	a.DetalleAbierto, b.EnDetalle = true, true
	w.Resize(fyne.NewSize(1100, 700))
	if VolverDePrueba(w.Canvas(), 400) || vueltas != 1 {
		t.Fatal("con la lista a la vista no hay a dónde volver")
	}
}

func TestLoMarcadoNoRetieneLasPantallas(t *testing.T) {
	antes := len(botonesAtras.lista)
	b := EsAtras(NuevoBoton("Atrás", nil))
	if n := len(botonesAtras.lista); n < 1 || n > antes+1 {
		t.Fatalf("hay %d botones apuntados tras marcar uno (antes %d)", n, antes)
	}
	if f := botonesAtras.lista[len(botonesAtras.lista)-1]; f() != botonAtras(b) {
		t.Fatal("el último apuntado no es el recién marcado")
	}
}

// Un «atrás» sin marcar no falla en ningún sitio: el dedo no hace nada y ya está.
func TestTodoBotonDeVolverEstaMarcado(t *testing.T) {
	galon := regexp.MustCompile(`(iconos\.ChevronIzquierda|iconos\.EdChevronIzq)`)
	vuelve := regexp.MustCompile(`[vV]olver|[bB]ack|closeSearch`)
	err := filepath.WalkDir("..", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return err
		}
		texto, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		for i, l := range strings.Split(string(texto), "\n") {
			if galon.MatchString(l) && vuelve.MatchString(l) && !strings.Contains(l, "EsAtras(") &&
				!strings.Contains(ruta, "barramovil.go") && !strings.Contains(l, "volver.") {
				t.Errorf("%s:%d: un botón de volver sin ui.EsAtras: %s", ruta, i+1, strings.TrimSpace(l))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
