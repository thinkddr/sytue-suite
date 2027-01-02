// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Los VECTORES COMPARTIDOS con la web, que calculan sus funciones puras (`vectores/calcus.ts`) y
// comprueba su propio test: con las mismas entradas, lo mismo en los dos lados. Los de lo que
// solo hace la app están en `apps/fyne/calcus/vectores_test.go`.
const rutaVectores = "../../../frontend/packages/office/test/vectores/"

type vectores struct {
	Tablas struct {
		Sanear []struct {
			Entrada json.RawMessage
			Sale    json.RawMessage
		}
		Totales []struct {
			Fn      string
			Valores []json.RawMessage
			Sale    json.RawMessage
		}
		// Los colores de las dinámicas: el estilo, el papel y la banda de cada celda.
		Dinamicas struct {
			Tablas []analisis.Dinamica
			Info   [][]string
		}
		Info []struct {
			Tablas []Tabla
			C, F   int
			Sale   *struct {
				Tabla int
				Papel string
				Banda bool
				Col   int
			}
		}
	}
	Graficos struct {
		vistasVector
		// Los que calculan lo que pintan (graficos_especiales.go).
		Especiales vistasVector
		// Lo que lee un gráfico dinámico de su tabla.
		Dinamicos []struct {
			PV       analisis.Dinamica
			Hoja     hojaDeVector
			Sangrias []int // la del rótulo de cada fila
			Sale     json.RawMessage
		}
		Sanear []struct {
			Entrada json.RawMessage
			Sale    json.RawMessage
		}
	}
	Minigraficos struct {
		Geometria []struct {
			Valores []float64
			Tipo    string
			Sale    struct {
				Points [][2]float64
				Bars   []struct {
					X, Y, W, H float64
					Neg        bool
				}
			}
		}
		Sanear []struct {
			Entrada json.RawMessage
			Sale    *Minigrafico
		}
	}
}

type vectoresFunciones struct {
	Periodos []struct {
		P    string `json:"p"`
		Hoy  int    `json:"hoy"`
		Sale [2]int `json:"sale"`
	} `json:"periodos"`
	Tendencias []struct {
		Xs      []float64  `json:"xs"`
		Ys      []*float64 `json:"ys"`
		Tipo    string     `json:"tipo"`
		Periodo int        `json:"periodo"`
		En      []float64  `json:"en"`
		Sale    []*float64 `json:"sale"`
	} `json:"tendencias"`
	Discontinuos []struct {
		Pts  [][2]float64 `json:"pts"`
		Sale string       `json:"sale"`
	} `json:"discontinuos"`
	Condicionales []struct {
		Celdas map[string]json.RawMessage `json:"celdas"`
		Reglas []ReglaCruda               `json:"reglas"`
		Sale   map[string]struct {
			Fill string `json:"fill"`
			Mark string `json:"mark"`
		} `json:"sale"`
	} `json:"condicionales"`
}

func leer(t *testing.T, fichero string, v any) {
	t.Helper()
	b, err := os.ReadFile(rutaVectores + fichero)
	if err != nil {
		t.Fatalf("no se leen los vectores de la web: %v", err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("los vectores no se entienden: %v", err)
	}
}

func leerVectores(t *testing.T) (v vectores) {
	t.Helper()
	leer(t, "calcus.json", &v)
	return v
}

func leerFunciones(t *testing.T) (v vectoresFunciones) {
	t.Helper()
	leer(t, "calcus-funciones.json", &v)
	return v
}

// comoJSON normaliza para comparar: lo que sale en Go, pasado por JSON y leído a `any`.
func comoJSON(t *testing.T, x any) any {
	t.Helper()
	b, err := json.Marshal(x)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func crudoJSON(raw json.RawMessage) any {
	var out any
	_ = json.Unmarshal(raw, &out)
	return out
}

// valorDe lee un valor de celda de los vectores: número, texto, booleano o {error}.
func valorDe(raw json.RawMessage) formula.Value {
	var x any
	_ = json.Unmarshal(raw, &x)
	if m, ok := x.(map[string]any); ok {
		code, _ := m["error"].(string)
		return formula.Error(code)
	}
	return x
}

func una(t *testing.T, ref string) Celda {
	t.Helper()
	rc, ok := formula.ParseRangeRef(ref)
	if !ok {
		t.Fatalf("referencia mala en los vectores: %s", ref)
	}
	return Celda{C: rc.C1, F: rc.R1}
}

func TestVectoresDeTablas(t *testing.T) {
	v := leerVectores(t)
	for _, c := range v.Tablas.Sanear {
		var crudo TablaCruda
		var got *Tabla
		if json.Unmarshal(c.Entrada, &crudo) == nil {
			got = crudo.Sanear()
		}
		if !reflect.DeepEqual(comoJSON(t, got), crudoJSON(c.Sale)) {
			t.Errorf("sanitizeTable(%s) = %v, la web dice %s", c.Entrada, comoJSON(t, got), c.Sale)
		}
	}
	for _, c := range v.Tablas.Totales {
		vals := make([]formula.Value, len(c.Valores))
		for i, raw := range c.Valores {
			vals[i] = valorDe(raw)
		}
		if got, want := ValorTotal(c.Fn, vals), valorDe(c.Sale); !reflect.DeepEqual(got, want) {
			t.Errorf("tableTotalValue(%s, %v) = %#v, la web dice %#v", c.Fn, vals, got, want)
		}
	}
	for _, c := range v.Tablas.Info {
		compiladas := CompilarTablas(c.Tablas)
		info, ok := InfoTablaEn(compiladas, c.C, c.F)
		if ok != (c.Sale != nil) {
			t.Errorf("tableCellInfo(%v, %d, %d): ¿en tabla? %v, la web dice %v", c.Tablas, c.C, c.F, ok, c.Sale != nil)
			continue
		}
		if !ok {
			continue
		}
		i := -1
		for k, ct := range compiladas {
			if ct.T.Name == info.T.Name && ct.T.Range == info.T.Range {
				i = k
			}
		}
		if i != c.Sale.Tabla || info.Papel != c.Sale.Papel || info.Banda != c.Sale.Banda || info.Col != c.Sale.Col {
			t.Errorf("tableCellInfo(%v, %d, %d) = tabla %d %s banda %v col %d, la web dice %+v",
				c.Tablas, c.C, c.F, i, info.Papel, info.Banda, info.Col, *c.Sale)
		}
	}
}

func TestVectoresDeLosColoresDeLasDinamicas(t *testing.T) {
	v := leerVectores(t).Tablas.Dinamicas
	tablas := CompilarDinamicas(v.Tablas)
	for f, fila := range v.Info {
		for c, quiere := range fila {
			hay := ""
			if i, ok := InfoTablaEn(tablas, c, f); ok {
				if hay = i.T.Style + " " + i.Papel; i.Banda {
					hay += " banda"
				}
			}
			if hay != quiere {
				t.Errorf("la celda (%d, %d) es %q, la web dice %q", c, f, hay, quiere)
			}
		}
	}
	if len(v.Info) == 0 {
		t.Error("no hay vectores")
	}
}

func TestVectoresDeMinigraficos(t *testing.T) {
	v := leerVectores(t)
	for _, c := range v.Minigraficos.Geometria {
		g := GeometriaMini(c.Valores, c.Tipo)
		if len(g.Puntos) != len(c.Sale.Points) || len(g.Barras) != len(c.Sale.Bars) {
			t.Errorf("sparklineGeom(%v, %s) = %+v, la web dice %+v", c.Valores, c.Tipo, g, c.Sale)
			continue
		}
		for i, p := range g.Puntos {
			if p != c.Sale.Points[i] {
				t.Errorf("sparklineGeom(%v, %s) punto %d = %v, la web dice %v", c.Valores, c.Tipo, i, p, c.Sale.Points[i])
			}
		}
		for i, b := range g.Barras {
			w := c.Sale.Bars[i]
			if b != (BarraMini{X: w.X, Y: w.Y, W: w.W, H: w.H, Neg: w.Neg}) {
				t.Errorf("sparklineGeom(%v, %s) barra %d = %+v, la web dice %+v", c.Valores, c.Tipo, i, b, w)
			}
		}
	}
	for _, c := range v.Minigraficos.Sanear {
		var crudo MinigraficoCrudo
		m, ok := Minigrafico{}, false
		if json.Unmarshal(c.Entrada, &crudo) == nil {
			m, ok = crudo.Sanear()
		}
		if ok != (c.Sale != nil) || (ok && m != *c.Sale) {
			t.Errorf("sanitizeSparkline(%s) = %+v %v, la web dice %+v", c.Entrada, m, ok, c.Sale)
		}
	}
}

// aJSON es la marca con las claves de `ChartMark`: solo las que tiene su clase.
func aJSON(m Marca) map[string]any {
	o := map[string]any{"k": m.K}
	opc := func() {
		if m.Op != 0 {
			o["op"] = m.Op
		}
		if m.Stroke != "" {
			o["stroke"] = m.Stroke
		}
		if m.SW != 0 {
			o["sw"] = m.SW
		}
		if m.Title != "" {
			o["title"] = m.Title
		}
	}
	switch m.K {
	case "rect":
		o["x"], o["y"], o["w"], o["h"], o["fill"] = m.X, m.Y, m.W, m.H, m.Fill
		if m.Title != "" {
			o["title"] = m.Title
		}
	case "path":
		o["d"], o["fill"] = m.D, m.Fill
		opc()
		if m.Round {
			o["round"] = true
		}
	case "circle":
		o["cx"], o["cy"], o["r"], o["fill"] = m.CX, m.CY, m.R, m.Fill
		opc()
	case "line":
		o["x1"], o["y1"], o["x2"], o["y2"], o["stroke"] = m.X1, m.Y1, m.X2, m.Y2, m.Stroke
	default:
		o["x"], o["y"], o["text"], o["size"], o["fill"], o["anchor"] = m.X, m.Y, m.Text, m.Size, m.Fill, m.Anchor
	}
	return o
}

// hojaDeVector son los valores de una hoja, por filas.
type hojaDeVector [][]json.RawMessage

type vistasVector struct {
	Hoja   hojaDeVector
	Vistas []struct {
		Spec json.RawMessage
		Sale json.RawMessage
	}
}

func (h hojaDeVector) valor(c, f int) formula.Value {
	if f < len(h) && c < len(h[f]) {
		return valorDe(h[f][c])
	}
	return ""
}

// textosDePrueba son los `TEXTOS_GRAFICO` de la web.
var textosDePrueba = Textos{Otros: "Otros", Sube: "Sube", Baja: "Baja", Total: "Total", Acumulado: "Acumulado"}

func TestVectoresDeGraficosDinamicos(t *testing.T) {
	for _, x := range leerVectores(t).Graficos.Dinamicos {
		var got any
		ver := func(c, f int) string { return textoCelda(x.Hoja.valor(c, f)) }
		sangria := func(_, f int) int {
			if f < len(x.Sangrias) {
				return x.Sangrias[f]
			}
			return 0
		}
		if d, ok := DatosDeDinamica(x.PV, x.Hoja.valor, ver, sangria); ok {
			series := []any{}
			for _, s := range d.Series {
				series = append(series, map[string]any{"name": s.Nombre, "values": s.Valores})
			}
			got = map[string]any{"labels": d.Rotulos, "series": series}
		}
		if !reflect.DeepEqual(comoJSON(t, got), crudoJSON(x.Sale)) {
			t.Errorf("los datos de %s: %v\nla web: %v", x.PV.Name, got, crudoJSON(x.Sale))
		}
	}
}

func TestVectoresDeGraficos(t *testing.T) {
	v := leerVectores(t)
	compararVistas(t, v.Graficos.vistasVector)
	compararVistas(t, v.Graficos.Especiales)
	for _, c := range v.Graficos.Sanear {
		var crudo GraficoCrudo
		var got any
		if json.Unmarshal(c.Entrada, &crudo) == nil {
			if g, ok := crudo.Sanear(); ok {
				got = g
			}
		}
		if !reflect.DeepEqual(comoJSON(t, got), crudoJSON(c.Sale)) {
			t.Errorf("sanitizeChartSpec(%s) = %v, la web dice %s", c.Entrada, comoJSON(t, got), c.Sale)
		}
	}
}

func compararVistas(t *testing.T, v vistasVector) {
	t.Helper()
	for _, c := range v.Vistas {
		var crudo GraficoCrudo
		if err := json.Unmarshal(c.Spec, &crudo); err != nil {
			t.Fatal(err)
		}
		g, ok := crudo.Sanear()
		if !ok {
			t.Fatalf("el gráfico %s no se sanea", c.Spec)
		}
		vista := Ver(g, v.Hoja.valor, textosDePrueba, nil, nil)
		marcas := make([]any, len(vista.Escena.Marcas))
		for i, m := range vista.Escena.Marcas {
			marcas[i] = aJSON(m)
		}
		leyenda := make([]any, len(vista.Leyenda))
		for i, it := range vista.Leyenda {
			leyenda[i] = map[string]any{"name": it.Nombre, "color": it.Color}
		}
		series := vista.Series
		if series == nil {
			series = []string{}
		}
		got := map[string]any{
			"scene":  map[string]any{"w": vista.Escena.W, "h": vista.Escena.H, "marks": marcas},
			"legend": leyenda, "seriesNames": series, "empty": vista.Vacio,
		}
		want, _ := crudoJSON(c.Sale).(map[string]any)
		gotJ, _ := comoJSON(t, got).(map[string]any)
		if reflect.DeepEqual(gotJ, want) {
			continue
		}
		// Se dice la primera diferencia, que es la que sirve.
		t.Errorf("chartView(%s) no da la escena de la web", c.Spec)
		for _, k := range []string{"legend", "seriesNames", "empty"} {
			if !reflect.DeepEqual(gotJ[k], want[k]) {
				t.Errorf("  %s: %v\n  la web: %v", k, gotJ[k], want[k])
			}
		}
		ge, _ := gotJ["scene"].(map[string]any)
		we, _ := want["scene"].(map[string]any)
		if ge["w"] != we["w"] || ge["h"] != we["h"] {
			t.Errorf("  viewBox %v×%v, la web %v×%v", ge["w"], ge["h"], we["w"], we["h"])
		}
		gm, _ := ge["marks"].([]any)
		wm, _ := we["marks"].([]any)
		for i := range max(len(gm), len(wm)) {
			var a, b any
			if i < len(gm) {
				a = gm[i]
			}
			if i < len(wm) {
				b = wm[i]
			}
			if !reflect.DeepEqual(a, b) {
				t.Errorf("  marca %d (de %d/%d):\n    aquí:   %v\n    la web: %v", i, len(gm), len(wm), a, b)
				break
			}
		}
	}
}

func TestVectoresDePeriodos(t *testing.T) {
	v := leerFunciones(t)
	for _, x := range v.Periodos {
		if a, b := TramoDePeriodo(x.P, x.Hoy); [2]int{a, b} != x.Sale {
			t.Errorf("%s desde %d: [%d %d], quiere %v", x.P, x.Hoy, a, b, x.Sale)
		}
	}
}

func TestVectoresDeTendencia(t *testing.T) {
	v := leerFunciones(t)
	for i, x := range v.Tendencias {
		ys := mapear(x.Ys, func(y *float64) float64 {
			if y == nil {
				return math.NaN()
			}
			return *y
		})
		sale := tendencia(x.Xs, ys, x.Tipo, x.Periodo, x.En)
		if len(sale) != len(x.Sale) || (sale == nil) != (x.Sale == nil) {
			t.Errorf("tendencia %d: %v, quiere %d valores", i, sale, len(x.Sale))
			continue
		}
		for j, n := range x.Sale {
			if n == nil && !math.IsNaN(sale[j]) || n != nil && !(math.Abs(sale[j]-*n) < 1e-8) {
				t.Errorf("tendencia %d, punto %d: %v", i, j, sale[j])
			}
		}
	}
	for _, x := range v.Discontinuos {
		if s := rayas(x.Pts); s != x.Sale {
			t.Errorf("a rayas %v: %s, quiere %s", x.Pts, s, x.Sale)
		}
	}
}

func TestVectoresDelFormatoCondicional(t *testing.T) {
	v := leerFunciones(t)
	for i, x := range v.Condicionales {
		vals := map[Celda]formula.Value{}
		for ref, val := range x.Celdas {
			vals[una(t, ref)] = valorDe(val)
		}
		reglas := make([]Regla, 0, len(x.Reglas))
		for _, cr := range x.Reglas {
			g, ok := cr.Sanear()
			if !ok {
				t.Fatalf("condicional %d: una regla no vale", i)
			}
			reglas = append(reglas, g)
		}
		sale := Decorar(reglas, func(c, f int) formula.Value {
			if val, ok := vals[Celda{C: c, F: f}]; ok {
				return val
			}
			return ""
		}, nunca, maxColumnas, maxFilas, 46378)
		if len(sale) != len(x.Sale) {
			t.Errorf("condicional %d: decora %d celdas, quiere %d", i, len(sale), len(x.Sale))
		}
		for ref, q := range x.Sale {
			if d := sale[una(t, ref)]; d == nil || d.Relleno != q.Fill || d.Senal != q.Mark {
				t.Errorf("condicional %d, %s: %+v, quiere %+v", i, ref, d, q)
			}
		}
	}
}
