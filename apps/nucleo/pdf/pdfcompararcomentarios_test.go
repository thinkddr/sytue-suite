// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// cambiosComentados pide los cambios como comentarios, se los pone a b y devuelve los que se leen.
func cambiosComentados(t *testing.T, a, b *PDFDoc, rotulos string) []AnotacionLeida {
	t.Helper()
	crudo, err := ApplyCompareOperation(t.Context(), a, b, map[string]string{"modo": "lado", "salida": "comentarios", "rotulos": rotulos})
	if err != nil {
		t.Fatal(err)
	}
	var sale struct {
		Anotaciones []Anotacion `json:"anotaciones"`
	}
	if err := json.Unmarshal(crudo, &sale); err != nil {
		t.Fatal(err)
	}
	if len(sale.Anotaciones) == 0 {
		return nil
	}
	datos, err := AnadirAnotacionesPDF(b, sale.Anotaciones)
	return releido(t, datos, err).AnotacionesDelDocumento()
}

func TestLosCambiosComoComentarios(t *testing.T) {
	t.Parallel()
	const verde = "0 0.6 0 rg 300 300 60 40 re f\n"
	renglon := func(rs ...string) string { return lineas("F1", 10, 50, 600, 12, rs...) }
	largo := strings.Join(palabrasSueltas("largo", 8), " ")
	base := variasHojas(t, renglon("La renta mensual asciende a cien euros", "El plazo es de tres meses naturales", largo, "Se firma por duplicado en Soria"))
	otro := variasHojas(t, renglon("La renta mensual asciende a mil euros", "El plazo es de meses naturales", "Se firma por duplicado en Soria capital", largo)+verde)
	puestos := cambiosComentados(t, base, otro, `{"cambiado":"Cambiado","quitado":"Quitado","anadido":"Añadido","movido":"Movido","dibujo":"Dibujos"}`)
	dice := make([]string, 0, len(puestos))
	for _, x := range puestos {
		dice = append(dice, fmt.Sprintf("%d %s %s", x.Pagina, x.Tipo, x.Texto))
	}
	if s := strings.Join(dice, "\n"); s != "0 Highlight Cambiado: «cien» → «mil»\n0 Caret Quitado: «tres»\n0 Highlight Movido\n0 Highlight Añadido" {
		t.Error(s)
	}
	if x := cambiosComentados(t, base, base, ""); len(x) != 0 {
		t.Errorf("sin cambios: %+v", x)
	}

	// Un dibujo es un comentario con un recuadro por zona. Sin rótulos, en inglés.
	x := cambiosComentados(t, variasHojas(t, renglon(largo)), variasHojas(t, renglon(largo)+verde+"500 100 20 20 re f\n"), "")
	if len(x) != 1 || x[0].Tipo != "Ink" || x[0].Texto != "Drawings and format · Changed" {
		t.Fatalf("el dibujo: %+v", x)
	}
	if r := x[0].Rect; r[0] > 300 || r[1] > 100 || r[2] < 520 || r[3] < 340 || r[0] < 290 || r[3] > 350 {
		t.Errorf("está en %v", r)
	}
}

// Lo que se quita sin dejar sitio en el otro: donde estaba, si la hoja mide lo mismo, o una nota.
func TestLoQueFaltaComoComentario(t *testing.T) {
	t.Parallel()
	texto := lineas("F1", 10, 50, 600, 12, strings.Join(palabrasSueltas("dice", 12), " "))
	sin := variasHojas(t, texto, texto)
	con, err := AnadirAnotacionesPDF(sin, []Anotacion{{Pagina: 1, Tipo: AnotRectangulo, Rect: [4]float64{100, 200, 180, 260}, Texto: "ojo"}})
	base := releido(t, con, err)
	x := cambiosComentados(t, base, sin, `{"comentario":"Comentario","quitado":"Quitado"}`)
	if len(x) != 1 || x[0].Pagina != 1 || x[0].Tipo != "Ink" || x[0].Texto != "Comentario · Quitado: «ojo»" || x[0].Rect[0] < 95 || x[0].Rect[2] > 185 {
		t.Errorf("%+v", x)
	}
	for nombre, cambia := range map[string]func() ([]byte, error){
		"de otro tamaño": func() ([]byte, error) {
			return CambiarTamanoPDF(sin, TamanoDePagina{Papel: [2]float64{400, 600}, Contenido: ContenidoAjustado})
		},
		"girada": func() ([]byte, error) { return RotarPaginasPDF(sin, map[int]int{0: 90, 1: 90}) },
	} {
		datos, err := cambia()
		b := releido(t, datos, err)
		x := cambiosComentados(t, base, b, "")
		if len(x) != 1 || x[0].Pagina != 1 || x[0].Tipo != "Text" {
			t.Errorf("%s: %+v", nombre, x)
			continue
		}
		// En la esquina de arriba a la izquierda, como se ve.
		if v := rectEn(matrizBase(b.paginas[1]), x[0].Rect); v[0] < 5 || v[1] < 5 || v[2] > 35 || v[3] > 35 {
			t.Errorf("%s: la nota se ve en %v", nombre, v)
		}
	}
	// La página que ya no está lo dice en la de antes.
	datos, err := BorrarPaginasPDF(base, []int{1})
	if x := cambiosComentados(t, base, releido(t, datos, err), ""); len(x) == 0 || x[len(x)-1].Pagina != 0 || x[len(x)-1].Tipo != "Text" {
		t.Errorf("sin la segunda: %+v", x)
	}
}

func TestLosCambiosComoComentariosQueNoSePueden(t *testing.T) {
	t.Parallel()
	d := variasHojas(t, "")
	if _, err := ApplyCompareOperation(t.Context(), d, d, map[string]string{"modo": "lado", "salida": "comentarios", "rotulos": "{"}); err == nil {
		t.Error("con los rótulos rotos")
	}
	xfa := conPlantillaXFA(t, plantillaDeXFA(dibujoXFA("Solicitud de alta", "0.5in")), datosDeXFA(""))
	if _, err := ApplyCompareOperation(t.Context(), d, xfa, map[string]string{"modo": "lado", "salida": "comentarios"}); !errors.Is(err, ErrXFADinamico) {
		t.Errorf("en un formulario dinámico: %v", err)
	}
}
