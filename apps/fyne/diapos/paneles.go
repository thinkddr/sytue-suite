// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Los paneles de debajo del escenario
//
// SlidesCanvas.tsx tiene un único hueco bajo el escenario (`bottom`) que enseña, uno
// cada vez, las notas del ponente, la secuencia de animaciones, los datos del gráfico
// elegido o los elementos del diagrama elegido. Las notas viven en `editor.go`; aquí
// van los otros tres, que comparten armazón: `border-t bg-surface`, una cabecera con
// el título en `text-xs font-semibold` y la pista en `sytue-meta-dense` (`px-3
// pt-1.5`), un cuerpo que se desplaza y, en dos de ellos, un pie con botones.
//
// Los paneles con campos de texto se rehacen solo cuando cambia su FORMA (otra caja,
// otra fila, otro elemento): rehacerlos con cada letra quitaría el foco al campo.

// Medidas comunes de los paneles (con el rem de 16).
var (
	// Los topes de alto: `max-h-44` el del gráfico (con el dedo el `max-h-60` de la web, que
	// sus controles ya miden 44), `max-h-52` los otros dos.
	altoMaxGrafico       = tema.Espacio(44)
	altoMaxGraficoTactil = tema.Espacio(60)
	altoMaxPanel         = tema.Espacio(52)
	// La celda de la tabla: `h-6 min-h-[24px] w-20 px-1 text-xs`, con `p-0.5` alrededor.
	anchoCelda    = tema.Espacio(20)
	altoCelda     = float32(24)
	margenCelda   = tema.Espacio(0.5)
	botonPanelXS  = float32(24)     // `h-6 min-h-[24px]` de los botones de pie
	ladoBotonFila = tema.Espacio(6) // `h-6 w-6` de los botones de una fila (24)
)

// campoCelda son las medidas del `<input>` de una celda o de un elemento, escrito a
// mano en la web con `border-border rounded-sm border text-xs`.
func campoCelda(alto, margenX float32) ui.CampoPropio {
	return ui.CampoPropio{
		MargenX: margenX, MargenY: (alto - 2*tema.Borde - tema.TextoXS.Linea) / 2,
		Texto: tema.TextoXS, Borde: "border",
	}
}

// cambiarLigero es `cambiar` para lo que se TECLEA en un panel: el escenario y las
// miniaturas se ponen al día, pero el panel no se rehace y el campo no pierde el foco.
//
// `grupo` junta en un solo paso de deshacer lo que se teclea seguido en el mismo sitio.
func (e *Editor) cambiarLigero(grupo string, f func()) {
	e.cambiarEn(grupo, f, false)
	if e.ctx.SoloLectura {
		return
	}
	e.escenario.Refresh()
	e.capa.Refresh()
	e.carril.rehacer()
}

// cambiarEnPanel es `cambiarLigero` desde un campo del panel de abajo, que ya enseña lo que
// cambia.
func (e *Editor) cambiarEnPanel(grupo string, f func()) {
	e.cambiarLigero(grupo, func() {
		f()
		e.panelAlDia()
	})
}

// panelDe es la forma del panel de abajo —lo que enseña— y cómo se hace; "" si no hay o es el
// de las notas, que es siempre el mismo.
func (e *Editor) panelDe() (clave string, hacer func() fyne.CanvasObject) {
	switch e.abajo {
	case abajoGrafico:
		return e.claveGrafico(), e.panelGrafico
	case abajoSmart:
		return e.claveSmart(), e.panelSmart
	case abajoAnim:
		return e.claveAnim(), e.panelAnim
	case abajoObjeto:
		return e.claveObjeto(), e.panelObjeto
	case abajoProteger:
		return e.claveProteger(), e.panelProteger
	case abajoSubtitulos:
		return e.claveSubtitulos(), e.panelSubtitulos
	case abajoTema:
		if e.m.temaElegido() != nil { // con uno de serie no hay nada que personalizar
			return e.claveTema(), e.panelTema
		}
	}
	return "", nil
}

// panelAbajo devuelve el panel que toca, reutilizando el anterior si su forma no ha
// cambiado.
func (e *Editor) panelAbajo() fyne.CanvasObject {
	if e.abajo == abajoNotas {
		return e.notas
	}
	clave, hacer := e.panelDe()
	if hacer == nil {
		return nil
	}
	if clave != e.clavePanel || e.panel == nil {
		e.clavePanel, e.panel = clave, hacer()
	}
	return e.panel
}

// ---- el armazón ----

// armazonPanel apila la línea de arriba, la cabecera, el cuerpo y el pie opcional.
type armazonPanel struct {
	tope float32
	pie  bool
}

func (a armazonPanel) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	h := float32(0)
	for _, o := range objs[2:] {
		h += altoEnPanel(o, ancho)
	}
	return min(h+tema.Borde, a.tope)
}

// altoEnPanel es lo que pide una pieza a ese ancho (0, sin saberlo); lo que se desplaza, lo
// que pide su contenido.
func altoEnPanel(o fyne.CanvasObject, ancho float32) float32 {
	if d, ok := o.(*container.Scroll); ok {
		if c, ok := d.Content.(*fyne.Container); ok && ancho > 0 {
			if en, ok := c.Layout.(*envuelto); ok {
				en.ancho = ancho
			}
		}
		return d.Content.MinSize().Height
	}
	if ancho > 0 {
		return ui.AltoA(o, ancho)
	}
	return o.MinSize().Height
}

func (a armazonPanel) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, a.AltoCon(objs, 0))
}

// Layout: objs = fondo, línea, cabecera, cuerpo[, pie]. El cuerpo se queda lo que sobre.
func (a armazonPanel) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	y := tema.Borde
	cab := ui.AltoA(objs[2], t.Width)
	objs[2].Move(fyne.NewPos(0, y))
	objs[2].Resize(fyne.NewSize(t.Width, cab))
	y += cab
	pie := float32(0)
	if a.pie {
		pie = objs[4].MinSize().Height
		objs[4].Move(fyne.NewPos(0, t.Height-pie))
		objs[4].Resize(fyne.NewSize(t.Width, pie))
	}
	objs[3].Move(fyne.NewPos(0, y))
	objs[3].Resize(fyne.NewSize(t.Width, max(t.Height-y-pie, 0)))
}

func (e *Editor) armazon(tope float32, titulo, pista string, cuerpo, pie fyne.CanvasObject) fyne.CanvasObject {
	objs := []fyne.CanvasObject{
		ui.NuevoLiso("surface"), ui.NuevoLiso("border"),
		nuevaCabeceraPanel(titulo, pista, tema.Espacio(1.5), e.variante()), cuerpo,
	}
	if pie != nil {
		objs = append(objs, pie)
	}
	return container.New(armazonPanel{tope: tope, pie: pie != nil}, objs...)
}

// vacioPanel es `border-t px-3 py-3` con la frase `sytue-meta` de «elige uno».
func (e *Editor) vacioPanel(frase string) fyne.CanvasObject {
	return container.New(&rellenoCaja{arriba: tema.Borde + tema.Espacio(3), abajo: tema.Espacio(3), lados: tema.Espacio(3)},
		ui.NuevoLiso("surface"), ui.NuevoLiso("border"),
		ui.NuevoParrafo(frase, tema.TextoXS, ui.Normal, "text-subtle", e.variante()))
}

// rellenoCaja pone un contenido con su relleno encima de un fondo y una línea arriba.
type rellenoCaja struct{ arriba, abajo, lados float32 }

func (r *rellenoCaja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, r.arriba+objs[2].MinSize().Height+r.abajo)
}

func (r *rellenoCaja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[2].Move(fyne.NewPos(r.lados, r.arriba))
	objs[2].Resize(fyne.NewSize(t.Width-2*r.lados, objs[2].MinSize().Height))
}

// La pista queda a la derecha mientras cabe junto al título. En un teléfono baja
// de fila y se reparte: alinearla solo por su borde derecho la pintaba encima del
// título. El alto al ancho actual lo propagan Margen y FilaAuto al armazón.
func nuevaCabeceraPanel(titulo, pista string, arriba float32, v tema.Variante) *fyne.Container {
	t := ui.NuevoParrafo(titulo, tema.TextoXS, ui.SemiNegrita, "text", v).
		A(ui.Medir(titulo, tema.TextoXS, ui.SemiNegrita).Width)
	p := ui.NuevoParrafo(pista, tema.Texto2XS, ui.Normal, "text-subtle", v).
		A(ui.Medir(pista, tema.Texto2XS, ui.Normal).Width)
	fila := container.New(ui.FilaAuto{
		Hueco: tema.Espacio(3), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(1),
	}, t, p)
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: arriba}, fila)
}

// filaPie es `flex items-center gap-1 border-t px-3 py-1`, con el divisor `mx-1 h-4
// w-px` donde vaya.
type filaPie struct{ divisor fyne.CanvasObject }

func (filaPie) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, tema.Borde+2*tema.Espacio(1)+ui.SueloTactil(botonPanelXS))
}

func (f filaPie) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	x := tema.Espacio(3)
	for _, o := range objs[2:] {
		m := o.MinSize()
		if o == f.divisor {
			x += tema.Espacio(1)
			o.Move(fyne.NewPos(x, (t.Height+tema.Borde-tema.Espacio(4))/2))
			o.Resize(fyne.NewSize(tema.Borde, tema.Espacio(4)))
			x += tema.Borde + tema.Espacio(1) + tema.Espacio(1)
			continue
		}
		o.Move(fyne.NewPos(x, (t.Height+tema.Borde-m.Height)/2))
		o.Resize(m)
		x += m.Width + tema.Espacio(1)
	}
}

func (e *Editor) pie(botones ...fyne.CanvasObject) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 2+len(botones))
	objs = append(objs, ui.NuevoLiso("surface"), ui.NuevoLiso("border"))
	var divisor fyne.CanvasObject
	for _, b := range botones {
		if b == nil { // el divisor: `mx-1 h-4 w-px bg-border`
			divisor = ui.NuevoLiso("border")
			b = divisor
		}
		objs = append(objs, b)
	}
	return container.New(filaPie{divisor: divisor}, objs...)
}

// ---- el gráfico ----

func (e *Editor) graficoElegido() *Caja {
	if p := e.Primaria(); p != nil && p.Tipo == "chart" && p.Grafico != nil {
		return p
	}
	return nil
}

func (e *Editor) claveGrafico() string {
	p := e.graficoElegido()
	if p == nil {
		return "chart:"
	}
	return "chart:" + p.ID + ":" + strconv.FormatBool(e.ctx.SoloLectura) + ":" + comoJSON(p.Grafico)
}

// comoJSON es un trozo del modelo como texto: la parte de la forma de un panel que dice qué
// enseña.
func comoJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "" // el modelo es JSON puro
	}
	return string(b)
}

// panelGrafico es el panel «Datos del gráfico»: la rejilla editable, celda a celda, y
// el pie para añadir y quitar filas y columnas.
func (e *Editor) panelGrafico() fyne.CanvasObject {
	p := e.graficoElegido()
	if p == nil {
		return e.vacioPanel(e.t("slides.chart.pick"))
	}
	id, ro := p.ID, e.ctx.SoloLectura
	cols := columnasRejilla(p.Grafico)
	var celdas []fyne.CanvasObject
	for f, fila := range p.Grafico.Rejilla {
		for c := range cols {
			valor := ""
			if c < len(fila) {
				valor = fila[c]
			}
			campo := ui.NuevaEntrada("").ConPropia(campoCelda(ui.SueloTactil(altoCelda), tema.Espacio(1)))
			campo.Ancho, campo.Radio = anchoCelda, tema.RadioSM
			campo.PonerTexto(valor)
			campo.SoloLectura(ro)
			// ponytail: la primera fila y la primera columna van en `font-medium` en la
			// web; el editor de la entrada no cambia de peso.
			ff, cc := f, c
			campo.AlCambiar(func(s string) {
				e.cambiarEnPanel("grafico:"+id, func() { e.m.PonerCelda(e.objetivo(), id, ff, cc, s) })
			})
			celdas = append(celdas, campo)
		}
	}
	tabla := container.New(&rejillaCeldas{cols: cols}, celdas...)
	datos := container.New(&rellenoCuerpo{
		arriba: tema.Espacio(1), abajo: tema.Espacio(2), lados: tema.Espacio(3),
	}, tabla)
	tope := altoMaxGrafico
	var cuerpo fyne.CanvasObject
	if ui.EsTactil() {
		// En el teléfono el aspecto son dos filas de 44: fijo, llenaba él solo el panel y de la
		// tabla no se veía ni una celda. Con el dedo corren juntos.
		s := container.NewVScroll(nil)
		s.Content = container.New(&envuelto{}, container.New(pilaPanel{}, e.aspectoDelGrafico(*p),
			ui.NuevoDesplazaLado(datos, 0, func() fyne.Scrollable { return s })))
		tope, cuerpo = altoMaxGraficoTactil, s
	} else {
		cuerpo = container.New(pilaPanel{}, e.aspectoDelGrafico(*p), container.NewScroll(datos))
	}
	filas := len(p.Grafico.Rejilla)
	boton := func(i iconos.Ed, texto, rotulo string, inerte bool, f func()) *botonPanel {
		b := nuevoBotonPanel(i, texto, e.t(rotulo), func() { e.cambiar(f, true) })
		b.Inerte = inerte || ro
		return b
	}
	pie := e.pie(
		boton(iconos.EdMas, e.t("common.row"), "slides.chart.addRow", false, func() { e.m.AñadirFila(e.objetivo(), id) }),
		boton(iconos.EdMas, e.t("common.column"), "slides.chart.addCol", false, func() { e.m.AñadirColumna(e.objetivo(), id) }),
		nil,
		boton(iconos.EdMenos, e.t("common.row"), "slides.chart.removeRow", filas <= 2, func() { e.m.QuitarFila(e.objetivo(), id) }),
		boton(iconos.EdMenos, e.t("common.column"), "slides.chart.removeCol", cols <= 2, func() { e.m.QuitarColumna(e.objetivo(), id) }),
	)
	return e.armazon(tope, e.t("slides.chartData"), e.t("slides.chart.hint"), cuerpo, pie)
}

// anchoTituloGrafico es el `w-40` del campo del título.
var anchoTituloGrafico = tema.Espacio(40)

// coloresGraficoMax son las muestras de color que se enseñan.
const coloresGraficoMax = 12

// aspectoDelGrafico es `AspectoDelGrafico`: título, leyenda, etiquetas y colores.
func (e *Editor) aspectoDelGrafico(c Caja) fyne.CanvasObject {
	id, g := c.ID, c.Grafico
	poner := func(f func(g *Grafico)) func() {
		return func() {
			if g := e.m.grafico(e.objetivo(), id); g != nil {
				f(g)
			}
		}
	}
	titulo := ui.NuevaEntrada("").ConPropia(campoCelda(ui.SueloTactil(altoCelda), tema.Espacio(1)))
	titulo.Rotulo, titulo.Ancho, titulo.Radio = e.t("chart.field.title"), anchoTituloGrafico, tema.RadioSM
	titulo.PonerTexto(g.Titulo)
	titulo.SoloLectura(e.ctx.SoloLectura)
	titulo.AlCambiar(func(s string) {
		r := []rune(s)
		s = string(r[:min(len(r), tituloGraficoMax)])
		e.cambiarEnPanel("grafico:"+id, poner(func(g *Grafico) { g.Titulo = s }))
	})
	sitios := []editor.Opcion{
		{Valor: "", Rotulo: e.t("chart.legend.none")},
		{Valor: "bottom", Rotulo: e.t("chart.legend.bottom")},
		{Valor: "right", Rotulo: e.t("chart.legend.right")},
	}
	leyenda := e.selectorPanel(e.t("chart.legend"), anchoNativo(sitios), sitios, g.Leyenda, false,
		func(v string) { e.cambiar(poner(func(g *Grafico) { g.Leyenda = v }), true) })
	etiquetas := ui.NuevaCasilla(e.t("chart.labels"), func(v bool) {
		e.cambiar(poner(func(g *Grafico) { g.Etiquetas = siCierto(v) }), true)
	})
	etiquetas.Marcada, etiquetas.Escalon = cierto(g.Etiquetas), tema.TextoXS
	if e.ctx.SoloLectura {
		etiquetas.Disable()
	}
	objs := make([]fyne.CanvasObject, 0, 3+coloresGraficoMax+1)
	objs = append(objs, campoRotulado(e.t("chart.field.title"), titulo), campoRotulado(e.t("chart.legend"), leyenda), etiquetas)

	// En un circular cada color es de una porción; en los demás, de una serie.
	nombres, series := datosGrafico(g)
	if g.Tipo != "pie" {
		nombres = nil
		for _, s := range series {
			nombres = append(nombres, s.Nombre)
		}
	}
	muestras := make([]fyne.CanvasObject, 0, coloresGraficoMax+1)
	for k, n := range nombres[:min(len(nombres), coloresGraficoMax)] {
		if n == "" {
			n = strconv.Itoa(k + 1)
		}
		m := editor.NuevaMuestraCinta(e.ctx, iconos.EdRect, e.ctx.Traducir("chart.series.color", i18n.Vars{"name": n}),
			ColorDeSerie(g, k), editor.PaletaContenido, func(hex string) { e.cambiar(poner(func(g *Grafico) { ponerColorDeSerie(g, k, hex) }), true) })
		m.Inerte = e.ctx.SoloLectura
		muestras = append(muestras, m)
	}
	if len(g.Colores) > 0 {
		auto := nuevoBotonPanel(iconos.EdDeshacer, e.t("chart.series.auto"), e.t("chart.series.auto"),
			func() { e.cambiar(poner(func(g *Grafico) { g.Colores = nil }), true) })
		auto.Inerte = e.ctx.SoloLectura
		muestras = append(muestras, auto)
	}
	objs = append(objs, muestras...)
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1)},
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), SaltoFila: tema.Espacio(1), Partir: true, Derecha: len(objs)}, objs...))
}

// ponerColorDeSerie cambia el color de la serie o porción `k`; el de su puesto no se escribe.
func ponerColorDeSerie(g *Grafico, k int, hex string) {
	lista := slices.Clone(g.Colores)
	for len(lista) <= k {
		lista = append(lista, "")
	}
	if hex == seriesGrafico[k%len(seriesGrafico)] {
		hex = ""
	}
	lista[k] = hex
	for len(lista) > 0 && lista[len(lista)-1] == "" {
		lista = lista[:len(lista)-1]
	}
	if len(lista) == 0 {
		lista = nil
	}
	g.Colores = lista
}

// rejillaCeldas es la `<table class="border-collapse">` con `p-0.5` en cada celda.
type rejillaCeldas struct{ cols int }

func (r *rejillaCeldas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	filas := (len(objs) + r.cols - 1) / max(r.cols, 1)
	return fyne.NewSize(float32(r.cols)*(anchoCelda+2*margenCelda), float32(filas)*(ui.SueloTactil(altoCelda)+2*margenCelda))
}

func (r *rejillaCeldas) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	alto := ui.SueloTactil(altoCelda)
	for i, o := range objs {
		f, c := i/r.cols, i%r.cols
		o.Move(fyne.NewPos(float32(c)*(anchoCelda+2*margenCelda)+margenCelda, float32(f)*(alto+2*margenCelda)+margenCelda))
		o.Resize(fyne.NewSize(anchoCelda, alto))
	}
}

// rellenoCuerpo es el `px-* pt-* pb-*` alrededor de un único hijo, a su medida.
type rellenoCuerpo struct{ arriba, abajo, lados float32 }

func (r *rellenoCuerpo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*r.lados, m.Height+r.arriba+r.abajo)
}

func (r *rellenoCuerpo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(r.lados, r.arriba))
	objs[0].Resize(fyne.NewSize(max(t.Width-2*r.lados, objs[0].MinSize().Width), objs[0].MinSize().Height))
}

// ---- el diagrama ----

func (e *Editor) smartElegido() *Caja {
	if p := e.Primaria(); p != nil && p.Tipo == "smartart" && p.Diagrama != nil {
		return p
	}
	return nil
}

func (e *Editor) claveSmart() string {
	p := e.smartElegido()
	if p == nil {
		return "smart:"
	}
	return "smart:" + p.ID + ":" + strconv.FormatBool(e.ctx.SoloLectura) + ":" + comoJSON(p.Diagrama)
}

// panelSmart es el panel «Elementos del diagrama»: un campo por elemento con sus
// botones de sangrar (solo en la jerarquía), subir, bajar y quitar, y «+ Elemento».
func (e *Editor) panelSmart() fyne.CanvasObject {
	p := e.smartElegido()
	if p == nil {
		return e.vacioPanel(e.t("slides.smartart.pick"))
	}
	id, ro := p.ID, e.ctx.SoloLectura
	d := p.Diagrama
	jerarquia := d.Disposicion == "hierarchy"
	n := len(d.Elementos)
	var filas []fyne.CanvasObject
	for i, el := range d.Elementos {
		boton := func(ic iconos.Ed, rotulo string, inerte bool, f func()) *botonPanel {
			b := nuevoBotonPanel(ic, "", e.ctx.Traducir(rotulo, i18n.Vars{"n": i + 1}), func() { e.cambiar(f, true) })
			b.Inerte = inerte || ro
			return b
		}
		antes := make([]fyne.CanvasObject, 0, 2)
		sangria := float32(0)
		if jerarquia {
			nivel := nivelDe(el)
			maximo := 0.0
			if i > 0 {
				maximo = nivelDe(d.Elementos[i-1]) + 1
			}
			antes = append(antes,
				boton(iconos.EdChevronIzq, "item.outdent", i == 0 || nivel == 0, func() { e.m.SangrarElemento(e.objetivo(), id, i, -1) }),
				boton(iconos.EdChevronDer, "item.indent", i == 0 || nivel >= maximo, func() { e.m.SangrarElemento(e.objetivo(), id, i, 1) }),
			)
			sangria = float32(nivel) * 14 // `marginLeft: level * 14px`
		}
		campo := ui.NuevaEntrada(e.t("slides.smartart.itemText")).ConPropia(campoCelda(ui.SueloTactil(tema.Espacio(7)), tema.Espacio(1.5)))
		campo.Radio = tema.RadioSM
		campo.PonerTexto(el.Texto)
		campo.SoloLectura(ro)
		k := i
		campo.AlCambiar(func(s string) {
			e.cambiarEnPanel("diagrama:"+id, func() { e.m.PonerTextoElemento(e.objetivo(), id, k, s) })
		})
		despues := []fyne.CanvasObject{
			boton(iconos.EdChevronArriba, "item.moveUp", i == 0, func() { e.m.MoverElemento(e.objetivo(), id, i, -1) }),
			boton(iconos.EdChevronAbajo, "item.moveDown", i == n-1, func() { e.m.MoverElemento(e.objetivo(), id, i, 1) }),
			boton(iconos.EdCerrar, "item.remove", n <= 1, func() { e.m.QuitarElemento(e.objetivo(), id, i) }),
		}
		filas = append(filas, container.New(&filaElemento{antes: len(antes), sangria: sangria},
			append(append(antes, campo), despues...)...))
	}
	lista := container.NewScroll(container.New(&rellenoCuerpo{
		arriba: tema.Espacio(1), abajo: tema.Espacio(1), lados: tema.Espacio(2),
	}, container.New(&columnaFilas{}, filas...)))
	mas := nuevoBotonPanel(iconos.EdMas, e.t("slides.smartart.item"), e.t("slides.smartart.addItem"),
		func() { e.cambiar(func() { e.m.AñadirElemento(e.objetivo(), id) }, true) })
	mas.Inerte = ro
	pista := "smartart.hint.items"
	if jerarquia {
		pista = "smartart.hint.hierarchy"
	}
	return e.armazon(altoMaxPanel, e.t("slides.smartart.items"), e.t(pista), lista, e.pie(mas))
}

// filaElemento es `flex items-center gap-1 py-0.5`: los botones de antes, el campo
// (`flex-1`, con su sangría) y los de después.
type filaElemento struct {
	antes   int
	sangria float32
}

func (f *filaElemento) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, ui.SueloTactil(tema.Espacio(7))+2*tema.Espacio(0.5))
}

func (f *filaElemento) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	gap := tema.Espacio(1)
	fijos := float32(0)
	for i, o := range objs {
		if i != f.antes {
			fijos += o.MinSize().Width + gap
		}
	}
	x := float32(0)
	for i, o := range objs {
		m := o.MinSize()
		if i == f.antes {
			x += f.sangria
			m = fyne.NewSize(max(t.Width-fijos-f.sangria, 0), m.Height)
		}
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + gap
	}
}

// columnaFilas apila filas a todo el ancho.
type columnaFilas struct{}

func (columnaFilas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h, w := float32(0), float32(0)
	for _, o := range objs {
		m := o.MinSize()
		h += m.Height
		w = max(w, m.Width)
	}
	return fyne.NewSize(w, h)
}

// AltoCon cuenta las filas que se parten a ese ancho.
func (columnaFilas) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	h := float32(0)
	for _, o := range objs {
		h += ui.AltoA(o, ancho)
	}
	return h
}

func (columnaFilas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	y := float32(0)
	for _, o := range objs {
		h := ui.AltoA(o, t.Width)
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, h))
		y += h
	}
}

// ---- las animaciones ----

// rotuloCaja es `boxLabel`: el nombre de una caja en el panel de animaciones y en el
// `aria-label` de su marco.
func (e *Editor) rotuloCaja(c Caja) string {
	if c.Tipo == "shape" {
		for _, f := range formasUI {
			if f.ID == c.Forma {
				return e.t(f.Clave)
			}
		}
		return e.t("slides.box.shape")
	}
	if alt := rotuloAlt(c); alt != "" {
		return alt
	}
	if !esTexto(c) {
		return e.t(claveDe(c))
	}
	t := strings.Join(strings.Fields(htmltext.Text(c.HTML)), " ")
	switch r := []rune(t); {
	case len(r) == 0:
		return e.t("slides.textBox")
	case len(r) > 30:
		return string(r[:29]) + "…"
	}
	return t
}

// clavesEfecto son ANIM_EFFECT_LABEL en el orden de ANIM_CATEGORY.
var clavesEfecto = []struct{ Tipo, Clave string }{
	{"appear", "slides.effect.appear"},
	{"fade", "slides.effect.fade"},
	{"fly", "slides.effect.fly"},
	{"zoom", "slides.effect.zoom"},
	{"pulse", "slides.effect.pulse"},
	{"spin", "slides.effect.spin"},
	{"grow-shrink", "slides.effect.growShrink"},
	{"disappear", "slides.effect.disappear"},
	{"fade-out", "slides.effect.fadeOut"},
	{"fly-out", "slides.effect.flyOut"},
	{"zoom-out", "slides.effect.zoomOut"},
	{"motion-right", "slides.effect.motionRight"},
	{"motion-left", "slides.effect.motionLeft"},
	{"motion-up", "slides.effect.motionUp"},
	{"motion-down", "slides.effect.motionDown"},
	{"motion-up-right", "slides.effect.motionUpRight"},
	{"motion-up-left", "slides.effect.motionUpLeft"},
	{"motion-down-right", "slides.effect.motionDownRight"},
	{"motion-down-left", "slides.effect.motionDownLeft"},
	{"motion-loop", "slides.effect.motionLoop"},
	{"motion-arc", "slides.effect.motionArc"},
	{"motion-custom", "slides.effect.motionCustom"},
}

// clavesCategoria son ANIM_CATEGORY_LABEL, en su orden.
var clavesCategoria = []string{
	"slides.category.entrance", "slides.category.emphasis", "slides.category.exit", "slides.category.motion",
}

func (e *Editor) efectosDe(cat Categoria) []editor.Opcion {
	var ops []editor.Opcion
	for _, ef := range clavesEfecto {
		if categoriaAnim[ef.Tipo] == cat {
			ops = append(ops, editor.Opcion{Valor: ef.Tipo, Rotulo: e.t(ef.Clave)})
		}
	}
	return ops
}

// Medidas de los `<select>` del panel: `h-6 rounded-sm border px-1 text-xs`, el del
// efecto `w-28` y el del disparador `w-32`.
var (
	altoSelectPanel    = tema.Espacio(6)
	anchoSelectEfecto  = tema.Espacio(28)
	anchoSelectDisparo = tema.Espacio(32)
)

// selectorPanel es un `<select>` del panel con el aspecto de RibbonSelect a 21 de alto.
//
// ponytail: la web los pinta como `<select>` del sistema, con `px-1` y la flecha del
// navegador; aquí van con la caja y el chevrón del selector de la cinta.
func (e *Editor) selectorPanel(rotulo string, ancho float32, ops []editor.Opcion, valor string, inerte bool, f func(string)) *editor.SelectorCinta {
	s := editor.NuevoSelectorCinta(rotulo, ancho, ops, valor, f)
	s.Alto, s.Inerte = altoSelectPanel, inerte || e.ctx.SoloLectura
	return s
}

// claveAnim es la forma del panel: la secuencia con sus rótulos, la caja elegida y los tiempos
// de la diapositiva.
func (e *Editor) claveAnim() string {
	if !e.m.valida(e.activa) {
		return "anim:"
	}
	d := e.m.Diapos[e.activa]
	partes := []string{
		"anim", d.ID, e.sel, strconv.Itoa(int(e.catAnim)), d.Transicion, strconv.FormatBool(e.ctx.SoloLectura),
		comoJSON(d.TransicionMS), comoJSON(d.Avance),
	}
	for _, c := range d.Cajas {
		if as := AnimsDe(c); len(as) > 0 || c.ID == e.sel {
			partes = append(partes, c.ID, e.rotuloCaja(c), comoJSON(as))
		}
	}
	return strings.Join(partes, "\x1f")
}

// tiemposDeDiapo son lo que dura la transición de la diapositiva y lo que está en pantalla con
// el avance automático.
func (e *Editor) tiemposDeDiapo(d Diapo) fyne.CanvasObject {
	i := e.activa
	trans, _ := TransicionMSDe(d)
	avance, _ := AvanceDe(d)
	poner := func(f func(d *Diapo, ms int)) func(int) {
		return func(ms int) {
			e.cambiar(func() {
				if e.m.valida(i) {
					f(&e.m.Diapos[i], ms)
				}
				e.panelAlDia()
			}, true)
		}
	}
	fila := []fyne.CanvasObject{
		e.campoSegundos(e.t("slides.transition.duration"), e.t("slides.transition.duration"), trans, transicionMax,
			d.Transicion == "" || d.Transicion == "none",
			poner(func(d *Diapo, ms int) { d.TransicionMS = tiempoOpcional(float64(ms)) })),
		e.campoSegundos(e.t("slides.advance"), e.t("slides.advance"), int(redondoJS(avance*1000)), avanceMax*1000, false,
			poner(func(d *Diapo, ms int) { d.Avance = tiempoOpcional(float64(ms) / 1000) })),
	}
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1)},
		container.New(ui.FilaAuto{Hueco: tema.Espacio(4), SaltoFila: tema.Espacio(1), Partir: true, Derecha: 2}, fila...))
}

// tiempoOpcional es un tiempo del modelo: sin campo si es el de serie.
func tiempoOpcional(v float64) *float64 {
	if v <= 0 {
		return nil
	}
	return &v
}

// panelAnim es el panel «Animaciones»: los tiempos de la diapositiva, añadir un efecto a la
// caja elegida (categoría y efecto) y la secuencia, paso a paso, con su efecto, su
// disparador, su duración, su retardo y los botones de subir, bajar y quitar.
func (e *Editor) panelAnim() fyne.CanvasObject {
	if e.activa < 0 || e.activa >= len(e.m.Diapos) {
		return nil
	}
	d := e.m.Diapos[e.activa]
	partes := []fyne.CanvasObject{e.tiemposDeDiapo(d)}
	if p := e.Primaria(); p != nil {
		cats := make([]editor.Opcion, len(clavesCategoria))
		for i, k := range clavesCategoria {
			cats[i] = editor.Opcion{Valor: strconv.Itoa(i), Rotulo: e.t(k)}
		}
		id := p.ID
		añadir := append([]editor.Opcion{{Valor: "", Rotulo: e.t("slides.effect.add")}}, e.efectosDe(e.catAnim)...)
		para := e.ctx.Traducir("slides.anim.addTo", i18n.Vars{"label": e.rotuloCaja(*p)})
		// `flex flex-wrap items-center gap-1.5 px-3 py-1`: en una sola fila, en el teléfono el
		// desplegable del efecto quedaba fuera de la pantalla.
		partes = append(partes, container.New(ui.Margen{
			Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1), Abj: tema.Espacio(1),
		}, container.New(ui.FilaAuto{Hueco: tema.Espacio(1.5), SaltoFila: tema.Espacio(1.5), Partir: true, Derecha: 3},
			ui.NuevoParrafo(para, tema.Texto2XS, ui.Normal, "text-muted", e.variante()).A(ui.Medir(para, tema.Texto2XS, ui.Normal).Width),
			e.selectorPanel(e.t("slides.effect.categoryAdd"), anchoNativo(cats), cats, strconv.Itoa(int(e.catAnim)), false,
				func(s string) {
					if n, err := strconv.Atoi(s); err == nil && n >= 0 && n < len(clavesCategoria) {
						e.catAnim = Categoria(n) //nolint:gosec // G115: acotado a las cuatro categorías
						e.recomponer()
					}
				}),
			e.selectorPanel(e.t("slides.effect.toAdd"), anchoNativo(añadir), añadir, "", false,
				func(s string) {
					if s != "" {
						e.cambiar(func() { e.m.AñadirAnim(e.activa, id, s) }, true)
					}
				}),
		)))
	} else {
		partes = append(partes, container.New(&rellenoCuerpo{arriba: tema.Espacio(1), abajo: tema.Espacio(1), lados: tema.Espacio(3)},
			ui.NuevoRotulo(e.t("slides.anim.pickBox"), tema.Texto2XS, ui.Normal, "text-subtle")))
	}
	plan := Plan(d)
	if len(plan) == 0 {
		partes = append(partes, container.New(&rellenoCuerpo{arriba: tema.Espacio(2), abajo: tema.Espacio(2), lados: tema.Espacio(3)},
			ui.NuevoRotulo(e.t("slides.anim.empty"), tema.TextoXS, ui.Normal, "text-subtle")))
	} else {
		cajas := map[string]Caja{}
		for _, c := range d.Cajas {
			cajas[c.ID] = c
		}
		var filas []fyne.CanvasObject
		for i, pl := range plan {
			filas = append(filas, e.filaAnim(i, len(plan), pl, cajas[pl.Caja]))
		}
		partes = append(partes, container.NewVScroll(container.New(&envuelto{
			lados: tema.Espacio(2), arriba: tema.Espacio(1),
		}, container.New(columnaFilas{}, filas...))))
	}
	return e.armazon(altoMaxPanel, e.t("slides.animations"), e.t("slides.anim.legend"), container.New(pilaPanel{}, partes...), nil)
}

// anchoNativo es el ancho de un `<select>` sin `w-*`: el de su opción más larga más la
// flecha, los `px-1` y el borde. Medido en el arnés con el español: 82 el de categoría
// («Movimiento») y 100 el de añadir («Añadir efecto…»); los dos son su rótulo + 32.
func anchoNativo(ops []editor.Opcion) float32 {
	var m float32
	for _, o := range ops {
		m = max(m, ui.Medir(o.Rotulo, tema.TextoXS, ui.Normal).Width)
	}
	return float32(math.Round(float64(m))) + 32
}

// pilaPanel apila las piezas de un panel a su alto; la última se queda con lo que sobre.
type pilaPanel struct{}

func (pilaPanel) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	h := float32(0)
	for _, o := range objs {
		h += altoEnPanel(o, ancho)
	}
	return h
}

func (p pilaPanel) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, p.AltoCon(objs, 0))
}

func (pilaPanel) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	y := float32(0)
	for i, o := range objs {
		h := ui.AltoA(o, t.Width)
		if i == len(objs)-1 {
			h = max(t.Height-y, 0)
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, h))
		y += h
	}
}

// filaAnim es un `<li>` de la secuencia: `flex items-center gap-1.5 rounded-sm px-1
// py-0.5`, con el paso, el nombre (que elige la caja), la categoría, el efecto, el
// disparador y los tres botones.
func (e *Editor) filaAnim(i, n int, pl Planeada, c Caja) fyne.CanvasObject {
	id, k := pl.Caja, pl.Indice
	rotulo := e.rotuloCaja(c)
	if c.ID == "" {
		rotulo = "Caja"
	}
	nombre := ui.NuevoEnlace(rotulo, tema.TextoXS, ui.Normal, "text", func() { e.SeleccionarSolo(id) })
	if e.sel == id {
		nombre = ui.NuevoEnlace(rotulo, tema.TextoXS, ui.Medio, "text", func() { e.SeleccionarSolo(id) })
	}
	disparo := pl.Anim.Disparo
	if disparo == "" {
		disparo = "click"
	}
	disparos := []editor.Opcion{
		{Valor: "click", Rotulo: e.t("slides.anim.onClickTrigger")},
		{Valor: "with", Rotulo: e.t("slides.anim.withPrev")},
		{Valor: "after", Rotulo: e.t("slides.anim.afterPrev")},
	}
	boton := func(ic iconos.Ed, clave string, inerte bool, f func()) *botonPanel {
		b := nuevoBotonPanel(ic, "", e.ctx.Traducir(clave, i18n.Vars{"label": rotulo}), func() { e.cambiar(f, true) })
		b.Inerte = inerte || e.ctx.SoloLectura
		return b
	}
	orden, activa := pl.Anim.Orden, e.activa
	dur, _ := DuracionDe(pl.Anim)
	tiempo := func(f func(a *Anim, v *float64)) func(int) {
		return func(ms int) {
			e.cambiar(func() {
				e.m.PonerTiempoAnim(activa, id, k, func(a *Anim) { f(a, tiempoOpcional(float64(ms))) })
				e.panelAlDia()
			}, true)
		}
	}
	objs := []fyne.CanvasObject{
		nuevoPasoAnim(pl.Paso),
		nombre,
		nuevaEtiquetaCategoria(e.t(clavesCategoria[pl.Categoria])),
		e.selectorPanel(e.ctx.Traducir("slides.anim.effectOf", i18n.Vars{"label": rotulo}), anchoSelectEfecto,
			e.efectosDe(pl.Categoria), pl.Anim.Tipo, false,
			func(s string) { e.cambiar(func() { e.m.PonerEfecto(e.activa, id, k, s) }, true) }),
		e.selectorPanel(e.ctx.Traducir("slides.anim.triggerOf", i18n.Vars{"label": rotulo}), anchoSelectDisparo,
			disparos, disparo, i == 0,
			func(s string) { e.cambiar(func() { e.m.PonerDisparo(e.activa, id, k, s) }, true) }),
		e.campoSegundos(e.t("slides.anim.duration"), e.ctx.Traducir("slides.anim.durationOf", i18n.Vars{"label": rotulo}),
			dur, durMax, pl.Anim.Tipo == "appear" || pl.Anim.Tipo == "disappear",
			tiempo(func(a *Anim, v *float64) { a.Dur = v })),
		e.campoSegundos(e.t("slides.anim.delay"), e.ctx.Traducir("slides.anim.delayOf", i18n.Vars{"label": rotulo}),
			RetardoDe(pl.Anim), durMax, false,
			tiempo(func(a *Anim, v *float64) { a.Retardo = v })),
		boton(iconos.EdChevronArriba, "slides.anim.moveUp", i == 0, func() { e.m.MoverAnim(e.activa, orden, -1) }),
		boton(iconos.EdChevronAbajo, "slides.anim.moveDown", i == n-1, func() { e.m.MoverAnim(e.activa, orden, 1) }),
		boton(iconos.EdCerrar, "slides.anim.remove", false, func() { e.m.QuitarAnim(e.activa, id, k) }),
	}
	return container.New(filaSecuencia{}, objs...)
}

// filaSecuencia coloca la fila: el nombre es el `flex-1` (el segundo hijo). Donde no caben
// todos en una línea, el nombre y los tres botones van en la primera y el resto debajo.
type filaSecuencia struct{}

// botonesSecuencia son los del final: subir, bajar y quitar.
const botonesSecuencia = 3

var (
	huecoSecuencia   = tema.Espacio(1.5)
	margenSecuencia  = tema.Espacio(1)
	rellenoSecuencia = tema.Espacio(0.5)
	// nombreSecuencia es lo menos que se deja al nombre antes de partir la fila.
	nombreSecuencia = tema.Espacio(24)
)

// lineas reparte los hijos a ese ancho: qué va en cada línea.
func (filaSecuencia) lineas(objs []fyne.CanvasObject, ancho float32) [][]int {
	util := ancho - 2*margenSecuencia
	fijos := nombreSecuencia
	for i, o := range objs {
		if i != 1 {
			fijos += o.MinSize().Width + huecoSecuencia
		}
	}
	todas := make([]int, len(objs))
	for i := range objs {
		todas[i] = i
	}
	n := len(objs) - botonesSecuencia
	if fijos <= util || ancho <= 0 {
		return [][]int{todas}
	}
	lineas := [][]int{append([]int{0, 1, 2}, todas[n:]...)}
	x := float32(0)
	for _, i := range todas[3:n] {
		w := objs[i].MinSize().Width
		if x == 0 || x+huecoSecuencia+w > util {
			lineas, x = append(lineas, nil), 0
		}
		lineas[len(lineas)-1] = append(lineas[len(lineas)-1], i)
		x += w + huecoSecuencia
	}
	return lineas
}

func (filaSecuencia) alto(objs []fyne.CanvasObject) float32 {
	h := altoSelectPanel
	for _, o := range objs {
		h = max(h, o.MinSize().Height)
	}
	return h + 2*rellenoSecuencia
}

func (f filaSecuencia) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, f.alto(objs))
}

// AltoCon es el de las líneas que salgan a ese ancho.
func (f filaSecuencia) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return float32(len(f.lineas(objs, ancho))) * f.alto(objs)
}

func (f filaSecuencia) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	alto := f.alto(objs)
	for j, linea := range f.lineas(objs, t.Width) {
		x, fijos := margenSecuencia, 2*margenSecuencia
		for _, i := range linea {
			if i != 1 {
				fijos += objs[i].MinSize().Width + huecoSecuencia
			}
		}
		for _, i := range linea {
			m := objs[i].MinSize()
			if i == 1 {
				m.Width = max(t.Width-fijos, 0)
			}
			objs[i].Move(fyne.NewPos(x, float32(j)*alto+(alto-m.Height)/2))
			objs[i].Resize(m)
			x += m.Width + huecoSecuencia
		}
	}
}

// pasoAnim es el círculo del paso: `grid h-5 w-5 rounded-full text-2xs font-semibold
// text-white` sobre el acento.
func nuevoPasoAnim(paso int) fyne.CanvasObject {
	lado := tema.Espacio(5)
	fondo := canvas.NewCircle(color.Transparent)
	t := ui.Texto(strconv.Itoa(paso), tema.Texto2XS, ui.SemiNegrita, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	return container.New(&centrado{lado: lado, fondo: fondo}, fondo, t)
}

// centrado es un cuadrado de `lado` con el primer hijo a todo el tamaño y el texto en
// el centro. El círculo va en `primary`, resuelto en Layout: es lo que Fyne vuelve a
// llamar en cada contenedor al cambiar de tema, y el panel no se recompone entonces.
type centrado struct {
	lado  float32
	fondo *canvas.Circle
}

func (c *centrado) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(c.lado, c.lado) }

func (c *centrado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if acento := tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())); c.fondo.FillColor != acento {
		c.fondo.FillColor = acento
		c.fondo.Refresh()
	}
	objs[0].Resize(t)
	if tx, ok := objs[1].(*canvas.Text); ok {
		m := ui.Medir(tx.Text, tema.Texto2XS, ui.SemiNegrita)
		ui.ColocarTexto(tx, tema.Texto2XS, (t.Width-m.Width)/2, (t.Height-tema.Texto2XS.Linea)/2)
	}
}

// nuevaEtiquetaCategoria es `border-border text-text-muted text-2xs rounded-sm border
// px-1 leading-4`.
func nuevaEtiquetaCategoria(texto string) fyne.CanvasObject {
	e := tema.Escalon{Tam: tema.Texto2XS.Tam, Linea: 14}
	// El relleno es el del panel: `ui.Caja` pinta el borde como una caja entera debajo,
	// y un relleno transparente la dejaría ver. Los colores, en Layout (ver pintar).
	caja := ui.NuevaCaja(color.NRGBA{}, color.NRGBA{A: 1}, tema.RadioSM)
	t := ui.Texto(texto, e, ui.Normal, color.NRGBA{})
	ancho := ui.Medir(texto, e, ui.Normal).Width + 2*tema.Espacio(1) + 2*tema.Borde
	l := &etiquetaLayout{ancho: ancho, e: e, caja: caja, texto: t}
	l.pintar()
	return container.New(l, append(caja.Objetos(), t)...)
}

type etiquetaLayout struct {
	ancho float32
	e     tema.Escalon
	caja  *ui.Caja
	texto *canvas.Text
	// v es la variante con que se pintó, y pintada si ya se pintó alguna vez.
	v       tema.Variante
	pintada bool
}

// pintar resuelve el papel, el borde y la tinta con la variante en vigor. Va también en
// Layout, que es lo que Fyne vuelve a llamar en cada contenedor al cambiar de tema.
func (l *etiquetaLayout) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if l.pintada && v == l.v {
		return
	}
	l.v, l.pintada = v, true
	l.caja.Pintar(tema.Color("surface", v), tema.Color("border", v))
	l.texto.Color = tema.Color("text-muted", v)
	l.texto.Refresh()
}

func (l *etiquetaLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.ancho, l.e.Linea+2*tema.Borde)
}

func (l *etiquetaLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.pintar()
	n := len(objs) - 1
	objs[0].Resize(t)
	if n == 2 {
		objs[1].Move(fyne.NewPos(tema.Borde, tema.Borde))
		objs[1].Resize(fyne.NewSize(t.Width-2*tema.Borde, t.Height-2*tema.Borde))
	}
	if tx, ok := objs[n].(*canvas.Text); ok {
		ui.ColocarTexto(tx, l.e, tema.Borde+tema.Espacio(1), tema.Borde)
	}
}

// ---- el botón de los paneles ----

// botonPanel es el botón de un panel: `text-text-muted hover:bg-bg-subtle rounded-sm`,
// con texto (`h-6 min-h-[24px] gap-1 px-2 text-xs`, icono `sm`) o solo icono (`h-6 w-6`,
// icono `md`), y `disabled:opacity-30`.
//
// Contorno es la variante de «Cerrar patrón»: `h-6 border border-border bg-surface
// text-text hover:bg-bg-subtle`, sin el `min-h-[24px]` (21 de alto).
type botonPanel struct {
	widget.BaseWidget
	Icono    iconos.Ed
	Texto    string
	Rotulo   string
	AlPulsar func()
	Inerte   bool
	Contorno bool
	encima   bool
	enfocado bool
}

var (
	_ fyne.Tappable     = (*botonPanel)(nil)
	_ fyne.Focusable    = (*botonPanel)(nil)
	_ desktop.Hoverable = (*botonPanel)(nil)
)

func nuevoBotonPanel(i iconos.Ed, texto, rotulo string, alPulsar func()) *botonPanel {
	b := &botonPanel{Icono: i, Texto: texto, Rotulo: rotulo, AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonPanel) lado() float32 {
	if b.Icono == iconos.EdNinguno {
		return 0
	}
	if b.Texto == "" {
		return 16 // `size="md"`
	}
	return 14 // `size="sm"`
}

// hueco es el `gap-1` entre el icono y el rótulo: sin icono no hay.
func (b *botonPanel) hueco() float32 {
	if b.Icono == iconos.EdNinguno {
		return 0
	}
	return tema.Espacio(1)
}

// MinSize: con texto, `px-2`, el icono, `gap-1` y el rótulo a 24 de alto; solo icono,
// el `h-6 w-6`. Con el dedo, 44: lo pone `data-suelo-tactil` en la web.
func (b *botonPanel) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	if b.Texto == "" {
		return fyne.NewSquareSize(ui.SueloTactil(ladoBotonFila))
	}
	ancho := 2*tema.Espacio(2) + b.lado() + b.hueco() + ui.Medir(b.Texto, tema.TextoXS, ui.Normal).Width
	if b.Contorno {
		return fyne.NewSize(ui.SueloTactil(ancho+2*tema.Borde), ui.SueloTactil(tema.Espacio(6)))
	}
	return fyne.NewSize(ui.SueloTactil(ancho), ui.SueloTactil(botonPanelXS))
}

func (b *botonPanel) Tapped(*fyne.PointEvent) {
	if !b.Inerte && b.AlPulsar != nil {
		b.AlPulsar()
	}
}

func (b *botonPanel) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonPanel) MouseMoved(*desktop.MouseEvent) {}
func (b *botonPanel) MouseOut()                      { b.encima = false; b.Refresh() }
func (b *botonPanel) FocusGained()                   { b.enfocado = true; b.Refresh() }
func (b *botonPanel) FocusLost()                     { b.enfocado = false; b.Refresh() }
func (b *botonPanel) TypedRune(r rune) {
	if r == ' ' {
		b.Tapped(nil)
	}
}

func (b *botonPanel) TypedKey(ev *fyne.KeyEvent) {
	if ui.SubirEscape(b, ev) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if ev.Name == fyne.KeyReturn || ev.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}

func (b *botonPanel) AccessibilityLabel() string             { return b.Rotulo }
func (b *botonPanel) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (b *botonPanel) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonPanelRenderer{
		b:     b,
		aro:   ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
		caja:  ui.NuevaCaja(color.NRGBA{}, bordeContorno(b.Contorno, v), tema.RadioSM),
		texto: ui.Texto(b.Texto, tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
	}
	if b.Icono != iconos.EdNinguno { // el catálogo no tiene ruta para «ninguno»
		r.glifo = iconos.TrazoEd(b.Icono, b.lado(), "text-muted", v)
	}
	r.Refresh()
	return r
}

type botonPanelRenderer struct {
	b     *botonPanel
	aro   *ui.Aro
	caja  *ui.Caja
	glifo *iconos.Dibujo // nil sin icono
	texto *canvas.Text
}

func (r *botonPanelRenderer) MinSize() fyne.Size { return r.b.MinSize() }
func (r *botonPanelRenderer) Objects() []fyne.CanvasObject {
	objs := append(r.aro.Objetos(), r.caja.Objetos()...)
	if r.glifo != nil {
		objs = append(objs, r.glifo.Objeto())
	}
	return append(objs, r.texto)
}
func (r *botonPanelRenderer) Destroy() {}

func (r *botonPanelRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	l := r.b.lado()
	x := tema.Espacio(2)
	if r.b.Contorno {
		x += tema.Borde
	}
	if r.b.Texto == "" {
		x = (t.Width - l) / 2
	}
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-l)/2, l)
	}
	ui.ColocarTexto(r.texto, tema.TextoXS, x+l+r.b.hueco(), (t.Height-tema.TextoXS.Linea)/2)
}

func (r *botonPanelRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := color.NRGBA{}
	if r.b.encima && !r.b.Inerte {
		fondo = tema.Color("bg-subtle", v)
		if r.b.Texto == "" {
			fondo = tema.Color("selected", v) // `hover:bg-selected` en los de fila
		}
	}
	tinta, borde := tema.Color("text-muted", v), color.NRGBA{}
	if r.b.Contorno {
		tinta, borde = tema.Color("text", v), tema.Color("border", v)
		if !r.b.encima {
			fondo = tema.Color("surface", v)
		}
	}
	if r.b.Inerte {
		tinta.A = uint8(float32(tinta.A) * 0.3)
	}
	r.caja.Pintar(fondo, borde)
	if r.glifo != nil {
		r.glifo.TenirCon(tinta)
	}
	r.texto.Color = tinta
	r.texto.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.b.enfocado)
	r.Layout(r.b.Size())
}

// bordeContorno es el borde con el que nace la caja del botón: `ui.Caja` decide al nacer
// si lo pinta, así que el de «Contorno» tiene que llevarlo desde el principio.
func bordeContorno(contorno bool, v tema.Variante) color.NRGBA {
	if contorno {
		return tema.Color("border", v)
	}
	return color.NRGBA{}
}
