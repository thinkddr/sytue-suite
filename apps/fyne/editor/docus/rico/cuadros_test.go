// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestCuadrosDeTexto: los mismos casos que la web (docus-cuadro-texto.json).
func TestCuadrosDeTexto(t *testing.T) {
	var v struct {
		Ordenes []struct {
			Que, HTML, Orden, Valor, Queda string
			En                             int
			Hasta                          *int
		}
		Teclas []struct {
			Que, HTML, Tecla, Queda string
			En                      int
		}
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-cuadro-texto.json")), &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Ordenes {
		d := Parse(c.HTML)
		if sin := d.NoEntendido(); len(sin) > 0 {
			t.Errorf("%s: no se podría editar: %v", c.Que, sin)
		}
		bs := d.Bloques()
		m := bs[c.En].Marco
		if m == nil {
			m = &Marco{nodo: elemento("div")} // fuera de uno no hay nada que cambiar
		}
		switch c.Orden {
		case "insertTextBox":
			hasta := c.En
			if c.Hasta != nil {
				hasta = *c.Hasta
			}
			d.InsertarCuadro(bs, c.En, hasta, c.Hasta != nil)
		case "textBoxAlign":
			m.PonerLado(LadoDeCuadro(c.Valor))
		case "textBoxMove":
			d.MoverCuadro(bs[c.En].Marco, c.Valor)
		case "textBoxWidth":
			n, _ := strconv.ParseFloat(c.Valor, 64)
			m.PonerAncho(n)
		case "textBoxFill":
			m.PonerFondo(c.Valor)
		case "textBoxBorder":
			m.PonerBorde(c.Valor)
		case "textBoxRemove":
			d.QuitarCuadro(m)
		default:
			t.Fatalf("orden %q", c.Orden)
		}
		if got := d.HTML(); got != c.Queda {
			t.Errorf("%s: %s\nqueda      %s\nse esperaba %s", c.Orden, c.Que, got, c.Queda)
		}
	}
	for _, c := range v.Teclas {
		d := Parse(c.HTML)
		bs := d.Bloques()
		if c.Tecla == "Backspace" {
			d.Fundir(bs, c.En)
		} else {
			d.Suprimir(bs, c.En)
		}
		if got := d.HTML(); got != c.Queda {
			t.Errorf("%s: %s\nqueda      %s\nse esperaba %s", c.Tecla, c.Que, got, c.Queda)
		}
	}
}

func TestMarcoDeUnCuadro(t *testing.T) {
	bs := Parse(`<p>0</p><div data-marco="" style="float:right;width:240px;margin-left:16px;margin-bottom:8px;border:1px solid #64748b;background-color:#FEF08A;padding:8px 10px;"><p>1</p><p>2</p></div><p>3</p>`).Bloques()
	m := bs[1].Marco
	if m == nil || m != bs[2].Marco || bs[0].Marco != nil || bs[3].Marco != nil {
		t.Fatal("los bloques de un cuadro comparten su marco, y los de fuera no llevan")
	}
	if m.Lado != CuadroDerecha || !m.Flota || m.Ancho != 240 || m.Margen != [4]float32{0, 0, 8, 16} || m.Caja.Hueco(3) != 11 || m.Caja.Hueco(0) != 9 {
		t.Errorf("el marco: %+v", m)
	}
	if m.Borde() != "#64748b" || m.Fondo() != "#fef08a" {
		t.Errorf("los colores: %q y %q", m.Borde(), m.Fondo())
	}
	if bs[1].Abajo != 8 || bs[2].Abajo != 0 {
		t.Errorf("el último del cuadro no lleva margen: %v y %v", bs[1].Abajo, bs[2].Abajo)
	}
	if len(bs[1].Tramos) == 0 || bs[1].Tramos[0].Estilo.Fondo.A != 0 {
		t.Error("el fondo es de la caja, no un resalte de su texto")
	}
}
