// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

const tablaSuelta = `<table data-cabecera-alternada=""><tbody>` +
	`<tr style="background-color: rgb(226, 232, 240);"><td style="font-weight: 600;">Mes</td><td style="font-weight: 600; background: #112233;"><span style="color: rgb(255, 255, 255);">Total</span></td></tr>` +
	`<tr><td>enero</td><td>10</td></tr><tr><td>febrero</td><td>2</td></tr></tbody></table>`

// aspecto es el fondo de cada celda de la tabla del documento, y si va en negrita.
func aspecto(t *testing.T, d *Documento) (out []string) {
	t.Helper()
	for _, c := range d.Bloques()[0].Celda.Tabla.Celdas {
		f, _ := hexEscrito(declaracion(c.nodo, "background-color"))
		if declaracion(c.nodo, "font-weight") == "700" {
			f += " b"
		}
		out = append(out, f)
	}
	return out
}

// TestElEstiloDeTablaSeReparte: elegir uno reemplaza el aspecto que hubiera, y al meter, quitar, mover,
// combinar o dividir cada celda se queda con lo de su sitio, menos el color que haya puesto quien escribe.
func TestElEstiloDeTablaSeReparte(t *testing.T) {
	d := Parse(tablaSuelta)
	celda := func(k int) *Celda { return d.Bloques()[0].Celda.Tabla.Celdas[k] }
	quiero := func(que string, fs ...string) {
		t.Helper()
		if got := aspecto(t, d); !slices.Equal(got, fs) {
			t.Errorf("%s: %q\n quiero %q", que, got, fs)
		}
		if !d.Editable() || Parse(d.HTML()).HTML() != d.HTML() {
			t.Errorf("%s: no se relee igual: %s", que, d.HTML())
		}
	}
	if celda(0).Tabla.PonerEstilo("none") || celda(0).Tabla.PonerEstilo("parte:total") || celda(0).Tabla.PonerEstilo("media-rosa") {
		t.Error("sin estilo no hay nada que quitar ni partes que encender, y uno que no está no se pone")
	}
	if !celda(0).Tabla.PonerEstilo("media-blue") {
		t.Fatal("no se pone")
	}
	quiero("media-blue", "2563EB b", "2563EB b", "EFF6FF", "EFF6FF", "", "")
	h := d.HTML()
	for _, no := range []string{"cabecera-alternada", "226, 232", "112233", "<span style"} {
		if strings.Contains(h, no) {
			t.Errorf("queda %q de antes: %s", no, h)
		}
	}
	if !strings.Contains(h, `data-estilo-tabla="media-blue encabezado filas"`) || !strings.Contains(h, "border-top: 1px solid rgb(37, 99, 235);") {
		t.Errorf("no lo dice: %s", h)
	}

	d.PonerCeldas([]*Celda{celda(5)}, "background-color", "#ffcc00")
	d.Tabla(celda(0), FilaDebajo)
	quiero("fila nueva", "2563EB b", "2563EB b", "EFF6FF", "EFF6FF", "", "", "EFF6FF", "FFCC00")
	d.Tabla(celda(2), BorrarFila)
	quiero("fila borrada", "2563EB b", "2563EB b", "EFF6FF", "EFF6FF", "", "FFCC00")
	d.OrdenarTabla(celda(1), false, OrdenNumero, true, language.Spanish)
	quiero("ordenada", "2563EB b", "2563EB b", "EFF6FF", "FFCC00", "", "")
	d.Tabla(celda(0), ColIzquierda)
	d.Combinar([]*Celda{celda(3), celda(4)})
	quiero("combinada", "2563EB b", "2563EB b", "2563EB b", "EFF6FF", "FFCC00", "", "", "")
	d.Dividir(celda(3))
	quiero("dividida", "2563EB b", "2563EB b", "2563EB b", "EFF6FF", "EFF6FF", "FFCC00", "", "", "")

	tb := celda(0).Tabla
	if !tb.CabeceraAlternada() || !tb.Bordes() {
		t.Error("el panel «Ajustes» no reconoce el estilo")
	}
	tb.PonerCabeceraAlternada(false)
	quiero("sin cabecera", "", "", "", "", "", "FFCC00", "", "", "")
	tb.PonerBordes(false)
	if tb.Bordes() || strings.Contains(d.HTML(), "solid") {
		t.Errorf("quedan bordes: %s", d.HTML())
	}
	tb.PonerBordes(true)
	if !tb.Bordes() || strings.Count(d.HTML(), "border-left: 1px solid rgb(147, 197, 253)") != 9 {
		t.Errorf("no vuelven los del estilo: %s", d.HTML())
	}
	tb.PonerEstilo("none")
	if h := d.HTML(); strings.Contains(h, "style") || strings.Contains(h, tablas.Atributo) {
		t.Errorf("quitarlo deja rastro: %s", h)
	}
}

// TestLosBordesDeUnaCelda: el lado que no dice nada lleva el de serie, y el que dice «none», ninguno.
func TestLosBordesDeUnaCelda(t *testing.T) {
	d := Parse(`<table><tbody><tr><td>a</td><td style="border-top: 2px solid #ff0000; border-left: none;">b</td><td style="border: none;">c</td></tr></tbody></table>`)
	serie := Borde{Grosor: 1, Color: Tinta}
	cs := d.Bloques()[0].Celda.Tabla.Celdas
	if b, dice := cs[0].SusBordes(serie); dice || b != [4]Borde{serie, serie, serie, serie} {
		t.Errorf("sin decir nada: %v %v", b, dice)
	}
	if b, dice := cs[1].SusBordes(serie); !dice || b[0].Grosor != 2 || b[0].Color.R != 255 || b[1] != serie || b[2] != serie || b[3].Grosor != 0 {
		t.Errorf("solo algunos: %v %v", b, dice)
	}
	if b, dice := cs[2].SusBordes(serie); !dice || b[0].Grosor+b[1].Grosor+b[2].Grosor+b[3].Grosor != 0 {
		t.Errorf("ninguno: %v %v", b, dice)
	}
}
