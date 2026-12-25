// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El editor del gráfico: `ChartEditor`
//
// Ocupa el cuerpo de la tarjeta al pulsar el ajuste: datos (tipo, título, rango y
// series por filas), ejes, leyenda, etiquetas, retícula y apilado, y por serie su
// color, si va como línea (combinado) y si va al eje secundario. Aplicar manda el
// parche; cancelar lo tira. `flex flex-col gap-2 p-2`.
//
// ponytail: los campos no crecen con el zoom de la rejilla (el resto de la tarjeta sí):
// son los widgets de formulario de la suite, que miden lo que dice su talla.
//
// Va dentro de `.sytue-papel`: los rótulos son la tinta apagada del gráfico (`MUTED`,
// fija) y los nombres de las series el `text` del papel, en los dos temas. Los campos,
// los selectores, las casillas y los botones son los de la suite, y van envueltos en los
// roles del papel (`ui.ConRoles` con `rolesDelPapel`): en oscuro eran controles oscuros
// sobre la tarjeta blanca, y en Chromium son blancos con la tinta marina. Lo que la clase
// no reasigna sigue al tema, igual que allí: la casilla nativa —gris #3b3b3b en oscuro, con
// `color-scheme: dark`—, su acento `primary`, el `danger` del rango malo y el aro de foco.

// El orden del selector de tipo es el de `TYPE_KEY` (Object.keys).
var tiposEditor = []string{"bar", "hbar", "line", "area", "combo", "pie", "donut", "scatter", "radar"}

// Las posiciones de la leyenda (`LEGEND_OPTIONS`).
var leyendasEditor = []struct{ Valor, Clave string }{
	{"bottom", "chart.legend.bottom"},
	{"top", "chart.legend.top"},
	{"right", "chart.legend.right"},
	{"none", "chart.legend.none"},
}

// estadoEditor es el `useState` del editor.
type estadoEditor struct {
	tipo, titulo, rango, leyenda, ejeX, ejeY string
	porFilas, apilado, etiquetas, reticula   bool
	colores                                  []string
	lineas, secundario                       []int
	tendencia, periodo                       string
}

type editorGrafico struct {
	widget.BaseWidget
	lz       *Lienzo
	series   []string
	e        *estadoEditor
	aplicar  func(map[string]any)
	cancelar func()
	cuerpo   *fyne.Container
	// papel envuelve el cuerpo con los roles del papel. Al rehacer se le refresca a él (con
	// el editor), para que los controles nuevos los lleven (ver ui.ConRoles).
	papel *container.ThemeOverride
	// listo dice que ya está montado: rehacerse al construirse NO debe repintar la
	// rejilla, que es quien lo está construyendo desde su Layout.
	listo bool
}

func nuevoEditorGrafico(lz *Lienzo, g Grafico, series []string, aplicar func(map[string]any), cancelar func()) *editorGrafico {
	leyenda := g.Legend
	if leyenda == "" {
		leyenda = "bottom"
	}
	ed := &editorGrafico{lz: lz, series: series, aplicar: aplicar, cancelar: cancelar, e: &estadoEditor{
		tipo: g.Type, titulo: g.Title, rango: g.Range, leyenda: leyenda, ejeX: g.XTitle, ejeY: g.YTitle,
		porFilas: g.ByRow, apilado: g.Stacked, etiquetas: g.Labels, reticula: g.Grid == nil || *g.Grid,
		colores: slices.Clone(g.Colors), lineas: slices.Clone(g.LineSeries), secundario: slices.Clone(g.SecondaryAxis),
		tendencia: g.Trend, periodo: strconv.Itoa(max(minPeriodo, g.TrendPeriod)),
	}}
	ed.cuerpo = container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(2)})
	ed.ExtendBaseWidget(ed)
	ed.rehacer()
	// Con los controles ya montados, que así toman los roles en el acto.
	ed.papel = ui.ConRoles(ed.cuerpo, rolesDelPapel)
	ed.listo = true
	return ed
}

func (ed *editorGrafico) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(ed.papel)
}

// rolesDelPapel son los roles de `.sytue-papel` (`rolesPapel`) para `ui.ConRoles`, con el
// convenio de `tema.Color`: los filetes ya compuestos sobre la superficie del papel
// (`colorPapel`) y el resto como los escribe la hoja (`papelCrudo`), la selección con su
// alfa. Son los mismos en los dos temas.
func rolesDelPapel(nombre string, _ tema.Variante) (color.NRGBA, bool) {
	if _, ok := rolesPapel[nombre]; !ok {
		return color.NRGBA{}, false
	}
	if strings.HasPrefix(nombre, "border") {
		return colorPapel(nombre), true
	}
	return papelCrudo(nombre), true
}

// parche es lo que manda `apply`.
func (ed *editorGrafico) parche() (map[string]any, bool) {
	e := ed.e
	if _, ok := formula.ParseRangeRef(e.rango); !ok {
		return nil, false
	}
	p := map[string]any{
		"type": e.tipo, "title": strings.TrimSpace(e.titulo), "range": strings.TrimSpace(e.rango),
		"byRow": e.porFilas, "stacked": Apilable(e.tipo) && e.apilado, "legend": e.leyenda,
		"labels": e.etiquetas, "grid": e.reticula, "xTitle": "", "yTitle": "", "colors": aAny(e.colores),
		"lineSeries": []any{}, "secondaryAxis": []any{}, "trend": nil, "trendPeriod": nil,
	}
	if e.conTendencia() && e.tendencia != "" {
		p["trend"] = e.tendencia
		if n, err := strconv.ParseFloat(strings.TrimSpace(e.periodo), 64); err == nil && e.tendencia == "avg" {
			p["trendPeriod"] = n
		}
	}
	if ConEjes(e.tipo) {
		p["xTitle"], p["yTitle"] = strings.TrimSpace(e.ejeX), strings.TrimSpace(e.ejeY)
	}
	if e.tipo == "combo" {
		p["lineSeries"] = aAny(e.lineas)
	}
	if esCartesiano(e.tipo) && !e.apilado {
		p["secondaryAxis"] = aAny(e.secundario)
	}
	return p, true
}

func aAny[T any](s []T) []any {
	out := make([]any, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}

// conTendencia dice si a lo elegido se le puede poner una línea de tendencia.
func (e *estadoEditor) conTendencia() bool {
	return admiteTendencia(e.tipo, Apilable(e.tipo) && e.apilado)
}

// rehacer vuelve a montar los campos: el tipo decide cuáles se ven.
func (ed *editorGrafico) rehacer() {
	e := ed.e
	t := func(clave string) string { return ed.lz.t(clave, nil) }
	campo := func(clave string, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, rotuloEditor(t(clave)), o)
	}
	entrada := func(valor, marca string, poner func(string)) *ui.Entrada {
		en := ui.NuevaEntrada(marca).Con(ui.CampoSM)
		en.PonerTexto(valor)
		en.AlCambiar(poner)
		return en
	}
	casilla := func(clave string, valor bool, poner func(bool)) fyne.CanvasObject {
		c := ui.NuevaCasilla(t(clave), poner)
		c.Marcada = valor
		return c
	}

	rotulos := make([]string, len(tiposEditor))
	elegido := 0
	for i, tp := range tiposEditor {
		rotulos[i] = t("chart.type." + tp)
		if tp == e.tipo {
			elegido = i
		}
	}
	tipo := ui.NuevoSelector(rotulos, func(i int) { e.tipo = tiposEditor[i]; ed.rehacer() }).Con(ui.CampoSM)
	tipo.Elegida = elegido
	titulo := entrada(e.titulo, ed.lz.t("chart.defaultTitle", i18n.Vars{"type": t("chart.type." + e.tipo), "range": e.rango}),
		func(s string) { e.titulo = s })
	rango := entrada(e.rango, "", func(s string) {
		_, antes := formula.ParseRangeRef(e.rango)
		e.rango = s
		if _, ahora := formula.ParseRangeRef(s); ahora != antes {
			ed.rehacer() // el rango inválido se marca y el botón se apaga
		}
	})
	_, valido := formula.ParseRangeRef(e.rango)
	rango.Invalida = !valido
	rango.AlTeclear = alIntro(func() {
		if p, ok := ed.parche(); ok {
			ed.aplicar(p)
		}
	})
	filas := []fyne.CanvasObject{
		campo("chart.field.type", tipo), campo("chart.field.title", titulo), campo("chart.field.range", rango),
		casilla("chart.byRow", e.porFilas, func(si bool) { e.porFilas = si }),
	}
	if ConEjes(e.tipo) {
		filas = append(filas, container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2},
			campo("chart.xTitle", entrada(e.ejeX, "", func(s string) { e.ejeX = s })),
			campo("chart.yTitle", entrada(e.ejeY, "", func(s string) { e.ejeY = s }))))
	}
	rotLey := make([]string, len(leyendasEditor))
	eleLey := 0
	for i, l := range leyendasEditor {
		rotLey[i] = t(l.Clave)
		if l.Valor == e.leyenda {
			eleLey = i
		}
	}
	leyenda := ui.NuevoSelector(rotLey, func(i int) { e.leyenda = leyendasEditor[i].Valor }).Con(ui.CampoSM)
	leyenda.Elegida = eleLey
	filas = append(filas, campo("chart.legend", leyenda))
	opciones := []fyne.CanvasObject{casilla("chart.labels", e.etiquetas, func(si bool) { e.etiquetas = si })}
	if ConEjes(e.tipo) {
		opciones = append(opciones, casilla("chart.grid", e.reticula, func(si bool) { e.reticula = si }))
	}
	if Apilable(e.tipo) {
		opciones = append(opciones, casilla("chart.stacked", e.apilado, func(si bool) { e.apilado = si; ed.rehacer() }))
	}
	filas = append(filas, container.New(ui.Columna{Hueco: tema.Espacio(1)}, opciones...))
	if e.conTendencia() {
		rotTend := append([]string{t("chart.trend.none")}, mapear(Tendencias, func(x string) string { return t("chart.trend." + x) })...)
		eleTend := slices.Index(Tendencias, e.tendencia) + 1 // sin ella, la primera
		tend := ui.NuevoSelector(rotTend, func(i int) {
			e.tendencia = ""
			if i > 0 {
				e.tendencia = Tendencias[i-1]
			}
			ed.rehacer()
		}).Con(ui.CampoSM)
		tend.Elegida = eleTend
		if e.tendencia == "avg" {
			filas = append(filas, container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2}, campo("chart.trend", tend),
				campo("chart.trend.period", entrada(e.periodo, "", func(s string) { e.periodo = s }))))
		} else {
			filas = append(filas, campo("chart.trend", tend))
		}
	}
	if len(ed.series) > 0 {
		filas = append(filas, ed.listaSeries())
	}
	aplicar := botonPop(t("action.apply"), false, func() {
		if p, ok := ed.parche(); ok {
			ed.aplicar(p)
		}
	})
	aplicar.Inerte = !valido
	cancelar := botonPop(t("action.cancel"), false, ed.cancelar)
	filas = append(filas, container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2}, aplicar, cancelar))

	ed.cuerpo.Objects = []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)}
	if !ed.listo {
		return
	}
	// Se refresca el editor y no el cuerpo: su renderer refresca el envoltorio de los roles,
	// que se los pone a los controles nuevos antes de repintarlos.
	ed.Refresh()
	// El editor cambia de alto: la tarjeta se rehace (ver `colocarFlotante`).
	ed.lz.refrescarTarjetas()
}

// rotuloEditor es el `text-2xs` de cada campo y de la cabecera de las series: la tinta
// apagada del gráfico, `style={{ color: MUTED }}`.
func rotuloEditor(texto string) *ui.Parrafo {
	return ui.NuevoParrafoConTinta(texto, tema.Texto2XS, ui.Normal, colorDe(apagado))
}

// listaSeries es la tabla de series: color, nombre y las dos casillas.
func (ed *editorGrafico) listaSeries() fyne.CanvasObject {
	e := ed.e
	t := func(clave string) string { return ed.lz.t(clave, nil) }
	conEje := esCartesiano(e.tipo)
	titulo := rotuloEditor(t("chart.series"))
	var der []fyne.CanvasObject
	if conEje && e.tipo == "combo" {
		der = append(der, rotuloEditor(t("chart.series.line")))
	}
	if conEje && !e.apilado {
		der = append(der, rotuloEditor(t("chart.series.secondaryAxis")))
	}
	lista := make([]fyne.CanvasObject, 0, 1+len(ed.series))
	lista = append(lista, entre(titulo, container.New(ui.Fila{Hueco: tema.Espacio(2)}, der...)))
	alternar := func(s *[]int, k int) func(bool) {
		return func(si bool) {
			*s = slices.DeleteFunc(*s, func(x int) bool { return x == k })
			if si {
				*s = append(*s, k)
				slices.Sort(*s)
			}
		}
	}
	for k, nombre := range ed.series {
		col := colorSerie(Grafico{Colors: e.colores}, k)
		muestra := ui.NuevaMuestraColor(colorDe(col), ed.lz.t("chart.series.color", i18n.Vars{"name": nombre}), nil)
		muestra.AlPulsar = func() { ed.elegirColor(k, muestra) }
		izq := container.New(fila{hueco: tema.Espacio(1.5), elastico: 1}, muestra,
			ui.NuevoParrafoConTinta(nombre, tema.TextoXS, ui.Normal, colorPapel("text")).Recortado(1))
		var marcas []fyne.CanvasObject
		if conEje && e.tipo == "combo" {
			c := ui.NuevaCasilla(ed.lz.t("chart.series.line.label", i18n.Vars{"name": nombre}), alternar(&e.lineas, k))
			c.Marcada, c.SinEtiqueta = slices.Contains(e.lineas, k), true
			marcas = append(marcas, container.New(enDiana{}, c))
		}
		if conEje && !e.apilado {
			c := ui.NuevaCasilla(ed.lz.t("chart.series.secondaryAxis.label", i18n.Vars{"name": nombre}), alternar(&e.secundario, k))
			c.Marcada, c.SinEtiqueta = slices.Contains(e.secundario, k), true
			marcas = append(marcas, container.New(enDiana{}, c))
		}
		lista = append(lista, container.New(fila{hueco: tema.Espacio(2), elastico: 0}, izq,
			container.New(ui.Fila{Hueco: tema.Espacio(2)}, marcas...)))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, lista...)
}

// enDiana le da 44 × 44 con el dedo a una casilla suelta, que mide 16: la fila lleva dos
// seguidas y sus dianas no pueden salirse una encima de la otra. Con el ratón, su medida.
type enDiana struct{}

func (enDiana) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(ui.SueloTactil(m.Width), ui.SueloTactil(m.Height))
}

func (enDiana) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.Position{})
	objs[0].Resize(t)
}

// repartoColores es la fila de muestras del emergente. Con el dedo cada una ocupa 44 y las
// ocho en fila no caben en un teléfono: van de cuatro en cuatro.
func repartoColores() fyne.Layout {
	hueco := tema.Espacio(1)
	if ui.EsTactil() {
		return ui.Flujo{Hueco: hueco, Ancho: 4*ui.SueloTactilBarra + 3*hueco}
	}
	return ui.Fila{Hueco: hueco}
}

// elegirColor abre las muestras de la paleta de series (y «automático») bajo la muestra.
//
// ponytail: la web usa un `<select>` nativo con «■» de cada color; aquí es un emergente
// con las muestras redondas de la suite, que se eligen igual y se ven mejor.
func (ed *editorGrafico) elegirColor(k int, disparador fyne.CanvasObject) {
	var em *ui.Emergente
	elegir := func(hex string) {
		for len(ed.e.colores) <= k {
			ed.e.colores = append(ed.e.colores, "")
		}
		ed.e.colores[k] = hex
		em.Cerrar()
		ed.rehacer()
	}
	objs := make([]fyne.CanvasObject, 0, 1+len(coloresSerie))
	objs = append(objs, ui.NuevaMuestraColor(colorDe(colorSerie(Grafico{}, k)), ed.lz.t("chart.series.auto", nil), func() { elegir("") }))
	for _, hex := range coloresSerie {
		m := ui.NuevaMuestraColor(colorDe(hex), ed.lz.t("common.colorN", i18n.Vars{"c": hex}), func() { elegir(hex) })
		m.Elegida = k < len(ed.e.colores) && ed.e.colores[k] == hex
		objs = append(objs, m)
	}
	em = ui.MostrarEmergente(disparador, container.New(repartoColores(), objs...), rellenoPanel)
}
