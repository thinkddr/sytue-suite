// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// Las opciones del cuadro de la tabla dinámica que hacen campos: los calculados, los grupos hechos
// a mano, los filtros por rótulo y por fecha y los elementos calculados. Son `CalcFormula`, `ByHand`,
// `ByText`, `ByDate` y `CalcItems` de `PivotModal.tsx`; y `diseno`, su `Design`.

// nombresPropios son los nombres de los campos en una fórmula: vacío el que no tiene encabezado.
func nombresPropios(rejilla [][]formula.Value) []string {
	if len(rejilla) == 0 {
		return nil
	}
	out := make([]string, len(rejilla[0]))
	for i, h := range rejilla[0] {
		out[i] = strings.TrimSpace(formula.Display(h))
	}
	return out
}

// traductor es el catálogo del cuadro como lo pide el libro.
func traductor(c *editor.Contexto) func(string, i18n.Vars) string {
	return func(k string, x i18n.Vars) string { return c.Traducir(k, x) }
}

// anadirCalculo pone un campo calculado nuevo, ya abierto para escribir su fórmula.
func (f *formDinamica) anadirCalculo(c *editor.Contexto, cab []string) {
	nombre := nombreLibreEn(traductor(c), "pivot.calc.name", f.nombresValores(c, cab))
	f.abierto = "values:" + strconv.Itoa(len(f.d.Values))
	f.d.Values = append(slices.Clone(f.d.Values), analisis.ValorDinamica{Fn: "sum", Formula: "=0", Name: nombre})
}

// campoFormula es la fórmula de un campo o un elemento calculado, en el idioma de quien la escribe,
// y el selector que le mete uno de los nombres que puede llevar. `mal` es la clave de lo que se
// dice de la que no vale.
func (f *formDinamica) campoFormula(c *editor.Contexto, actual string, campos []string, mal string, poner func(string)) []fyne.CanvasObject {
	texto := ui.NuevaEntrada("").ConPropia(campoPanel)
	texto.PonerTexto(formula.AlEnsenar(actual, region))
	aviso := ui.NuevoParrafo(c.Traducir(mal), tema.TextoXS, ui.Normal, "danger-text",
		tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	comprobar := func() {
		if analisis.CalculoVale(actual, campos) {
			aviso.Hide()
		} else {
			aviso.Show()
		}
	}
	comprobar()
	texto.AlCambiar(func(t string) {
		if !strings.HasPrefix(strings.TrimSpace(t), "=") {
			t = "=" + t
		}
		actual = formula.AlGuardar(strings.TrimSpace(t), region)
		poner(actual)
		comprobar()
		if f.alValidar != nil {
			f.alValidar()
		}
	})
	nombres, opciones := []string{}, []string{"—"}
	for _, n := range campos {
		if n != "" {
			nombres, opciones = append(nombres, analisis.NombreEnFormula(n)), append(opciones, n)
		}
	}
	insertar := ui.NuevoSelector(opciones, nil).Con(ui.CampoSM)
	insertar.AlElegir = func(k int) {
		if k > 0 {
			t := texto.Texto()
			if t == "=0" { // el de un campo recién añadido
				t = "="
			}
			texto.PonerTexto(t + nombres[k-1])
		}
		insertar.Elegida = 0
		insertar.Refresh()
	}
	return []fyne.CanvasObject{
		container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, etiquetado(c.Traducir("cf.formula"), texto), aviso),
		etiquetado(c.Traducir("form.field.insert"), insertar),
	}
}

// moverAGrupo deja la clave en el grupo `a` (-1, en ninguno; el que sigue al último, en uno nuevo
// con ese nombre) y quita los que se quedan vacíos.
func moverAGrupo(grupos []analisis.GrupoDinamica, clave string, a int, nuevo string) []analisis.GrupoDinamica {
	todos := slices.Clone(grupos)
	if a == len(todos) {
		todos = append(todos, analisis.GrupoDinamica{Name: nuevo})
	}
	out := []analisis.GrupoDinamica{} // sin ninguno, el campo se sigue agrupando a mano
	for i, g := range todos {
		g.Items = slices.DeleteFunc(slices.Clone(g.Items), func(k string) bool { return k == clave })
		if i == a {
			g.Items = append(g.Items, clave)
		}
		if len(g.Items) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// porMano son los grupos hechos a mano: el nombre de cada uno y en cuál está cada elemento.
func porMano(c *editor.Contexto, campo analisis.CampoDinamica, rejilla [][]formula.Value, poner func([]analisis.GrupoDinamica)) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	grupos := campo.Groups
	nombres := make([]string, len(grupos))
	filas := make([]fyne.CanvasObject, 0, len(grupos))
	for i, g := range grupos {
		nombres[i] = g.Name
		e := ui.NuevaEntrada("").ConPropia(campoPanel)
		e.PonerTexto(g.Name)
		e.AlEnfocar = func(dentro bool) {
			t := strings.TrimSpace(e.Texto())
			if dentro || t == g.Name {
				return
			}
			// Dos grupos no se llaman igual, y sin nombre se queda el que tenía.
			if t == "" || slices.Contains(nombres, t) {
				e.PonerTexto(g.Name)
				return
			}
			l := slices.Clone(grupos)
			l[i].Name = t
			poner(l)
		}
		filas = append(filas, e)
	}
	opciones := slices.Concat([]string{"—"}, nombres, []string{c.Traducir("pivot.group.new")})
	claves, rotulos := elementosDeCampo(c, rejilla, analisis.CampoDinamica{Field: campo.Field})
	for i, k := range claves {
		suyo := slices.IndexFunc(grupos, func(g analisis.GrupoDinamica) bool { return slices.Contains(g.Items, k) })
		filas = append(filas, container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona},
			ui.NuevoParrafo(rotulos[i], tema.TextoXS, ui.Normal, "text", v),
			selectorTextos(opciones, suyo+1, func(a int) {
				poner(moverAGrupo(grupos, k, a-1, nombreLibreEn(traductor(c), "pivot.group.name", nombres)))
			})))
	}
	return recuadroCon("surface", topeAlto(tema.Espacio(40), container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)))
}

// porRotulo es el filtro de un campo por cómo se leen sus elementos.
func porRotulo(c *editor.Contexto, campo analisis.CampoDinamica, poner func(analisis.CampoDinamica), rehacer func()) fyne.CanvasObject {
	claves := make([]string, 1, 1+len(analisis.FiltrosDeRotulo))
	claves[0] = "pivot.where.none"
	for _, x := range analisis.FiltrosDeRotulo {
		claves = append(claves, rotulosPorTexto[x])
	}
	op, valor := "", ""
	if campo.Text != nil {
		op, valor = campo.Text.Op, campo.Text.V
	}
	fila := []fyne.CanvasObject{etiquetado(c.Traducir("pivot.text"), selectorDe(c, append([]string{""}, analisis.FiltrosDeRotulo...), claves, op, func(x string) {
		campo.Text = nil
		if x != "" {
			campo.Text = &analisis.FiltroDeRotulo{Op: x, V: valor}
		}
		poner(campo)
		rehacer()
	}))}
	if campo.Text != nil {
		e := ui.NuevaEntrada("").ConPropia(campoPanel)
		e.PonerTexto(valor)
		e.AlCambiar(func(t string) {
			campo.Text = &analisis.FiltroDeRotulo{Op: op, V: t}
			poner(campo)
		})
		fila = append(fila, etiquetado(c.Traducir("common.value"), e))
	}
	return container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona}, fila...)
}

// rotuloPorFecha es la clave de cada filtro por fecha.
func rotuloPorFecha(op string) string {
	switch op {
	case "on":
		return "filtro.op.eq"
	case "notOn":
		return "filtro.op.ne"
	case "between", "notBetween":
		return "filtro.op." + op
	case "before", "beforeOn", "after", "afterOn":
		return "pivot.when." + op
	}
	return "sheet.period." + op
}

// diasDeFiltro son los días que pide un filtro por fecha: ninguno si se cuenta desde hoy.
func diasDeFiltro(op string) int {
	switch {
	case slices.Contains(analisis.PeriodosFiltro, op):
		return 0
	case op == "between" || op == "notBetween":
		return 2
	}
	return 1
}

// porFecha es el filtro de un campo por sus fechas: contra uno o dos días, o por un periodo
// contado desde hoy.
func porFecha(c *editor.Contexto, campo analisis.CampoDinamica, poner func(analisis.CampoDinamica), rehacer func()) fyne.CanvasObject {
	claves := make([]string, 1, 1+len(analisis.FiltrosDeFechas))
	claves[0] = "pivot.where.none"
	for _, x := range analisis.FiltrosDeFechas {
		claves = append(claves, rotuloPorFecha(x))
	}
	var w analisis.FiltroDeFechas
	if campo.When != nil {
		w = *campo.When
	}
	fila := make([]fyne.CanvasObject, 1, 3)
	fila[0] = etiquetado(c.Traducir("pivot.when"), selectorDe(c, append([]string{""}, analisis.FiltrosDeFechas...), claves, w.Op, func(x string) {
		campo.When = nil
		if x != "" {
			nuevo := analisis.FiltroDeFechas{Op: x}
			for _, d := range []struct{ de, a *int }{{&w.A, &nuevo.A}, {&w.B, &nuevo.B}}[:diasDeFiltro(x)] {
				if *d.a = *d.de; *d.a == 0 {
					*d.a = aspecto.SerialDeHoy()
				}
			}
			campo.When = &nuevo
		}
		poner(campo)
		rehacer()
	}))
	for i := range diasDeFiltro(w.Op) {
		clave, dia := "pivot.bin.start", w.A
		switch {
		case i == 1:
			clave, dia = "pivot.bin.end", w.B
		case diasDeFiltro(w.Op) == 1:
			clave = "numfmt.date"
		}
		fila = append(fila, etiquetado(c.Traducir(clave), campoDeDia(dia, func(n int) {
			nuevo := *campo.When
			if i == 0 {
				nuevo.A = n
			} else {
				nuevo.B = n
			}
			campo.When = &nuevo
			poner(campo)
		})))
	}
	return container.New(&ui.Rejilla{Fijas: 2, Hueco: huecoZona}, fila...)
}

// campoDeDia es una fecha que se teclea o se elige del calendario, por su número de serie.
func campoDeDia(dia int, poner func(int)) fyne.CanvasObject {
	e := ui.ConCalendario(ui.CampoFecha(ui.CampoSM), i18n.Locale(region.Idioma), time.UTC)
	a, m, d := analisis.FechaDeSerial(dia)
	e.PonerTexto(ui.EscribirFecha(time.Date(a, time.Month(m+1), d, 0, 0, 0, 0, time.UTC)))
	e.AlCambiar(func(t string) {
		f, vacia, ok := ui.LeerFecha(t, time.UTC)
		e.Invalida = !ok || vacia
		e.Refresh()
		if !e.Invalida {
			poner(analisis.SerialDeFecha(f.Year(), int(f.Month())-1, f.Day()))
		}
	})
	return e
}

// citables son los elementos que puede citar el calculado `i` de un campo: los suyos y los
// calculados de antes.
func citables(rejilla [][]formula.Value, campo analisis.CampoDinamica, i int) []string {
	out, _ := analisis.ElementosDinamica(rejilla, analisis.CampoDinamica{Field: campo.Field}, rotulosDinamica(func(k string, _ i18n.Vars) string { return k }))
	for _, x := range campo.Calc[:i] {
		out = append(out, x.Name)
	}
	return out
}

// elementosValen dice si se entienden las fórmulas de los elementos calculados.
func (f *formDinamica) elementosValen(rejilla [][]formula.Value) bool {
	for _, campo := range slices.Concat(f.d.Rows, f.d.Cols) {
		for i, x := range campo.Calc {
			if !analisis.CalculoVale(x.Formula, citables(rejilla, campo, i)) {
				return false
			}
		}
	}
	return true
}

// sinPromedio dice si hay elementos calculados con un valor que no se sabría calcular: Excel
// tampoco deja promediar con ellos, porque no se sabría de qué registros.
func (f *formDinamica) sinPromedio() bool {
	return slices.ContainsFunc(slices.Concat(f.d.Rows, f.d.Cols), func(c analisis.CampoDinamica) bool { return len(c.Calc) > 0 }) &&
		slices.ContainsFunc(f.d.Values, func(v analisis.ValorDinamica) bool {
			return v.Formula == "" && slices.Contains(analisis.FuncionesSinCalculo, v.Fn)
		})
}

// elementosCalculados son los de un campo: el nombre y la fórmula de cada uno, y el botón que añade
// otro.
func (f *formDinamica) elementosCalculados(c *editor.Contexto, campo analisis.CampoDinamica, rejilla [][]formula.Value,
	poner func(analisis.CampoDinamica), rehacer func(),
) []fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	usados := citables(rejilla, campo, len(campo.Calc))
	cambiar := func(l []analisis.ElementoCalculado) {
		if campo.Calc = l; len(l) == 0 {
			campo.Calc = nil
		}
		poner(campo)
	}
	out := make([]fyne.CanvasObject, 0, len(campo.Calc)+1)
	for i, x := range campo.Calc {
		nombre := ui.NuevaEntrada("").ConPropia(campoPanel)
		nombre.PonerTexto(x.Name)
		nombre.AlEnfocar = func(dentro bool) {
			t := strings.TrimSpace(nombre.Texto())
			if dentro || t == campo.Calc[i].Name {
				return
			}
			// Dos elementos no se llaman igual, y sin nombre se queda el que tenía.
			if t == "" || slices.Contains(usados, t) {
				nombre.PonerTexto(campo.Calc[i].Name)
				return
			}
			l := slices.Clone(campo.Calc)
			l[i].Name = t
			cambiar(l)
			rehacer()
		}
		quitar := ui.NuevoBotonIcono(iconos.Cerrar, c.Traducir("pivot.field.remove", i18n.Vars{"field": x.Name}), func() {
			cambiar(slices.Delete(slices.Clone(campo.Calc), i, i+1))
			rehacer()
		})
		quitar.Lado, quitar.TamIcono, quitar.FondoEncima = ladoBotonCampo, iconos.TallaXS, "selected"
		cabeza := container.New(fila{hueco: tema.Espacio(1), elastico: 0}, etiquetado(c.Traducir("common.name"), nombre), quitar)
		dentro := append([]fyne.CanvasObject{cabeza}, f.campoFormula(c, x.Formula, citables(rejilla, campo, i), "pivot.calcItem.bad", func(t string) {
			l := slices.Clone(campo.Calc)
			l[i].Formula = t
			cambiar(l)
		})...)
		out = append(out, cajaZona(container.New(ui.Columna{Hueco: huecoZona}, dentro...), v))
	}
	return append(out, ui.NuevoBoton(c.Traducir("pivot.calcItem.add"), func() {
		cambiar(append(slices.Clone(campo.Calc), analisis.ElementoCalculado{
			Name: nombreLibreEn(traductor(c), "pivot.calcItem.name", usados), Formula: "=0",
		}))
		rehacer()
	}).Con(ui.Secundario, ui.TallaSM))
}

// diseno es el de la tabla: su forma, dónde van los subtotales, sus colores y las casillas de sus
// totales, sus rótulos y sus bandas.
func (f *formDinamica) diseno(c *editor.Contexto, ventana float32, rehacer func()) []fyne.CanvasObject {
	d := &f.d
	formas := []string{"compact", "outline", ""}
	forma := selectorDe(c, formas, []string{"pivot.layout.compact", "pivot.layout.outline", "pivot.layout.tabular"}, d.Layout, func(x string) {
		// Como en Excel: al dejar el tabular, los subtotales pasan a la fila que abre el grupo.
		d.SubtotalsTop = x != "" && (d.SubtotalsTop || d.Layout == "")
		d.Layout = x
		rehacer()
	})
	donde, claves, actual := []string{"none", "bottom"}, []string{"pivot.subtotals.none", "pivot.subtotals.bottom"}, "bottom"
	if d.Layout != "" {
		donde, claves = append(donde, "top"), append(claves, "pivot.subtotals.top")
	}
	switch {
	case d.Subtotals != nil && !*d.Subtotals:
		actual = "none"
	case d.SubtotalsTop && d.Layout != "":
		actual = "top"
	}
	subtotales := selectorDe(c, donde, claves, actual, func(x string) {
		d.Subtotals, d.SubtotalsTop = nil, x == "top"
		if x == "none" {
			no := false
			d.Subtotals = &no
		}
		rehacer()
	})
	estilos, nombres := make([]string, 1+len(aspecto.EstilosTabla)), make([]string, 1+len(aspecto.EstilosTabla))
	nombres[0] = "pivot.style.none"
	for i, e := range aspecto.EstilosTabla {
		estilos[i+1], nombres[i+1] = e.ID, e.Clave
	}
	estilo := selectorDe(c, estilos, nombres, d.Style, func(x string) { d.Style = x; rehacer() })
	casilla := func(clave string, puesta, inerte bool, poner func(bool)) fyne.CanvasObject {
		ca := ui.NuevaCasilla(c.Traducir(clave), func(si bool) { poner(si); rehacer() })
		ca.Escalon, ca.Marcada = tema.TextoXS, puesta && !inerte
		if inerte {
			ca.Disable()
		}
		return ca
	}
	// Un total que se ve, que es lo de por defecto, no se guarda.
	total := func(clave string, donde **bool) fyne.CanvasObject {
		return casilla(clave, *donde == nil || **donde, false, func(si bool) {
			if *donde = nil; !si {
				*donde = &si
			}
		})
	}
	// `flex flex-wrap gap-x-4 gap-y-1.5`: en un teléfono no caben en una fila.
	selectores := ui.RejillaTarjetas(ventana, huecoDialogoDinamica, ui.Cortes{1, 3})
	casillas := ui.RejillaTarjetas(ventana, tema.Espacio(1.5), ui.Cortes{1, 2})
	return []fyne.CanvasObject{
		container.New(&selectores,
			etiquetado(c.Traducir("pivot.layout"), forma),
			etiquetado(c.Traducir("pivot.subtotals"), subtotales),
			etiquetado(c.Traducir("data.table.style"), estilo)),
		container.New(&casillas,
			total("pivot.grandRows", &d.GrandRows),
			total("pivot.grandCols", &d.GrandCols),
			casilla("pivot.repeat", d.Repeat, d.Layout == "compact", func(si bool) { d.Repeat = si }),
			casilla("pivot.blankRows", d.Blank, false, func(si bool) { d.Blank = si }),
			casilla("pivot.bandRows", d.BandRows, false, func(si bool) { d.BandRows = si }),
			casilla("pivot.bandCols", d.BandCols, false, func(si bool) { d.BandCols = si })),
	}
}
