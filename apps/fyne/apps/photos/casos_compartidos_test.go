// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/base64"
	"math"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
)

// Los casos que comparte con la web: si una de las dos superficies calcula otra cosa, uno
// de estos ficheros se pone en rojo en ella.

func TestCasosPersonales(t *testing.T) {
	var casos struct {
		Coincide []struct {
			Texto  string
			Campos []string
			OK     bool
		}
		Busquedas []struct {
			Antes   []string
			Texto   string
			Despues []string
		}
		Descartes []struct {
			IDs   []string
			Clave string
		}
		Fijados []struct{ Ordenados, Fijados, Orden []string }
		Filtros []struct {
			Guardado string
			Leido    []filtroGuardado
		}
	}
	casosDe(t, "personal.json", &casos)
	for _, c := range casos.Coincide {
		if ok := coincide(c.Texto, c.Campos...); ok != c.OK {
			t.Errorf("coincide(%q, %q) = %v", c.Texto, c.Campos, ok)
		}
	}
	for _, c := range casos.Busquedas {
		if d := anotarBusqueda(c.Antes, c.Texto); !slices.Equal(d, c.Despues) {
			t.Errorf("anotarBusqueda(%q, %q) = %q, quiero %q", c.Antes, c.Texto, d, c.Despues)
		}
	}
	for _, c := range casos.Descartes {
		if k := claveDeGrupo(c.IDs); k != c.Clave {
			t.Errorf("claveDeGrupo(%q) = %q, quiero %q", c.IDs, k, c.Clave)
		}
	}
	for _, c := range casos.Fijados {
		if o := conFijados(c.Ordenados, c.Fijados, func(s string) string { return s }); !slices.Equal(o, c.Orden) {
			t.Errorf("conFijados(%q, %q) = %q, quiero %q", c.Ordenados, c.Fijados, o, c.Orden)
		}
	}
	for _, c := range casos.Filtros {
		if f := leerFiltros(c.Guardado); !slices.Equal(f, c.Leido) {
			t.Errorf("leerFiltros(%s) = %+v, quiero %+v", c.Guardado, f, c.Leido)
		}
	}
	if len(casos.Coincide) == 0 || len(casos.Filtros) == 0 {
		t.Fatal("el fichero de casos está vacío")
	}
}

func TestCasosDelAlbum(t *testing.T) {
	var casos struct {
		Fotos  []api.Photo
		Orden  map[ordenFotos][]string
		Buscar []struct {
			Texto string
			IDs   []string
		}
	}
	casosDe(t, "album.json", &casos)
	if len(casos.Orden) != len(ordenesFotos) {
		t.Fatalf("hay %d órdenes y %d casos", len(ordenesFotos), len(casos.Orden))
	}
	for orden, quiero := range casos.Orden {
		if ids := idsDe(ordenarFotos(casos.Fotos, orden, "es")); !slices.Equal(ids, quiero) {
			t.Errorf("%s: %q, quiero %q", orden, ids, quiero)
		}
	}
	for _, c := range casos.Buscar {
		if ids := idsDe(buscarEnAlbum(casos.Fotos, c.Texto)); !slices.Equal(ids, c.IDs) {
			t.Errorf("buscar %q: %q, quiero %q", c.Texto, ids, c.IDs)
		}
	}
}

func TestCasosDeLaMejorRepetida(t *testing.T) {
	var casos []struct {
		Nombre string
		Fotos  []api.Photo
		Mejor  string
	}
	casosDe(t, "mejor-repetida.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		if m := mejorDeGrupo(c.Fotos); m != c.Mejor {
			t.Errorf("%s: %q, quiero %q", c.Nombre, m, c.Mejor)
		}
	}
}

func TestCasosDelHistograma(t *testing.T) {
	var casos []struct {
		Nombre         string
		Pixeles        [][3]uint8
		Barras         map[int]int
		Sombras, Luces int
	}
	casosDe(t, "histograma.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		var pix []uint8
		for _, p := range c.Pixeles {
			pix = append(pix, p[0], p[1], p[2], 255)
		}
		h := histograma(pix)
		if h.Barras != barrasDe(c.Barras) || h.Sombras != c.Sombras || h.Luces != c.Luces {
			t.Errorf("%s: %+v", c.Nombre, h)
		}
	}
}

func barrasDe(m map[int]int) (b [barrasHistograma]int) {
	for i, n := range m {
		b[i] = n
	}
	return b
}

func TestCasosDelAjusteAutomatico(t *testing.T) {
	var casos []struct {
		Nombre     string
		Histograma map[int]int
		Resultado  *struct{ Exposicion, Contraste float64 }
	}
	casosDe(t, "ajuste-automatico.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		e, k, hay := ajusteAutomatico(barrasDe(c.Histograma))
		if hay != (c.Resultado != nil) || hay && (e != c.Resultado.Exposicion || k != c.Resultado.Contraste) {
			t.Errorf("%s: %v %v %v, quiero %+v", c.Nombre, e, k, hay, c.Resultado)
		}
	}
}

func TestCasosDelMarco(t *testing.T) {
	var casos []struct {
		Nombre     string
		Marco      Marco
		Gesto      string
		DX, DY     float64
		Proporcion float64
		Lienzo     struct{ Ancho, Alto float64 }
		Resultado  Marco
	}
	casosDe(t, "marco-recorte.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		m := moverMarco(c.Marco, c.Gesto, c.DX, c.DY, c.Proporcion, c.Lienzo.Ancho, c.Lienzo.Alto)
		for i, par := range [][2]float64{{m.X, c.Resultado.X}, {m.Y, c.Resultado.Y}, {m.W, c.Resultado.W}, {m.H, c.Resultado.H}} {
			if math.Abs(par[0]-par[1]) > 1e-9 {
				t.Errorf("%s: %+v, quiero %+v (campo %d)", c.Nombre, m, c.Resultado, i)
				break
			}
		}
	}
}

func TestCasosDeLaToma(t *testing.T) {
	var casos []struct {
		Nombre, Cabecera string
		Toma             *exif.Toma
		ES, EN           string
	}
	casosDe(t, "toma.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		datos, err := base64.StdEncoding.DecodeString(c.Cabecera)
		if err != nil {
			t.Fatal(err)
		}
		toma, hay := exif.LeerToma(datos)
		if hay != (c.Toma != nil) || hay && !reflect.DeepEqual(toma, *c.Toma) {
			t.Errorf("%s: %+v %v, quiero %+v", c.Nombre, toma, hay, c.Toma)
		}
		for l, quiero := range map[i18n.Locale]string{"es": c.ES, "en": c.EN} {
			if s := textoDeToma(toma, l); s != quiero {
				t.Errorf("%s en %s: %q, quiero %q", c.Nombre, l, s, quiero)
			}
		}
	}
}
