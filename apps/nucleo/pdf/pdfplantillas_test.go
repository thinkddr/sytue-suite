// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestPlantillasCatalogoYTodasLasOcho(t *testing.T) {
	t.Parallel()
	esperadas := []string{"blanco", "rayado", "cuadricula", "puntos", "factura", "acta", "carta", "informe"}
	if got := PlantillasPDF(); !slices.Equal(got, esperadas) {
		t.Fatalf("PlantillasPDF() = %v, quiero %v", got, esperadas)
	}
	catalogo := CatalogoPlantillasPDF()
	if len(catalogo) != len(esperadas) {
		t.Fatalf("CatalogoPlantillasPDF() tiene %d entradas", len(catalogo))
	}

	for _, id := range esperadas {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			raw, err := CrearDesdePlantillaPDF(OpcionesPlantilla{
				Plantilla: id,
				Paginas:   2,
				Titulo:    "Título de prueba — Cañón",
			})
			if err != nil {
				t.Fatalf("CrearDesdePlantillaPDF(%q): %v", id, err)
			}
			doc := reabrir(t, raw)
			if doc.NumPaginas() != 2 {
				t.Fatalf("páginas = %d, quiero 2", doc.NumPaginas())
			}
			p, err := doc.Pagina(0)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(p.Ancho-anchoPortada) > 0.1 || math.Abs(p.Alto-altoPortada) > 0.1 {
				t.Errorf("tamaño A4 = %.2f×%.2f", p.Ancho, p.Alto)
			}
			txt0, err := doc.TextoPlano(0)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(txt0, "Título de prueba") || !strings.Contains(txt0, "Cañón") {
				t.Errorf("página 1 no contiene el título esperado: %q", txt0)
			}
			txt1, err := doc.TextoPlano(1)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(txt1, "2 / 2") {
				t.Errorf("página 2 no lleva pie de paginación: %q", txt1)
			}
			// Comprobar que el propio renderizador pinta la página sin fallos.
			if _, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 0.5}); err != nil {
				t.Errorf("RenderizarPaginaRGBA(%q): %v", id, err)
			}
			if id != "blanco" {
				objs := doc.ObjetosDeLasPaginas([]int{0})
				if len(objs) == 0 {
					t.Errorf("plantilla %q no dibujó ningún vector", id)
				}
			}
		})
	}
}

func TestPlantillaBlancoSinTituloYGeometrias(t *testing.T) {
	t.Parallel()
	// Blanco sin título ni páginas extra queda completamente limpio.
	raw, err := CrearDesdePlantillaPDF(OpcionesPlantilla{Plantilla: "blanco"})
	if err != nil {
		t.Fatal(err)
	}
	doc := reabrir(t, raw)
	if doc.NumPaginas() != 1 {
		t.Fatalf("páginas = %d", doc.NumPaginas())
	}
	if txt, err := doc.TextoPlano(0); err != nil || strings.TrimSpace(txt) != "" {
		t.Errorf("blanco sin título trae texto %q (%v)", txt, err)
	}

	casos := []struct {
		tamano     string
		horizontal bool
		w, h       float64
	}{
		{"a4", false, 595.28, 841.89},
		{"a4", true, 841.89, 595.28},
		{"carta", false, 612.0, 792.0},
		{"carta", true, 792.0, 612.0},
		{"a5", false, 419.53, 595.28},
		{"a3", true, 1190.55, 841.89},
	}
	for _, c := range casos {
		b, err := CrearDesdePlantillaPDF(OpcionesPlantilla{
			Plantilla:  "cuadricula",
			Tamano:     c.tamano,
			Horizontal: c.horizontal,
		})
		if err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		p, err := reabrir(t, b).Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(p.Ancho-c.w) > 0.1 || math.Abs(p.Alto-c.h) > 0.1 {
			t.Errorf("%+v: tamaño %.2f×%.2f, quiero %.2f×%.2f", c, p.Ancho, p.Alto, c.w, c.h)
		}
	}
}

func TestPlantillaEtiquetasLocalizadasYDesdeCampos(t *testing.T) {
	t.Parallel()
	// Etiquetas en inglés sobre factura vía campos sueltos.
	b, err := PlantillaDesdeCampos(map[string]string{
		"plantilla":  "factura",
		"tamano":     "carta",
		"horizontal": "false",
		"paginas":    "1",
		"titulo":     "Invoice #2026-01",
		"etiquetas":  `{"emisor":"Supplier","cliente":"Bill To","total":"Grand Total"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	doc := reabrir(t, b)
	txt, err := doc.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Invoice #2026-01", "Supplier", "Bill To", "Grand Total"} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en %q", want, txt)
		}
	}

	// JSON completo en el campo `plantilla`.
	b2, err := PlantillaDesdeCampos(map[string]string{
		"plantilla": `{"plantilla":"acta","tamano":"a4","horizontal":true,"paginas":3,"titulo":"Comité semanal","etiquetas":{"acuerdos":"Resolutions"}}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	doc2 := reabrir(t, b2)
	if doc2.NumPaginas() != 3 {
		t.Fatalf("páginas = %d, quiero 3", doc2.NumPaginas())
	}
	p2, _ := doc2.Pagina(0)
	if p2.Ancho <= p2.Alto {
		t.Errorf("no es horizontal: %.2f×%.2f", p2.Ancho, p2.Alto)
	}
	if txt2, _ := doc2.TextoPlano(0); !strings.Contains(txt2, "Comité semanal") || !strings.Contains(txt2, "Resolutions") {
		t.Errorf("texto inesperado en acta: %q", txt2)
	}
}

func TestPlantillaErroresDeEntrada(t *testing.T) {
	t.Parallel()
	casos := []map[string]string{
		{"plantilla": ""},
		{"plantilla": "desconocida"},
		{"plantilla": "blanco", "tamano": "gigante"},
		{"plantilla": "blanco", "paginas": "-1"},
		{"plantilla": "blanco", "paginas": "21"},
		{"plantilla": "blanco", "paginas": "muchas"},
		{"plantilla": "blanco", "horizontal": "talvez"},
		{"plantilla": "blanco", "etiquetas": "no-json"},
		{"plantilla": `{"plantilla":"blanco","desconocido":1}`},
	}
	for _, fields := range casos {
		if _, err := PlantillaDesdeCampos(fields); err == nil {
			t.Errorf("PlantillaDesdeCampos(%v) debería haber fallado", fields)
		}
	}
}
