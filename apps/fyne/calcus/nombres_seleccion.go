// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Crear nombres desde la selección
//
// Qué nombre sale de cada rótulo está en `apps/nucleo/formula/analisis/nombres.go`; aquí, el
// libro (`crearNombres` de sheets/nombres.ts) y su cuadro (`NombresDeSeleccion`).

// CmdNombresDeSeleccion lleva el JSON de analisis.LadosNombres; sin él, abre el cuadro.
const CmdNombresDeSeleccion editor.Comando = "namesfrom"

// zonaElegida es sobre lo que actúa una herramienta: lo elegido, sin pasar de lo usado, o los
// datos que rodean a la celda.
func (c *Lienzo) zonaElegida() formula.Rect {
	l, r := c.Libro, c.Rejilla
	if r.ext == nil {
		return analisis.ZonaDeDatos(func(c, f int) bool { return l.HTML(c, f) != "" }, r.sel.C, r.sel.F)
	}
	z := r.rect()
	if _, _, c2, f2, ok := l.usado(); ok {
		z.C2, z.R2 = min(z.C2, c2), min(z.R2, f2)
	}
	return z
}

// CrearNombres añade los propuestos, del ámbito del libro, en un paso de deshacer. El que ya
// existe con otra definición no se cambia: va en `ocupados`.
func (l *Libro) CrearNombres(propuestos []analisis.NombrePropuesto) (hechos int, ocupados []string) {
	antes := l.f.nombres
	lista := slices.Clone(antes)
	for _, x := range propuestos {
		n := Nombre{Name: x.Nombre, Ref: NormalizarRefNombre(Ref(x.Rect.C1, x.Rect.R1)+":"+Ref(x.Rect.C2, x.Rect.R2), l.Hoja())}
		clave := claveAmbito(n.Name, "")
		if slices.ContainsFunc(lista, func(y Nombre) bool { return claveAmbito(y.Name, y.Sheet) == clave && y.Ref == n.Ref }) {
			continue // ya estaba igual
		}
		l.f.nombres = lista
		if l.ErrorDeNombre(n, nil) != "" {
			ocupados = append(ocupados, n.Name)
			continue
		}
		lista = append(lista, n)
		hechos++
	}
	l.f.nombres = antes
	if hechos > 0 {
		l.anotar()
		l.f.nombres = lista
		l.rehacerMotor()
	}
	return hechos, ocupados
}

func (c *Lienzo) nombrarSeleccion(valor string) {
	if valor == "" {
		c.cuadroNombres()
		return
	}
	var lados analisis.LadosNombres
	if json.Unmarshal([]byte(valor), &lados) != nil {
		return
	}
	hechos, ocupados := c.Libro.CrearNombres(analisis.NombresDesde(c.zonaElegida(), lados, c.Libro.Texto))
	switch {
	case hechos == 0 && len(ocupados) == 0:
		c.advertir("names.fromSel", "names.fromSel.none")
		return
	case len(ocupados) == 0:
		c.contar("names.fromSel.done", "", i18n.Vars{"n": hechos})
	case c.AlAviso != nil:
		nombres := strings.Join(ocupados[:min(len(ocupados), 5)], ", ")
		if len(ocupados) > 5 {
			nombres += "…"
		}
		c.AlAviso(ui.AvisoAdvertencia, c.t("names.fromSel.done", i18n.Vars{"n": hechos}),
			c.t("names.fromSel.taken", i18n.Vars{"names": nombres}))
	}
	if hechos > 0 {
		c.trasCambio()
	}
}

func (c *Lienzo) cuadroNombres() *cuadro {
	z := c.zonaElegida()
	lados := analisis.LadosPropuestos(z, c.Libro.Valor)
	var q *cuadro
	alDia := func() {
		if q != nil {
			q.aceptar.Inerte = lados == analisis.LadosNombres{}
			q.aceptar.Refresh()
		}
	}
	casillas := make([]fyne.CanvasObject, 0, 4)
	for _, x := range []struct {
		clave string
		en    *bool
	}{{"top", &lados.Top}, {"left", &lados.Left}, {"bottom", &lados.Bottom}, {"right", &lados.Right}} {
		casillas = append(casillas, casillaDeCuadro(c.t("names.fromSel."+x.clave, nil), *x.en, func(si bool) {
			*x.en = si
			alDia()
		}))
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rango := Ref(z.C1, z.R1) + ":" + Ref(max(z.C1, z.C2), max(z.R1, z.R2))
	q = c.abrirCuadro("names.fromSel", "action.ok", func() { c.mandar(CmdNombresDeSeleccion, lados) },
		ui.NuevoParrafo(c.t("names.fromSel.hint", i18n.Vars{"range": rango}), tema.TextoSM, ui.Normal, "text-muted", v),
		container.New(ui.Columna{Hueco: huecoOpcion}, casillas...))
	alDia()
	return q
}
