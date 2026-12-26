// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"strings"
	"testing"
)

func capaPuesta(t *testing.T, op string, campos map[string]string) *PDFDoc {
	t.Helper()
	out, err := ApplyLayerOperation(op, libroDePrueba(t, "uno", "es"), campos, nil)
	if err != nil {
		t.Fatalf("%s %v: %v", op, campos, err)
	}
	return reabrir(t, out)
}

func TestLasCapasLeenSusOpciones(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		op     string
		campos map[string]string
		dicen  [4]string
	}{
		{"numerar", nil, [4]string{"1 / 4", "2 / 4", "3 / 4", "4 / 4"}},
		{"numerar", map[string]string{"texto": "Pág."}, [4]string{"Pág. 1", "Pág. 2", "Pág. 3", "Pág. 4"}},
		// Desde la 2 y empezando en el 1: la portada no se cuenta.
		{"numerar", map[string]string{"paginas": "2-4", "desde": "1"}, [4]string{"", "1 / 3", "2 / 3", "3 / 3"}},
		// Un tomo que sigue al anterior: el total es el número de la última, no cuántas hay.
		{"numerar", map[string]string{"desde": "5"}, [4]string{"5 / 8", "6 / 8", "7 / 8", "8 / 8"}},
		// Sin decir por cuál, cada una lleva el suyo.
		{"numerar", map[string]string{"paginas": "2,4"}, [4]string{"", "2 / 4", "", "4 / 4"}},
		{"bates", map[string]string{"texto": "AB-", "paginas": "1,3", "digitos": "4", "desde": "9"}, [4]string{"AB-0009", "", "AB-0010", ""}},
		{"encabezado", map[string]string{"texto": "Borrador", "paginas": "4"}, [4]string{"", "", "", "Borrador"}},
	} {
		d := capaPuesta(t, c.op, c.campos)
		for i, quiere := range c.dicen {
			txt, err := d.TextoPlano(i)
			if err != nil {
				t.Fatal(err)
			}
			_, puesto, _ := strings.Cut(txt, "pagina "+string(rune('1'+i)))
			if strings.TrimSpace(puesto) != quiere {
				t.Errorf("%s %v, página %d: %q; quería %q", c.op, c.campos, i+1, strings.TrimSpace(puesto), quiere)
			}
		}
	}
}

// La posición, el cuerpo y la opacidad llegan a lo que se dibuja.
func TestLaPosicionYElCuerpoDeLaCapa(t *testing.T) {
	t.Parallel()
	doc := libroDePrueba(t, "uno", "es")
	for _, c := range []struct {
		op, posicion string
		quiere       PosicionCapa
	}{
		{"numerar", "superior-derecha", CapaSuperiorDer},
		{"bates", "inferior-izquierda", CapaInferiorIzq},
		{"encabezado", "superior-izquierda", CapaSuperiorIzq},
		// Un encabezado no se va al pie, ni una marca de agua a una esquina.
		{"encabezado", "inferior-izquierda", CapaSuperiorCen},
		{"pie", "superior-derecha", CapaInferiorCen},
		{"marca-agua", "superior-derecha", CapaDiagonal},
	} {
		capa, err := layerFromFields(c.op, "x", doc, map[string]string{"posicion": c.posicion, "tamano": "20", "opacidad": "40"})
		if err != nil {
			t.Fatal(err)
		}
		if capa.Posicion != c.quiere || capa.Tamano != 20 || capa.Opacidad != 0.4 {
			t.Errorf("%s en %s: %+v", c.op, c.posicion, capa)
		}
	}
	// Sin tocar nada, la marca de agua es la de siempre.
	if capa, _ := layerFromFields("marca-agua", "x", doc, nil); capa.Opacidad != capaMarcaDeAgua.Opacidad || capa.Tamano != 0 {
		t.Errorf("marca de agua sin opciones: %+v", capa)
	}
	for _, malo := range []map[string]string{
		{"tamano": "1000000"}, {"tamano": "NaN"}, {"opacidad": "0"}, {"opacidad": "101"}, {"paginas": "7"}, {"digitos": "99"},
	} {
		malo["texto"] = "x"
		_, err := ApplyLayerOperation("numerar", doc, malo, nil)
		if _, ok := errors.AsType[*InputError](err); !ok {
			t.Errorf("%v: %v; quería un error de entrada", malo, err)
		}
	}
}
