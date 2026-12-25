// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// # Lo que se teclea y lo que se lee, en el idioma de la interfaz (`sheets/edicion.ts`)
//
// Una celda guarda siempre lo mismo —punto decimal, fechas en su número de serie, fórmulas en
// inglés— y quien la mira o la edita ve y teclea lo de su idioma: «1,5», «15/3/2024»,
// `=SUMA(A1;1,5)`.

// region es `regionHoja`: la del idioma de la interfaz, que pone NuevaApp.
var region = formula.RegionDe("es")

// verCelda es `verCelda`: lo que se enseña de un valor, con la coma y los nombres de quien
// mira. El que se compara y se guarda, que no depende de nadie, es formula.Display.
func verCelda(v formula.Value) string { return numfmt.Ver(region, v) }

func (f *FormatoNum) deEntrada() *formula.FormatoDeEntrada { return (*formula.FormatoDeEntrada)(f) }

// formatoDe es el formato de número de una celda de la hoja activa, o nil.
func (l *Libro) formatoDe(k Celda) *FormatoNum {
	if f, ok := l.h().formatos[k]; ok {
		return &f
	}
	return nil
}

// Edicion es `textoDeEdicion`: el texto de una celda como se edita, en ella y en la barra.
func (l *Libro) Edicion(c, f int) string {
	return formula.TextoParaEditar(l.Crudo(c, f), l.formatoDe(Celda{C: c, F: f}).deEntrada(), region)
}

// interpretar es lo que quedaría en la celda al teclear `texto` en ella (`escribirTexto`).
func (l *Libro) interpretar(c, f int, texto string) formula.Entrada {
	if strings.TrimSpace(texto) == "" {
		return formula.Entrada{}
	}
	return formula.EntradaDeCelda(texto, l.Crudo(c, f), l.formatoDe(Celda{C: c, F: f}).deEntrada(), region, formula.AnioDeHoy())
}

// Teclear escribe en una celda lo tecleado, con el formato que pida («15/3/2024», «12 %»).
func (l *Libro) Teclear(c, f int, texto string) { l.escribir(c, f, l.interpretar(c, f, texto)) }

// tecleada es la celda que deja un texto que viene de otro programa: como si se tecleara.
func tecleada(texto string) celdaCopia {
	if strings.TrimSpace(texto) == "" {
		return celdaCopia{}
	}
	e := formula.InterpretarEntrada(texto, region, formula.AnioDeHoy())
	cc := celdaCopia{html: escaparHTML(e.Raw), num: (*FormatoNum)(e.Formato), vale: e.Raw}
	if n, ok := formula.ValorLiteral(e.Raw).(float64); ok {
		cc.valor = &n
	}
	return cc
}
