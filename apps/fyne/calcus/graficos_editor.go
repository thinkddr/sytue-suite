// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"image/color"
	"maps"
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
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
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
var tiposEditor = mapear(aspecto.TiposGrafico, func(x struct{ Valor, Clave string }) string { return x.Valor })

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
	lineas, secundario, totales              []int
	intervalos                               string
	porcentual, logaritmica                  bool
	minimo, maximo, huecos                   string
	secMinimo, secMaximo                     string // los del eje secundario
	secLogaritmica                           bool
	edicionAnalisis                                                  // las de todo el gráfico
	suyas                                    map[int]edicionAnalisis // las de las series que llevan otras
	para                                     int                     // de quién se editan: 0, de todas; n, de la serie n-1
	dinamica                                 string                  // la tabla de un gráfico dinámico
	antes                                    string                  // `rango` al abrir
	deAntes                                  [2]string               // y su rango y su hoja
}

// edicionAnalisis son la tendencia y las barras de error como se editan: las del gráfico o las de una
// serie.
type edicionAnalisis struct {
	tendencia, periodo, grado string
	ecuacion                  bool
	delante, atras            string // lo que se prolonga
	errores, erroresX         edicionErrores
}

func edicionDe(a aspecto.Analisis) edicionAnalisis {
	return edicionAnalisis{
		tendencia: a.Trend, periodo: strconv.Itoa(max(aspecto.MinPeriodo, a.TrendPeriod)),
		grado: strconv.Itoa(max(aspecto.MinGrado, a.TrendOrder)), ecuacion: a.TrendEq,
		delante: numeroEditable(siHay(a.TrendForward)), atras: numeroEditable(siHay(a.TrendBackward)),
		errores:  edicionErrores{a.Errors, numeroEditable(a.ErrorValue), a.ErrorPlus, a.ErrorMinus},
		erroresX: edicionErrores{a.ErrorsX, numeroEditable(a.ErrorXValue), a.ErrorXPlus, a.ErrorXMinus},
	}
}

// elegidas son la tendencia y las barras de error que se están editando.
func (e *estadoEditor) elegidas() edicionAnalisis {
	if suya, ok := e.suyas[e.para-1]; ok {
		return suya
	}
	return e.edicionAnalisis
}

// cambiar las cambia a quien esté elegido; si son todas, también a las que llevan las suyas.
func (e *estadoEditor) cambiar(poner func(a *edicionAnalisis)) {
	if e.para > 0 {
		suya := e.elegidas()
		poner(&suya)
		e.suyas[e.para-1] = suya
		return
	}
	poner(&e.edicionAnalisis)
	for k, suya := range e.suyas {
		poner(&suya)
		e.suyas[k] = suya
	}
}

// edicionErrores son unas barras de error como se editan: su cantidad y los rangos de sus valores
// propios.
type edicionErrores struct{ tipo, cantidad, mas, menos string }

type editorGrafico struct {
	widget.BaseWidget
	lz       *Lienzo
	series   []string
	e        *estadoEditor
	aplicar  func(map[string]any)
	cancelar func()
	// apagarAplicar pone el botón de aplicar según valga o no lo escrito, sin rehacer los campos.
	apagarAplicar func()
	cuerpo        *fyne.Container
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
		tipo: g.Type, titulo: g.Title, rango: formula.PrefijoHoja(g.Sheet) + g.Range, leyenda: leyenda, ejeX: g.XTitle, ejeY: g.YTitle,
		porFilas: g.ByRow, apilado: g.Stacked, etiquetas: g.Labels, reticula: g.Grid == nil || *g.Grid,
		colores: slices.Clone(g.Colors), lineas: slices.Clone(g.LineSeries), secundario: slices.Clone(g.SecondaryAxis),
		porcentual: g.Percent, huecos: g.Blanks,
		minimo: numeroEditable(g.Min), maximo: numeroEditable(g.Max), logaritmica: g.Log,
		secMinimo: numeroEditable(g.SecMin), secMaximo: numeroEditable(g.SecMax), secLogaritmica: g.SecLog,
		edicionAnalisis: edicionDe(g.Analisis), suyas: map[int]edicionAnalisis{},
		totales: slices.Clone(g.Totals), dinamica: g.Pivot,
	}}
	for k, a := range slices.Backward(g.SeriesAnalysis) {
		if a == nil {
			continue
		}
		ed.e.suyas[k] = edicionDe(*a)
		if k < len(series) {
			ed.e.para = k + 1 // si alguna lleva las suyas, se abre por ella
		}
	}
	if g.Bins > 0 {
		ed.e.intervalos = strconv.Itoa(g.Bins)
	}
	ed.e.antes, ed.e.deAntes = ed.e.rango, [2]string{g.Range, g.Sheet}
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

// origen es el rango y la hoja de los datos, o false si no valen. El de siempre vale aunque
// su hoja ya no esté: se puede cambiar lo demás.
func (ed *editorGrafico) origen() (rango, hoja string, ok bool) {
	if ed.e.rango == ed.e.antes && rangoValido(ed.e.deAntes[0]) {
		return ed.e.deAntes[0], ed.e.deAntes[1], true
	}
	return origenGrafico(ed.e.rango, ed.lz.Libro.Hojas(), ed.lz.Libro.Hoja())
}

// rangoDeErrores es el de unas barras de error, que es de la hoja de los datos.
func (ed *editorGrafico) rangoDeErrores(texto string) (string, bool) {
	_, hoja, _ := ed.origen()
	if hoja == "" {
		hoja = ed.lz.Libro.Hoja()
	}
	rango, otra, ok := origenGrafico(texto, ed.lz.Libro.Hojas(), hoja)
	return rango, ok && otra == ""
}

// erroresValen dice si se entienden sus rangos: hace falta el de uno de los dos lados.
func (ed *editorGrafico) erroresValen(e edicionErrores) bool {
	if e.tipo != "custom" {
		return true
	}
	alguno := false
	for _, x := range []string{e.mas, e.menos} {
		if strings.TrimSpace(x) == "" {
			continue
		}
		if _, ok := ed.rangoDeErrores(x); !ok {
			return false
		}
		alguno = true
	}
	return alguno
}

// vale dice si se puede aplicar.
func (ed *editorGrafico) vale() bool {
	malas := func(a edicionAnalisis) bool {
		return ed.e.conTendencia() && !ed.erroresValen(a.errores) || ed.e.tipo == "scatter" && !ed.erroresValen(a.erroresX)
	}
	_, _, ok := ed.origen()
	return ok && !malas(ed.e.edicionAnalisis) && !slices.ContainsFunc(slices.Collect(maps.Values(ed.e.suyas)), malas)
}

// parche es lo que manda `apply`.
func (ed *editorGrafico) parche() (map[string]any, bool) {
	e := ed.e
	rango, hoja, _ := ed.origen()
	if !ed.vale() {
		return nil, false
	}
	p := map[string]any{
		"type": e.tipo, "title": strings.TrimSpace(e.titulo), "range": rango, "sheet": hoja,
		"byRow": e.porFilas, "stacked": aspecto.Apilable(e.tipo) && e.apilado, "legend": e.leyenda,
		"labels": e.etiquetas, "grid": e.reticula, "xTitle": "", "yTitle": "", "colors": aAny(e.colores),
		"lineSeries": []any{}, "secondaryAxis": []any{},
		"totals": aAny(e.totales), "bins": nil,
		"percent": aspecto.Apilable(e.tipo) && e.apilado && e.porcentual, "min": nil, "max": nil, "log": false,
		"secMin": nil, "secMax": nil, "secLog": false,
	}
	if ed.conSecundario() {
		p["secMin"], p["secMax"], p["secLog"] = numeroOpcional(e.secMinimo), numeroOpcional(e.secMaximo), e.secLogaritmica
	}
	if e.conLimites() {
		p["min"], p["max"], p["log"] = numeroOpcional(e.minimo), numeroOpcional(e.maximo), e.logaritmica
	}
	if n, err := strconv.ParseFloat(strings.TrimSpace(e.intervalos), 64); err == nil {
		p["bins"] = n
	}
	maps.Copy(p, ed.analisis(e.edicionAnalisis))
	p["seriesAnalysis"] = ed.analisisPorSerie()
	p["blanks"] = nil
	if aspecto.AdmiteHuecos(e.tipo) && e.huecos != "" {
		p["blanks"] = e.huecos
	}
	if aspecto.ConEjes(e.tipo) {
		p["xTitle"], p["yTitle"] = strings.TrimSpace(e.ejeX), strings.TrimSpace(e.ejeY)
	}
	if e.tipo == "combo" {
		p["lineSeries"] = aAny(e.lineas)
	}
	if aspecto.EsCartesiano(e.tipo) && !e.apilado {
		p["secondaryAxis"] = aAny(e.secundario)
	}
	return p, true
}

// analisisPorSerie son las de las series que llevan otras que las del gráfico; nil si ninguna.
func (ed *editorGrafico) analisisPorSerie() any {
	if !ed.e.conTendencia() {
		return nil
	}
	todas := ed.analisis(ed.e.edicionAnalisis)
	var out []any
	for _, k := range slices.Sorted(maps.Keys(ed.e.suyas)) {
		if suya := ed.analisis(ed.e.suyas[k]); !maps.Equal(suya, todas) {
			out = append(out, make([]any, k-len(out)+1)...)
			out[k] = suya
		}
	}
	if out == nil {
		return nil
	}
	return out
}

// analisis son la tendencia y las barras de error tal y como se guardan.
func (ed *editorGrafico) analisis(e edicionAnalisis) map[string]any {
	p := map[string]any{}
	for _, k := range []string{"trend", "trendPeriod", "trendOrder", "trendEq", "trendForward", "trendBackward"} {
		p[k] = nil
	}
	barras := func(si bool, b edicionErrores, tipo, cantidad, mas, menos string) {
		p[tipo], p[cantidad], p[mas], p[menos] = nil, nil, nil, nil
		if !si || b.tipo == "" {
			return
		}
		p[tipo] = b.tipo
		if aspecto.ConCantidad(b.tipo) {
			p[cantidad] = numeroOpcional(b.cantidad)
		}
		if b.tipo == "custom" {
			for clave, texto := range map[string]string{mas: b.mas, menos: b.menos} {
				if r, ok := ed.rangoDeErrores(texto); ok {
					p[clave] = r
				}
			}
		}
	}
	barras(ed.e.conTendencia(), e.errores, "errors", "errorValue", "errorPlus", "errorMinus")
	barras(ed.e.tipo == "scatter", e.erroresX, "errorsX", "errorXValue", "errorXPlus", "errorXMinus")
	if !ed.e.conTendencia() || e.tendencia == "" {
		return p
	}
	p["trend"], p["trendEq"] = e.tendencia, e.ecuacion
	switch e.tendencia {
	case "avg":
		p["trendPeriod"] = numeroOpcional(e.periodo)
	case "poly":
		p["trendOrder"] = numeroOpcional(e.grado)
	}
	if e.tendencia != "avg" {
		p["trendForward"], p["trendBackward"] = numeroOpcional(e.delante), numeroOpcional(e.atras)
	}
	return p
}

// siHay es un número que, si es cero, falta.
func siHay(n float64) *float64 {
	if n == 0 {
		return nil
	}
	return &n
}

// conSecundario dice si hay eje secundario: con series a los dos lados y sin apilar.
func (ed *editorGrafico) conSecundario() bool {
	e := ed.e
	n := len(e.secundario)
	return aspecto.EsCartesiano(e.tipo) && (!e.apilado || !aspecto.Apilable(e.tipo)) && n > 0 && n < len(ed.series)
}

// numeroEditable y numeroOpcional son un número que puede faltar, como se teclea y como se
// guarda; nil si no se entiende.
func numeroEditable(n *float64) string {
	if n == nil {
		return ""
	}
	return strings.Replace(formula.FormatNumber(*n), ".", region.Decimal, 1)
}

func numeroOpcional(s string) any {
	if n, ok := numeroEstricto(s); ok {
		return n
	}
	return nil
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
	return aspecto.AdmiteTendencia(e.tipo, aspecto.Apilable(e.tipo) && e.apilado)
}

// conLimites dice si se le pueden poner los límites del eje y la escala logarítmica.
func (e *estadoEditor) conLimites() bool {
	return Grafico{Type: e.tipo, Stacked: e.apilado, Percent: e.porcentual}.AdmiteLimites()
}

// aPares pone dos campos en la misma fila, o el primero solo si no hay más.
func aPares(campos ...fyne.CanvasObject) fyne.CanvasObject {
	if len(campos) == 1 {
		return campos[0]
	}
	return container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2}, campos...)
}

// rehacer vuelve a montar los campos: el tipo decide cuáles se ven.
//
//nolint:gocyclo // un caso por campo que aparece según el tipo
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
	// numero marca en rojo lo que no se entiende, que no se guarda.
	numero := func(valor, marca string, poner func(string)) *ui.Entrada {
		var en *ui.Entrada
		en = entrada(valor, marca, func(s string) {
			poner(s)
			if _, ok := numeroEstricto(s); en.Invalida == (ok || strings.TrimSpace(s) == "") {
				en.Invalida = !en.Invalida
				en.Refresh()
			}
		})
		return en
	}
	casilla := func(clave string, valor bool, poner func(bool)) fyne.CanvasObject {
		c := ui.NuevaCasilla(t(clave), poner)
		c.Marcada = valor
		return c
	}

	tipos, origen := tiposEditor, e.rango
	if e.dinamica != "" {
		tipos, origen = aspecto.TiposGraficoDinamico, e.dinamica
	}
	rotulos := mapear(tipos, func(tp string) string { return t("chart.type." + tp) })
	tipo := ui.NuevoSelector(rotulos, func(i int) { e.tipo = tipos[i]; ed.rehacer() }).Con(ui.CampoSM)
	tipo.Elegida = max(0, slices.Index(tipos, e.tipo))
	titulo := entrada(e.titulo, ed.lz.t("chart.defaultTitle", i18n.Vars{"type": t("chart.type." + e.tipo), "range": origen}),
		func(s string) { e.titulo = s })
	rango := entrada(e.rango, "", func(s string) {
		_, _, antes := ed.origen()
		e.rango = s
		if _, _, ahora := ed.origen(); ahora != antes {
			ed.rehacer() // el rango inválido se marca y el botón se apaga
		}
	})
	_, _, valido := ed.origen()
	rango.Invalida = !valido
	rango.AlTeclear = alIntro(func() {
		if p, ok := ed.parche(); ok {
			ed.aplicar(p)
		}
	})
	filas := []fyne.CanvasObject{campo("chart.field.type", tipo), campo("chart.field.title", titulo)}
	if e.dinamica != "" {
		filas = append(filas, ui.NuevoParrafoConTinta(ed.lz.t("chart.fromPivot", i18n.Vars{"name": e.dinamica}), tema.TextoXS, ui.Normal, colorDe(apagado)))
	} else {
		filas = append(filas, campo("chart.field.range", rango), casilla("chart.byRow", e.porFilas, func(si bool) { e.porFilas = si }))
	}
	if aspecto.ConEjes(e.tipo) {
		filas = append(filas, container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2},
			campo("chart.xTitle", entrada(e.ejeX, "", func(s string) { e.ejeX = s })),
			campo("chart.yTitle", entrada(e.ejeY, "", func(s string) { e.ejeY = s }))))
	}
	filas = append(filas, campo("chart.legend", ed.selectorLeyenda()))
	opciones := []fyne.CanvasObject{casilla("chart.labels", e.etiquetas, func(si bool) { e.etiquetas = si })}
	if aspecto.ConEjes(e.tipo) {
		opciones = append(opciones, casilla("chart.grid", e.reticula, func(si bool) { e.reticula = si }))
	}
	if aspecto.Apilable(e.tipo) {
		opciones = append(opciones, casilla("chart.stacked", e.apilado, func(si bool) { e.apilado = si; ed.rehacer() }))
		if e.apilado {
			opciones = append(opciones, casilla("chart.percent", e.porcentual, func(si bool) { e.porcentual = si; ed.rehacer() }))
		}
	}
	if e.conLimites() {
		opciones = append(opciones, casilla("chart.axis.log", e.logaritmica, func(si bool) { e.logaritmica = si }))
	}
	filas = append(filas, container.New(ui.Columna{Hueco: tema.Espacio(1)}, opciones...))
	if e.conLimites() {
		filas = append(filas, aPares(
			campo("chart.axis.min", numero(e.minimo, t("chart.series.auto"), func(s string) { e.minimo = s })),
			campo("chart.axis.max", numero(e.maximo, t("chart.series.auto"), func(s string) { e.maximo = s }))))
	}
	if ed.conSecundario() {
		filas = append(filas, aPares(
			campo("chart.axis2.min", numero(e.secMinimo, t("chart.series.auto"), func(s string) { e.secMinimo = s })),
			campo("chart.axis2.max", numero(e.secMaximo, t("chart.series.auto"), func(s string) { e.secMaximo = s }))),
			casilla("chart.axis2.log", e.secLogaritmica, func(si bool) { e.secLogaritmica = si }))
	}
	switch e.tipo {
	case "histogram":
		filas = append(filas, campo("chart.bins", entrada(e.intervalos, t("chart.series.auto"), func(s string) { e.intervalos = s })))
	case "waterfall":
		filas = append(filas, ed.listaTotales())
	}
	if e.conTendencia() {
		if len(ed.series) > 1 {
			filas = append(filas, campo("chart.analysis.series", ed.selectorSerie()))
		}
		filas = append(filas, ed.camposTendencia(campo, numero, casilla)...)
		filas = append(filas, ed.camposErrores("chart.errors", func(a *edicionAnalisis) *edicionErrores { return &a.errores }, campo, numero)...)
	}
	if e.tipo == "scatter" {
		filas = append(filas, ed.camposErrores("chart.errorsX", func(a *edicionAnalisis) *edicionErrores { return &a.erroresX }, campo, numero)...)
	}
	if aspecto.AdmiteHuecos(e.tipo) {
		filas = append(filas, campo("chart.blanks",
			ed.selector("chart.blanks.", "zero", aspecto.Huecos, e.huecos, func(x string) { e.huecos = x })))
	}
	if len(ed.series) > 0 {
		filas = append(filas, ed.listaSeries())
	}
	aplicar := botonPop(t("action.apply"), false, func() {
		if p, ok := ed.parche(); ok {
			ed.aplicar(p)
		}
	})
	aplicar.Inerte = !ed.vale()
	ed.apagarAplicar = func() {
		aplicar.Inerte = !ed.vale()
		aplicar.Refresh()
	}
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

// selector es la lista de esos valores, con `ninguno` delante, que es no elegir.
func (ed *editorGrafico) selector(prefijo, ninguno string, valores []string, elegido string, elegir func(string)) fyne.CanvasObject {
	claves := append([]string{ninguno}, valores...)
	s := ui.NuevoSelector(mapear(claves, func(x string) string { return ed.lz.t(prefijo+x, nil) }), func(i int) {
		elegir(append([]string{""}, valores...)[i])
		ed.rehacer()
	}).Con(ui.CampoSM)
	s.Elegida = slices.Index(valores, elegido) + 1
	return s
}

// selectorLeyenda es dónde va la leyenda.
func (ed *editorGrafico) selectorLeyenda() *ui.Selector {
	rotulos, elegida := make([]string, len(leyendasEditor)), 0
	for i, l := range leyendasEditor {
		rotulos[i] = ed.lz.t(l.Clave, nil)
		if l.Valor == ed.e.leyenda {
			elegida = i
		}
	}
	s := ui.NuevoSelector(rotulos, func(i int) { ed.e.leyenda = leyendasEditor[i].Valor }).Con(ui.CampoSM)
	s.Elegida = elegida
	return s
}

// selectorSerie es de qué serie son la tendencia y las barras de error que se editan.
func (ed *editorGrafico) selectorSerie() *ui.Selector {
	rotulos := append(make([]string, 0, 1+len(ed.series)), ed.lz.t("chart.analysis.all", nil))
	for k, n := range ed.series {
		rotulos = append(rotulos, cmp.Or(n, strconv.Itoa(k+1)))
	}
	s := ui.NuevoSelector(rotulos, func(i int) {
		ed.e.para = i
		ed.rehacer()
	}).Con(ui.CampoSM)
	s.Elegida = ed.e.para
	return s
}

// camposTendencia son la línea de tendencia.
func (ed *editorGrafico) camposTendencia(
	campo func(string, fyne.CanvasObject) fyne.CanvasObject,
	numero func(valor, marca string, poner func(string)) *ui.Entrada,
	casilla func(clave string, valor bool, poner func(bool)) fyne.CanvasObject,
) []fyne.CanvasObject {
	e := ed.e.elegidas()
	texto := func(cual func(a *edicionAnalisis) *string) func(string) {
		return func(s string) { ed.e.cambiar(func(a *edicionAnalisis) { *cual(a) = s }) }
	}
	tendencia := []fyne.CanvasObject{campo("chart.trend",
		ed.selector("chart.trend.", "none", aspecto.Tendencias, e.tendencia, texto(func(a *edicionAnalisis) *string { return &a.tendencia })))}
	switch e.tendencia {
	case "avg":
		tendencia = append(tendencia, campo("chart.trend.period", numero(e.periodo, "", texto(func(a *edicionAnalisis) *string { return &a.periodo }))))
	case "poly":
		tendencia = append(tendencia, campo("chart.trend.order", numero(e.grado, "", texto(func(a *edicionAnalisis) *string { return &a.grado }))))
	}
	filas := []fyne.CanvasObject{aPares(tendencia...)}
	if e.tendencia != "" && e.tendencia != "avg" {
		filas = append(filas, aPares(
			campo("chart.trend.forward", numero(e.delante, "0", texto(func(a *edicionAnalisis) *string { return &a.delante }))),
			campo("chart.trend.backward", numero(e.atras, "0", texto(func(a *edicionAnalisis) *string { return &a.atras })))),
			casilla("chart.trend.eq", e.ecuacion, func(si bool) { ed.e.cambiar(func(a *edicionAnalisis) { a.ecuacion = si }) }))
	}
	return filas
}

// camposErrores son unas barras de error: las de pie o las horizontales.
func (ed *editorGrafico) camposErrores(clave string, cuales func(a *edicionAnalisis) *edicionErrores,
	campo func(string, fyne.CanvasObject) fyne.CanvasObject,
	numero func(valor, marca string, poner func(string)) *ui.Entrada,
) []fyne.CanvasObject {
	elegidas := ed.e.elegidas()
	b := *cuales(&elegidas)
	cambiar := func(poner func(b *edicionErrores)) {
		ed.e.cambiar(func(a *edicionAnalisis) { poner(cuales(a)) })
	}
	errores := []fyne.CanvasObject{campo(clave,
		ed.selector("chart.errors.", "none", aspecto.Errores, b.tipo, func(x string) {
			cambiar(func(b *edicionErrores) { b.tipo, b.cantidad = x, "" }) // la cantidad de una no vale para otra
		}))}
	if aspecto.ConCantidad(b.tipo) {
		porDefecto := aspecto.ErrorPorDefecto(b.tipo)
		errores = append(errores, campo("chart.errors.amount",
			numero(b.cantidad, numeroEditable(&porDefecto), func(s string) { cambiar(func(b *edicionErrores) { b.cantidad = s }) })))
	}
	pares := aPares(errores...)
	if b.tipo != "custom" {
		return []fyne.CanvasObject{pares}
	}
	rango := func(cual func(b *edicionErrores) *string) fyne.CanvasObject {
		en := ui.NuevaEntrada("D2:D7").Con(ui.CampoSM)
		valor := *cual(&b)
		en.PonerTexto(valor)
		malo := func(s string) bool { _, ok := ed.rangoDeErrores(s); return !ok && strings.TrimSpace(s) != "" }
		en.Invalida = malo(valor)
		en.AlCambiar(func(s string) {
			antes := ed.vale()
			cambiar(func(b *edicionErrores) { *cual(b) = s })
			if en.Invalida != malo(s) {
				en.Invalida = !en.Invalida
				en.Refresh()
			}
			if ed.vale() != antes {
				ed.apagarAplicar()
			}
		})
		return en
	}
	return []fyne.CanvasObject{pares, aPares(
		campo("chart.errors.plus", rango(func(b *edicionErrores) *string { return &b.mas })),
		campo("chart.errors.minus", rango(func(b *edicionErrores) *string { return &b.menos })))}
}

// rotuloEditor es el `text-2xs` de cada campo y de la cabecera de las series: la tinta
// apagada del gráfico, `style={{ color: MUTED }}`.
func rotuloEditor(texto string) *ui.Parrafo {
	return ui.NuevoParrafoConTinta(texto, tema.Texto2XS, ui.Normal, colorDe(apagado))
}

// alternar pone o quita `k` de la lista, que va en orden.
func alternar(s *[]int, k int) func(bool) {
	return func(si bool) {
		*s = slices.DeleteFunc(*s, func(x int) bool { return x == k })
		if si {
			*s = append(*s, k)
			slices.Sort(*s)
		}
	}
}

// listaTotales son las categorías de una cascada: se marca cuáles son un total. Con muchas,
// la lista se desplaza (`max-h-28 overflow-y-auto`).
func (ed *editorGrafico) listaTotales() fyne.CanvasObject {
	const altoLista = 112
	var filas []fyne.CanvasObject
	if rango, hoja, ok := ed.origen(); ok {
		r, _ := formula.ParseRangeRef(rango)
		get, ver := ed.lz.Libro.lecturaDe(hoja)
		d := aspecto.ExtraerDatos(r, get, ed.e.porFilas, ver)
		for i, n := range d.Rotulos[:min(len(d.Rotulos), 100)] {
			if n == "" {
				n = strconv.Itoa(i + 1)
			}
			c := ui.NuevaCasilla(n, alternar(&ed.e.totales, i))
			c.Marcada = slices.Contains(ed.e.totales, i)
			filas = append(filas, c)
		}
	}
	var lista fyne.CanvasObject = container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)
	if lista.MinSize().Height > altoLista {
		lista = container.New(ui.AltoFijo(altoLista), container.NewVScroll(lista))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, rotuloEditor(ed.lz.t("chart.totals", nil)), lista)
}

// listaSeries es la tabla de series: color, nombre y las dos casillas.
func (ed *editorGrafico) listaSeries() fyne.CanvasObject {
	e := ed.e
	t := func(clave string) string { return ed.lz.t(clave, nil) }
	conEje := aspecto.EsCartesiano(e.tipo)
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
	for k, nombre := range ed.series {
		col := aspecto.ColorSerie(Grafico{Type: e.tipo, Colors: e.colores}, k)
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
			c := ui.NuevaCasilla(ed.lz.t("chart.series.secondaryAxis.label", i18n.Vars{"name": nombre}), func(si bool) {
				antes := ed.conSecundario()
				alternar(&e.secundario, k)(si)
				if ed.conSecundario() != antes {
					ed.rehacer() // aparecen o se van sus límites
				}
			})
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
	objs := make([]fyne.CanvasObject, 0, 1+len(aspecto.ColoresSerie))
	objs = append(objs, ui.NuevaMuestraColor(colorDe(aspecto.ColorSerie(Grafico{Type: ed.e.tipo}, k)), ed.lz.t("chart.series.auto", nil), func() { elegir("") }))
	for _, hex := range aspecto.ColoresSerie {
		m := ui.NuevaMuestraColor(colorDe(hex), ed.lz.t("common.colorN", i18n.Vars{"c": hex}), func() { elegir(hex) })
		m.Elegida = k < len(ed.e.colores) && ed.e.colores[k] == hex
		objs = append(objs, m)
	}
	em = ui.MostrarEmergente(disparador, container.New(repartoColores(), objs...), rellenoPanel)
}
