// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # La hoja de previsión
//
// Lo que calcula está en `apps/nucleo/formula/analisis/prevision.go`; aquí, la hoja nueva
// (`prevision-hoja.ts`) y su cuadro (`PrevisionHoja.tsx`).

// CmdPrevision lleva el JSON de analisis.OrdenPrevision; sin él, abre el cuadro.
const CmdPrevision editor.Comando = "forecast"

const anchoTablaPrevision = 132 // cabe «Límite superior» con el botón del filtro

// fallosPrevision son los avisos de lo que devuelve leerPrevision.
var fallosPrevision = map[string]string{
	"range": "sheet.consolidate.bad", "time": "sheet.forecast.badTime",
	"values": "sheet.forecast.badValues", "season": "sheet.forecast.badSeason",
}

// leerPrevision es la serie que dicen los dos rangos de la orden, con el formato de número de
// sus fechas y el de sus valores. `mal` es la clave de fallosPrevision.
func (l *Libro) leerPrevision(o analisis.OrdenPrevision) (s analisis.SeriePrevista, formatos [2]*FormatoNum, mal string) {
	l.sincronizarOcultas()
	var valores [2][]formula.Value
	var celdas [2][]Celda
	var hojas [2]string
	var rangos [2]analisis.RangoDeHoja
	maxC, maxF := 0, 0
	for i, texto := range []string{o.Time, o.Values} {
		x, ok := analisis.LeerRangoDeHoja(texto, l.Hoja(), l.Hojas())
		if !ok {
			return s, formatos, "range"
		}
		// Una columna entera llega hasta donde hay datos.
		c, f := l.motor.UsedRange(x.Hoja)
		rangos[i], hojas[i], maxC, maxF = x, x.Hoja, max(maxC, c), max(maxF, f)
	}
	for i, x := range rangos {
		for f := x.R1; f <= min(x.R2, maxF); f++ {
			for c := x.C1; c <= min(x.C2, maxC); c++ {
				valores[i] = append(valores[i], l.motor.ValueAt(x.Hoja, c, f))
				celdas[i] = append(celdas[i], Celda{C: c, F: f})
			}
		}
	}
	if s, mal = analisis.LeerSerie(valores[0], valores[1], o.Agg); mal != "" {
		return s, formatos, mal
	}
	if o.Season != nil && *o.Season > s.MaxEstacion() {
		return s, formatos, "season"
	}
	primera := 0
	if s.Titulos != [2]string{} {
		primera = 1
	}
	for i, h := range l.Hojas() {
		l.enHoja(i, func() {
			for k := range hojas {
				if hojas[k] == h {
					formatos[k] = l.formatoDe(celdas[k][primera])
				}
			}
		})
	}
	return s, formatos, ""
}

// hojaPrevision es la hoja de la previsión, sin nombre: su tabla con el formato de los datos, las
// medidas del modelo si se piden y el gráfico.
func (l *Libro) hojaPrevision(o analisis.OrdenPrevision, rotulos analisis.RotulosPrevision) (hojaLibro, string) {
	h := nuevaHoja("")
	s, formatos, mal := l.leerPrevision(o)
	if mal != "" {
		return h, mal
	}
	tabla := analisis.TablaPrevision(o, s, rotulos)
	n := len(tabla.Filas[0])
	decimales := func(d int) *FormatoNum { return &FormatoNum{ID: "number", Decimales: &d} }
	calculado := formatos[1] // lo calculado sale con todos sus decimales: sin formato, con dos
	if calculado == nil {
		calculado = decimales(2)
	}
	poner := func(filas [][]string, c0 int, formatoDe func(c int) *FormatoNum) {
		for f, fila := range filas {
			for c, texto := range fila {
				if texto == "" {
					continue
				}
				k := Celda{C: c0 + c, F: f}
				h.celdas[k] = escaparHTML(texto)
				if f == 0 {
					h.celdas[k] = "<b>" + h.celdas[k] + "</b>"
				} else if fm := formatoDe(c); fm != nil {
					h.formatos[k] = *fm
				}
			}
		}
	}
	poner(append([][]string{nombresCabecera(tabla.Filas[0])}, tabla.Filas[1:]...), 0, func(c int) *FormatoNum {
		if c < len(formatos) {
			return formatos[c]
		}
		return calculado
	})
	poner(tabla.Medidas, n+1, func(c int) *FormatoNum {
		if c == 0 {
			return nil
		}
		return decimales(4)
	})
	h.anchos = map[string]float64{}
	for c := range n {
		h.anchos[strconv.Itoa(c)] = anchoTablaPrevision
	}
	h.tablas = []TablaFmt{{Name: l.tablaLibre(), Range: tabla.Rango()}}
	h.filtro = &Autofiltro{C2: n - 1}
	h.graficos = []Grafico{graficoPrevision(o, tabla)}
	return h, ""
}

// graficoPrevision va a la derecha de la tabla; con las medidas del modelo, debajo de ellas.
func graficoPrevision(o analisis.OrdenPrevision, tabla analisis.TablaPrevista) Grafico {
	n := len(tabla.Filas[0])
	x, y := anchoTablaPrevision*float64(n)+float64(AnchoCelda+AltoCelda), float64(len(tabla.Medidas)+1)*float64(AltoCelda)
	w, h := 620.0, 300.0
	colores := []string{aspecto.ColoresSerie[0], aspecto.ColoresSerie[4], aspecto.ColorOtros, aspecto.ColorOtros}
	g := Grafico{
		ID: uuid.NewString(), Type: "line", Range: tabla.Rango(), Blanks: "gap",
		X: &x, Y: &y, W: &w, H: &h, Colors: colores[:n-1],
	}
	switch {
	case !o.Bars:
	case n > 3: // las barras de los límites taparían las otras
		g.Type, g.LineSeries = "combo", []int{2, 3}
	default:
		g.Type, g.Blanks = "bar", ""
	}
	return g
}

func (c *Lienzo) prevision(valor string) {
	if valor == "" {
		c.cuadroPrevision()
		return
	}
	var o analisis.OrdenPrevision
	if json.Unmarshal([]byte(valor), &o) != nil || o.Time == "" || o.Values == "" {
		return
	}
	o = o.Sanear()
	t := func(clave string) string { return c.t("sheet.forecast.col."+clave, nil) }
	h, mal := c.Libro.hojaPrevision(o, analisis.RotulosPrevision{
		Time: t("time"), Value: t("value"), Forecast: t("forecast"), Low: t("low"), High: t("high"), Stat: t("stat"),
	})
	if mal != "" {
		if c.AlAviso != nil {
			o.Season = nil
			s, _, otro := c.Libro.leerPrevision(o)
			n := 0
			if otro == "" {
				n = s.MaxEstacion()
			}
			c.AlAviso(ui.AvisoAdvertencia, c.t("sheet.forecast", nil), c.t(fallosPrevision[mal], i18n.Vars{"n": n}))
		}
		return
	}
	if !c.estructura() {
		return
	}
	h.nombre = c.Libro.NombreLibre(func(n int) string { return c.t("sheet.forecast.sheet", i18n.Vars{"n": n}) }, 1)
	c.Libro.anadirHoja(h)
	c.trasCambiarHoja()
}

// ---- el cuadro ----

// repetidasPrevision es qué hacer con los valores de una misma fecha: el número de FORECAST.ETS.
var repetidasPrevision = []struct {
	n     int
	clave string
}{
	{1, "query.agg.avg"},
	{7, "query.agg.sum"},
	{2, "query.agg.count"},
	{4, "query.agg.max"},
	{6, "query.agg.min"},
	{5, "sheet.forecast.median"},
}

// formPrevision es el cuadro abierto. Los campos se crean UNA vez: rehacer al teclear no les
// quita el foco.
type formPrevision struct {
	c                                *Lienzo
	q                                *cuadro
	tiempo, valores                  *ui.Entrada
	periodos, confianza, cada        *ui.Entrada
	tipo, estacion, faltan, repetida *ui.Selector
	limites, medidas                 *ui.Eleccion
}

// zonaPrevision son los rangos que se proponen: las columnas de lo elegido, o de la zona de datos
// de la celda, que parecen las fechas y los valores.
func (c *Lienzo) zonaPrevision() (tiempo, valores string) {
	z := c.zonaElegida()
	a, b, ok := analisis.ColumnasDePrevision(z, c.Libro.Valor)
	if !ok {
		return "", ""
	}
	rango := func(c int) string { return Ref(c, z.R1) + ":" + Ref(c, z.R2) }
	return rango(a), rango(b)
}

func (c *Lienzo) cuadroPrevision() *formPrevision {
	f := &formPrevision{c: c}
	entrada := func(clave, texto string) *ui.Entrada {
		e := ui.NuevaEntrada("")
		e.Rotulo = c.t(clave, nil)
		e.PonerTexto(texto)
		e.AlCambiar(func(string) { f.rehacer() })
		return e
	}
	selector := func(clave string, opciones ...string) *ui.Selector {
		s := ui.NuevoSelector(mapear(opciones, func(k string) string { return c.t(k, nil) }), func(int) { f.rehacer() })
		s.Rotulo = c.t(clave, nil)
		return s
	}
	tiempo, valores := c.zonaPrevision()
	f.tiempo, f.valores = entrada("sheet.forecast.time", tiempo), entrada("sheet.forecast.values", valores)
	f.periodos, f.cada = entrada("sheet.forecast.periods", ""), entrada("sheet.forecast.season.every", "12")
	f.confianza = entrada("sheet.forecast.confidence", "95")
	f.tipo = selector("chart.field.type", "chart.type.line", "chart.type.bar")
	f.estacion = selector("sheet.forecast.season", "sheet.forecast.season.auto", "sheet.forecast.season.none", "sheet.forecast.season.manual")
	f.faltan = selector("sheet.forecast.missing", "sheet.forecast.missing.fill", "sheet.forecast.missing.zero")
	claves := make([]string, len(repetidasPrevision))
	for i, x := range repetidasPrevision {
		claves[i] = x.clave
	}
	f.repetida = selector("sheet.forecast.repeated", claves...)
	f.limites = casillaDeCuadro(c.t("sheet.forecast.bounds", nil), true, func(bool) { f.rehacer() })
	f.medidas = casillaDeCuadro(c.t("sheet.forecast.stats", nil), false, func(bool) {})
	f.q = c.abrirCuadroDe(ui.DialogoMD, "sheet.forecast", "action.ok", func() {
		if o, _, bien := f.leer(); bien {
			c.mandar(CmdPrevision, o)
		}
	}, f.filas()...)
	f.rehacer()
	return f
}

// leer es la orden escrita, el texto del error de cada campo que lo tiene y si se puede aceptar.
func (f *formPrevision) leer() (o analisis.OrdenPrevision, errores map[*ui.Entrada]string, bien bool) {
	o = analisis.OrdenPrevision{
		Time: strings.TrimSpace(f.tiempo.Texto()), Values: strings.TrimSpace(f.valores.Texto()),
		Zeros: f.faltan.Elegida == 1, Bars: f.tipo.Elegida == 1, Stats: f.medidas.Marcada,
	}
	if n := repetidasPrevision[f.repetida.Elegida].n; n != 1 {
		o.Agg = n
	}
	entero := func(e *ui.Entrada, lo, hi int) (int, bool) {
		n, ok := numeroEstricto(e.Texto())
		return int(n), ok && n == math.Trunc(n) && n >= float64(lo) && n <= float64(hi)
	}
	errores = map[*ui.Entrada]string{}
	f.periodos.Invalida, f.confianza.Invalida = false, false
	if strings.TrimSpace(f.periodos.Texto()) != "" {
		n, ok := entero(f.periodos, 1, analisis.MaxPeriodosPrevistos)
		o.Periods, f.periodos.Invalida = n, !ok
	}
	if f.limites.Marcada {
		n, ok := numeroEstricto(f.confianza.Texto())
		f.confianza.Invalida = !ok || n <= 0 || n >= 100
		p := n / 100
		o.Confidence = &p
	}
	if o.Time == "" || o.Values == "" {
		return o, errores, false
	}
	s, _, mal := f.c.Libro.leerPrevision(o)
	if mal != "" {
		en := f.valores
		if mal == "time" {
			en = f.tiempo
		}
		errores[en] = f.c.t(fallosPrevision[mal], nil)
		return o, errores, false
	}
	f.periodos.PonerMarcaDeAgua(strconv.Itoa(analisis.PeriodosPorDefecto(len(s.Xs))))
	switch f.estacion.Elegida {
	case 1:
		o.Season = new(int)
	case 2:
		n, ok := entero(f.cada, 2, s.MaxEstacion())
		if !ok {
			errores[f.cada] = f.c.t("sheet.forecast.badSeason", i18n.Vars{"n": s.MaxEstacion()})
		}
		o.Season = &n
	}
	return o, errores, len(errores) == 0 && !f.periodos.Invalida && !f.confianza.Invalida
}

func (f *formPrevision) filas() []fyne.CanvasObject {
	_, errores, _ := f.leer()
	campo := func(e *ui.Entrada) fyne.CanvasObject {
		if mal := errores[e] != "" || ((e == f.periodos || e == f.confianza) && e.Invalida); e.Invalida != mal {
			e.Invalida = mal
		}
		e.Refresh()
		return ui.GrupoCampo(e.Rotulo, false, e, "", errores[e])
	}
	lista := func(s *ui.Selector) fyne.CanvasObject { return ui.GrupoCampo(s.Rotulo, false, s, "", "") }
	columnas := 2
	if cv := fyne.CurrentApp().Driver().CanvasForObject(f.c); cv != nil && cv.Size().Width > 0 && cv.Size().Width < ui.CorteSM {
		columnas = 1
	}
	campos := []fyne.CanvasObject{campo(f.tiempo), campo(f.valores), campo(f.periodos), lista(f.tipo), lista(f.estacion)}
	if f.estacion.Elegida == 2 {
		campos = append(campos, campo(f.cada))
	}
	campos = append(campos, lista(f.faltan), lista(f.repetida))
	if f.limites.Marcada {
		campos = append(campos, campo(f.confianza))
	}
	return []fyne.CanvasObject{
		container.New(&ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(3)}, campos...),
		container.New(ui.Columna{Hueco: huecoOpcion}, f.limites, f.medidas),
	}
}

func (f *formPrevision) rehacer() {
	if f.q == nil {
		return
	}
	f.q.rehacer(f.filas()...)
	_, _, bien := f.leer()
	f.q.aceptar.Inerte = !bien
	f.q.aceptar.Refresh()
}
