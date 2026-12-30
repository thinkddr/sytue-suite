// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El diálogo de la TABLA DINÁMICA, como `PivotModal.tsx`: el origen y el destino, las
// cuatro zonas —Filtros, Columnas, Filas y Valores— con sus campos y las opciones de
// cada uno, y su diseño. No calcula nada: manda `pivot` con la definición, como la web.

// zonasDinamica son las cuatro zonas, en el orden de la web.
var zonasDinamica = []struct{ id, clave string }{
	{"filters", "pivot.zone.filters"}, {"cols", "layout.columns"}, {"rows", "common.rows"}, {"values", "common.values"},
}

// Las opciones de los selectores del diálogo, con su clave.
var (
	gruposDinamica  = []string{"none", "years", "quarters", "months", "days", "range", "items"}
	mostrarDinamica = map[string]string{
		"normal": "pivot.show.normal", "pctGrand": "pivot.show.pctGrand", "pctCol": "pivot.show.pctCol",
		"pctRow": "pivot.show.pctRow", "pctParent": "pivot.show.pctParent",
		"pctParentCol": "pivot.show.pctParentCol", "pctParentOf": "pivot.show.pctParentOf", "pctOf": "pivot.show.pctOf",
		"diff": "pivot.show.diff", "pctDiff": "pivot.show.pctDiff", "running": "pivot.show.running",
		"pctRunning": "pivot.show.pctRunning", "rankAsc": "pivot.show.rankAsc", "rankDesc": "pivot.show.rankDesc",
		"index": "pivot.show.index",
	}
	filtrosDinamica = map[string]string{
		"top": "sheet.cond.topN", "bottom": "sheet.cond.bottomN",
		"topPct": "pivot.where.topPct", "bottomPct": "pivot.where.bottomPct",
		"topSum": "pivot.where.topSum", "bottomSum": "pivot.where.bottomSum",
		"gt": "filtro.op.gt", "ge": "filtro.op.ge", "lt": "filtro.op.lt", "le": "filtro.op.le",
		"eq": "filtro.op.eq", "ne": "filtro.op.ne", "between": "filtro.op.between", "notBetween": "filtro.op.notBetween",
	}
	rotulosPorTexto = map[string]string{
		"is": "filtro.op.eq", "isNot": "filtro.op.ne", "begins": "filtro.op.begins", "notBegins": "pivot.text.notBegins",
		"ends": "filtro.op.ends", "notEnds": "pivot.text.notEnds", "contains": "filtro.op.contains", "notContains": "filtro.op.notContains",
	}
	fnDinamica = map[string]string{
		"sum": "query.agg.sum", "count": "pivot.agg.count", "avg": "query.agg.avg", "max": "query.agg.max",
		"min": "query.agg.min", "product": "pivot.agg.product", "countNums": "pivot.agg.countNums",
		"stdev": "pivot.agg.stdev", "stdevp": "pivot.agg.stdevp", "var": "pivot.agg.var", "varp": "pivot.agg.varp",
	}
	// formatosDinamica son NUMFMT_PRESETS: el formato de un campo de valores.
	formatosDinamica = []struct{ id, clave string }{
		{"general", "numfmt.general"},
		{"number", "numfmt.number"},
		{"thousands", "sheet.mask.thousands"},
		{"currency", "numfmt.currency"},
		{"percent", "sheet.mask.percent"},
		{"date", "numfmt.date"},
	}
)

// Las medidas del diálogo, de PivotModal.tsx.
var (
	huecoDialogoDinamica = tema.Espacio(3)   // gap-3
	huecoZona            = tema.Espacio(1.5) // gap-1.5
	rellenoZona          = tema.Espacio(2)   // p-2
	ladoBotonCampo       = tema.Espacio(5)   // h-5 w-5
)

// botonDinamica es «Tabla dinámica» de la cinta: edita la del ancla o crea una.
func (lz *Lienzo) botonDinamica(c *editor.Contexto) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(iconos.EdTabla, c.Traducir("data.pivot"), func() { lz.abrirDinamica(c) })
	b.Inerte = c.SoloLectura
	return b
}

// borradorDinamica es `newPivotDraft`: una definición nueva con el destino dos columnas
// a la derecha del origen.
func borradorDinamica(origen string) analisis.Dinamica {
	d := analisis.Dinamica{Source: origen}
	d.Rows, d.Cols, d.Values = []analisis.CampoDinamica{}, []analisis.CampoDinamica{}, []analisis.ValorDinamica{}
	col, fila := 7, 0
	if r, ok := formula.ParseRangeRef(origen); ok {
		col, fila = min(r.C2+2, 25), r.R1
	}
	d.Anchor = Ref(col, fila)
	return d
}

// abrirDinamica abre el diálogo.
func (lz *Lienzo) abrirDinamica(c *editor.Contexto) {
	s := lz.Rejilla.sel
	f := &formDinamica{d: borradorDinamica(rangoTexto(lz.Rejilla))}
	if d := lz.Libro.DinamicaEn(s.C, s.F); d != nil {
		f.d, f.editando = copiaDinamica(*d), true
		f.d.Range = ""
	}
	cv := fyne.CurrentApp().Driver().CanvasForObject(lz)
	if cv == nil {
		return
	}
	var dlg *ui.Dialogo
	zonas := container.New(ui.Columna{})
	// Actualizar y eliminar a la izquierda en escritorio; en el teléfono, una pareja encima
	// de Cancelar | Crear (`ui.PieAcciones`, el pie de Modal.tsx).
	izquierda := 0
	if f.editando {
		izquierda = 2
	}
	pie := container.New(ui.PieAcciones{Hueco: tema.Espacio(2), Izquierda: izquierda})
	origen := ui.NuevaEntrada("").ConPropia(campoPanel)
	origen.PonerTexto(f.d.Source)
	destino := ui.NuevaEntrada("").ConPropia(campoPanel)
	destino.PonerTexto(f.d.Anchor)
	var rehacer func()
	rehacer = func() {
		zonas.Objects = lz.zonasDinamica(c, f, cv.Size().Width, rehacer)
		zonas.Refresh()
		f.alValidar()
		if dlg != nil {
			dlg.Recolocar()
		}
	}
	f.alValidar = func() {
		pie.Objects = lz.pieDinamica(c, f, func() { dlg.Cerrar() })
		pie.Refresh()
	}
	origen.AlCambiar(func(t string) { f.d.Source = t; rehacer() })
	destino.AlCambiar(func(t string) { f.d.Anchor = t; rehacer() })
	// `grid-cols-1 sm:grid-cols-2`: por debajo de `sm`, una columna (a 165 los rótulos
	// no cabían y se montaban).
	columnas := 2
	if cv.Size().Width > 0 && cv.Size().Width < ui.CorteSM {
		columnas = 1
	}
	arriba := container.New(&ui.Rejilla{Fijas: columnas, Hueco: huecoDialogoDinamica},
		ui.GrupoCampo(c.Traducir("data.pivot.source"), false, origen, "", ""),
		ui.GrupoCampo(c.Traducir("data.targetTopLeft"), false, destino, "", ""))
	titulo := c.Traducir("data.pivot")
	if f.editando {
		titulo = c.Traducir("pivot.edit")
	}
	dlg = ui.NuevoDialogo(titulo, container.New(ui.Columna{Hueco: huecoDialogoDinamica}, arriba, zonas)).Con(ui.DialogoLG, pie)
	rehacer()
	dlg.Mostrar(cv)
}

// formDinamica es el borrador del diálogo: la definición, qué campo tiene sus opciones
// abiertas («rows:0») y si se edita una que ya existe.
type formDinamica struct {
	d        analisis.Dinamica
	abierto  string
	editando bool
	// alValidar repinta solo el pie: lo llama lo que se escribe, para no perder el cursor.
	alValidar func()
}

// copiaDinamica es una copia sin compartir listas: el borrador se edita sin tocar el
// libro hasta que se aplica.
func copiaDinamica(d analisis.Dinamica) analisis.Dinamica {
	b, _ := json.Marshal(d)
	var x analisis.Dinamica
	_ = json.Unmarshal(b, &x)
	if x.Rows == nil {
		x.Rows = []analisis.CampoDinamica{}
	}
	if x.Cols == nil {
		x.Cols = []analisis.CampoDinamica{}
	}
	if x.Values == nil {
		x.Values = []analisis.ValorDinamica{}
	}
	return x
}

// valido es el `valid` de la web: rangos que se leen, un origen con encabezados y
// algún campo puesto, y los calculados que se entienden.
func (f *formDinamica) valido(cabeceras []string, rejilla [][]formula.Value) bool {
	_, ok1 := formula.ParseRangeRef(f.d.Source)
	_, ok2 := formula.ParseRangeRef(f.d.Anchor)
	mal := func(v analisis.ValorDinamica) bool {
		return v.Formula != "" && !analisis.CalculoVale(v.Formula, nombresPropios(rejilla))
	}
	return ok1 && ok2 && len(cabeceras) > 0 && len(f.d.Rows)+len(f.d.Cols)+len(f.d.Values) > 0 &&
		!slices.ContainsFunc(f.d.Values, mal) && !f.sinPromedio() && f.elementosValen(rejilla)
}

// cabecerasDinamica son los nombres de los campos del origen (la primera fila) y lo leído.
func (lz *Lienzo) cabecerasDinamica(c *editor.Contexto, f *formDinamica) ([]string, [][]formula.Value) {
	rejilla := lz.Libro.valoresRango(f.d.Source, f.d.SourceSheet)
	if len(rejilla) == 0 {
		return nil, nil
	}
	out := make([]string, len(rejilla[0]))
	for i, h := range rejilla[0] {
		out[i] = formula.Display(h)
		if strings.TrimSpace(out[i]) == "" {
			out[i] = c.Traducir("common.columnN", i18n.Vars{"n": i + 1})
		}
	}
	return out, rejilla
}

// pieDinamica son las acciones: actualizar y quitar (al editar) a la izquierda, y
// cancelar y crear o aplicar a la derecha.
func (lz *Lienzo) pieDinamica(c *editor.Contexto, f *formDinamica, cerrar func()) []fyne.CanvasObject {
	cab, rejilla := lz.cabecerasDinamica(c, f)
	var izq []fyne.CanvasObject
	if f.editando {
		nombre := f.d.Name
		act := ui.NuevoBoton(c.Traducir("pivot.refresh"), func() { c.Mandar(CmdDinamicaAct, nombre); cerrar() }).Con(ui.Secundario, ui.TallaSM)
		act.Icono = iconos.Rotar
		izq = append(izq, act,
			ui.NuevoBoton(c.Traducir("pivot.delete"), func() { c.Mandar(CmdDinamicaQuitarla, nombre); cerrar() }).Con(ui.Peligro, ui.TallaSM))
	}
	rotulo := c.Traducir("data.pivot.create")
	if f.editando {
		rotulo = c.Traducir("action.apply")
	}
	crear := ui.NuevoBoton(rotulo, func() {
		if !f.valido(cab, rejilla) {
			return
		}
		d := copiaDinamica(f.d)
		d.Source, d.Anchor = strings.ToUpper(strings.TrimSpace(d.Source)), strings.ToUpper(strings.TrimSpace(d.Anchor))
		b, _ := json.Marshal(d)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		if d.Name == "" {
			delete(m, "name")
		}
		b, _ = json.Marshal(m)
		c.Mandar(CmdDinamica, string(b))
		cerrar()
	}).Con(ui.Primario, ui.TallaSM)
	crear.Inerte = !f.valido(cab, rejilla)
	return append(izq, ui.NuevoBoton(c.Traducir("action.cancel"), cerrar).Con(ui.Secundario, ui.TallaSM), crear)
}

// zonasDinamica es lo que depende del origen: las cuatro zonas (o el aviso) y el diseño.
func (lz *Lienzo) zonasDinamica(c *editor.Contexto, f *formDinamica, ventana float32, rehacer func()) []fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cab, rejilla := lz.cabecerasDinamica(c, f)
	var out []fyne.CanvasObject
	if len(cab) == 0 {
		return []fyne.CanvasObject{ui.NuevoParrafo(c.Traducir("data.pivot.pickFields"), tema.TextoSM, ui.Normal, "text-subtle", v)}
	}
	var cajas []fyne.CanvasObject
	for _, z := range zonasDinamica {
		cajas = append(cajas, lz.zonaDinamica(c, f, z.id, z.clave, cab, rejilla, rehacer, v))
	}
	rej := ui.RejillaTarjetas(ventana, huecoDialogoDinamica, ui.Cortes{1, 2})
	out = append(out, container.New(&rej, cajas...))
	if len(f.d.Rows)+len(f.d.Cols)+len(f.d.Values) == 0 {
		out = append(out, ui.NuevoParrafo(c.Traducir("pivot.empty"), tema.TextoSM, ui.Normal, "text-subtle", v))
	}
	if f.sinPromedio() {
		out = append(out, ui.NuevoParrafo(c.Traducir("pivot.calcItem.fn"), tema.TextoXS, ui.Normal, "danger-text", v))
	}
	out = append(out, f.diseno(c, ventana, rehacer)...)
	return []fyne.CanvasObject{container.New(ui.Columna{Hueco: huecoDialogoDinamica}, out...)}
}

// camposDe son los campos de una zona como referencias de campo (los valores, por su
// columna), y ponerCampos los vuelve a dejar.
func (f *formDinamica) camposDe(z string) []analisis.CampoDinamica {
	switch z {
	case "filters":
		return f.d.Filters
	case "cols":
		return f.d.Cols
	case "rows":
		return f.d.Rows
	}
	return nil
}

func (f *formDinamica) ponerCampos(z string, l []analisis.CampoDinamica) {
	switch z {
	case "filters":
		f.d.Filters = l
	case "cols":
		f.d.Cols = l
	case "rows":
		f.d.Rows = l
	}
}

// zonaDinamica es una de las cuatro zonas: su título, sus campos y «Añadir campo».
func (lz *Lienzo) zonaDinamica(c *editor.Contexto, f *formDinamica, z, clave string, cab []string,
	rejilla [][]formula.Value, rehacer func(), v tema.Variante,
) fyne.CanvasObject {
	filas := []fyne.CanvasObject{ui.NuevoParrafo(c.Traducir(clave), tema.TextoXS, ui.Medio, "text", v)}
	n := len(f.d.Values)
	if z != "values" {
		n = len(f.camposDe(z))
	}
	for i := range n {
		id := z + ":" + strconv.Itoa(i)
		var nombre string
		var mover func(dir int)
		var quitar func()
		var opciones fyne.CanvasObject
		if z == "values" {
			nombre = f.nombresValores(c, cab)[i]
			sitios := make([]int, n)
			for k := range sitios {
				sitios[k] = k
			}
			mover = func(dir int) { f.d.DefDinamica = f.d.ConValores(moverEn(sitios, i, dir)) }
			quitar = func() { f.d.DefDinamica = f.d.ConValores(slices.Delete(sitios, i, i+1)) }
			if f.abierto == id {
				opciones = lz.opcionesValor(c, f, i, cab, rejilla, rehacer)
			}
		} else {
			campos := f.camposDe(z)
			nombre = nombreCampoDinamica(c, cab, campos[i].Field)
			mover = func(dir int) { f.ponerCampos(z, moverEn(f.camposDe(z), i, dir)) }
			quitar = func() { f.ponerCampos(z, slices.Delete(slices.Clone(f.camposDe(z)), i, i+1)) }
			if f.abierto == id {
				opciones = lz.opcionesCampo(c, f, z, i, cab, rejilla, rehacer)
			}
		}
		filas = append(filas, filaCampo(c, nombre, i, n, func() {
			if f.abierto == id {
				f.abierto = ""
			} else {
				f.abierto = id
			}
			rehacer()
		}, func(dir int) { mover(dir); f.abierto = ""; rehacer() }, func() { quitar(); f.abierto = ""; rehacer() }, opciones, v))
	}
	campos := append([]string{c.Traducir("pivot.addField")}, cab...)
	if z == "values" {
		campos = append(campos, c.Traducir("pivot.calc.add"))
	}
	anadir := ui.NuevoSelector(campos, func(k int) {
		switch {
		case k <= 0:
			return
		case k > len(cab):
			f.anadirCalculo(c, cab)
		case z == "values":
			f.d.Values = append(slices.Clone(f.d.Values), analisis.ValorDinamica{Field: k - 1, Fn: "sum"})
		default:
			f.ponerCampos(z, append(slices.Clone(f.camposDe(z)), analisis.CampoDinamica{Field: k - 1}))
		}
		rehacer()
	}).Con(ui.CampoSM)
	filas = append(filas, anadir)
	return cajaZona(container.New(ui.Columna{Hueco: huecoZona}, filas...), v)
}

// moverEn mueve el elemento i una posición arriba (−1) o abajo (+1).
func moverEn[T any](l []T, i, dir int) []T {
	out := slices.Clone(l)
	j := i + dir
	if j < 0 || j >= len(out) {
		return out
	}
	out[i], out[j] = out[j], out[i]
	return out
}

// filaCampo es un campo de una zona: `bg-bg-subtle rounded-sm px-1.5 py-1` con su nombre
// (que abre sus opciones), sus flechas y el aspa; y debajo, si están abiertas, las
// opciones.
func filaCampo(c *editor.Contexto, nombre string, i, n int, abrir func(), mover func(int), quitar func(),
	opciones fyne.CanvasObject, v tema.Variante,
) fyne.CanvasObject {
	boton := func(ic iconos.Icono, rotulo string, inerte bool, fn func()) fyne.CanvasObject {
		b := ui.NuevoBotonIcono(ic, rotulo, fn)
		b.Lado, b.TamIcono, b.FondoEncima = ladoBotonCampo, iconos.TallaXS, "selected"
		b.Inerte = inerte
		return b
	}
	titulo := ui.NuevoEnlace(nombre, tema.TextoXS, ui.Normal, "text", abrir)
	titulo.Boton, titulo.Nombre = true, c.Traducir("pivot.field.options", i18n.Vars{"field": nombre})
	cabeza := container.New(fila{hueco: tema.Espacio(1), elastico: 0},
		container.New(anchoCero{}, titulo), // `truncate`: el nombre se corta, no empuja
		boton(iconos.ChevronArriba, c.Traducir("pivot.field.up"), i == 0, func() { mover(-1) }),
		boton(iconos.ChevronAbajo, c.Traducir("pivot.field.down"), i == n-1, func() { mover(1) }),
		boton(iconos.Cerrar, c.Traducir("pivot.field.remove", i18n.Vars{"field": nombre}), false, quitar),
	)
	dentro := []fyne.CanvasObject{cabeza}
	if opciones != nil {
		dentro = append(dentro, opciones)
	}
	fondo := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("bg-subtle", v), tema.RadioSM)
	return ui.DentroDeCaja(fondo, ui.MargenXY(tema.Espacio(1.5), tema.Espacio(1)), container.New(ui.Columna{Hueco: huecoZona}, dentro...))
}

// cajaZona es la `section` de una zona: `border-border rounded-md border p-2`, sin fondo,
// dentro del diálogo: la caja hueca de ui, que deja ver el panel y compone su borde
// sobre él (ver `recuadro`).
func cajaZona(dentro fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	c := ui.NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioMD).ConTrazo()
	return ui.DentroDeCaja(c, ui.MargenXY(rellenoZona+tema.Borde, rellenoZona+tema.Borde), dentro)
}

// etiquetado es `Lbl`: el rótulo `sytue-meta-dense` encima de su control.
func etiquetado(rotulo string, o fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, ui.NuevoParrafo(rotulo, tema.Texto2XS, ui.Normal, "text-subtle", v), o)
}

// selectorDe es un `<Select size="sm">` de opciones (valor, clave) con la elegida.
func selectorDe(c *editor.Contexto, valores, claves []string, actual string, elegir func(string)) *ui.Selector {
	rotulos := make([]string, len(claves))
	for i, k := range claves {
		rotulos[i] = c.Traducir(k)
	}
	s := ui.NuevoSelector(rotulos, func(i int) { elegir(valores[i]) }).Con(ui.CampoSM)
	s.Elegida = max(0, slices.Index(valores, actual))
	return s
}

// opcionesCampo son las de un campo de filas, columnas o filtros: agrupar, el orden
// (salvo en filtros), el intervalo si se agrupan números, y los elementos que se ven.
func (lz *Lienzo) opcionesCampo(c *editor.Contexto, f *formDinamica, z string, i int, cab []string,
	rejilla [][]formula.Value, rehacer func(),
) fyne.CanvasObject {
	campo := f.camposDe(z)[i]
	poner := func(nuevo analisis.CampoDinamica) {
		l := slices.Clone(f.camposDe(z))
		l[i] = nuevo
		f.ponerCampos(z, l)
	}
	grupo := "none"
	switch {
	case campo.Groups != nil:
		grupo = "items"
	case campo.Bin != nil:
		grupo = "range"
	case campo.Date != "":
		grupo = campo.Date
	}
	claves := make([]string, len(gruposDinamica))
	for k, g := range gruposDinamica {
		claves[k] = "pivot.group." + g
	}
	arriba := []fyne.CanvasObject{etiquetado(c.Traducir("pivot.group"), selectorDe(c, gruposDinamica, claves, grupo, func(g string) {
		// Los ocultos eran de la otra agrupación.
		campo.Date, campo.Bin, campo.Groups, campo.Hidden, campo.Calc = "", nil, nil, nil, nil
		switch {
		case g == "items":
			campo.Groups = []analisis.GrupoDinamica{}
		case g == "range":
			campo.Bin = &analisis.Intervalo{Start: 0, End: 100, Step: 10}
		case g != "none":
			campo.Date = g
		}
		poner(campo)
		rehacer()
	}))}
	if z != "filters" {
		orden := "asc"
		if campo.Order == "desc" {
			orden = "desc"
		}
		arriba = append(arriba, etiquetado(c.Traducir("pivot.order"), selectorDe(c, []string{"asc", "desc"},
			[]string{"pivot.order.asc", "pivot.order.desc"}, orden, func(o string) {
				campo.Order = map[bool]string{true: "desc"}[o == "desc"]
				poner(campo)
				rehacer()
			})))
	}
	filas := []fyne.CanvasObject{container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona}, arriba...)}
	if campo.Bin != nil {
		filas = append(filas, porTramos(c, *campo.Bin, func(b analisis.Intervalo) {
			actual := f.camposDe(z)[i]
			actual.Bin = &b
			poner(actual)
		}))
	}
	if campo.Groups != nil {
		filas = append(filas, porMano(c, campo, rejilla, func(l []analisis.GrupoDinamica) {
			campo.Groups, campo.Hidden = l, nil
			poner(campo)
			rehacer()
		}))
	}
	if z != "filters" {
		filas = append(filas, porRotulo(c, campo, poner, rehacer), porFecha(c, campo, poner, rehacer))
	}
	if z != "filters" && len(f.d.Values) > 0 {
		filas = append(filas, porValor(c, campo, f.nombresValores(c, cab), poner, rehacer)...)
	}
	if z != "filters" && grupo == "none" {
		filas = append(filas, f.elementosCalculados(c, campo, rejilla, poner, rehacer)...)
	}
	filas = append(filas, queSeVen(c, rejilla, campo, func(oculto []string) {
		actual := f.camposDe(z)[i]
		actual.Hidden = oculto
		poner(actual)
	}))
	return container.New(ui.Columna{Hueco: huecoZona}, filas...)
}

// porTramos son las tres casillas de un campo agrupado por intervalos: de dónde, hasta dónde
// y de cuánto en cuánto.
func porTramos(c *editor.Contexto, b analisis.Intervalo, poner func(analisis.Intervalo)) fyne.CanvasObject {
	trio := make([]fyne.CanvasObject, 0, 3)
	for k, clave := range []string{"pivot.bin.start", "pivot.bin.end", "pivot.bin.step"} {
		trio = append(trio, entradaNumero(c, clave, []float64{b.Start, b.End, b.Step}[k], func(x float64) {
			switch {
			case k == 0:
				b.Start = x
			case k == 1:
				b.End = x
			case x <= 0:
				return
			default:
				b.Step = x
			}
			poner(b)
		}))
	}
	return container.New(&ui.Rejilla{Fijas: 3, Hueco: huecoZona}, trio...)
}

// queSeVen son los elementos de un campo, con una casilla cada uno.
func queSeVen(c *editor.Contexto, rejilla [][]formula.Value, campo analisis.CampoDinamica, poner func(ocultos []string)) fyne.CanvasObject {
	claves, rotulos := elementosDeCampo(c, rejilla, campo)
	ocultos := campo.Hidden
	casillas := make([]fyne.CanvasObject, 0, len(claves))
	for k, clave := range claves {
		ca := ui.NuevaCasilla(rotulos[k], func(si bool) {
			ocultos = slices.DeleteFunc(slices.Clone(ocultos), func(x string) bool { return x == clave })
			if !si {
				ocultos = append(ocultos, clave)
			}
			if len(ocultos) == 0 {
				ocultos = nil
			}
			poner(ocultos)
		})
		ca.Marcada = !slices.Contains(campo.Hidden, clave)
		casillas = append(casillas, ca)
	}
	lista := topeAlto(tema.Espacio(28)-2*(tema.Borde+tema.Espacio(1.5)), container.New(ui.Columna{}, casillas...))
	return etiquetado(c.Traducir("pivot.items"), recuadroCon("surface", lista))
}

// nombreCampoDinamica es el nombre de un campo del origen.
func nombreCampoDinamica(c *editor.Contexto, cab []string, campo int) string {
	if campo < len(cab) {
		return cab[campo]
	}
	return c.Traducir("common.columnN", i18n.Vars{"n": campo + 1})
}

// nombresValores son los de los campos de valores: el suyo o «Suma de Importe».
func (f *formDinamica) nombresValores(c *editor.Contexto, cab []string) []string {
	out := make([]string, len(f.d.Values))
	for i, v := range f.d.Values {
		out[i] = v.Nombre(rotulosDinamica(traductor(c)),
			func(campo int) string { return nombreCampoDinamica(c, cab, campo) })
	}
	return out
}

// elementosDeCampo son los elementos de un campo: sus claves y sus textos.
func elementosDeCampo(c *editor.Contexto, rejilla [][]formula.Value, campo analisis.CampoDinamica) (claves, rotulos []string) {
	return analisis.ElementosDinamica(rejilla, campo, rotulosDinamica(traductor(c)))
}

// entradaNumero es el `<Input type="number">` del diálogo: solo avisa de lo que es un número.
func entradaNumero(c *editor.Contexto, clave string, valor float64, poner func(float64)) fyne.CanvasObject {
	e := ui.NuevaEntrada("").ConPropia(campoPanel)
	e.PonerTexto(numeroEditable(&valor))
	e.AlCambiar(func(t string) {
		if x, ok := numeroEstricto(t); ok {
			poner(x)
		}
	})
	return etiquetado(c.Traducir(clave), e)
}

// selectorTextos es un `<Select size="sm">` de textos ya escritos, con el elegido.
func selectorTextos(textos []string, elegido int, elegir func(int)) *ui.Selector {
	s := ui.NuevoSelector(textos, elegir).Con(ui.CampoSM)
	s.Elegida = max(0, elegido)
	return s
}

// porValor es `ByValue`: el orden y el filtro de un campo por lo que da uno de los valores.
func porValor(c *editor.Contexto, campo analisis.CampoDinamica, valores []string,
	poner func(analisis.CampoDinamica), rehacer func(),
) []fyne.CanvasObject {
	orden, op := 0, 0
	claves := append(make([]string, 0, 1+len(analisis.FiltrosPorValor)), "pivot.where.none")
	if campo.By != nil {
		orden = *campo.By + 1
	}
	for i, x := range analisis.FiltrosPorValor {
		claves = append(claves, filtrosDinamica[x])
		if campo.Where != nil && campo.Where.Op == x {
			op = i + 1
		}
	}
	for i, k := range claves {
		claves[i] = c.Traducir(k)
	}
	cambiar := func(w *analisis.FiltroPorValor) {
		campo.Where = w
		poner(campo)
	}
	primera := container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona},
		etiquetado(c.Traducir("sheet.sort.by"), selectorTextos(append([]string{c.Traducir("pivot.sortBy.item")}, valores...), orden, func(k int) {
			campo.By = nil
			if k > 0 {
				k--
				campo.By = &k
			}
			poner(campo)
			rehacer()
		})),
		etiquetado(c.Traducir("pivot.where"), selectorTextos(claves, op, func(k int) {
			if k == 0 {
				cambiar(nil)
			} else {
				cambiar(filtroPorDefecto(campo.Where, analisis.FiltrosPorValor[k-1]))
			}
			rehacer()
		})))
	w := campo.Where
	if w == nil {
		return []fyne.CanvasObject{primera}
	}
	con := func(cambio func(*analisis.FiltroPorValor)) {
		x := *campo.Where
		cambio(&x)
		cambiar(&x)
	}
	clave, entre := "common.value", w.M != nil
	switch {
	case entre:
		clave = "pivot.bin.start"
	case w.Op == "top" || w.Op == "bottom":
		clave = "filtro.count"
	case strings.HasSuffix(w.Op, "Pct"):
		clave = "filtro.percent"
	}
	fila := []fyne.CanvasObject{
		etiquetado(c.Traducir("common.values"), selectorTextos(valores, w.By, func(k int) {
			con(func(x *analisis.FiltroPorValor) { x.By = k })
		})),
		entradaNumero(c, clave, w.N, func(n float64) { con(func(x *analisis.FiltroPorValor) { x.N = n }) }),
	}
	if entre {
		fila = append(fila, entradaNumero(c, "pivot.bin.end", *w.M, func(n float64) { con(func(x *analisis.FiltroPorValor) { x.M = &n }) }))
	}
	return []fyne.CanvasObject{primera, container.New(&ui.Rejilla{Fijas: len(fila), Hueco: huecoZona}, fila...)}
}

// filtroPorDefecto es el filtro con esa condición, con las cifras que ya tenía o las de Excel.
func filtroPorDefecto(antes *analisis.FiltroPorValor, op string) *analisis.FiltroPorValor {
	w := analisis.FiltroPorValor{Op: op, N: 100}
	if op == "top" || op == "bottom" {
		w.N = 10
	}
	if antes != nil {
		w.By, w.N = antes.By, antes.N
	}
	if op == "between" || op == "notBetween" {
		m := w.N
		if antes != nil && antes.M != nil {
			m = *antes.M
		}
		w.M = &m
	}
	return &w
}

// basesDinamica son los campos de filas y de columnas, contra los que se calcula un valor.
func (f *formDinamica) basesDinamica() []analisis.CampoDinamica {
	return append(slices.Clone(f.d.Rows), f.d.Cols...)
}

// opcionesBase es `BaseOptions`: el campo base y, si se compara, su elemento.
func (f *formDinamica) opcionesBase(c *editor.Contexto, i int, cab []string, rejilla [][]formula.Value, rehacer func()) []fyne.CanvasObject {
	vr, bases := f.d.Values[i], f.basesDinamica()
	poner := func(b analisis.BaseDinamica) {
		l := slices.Clone(f.d.Values)
		l[i].Base = &b
		f.d.Values = l
		rehacer()
	}
	puesta := -1
	nombres := make([]string, len(bases))
	for k, x := range bases {
		nombres[k] = nombreCampoDinamica(c, cab, x.Field)
		switch {
		case x.Groups != nil:
			nombres[k] += " (" + c.Traducir("pivot.group.items") + ")"
		case x.Date != "":
			nombres[k] += " (" + c.Traducir("pivot.group."+x.Date) + ")"
		}
		if puesta < 0 && vr.Base != nil && vr.Base.Es(x) {
			puesta = k
		}
	}
	quita := 0
	if puesta < 0 { // la base ya no está en la tabla: se dice y no se elige otra sola
		nombres, quita = append([]string{"—"}, nombres...), 1
	}
	deCampo := etiquetado(c.Traducir("pivot.base.field"), selectorTextos(nombres, puesta, func(k int) {
		if k -= quita; k >= 0 {
			poner(bases[k].Base())
		}
	}))
	if !slices.Contains(analisis.MostrarConElemento, vr.Show) {
		return []fyne.CanvasObject{deCampo}
	}
	textos, elegido := []string{c.Traducir("pivot.base.prev"), c.Traducir("pivot.base.next")}, 0
	var claves []string
	if puesta >= 0 {
		var rotulos []string
		claves, rotulos = elementosDeCampo(c, rejilla, bases[puesta])
		textos = append(textos, rotulos...)
		switch {
		case vr.Base.Item != nil:
			elegido = slices.Index(claves, *vr.Base.Item) + 2
		case vr.Base.To == "next":
			elegido = 1
		}
	}
	s := selectorTextos(textos, elegido, func(k int) {
		b := bases[puesta].Base()
		if k == 1 {
			b.To = "next"
		} else if k > 1 {
			b.Item = &claves[k-2]
		}
		poner(b)
	})
	s.Inerte(puesta < 0)
	return []fyne.CanvasObject{deCampo, etiquetado(c.Traducir("pivot.base.item"), s)}
}

// opcionesValor son las de un campo de valores: cómo se resume, cómo se muestra y contra
// qué, su formato y su nombre.
func (lz *Lienzo) opcionesValor(c *editor.Contexto, f *formDinamica, i int, cab []string,
	rejilla [][]formula.Value, rehacer func(),
) fyne.CanvasObject {
	vr := f.d.Values[i]
	poner := func(x analisis.ValorDinamica) {
		l := slices.Clone(f.d.Values)
		l[i] = x
		f.d.Values = l
	}
	claves := make([]string, len(analisis.FuncionesDinamica))
	for k, fn := range analisis.FuncionesDinamica {
		claves[k] = fnDinamica[fn]
	}
	mostrar := make([]string, len(analisis.MostrarDinamica))
	for k, s := range analisis.MostrarDinamica {
		mostrar[k] = mostrarDinamica[s]
	}
	show := vr.Show
	if show == "" {
		show = "normal"
	}
	fmtID := "general"
	if fm := formatoValor(vr); fm != nil {
		fmtID = fm.ID
	}
	ids, cls := make([]string, len(formatosDinamica)), make([]string, len(formatosDinamica))
	for k, x := range formatosDinamica {
		ids[k], cls[k] = x.id, x.clave
	}
	nombre := ui.NuevaEntrada("").ConPropia(campoPanel)
	nombre.PonerTexto(vr.Name)
	nombre.AlCambiar(func(t string) {
		x := f.d.Values[i]
		x.Name = map[bool]string{false: t}[strings.TrimSpace(t) == ""]
		poner(x)
	})
	var controles []fyne.CanvasObject
	if vr.Formula != "" {
		controles = f.campoFormula(c, f.d.Values[i].Formula, nombresPropios(rejilla), "pivot.calc.bad", func(t string) {
			l := slices.Clone(f.d.Values)
			l[i].Formula = t
			f.d.Values = l
		})
	} else {
		controles = append(controles, etiquetado(c.Traducir("pivot.fn"), selectorDe(c, analisis.FuncionesDinamica, claves, vr.Fn, func(fn string) {
			x := f.d.Values[i]
			x.Fn = fn
			poner(x)
			rehacer()
		})))
	}
	controles = append(controles,
		etiquetado(c.Traducir("pivot.show"), selectorDe(c, analisis.MostrarDinamica, mostrar, show, func(s string) {
			x := f.d.Values[i]
			x.Show = map[bool]string{false: s}[s == "normal"]
			if !slices.Contains(analisis.MostrarConBase, s) {
				x.Base = nil
			} else if b := f.basesDinamica(); x.Base == nil && len(b) > 0 {
				base := b[0].Base()
				x.Base = &base
			}
			poner(x)
			rehacer()
		})),
	)
	if slices.Contains(analisis.MostrarConBase, vr.Show) {
		controles = append(controles, f.opcionesBase(c, i, cab, rejilla, rehacer)...)
	}
	controles = append(controles,
		etiquetado(c.Traducir("pivot.format"), selectorDe(c, ids, cls, fmtID, func(id string) {
			x := f.d.Values[i]
			x.Fmt = nil
			if id != "general" {
				x.Fmt = FormatoNum{ID: id}
			}
			poner(x)
			rehacer()
		})),
		etiquetado(c.Traducir("common.name"), nombre),
	)
	return container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona}, controles...)
}

// anchoCero deja que su hijo encoja hasta nada: es el `min-w-0` que permite a un
// `truncate` cortar en vez de desbordar.
type anchoCero struct{}

func (anchoCero) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objs[0].MinSize().Height)
}

func (anchoCero) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}
