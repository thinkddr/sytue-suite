// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"maps"
	"math"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
)

// LO QUE OCUPAN LAS PÁGINAS. Un A4 a dos puntos por píxel son 8 MB, y al leer un documento se
// guardaban todas: con 60 páginas la app llegaba a 485 MB, y en un teléfono el sistema la cerraba.
// Ahora se guardan las que caben, de cerca a lejos; de las demás, una pequeña, que es la que enseña
// el panel de Páginas y la que se ve al volver a ellas mientras llega la buena.

const (
	// memoriaDibujos es lo que pueden ocupar: unas dieciséis páginas a dos puntos por píxel.
	memoriaDibujos      = 128 << 20
	memoriaDibujosMovil = 48 << 20
	// ladoChico es el lado mayor de la pequeña: lo que mide en el panel, a dos puntos por píxel.
	//
	// ponytail: son 100 KB por página leída y no se sueltan: 100 MB tras leer mil. Si estorba, en JPEG.
	ladoChico = 192
)

// memoriaParaDibujos es la que toca en este aparato.
func memoriaParaDibujos() int {
	if ui.EsTactil() {
		return memoriaDibujosMovil
	}
	return memoriaDibujos
}

// alcance es cuántas páginas más allá de la que se lee se piden y no se sueltan: las de siempre
// (ANTICIPO y LOTE) mientras quepan en media reserva, y si no menos. Ampliando, una sola llega a 60 MB.
func (p *Pantalla) alcance(n int) int {
	pag, ok := p.paginaDe(n)
	if !ok {
		return paginasLote
	}
	e := p.escala
	if e == 0 {
		e = p.escalaDeDibujo()
	}
	e = acotarEscala(e, pag)
	pesa := int(4 * pag.Ancho * e * pag.Alto * e)
	return min(max(memoriaParaDibujos()/2/max(pesa, 1), 1), paginasAntes+paginasLote-1)
}

// lejosDe es a cuántas páginas está esa de la que se lee en la ventana que la tenga más cerca, sin
// contar las que se piden alrededor: 0 es que no se suelta, que sería volver a pedirla en el acto.
func (p *Pantalla) lejosDe(n int) int {
	lejos := math.MaxInt
	for _, v := range p.ventanas {
		d := max(n-v.PaginaActual, v.PaginaActual-n) - p.alcance(v.PaginaActual)
		lejos = min(lejos, max(d, 0))
	}
	return lejos
}

// losQueSobran son los dibujos que no caben en ese presupuesto.
func (p *Pantalla) losQueSobran(presupuesto int) map[int]image.Image {
	todos := maps.Clone(p.viejas)
	if todos == nil {
		todos = map[int]image.Image{}
	}
	maps.Copy(todos, p.imagenes)
	sobran := map[int]image.Image{}
	paginas := slices.SortedFunc(maps.Keys(todos), func(a, b int) int { return p.lejosDe(a) - p.lejosDe(b) })
	for _, n := range paginas {
		t := todos[n].Bounds().Size()
		presupuesto -= 4 * t.X * t.Y
		if presupuesto < 0 && p.lejosDe(n) > 0 {
			sobran[n] = todos[n]
		}
	}
	return sobran
}

// encogerLoLejano cambia los que sobran por su pequeña. Se encogen aparte, que cada uno tarda más que
// un fotograma, y hasta entonces se siguen viendo.
func (p *Pantalla) encogerLoLejano() {
	sobran := p.losQueSobran(memoriaParaDibujos())
	if len(sobran) == 0 || p.encogiendo {
		return
	}
	p.encogiendo = true
	doc := p.doc
	go func() {
		chicas := make(map[int]image.Image, len(sobran))
		for n, img := range sobran {
			chicas[n] = miniatura.Reducir(img, ladoChico)
		}
		fyne.Do(func() {
			p.encogiendo = false
			if p.doc != doc {
				return
			}
			for n, img := range sobran {
				// Mientras tanto se puede haber vuelto a ella, o haber llegado otra.
				if p.imagenDe(n) != img || p.lejosDe(n) == 0 {
					continue
				}
				delete(p.imagenes, n)
				delete(p.viejas, n)
				if p.chicas == nil {
					p.chicas = map[int]image.Image{}
				}
				p.chicas[n] = chicas[n]
				p.enCada(func() {
					if n <= len(p.hojas) {
						p.ponerDibujo(p.hojas[n-1], chicas[n])
					}
				})
			}
			p.encogerLoLejano() // las que han llegado mientras tanto
		})
	}()
}

// soltarLoLejano tira la copia girada de las páginas que ya no están cerca: se vuelve a hacer al llegar
// a ellas.
func (p *Pantalla) soltarLoLejano(n int) {
	for _, h := range p.hojas {
		if d := h.Numero() - n; d > paginasAntes || -d > paginasAntes {
			h.mu.Lock()
			h.girada = nil
			h.mu.Unlock()
		}
	}
}
