// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La nota rápida («llamó el martes, quiere presupuesto»), que se añade desde la ficha sin
// abrir el editor: `NotaRapida` de ExtrasDeFicha.tsx.

// notaRapida es lo que se está escribiendo. Vive en la Pantalla y no en el widget porque
// la ficha se rehace al repintar; es de UN contacto, y al abrir otro se descarta: lo
// escrito para una persona no puede guardarse en otra.
type notaRapida struct {
	id      string
	area    *ui.AreaTexto
	ocupada bool
}

// conNotaNueva pone la línea nueva ARRIBA y con su fecha: lo último es lo que se busca.
func conNotaNueva(nota, texto, fecha string) string {
	return strings.TrimSpace(fecha + " — " + strings.TrimSpace(texto) + "\n" + strings.TrimSpace(nota))
}

// campoNota es el valor de «Nota»: la que hay y, si se puede escribir, la rápida debajo.
func (p *Pantalla) campoNota(c api.Contact, v tema.Variante) fyne.CanvasObject {
	var hijos []fyne.CanvasObject
	if strings.TrimSpace(c.Note) != "" {
		hijos = append(hijos, p.nota(c.Note, v))
	}
	if p.AlNota != nil && p.escribe() {
		hijos = append(hijos, p.anadirNota(c))
	}
	return ui.EnColumna(tema.Espacio(2), hijos...)
}

// escribiendoNota dice si el cuadro de la nota rápida de esa ficha está abierto.
func (p *Pantalla) escribiendoNota(c api.Contact) bool {
	return p.notaRapida != nil && p.notaRapida.id == c.ID
}

func (p *Pantalla) anadirNota(c api.Contact) fyne.CanvasObject {
	n := p.notaRapida
	if !p.escribiendoNota(c) {
		p.notaRapida = nil
		abrir := ui.NuevoBoton(p.t("detail.addNote", nil), func() {
			p.notaRapida = p.nuevaNotaRapida(c.ID)
			p.rehacerFicha()
			if l := fyne.CurrentApp().Driver().CanvasForObject(p.notaRapida.area); l != nil {
				l.Focus(p.notaRapida.area)
			}
		}).Con(ui.Fantasma, ui.TallaSM)
		// `-ml-3`: el relleno del botón fantasma, para que su texto caiga en la columna.
		return conRelleno(ui.Margen{Izq: -tema.Espacio(3)}, container.New(ui.Fila{}, abrir))
	}
	anadir := ui.NuevoBoton(p.t("common.add", nil), nil).Con(ui.Primario, ui.TallaSM)
	cancelar := ui.NuevoBoton(p.t("common.cancel", nil), func() {
		p.notaRapida = nil
		p.rehacerFicha()
	}).Con(ui.Secundario, ui.TallaSM)
	alDia := func() {
		anadir.Cargando = n.ocupada
		anadir.Inerte = n.ocupada || strings.TrimSpace(n.area.Texto()) == ""
		cancelar.Inerte = n.ocupada
		anadir.Refresh()
		cancelar.Refresh()
	}
	anadir.AlPulsar = func() {
		texto := n.area.Texto()
		if n.ocupada || strings.TrimSpace(texto) == "" {
			return
		}
		n.ocupada = true
		alDia()
		p.AlNota(c, conNotaNueva(c.Note, texto, i18n.FormatDate(p.locale(), time.Now())), func(err error) {
			n.ocupada = false
			// Si falla, lo escrito se queda en el cuadro: perderlo sería peor que el fallo.
			if err == nil && p.notaRapida == n {
				p.notaRapida = nil
				p.rehacerFicha()
				return
			}
			alDia()
		})
	}
	n.area.AlCambiar(func(string) { alDia() })
	alDia()
	return ui.EnColumna(tema.Espacio(2), n.area, container.New(ui.Fila{Hueco: tema.Espacio(2)}, anadir, cancelar))
}

func (p *Pantalla) nuevaNotaRapida(id string) *notaRapida {
	area := ui.NuevaAreaTexto(p.t("detail.addNotePlaceholder", nil))
	area.Rotulo, area.Filas = p.t("detail.addNote", nil), 2
	return &notaRapida{id: id, area: area}
}

// rehacerFicha rehace la ficha sin perder por dónde iba: la nota está al final, y volver
// arriba al pulsar «Añadir a la nota» dejaría el cuadro fuera de la vista.
func (p *Pantalla) rehacerFicha() {
	desde := func() *container.Scroll {
		if p.armazon == nil {
			return nil
		}
		s, _ := p.armazon.Contenido.(*container.Scroll)
		return s
	}
	var offset fyne.Position
	if s := desde(); s != nil {
		offset = s.Offset
	}
	if !p.Actualizar(ParteFicha) {
		return
	}
	if s := desde(); s != nil {
		s.ScrollToOffset(offset)
	}
}
