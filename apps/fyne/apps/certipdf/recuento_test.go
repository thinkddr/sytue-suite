// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// cifrasDe es la tabla del recuento, fila a fila.
func cifrasDe(a *dialogoAbierto) string {
	var out []string
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if t, ok := o.(*ui.Tabla); ok {
			for f := range t.Filas() {
				fila := make([]string, 0, len(t.Columnas))
				for c := range t.Columnas {
					fila = append(fila, t.Celda(f, c))
				}
				out = append(out, strings.Join(fila, " "))
			}
		}
	})
	return strings.Join(out, "; ")
}

// rotuloDeLaCuenta es el de la última columna.
func rotuloDeLaCuenta(a *dialogoAbierto) (rotulo string) {
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if t, ok := o.(*ui.Tabla); ok {
			rotulo = t.Columnas[len(t.Columnas)-1].Rotulo
		}
	})
	return rotulo
}

func TestElRecuentoDePalabras(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(3, "una linea con seis palabras justas"))
	p.barra.Elegir(PestOrganizar)
	accionesDe(objetosDe(w.Content()))["Recuento de palabras"][0].AlPulsar()
	a := p.dialogo
	hasta(t, func() bool { return cifrasDe(a) != "" })
	if hay := cifrasDe(a); hay != "Páginas 3; Palabras 24; Caracteres 120; Caracteres sin espacios 102; Líneas 6" {
		t.Errorf("de todo: %s", hay)
	}
	if r := rotuloDeLaCuenta(a); r != "Documento" {
		t.Errorf("de todo dice %q", r)
	}
	campo := entradaLlamada(objetosDe(a.cuerpo), p.t("pdf.dialog.organizar.pages"))
	campo.PonerTexto("2-3")
	hasta(t, func() bool { return strings.HasPrefix(cifrasDe(a), "Páginas 2; Palabras 16;") })
	if r := rotuloDeLaCuenta(a); r != "Páginas" {
		t.Errorf("de dos páginas dice %q", r)
	}
	campo.PonerTexto("9")
	if a.fallo != "" || !strings.HasPrefix(cifrasDe(a), "Páginas 2;") {
		t.Errorf("una página que no existe cambia la cuenta: %s (%s)", cifrasDe(a), a.fallo)
	}
}

// Lo seleccionado va en su columna, sin páginas.
func TestElRecuentoDeLoSeleccionado(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "una linea con seis palabras justas"))
	p.hojas[0].PonerSeleccion([]CajaSVG{{Ancho: 10, Alto: 10}})
	p.copiable = "seis pala-\nbras"
	a := abrirElDeVista(t, p, DialogoRecuento)
	hasta(t, func() bool { return cifrasDe(a) != "" })
	if hay := cifrasDe(a); hay != "Páginas  1; Palabras 2 8; Caracteres 13 40; Caracteres sin espacios 12 34; Líneas 2 2" {
		t.Errorf("queda %s", hay)
	}
	a.cerrar()

	p.hojas[0].PonerSeleccion(nil)
	if a = abrirElDeVista(t, p, DialogoRecuento); strings.Contains(p.textoElegido(), "pala") {
		t.Error("cuenta una selección que ya no se ve")
	}
}
