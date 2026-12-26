// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los cuadros de la hoja (`DialogosHoja.tsx`): pegado especial, ordenar por varias columnas,
// rellenar una serie, estadísticas de una columna, ir a especial y mostrar hojas ocultas.
// Aquí solo hay formularios: al aceptar mandan su comando con el valor puesto.

var (
	huecoCuadro  = tema.Espacio(4)   // gap-4 entre los bloques del formulario
	huecoOpcion  = tema.Espacio(1.5) // gap-1.5 entre las opciones de un grupo
	anchoSentido = tema.Espacio(32)  // w-32, el selector «ascendente / descendente»
)

// cuadro es un formulario abierto: su diálogo y su botón de aceptar.
type cuadro struct {
	lz      *Lienzo
	d       *ui.Dialogo
	cuerpo  *fyne.Container
	aceptar *ui.Boton
}

// abrirCuadro abre un formulario; `hacer` se llama al aceptar, ya cerrado. Sin él es solo de
// mirar y el pie lleva «Cerrar». nil si el lienzo no está en ninguna ventana.
func (c *Lienzo) abrirCuadro(titulo, aceptar string, hacer func(), filas ...fyne.CanvasObject) *cuadro {
	cv := fyne.CurrentApp().Driver().CanvasForObject(c)
	if cv == nil {
		return nil
	}
	q := &cuadro{lz: c, cuerpo: container.New(ui.Columna{Hueco: huecoCuadro}, filas...)}
	cerrar := func() { q.d.Cerrar() }
	pie := container.New(ui.PieAcciones{Hueco: tema.Espacio(2)})
	if hacer == nil {
		pie.Objects = []fyne.CanvasObject{ui.NuevoBoton(c.t("action.close", nil), cerrar)}
	} else {
		q.aceptar = ui.NuevoBoton(c.t(aceptar, nil), func() { cerrar(); hacer() })
		pie.Objects = []fyne.CanvasObject{ui.NuevoBoton(c.t("action.cancel", nil), cerrar).Con(ui.Fantasma, ui.TallaMD), q.aceptar}
	}
	q.d = ui.NuevoDialogo(c.t(titulo, nil), q.cuerpo).Con(ui.DialogoSM, pie)
	q.d.RotuloCerrar = c.t("ui.close", nil)
	q.d.Mostrar(cv)
	return q
}

// rehacer cambia las filas del formulario sin cerrarlo.
func (q *cuadro) rehacer(filas ...fyne.CanvasObject) {
	if q == nil {
		return
	}
	q.cuerpo.Objects = filas
	q.cuerpo.Refresh()
	q.d.Recolocar()
}

// mandar manda el comando del cuadro por el cromo si lo hay, como un botón de la cinta: así
// se graba en una macro y la cinta se entera.
func (c *Lienzo) mandar(cmd editor.Comando, valor any) {
	texto, ok := valor.(string)
	if !ok {
		b, _ := json.Marshal(valor)
		texto = string(b)
	}
	c.Rejilla.AlMandar(cmd, texto)
}

// grupoDeRadios es un grupo de «una de varias» con su leyenda.
func grupoDeRadios(leyenda string, rotulos []string, elegida int, alElegir func(int)) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(rotulos)+1)
	filas[0] = ui.NuevoRotulo(leyenda, tema.TextoSM, ui.SemiNegrita, "text")
	radios := make([]*ui.Eleccion, len(rotulos))
	for i, texto := range rotulos {
		radios[i] = ui.NuevoRadio(texto, func(bool) {
			for j, r := range radios {
				r.Marcada = j == i
				r.Refresh()
			}
			alElegir(i)
		})
		radios[i].Marcada = i == elegida
		filas[i+1] = radios[i]
	}
	return container.New(ui.Columna{Hueco: huecoOpcion}, filas...)
}

// casillaDeCuadro es una casilla que recuerda ella misma si está marcada.
func casillaDeCuadro(texto string, marcada bool, fn func(bool)) *ui.Eleccion {
	var e *ui.Eleccion
	e = ui.NuevaCasilla(texto, func(si bool) {
		e.Marcada = si
		e.Refresh()
		fn(si)
	})
	e.Marcada = marcada
	return e
}

// ---- pegado especial ----

func (c *Lienzo) cuadroPegado() {
	o := ordenPegado{Que: QuePegar[0]}
	rotulos := mapear(QuePegar, func(q string) string { return c.t("sheet.paste."+q, nil) })
	ops := append([]string{c.t("sheet.paste.op.none", nil)}, mapear(OperacionesPegado, func(op string) string { return c.t("sheet.paste.op."+op, nil) })...)
	sel := ui.NuevoSelector(ops, func(i int) {
		o.Op = ""
		if i > 0 {
			o.Op = OperacionesPegado[i-1]
		}
	})
	sel.Rotulo = c.t("sheet.paste.op", nil)
	c.abrirCuadro("sheet.pasteSpecial", "cmd.paste", func() {
		if o.Que == "formats" {
			o.Op = "" // el formato no se suma con nada
		}
		c.mandar(CmdPegadoEspecial, o)
	},
		grupoDeRadios(c.t("sheet.paste.what", nil), rotulos, 0, func(i int) {
			o.Que = QuePegar[i]
			sel.Inerte(o.Que == "formats")
		}),
		ui.GrupoCampo(c.t("sheet.paste.op", nil), false, sel, "", ""),
		casillaDeCuadro(c.t("sheet.paste.transpose", nil), false, func(si bool) { o.Transponer = si }),
	)
}

// ---- ordenar por varias columnas ----

func (c *Lienzo) cuadroOrden(rc formula.Rect) {
	l := c.Libro
	cabecera := pareceCabecera(rc, l.Valor)
	claves := []claveOrden{{Col: min(max(c.Rejilla.sel.C, rc.C1), rc.C2)}}
	rotulo := func(col int) string {
		letra := c.t("common.columnN", i18n.Vars{"n": formula.NumToCol(col)})
		if titulo := formula.Display(l.Valor(col, rc.R1)); cabecera && titulo != "" {
			return titulo + " (" + letra + ")"
		}
		return letra
	}
	var q *cuadro
	var filas func() []fyne.CanvasObject
	rehacer := func() { q.rehacer(filas()...) }
	filas = func() []fyne.CanvasObject {
		out := []fyne.CanvasObject{casillaDeCuadro(c.t("sheet.sort.header", nil), cabecera, func(si bool) { cabecera = si; rehacer() })}
		libres := columnasLibres(rc, claves, -1)
		for i, k := range claves {
			nombre := c.t("sheet.sort.then", nil)
			if i == 0 {
				nombre = c.t("sheet.sort.by", nil)
			}
			cols := columnasLibres(rc, claves, i)
			columna := ui.NuevoSelector(mapear(cols, rotulo), func(j int) { claves[i].Col = cols[j]; rehacer() })
			columna.Elegida = slices.Index(cols, k.Col)
			columna.Rotulo = nombre + ": " + c.t("common.column", nil)
			sentido := ui.NuevoSelector([]string{c.t("query.sort.asc", nil), c.t("query.sort.desc", nil)}, func(j int) { claves[i].Desc = j == 1 })
			sentido.Rotulo, sentido.Ancho = nombre+": "+c.t("pivot.order", nil), anchoSentido
			if k.Desc {
				sentido.Elegida = 1
			}
			linea := []fyne.CanvasObject{columna, sentido}
			if len(claves) > 1 {
				linea = append(linea, ui.NuevoBotonIcono(iconos.Cerrar, c.t("sheet.sort.removeLevel", i18n.Vars{"n": i + 1}), func() {
					claves = slices.Delete(slices.Clone(claves), i, i+1)
					rehacer()
				}))
			}
			out = append(out, container.New(ui.Columna{Hueco: huecoOpcion},
				ui.NuevoRotulo(nombre, tema.TextoSM, ui.SemiNegrita, "text"),
				container.New(filaElastica{hueco: tema.Espacio(2)}, linea...)))
		}
		if len(libres) > 0 && len(claves) < maxClaves {
			mas := ui.NuevoBoton(c.t("query.addLevel", nil), func() { claves = append(slices.Clone(claves), claveOrden{Col: libres[0]}); rehacer() }).
				Con(ui.Secundario, ui.TallaMD)
			mas.Icono = iconos.Mas
			out = append(out, container.New(ui.Fila{}, mas))
		}
		return out
	}
	q = c.abrirCuadro("sheet.sortMulti", "action.apply", func() {
		c.mandar(CmdOrdenVarias, ordenFilas{Cabecera: cabecera, Claves: claves})
	}, filas()...)
}

// columnasLibres son las del rango por las que aún no se ordena, y la del nivel `mio`: una
// columna no se repite, que por ella ya está ordenado.
func columnasLibres(rc formula.Rect, claves []claveOrden, mio int) []int {
	var out []int
	for col := rc.C1; col <= rc.C2; col++ {
		if i := slices.IndexFunc(claves, func(k claveOrden) bool { return k.Col == col }); i < 0 || i == mio {
			out = append(out, col)
		}
	}
	return out
}

// filaElastica es `flex items-center` con el primero en `min-w-0 flex-1`: cede ancho si los
// demás no caben, que un nombre de columna largo no los eche fuera.
type filaElastica struct{ hueco float32 }

func (f filaElastica) resto(objs []fyne.CanvasObject) (ancho, alto float32) {
	for i, o := range objs {
		m := o.MinSize()
		alto = max(alto, m.Height)
		if i > 0 {
			ancho += f.hueco + m.Width
		}
	}
	return ancho, alto
}

func (f filaElastica) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho, alto := f.resto(objs)
	return fyne.NewSize(ancho, alto)
}

func (f filaElastica) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	resto, _ := f.resto(objs)
	var x float32
	for i, o := range objs {
		m := o.MinSize()
		if i == 0 {
			m.Width = max(t.Width-resto, 0)
		}
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + f.hueco
	}
}

// ---- series ----

func (c *Lienzo) cuadroSerie(sugerida ordenSerie, suelta bool) {
	o := sugerida
	paso, hasta := formula.Display(sugerida.Paso), ""
	campoPaso, campoHasta := ui.NuevaEntrada(""), ui.NuevaEntrada("")
	campoPaso.PonerTexto(paso)
	campoPaso.Rotulo, campoHasta.Rotulo = c.t("sheet.series.step", nil), c.t("sheet.series.stop", nil)
	tipo := ui.NuevoSelector(mapear(TiposSerie, func(t string) string { return c.t("sheet.series."+t, nil) }), nil)
	tipo.Elegida, tipo.Rotulo = max(slices.Index(TiposSerie, o.Tipo), 0), c.t("chart.field.type", nil)

	var q *cuadro
	// leer comprueba lo escrito y dice qué falla en cada campo.
	leer := func() (errPaso, errHasta string, listo bool) {
		n, ok := numeroEstricto(paso)
		if o.Paso = n; !ok {
			errPaso = c.t("sheet.series.badNumber", nil)
		}
		o.Hasta = nil
		vacio := strings.TrimSpace(hasta) == ""
		if o.Tipo != "text" && !vacio { // de texto no hay valor final: acaba donde la selección
			lee, mal := numeroEstricto, "sheet.series.badNumber"
			if esSerieDeFechas(o.Tipo) {
				lee, mal = fechaTecleada, "sheet.series.badDate"
			}
			if v, ok := lee(hasta); ok {
				o.Hasta = &v
			} else {
				errHasta = c.t(mal, nil)
			}
		}
		return errPaso, errHasta, errPaso == "" && errHasta == "" && (!suelta || o.Hasta != nil)
	}
	filas := func() []fyne.CanvasObject {
		errPaso, errHasta, _ := leer()
		campoPaso.Invalida, campoHasta.Invalida = errPaso != "", errHasta != ""
		campoPaso.Refresh()
		campoHasta.Refresh()
		out := []fyne.CanvasObject{
			ui.GrupoCampo(c.t("chart.field.type", nil), false, tipo, "", ""),
			ui.GrupoCampo(c.t("sheet.series.step", nil), false, campoPaso, "", errPaso),
		}
		if o.Tipo == "text" {
			if suelta {
				out = append(out, ui.NuevoParrafo(c.t("sheet.series.selectMore", nil), tema.TextoSM, ui.Normal, "text-muted",
					tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
			}
			return out
		}
		ayuda := "sheet.series.stopHelp"
		if suelta {
			ayuda = "sheet.series.stopNeeded"
		}
		return append(out, ui.GrupoCampo(c.t("sheet.series.stop", nil), false, campoHasta, c.t(ayuda, nil), errHasta))
	}
	rehacer := func() {
		if q == nil {
			return
		}
		q.rehacer(filas()...)
		_, _, listo := leer()
		q.aceptar.Inerte = !listo
		q.aceptar.Refresh()
	}
	campoPaso.AlCambiar(func(s string) { paso = s; rehacer() })
	campoHasta.AlCambiar(func(s string) { hasta = s; rehacer() })
	tipo.AlElegir = func(i int) { o.Tipo = TiposSerie[i]; rehacer() }
	q = c.abrirCuadro("sheet.series", "action.apply", func() {
		if _, _, listo := leer(); listo {
			c.mandar(CmdSerie, o)
		}
	}, filas()...)
	rehacer()
}

// ---- estadísticas de una columna ----

func (c *Lienzo) cuadroEstadisticas(col int, titulo string, e estadisticasColumna, fm *FormatoNum) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	n := func(x float64) string {
		if fm == nil {
			// Sin formato de número, la media de unos enteros salía con catorce cifras.
			if math.Abs(x) >= 1 {
				x = redondearJS(x*100) / 100
			} else {
				x, _ = strconv.ParseFloat(strconv.FormatFloat(x, 'g', 3, 64), 64)
			}
		}
		texto, _ := textoConFormato(x, fm)
		return texto
	}
	letra := c.t("common.columnN", i18n.Vars{"n": formula.NumToCol(col)})
	if titulo != "" {
		letra = titulo + " (" + letra + ")"
	}
	datos := [][2]string{
		{"group.cells", strconv.Itoa(e.Total)},
		{"sheet.special.blank", strconv.Itoa(e.Vacias)},
		{"sheet.cond.unique", strconv.Itoa(e.Unicos)},
		{"sheet.colStats.numbers", strconv.Itoa(e.Numeros)},
		{"sheet.colStats.texts", strconv.Itoa(e.Textos)},
		{"sheet.special.error", strconv.Itoa(e.Errores)},
	}
	for _, x := range []struct {
		clave string
		v     *float64
	}{
		{"query.agg.sum", e.Suma},
		{"query.agg.avg", e.Media},
		{"sheet.colStats.median", e.Mediana},
		{"query.agg.min", e.Min},
		{"query.agg.max", e.Max},
	} {
		if x.v != nil {
			datos = append(datos, [2]string{x.clave, n(*x.v)})
		}
	}
	tabla := make([]fyne.CanvasObject, len(datos))
	for i, d := range datos {
		raya := canvas.NewRectangle(tema.Color("border", v))
		raya.SetMinSize(fyne.NewSize(0, tema.Borde))
		tabla[i] = container.New(ui.Columna{Hueco: tema.Espacio(1)},
			container.New(filaElastica{hueco: tema.Espacio(2)}, ui.NuevoRotulo(c.t(d[0], nil), tema.TextoSM, ui.Normal, "text-muted"),
				ui.NuevoRotulo(d[1], tema.TextoSM, ui.Medio, "text")), raya)
	}
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(letra, tema.TextoSM, ui.SemiNegrita, "text", v),
		container.New(&ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(3)}, tabla...),
	}
	if len(e.Reparto) > 0 {
		clave, mayor := "sheet.colStats.frequent", 1
		if e.PorTramos {
			clave = "sheet.colStats.distribution"
		}
		for _, x := range e.Reparto {
			mayor = max(mayor, x.N)
		}
		reparto := make([]fyne.CanvasObject, 0, len(e.Reparto)+1)
		reparto = append(reparto, ui.NuevoRotulo(c.t(clave, nil), tema.TextoSM, ui.SemiNegrita, "text"))
		for _, x := range e.Reparto {
			texto := ""
			if x.Texto != nil {
				texto = *x.Texto
			} else if x.Desde != nil && x.Hasta != nil {
				texto = c.t("sheet.colStats.span", i18n.Vars{"from": n(*x.Desde), "to": n(*x.Hasta)})
			}
			// La cifra ya está escrita: la barra solo la dibuja.
			reparto = append(reparto, container.New(ui.Columna{Hueco: tema.Espacio(1)},
				container.New(filaElastica{hueco: tema.Espacio(2)}, ui.NuevoRotulo(texto, tema.TextoSM, ui.Normal, "text"),
					ui.NuevoRotulo(strconv.Itoa(x.N), tema.TextoSM, ui.Medio, "text")),
				barraReparto(float32(x.N)/float32(mayor), v)))
		}
		filas = append(filas, container.New(ui.Columna{Hueco: tema.Espacio(2)}, reparto...))
	}
	c.abrirCuadro("sheet.colStats", "", nil, filas...)
}

// barraReparto es una barra plana de `h-1.5` llena hasta `parte` (0 a 1).
func barraReparto(parte float32, v tema.Variante) fyne.CanvasObject {
	alto := tema.Espacio(1.5)
	riel, llena := canvas.NewRectangle(tema.Color("bg-subtle", v)), canvas.NewRectangle(tema.Color("primary", v))
	riel.CornerRadius, llena.CornerRadius = alto/2, alto/2
	llena.Hidden = parte <= 0
	return container.New(maquetaBarra{alto, float32(math.Min(math.Max(float64(parte), 0), 1))}, riel, llena)
}

type maquetaBarra struct{ alto, parte float32 }

func (m maquetaBarra) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, m.alto) }

func (m maquetaBarra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(fyne.NewSize(t.Width, m.alto))
	objs[1].Resize(fyne.NewSize(max(t.Width*m.parte, m.alto), m.alto))
}

// ---- ir a especial y mostrar hojas ----

func (c *Lienzo) cuadroEspecial() {
	clase := ClasesEspecial[0]
	// Va derecho al lienzo: por el cromo, un documento de solo lectura no deja pasar nada, y
	// mirar sí se puede.
	c.abrirCuadro("sheet.goToSpecial", "action.ok", func() { c.Mandar(CmdIrAEspecial, clase) },
		grupoDeRadios(c.t("sheet.special.which", nil), mapear(ClasesEspecial, func(x string) string { return c.t("sheet.special."+x, nil) }), 0,
			func(i int) { clase = ClasesEspecial[i] }))
}

func (c *Lienzo) cuadroMostrarHojas(ocultas []int) {
	hojas, i := c.Libro.Hojas(), ocultas[0]
	c.abrirCuadro("sheet.show", "group.show", func() { c.mandar(CmdMostrarHoja, strconv.Itoa(i)) },
		grupoDeRadios(c.t("sheet.show.which", nil), mapear(ocultas, func(j int) string { return hojas[j] }), 0, func(j int) { i = ocultas[j] }))
}
