// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
)

// Al guardar un cambio las páginas pasan de como estaban a como quedan sin borrarse entre medias, y
// las que se ven lo hacen a la vez que lo demás.
func TestTrasUnCambioLaPaginaNoSeBorra(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(9, "Dice algo."))
	hasta(t, func() bool { return p.imagenes[1] != nil && p.imagenes[4] != nil })
	antes, contenido := p.imagenes[1], p.Contenido
	fyne.DoAndWait(func() {
		p.trasRed = func() {
			for _, h := range p.hojas[:4] {
				if h.estado != HojaDibujada || p.panel.Imagen(h.Numero()) == nil {
					t.Errorf("la página %d se borra", h.Numero())
				}
			}
			if p.Contenido != contenido && p.imagenes[1] == nil {
				t.Error("ha llegado el documento y la página que se ve sigue siendo la de antes")
			}
		}
		p.Aplicar(unaNota(), "", nil)
	})
	hasta(t, func() bool { return p.Contenido != contenido && p.imagenes[1] != nil && p.imagenes[4] != nil })
	fyne.DoAndWait(func() {
		p.trasRed = nil
		if p.imagenes[1] == antes || p.hojas[0].imagen != p.imagenes[1] || p.viejas[1] != nil {
			t.Error("se sigue viendo la de antes")
		}
	})
}

// Si las páginas del documento son otras, como al volver a una versión, no se enseña ninguna de antes.
func TestSiLasPaginasSonOtrasNoSeEnsenanLasDeAntes(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 3})
	p := l.p
	esperarQue(t, l.listo, "la primera", func() bool { return p.imagenes[1] != nil })
	igual := *p.Contenido
	p.PonerContenido(&igual)
	if p.imagenes[1] != nil || p.hojas[0].estado != HojaDibujada {
		t.Error("con las mismas páginas, se borra")
	}
	otro := *p.Contenido
	otro.Paginas = []Pagina{otro.Paginas[1], otro.Paginas[0]}
	otro.Paginas[0].Ancho = 500
	p.PonerContenido(&otro)
	if p.hojas[0].estado == HojaDibujada {
		t.Error("enseña una página de otro documento")
	}
	p.ponerImagen(1, image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	p.versionRestaurada(p.doc, 1)
	if p.imagenDe(1) != nil {
		t.Error("al volver a otra versión se queda con lo dibujado")
	}
}
