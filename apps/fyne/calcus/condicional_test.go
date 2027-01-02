// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los vectores son los de `packages/office/test/sheets-advanced.test.ts` y
// `sheets-format.test.ts`.

// TestLaReglaDeFormulaSeEvaluaEnElMotor: la regla «=A1>2» sobre A1:A3 se desplaza a
// cada celda y la evalúa el motor del libro, en una celda de apoyo que después se vacía.
func TestLaReglaDeFormulaSeEvaluaEnElMotor(t *testing.T) {
	c := lienzoDePrueba()
	for f, v := range []string{"1", "5", "3"} {
		c.Libro.Escribir(0, f, v)
	}
	c.Rejilla.Seleccionar(0, 0, false)
	c.Mandar(CmdCondAnadir, `{"range":"A1:A3","kind":"formula","formula":"=A1>2","fill":"#E9D5FF"}`)
	if d := c.Libro.decoracionDe(0, 0); d != nil && d.Relleno != "" {
		t.Error("A1 (1) no es mayor que 2 y se ha rellenado")
	}
	if d := c.Libro.decoracionDe(0, 1); d == nil || d.Relleno != "#E9D5FF" {
		t.Error("A2 (5) es mayor que 2 y no se ha rellenado")
	}
	if v, _ := c.Libro.motor.GetValue(c.Libro.Hoja(), "XFD1048576"); v != "" {
		t.Errorf("la celda de apoyo se ha quedado con %v", v)
	}
	// Y se pinta: el relleno condicional es el fondo de la celda.
	img := pinta(t, 560, 300, c)
	if got := px(img, AnchoCabecera+AnchoCelda/2, c.Barra.AltoEn(560)+2*AltoCelda+4); !cerca(got, color.NRGBA{R: 0xE9, G: 0xD5, B: 0xFF, A: 0xff}) {
		t.Errorf("A2 pinta %v con el relleno condicional", got)
	}
	// Cambiar A2 lo recalcula.
	c.Libro.Escribir(0, 1, "0")
	if d := c.Libro.decoracionDe(0, 1); d != nil && d.Relleno != "" {
		t.Error("el formato condicional no se ha recalculado al cambiar la celda")
	}
}

// TestLasEtiquetasDeLasReglasSeTraducenComoEnLaWeb: el gestor de reglas y el de
// validaciones componen la etiqueta con las mismas claves que `condRuleLabel` y
// `validationLabel`, en el idioma de la interfaz. Los mismos casos que los tests de la
// web (`sheets-advanced.test.ts` y `sheets-validation.test.ts`).
func TestLasEtiquetasDeLasReglasSeTraducenComoEnLaWeb(t *testing.T) {
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	c := &editor.Contexto{T: tr.T}
	cinco := "5"
	for _, caso := range []struct {
		r      ReglaCond
		quiero string
	}{
		{ReglaCond{Clase: "dataBar"}, "Barra de datos"},
		{ReglaCond{Clase: "top", Puesto: 5, Porcien: true}, "5 % superiores"},
		{ReglaCond{Op: "gt", Valor: &cinco}, "Mayor que 5"},
		{ReglaCond{Clase: "colorScale", Escala: []string{"#fff", "#000"}}, "Escala de 2 colores"},
	} {
		if got := etiquetaRegla(c, caso.r); got != caso.quiero {
			t.Errorf("etiquetaRegla(%+v) = %q y la web dice %q", caso.r, got, caso.quiero)
		}
	}
	for _, caso := range []struct {
		v      Validacion
		quiero string
	}{
		{Validacion{Valores: []string{"a", "b"}}, "a, b"},
		{Validacion{Tipo: "number", Op: "between", A: "1", B: "5"}, "Número entre 1 y 5"},
		{Validacion{Tipo: "date", Op: "gt", A: "1/1/2020"}, "Fecha > 1/1/2020"},
		{Validacion{Tipo: "textLength", Op: "le", A: "5"}, "Longitud del texto ≤ 5"},
		{Validacion{Tipo: "formula", Formula: "=A1>0"}, "Fórmula: =A1>0"},
	} {
		if got := etiquetaValidacion(c, caso.v); got != caso.quiero {
			t.Errorf("etiquetaValidacion(%+v) = %q y la web dice %q", caso.v, got, caso.quiero)
		}
	}
}
