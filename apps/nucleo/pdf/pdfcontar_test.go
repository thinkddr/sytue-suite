// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestContarTexto(t *testing.T) {
	for _, c := range []struct {
		texto                                   string
		palabras, caracteres, sinBlanco, lineas int
	}{
		{"Una frase corta.", 3, 16, 14, 1},
		{"", 0, 0, 0, 0},
		{" \n \n", 0, 0, 0, 0},
		{"• uno – dos … 3 % (cuatro)", 4, 26, 19, 1},
		{"l'été e-mail 1.234,56 y/o", 4, 25, 22, 1},
		// La cortada es una; la compuesta conserva su guion, y también es una.
		{"la configu-\nración del\nMadrid-\nBarcelona", 4, 37, 34, 4},
		{"suave\u00ad\nmente", 1, 10, 10, 2},
		{"第1章 PDF文件的ページ", 10, 13, 12, 1},
		{"한국어 단어", 2, 6, 5, 1},
		{"cero\u200bancho", 2, 9, 9, 1},
		{"\ufffd\ufffd\ufffd leer", 2, 8, 7, 1},
	} {
		if r := ContarTexto(c.texto); r != (Recuento{Palabras: c.palabras, Caracteres: c.caracteres, SinEspacios: c.sinBlanco, Lineas: c.lineas}) {
			t.Errorf("%q: %+v", c.texto, r)
		}
	}
}

func TestContarPalabras(t *testing.T) {
	paginas := make([]string, 0, 5)
	for i := range 5 {
		paginas = append(paginas, lineas("F1", 10, 50, 760, 12, "Informe anual")+
			lineas("F1", 10, 50, 600, 12, "Lo que dice la pagina y solo ella, cor-", "tado al final del renglon.")+
			lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d", 9+i)))
	}
	d := variasHojas(t, paginas...)
	una := Recuento{Paginas: 1, Palabras: 13, Caracteres: 64, SinEspacios: 52, Lineas: 2, Repetidas: 4}
	if r := d.ContarPalabras([]int{2, 2}); r != una {
		t.Errorf("de una página: %+v", r)
	}
	todas := Recuento{Paginas: 5, Palabras: 65, Caracteres: 320, SinEspacios: 260, Lineas: 10, Repetidas: 20}
	if r := d.ContarPalabras(d.todas()); r != todas {
		t.Errorf("de todas: %+v", r)
	}
	antes := plazoDeRecuento
	plazoDeRecuento = time.Nanosecond
	defer func() { plazoDeRecuento = antes }()
	if r := d.ContarPalabras(d.todas()); r.SinLeer != 4 || r.Palabras != 17 {
		t.Errorf("sin tiempo: %+v", r)
	}
}

// Las celdas de una fila están en la misma línea, y en un índice, el título y su página.
func TestContarLasLineas(t *testing.T) {
	for _, c := range []struct {
		nombre, contenido string
		palabras, lineas  int
	}{
		{"tabla", rejillaDe([]float64{50, 150, 250}, []float64{720, 700, 680, 660}) + lineas("F1", 10, 55, 705, 20, "Mes", "Enero", "Febrero") + lineas("F1", 10, 155, 705, 20, "Euros", "100", "200"), 6, 3},
		{"indice", lineas("F1", 10, 50, 700, 14, "Uno ........ 3", "Dos ........ 5", "Tres ........ 9"), 6, 3},
	} {
		d := hojaDeTexto(t, c.contenido, "", "")
		if r := d.ContarPalabras([]int{0}); r.Palabras != c.palabras || r.Lineas != c.lineas {
			t.Errorf("%s: %+v", c.nombre, r)
		}
	}
}

// Lo escrito dentro de un gráfico no se lee por su cuenta, pero son palabras de la página.
func TestContarLoDeUnGrafico(t *testing.T) {
	d := hojaDeTexto(t, graficoRefluido()+lineas("F1", 10, 50, 300, 12, "Uno dos"), "", "")
	if r := d.ContarPalabras([]int{0}); r.Palabras != 14 || r.Lineas != 8 {
		t.Errorf("queda %+v", r)
	}
}

// Hay fuentes que dicen que su espacio es un tabulador.
func TestElTabuladorDeUnaFuenteSepara(t *testing.T) {
	d := hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (AABAA) Tj ET", "", "", conUnicode(9, "Helvetica", "", "<41> <0061>", "<42> <0009>")...)
	if r := d.ContarPalabras([]int{0}); r.Palabras != 2 || r.SinEspacios != 4 {
		t.Errorf("queda %+v", r)
	}
}

// La cabecera que su autor marcó como adorno se cuenta aparte, aunque vaya letra a letra.
func TestContarLosAdornosAparte(t *testing.T) {
	d := hojaDeTexto(t, "/Artifact BMC BT /F1 10 Tf 50 760 Td (Info) Tj (rme) Tj ( anual) Tj ET EMC "+lineas("F1", 10, 50, 700, 12, "Uno dos tres"), "", "")
	if r := d.ContarPalabras([]int{0}); r.Palabras != 3 || r.Repetidas != 2 {
		t.Errorf("queda %+v", r)
	}
}

func TestLaOperacionDeContar(t *testing.T) {
	d := variasHojas(t, lineas("F1", 10, 50, 700, 12, "Hola a todos"), lineas("F1", 10, 50, 700, 12, "Adios"))
	contar := func(campos map[string]string) map[string]Recuento {
		t.Helper()
		campos["op"] = "contar"
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: campos})
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]Recuento
		if err := json.Unmarshal(r.Data, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	r := contar(map[string]string{})
	if _, hay := r["seleccion"]; hay || r["paginas"].Palabras != 4 || r["paginas"].Paginas != 2 {
		t.Errorf("todo: %+v", r)
	}
	r = contar(map[string]string{"paginas": "2", "texto": "a todos"})
	if r["paginas"].Palabras != 1 || r["seleccion"].Palabras != 2 {
		t.Errorf("la segunda y lo seleccionado: %+v", r)
	}
	if _, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "contar", "paginas": "3"}}); err == nil {
		t.Error("cuenta una página que no existe")
	}
}
