// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"encoding/json"
	"iter"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// Autofiltro es `SheetAutoFilter`: la fila de cabecera con los desplegables, las
// columnas que cubre y, por columna (su índice en texto), los valores EXCLUIDOS, que son
// los que ocultan filas. Se trata como inmutable: cambiarlo es poner otro.
type Autofiltro struct {
	Row  int                 `json:"row"`
	C1   int                 `json:"c1"`
	C2   int                 `json:"c2"`
	Excl map[string][]string `json:"excl,omitempty"`
	// Cond es la condición por columna (mayor que, contiene, N superiores, color…), con
	// las mismas claves que Excl (filtro_cond.go).
	Cond map[string]CondFiltro `json:"cond,omitempty"`
}

// autofiltroCrudo es el autofiltro tal y como llega, sin sanear.
type autofiltroCrudo struct {
	Row  any            `json:"row"`
	C1   any            `json:"c1"`
	C2   any            `json:"c2"`
	Excl map[string]any `json:"excl"`
	Cond map[string]any `json:"cond"`
}

// sanear es la rama `autofilter` de `sanitizeSheet`: columnas y fila dentro de la
// rejilla, y de las exclusiones solo las de una columna cubierta y con textos.
func (a autofiltroCrudo) sanear() *Autofiltro {
	c1 := clamp(enteroJS(a.C1), MaxColumnas-1)
	c2 := min(max(enteroJS(a.C2), c1), MaxColumnas-1)
	out := &Autofiltro{Row: clamp(enteroJS(a.Row), MaxFilas-1), C1: c1, C2: c2}
	out.Excl = sanearExcluidos(a.Excl, c1, c2)
	out.Cond = sanearCondsFiltro(a.Cond, c1, c2)
	return out
}

// sanearExcluidos es el `excl` de un autofiltro o de una vista, columna a columna dentro de
// [c1, c2] y solo con textos; nil si queda vacío.
func sanearExcluidos(crudo map[string]any, c1, c2 int) map[string][]string {
	var out map[string][]string
	for clave, v := range crudo {
		n, err := strconv.ParseFloat(strings.TrimSpace(clave), 64)
		lista, esLista := v.([]any)
		if err != nil || n != math.Trunc(n) || int(n) < c1 || int(n) > c2 || !esLista {
			continue
		}
		var textos []string
		for _, x := range lista {
			if s, ok := x.(string); ok {
				textos = append(textos, s)
			}
		}
		if len(textos) > 0 {
			if out == nil {
				out = map[string][]string{}
			}
			out[strconv.Itoa(int(n))] = textos
		}
	}
	return out
}

// Autofiltro es el que se ve en la hoja activa, o nil: el compartido, con los criterios de la
// vista de filtro de esta persona encima si tiene una activa (vistas_filtro.go).
func (l *Libro) Autofiltro() *Autofiltro { return l.filtroVisto(l.h()) }

// AlternarAutofiltro es el comando `autofilter`: lo quita si lo hay y, si no, lo pone
// sobre el rango; con una sola celda, sobre el rectángulo usado de la hoja. Una hoja
// vacía no se filtra.
func (l *Libro) AlternarAutofiltro(c1, f1, c2, f2 int) bool {
	h := l.h()
	if h.filtro != nil {
		l.anotar()
		l.h().filtro = nil
		return true
	}
	if c1 == c2 && f1 == f2 {
		c1, f1, c2, f2 = MaxColumnas, MaxFilas, -1, -1
		for k := range h.celdas {
			c1, f1, c2, f2 = min(c1, k.C), min(f1, k.F), max(c2, k.C), max(f2, k.F)
		}
		if c2 < 0 {
			return false
		}
	}
	l.anotar()
	l.h().filtro = &Autofiltro{Row: f1, C1: c1, C2: c2}
	return true
}

// Filtrar es `filterset`: esconde (o vuelve a enseñar) las filas con esos valores en esa
// columna. Una columna sin exclusiones deja de estar en el mapa.
func (l *Libro) Filtrar(col int, valores []string, oculto bool) bool {
	af := l.h().filtro
	if af == nil || col < af.C1 || col > af.C2 {
		return false
	}
	nuevo := af.conValores(col, valores, oculto)
	l.anotar()
	l.h().filtro = nuevo
	return true
}

// conValores es `toggleValue`: el mismo autofiltro con esos valores excluidos, o readmitidos,
// en `col`.
func (af *Autofiltro) conValores(col int, valores []string, oculto bool) *Autofiltro {
	son := conjuntoDe(valores)
	lista := slices.DeleteFunc(slices.Clone(af.Excl[strconv.Itoa(col)]), func(v string) bool { return son[v] })
	if oculto {
		lista = append(lista, valores...)
	}
	return af.conExcluidos(col, lista)
}

func conjuntoDe(textos []string) map[string]bool {
	out := make(map[string]bool, len(textos))
	for _, s := range textos {
		out[s] = true
	}
	return out
}

// OrdenarFiltro es `filtersort`, el «Ordenar» del desplegable: ordena el cuerpo del
// autofiltro (`cuerpoDelFiltro`) por la columna col. Se ordenan también las filas
// ocultas: el filtro va por valor, así que siguen ocultas donde caigan.
func (l *Libro) OrdenarFiltro(col int, desc bool) bool {
	af := l.h().filtro
	if af == nil || col < af.C1 || col > af.C2 {
		return false
	}
	f1, f2 := cuerpoDelFiltro(l.tablasActivas(), af, maps.Keys(l.h().celdas))
	if f2 <= f1 {
		return false // una fila o ninguna: `Ordenar` tomaría la hoja entera
	}
	return l.Ordenar(desc, Celda{C: col}, af.C1, f1, af.C2, f2)
}

// cuerpoDelFiltro es `autofilterBody`: si el autofiltro es el de una tabla (su
// cabecera), el cuerpo de la tabla sin la fila de totales; si no, de la fila siguiente
// a la de los botones hasta la última con algo en sus columnas. f2 ≤ f1: nada.
func cuerpoDelFiltro(tablas []tablaCompilada, af *Autofiltro, celdas iter.Seq[Celda]) (f1, f2 int) {
	for _, ct := range tablas {
		if ct.Cab && ct.Rect.R1 == af.Row && ct.Rect.C1 == af.C1 && ct.Rect.C2 == af.C2 {
			return ct.Cuerpo1, ct.Cuerpo2
		}
	}
	f2 = af.Row
	for k := range celdas {
		if k.C >= af.C1 && k.C <= af.C2 {
			f2 = max(f2, k.F)
		}
	}
	return af.Row + 1, f2
}

// textoFiltro es `cellText`: el valor calculado en General, sin el formato de número.
// Es lo que se agrupa en el desplegable y lo que se compara al ocultar.
func (l *Libro) textoFiltro(c, f int) string { return formula.Display(l.Valor(c, f)) }

// FilasOcultas son las filas que no se ven en la hoja activa: las que esconde el
// autofiltro (`filteredRows`) y las del detalle de un grupo contraído del esquema
// (`hiddenUnits(rowGroups)`) y las ocultas a mano (`hiddenRows`), que la web une en el
// mismo conjunto. nil si no se oculta
// ninguna, que es lo corriente y deja la rejilla con su geometría de siempre.
func (l *Libro) FilasOcultas() []bool {
	m, visto := &l.filasOcultas, l.Autofiltro()
	if !m.listo || m.version != l.version || m.activa != l.f.activa || m.filtro != visto {
		m.v = l.filasOcultasSinCache()
		m.listo, m.version, m.activa, m.filtro = true, l.version, l.f.activa, visto
	}
	return m.v
}

func (l *Libro) filasOcultasSinCache() []bool {
	// Tan largo como la rejilla de lo usado (o hasta la última oculta) y no como la hoja:
	// con el millón de filas de Excel serían megas por fotograma, y `mapaFilas` ya trata
	// lo de después como visible. Las ocultas a mano van por tramos (no por unidades):
	// solo ocultar hasta el final de la hoja alarga la lista hasta el final.
	marcadas := l.filtradasDe(l.f.activa)
	for f := range analisis.Ocultas(l.h().grupFilas) {
		if f < MaxFilas {
			marcadas = append(marcadas, f)
		}
	}
	fin := 0
	for _, t := range l.h().ocultFilas {
		if t.Start <= t.End && t.Start < MaxFilas {
			fin = max(fin, min(t.End, MaxFilas-1)+1)
		}
	}
	if len(marcadas) == 0 && fin == 0 {
		return nil
	}
	_, ultima := l.Usado()
	n := max(fin, min(ultima+1, MaxFilas))
	if len(marcadas) > 0 {
		n = max(n, slices.Max(marcadas)+1)
	}
	ocultas := make([]bool, n)
	for _, f := range marcadas {
		ocultas[f] = true
	}
	for _, t := range l.h().ocultFilas {
		for f := max(t.Start, 0); f <= t.End && f < MaxFilas; f++ {
			ocultas[f] = true
		}
	}
	return ocultas
}

// filtradasDe es `filteredRows` de la hoja i: una fila del cuerpo se oculta si su valor
// en ALGUNA columna filtrada está excluido. Lee el motor directamente —y no Valor— porque
// también lo usa sincronizarOcultas, que corre dentro de Valor. La fila de totales de
// una tabla no se oculta nunca, aunque su valor esté excluido.
func (l *Libro) filtradasDe(i int) []int {
	h := &l.f.hojas[i]
	af := l.filtroVisto(h)
	if af == nil {
		return nil
	}
	totales := map[int]bool{}
	for _, ct := range compilarTablas(h.tablas) {
		if ct.Tot {
			totales[ct.Rect.R2] = true
		}
	}
	ocultas := map[int]bool{}
	ocultar := func(f int) {
		if !totales[f] {
			ocultas[f] = true
		}
	}
	// Hasta la última fila usada, como la web y Excel: excluir «(Vacías)» no se lleva las filas
	// en blanco de debajo de los datos.
	_, ultima := usadoDe(h)
	l.ocultarExcluidas(h, af, min(ultima+1, MaxFilas), ocultar)
	l.ocultarPorCondicion(h, af, min(ultima+1, MaxFilas), ocultar)
	return slices.Sorted(maps.Keys(ocultas))
}

// ocultarExcluidas marca las filas del cuerpo cuyo valor en una columna está excluido.
func (l *Libro) ocultarExcluidas(h *hojaLibro, af *Autofiltro, fin int, ocultar func(int)) {
	for clave, lista := range af.Excl {
		c, err := strconv.Atoi(clave)
		if err != nil || len(lista) == 0 || c < af.C1 || c > af.C2 {
			continue
		}
		fuera := conjuntoDe(lista)
		for f := af.Row + 1; f < fin; f++ {
			if fuera[formula.Display(l.motor.ValueAt(h.nombre, c, f))] {
				ocultar(f)
			}
		}
	}
}

// ocultarPorCondicion marca las filas del cuerpo que no pasan la condición de una columna
// (filtro_cond.go).
func (l *Libro) ocultarPorCondicion(h *hojaLibro, af *Autofiltro, fin int, ocultar func(int)) {
	estilo := l.estiloVisto(h)
	for clave, cond := range af.Cond {
		c, err := strconv.Atoi(clave)
		if err != nil || c < af.C1 || c > af.C2 || fin <= af.Row+1 {
			continue
		}
		porLoVisto := cond.Op == "fill" || cond.Op == "fontColor" || cond.Op == "icon"
		cuerpo := make([]celdaFiltro, 0, fin-af.Row-1)
		for f := af.Row + 1; f < fin; f++ {
			x := celdaFiltro{v: l.motor.ValueAt(h.nombre, c, f)}
			if porLoVisto {
				x.estilo = estilo(c, f)
			}
			cuerpo = append(cuerpo, x)
		}
		for i, pasa := range evaluarFiltro(cond, cuerpo) {
			if !pasa {
				ocultar(af.Row + 1 + i)
			}
		}
	}
}

// estiloVisto da el estilo de una celda de la hoja con los colores y el icono que se VEN, que son
// por los que se filtra y se ordena: el color del formato condicional si lo hay y, si no, el
// puesto a mano.
// Los de una escala de color no cuentan, que casi cada celda tiene el suyo. Las reglas no se
// evalúan hasta la primera pregunta, y leen el motor directamente: el filtro corre dentro de
// Valor.
func (l *Libro) estiloVisto(h *hojaLibro) func(c, f int) estiloVisto {
	reglas := slices.DeleteFunc(slices.Clone(h.condiciones), func(r aspecto.Regla) bool { return r.Clase == "colorScale" })
	var mapa map[Celda]*decoracion
	return func(c, f int) estiloVisto {
		k := Celda{C: c, F: f}
		e := estiloVisto{Estilo: h.estilos[k]}
		if len(reglas) == 0 {
			return e
		}
		if mapa == nil {
			uc, uf := usadoDe(h)
			valor := func(c, f int) formula.Value { return l.motor.ValueAt(h.nombre, c, f) }
			mapa = aspecto.Condicionales(l.motor, h.nombre, reglas, valor, max(uc, 0)+1, max(uf, 0)+1, serialDeHoy())
		}
		if d := mapa[k]; d != nil {
			e.Relleno, e.Tinta, e.icono = cmp.Or(d.Relleno, e.Relleno), cmp.Or(d.Tinta, e.Tinta), d.Icono
		}
		return e
	}
}

// ValoresFiltro son los valores distintos del cuerpo de la columna, como los enseñan el
// desplegable y la segmentación.
func (l *Libro) ValoresFiltro(col int) []EntradaFiltro {
	af := l.Autofiltro()
	if af == nil {
		return nil
	}
	return aspecto.EntradasFiltro(l.columnaFiltrada(col), func(i int) string {
		f := af.Row + 1 + i
		s, _ := textoConFormato(l.Valor(col, f), l.formatoDe(Celda{C: col, F: f}))
		return s
	}, af.Excl[strconv.Itoa(col)])
}

// columnaFiltrada son los valores de una columna del autofiltro, sin su cabecera.
func (l *Libro) columnaFiltrada(col int) (out []formula.Value) {
	_, ultima := l.Usado()
	for f := l.Autofiltro().Row + 1; f <= min(ultima, MaxFilas-1); f++ {
		out = append(out, l.Valor(col, f))
	}
	return out
}

// AnchoBotonFiltro es el `w-4` del «▾» del autofiltro; de alto, `h-[24px]`, la celda.
var AnchoBotonFiltro = tema.Espacio(4)

// botonFiltro es dónde va el «▾» de la columna c: pegado a su borde derecho, en la fila
// de cabecera del autofiltro (`left: colX[c + 1] - 16`).
func (r *Rejilla) botonFiltro(c int) (fyne.Position, fyne.Size, bool) {
	af := r.L.Autofiltro()
	if af == nil || c < af.C1 || c > af.C2 {
		return fyne.Position{}, fyne.Size{}, false
	}
	vw := r.vista()
	return fyne.NewPos(vw.x(c+1)-AnchoBotonFiltro*vw.z, vw.y(af.Row)), fyne.NewSize(AnchoBotonFiltro*vw.z, vw.alto(af.Row)), true
}

// filtroEn dice de qué columna es el «▾» del autofiltro que hay bajo un punto.
func (r *Rejilla) filtroEn(p fyne.Position) (int, bool) {
	af := r.L.Autofiltro()
	if af == nil {
		return 0, false
	}
	for c := af.C1; c <= af.C2; c++ {
		pos, tam, _ := r.botonFiltro(c)
		if esMovil() { // con el dedo, medio rótulo, como en la web
			extra := tema.Espacio(7.5) * r.z()
			pos.X, tam.Width = pos.X-extra, tam.Width+extra
		}
		// Lo que cae bajo las cabeceras está tapado por ellas.
		ox, oy := r.origen()
		if dentro(p, pos, tam) && p.Y >= oy*r.z() && p.X >= ox*r.z() {
			return c, true
		}
	}
	return 0, false
}

// abrirFiltro es el desplegable del «▾»: los valores distintos de la columna con sus
// casillas —marcada, se ve; desmarcarla oculta las filas con ese valor—.
//
//	border-border bg-surface absolute top-full right-0 mt-0.5 max-h-56 w-max min-w-32
//	overflow-auto rounded-lg border py-1 shadow-[var(--shadow-md)]
func (c *Lienzo) abrirFiltro(col int) { c.abrirFiltroCon(col, false) }

// abrirFiltroCon lo abre y, con `nombrando`, con el nombre de la vista nueva por escribir.
func (c *Lienzo) abrirFiltroCon(col int, nombrando bool) {
	pos, tam, ok := c.Rejilla.botonFiltro(col)
	if !ok {
		return
	}
	// Antes de los valores, ordenar por esta columna: `<div role="menu" class="px-1">`
	// con dos `MenuItem size="sm"` y un `MenuSeparator`, que llega de borde a borde.
	var emergente *ui.Emergente
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ordenar := func(icono iconos.Ed, clave, dir string) fyne.CanvasObject {
		e := ui.NuevoElementoMenu(c.t(clave, nil), iconos.Ninguno, func() {
			emergente.Cerrar()
			b, _ := json.Marshal(map[string]any{"col": col, "dir": dir})
			c.Mandar(CmdOrdenarFiltro, string(b))
		})
		// `<EditorIcon size="md">` dentro del `<span class="text-text-muted">` del ítem.
		e.Denso, e.Glifo = true, iconos.TrazoEd(icono, iconos.TallaSM, "text-muted", v)
		return e
	}
	// «Filtrar por condición…», entre ordenar y los valores (SheetCanvas.tsx): abre el
	// formulario en el mismo sitio (filtro_form.go).
	porCond := ui.NuevoElementoMenu(c.t("filtro.byCondition", nil), iconos.Ninguno, func() {
		emergente.Cerrar()
		c.abrirFiltroCond(nuevoFormFiltro(col, c.Libro.CondicionFiltro(col)))
	})
	porCond.Denso, porCond.Glifo = true, iconos.TrazoEd(iconos.EdFiltro, iconos.TallaSM, "text-muted", v)
	px1 := func(objs ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)}, container.New(ui.Columna{}, objs...))
	}
	menu := px1(ordenar(iconos.EdOrdenAsc, "data.sortAsc", "asc"), ordenar(iconos.EdOrdenDesc, "data.sortDesc", "desc"))
	// Encima de todo, la vista de filtro con la que se mira (`FiltroVistasBarra`).
	vistas, nombre := c.barraVistas(nombrando, func(nombrando bool) {
		emergente.Cerrar()
		c.abrirFiltroCon(col, nombrando)
	})
	lista := container.New(ui.Columna{}, append(append(vistas,
		menu, ui.NuevoSeparadorMenu(), px1(porCond), ui.NuevoSeparadorMenu(),
	), c.valoresDelFiltro(col)...)...)
	medida := lista.MinSize()
	medida.Width = max(medida.Width, tema.Espacio(32))
	medida.Height = min(medida.Height+2*tema.Espacio(1), tema.Espacio(96))
	desp := desplazable(container.New(ui.Margen{Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, lista), medida)

	// El panel se cuelga de un ancla del ancho del panel que arranca en el borde
	// izquierdo de la columna, como en Excel y Calc: pegado al «▾» por la derecha, en la
	// columna A se salía de la rejilla.
	ancho := ui.MedidaEmergente(desp, 0).Width
	// El emergente cuelga a `mt-1` de su disparador; este va a `mt-0.5`, así que el
	// ancla se queda corta en la diferencia.
	c.anclaFiltro.Move(c.enLienzo(fyne.NewPos(c.Rejilla.vista().x(col), pos.Y)))
	c.anclaFiltro.Resize(fyne.NewSize(ancho, tam.Height-(ui.SeparacionEmergente-SeparacionValores)))
	emergente = ui.MostrarEmergente(c.anclaFiltro, desp, 0)
	if cv := fyne.CurrentApp().Driver().CanvasForObject(c); nombre != nil && cv != nil {
		cv.Focus(nombre)
	}
}

// maxFiltroALaVista son los valores que se pintan, y paraBuscarFiltro, con cuántos sale el
// buscador: los de `FiltroValores.tsx`.
const (
	maxFiltroALaVista = 500
	paraBuscarFiltro  = 8
)

// valoresDelFiltro es `<FiltroValores>`: buscar, «(Seleccionar todo)» —los que se ven, si se
// está buscando— y las casillas de los valores.
func (c *Lienzo) valoresDelFiltro(col int) []fyne.CanvasObject {
	filas, q := container.New(ui.Columna{}), ""
	var pintar func()
	poner := func(valores []string, oculto bool) {
		c.filtrar(col, valores, oculto)
		pintar()
	}
	rotulo := func(en EntradaFiltro) string { return cmp.Or(en.Rotulo, en.Valor, c.t("slicer.blanks", nil)) }
	pintar = func() {
		var objs []fyne.CanvasObject
		var salen []string
		ocultos := 0
		for _, en := range c.Libro.ValoresFiltro(col) {
			if q != "" && !strings.Contains(buscar.Plegar(rotulo(en)), q) {
				continue
			}
			salen = append(salen, en.Valor)
			if en.Oculto {
				ocultos++
			}
			if len(salen) <= maxFiltroALaVista {
				objs = append(objs, filaFiltro(rotulo(en), !en.Oculto, func(visible bool) { poner([]string{en.Valor}, !visible) }))
			}
		}
		if len(salen) > 1 {
			todo := nuevaCasillaXS(c.t("sheet.filter.all", nil), ocultos == 0, tema.Espacio(2), func(bool) { poner(salen, ocultos == 0) })
			todo.Alto = ui.SueloTactil(0)
			todo.casilla.Parcial = ocultos > 0 && ocultos < len(salen)
			objs = slices.Insert(objs, 0, enFilaFiltro(todo))
		}
		if len(salen) > maxFiltroALaVista {
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			objs = append(objs, enFilaFiltro(ui.NuevoParrafo(c.t("sheet.filter.more", i18n.Vars{"count": maxFiltroALaVista}), tema.Texto2XS, ui.Normal, "text-muted", v)))
		}
		filas.Objects = objs
		filas.Refresh()
	}
	pintar()
	if len(c.Libro.ValoresFiltro(col)) <= paraBuscarFiltro {
		return []fyne.CanvasObject{filas}
	}
	campo := ui.NuevaEntrada(c.t("find.placeholder", nil)).ConPropia(campoCinta)
	campo.AlCambiar(func(s string) {
		q = buscar.Plegar(strings.TrimSpace(s))
		pintar()
	})
	return []fyne.CanvasObject{
		container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, campo), filas,
	}
}

// casillaXS es la casilla de los paneles de la cinta, que en la web es un
// `<input type="checkbox">` suelto dentro de su etiqueta:
//
//	<label class="text-text flex cursor-pointer items-center gap-1.5 text-xs">
//
// La casilla de la suite (`Checkbox`) lleva la etiqueta en `text-base`; aquí va en
// `text-xs`, y se pulsa en cualquier parte de la fila, como un `<label>`.
type casillaXS struct {
	widget.BaseWidget
	casilla *ui.Eleccion
	fila    fyne.CanvasObject
	// Alto es su alto mínimo; cero es el de su texto.
	Alto float32
}

// MinSize es la de la fila, y al menos Alto.
func (f *casillaXS) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	m := f.fila.MinSize()
	return fyne.NewSize(m.Width, max(m.Height, f.Alto))
}

func nuevaCasillaXS(rotulo string, marcada bool, hueco float32, alCambiar func(bool)) *casillaXS {
	f := &casillaXS{casilla: ui.NuevaCasilla(rotulo, alCambiar)}
	f.casilla.Marcada, f.casilla.SinEtiqueta = marcada, true
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// En un renglón y con el ancho que quede: en una `ui.Fila` el párrafo medía cero, su alto
	// era el de una palabra por línea y el panel dejaba ese hueco debajo.
	f.fila = container.New(fila{hueco: hueco, elastico: 1}, f.casilla,
		ui.NuevoParrafo(rotulo, tema.TextoXS, ui.Normal, "text", v).Recortado(1))
	f.ExtendBaseWidget(f)
	return f
}

func (f *casillaXS) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(f.fila) }

// Tapped es el clic en el texto: conmuta la casilla.
func (f *casillaXS) Tapped(e *fyne.PointEvent) { f.casilla.Tapped(e) }

// Marcada dice si está marcada.
func (f *casillaXS) Marcada() bool { return f.casilla.Marcada }

// Inerte la apaga (`disabled`).
func (f *casillaXS) Inerte() { f.casilla.Disable() }

// filaFiltro es una fila del desplegable del autofiltro, con su `px-2 py-0.5 gap-2`.
func filaFiltro(rotulo string, marcada bool, alCambiar func(bool)) fyne.CanvasObject {
	f := nuevaCasillaXS(rotulo, marcada, tema.Espacio(2), alCambiar)
	f.Alto = ui.SueloTactil(0)
	return enFilaFiltro(f)
}

func enFilaFiltro(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(0.5), Abj: tema.Espacio(0.5)}, o)
}
