// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

// enLaVentana es por dónde se ve esa hoja: lo que hay desde el borde de la ventana hasta ella por
// cada lado, y por arriba.
func enLaVentana(p *Pantalla, n int) (izq, der, arriba float32) {
	h, d := p.hojas[n-1], p.desplazar
	izq = h.Position().X - d.Offset.X
	return izq, d.Size().Width - izq - h.Size().Width, h.Position().Y - d.Offset.Y
}

// El zoom se ajusta a la página que se está viendo, no a la primera, y pasar páginas no lo cambia.
func TestElZoomSeAjustaALaPaginaQueSeVe(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 5, veces: map[int]float64{3: 2}})
	p := l.p
	cabe := func(cuando string, n int) {
		t.Helper()
		if izq, der, _ := enLaVentana(p, n); lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
			t.Errorf("%s, la página %d queda a %v y %v de los bordes; quiero %v", cuando, n, izq, der, rellenoVisor)
		}
	}
	cabe("al abrir", 1)
	p.IrA(3)
	p.pararSalto()
	p.desplazar.ScrollToOffset(fyne.NewPos(0, p.arriba(3)))
	p.PonerAjuste(AjusteAncho)
	cabe("al ajustarla", 3)
	if _, _, arriba := enLaVentana(p, 3); lejosDe(arriba, 0) {
		t.Errorf("se veía desde su principio y ahora queda a %v", arriba)
	}
	zoom := p.Zoom
	p.mover(p.arriba(4) - p.desplazar.Offset.Y)
	if p.PaginaActual != 4 || p.Zoom != zoom {
		t.Errorf("en la página %d el zoom pasa de %v a %v", p.PaginaActual, zoom, p.Zoom)
	}
	l.w.Resize(fyne.NewSize(900, 900))
	cabe("al estrechar la ventana", 3)
	p.PonerAjuste(AjustePagina)
	if _, alto := MedidaPapel(p.Contenido.Paginas[3], p.Zoom); lejosDe(alto, p.desplazar.Size().Height-margenAjuste) {
		t.Errorf("la página 4, entera, mide %v en una ventana de %v", alto, p.desplazar.Size().Height)
	}
	p.irSinApuntar(1)
	p.pararSalto()
	p.PonerAjuste(AjusteAncho)
	p.ponerGiro(90)
	cabe("girada", 1)
	p.ponerGiro(0)
	p.DosPaginas = true
	p.encuadrar()
	izq, _, _ := enLaVentana(p, 1)
	_, der, _ := enLaVentana(p, 2)
	if lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
		t.Errorf("de dos en dos, quedan a %v y %v de los bordes; quiero %v", izq, der, rellenoVisor)
	}
	p.PaginaActual = 4 // va con la 3, que es la grande
	p.encuadrar()
	if izq, _, _ := enLaVentana(p, 3); lejosDe(izq, rellenoVisor) {
		t.Errorf("con una más grande al lado, esa queda a %v del borde; quiero %v", izq, rellenoVisor)
	}
}

// Al volver a un documento se ajusta a la página en la que se dejó.
func TestAlVolverSeAjustaALaPaginaDondeSeDejo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 5, veces: map[int]float64{3: 2, 5: 3}})
	p := l.p
	p.Almacen = memoriaDePrueba{}
	p.IrA(3)
	p.pararSalto()
	p.encuadrar()
	doc := p.doc
	p.Abrir(doc)
	if p.ajustada != 0 {
		t.Errorf("empieza ajustado a la página %d", p.ajustada)
	}
	esperarQue(t, l.listo, "el sitio", func() bool { return p.sitioPuesto.Pagina == 3 })
	if izq, der, _ := enLaVentana(p, 3); p.PaginaActual != 3 || lejosDe(izq, rellenoVisor) || lejosDe(der, rellenoVisor) {
		t.Errorf("vuelve a la página %d, a %v y %v de los bordes; quiero %v", p.PaginaActual, izq, der, rellenoVisor)
	}
}

// Cambiar el zoom no mueve lo que se está viendo.
func TestAlCambiarElZoomSeSigueViendoLoMismo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	p := l.p
	p.Ajuste = AjusteLibre
	p.ponerZoom(3)
	h := p.hojas[4]
	donde := func() (x, y float32) {
		d := p.desplazar
		return (d.Offset.X + d.Size().Width/2 - h.Position().X) / h.Size().Width, (d.Offset.Y - h.Position().Y) / h.Size().Height
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(h.Position().X+500, h.Position().Y+0.4*h.Size().Height))
	x, y := donde()
	for range 4 {
		p.CambiarZoom(0.15)
	}
	if x2, y2 := donde(); abs32(x-x2) > 0.005 || abs32(y-y2) > 0.005 || x < 0.55 {
		t.Errorf("se veía %v, %v de la página 5 y ahora %v, %v", x, y, x2, y2)
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 0))
	p.CambiarZoom(0.15)
	if p.desplazar.Offset.Y != 0 {
		t.Errorf("desde el principio del documento baja a %v", p.desplazar.Offset.Y)
	}
}

// Una página que a ese zoom no admite el motor se dibuja a lo que admita, y las demás, al suyo.
func TestLaPaginaEnormeSeDibujaAOtraEscala(t *testing.T) {
	m := &motorDeColumna{total: 4, veces: map[int]float64{2: 5}}
	l := abrirLector(t, m)
	p := l.p
	p.Ajuste = AjusteLibre
	p.ponerZoom(3)
	p.redibujar()
	esperarQue(t, l.listo, "las cuatro", func() bool { return len(p.imagenes) == 4 })
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range []string{"1 a 3.00", "2 a 1.15", "3 a 3.00", "4 a 3.00"} {
		if !slices.Contains(m.dibujos, s) {
			t.Errorf("falta %q en %q", s, m.dibujos)
		}
	}
	if e := p.escalaDe(2); e < 1.15 || e > 1.16 {
		t.Errorf("de la segunda dice que es %v", e)
	}
}
