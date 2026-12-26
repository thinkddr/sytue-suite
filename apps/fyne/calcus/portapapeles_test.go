// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"errors"
	"os"
	"testing"

	"fyne.io/fyne/v2"
)

// Las pruebas no dejan la copia compartida en la carpeta de la persona: van a una
// temporal, la misma para todo el paquete (como las ventanas de una misma máquina).
//
// Y el portapapeles es el de las pruebas, no el del sistema: `htmlCopiado` es lo último que se
// le ha dado con formato.
func init() {
	copiarConFormato = func(html, _ string) error {
		htmlCopiado = html
		return errors.New("aquí no") // el texto va al que le dé cada prueba
	}
	if dir, err := os.MkdirTemp("", "calcus-copia-*"); err == nil {
		carpetaCopia = func() (string, error) { return dir, nil }
	}
}

var htmlCopiado string

// TestAFueraSaleUnaTabla: otra aplicación recibe una tabla con lo que se VE, con el texto
// escapado —una celda la puede haber escrito cualquiera que comparta la hoja— y al lado el
// texto de siempre, que es con el que Calcus reconoce su copia. VISTO EN ROJO sin escapar.
func TestAFueraSaleUnaTabla(t *testing.T) {
	c := lienzoDePrueba()
	c.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"2","B1":"=A1*3","A2":"&lt;script&gt;alert(1)&lt;/script&gt;","B2":"<b>año</b> &amp; 🚲"}}]}`)
	c.Rejilla.Seleccionar(0, 0, false)
	c.Rejilla.Seleccionar(1, 1, true)
	c.Rejilla.TypedShortcut(&fyne.ShortcutCopy{Clipboard: fyne.CurrentApp().Clipboard()})
	const quiero = "<table><tr><td>2</td><td>6</td></tr>" +
		"<tr><td>&lt;script&gt;alert(1)&lt;/script&gt;</td><td>año &amp; 🚲</td></tr></table>"
	if htmlCopiado != quiero {
		t.Errorf("se copia\n  %s\ny no\n  %s", htmlCopiado, quiero)
	}
	if s := fyne.CurrentApp().Clipboard().Content(); s != "2\t6\n<script>alert(1)</script>\taño & 🚲" {
		t.Errorf("el texto es %q", s)
	}
}

// TestSePeganFormulasDeOtraVentana: dos ventanas de Calcus son dos procesos, y la web
// entre dos pestañas pega la fórmula con sus referencias movidas. Aquí la otra ventana
// es otro lienzo que no ha copiado nada: el texto del portapapeles es el que dejó la
// primera, y la copia de alta fidelidad llega por la carpeta de la suite.
func TestSePeganFormulasDeOtraVentana(t *testing.T) {
	portapapeles := fyne.CurrentApp().Clipboard()
	una := lienzoDePrueba()
	una.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"1","A2":"<b>=A1*2</b>"}}]}`)
	una.Rejilla.Seleccionar(0, 1, false)
	una.Rejilla.Copiar(portapapeles, true) // un corte: en la otra ventana se pega como copia

	otra := lienzoDePrueba()
	otra.Rejilla.Seleccionar(1, 4, false)
	otra.Rejilla.Pegar(portapapeles.Content(), false)
	if got := otra.Libro.HTML(1, 4); got != "<b>=B4*2</b>" {
		t.Errorf("en la otra ventana se pega %q y tiene que ser la fórmula movida con su negrita", got)
	}
	if una.Libro.Crudo(0, 1) != "=A1*2" {
		t.Error("pegar en otra ventana ha vaciado el origen de la primera")
	}

	// Si otra aplicación pisa el portapapeles, se pega su texto.
	portapapeles.SetContent("hola")
	otra.Rejilla.Seleccionar(0, 0, false)
	otra.Rejilla.Pegar(portapapeles.Content(), false)
	if got := otra.Libro.Crudo(0, 0); got != "hola" {
		t.Errorf("con otro texto en el portapapeles se pega %q", got)
	}
}
