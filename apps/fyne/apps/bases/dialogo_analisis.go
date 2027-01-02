// SPDX-License-Identifier: Apache-2.0
package bases

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/validation"
)

type panelAnalisis struct {
	f               *formGrafico
	campos, numeros []api.BasesField
	plan            planAnalisis
	tabla           bool
	inicio          int
	grupos          []filaAnalisis
	salida          *fyne.Container
	mensaje         string
}

func (a *panelAnalisis) iniciar() {
	a.numeros = nil
	for _, c := range a.campos {
		if efectivo(c).Kind == api.BasesKindNumber {
			a.numeros = append(a.numeros, c)
		}
	}
	a.plan = planAnalisis{x: a.campos[0], tramo: "exact", medida: "count", orden: "original", modo: "raw", filtro: "all", paso: 10, percentil: 90}
	if len(a.numeros) > 0 {
		a.plan.x, a.plan.y, a.plan.medida = a.numeros[0], a.numeros[min(1, len(a.numeros)-1)], "sum"
	}
	for _, c := range a.campos {
		if c.Kind == api.BasesKindSelect {
			a.plan.grupo = c
			break
		}
	}
	a.inicio, a.tabla, a.grupos, a.mensaje = 0, false, nil, ""
}

func (p *Pantalla) opcionesAnalisis() map[string][]opcion {
	t := p.t
	promedio, suma, meta, anterior := t("summary.calc.avg"), t("summary.calc.sum"), t("chart.target"), t("chart.prev")
	return map[string][]opcion{
		"comun": {
			{"count", t("chart.count")},
			{"filled", t("summary.calc.filled")},
			{"empty", t("view.op.empty")},
			{"coverage", t("summary.calc.filled") + " %"},
			{"distinct", t("report.calc.distinct")},
			{"unique", t("report.calc.distinct") + " %"},
			{"repeat", "N − " + t("report.calc.distinct")},
		},
		"numeros": {
			{"sum", suma},
			{"avg", promedio},
			{"min", t("summary.calc.min")},
			{"max", t("summary.calc.max")},
			{"median", t("chart.median")},
			{"mode", t("chart.mode")},
			{"range", t("chart.range")},
			{"variance", t("chart.variance") + " σ²"},
			{"sd", t("chart.deviation") + " σ"},
			{"cv", "CV %"},
			{"sem", "SE (" + promedio + ")"},
			{"rms", "RMS"},
			{"mad", "MAD"},
			{"iqr", "IQR (Q3 − Q1)"},
			{"percentile", "P (0–100)"},
			{"outliers", t("chart.outliers") + " · 1.5 IQR"},
			{"positive", "N > 0"},
			{"negative", "N < 0"},
			{"zero", "N = 0"},
			{"above", "N ≥ " + meta},
			{"below", "N < " + meta},
			{"rate", "% ≥ " + meta},
			{"first", "X₁"},
			{"last", "Xₙ"},
			{"change", "Δ (Xₙ − X₁)"},
			{"growth", "Δ % (Xₙ / X₁)"},
			{"trimmed", promedio + " (P10–P90)"},
			{"abs", suma + " |x|"},
		},
		"pares": {
			{"corr", "r (X, Y)"},
			{"r2", "R² (X, Y)"},
			{"cov", "Cov (X, Y)"},
			{"slope", "β (Y = α + βX)"},
			{"intercept", "α (Y = α + βX)"},
			{"weighted", "Σ(X × Y) / ΣY"},
			{"product", "Σ(X × Y)"},
			{"ratio", "ΣX / ΣY"},
			{"diff", "Σ(X − Y)"},
			{"mae", "MAE (X, Y)"},
			{"rmse", "RMSE (X, Y)"},
		},
		"grupo": {
			{"exact", t("view.none")},
			{"month", t("report.bucket.month")},
			{"quarter", t("report.bucket.quarter")},
			{"year", t("report.bucket.year")},
			{"bins", t("chart.range")},
			{"domain", "@ · " + t("field.kind.email")},
			{"host", t("field.kind.url")},
			{"length", t("field.kind.text") + " · N"},
			{"prefix", "ABC…"},
		},
		"orden": {
			{"original", t("view.none")},
			{"az", "A → Z"},
			{"za", "Z → A"},
			{"asc", t("view.asc")},
			{"desc", t("view.desc")},
			{"size", t("chart.count") + " ↓"},
		},
		"modo": {
			{"raw", t("view.none")},
			{"share", "% · " + t("report.total")},
			{"running", t("chart.running")},
			{"pareto", t("chart.running") + " %"},
			{"delta", "Δ · " + anterior},
			{"relative", "Δ % · " + anterior},
			{"moving", promedio + " (3)"},
			{"rank", "# · " + t("view.desc")},
			{"z", "Z (σ)"},
			{"index", "1 = 100"},
			{"target", "Δ · " + meta},
			{"attain", "% · " + meta},
			{"center", "Δ · " + promedio},
			{"normalize", "0 → 100"},
			{"abs", "|x|"},
		},
		"filtro": {
			{"all", t("view.none")},
			{"empty", t("view.op.empty")},
			{"filled", t("view.op.notempty")},
			{"gt", "> " + meta},
			{"lt", "< " + meta},
			{"eq", "= " + meta},
			{"mean", "> " + promedio},
			{"low", "< " + promedio},
			{"outliers", t("chart.outliers")},
			{"repeat", "N > 1"},
			{"single", "N = 1"},
		},
	}
}

func (a *panelAnalisis) controles(estrecho bool) fyne.CanvasObject {
	p := a.f.p
	t, o := p.t, p.opcionesAnalisis()
	plan := &a.plan
	var controles []fyne.CanvasObject
	cambio := func() { a.inicio = 0; a.mensaje = ""; a.grupos = nil; a.f.rehacer() }
	agregar := func(label string, c fyne.CanvasObject) {
		controles = append(controles, ui.GrupoCampo(label, false, c, "", ""))
	}
	selector := func(label string, items []opcion, actual string, fn func(string)) {
		nombres := make([]string, len(items))
		i := 0
		for k, x := range items {
			nombres[k] = x.etiqueta
			if x.id == actual {
				i = k
			}
		}
		s := ui.NuevoSelector(nombres, func(j int) { fn(items[j].id); cambio() })
		s.Rotulo, s.Elegida = label, i
		agregar(label, s)
	}
	campo := func(label string, cs []api.BasesField, c *api.BasesField, grupo bool) {
		var items []opcion
		if grupo {
			items = append(items, opcion{"", t("report.total")})
		}
		for _, x := range cs {
			items = append(items, opcion{x.ID, x.Name})
		}
		selector(label, items, c.ID, func(s string) {
			i := indiceDe(cs, s)
			if i < 0 {
				*c = api.BasesField{}
			} else {
				*c = cs[i]
			}
			if grupo {
				plan.tramo = "exact"
			}
			if efectivo(plan.x).Kind != api.BasesKindNumber && !slices.ContainsFunc(o["comun"], func(x opcion) bool { return x.id == plan.medida }) {
				plan.medida = "filled"
			}
		})
	}
	numero := func(label string, n *float64, minimo, maximo float64, entero bool) {
		agregar(label, a.entradaNumero(label, n, minimo, maximo, entero))
	}
	campo(t("view.groupBy"), a.campos, &plan.grupo, true)
	tramos := plan.tramos(o["grupo"])
	if len(tramos) > 1 {
		selector(t("report.group"), tramos, plan.tramo, func(s string) { plan.tramo = s })
	}
	if plan.tramo == "bins" || plan.tramo == "prefix" {
		numero(t("chart.range"), &plan.paso, 1, 1e9, true)
	}
	campo("X · "+t("report.well.field"), a.campos, &plan.x, false)
	medidas := o["comun"]
	if efectivo(plan.x).Kind == api.BasesKindNumber {
		medidas = slices.Concat(medidas, o["numeros"], o["pares"])
	}
	selector(t("chart.measure"), medidas, plan.medida, func(s string) { plan.medida = s })
	if slices.ContainsFunc(o["pares"], func(x opcion) bool { return x.id == plan.medida }) {
		campo("Y · "+t("report.well.field"), a.numeros, &plan.y, false)
	}
	if plan.medida == "percentile" {
		numero("P (0–100)", &plan.percentil, 0, 100, true)
	}
	selector(t("view.sort"), o["orden"], plan.orden, func(s string) { plan.orden = s })
	selector(t("field.formulaResult"), o["modo"], plan.modo, func(s string) { plan.modo = s })
	selector(t("view.filter"), o["filtro"], plan.filtro, func(s string) { plan.filtro = s })
	if slices.Contains([]string{"above", "below", "rate"}, plan.medida) || slices.Contains([]string{"gt", "lt", "eq"}, plan.filtro) || plan.modo == "target" || plan.modo == "attain" {
		numero(t("chart.target"), &plan.meta, -1e15, 1e15, false)
	}
	selector(t("report.limit"), []opcion{{"0", t("view.all")}, {"5", "5"}, {"10", "10"}, {"25", "25"}, {"50", "50"}, {"100", "100"}}, strconv.Itoa(plan.limite), func(s string) { plan.limite, _ = strconv.Atoi(s) })
	q := ui.NuevaEntrada("")
	q.Rotulo = t("grid.search")
	q.PonerTexto(plan.busca)
	q.AlCambiar(func(s string) { plan.busca = s; a.inicio = 0; a.mensaje = ""; a.pintar() })
	agregar(q.Rotulo, q)
	columnas := 2
	if estrecho {
		columnas = 1
	}
	a.salida = container.New(ui.Columna{Hueco: tema.Espacio(2)})
	a.pintar()
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(3)}, controles...), a.salida)
}

func (a *panelAnalisis) entradaNumero(label string, n *float64, minimo, maximo float64, entero bool) *ui.Entrada {
	t := a.f.p.t
	c := ui.NuevaEntrada("")
	c.Rotulo = label
	c.PonerTexto(textoDeValor(*n))
	c.AlCambiar(func(s string) {
		x, ok := leerNumero(strings.TrimSpace(s))
		if !ok || x < minimo || x > maximo || entero && math.Trunc(x) != x {
			a.salida.Objects = []fyne.CanvasObject{ui.NuevoRotulo(t("err.invalid"), tema.TextoSM, ui.Normal, "danger-text")}
			a.salida.Refresh()
			return
		}
		*n = x
		a.inicio = 0
		a.grupos = nil
		a.mensaje = ""
		a.pintar()
	})
	return c
}

func (plan planAnalisis) tramos(items []opcion) []opcion {
	return slices.DeleteFunc(slices.Clone(items), func(x opcion) bool {
		if x.id == "exact" {
			return false
		}
		switch efectivo(plan.grupo).Kind {
		case "date":
			return x.id != "month" && x.id != "year" && x.id != "quarter"
		case "number":
			return x.id != "bins"
		case "text":
			switch x.id {
			case "length", "prefix":
				return false
			case "domain":
				return plan.grupo.Kind != api.BasesKindEmail
			case "host":
				return plan.grupo.Kind != api.BasesKindURL
			}
		}
		return true
	})
}

func (a *panelAnalisis) cabecera() []string {
	p := a.f.p
	o, plan := p.opcionesAnalisis(), a.plan
	nombre := func(k string, opciones []opcion) string {
		for _, x := range opciones {
			if x.id == k {
				return x.etiqueta
			}
		}
		return ""
	}
	medida := nombre(plan.medida, slices.Concat(o["comun"], o["numeros"], o["pares"])) + " · " + plan.x.Name
	if nombre(plan.medida, o["pares"]) != "" {
		medida += " / " + plan.y.Name
	}
	if plan.medida == "percentile" {
		medida += " · P" + textoDeValor(plan.percentil)
	}
	modo := nombre(plan.modo, o["modo"])
	if plan.modo == "raw" {
		modo = p.t("field.formulaResult")
	}
	grupo := plan.grupo.Name
	if grupo == "" {
		grupo = p.t("report.total")
	}
	return []string{grupo, p.t("chart.count"), medida, modo}
}

func (a *panelAnalisis) exportacion(filas []filaAnalisis, formato string) ([]byte, error) {
	cab := a.cabecera()
	if formato == "json" {
		dato := func(x float64) any {
			if !validoAnalisis(x) {
				return nil
			}
			return x
		}
		rows := make([][]any, len(filas))
		for i, g := range filas {
			rows[i] = []any{g.nombre, g.n, dato(g.valor), dato(g.resultado)}
		}
		return json.MarshalIndent(map[string]any{"columns": cab, "partial": a.f.parcial, "records": len(a.f.registros), "rows": rows}, "", "  ")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	for i, s := range cab {
		cab[i] = validation.CSVSafe(s)
	}
	if err := w.Write(cab); err != nil {
		return nil, err
	}
	num := func(x float64) string {
		if !validoAnalisis(x) {
			return ""
		}
		return textoDeValor(x)
	}
	for _, g := range filas {
		if err := w.Write([]string{validation.CSVSafe(g.nombre), strconv.Itoa(g.n), num(g.valor), num(g.resultado)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func (a *panelAnalisis) guardar(filas []filaAnalisis, formato string) {
	p := a.f.p
	datos, err := a.exportacion(filas, formato)
	if err != nil {
		a.mensaje = p.t("err.generic")
		a.pintar()
		return
	}
	if formato == "copy" {
		a.mensaje = p.t("err.generic")
		if ui.Copiar(fyne.CurrentApp().Clipboard(), string(datos)) {
			a.mensaje = p.t("formlink.copied")
		}
		a.pintar()
		return
	}
	nombre := "analysis"
	if a.f.parcial {
		nombre += "-" + strconv.Itoa(len(a.f.registros))
	}
	p.fondo(func() {
		ruta, err := p.Guardar(nombre+"."+formato, bytes.NewReader(datos))
		enHilo(func() {
			if a.f.parado.Load() {
				return
			}
			a.mensaje = ruta
			if err != nil {
				a.mensaje = p.mensajeDeError(err)
			}
			a.pintar()
		})
	})
}

func (a *panelAnalisis) pintar() {
	f := a.f
	t := f.p.t
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if a.grupos == nil {
		a.grupos = a.plan.agrupar(f.registros, t)
	}
	filas := a.plan.presentar(a.grupos)
	if a.inicio >= len(filas) {
		a.inicio = 0
	}
	fin := min(a.inicio+25, len(filas))
	hijos := []fyne.CanvasObject{a.acciones(filas, fin)}
	linea := func(texto string) { hijos = append(hijos, ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v)) }
	if a.mensaje != "" {
		linea(a.mensaje)
	}
	if slices.Contains([]string{"multiselect", "link", "attachment"}, a.plan.grupo.Kind) {
		linea(t("chart.multi"))
	}
	if len(filas) == 0 {
		linea(t("grid.noMatches"))
	} else {
		linea(t("report.well.rows") + " · " + strconv.Itoa(a.inicio+1) + "–" + strconv.Itoa(fin) + " / " + strconv.Itoa(len(filas)) + " · " + t("report.total") + " " + strconv.Itoa(len(a.grupos)))
	}
	hijos = append(hijos, a.resultados(filas, fin)...)
	a.salida.Objects = hijos
	a.salida.Refresh()
	f.d.Refresh()
}

func (a *panelAnalisis) acciones(filas []filaAnalisis, fin int) fyne.CanvasObject {
	f := a.f
	p, t := f.p, f.p.t
	var botones []fyne.CanvasObject
	agregar := func(s string, fn func()) { botones = append(botones, botonSM(s, ui.Fantasma, fn)) }
	cambiar := "report.asTable"
	if a.tabla {
		cambiar = "chart.title"
	}
	agregar(t(cambiar), func() { a.tabla = !a.tabla; a.pintar() })
	agregar(t("report.clearSelection"), func() { a.iniciar(); f.rehacer() })
	if len(filas) > 0 {
		agregar(t("formlink.copy")+" CSV", func() { a.guardar(filas, "copy") })
		if p.Guardar != nil {
			for _, ext := range []string{"csv", "json"} {
				agregar(t("export."+ext), func() { a.guardar(filas, ext) })
			}
		}
	}
	if a.inicio > 0 {
		agregar(t("chart.prev"), func() { a.inicio -= 25; a.pintar() })
	}
	if fin < len(filas) {
		agregar(t("chart.next"), func() { a.inicio += 25; a.pintar() })
	}
	columnas := 3
	if p.tam.Width > 0 && p.tam.Width < ui.CorteSM {
		columnas = 1
	}
	return container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(1)}, botones...)
}

func (a *panelAnalisis) resultados(filas []filaAnalisis, fin int) []fyne.CanvasObject {
	p := a.f.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var hijos []fyne.CanvasObject
	linea := func(texto string) { hijos = append(hijos, ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v)) }
	var mayor float64
	for _, g := range filas {
		if validoAnalisis(g.resultado) {
			mayor = max(mayor, math.Abs(g.resultado))
		}
	}
	num := func(x float64) string {
		if !validoAnalisis(x) {
			return "—"
		}
		return i18n.FormatFixed(p.tr.Locale(), x, 4)
	}
	if a.tabla {
		linea(strings.Join(a.cabecera(), " · "))
	}
	for _, g := range filas[a.inicio:fin] {
		texto := g.nombre + " · " + strconv.Itoa(g.n) + " · "
		if a.tabla {
			linea(texto + num(g.valor) + " · " + num(g.resultado))
			continue
		}
		if a.plan.modo != "raw" {
			texto += num(g.valor) + " → "
		}
		linea(texto + num(g.resultado))
		if validoAnalisis(g.resultado) && mayor > 0 {
			color := "primary"
			if g.resultado < 0 {
				color = "danger-text"
			}
			r := canvas.NewRectangle(tema.Color(color, v))
			hijos = append(hijos, container.New(filaDeBarra{Parte: float32(math.Abs(g.resultado) / mayor)}, canvas.NewRectangle(tema.Color("bg-subtle", v)), r, canvas.NewRectangle(tema.Color("bg-subtle", v))))
		}
	}
	return hijos
}
