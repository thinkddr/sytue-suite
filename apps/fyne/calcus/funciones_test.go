// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// Las funciones de Calcus que comparten reglas con la web, contra los VECTORES COMPARTIDOS
// (`calcus-funciones.json`, que la web recorre en `test/calcus-funciones.test.ts`).
const vectoresFuncionesWeb = "../../frontend/packages/office/test/vectores/calcus-funciones.json"

// hojaVector es una hoja de los vectores.
type hojaVector struct {
	Cells   map[string]string          `json:"cells"`
	Styles  map[string]json.RawMessage `json:"styles"`
	Formats map[string]json.RawMessage `json:"formats"`
	Merges  []string                   `json:"merges,omitempty"`
}

// casoHoja es un cambio entero de la hoja: cómo estaba y cómo queda.
type casoHoja struct {
	Nota         string          `json:"nota"`
	Hoja         hojaVector      `json:"hoja"`
	Origen       string          `json:"origen"`
	Elegido      string          `json:"elegido"`
	Ancla        string          `json:"ancla"`
	Rango        string          `json:"rango"`
	Orden        json.RawMessage `json:"orden"`
	Destinos     []int           `json:"destinos"`
	FilasOcultas []int           `json:"filasOcultas"` //nolint:tagliatelle // el nombre lo fijan los vectores
	Sale         json.RawMessage `json:"sale"`
	Error        string          `json:"error"`
	Rect         string          `json:"rect"`
	Saltadas     int             `json:"saltadas"`
}

//nolint:tagliatelle // los nombres los fijan los vectores
type vectoresFunciones struct {
	Series []struct {
		Inicio float64         `json:"inicio"`
		Orden  json.RawMessage `json:"orden"`
		N      int             `json:"n"`
		Sale   []float64       `json:"sale"`
	} `json:"series"`
	Textos []struct {
		Inicio string   `json:"inicio"`
		Paso   int      `json:"paso"`
		N      int      `json:"n"`
		Sale   []string `json:"sale"`
	} `json:"textos"`
	Listas    [][]string `json:"listas"`
	Sugeridas []struct {
		A     any             `json:"a"`
		B     any             `json:"b"`
		Fecha bool            `json:"fecha"`
		Sale  json.RawMessage `json:"sale"`
	} `json:"sugeridas"`
	Ordenes []struct {
		Nota  string              `json:"nota"`
		Filas [][]json.RawMessage `json:"filas"`
		// Estilos de las primeras celdas de cada fila.
		Estilos [][]struct {
			Fill  string `json:"fill"`
			Color string `json:"color"`
			Icon  string `json:"icon"`
		} `json:"estilos"`
		Claves json.RawMessage `json:"claves"`
		Sale   []int           `json:"sale"`
	} `json:"ordenes"`
	Cabeceras []struct {
		Filas [][]json.RawMessage `json:"filas"`
		Sale  bool                `json:"sale"`
	} `json:"cabeceras"`
	Colas []struct {
		Rango  string `json:"rango"`
		Ultima string `json:"ultima"`
		Sale   string `json:"sale"`
	} `json:"colas"`
	Especiales []struct {
		Clase  string   `json:"clase"`
		Saltar []string `json:"saltar"`
		Sale   []string `json:"sale"`
	} `json:"especiales"`
	EspecialesMas struct {
		Cells            map[string]string
		Rango, Activa    string
		Zonas, NoValidas []string
		Casos            []struct {
			Clase string
			Sale  []string
		}
	} `json:"especialesMas"`
	Ultimas []struct {
		Nota         string     `json:"nota"`
		Hoja         hojaVector `json:"hoja"`
		FilasOcultas []int      `json:"filasOcultas"`
		ColsOcultas  []int      `json:"colsOcultas"`
		Sale         string     `json:"sale"`
	} `json:"ultimas"`
	EspecialesHoja struct {
		Cells   map[string]string `json:"cells"`
		Rango   string            `json:"rango"`
		Errores []string          `json:"errores"`
	} `json:"especialesHoja"`
	Vecinas []struct {
		Celdas []string `json:"celdas"`
		Desde  string   `json:"desde"`
		Dir    int      `json:"dir"`
		Sale   int      `json:"sale"`
	} `json:"vecinas"`
	Operar []struct {
		Hay     operandoPegado `json:"hay"`
		Copiado operandoPegado `json:"copiado"`
		Op      string         `json:"op"`
		Sale    *string        `json:"sale"`
	} `json:"operar"`
	Transpuestas []struct {
		Formula string `json:"formula"`
		De      string `json:"de"`
		A       string `json:"a"`
		Sale    string `json:"sale"`
	} `json:"transpuestas"`
	Estadisticas []struct {
		Valores []json.RawMessage `json:"valores"`
		Sale    json.RawMessage   `json:"sale"`
	} `json:"estadisticas"`
	Graficos []struct {
		Nota   string            `json:"nota"`
		Cells  map[string]string `json:"cells"`
		Spec   graficoCrudo      `json:"spec"`
		Trazos json.RawMessage   `json:"trazos"`
	} `json:"graficos"`
	Bordes []struct {
		Orden  json.RawMessage `json:"orden"`
		Previo map[string]any  `json:"previo"`
		C      int             `json:"c"`
		R      int             `json:"r"`
		Sale   json.RawMessage `json:"sale"`
	} `json:"bordes"`
	Estilos []struct {
		Previo estiloCrudo     `json:"previo"`
		Estilo string          `json:"estilo"`
		Sale   json.RawMessage `json:"sale"`
	} `json:"estilos"`
	Girados []struct {
		Ancho  float64 `json:"ancho"`
		Alto   float64 `json:"alto"`
		Grados int     `json:"grados"`
		Sale   float64 `json:"sale"`
	} `json:"girados"`
	Rastreo struct {
		Hojas []struct {
			Name  string            `json:"name"`
			Cells map[string]string `json:"cells"`
		} `json:"hojas"`
		Nombres []Nombre `json:"nombres"`
		Casos   []struct {
			Tipo    string   `json:"tipo"`
			De      string   `json:"de"`
			Ocultas []string `json:"ocultas"`
			Aqui    []string `json:"aqui"`
			Fuera   int      `json:"fuera"`
		} `json:"casos"`
	} `json:"rastreo"`
	Pintar   []casoHoja `json:"pintar"`
	Pegar    []casoHoja `json:"pegar"`
	Rellenar []casoHoja `json:"rellenar"`
	Mover    []casoHoja `json:"mover"`
	Cortes   []struct {
		Nota  string                     `json:"nota"`
		Libro map[string]json.RawMessage `json:"libro"`
		De    int                        `json:"de"`
		Rango string                     `json:"rango"`
		A     int                        `json:"a"`
		Ancla string                     `json:"ancla"`
		Sale  map[string]json.RawMessage `json:"sale"`
	} `json:"cortes"`
	OrigenesGrafico []struct {
		Texto  string            `json:"texto"`
		Hojas  []string          `json:"hojas"`
		Activa string            `json:"activa"`
		Sale   map[string]string `json:"sale"`
	} `json:"origenesGrafico"` //nolint:tagliatelle // el nombre lo fija la web
	Bloques []struct {
		Nota         string          `json:"nota"`
		Hoja         hojaVector      `json:"hoja"`
		FilasOcultas []int           `json:"filasOcultas"`
		Copiado      string          `json:"copiado"`
		Elegido      string          `json:"elegido"`
		Todo         bool            `json:"todo"`
		Rango        string          `json:"rango"`
		Sale         json.RawMessage `json:"sale"`
	} `json:"bloques"`
	Arrastres []struct {
		Nota         string            `json:"nota"`
		Hoja         hojaVector        `json:"hoja"`
		FilasOcultas []int             `json:"filasOcultas"`
		Origen       string            `json:"origen"`
		Destino      string            `json:"destino"`
		Serie        bool              `json:"serie"`
		Sale         map[string]string `json:"sale"`
	} `json:"arrastres"`
	Ordenadas []struct {
		Nota    string             `json:"nota"`
		Hojas   []json.RawMessage  `json:"hojas"`
		Desde   string             `json:"desde"`
		Hasta   string             `json:"hasta"`
		Cmd     string             `json:"cmd"`
		Valor   string             `json:"valor"`
		Sale    map[string]string  `json:"sale"`
		Valores map[string]float64 `json:"valores"`
	} `json:"ordenadas"`
	Formas struct {
		NativaAnterior []string `json:"nativaAnterior"`
		Casos          []struct {
			Nota string          `json:"nota"`
			Hoja json.RawMessage `json:"hoja"`
			Sale int             `json:"sale"`
		} `json:"casos"`
		Quitar []struct {
			Nota  string          `json:"nota"`
			Hoja  json.RawMessage `json:"hoja"`
			Celda string          `json:"celda"`
			Cmd   string          `json:"cmd"`
			Valor string          `json:"valor"`
		} `json:"quitar"`
	} `json:"formas"`
	Casillas []struct {
		Nota         string            `json:"nota"`
		Validaciones []validacionCruda `json:"validaciones"`
		Rango        string            `json:"rango"`
		Tenia        bool              `json:"tenia"`
		Sale         json.RawMessage   `json:"sale"`
	} `json:"casillas"`
	Alternar []struct {
		Cells  map[string]string `json:"cells"`
		Celdas []string          `json:"celdas"`
		Sale   map[string]string `json:"sale"`
	} `json:"alternar"`
	Hojas []struct {
		N       int    `json:"n"`
		Ocultas []int  `json:"ocultas"`
		Activa  int    `json:"activa"`
		Op      string `json:"op"`
		I       int    `json:"i"`
		Sale    struct {
			Ocultas []int `json:"ocultas"`
			Activa  int   `json:"activa"`
		} `json:"sale"`
	} `json:"hojas"`
}

func leerFunciones(t *testing.T) vectoresFunciones {
	t.Helper()
	crudo, err := os.ReadFile(vectoresFuncionesWeb)
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresFunciones
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// igualJSON exige que lo calculado, escrito como JSON, sea lo que dicen los vectores.
func igualJSON(t *testing.T, que string, sale any, quiere json.RawMessage) {
	t.Helper()
	if a, b := comoJSON(t, sale), crudoJSON(quiere); !reflect.DeepEqual(a, b) {
		t.Errorf("%s:\n  sale   %v\n  quiere %v", que, a, b)
	}
}

func una(t *testing.T, ref string) Celda {
	t.Helper()
	rc := rangoDe(t, ref)
	return Celda{C: rc.C1, F: rc.R1}
}

func varias(t *testing.T, refs []string) []Celda {
	t.Helper()
	return mapear(refs, func(s string) Celda { return una(t, s) })
}

func refsDeRangos(rs []formula.Rect) []string {
	return append([]string{}, mapear(rs, comoRef)...)
}

func deFilas(filas [][]json.RawMessage) func(c, f int) formula.Value {
	return func(c, f int) formula.Value { return valorDe(filas[f][c]) }
}

func estaEn(xs []int) func(int) bool { return func(i int) bool { return slices.Contains(xs, i) } }

// libroDeHoja es un libro con esa única hoja.
func libroDeHoja(t *testing.T, h hojaVector) *Libro {
	t.Helper()
	doc, err := json.Marshal(map[string]any{"active": 0, "sheets": []any{map[string]any{
		"name": "H", "cells": h.Cells, "styles": h.Styles, "formats": h.Formats, "merges": h.Merges,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	lz := lienzoDePrueba()
	if !lz.Cargar(string(doc)) {
		t.Fatalf("la hoja de los vectores no se entiende: %s", doc)
	}
	return lz.Libro
}

// mapasDe son los tres mapas de la hoja activa, como los comparan los vectores.
func mapasDe(l *Libro) map[string]any {
	h := l.h().serializar()
	if h.Styles == nil {
		h.Styles = map[string]Estilo{}
	}
	if h.Formats == nil {
		h.Formats = map[string]FormatoNum{}
	}
	return map[string]any{"cells": h.Cells, "styles": h.Styles, "formats": h.Formats}
}

func TestFuncionesPeriodosSeriesYOrden(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Series {
		o, ok := saneaSerie(string(x.Orden))
		if sale := valoresDeSerie(x.Inicio, o, x.N); !ok || !slices.Equal(sale, x.Sale) {
			t.Errorf("serie %s desde %v: %v, quiere %v", x.Orden, x.Inicio, sale, x.Sale)
		}
	}
	for _, x := range v.Textos {
		if sale := textosDeSerie(x.Inicio, x.Paso, x.N, v.Listas); !slices.Equal(sale, x.Sale) {
			t.Errorf("serie de %q: %v, quiere %v", x.Inicio, sale, x.Sale)
		}
	}
	for _, x := range v.Sugeridas {
		igualJSON(t, "serie sugerida", serieSugerida(x.A, x.B, x.Fecha), x.Sale)
	}
	for _, x := range v.Ordenes {
		o, ok := saneaOrden(`{"keys":`+string(x.Claves)+`}`, formula.Rect{C2: 1, R2: 9})
		filas := make([]int, len(x.Filas))
		for i := range filas {
			filas[i] = i
		}
		estilo := func(c, f int) estiloVisto {
			if f >= len(x.Estilos) || c >= len(x.Estilos[f]) {
				return estiloVisto{}
			}
			e := x.Estilos[f][c]
			return estiloVisto{Estilo{Relleno: e.Fill, Tinta: e.Color}, e.Icon}
		}
		if sale := filasOrdenadas(filas, o.Claves, deFilas(x.Filas), estilo); !ok || !slices.Equal(sale, x.Sale) {
			t.Errorf("%s: %v, quiere %v", x.Nota, sale, x.Sale)
		}
	}
	for _, x := range v.Cabeceras {
		rc := formula.Rect{C2: len(x.Filas[0]) - 1, R2: len(x.Filas) - 1}
		if pareceCabecera(rc, deFilas(x.Filas)) != x.Sale {
			t.Errorf("¿%s tiene cabecera? quiere %v", x.Filas, x.Sale)
		}
	}
	// La orden se sanea: claves de dentro y sin repetir.
	rc := formula.Rect{C2: 2, R2: 9}
	o, ok := saneaOrden(`{"keys":[{"col":1},{"col":1,"desc":true},{"col":7},{"col":0,"desc":true}]}`, rc)
	if !ok || !reflect.DeepEqual(o, ordenFilas{Claves: []claveOrden{{Col: 1}, {Col: 0, Desc: true}}}) {
		t.Errorf("la orden saneada es %+v", o)
	}
	if _, ok := saneaOrden(`{"header":true,"keys":[{"col":9}]}`, rc); ok {
		t.Error("una orden sin ninguna clave de dentro vale")
	}
	// Una columna puede ir una vez por cada color; de izquierda a derecha las claves son filas.
	o, _ = saneaOrden(`{"across":true,"keys":[{"col":9,"by":"fill","color":"#FF0000"},{"col":9},{"col":9,"by":"fill","color":"#ff0000"}]}`, rc)
	if !reflect.DeepEqual(o, ordenFilas{Columnas: true, Claves: []claveOrden{{Col: 9, Por: porRelleno, Color: "#ff0000"}, {Col: 9}}}) {
		t.Errorf("la orden de izquierda a derecha es %+v", o)
	}
}

func TestLoQueHayEnUnaColumna(t *testing.T) {
	celdas := []string{"mar", "", "Lun", "lun "}
	hay := queHay(len(celdas), func(i int) (formula.Value, estiloVisto) {
		return celdas[i], estiloVisto{Estilo{Relleno: "#FF0000"}, "arrows:1"}
	})
	if !reflect.DeepEqual(hay, loQueHay{[]string{"mar", "Lun"}, map[string][]string{porRelleno: {"#ff0000"}, porIcono: {"arrows:1"}}}) {
		t.Errorf("hay %+v", hay)
	}
	dias := []string{"lun", "mar", "mié"}
	if sale := listaSugerida(hay.valores, [][]string{{"ene"}, dias}); !slices.Equal(sale, dias) {
		t.Errorf("para los días sugiere %v", sale)
	}
	if sale := listaSugerida([]string{"Alta", "Baja"}, [][]string{dias}); !slices.Equal(sale, []string{"Alta", "Baja"}) {
		t.Errorf("sin lista conocida sugiere %v", sale)
	}
}

func TestFuncionesEspecialPegadoYEstadisticas(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Colas {
		u := una(t, x.Ultima)
		if sale := sinCola(rangoDe(t, x.Rango), u.C, u.F); sale != rangoDe(t, x.Sale) {
			t.Errorf("%s con lo último en %s se queda en %v, quiere %s", x.Rango, x.Ultima, sale, x.Sale)
		}
	}
	hoja := celdasDe(t, v.EspecialesHoja.Cells)
	for _, x := range v.Especiales {
		sale := celdasEspeciales(hoja, rangoDe(t, v.EspecialesHoja.Rango), x.Clase,
			miradaEspecial{
				esError: func(c, f int) bool { return slices.Contains(v.EspecialesHoja.Errores, Ref(c, f)) },
				saltar:  func(c, f int) bool { return slices.Contains(x.Saltar, Ref(c, f)) },
			})
		if refs := mapear(sale, func(k Celda) string { return Ref(k.C, k.F) }); !slices.Equal(refs, x.Sale) {
			t.Errorf("ir a %s: %v, quiere %v", x.Clase, refs, x.Sale)
		}
	}
	mas := v.EspecialesMas
	mira := miradaEspecial{
		saltar:   func(int, int) bool { return false },
		noValida: func(c, f int) bool { return slices.Contains(mas.NoValidas, Ref(c, f)) },
		activa:   una(t, mas.Activa),
	}
	for _, z := range mas.Zonas {
		mira.zonas = append(mira.zonas, rangoDe(t, z))
	}
	for _, x := range mas.Casos {
		sale := celdasEspeciales(celdasDe(t, mas.Cells), rangoDe(t, mas.Rango), x.Clase, mira)
		if refs := mapear(sale, func(k Celda) string { return Ref(k.C, k.F) }); !slices.Equal(refs, x.Sale) {
			t.Errorf("ir a %s: %v, quiere %v", x.Clase, refs, x.Sale)
		}
	}
	for _, x := range v.Ultimas {
		h := libroDeHoja(t, x.Hoja).h()
		if sale := h.ultimaCelda(estaEn(x.ColsOcultas), estaEn(x.FilasOcultas)); sale != una(t, x.Sale) {
			t.Errorf("%s: %v, quiere %s", x.Nota, sale, x.Sale)
		}
	}
	for _, x := range v.Vecinas {
		if i := vecinaEspecial(varias(t, x.Celdas), una(t, x.Desde), x.Dir); i != x.Sale {
			t.Errorf("la vecina de %s en %v hacia %d es %d, quiere %d", x.Desde, x.Celdas, x.Dir, i, x.Sale)
		}
	}
	for _, x := range v.Operar {
		s, ok := operarCelda(x.Hay, x.Copiado, x.Op)
		if ok != (x.Sale != nil) || ok && s != *x.Sale {
			t.Errorf("%q %s %q: %q %v", x.Hay.Texto, x.Op, x.Copiado.Texto, s, ok)
		}
	}
	for _, x := range v.Transpuestas {
		de, a := una(t, x.De), una(t, x.A)
		if s := formula.TransposeRefs(x.Formula, de.C, de.F, a.C, a.F); s != x.Sale {
			t.Errorf("%s de %s a %s: %s, quiere %s", x.Formula, x.De, x.A, s, x.Sale)
		}
	}
	for _, x := range v.Estadisticas {
		igualJSON(t, "estadísticas", estadisticasDeColumna(mapear(x.Valores, valorDe)), x.Sale)
	}
}

func TestFuncionesTendencia(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Graficos {
		l := libroDeHoja(t, hojaVector{Cells: x.Cells})
		g, ok := x.Spec.Sanear()
		if !ok {
			t.Fatalf("%s: el gráfico no vale", x.Nota)
		}
		trazos := []any{}
		conTendencia := textosDePrueba
		conTendencia.Tendencia = func(s string) string { return "T " + s }
		for _, m := range aspecto.Ver(g, l.Valor, conTendencia, nil, nil).Escena.Marcas {
			if m.K != "path" {
				continue
			}
			o := map[string]any{"stroke": m.Stroke, "sw": m.SW, "discontinuo": strings.LastIndex(m.D, "M") > 0}
			if m.Title != "" {
				o["title"] = m.Title
			}
			trazos = append(trazos, o)
		}
		igualJSON(t, x.Nota, trazos, x.Trazos)
	}
}

func TestFuncionesFormatoRastreoYCondicional(t *testing.T) {
	v := leerFunciones(t)
	rc := formula.Rect{C1: 1, R1: 1, C2: 3, R2: 3}
	for _, x := range v.Bordes {
		o, ok := saneaBorde(string(x.Orden))
		if !ok {
			t.Fatalf("la orden %s no vale", x.Orden)
		}
		sale := fundirBorde(bordesDe(x.Previo), o, x.C, x.R, rc)
		if string(x.Sale) == "null" {
			if sale != (Bordes{}) {
				t.Errorf("%s en %d,%d deja %+v", x.Orden, x.C, x.R, sale)
			}
			continue
		}
		igualJSON(t, "borde "+string(x.Orden), sale, x.Sale)
	}
	for _, x := range v.Estilos {
		previo, _ := x.Previo.sanear()
		sale := conEstiloDeCelda(previo, x.Estilo)
		if string(x.Sale) == "null" {
			if !sale.vacio() {
				t.Errorf("el estilo %s deja %+v", x.Estilo, sale)
			}
			continue
		}
		igualJSON(t, "estilo "+x.Estilo, sale, x.Sale)
	}
	for _, x := range v.Girados {
		if n := altoGirado(x.Ancho, x.Alto, x.Grados); n != x.Sale {
			t.Errorf("girado %d: %v, quiere %v", x.Grados, n, x.Sale)
		}
	}
	r := v.Rastreo
	hojas := make([]map[Celda]string, 0, len(r.Hojas))
	libro := libroIrA{nombres: r.Nombres}
	for _, h := range r.Hojas {
		hojas, libro.hojas = append(hojas, celdasDe(t, h.Cells)), append(libro.hojas, h.Name)
	}
	for _, x := range r.Casos {
		de := una(t, x.De)
		var sale rastro
		if x.Tipo == "prec" {
			sale = precedentes(hojas[0][de], de, libro, nil)
		} else {
			sale = dependientes(hojas, de, libro, func(h int, k Celda) bool {
				return h == 0 && slices.Contains(x.Ocultas, Ref(k.C, k.F))
			}, func(int, Celda) formula.ResolutorEstructurada { return nil })
		}
		if aqui := refsDeRangos(sale.aqui); !slices.Equal(aqui, x.Aqui) || sale.fuera != x.Fuera {
			t.Errorf("%s de %s: %v y %d fuera, quiere %v y %d", x.Tipo, x.De, aqui, sale.fuera, x.Aqui, x.Fuera)
		}
	}
}

// TestFuncionesCambiosDeLaHoja: cada cambio, entero y en UN paso de deshacer.
func TestFuncionesCambiosDeLaHoja(t *testing.T) {
	v := leerFunciones(t)
	hecho := func(l *Libro, x casoHoja, b *borrador, rc formula.Rect) {
		t.Helper()
		antes := comoJSON(t, mapasDe(l))
		l.aplicar(b)
		igualJSON(t, x.Nota, mapasDe(l), x.Sale)
		if x.Rect != "" && comoRef(rc) != x.Rect {
			t.Errorf("%s: queda elegido %s, quiere %s", x.Nota, comoRef(rc), x.Rect)
		}
		if !l.Deshacer() || !reflect.DeepEqual(comoJSON(t, mapasDe(l)), antes) || l.Deshacer() {
			t.Errorf("%s: no se deshace de una vez", x.Nota)
		}
	}
	for _, x := range v.Pintar {
		l := libroDeHoja(t, x.Hoja)
		b, rc := l.pintarFormato(l.FormatoDe(rangoDe(t, x.Origen)), rangoDe(t, x.Elegido), estaEn(x.FilasOcultas), nadie)
		hecho(l, x, b, rc)
	}
	for _, x := range v.Pegar {
		l := libroDeHoja(t, x.Hoja)
		o, ok := saneaPegado(string(x.Orden))
		if !ok {
			t.Fatalf("%s: la orden no vale", x.Nota)
		}
		de := rangoDe(t, x.Origen)
		b, rc, saltadas, codigo := l.pegarEspecial(l.copiarRango(de), Celda{C: de.C1, F: de.R1}, una(t, x.Ancla), o, estaEn(x.FilasOcultas))
		if codigo != x.Error || saltadas != x.Saltadas {
			t.Errorf("%s: %q y %d saltadas, quiere %q y %d", x.Nota, codigo, saltadas, x.Error, x.Saltadas)
		}
		if codigo == "" {
			hecho(l, x, b, rc)
		}
	}
	for _, x := range v.Rellenar {
		l := libroDeHoja(t, x.Hoja)
		o, ok := saneaSerie(string(x.Orden))
		if !ok {
			t.Fatalf("%s: la orden no vale", x.Nota)
		}
		b, rc, codigo := l.rellenarSerie(rangoDe(t, x.Rango), o, v.Listas, estaEn(x.FilasOcultas), nadie)
		if codigo != x.Error {
			t.Errorf("%s: %q, quiere %q", x.Nota, codigo, x.Error)
		}
		if codigo == "" {
			hecho(l, x, b, rc)
		}
	}
	for _, x := range v.Mover {
		l := libroDeHoja(t, x.Hoja)
		var orden []int
		if err := json.Unmarshal(x.Orden, &orden); err != nil {
			t.Fatal(err)
		}
		hecho(l, x, l.moverFilas(rangoDe(t, x.Rango), orden, x.Destinos), formula.Rect{})
	}
}

// libroCrudo carga un libro de los vectores, que no dice cuál es la hoja activa.
func libroCrudo(t *testing.T, libro map[string]json.RawMessage) *Lienzo {
	t.Helper()
	libro["active"] = json.RawMessage("0")
	doc, err := json.Marshal(libro)
	if err != nil {
		t.Fatal(err)
	}
	lz := lienzoDePrueba()
	if !lz.Cargar(string(doc)) {
		t.Fatalf("el libro de los vectores no se entiende: %s", doc)
	}
	return lz
}

// sinIdentidades es lo que se guarda, sin las identidades de las hojas, que son al azar.
func sinIdentidades(t *testing.T, lz *Lienzo) any {
	t.Helper()
	m, _ := crudoJSON(json.RawMessage(lz.Serializar())).(map[string]any)
	hojas, _ := m["sheets"].([]any)
	for _, h := range hojas {
		if h, ok := h.(map[string]any); ok {
			delete(h, "id")
		}
	}
	return m
}

func TestFuncionesCortarYPegar(t *testing.T) {
	for _, x := range leerFunciones(t).Cortes {
		lz := libroCrudo(t, x.Libro)
		lz.Libro.Activar(x.A)
		antes := sinIdentidades(t, lz)
		cabe := lz.Libro.MoverRango(x.De, rangoDe(t, x.Rango), una(t, x.Ancla))
		if cabe != (x.Sale != nil) {
			t.Errorf("%s: cabe %v", x.Nota, cabe)
		}
		quiere := antes
		if cabe {
			otro := libroCrudo(t, x.Sale)
			otro.Libro.Activar(x.A)
			quiere = sinIdentidades(t, otro)
			motorComoLaHoja(t, x.Nota, lz.Libro)
		}
		if sale := sinIdentidades(t, lz); !reflect.DeepEqual(sale, quiere) {
			t.Errorf("%s:\n  sale   %v\n  quiere %v", x.Nota, sale, quiere)
		}
		if lz.Libro.Deshacer() != cabe || !reflect.DeepEqual(sinIdentidades(t, lz), antes) {
			t.Errorf("%s: no se deshace de una vez", x.Nota)
		}
	}
}

// motorComoLaHoja exige que lo que calcula el motor sea lo que hay escrito en las celdas.
func motorComoLaHoja(t *testing.T, nota string, l *Libro) {
	t.Helper()
	otro := &Libro{}
	otro.restaurar(l.copia())
	otro.rehacerMotor()
	for i := range l.f.hojas {
		h := &l.f.hojas[i]
		for k := range h.celdas {
			if a, b := l.motor.ValueAt(h.nombre, k.C, k.F), otro.motor.ValueAt(h.nombre, k.C, k.F); a != b {
				t.Errorf("%s: %s!%s vale %v y tiene que valer %v", nota, h.nombre, Ref(k.C, k.F), a, b)
			}
		}
	}
}

func TestFuncionesPegarBloques(t *testing.T) {
	for _, x := range leerFunciones(t).Bloques {
		l := libroDeHoja(t, x.Hoja)
		de := rangoDe(t, x.Copiado)
		q := bloqueCopiado{c0: de.C1, filas: visiblesEntre(de.R1, de.R2, estaEn(x.FilasOcultas))}
		q.celdas = l.copiarFilas(q.filas, de.C1, de.C2)
		for _, u := range l.Fusiones() {
			if u.C1 >= de.C1 && u.F1 >= de.R1 && u.C2 <= de.C2 && u.F2 <= de.R2 {
				q.fusiones = append(q.fusiones, Fusion{C1: u.C1 - de.C1, F1: u.F1 - de.R1, C2: u.C2 - de.C1, F2: u.F2 - de.R1})
			}
		}
		b, fusiones, rc := l.pegarBloque(q, rangoDe(t, x.Elegido), x.Todo)
		l.aplicar(b)
		if fusiones != nil {
			l.h().fusiones = fusiones
		}
		sale := mapasDe(l)
		if fs := l.h().fusiones; len(fs) > 0 {
			sale["merges"] = fs
		}
		igualJSON(t, x.Nota, sale, x.Sale)
		if comoRef(rc) != x.Rango {
			t.Errorf("%s: queda elegido %s, quiere %s", x.Nota, comoRef(rc), x.Rango)
		}
		motorComoLaHoja(t, x.Nota, l)
	}
}

func TestFuncionesArrastrar(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Arrastres {
		l := libroDeHoja(t, x.Hoja)
		destino := rangoDe(t, x.Destino)
		l.aplicar(l.rellenarArrastrando(rangoDe(t, x.Origen), destino, x.Serie, v.Listas, estaEn(x.FilasOcultas)))
		sale := map[string]string{}
		rango(destino.C1, destino.R1, destino.C2, destino.R2, func(k Celda) {
			if html := l.HTML(k.C, k.F); html != "" {
				sale[Ref(k.C, k.F)] = html
			}
		})
		if !reflect.DeepEqual(sale, x.Sale) {
			t.Errorf("%s:\n  sale   %v\n  quiere %v", x.Nota, sale, x.Sale)
		}
	}
}

func TestFuncionesCasillasYHojasOcultas(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Casillas {
		var vs []Validacion
		for _, cr := range x.Validaciones {
			d, ok := cr.sanear()
			if !ok {
				t.Fatalf("%s: una validación no vale", x.Nota)
			}
			vs = append(vs, d)
		}
		igualJSON(t, x.Nota, conCasillas(vs, rangoDe(t, x.Rango), x.Tenia), x.Sale)
	}
	for _, x := range v.Alternar {
		l := libroDeHoja(t, hojaVector{Cells: x.Cells})
		l.AlternarCasillas(varias(t, x.Celdas))
		if sale := refsDe(l.h().celdas); !reflect.DeepEqual(sale, x.Sale) {
			t.Errorf("alternar %v: %v, quiere %v", x.Celdas, sale, x.Sale)
		}
		if !l.Deshacer() || l.Deshacer() {
			t.Error("alternar varias casillas no se deshace de una vez")
		}
	}
	for i, x := range v.Hojas {
		l := NuevoLibroCon([]string{"H0", "H1", "H2", "H3", "H4"}[:x.N], x.Activa)
		for _, j := range x.Ocultas {
			l.f.hojas[j].oculta = true
		}
		if x.Op == "ocultar" {
			l.OcultarHoja(x.I)
		} else {
			l.MostrarHoja(x.I)
		}
		if sale := append([]int{}, l.HojasOcultas()...); !slices.Equal(sale, x.Sale.Ocultas) || l.Activa() != x.Sale.Activa {
			t.Errorf("hojas %d: ocultas %v y activa %d, quiere %+v", i, sale, l.Activa(), x.Sale)
		}
	}
}
