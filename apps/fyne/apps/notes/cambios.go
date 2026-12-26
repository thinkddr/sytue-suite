// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// QUÉ HA CAMBIADO entre dos textos de una nota: en el historial de versiones, la elegida contra
// la nota de ahora; en un conflicto, la del otro contra la de aquí. La comparación es la de
// diferencias.go; aquí, de dónde salen las líneas y cómo se pintan.

// textoComparado es un lado de la comparación.
type textoComparado struct{ titulo, contenido string }

// cambiosEntre son las líneas que se enseñan, con las iguales plegadas; ninguna si el texto es
// el mismo (`cambiosEntre` de client/diferencias.ts).
func cambiosEntre(antes, ahora textoComparado) []lineaDif {
	otroTitulo := strings.TrimSpace(antes.titulo) != strings.TrimSpace(ahora.titulo)
	lado := func(x textoComparado) []string {
		var ls []string
		if s := strings.TrimSpace(x.titulo); otroTitulo && s != "" {
			ls = append(ls, s) // un título vacío no es una línea: que se vea el que hay
		}
		for s := range strings.SplitSeq(htmlAMarkdown(x.contenido), "\n") {
			if strings.TrimSpace(s) != "" {
				ls = append(ls, s)
			}
		}
		return ls
	}
	d := diferencias(lado(antes), lado(ahora))
	if !slices.ContainsFunc(d, func(l lineaDif) bool { return l.T != "=" }) {
		return nil
	}
	return plegarIguales(d)
}

// lineaCambio es el texto de una línea, que dice al leerla si se ha añadido o quitado: el signo
// y el color no se oyen.
type lineaCambio struct {
	ui.Parrafo
	leido string
}

func (l *lineaCambio) AccessibilityLabel() string { return l.leido }

// cajaCambios es el recuadro con las líneas, o que el texto es el mismo.
func cajaCambios(tr *i18n.Translator, d []lineaDif, v tema.Variante) fyne.CanvasObject {
	t := tr.T
	if len(d) == 0 {
		return ui.NuevoParrafo(t("versions.noChanges", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	}
	// ponytail: una línea, un widget. Con miles de líneas cambiadas tarda en abrirse; si llega a
	// pasar, una lista que solo monte las que se ven.
	filas := make([]fyne.CanvasObject, len(d))
	for i, l := range d {
		filas[i] = filaCambio(t, l, v)
	}
	return container.New(ui.Columna{Hueco: 1}, filas...)
}

func filaCambio(t func(string, i18n.Vars) string, l lineaDif, v tema.Variante) fyne.CanvasObject {
	signo, texto, leido, tinta, fondo := "", l.S, l.S, "text-muted", ""
	switch l.T {
	case "+":
		signo, leido, tinta, fondo = "+", t("versions.added", nil)+": "+l.S, "success-text", "success-bg"
	case "-":
		signo, leido, tinta, fondo = "−", t("versions.removed", nil)+": "+l.S, "danger-text", "danger-bg"
	case "…":
		texto, leido, tinta = "⋯", "⋯", "text-subtle"
	default:
	}
	p := &lineaCambio{Texto: texto, Escalon: tema.TextoSM, Peso: ui.Normal, Tinta: tema.Color(tinta, v), PartirPalabras: true, leido: leido}
	p.ExtendBaseWidget(p)
	fila := container.New(ui.Margen{Izq: tema.Espacio(1.5), Der: tema.Espacio(1.5), Arr: tema.Espacio(0.5), Abj: tema.Espacio(0.5)},
		container.New(&filaElastica{hueco: tema.Espacio(1.5), elastico: 1, arriba: true},
			container.New(&celdaGlifo{lado: tema.TextoSM.Linea}, lineaTok(signo, tema.TextoSM, ui.SemiNegrita, tinta, v)), p))
	if fondo == "" {
		return fila
	}
	r := canvas.NewRectangle(tema.Color(fondo, v))
	r.CornerRadius = tema.RadioSM
	return container.NewStack(r, fila)
}

// interruptorCambios es «Ver cambios»: apagado al abrir el diálogo, y el mismo mientras dura,
// para que rehacer lo de debajo no le quite el foco.
func interruptorCambios(tr *i18n.Translator, alCambiar func(bool)) *ui.Conmutador {
	c := ui.NuevoConmutador(tr.T("versions.changes", nil), alCambiar)
	c.Escalon = tema.TextoSM
	return c
}
