// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EL TAMAÑO DEL TEXTO: cuatro, de quien mira y de este equipo. Cambia el cuerpo de las notas al
// leer y al escribir, y nada más: ni el título, ni lo que se exporta o se publica.

// tamanosTexto van en el orden en que se ofrecen. El `id` es lo que se guarda, el mismo en la web.
var tamanosTexto = []struct {
	id, clave string
	factor    float32
}{
	{"s", "note.textSmall", 0.9},
	{"m", "note.textNormal", 1},
	{"l", "note.textLarge", 1.15},
	{"xl", "note.textLarger", 1.3},
}

// tamanoTexto es su posición; uno que no se conoce es el normal.
func tamanoTexto(id string) int {
	for i, x := range tamanosTexto {
		if x.id == id {
			return i
		}
	}
	return 1
}

func factorTexto(id string) float32 { return tamanosTexto[tamanoTexto(id)].factor }

// ponerTamano cambia el del editor abierto, sin tocar lo escrito ni el cursor.
func (e *EditorNota) ponerTamano(factor float32) {
	if l := letraCuerpo.a(factor); l != e.letra {
		e.letra, e.zona.maq = l, nil
		e.repintar()
	}
}

// dialogoTamanoTexto se aplica al pulsar, y se ve detrás del diálogo.
func (p *Pantalla) dialogoTamanoTexto() {
	rotulos := make([]string, len(tamanosTexto))
	for i, x := range tamanosTexto {
		rotulos[i] = p.tr.T(x.clave, nil)
	}
	p.dialogoEleccion("note.textSize", rotulos, tamanoTexto(p.recuerdos.texto), func(i int) {
		p.recuerdos.texto = tamanosTexto[i].id
		p.guardarRecuerdo("texto", p.recuerdos.texto)
		if p.edicion != nil {
			p.edicion.editor.ponerTamano(tamanosTexto[i].factor)
		}
		p.Repintar()
	})
}

// dialogoEleccion es un ajuste con una sola elección: vale al pulsarla y el pie solo lo cierra.
func (p *Pantalla) dialogoEleccion(titulo string, rotulos []string, elegida int, alElegir func(int)) {
	radios := make([]*ui.Eleccion, len(rotulos))
	filas := make([]fyne.CanvasObject, len(rotulos))
	for i, r := range rotulos {
		radios[i] = ui.NuevoRadio(r, func(bool) {
			for j, x := range radios {
				x.Marcada = j == i
				x.Refresh()
			}
			alElegir(i)
		})
		radios[i].Marcada = i == elegida
		filas[i] = radios[i]
	}
	var d *ui.Dialogo
	listo := ui.NuevoBoton(p.tr.T("common.done", nil), func() { d.Cerrar() })
	d = ui.NuevoDialogo(p.tr.T(titulo, nil), container.New(ui.Columna{Hueco: tema.Espacio(2)}, slices.Clip(filas)...)).Con(ui.DialogoSM, listo)
	p.mostrar(d)
}
