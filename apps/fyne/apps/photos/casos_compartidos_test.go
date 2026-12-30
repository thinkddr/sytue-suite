// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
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
		// Leido es lo que no es lo de siempre.
		Ayudas []struct {
			Guardado string
			Leido    struct {
				Ver     map[string]bool
				Unidad  string
				Iman    map[string]any
				Propios []struct {
					Nombre string
					Iman   map[string]any
				}
				Navegador   bool
				Informacion bool
				Modelo      int
				Momentos    bool
			}
		}
		// El navegador y la información.
		Tarjetas []struct {
			Puestas, Ven, AlNavegador, AlInformar [2]bool
			Mesa                                  float32
		}
		Rejillas []struct {
			De          string
			Antes, Sale model.Ayudas
			Hecha       int
			Cada        float64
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
	for _, c := range casos.Tarjetas {
		y, dos := tarjetasDeAbajo{c.Puestas[0], c.Puestas[1]}, func(y tarjetasDeAbajo) [2]bool { return [2]bool{y.Navegador, y.Informacion} }
		if a, b, d := dos(y.queCaben(c.Mesa)), dos(y.conNavegador(c.Mesa)), dos(y.conInformacion(c.Mesa)); a != c.Ven || b != c.AlNavegador || d != c.AlInformar {
			t.Errorf("%v en %v: se ven %v; al navegador, %v, y a la información, %v", c.Puestas, c.Mesa, a, b, d)
		}
	}
	for _, c := range casos.Ayudas {
		siempre := catalogo().Ayudas.Iman
		quiero := vistaDeAyudas{Ver: maps.Clone(catalogo().Ayudas.Ver), Unidad: cmp.Or(c.Leido.Unidad, "px"), Iman: conIman(siempre, c.Leido.Iman), Propios: []imanPropio{}, tarjetasDeAbajo: tarjetasDeAbajo{c.Leido.Navegador, c.Leido.Informacion}, Modelo: c.Leido.Modelo, Momentos: c.Leido.Momentos}
		maps.Copy(quiero.Ver, c.Leido.Ver)
		for _, p := range c.Leido.Propios {
			quiero.Propios = append(quiero.Propios, imanPropio{p.Nombre, conIman(siempre, p.Iman)})
		}
		if v := leerAyudas(c.Guardado); !reflect.DeepEqual(v, quiero) {
			t.Errorf("leerAyudas(%s) = %+v, quiero %+v", c.Guardado, v, quiero)
		}
	}
	for _, c := range casos.Rejillas {
		if sale := conRejillaHecha(c.Antes, catalogo().Ayudas.Hechas[c.Hecha], c.Cada); !reflect.DeepEqual(sale, c.Sale) {
			t.Errorf("%s: %+v, quiero %+v", c.De, sale, c.Sale)
		}
	}
	if len(casos.Coincide) == 0 || len(casos.Filtros) == 0 || len(casos.Ayudas) == 0 || len(casos.Rejillas) == 0 {
		t.Fatal("el fichero de casos está vacío")
	}
}

func TestCasosDeLoQueMideAlgo(t *testing.T) {
	var casos []struct {
		Unidad, Largo, Area string
		Q                   map[string]float64
		PX                  float64
		Eje                 *int
	}
	casosDe(t, "medida.json", &casos)
	if len(casos) == 0 {
		t.Fatal("el fichero de casos está vacío")
	}
	for _, c := range casos {
		m := enQueMide{unidad: c.Unidad, q: c.Q, hoja: image.Pt(400, 300), ppp: encuadrar.PPPDeOficio}
		eje := enDiagonal
		if c.Eje != nil {
			eje = *c.Eje
		}
		if s := m.largo("es", c.PX, eje); s != c.Largo {
			t.Errorf("%v píxeles en %s son %q, y no %q", c.PX, c.Unidad, s, c.Largo)
		}
		if s := m.area("es", c.PX); s != c.Area {
			t.Errorf("%v píxeles cuadrados en %s son %q, y no %q", c.PX, c.Unidad, s, c.Area)
		}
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
		foto := image.NewNRGBA(image.Rect(0, 0, len(c.Pixeles), 1))
		for i, p := range c.Pixeles {
			foto.SetNRGBA(i, 0, color.NRGBA{R: p[0], G: p[1], B: p[2], A: 255})
		}
		h := histograma(visores.Contar(foto, nil))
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
		Fuera      bool
		Resultado  Marco
	}
	casosDe(t, "marco-recorte.json", &casos)
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		m := moverMarco(c.Marco, c.Gesto, c.DX, c.DY, c.Proporcion, c.Lienzo.Ancho, c.Lienzo.Alto, hastaDonde(c.Fuera))
		if !casiElMarco(m, c.Resultado) {
			t.Errorf("%s: %+v, quiero %+v", c.Nombre, m, c.Resultado)
		}
	}
}

func hastaDonde(fuera bool) limites {
	if fuera {
		return masAlla
	}
	return soloLaFoto
}

func casiElMarco(a, b Marco) bool {
	return max(math.Abs(a.X-b.X), math.Abs(a.Y-b.Y), math.Abs(a.W-b.W), math.Abs(a.H-b.H)) < 1e-9
}

// TestCasosDeLaMedidaDelMarco: escribir el ancho o el alto de lo recortado, y cuánto se encoge la foto
// para ver un marco que se sale de ella, como en la web.
func TestCasosDeLaMedidaDelMarco(t *testing.T) {
	var casos struct {
		Foto  struct{ Ancho, Alto float64 }
		Lados []struct {
			Nombre         string
			Marco          Marco
			Lado           string
			PX, Proporcion float64
			Fuera          bool
			Resultado      Marco
		}
		Encogidas []struct {
			Nombre    string
			Marco     Marco
			Resultado float64
		}
	}
	casosDe(t, "marco-medida.json", &casos)
	if len(casos.Lados) == 0 || len(casos.Encogidas) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos.Lados {
		como := c.Marco.conAncho
		if c.Lado == "h" {
			como = c.Marco.conAlto
		}
		if m := como(c.PX, c.Proporcion, casos.Foto.Ancho, casos.Foto.Alto, hastaDonde(c.Fuera)); !casiElMarco(m, c.Resultado) {
			t.Errorf("%s: %+v, quiero %+v", c.Nombre, m, c.Resultado)
		}
	}
	for _, c := range casos.Encogidas {
		if v := c.Marco.encogida(); math.Abs(v-c.Resultado) > 1e-9 {
			t.Errorf("%s: %v, quiero %v", c.Nombre, v, c.Resultado)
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

func TestLasConfiguracionesPropiasTienenTope(t *testing.T) {
	var muchas struct {
		Propios []imanPropio `json:"propios"`
	}
	for i := range 20 {
		muchas.Propios = append(muchas.Propios, imanPropio{Nombre: fmt.Sprint("n", i)})
	}
	b, err := json.Marshal(muchas)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(leerAyudas(string(b)).Propios); n != maxImanes {
		t.Errorf("se leen %d; el tope es %d", n, maxImanes)
	}
}
