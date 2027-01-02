// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// libroManejo: una tabla dinámica en A1:B4, una cascada y un histograma.
const libroManejo = `{"active":0,"sheets":[{"name":"Hoja1","cells":{` +
	`"A1":"Zona","B1":"Suma","A2":"Norte","B2":"30","A3":"Sur","B3":"15","A4":"Total","B4":"45",` +
	`"D1":"Mes","E1":"Neto","D2":"Inicio","E2":"100","D3":"Ventas","E3":"40","D4":"Final","E4":"140"},` +
	`"pivots":[{"name":"TablaDinámica1","source":"F1:G4","anchor":"A1","range":"A1:B4","rows":[{"field":0}],"cols":[],"values":[{"field":1,"fn":"sum"}]}],` +
	`"charts":[{"id":"g1","type":"waterfall","range":"D1:E4","x":20,"y":20},{"id":"g2","type":"histogram","range":"E1:E4","x":20,"y":300}]}]}`

// TestUnGraficoDinamicoPintaSuTabla: el que se crea con la celda en una tabla dinámica es de
// ella y la pinta sin el total.
func TestUnGraficoDinamicoPintaSuTabla(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(libroManejo) {
		t.Fatal("no se abrió el libro")
	}
	c.Mandar(CmdGrafico, `{"type":"bar","range":"A1:B4","pivot":"TablaDinámica1"}`)
	gs := c.Libro.Graficos()
	g := gs[len(gs)-1]
	if g.Pivot != "TablaDinámica1" {
		t.Fatalf("el gráfico nuevo es de la tabla %q", g.Pivot)
	}
	v := nuevaTarjetaGrafico(c, g.ID).vista(g)
	var barras []string
	for _, m := range v.Escena.Marcas {
		if m.K == "rect" {
			barras = append(barras, m.Title)
		}
	}
	if len(barras) != 2 {
		t.Errorf("pinta %d barras (%v) y la tabla tiene dos filas sin el total", len(barras), barras)
	}
}

// TestUnGraficoConLosDatosEnOtraHoja: lo que se escribe al elegir los datos se lee como en la
// web, y el gráfico pinta la otra hoja, con su nombre en el título. Sin ella, no pinta nada.
func TestUnGraficoConLosDatosEnOtraHoja(t *testing.T) {
	for _, x := range leerFunciones(t).OrigenesGrafico {
		rango, hoja, ok := origenGrafico(x.Texto, x.Hojas, x.Activa)
		if ok != (x.Sale != nil) || rango != x.Sale["range"] || hoja != x.Sale["sheet"] {
			t.Errorf("%q: %q en %q (%v), y en la web %v", x.Texto, rango, hoja, ok, x.Sale)
		}
	}
	c := lienzoDePrueba()
	if !c.Cargar(`{"active":0,"sheets":[{"name":"Panel","cells":{"A1":"Mal","B1":"Mal","A2":"Mal","B2":"99"}},` +
		`{"name":"Datos","cells":{"A1":"Zona","B1":"Ventas","A2":"45000","B2":"30"},"formats":{"A2":{"id":"date"}}}]}`) {
		t.Fatal("no se abrió el libro")
	}
	c.Mandar(CmdGrafico, `{"type":"bar","range":"A1:B2","sheet":"Datos"}`)
	g := c.Libro.Graficos()[0]
	tarjeta := nuevaTarjetaGrafico(c, g.ID)
	barra := func() string {
		for _, m := range tarjeta.vista(g).Escena.Marcas {
			if m.K == "rect" {
				return m.Title
			}
		}
		return ""
	}
	if s := barra(); !strings.HasSuffix(s, "Ventas: 30") || !strings.HasPrefix(s, "15") {
		t.Errorf("la barra dice %q y tenía que decir la fecha y «Ventas: 30» de la otra hoja", s)
	}
	if s := tarjeta.origen(g); s != "Datos!A1:B2" {
		t.Errorf("el origen se lee %q", s)
	}
	g.Sheet = "Ya no está"
	if s := barra(); s != "" {
		t.Errorf("sin la hoja de los datos pinta %q", s)
	}
	// El editor se abre igual, y deja cambiar lo demás.
	if p, ok := nuevoEditorGrafico(c, g, nil, func(map[string]any) {}, func() {}).parche(); !ok || p["sheet"] != "Ya no está" {
		t.Errorf("el editor manda %v (%v)", p, ok)
	}
}

// TestElEditorMarcaTotalesEIntervalos: lo que manda el editor de una cascada y el de un
// histograma, y lo que ofrece el de un gráfico dinámico.
func TestElEditorMarcaTotalesEIntervalos(t *testing.T) {
	conModo(t, "claro")
	c := lienzoDePrueba()
	if !c.Cargar(libroManejo) {
		t.Fatal("no se abrió el libro")
	}
	destino := os.Getenv("SYTUE_CAPTURA") // una por editor
	abrir := func(g Grafico) (*editorGrafico, controles) {
		if destino != "" {
			t.Setenv("SYTUE_CAPTURA", destino+g.Type+g.Pivot+".png")
		}
		ed := nuevoEditorGrafico(c, g, []string{"Neto"}, func(map[string]any) {}, func() {})
		_, x := pintaEditor(t, ed)
		return ed, x
	}
	cascada, _ := nuevaTarjetaGrafico(c, "g1").grafico()
	ed, x := abrir(cascada)
	x.casillas[slices.IndexFunc(x.casillas, func(e *ui.Eleccion) bool { return e.Etiqueta == "Final" })].Tapped(&fyne.PointEvent{})
	if p, _ := ed.parche(); !slices.Equal(p["totals"].([]any), []any{2}) {
		t.Errorf("los totales son %v", p["totals"])
	}
	histograma, _ := nuevaTarjetaGrafico(c, "g2").grafico()
	ed, x = abrir(histograma)
	x.entradas[len(x.entradas)-1].PonerTexto("7")
	if p, _ := ed.parche(); p["bins"] != 7.0 {
		t.Errorf("los intervalos son %v", p["bins"])
	}
	_, todos := abrir(Grafico{Type: "bar", Range: "D1:E4"})
	_, x = abrir(Grafico{Type: "bar", Range: "A1:B4", Pivot: "TablaDinámica1"})
	if a, b := len(todos.selectores[0].Opciones), len(x.selectores[0].Opciones); a != len(aspecto.TiposGrafico) || b != len(aspecto.TiposGraficoDinamico) {
		t.Errorf("se ofrecen %d tipos y, en el dinámico, %d; quiero %d y %d", a, b, len(aspecto.TiposGrafico), len(aspecto.TiposGraficoDinamico))
	}
}

// TestElEditorDaElEjeLaTendenciaYLosErrores: lo que manda con cada opción, con la coma de quien
// teclea, y que lo que no toca a ese tipo se quita.
func TestElEditorDaElEjeLaTendenciaYLosErrores(t *testing.T) {
	conModo(t, "claro")
	c := lienzoDePrueba()
	if !c.Cargar(libroManejo) {
		t.Fatal("no se abrió el libro")
	}
	minimo, cantidad := 0.5, 2.5
	g := Grafico{Type: "line", Range: "A1:B4", Min: &minimo, Blanks: "gap", Analisis: aspecto.Analisis{Trend: "poly", TrendOrder: 3, TrendEq: true, Errors: "fixed", ErrorValue: &cantidad}}
	ed := nuevoEditorGrafico(c, g, []string{"Neto"}, func(map[string]any) {}, func() {})
	entrada := func(texto string) *ui.Entrada {
		t.Helper()
		x := controlesDe(ed)
		i := slices.IndexFunc(x.entradas, func(e *ui.Entrada) bool { return e.Texto() == texto })
		if i < 0 {
			t.Fatalf("no hay ningún campo con «%s»", texto)
		}
		return x.entradas[i]
	}
	entrada("0,5").PonerTexto("mucho") // no se entiende: se avisa y no se manda
	mal := entrada("mucho")
	if p, _ := ed.parche(); !mal.Invalida || p["min"] != nil {
		t.Errorf("un número que no se entiende: avisa %v y manda %v", mal.Invalida, p["min"])
	}
	mal.PonerTexto("0,25")
	entrada("3").PonerTexto("4")
	entrada("2,5").PonerTexto("7,5")
	p, _ := ed.parche()
	for k, v := range map[string]any{"min": 0.25, "max": nil, "log": false, "trend": "poly", "trendOrder": 4.0, "trendEq": true, "errors": "fixed", "errorValue": 7.5, "blanks": "gap"} {
		if p[k] != v {
			t.Errorf("%s = %v; debe ser %v", k, p[k], v)
		}
	}
	// Apilado al 100 % no hay ni límites, ni tendencia, ni errores.
	ed.e.tipo, ed.e.apilado, ed.e.porcentual = "bar", true, true
	ed.rehacer()
	p, _ = ed.parche()
	for k, v := range map[string]any{"percent": true, "min": nil, "log": false, "trend": nil, "trendEq": nil, "errors": nil, "errorValue": nil, "blanks": nil} {
		if p[k] != v {
			t.Errorf("al 100 %%, %s = %v; debe ser %v", k, p[k], v)
		}
	}
}

// TestLaTendenciaYLosErroresVanEnTodasLasSeriesOEnUna: como `sheets-graficos-manejo.test.tsx`.
func TestLaTendenciaYLosErroresVanEnTodasLasSeriesOEnUna(t *testing.T) {
	conModo(t, "claro")
	c := lienzoDePrueba()
	if !c.Cargar(libroManejo) {
		t.Fatal("no se abrió el libro")
	}
	g := Grafico{Type: "line", Range: "A1:C4", Analisis: aspecto.Analisis{Trend: "linear"}}
	var ed *editorGrafico
	abrir := func() { ed = nuevoEditorGrafico(c, g, []string{"Neto", "Bruto"}, func(map[string]any) {}, func() {}) }
	selector := func(opcion string) *ui.Selector {
		t.Helper()
		x := controlesDe(ed)
		i := slices.IndexFunc(x.selectores, func(s *ui.Selector) bool { return slices.Contains(s.Opciones, opcion) })
		if i < 0 {
			t.Fatalf("ningún selector ofrece «%s»", opcion)
		}
		return x.selectores[i]
	}
	elegir := func(opcion string) {
		s := selector(opcion)
		s.AlElegir(slices.Index(s.Opciones, opcion))
	}
	aplicar := func(quiero Grafico) {
		t.Helper()
		p, ok := ed.parche()
		if !ok {
			t.Fatal("no se puede aplicar")
		}
		antes, _ := json.Marshal(g)
		junto := map[string]any{}
		_ = json.Unmarshal(antes, &junto)
		maps.Copy(junto, p)
		j, _ := json.Marshal(junto)
		var crudo graficoCrudo
		if err := json.Unmarshal(j, &crudo); err != nil {
			t.Fatal(err)
		}
		g, _ = crudo.Sanear()
		quiero.ID, quiero.Type, quiero.Range = g.ID, "line", "A1:C4"
		if !reflect.DeepEqual(g, quiero) {
			a, _ := json.Marshal(g)
			b, _ := json.Marshal(quiero)
			t.Errorf("queda %s; debe ser %s", a, b)
		}
	}

	abrir()
	if o := selector("chart.analysis.all").Opciones; !slices.Equal(o, []string{"chart.analysis.all", "Neto", "Bruto"}) {
		t.Errorf("se ofrecen %q", o)
	}
	elegir("Bruto")
	if s := selector("chart.trend.linear"); s.Opciones[s.Elegida] != "chart.trend.linear" {
		t.Error("las de una serie parten de las del gráfico")
	}
	elegir("chart.trend.exp")
	elegir("chart.errors.stderr")
	aplicar(Grafico{Analisis: aspecto.Analisis{Trend: "linear"}, SeriesAnalysis: []*aspecto.Analisis{nil, {Trend: "exp", Errors: "stderr"}}})

	// Se abre por la que lleva las suyas; lo que se cambia en todas, también en ella.
	abrir()
	if s := selector("chart.trend.linear"); s.Opciones[s.Elegida] != "chart.trend.exp" {
		t.Error("no se abre por la serie que lleva las suyas")
	}
	elegir("chart.analysis.all")
	elegir("chart.errors.percent")
	aplicar(Grafico{Analisis: aspecto.Analisis{Trend: "linear", Errors: "percent"}, SeriesAnalysis: []*aspecto.Analisis{nil, {Trend: "exp", Errors: "percent"}}})

	// Igual que las demás, deja de llevar las suyas.
	abrir()
	elegir("chart.trend.linear")
	aplicar(Grafico{Analisis: aspecto.Analisis{Trend: "linear", Errors: "percent"}})
}

// TestLosNumerosDeUnGraficoVanEnElIdioma: los del eje y los de la ecuación, con su coma o su punto.
func TestLosNumerosDeUnGraficoVanEnElIdioma(t *testing.T) {
	const libro = `{"active":0,"sheets":[{"name":"H","cells":{"A1":"V","A2":"10000.5","A3":"20000.25","A4":"40000"},` +
		`"charts":[{"id":"g","type":"line","range":"A1:A4","labels":true,"trend":"linear","trendEq":true}]}]}`
	for idioma, quiero := range map[string][]string{"es": {"10.000,5", "20.000,25"}, "en": {"10,000.5", "20,000.25"}, "de": {"10.000,5", "20.000,25"}} {
		enIdioma(t, idioma)
		c := lienzoDePrueba()
		if !c.Cargar(libro) {
			t.Fatal("no se abrió el libro")
		}
		tj := nuevaTarjetaGrafico(c, "g")
		g, _ := tj.grafico()
		textos := mapear(tj.vista(g).Escena.Marcas, func(m marca) string { return m.Text })
		for _, q := range quiero {
			if !slices.Contains(textos, q) {
				t.Errorf("%s: falta «%s» en %q", idioma, q, textos)
			}
		}
		if i := slices.IndexFunc(textos, func(s string) bool { return strings.HasPrefix(s, "y = ") }); i < 0 || strings.Contains(textos[i], ",") != (idioma != "en") {
			t.Errorf("%s: la ecuación no lleva su coma: %q", idioma, textos)
		}
	}
}

// TestElEditorDaElEjeSecundarioLoProlongadoYLosRangosDeError: con lo que cambia el botón de aplicar.
func TestElEditorDaElEjeSecundarioLoProlongadoYLosRangosDeError(t *testing.T) {
	conModo(t, "claro")
	c := lienzoDePrueba()
	if !c.Cargar(libroManejo) {
		t.Fatal("no se abrió el libro")
	}
	g := Grafico{Type: "line", Range: "A1:C4", SecondaryAxis: []int{1}, Analisis: aspecto.Analisis{Trend: "linear", TrendForward: 2.5, Errors: "custom", ErrorPlus: "D2:D4"}}
	ed := nuevoEditorGrafico(c, g, []string{"Neto", "Bruto"}, func(map[string]any) {}, func() {})
	comprobar := func(cuando string, quiero map[string]any) {
		t.Helper()
		p, ok := ed.parche()
		if !ok {
			t.Fatalf("%s: no se puede aplicar", cuando)
		}
		for k, v := range quiero {
			if p[k] != v {
				t.Errorf("%s: %s = %v; debe ser %v", cuando, k, p[k], v)
			}
		}
	}
	ed.e.secMinimo, ed.e.secLogaritmica = "1", true
	comprobar("con eje secundario", map[string]any{
		"secMin": 1.0, "secMax": nil, "secLog": true, "trendForward": 2.5, "trendBackward": nil,
		"errors": "custom", "errorValue": nil, "errorPlus": "D2:D4", "errorMinus": nil, "errorsX": nil,
	})
	x := controlesDe(ed)
	i := slices.IndexFunc(x.entradas, func(e *ui.Entrada) bool { return e.Texto() == "D2:D4" })
	if i < 0 {
		t.Fatal("el rango de los errores no está a la vista")
	}
	x.entradas[i].PonerTexto("Z")
	if _, ok := ed.parche(); ok || !x.entradas[i].Invalida {
		t.Error("un rango que no se entiende se avisa y no se aplica")
	}
	x.entradas[i].PonerTexto("")
	if _, ok := ed.parche(); ok {
		t.Error("sin ningún rango no se aplica")
	}
	x.entradas[i].PonerTexto("D2:E4")
	comprobar("con otro rango", map[string]any{"errorPlus": "D2:E4"})
	ed.e.tipo, ed.e.secundario = "scatter", nil
	ed.e.erroresX = edicionErrores{tipo: "fixed", cantidad: "0,5"}
	ed.rehacer()
	comprobar("en dispersión", map[string]any{"secMin": nil, "secLog": false, "errorsX": "fixed", "errorXValue": 0.5, "errorXPlus": nil})
}
