// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La vista «Mes» del diario: la rejilla de lunes a domingo del mes del día abierto. Pulsar un
// día lo abre; las flechas de la cabecera cambian de mes.

// lineasMes son las notas que enseña cada día; las demás se cuentan.
const lineasMes = 3

// diasDelMes son los del mes de `d`, del 1 al último.
func diasDelMes(d time.Time) []time.Time {
	primero := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
	out := make([]time.Time, 0, 31)
	for x := primero; x.Month() == primero.Month(); x = x.AddDate(0, 0, 1) {
		out = append(out, x)
	}
	return out
}

// mesVecino es el mismo día `k` meses más allá, o el último si ese mes no llega: del 31 de
// enero se va al 28 de febrero, no al 3 de marzo.
func mesVecino(d time.Time, k int) time.Time {
	dias := diasDelMes(time.Date(d.Year(), d.Month()+time.Month(k), 1, 0, 0, 0, 0, d.Location()))
	return dias[min(d.Day(), len(dias))-1]
}

func (p *Pantalla) vistaMes(abierto time.Time, margenX float32, v tema.Variante) fyne.CanvasObject {
	estrecha := p.anchoVentana() < ui.CorteMD
	dias := diasDelMes(abierto)
	nombres := i18n.WeekdaysShort(p.loc)
	cabeza := make([]fyne.CanvasObject, 0, len(nombres))
	celdas := make([]fyne.CanvasObject, 0, 6+len(dias))
	for _, d := range nombres {
		nombre := ui.NuevoParrafo(d, tema.TextoXS, ui.Medio, "text-subtle", v)
		nombre.Alineacion = fyne.TextAlignCenter
		cabeza = append(cabeza, nombre)
	}
	for range (int(dias[0].Weekday()) + 6) % 7 {
		celdas = append(celdas, container.NewWithoutLayout())
	}
	for _, d := range dias {
		celdas = append(celdas, p.celdaMes(d, d.Equal(abierto), estrecha, v))
	}
	return container.New(ui.Margen{Izq: margenX, Der: margenX, Arr: tema.Espacio(2), Abj: tema.Espacio(8)},
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			container.New(ui.Rejilla{Fijas: 7, Hueco: tema.Espacio(1)}, cabeza...),
			container.New(ui.Rejilla{Fijas: 7, Hueco: tema.Espacio(1)}, celdas...)))
}

// celdaMes es un día. El abierto lleva borde y hoy, el número en un círculo: ninguno de los dos
// se dice solo con color, y el rótulo también lo dice.
func (p *Pantalla) celdaMes(d time.Time, abierto, estrecha bool, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	esHoy := d.Format(time.DateOnly) == time.Now().Format(time.DateOnly)
	rotulo := []string{i18n.FormatDateLong(p.loc, d)}
	if esHoy {
		rotulo = append(rotulo, t("daily.today", nil))
	}
	var notas []api.Note
	pendientes := 0
	for _, n := range p.dia.dias[d.Format(time.DateOnly)].Notes {
		if resumenNota(n.Title, n.Content, maxResumen) == "" {
			continue // un separador no tiene línea que enseñar
		}
		notas = append(notas, n)
		if n.Kind == "todo" && !DeNota(n).Terminada() {
			pendientes++
		}
	}
	if len(notas) > 0 {
		rotulo = append(rotulo, t("daily.marks", i18n.Vars{"total": len(notas), "pending": pendientes}))
	}

	peso, tinta := ui.Normal, "text"
	if esHoy {
		peso, tinta = ui.SemiNegrita, "primary-text"
	}
	circulo := canvas.NewRectangle(color.Transparent)
	circulo.CornerRadius = tema.Espacio(3.5)
	circulo.SetMinSize(fyne.NewSquareSize(tema.Espacio(7)))
	if esHoy {
		circulo.StrokeColor, circulo.StrokeWidth = tema.Color("primary", v), 1.5
	}
	numero := container.NewStack(circulo, container.NewCenter(lineaTok(strconv.Itoa(d.Day()), tema.TextoSM, peso, tinta, v)))
	piezas := []fyne.CanvasObject{container.New(ui.Fila{}, numero)}
	alto := tema.Espacio(26)
	if estrecha {
		alto = tema.Espacio(10)
		piezas[0] = container.NewCenter(numero)
		if len(notas) > 0 {
			punto := canvas.NewRectangle(tema.Color("text-subtle", v))
			if pendientes > 0 {
				punto.FillColor = tema.Color("primary", v)
			}
			punto.CornerRadius = tema.Espacio(0.75)
			punto.SetMinSize(fyne.NewSquareSize(tema.Espacio(1.5)))
			piezas = append(piezas, container.NewCenter(punto))
		}
	} else {
		for _, n := range notas[:min(len(notas), lineasMes)] {
			tinta := "text"
			if DeNota(n).Terminada() {
				tinta = "text-subtle"
			}
			piezas = append(piezas, ui.NuevoParrafo(resumenNota(n.Title, n.Content, maxResumen), tema.TextoXS, ui.Normal, tinta, v).Recortado(1))
		}
		if k := len(notas) - lineasMes; k > 0 {
			piezas = append(piezas, lineaTok("+"+strconv.Itoa(k), tema.TextoXS, ui.Medio, "text-subtle", v))
		}
	}
	suelo := canvas.NewRectangle(color.Transparent)
	suelo.SetMinSize(fyne.NewSize(1, alto)) // una semana vacía mide como las demás
	o := NuevaOpcion(strings.Join(rotulo, ", "),
		container.NewStack(suelo, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, piezas...)), func() { p.irAlDia(d) })
	filaDePagina(o)
	o.PX, o.PY, o.Radio, o.Borde, o.Fila = tema.Espacio(1), tema.Espacio(1), tema.RadioMD, true, true
	if abierto {
		o.Activa, o.FondoActivo, o.BordeActivo = true, tema.Color("selected", v), tema.Color("primary", v)
	}
	return o
}

// irAlDia abre `d` en la vista «Día».
func (p *Pantalla) irAlDia(d time.Time) {
	if !p.hayRed() {
		return
	}
	p.dia.vista = VistaDia
	llamar1(p.lateral.AlDia, d.Format(time.DateOnly))
}
