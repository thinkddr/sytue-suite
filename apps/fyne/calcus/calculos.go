// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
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

// # Relleno rápido, consolidar y evaluar una fórmula
//
// Lo que calculan está en `apps/nucleo/formula` y lo comparten con la web; aquí, lo que se
// escribe en la hoja (`rellenarRapido` y `ponerConsolidado` de operaciones.ts) y sus cuadros
// (`Consolidar` y `EvaluarFormula` de DialogosHoja.tsx).

const (
	CmdRellenoRapido  editor.Comando = "flashfill"
	CmdConsolidar     editor.Comando = "consolidate" // JSON de analisis.OrdenConsolidar
	CmdEvaluarFormula editor.Comando = "evalformula"
)

// ---- relleno rápido ----

// rellenarRapido rellena la columna de `sel` con el patrón de lo ya escrito en ella, en la
// zona de datos de la celda o en las `filas` elegidas. El patrón sale de lo que se ve, y lo que
// sale se escribe como si se tecleara. Devuelve cuántas celdas escribe; con 0, por qué no.
func (l *Libro) rellenarRapido(sel Celda, filas *[2]int, filaOculta func(int) bool) (b *borrador, rc formula.Rect, n int, clave string) {
	zona := analisis.ZonaDeDatos(func(c, f int) bool { return l.HTML(c, f) != "" }, sel.C, sel.F)
	rc = formula.Rect{C1: sel.C, R1: zona.R1, C2: sel.C, R2: zona.R2}
	if filas != nil {
		rc.R1, rc.R2 = filas[0], filas[1]
	}
	if l.hayCombinadas(rc) {
		return nil, rc, 0, "sheet.msg.mergedCells"
	}
	cols, visibles := analisis.ColumnasDeOrigen(zona, sel.C), visiblesEntre(rc.R1, rc.R2, filaOculta)
	datos := make([]analisis.FilaRapida, len(visibles))
	soloTexto := true // de unos ejemplos que son texto sale texto: «007» no es un siete
	for i, f := range visibles {
		datos[i] = analisis.FilaRapida{Ejemplo: l.Texto(sel.C, f), Origen: mapear(cols, func(c int) string { return l.Texto(c, f) })}
		_, esTexto := l.Valor(sel.C, f).(string)
		soloTexto = soloTexto && esTexto
	}
	b = nuevoBorrador()
	for i, t := range analisis.RellenoRapido(datos) {
		if t == "" {
			continue
		}
		k := Celda{C: sel.C, F: visibles[i]}
		e := formula.Entrada{Raw: formula.TextoForzado(t)}
		if !soloTexto && !strings.HasPrefix(t, "=") {
			e = l.interpretar(k.C, k.F, t)
		}
		b.celdas[k] = conTexto(l.HTML(k.C, k.F), e.Raw)
		if e.Formato != nil {
			b.formatos[k] = (*FormatoNum)(e.Formato)
		}
		n++
	}
	if n == 0 {
		return nil, rc, 0, "sheet.flashFill.none"
	}
	return b, rc, n, ""
}

func (c *Lienzo) rellenoRapido() {
	r, l := c.Rejilla, c.Libro
	var filas *[2]int
	if rc := r.rect(); rc.R1 < rc.R2 {
		filas = &[2]int{rc.R1, rc.R2}
	}
	b, rc, n, mal := l.rellenarRapido(r.sel, filas, c.filasQueNoSeVen())
	if mal != "" {
		c.advertir("sheet.flashFill", mal)
		return
	}
	l.aplicar(b)
	r.elegir(rc)
	c.trasCambio()
	c.contar("sheet.flashFill", "sheet.flashFill.done", i18n.Vars{"n": n})
}

// ---- consolidar ----

// consolidado prepara la tabla con su esquina en `en`, con el formato de número de donde sale
// cada celda; si no se dejan enlazadas, con el valor de las fórmulas. `clave` dice por qué no.
func (l *Libro) consolidado(o analisis.OrdenConsolidar, en Celda) (b *borrador, rc formula.Rect, clave string) {
	l.sincronizarOcultas()
	rangos, ok := l.rangosConDatos(o.Ranges)
	if !ok {
		return nil, rc, "sheet.consolidate.bad"
	}
	tabla, ok := analisis.Consolidar(o, rangos, l.Hoja(), l.motor.ValueAt)
	if !ok {
		return nil, rc, "sheet.msg.noRoom"
	}
	rc = formula.Rect{C1: en.C, R1: en.F, C2: en.C - 1, R2: en.F + len(tabla) - 1}
	b = nuevoBorrador()
	hay := false
	for i, fila := range tabla {
		rc.C2 = max(rc.C2, en.C+len(fila)-1)
		for j, x := range fila {
			k, texto := Celda{C: en.C + j, F: en.F + i}, x.Texto
			hay = hay || texto != ""
			if !o.Link && strings.HasPrefix(texto, "=") {
				texto = l.valorDeFormula(texto, en)
			}
			b.celdas[k] = conTexto(l.HTML(k.C, k.F), texto)
			if x.De != nil {
				b.formatos[k] = l.f.hojas[slices.Index(l.Hojas(), x.De.Hoja)].formatoDe(Celda{C: x.De.C, F: x.De.F})
			}
		}
	}
	tapa := func(x analisis.RangoDeHoja) bool {
		return x.Hoja == l.Hoja() && x.C1 <= rc.C2 && x.C2 >= rc.C1 && x.R1 <= rc.R2 && x.R2 >= rc.R1
	}
	switch {
	case !hay:
		return nil, rc, "sheet.consolidate.empty"
	case rc.C2 >= MaxColumnas || rc.R2 >= MaxFilas:
		return nil, rc, "sheet.msg.noRoom"
	case l.hayCombinadas(rc):
		return nil, rc, "sheet.msg.mergedCells"
	case slices.ContainsFunc(rangos, tapa):
		return nil, rc, "sheet.consolidate.overlap"
	}
	return b, rc, ""
}

// rangosConDatos lee los rangos escritos; false si alguno no se entiende. Una columna entera
// llega hasta donde hay datos, y el que no tiene ninguno se deja fuera.
func (l *Libro) rangosConDatos(textos []string) ([]analisis.RangoDeHoja, bool) {
	var out []analisis.RangoDeHoja
	for _, texto := range textos {
		x, ok := analisis.LeerRangoDeHoja(texto, l.Hoja(), l.Hojas())
		if !ok {
			return nil, false
		}
		c, f := l.motor.UsedRange(x.Hoja)
		if x.C2, x.R2 = min(x.C2, c), min(x.R2, f); x.C2 >= x.C1 && x.R2 >= x.R1 {
			out = append(out, x)
		}
	}
	return out, true
}

// valorDeFormula es lo que vale una fórmula, como se guarda en una celda.
func (l *Libro) valorDeFormula(f string, en Celda) string {
	m := l.motor.EvaluarMatriz(l.Hoja(), f, en.C, en.F)
	if len(m) == 0 || len(m[0]) == 0 {
		return ""
	}
	if s, ok := m[0][0].(string); ok {
		return formula.TextoForzado(s)
	}
	return formula.Display(m[0][0])
}

func (c *Lienzo) consolidar(valor string) {
	if valor == "" {
		c.cuadroConsolidar()
		return
	}
	var o analisis.OrdenConsolidar
	if json.Unmarshal([]byte(valor), &o) != nil || !o.Valida() {
		return
	}
	b, rc, mal := c.Libro.consolidado(o, c.Rejilla.sel)
	if mal != "" {
		c.advertir("sheet.consolidate", mal)
		return
	}
	c.Libro.aplicar(b)
	c.Rejilla.elegir(rc)
	c.trasCambio()
}

// rangosDeOtrasHojas son los que se proponen: lo que hay en las demás hojas a la vista.
func (l *Libro) rangosDeOtrasHojas() []string {
	var out []string
	for i := range l.f.hojas {
		if i == l.Activa() || l.f.hojas[i].oculta {
			continue
		}
		l.enHoja(i, func() {
			if c1, f1, c2, f2, ok := l.usado(); ok {
				out = append(out, formula.PrefijoHoja(l.Hoja())+analisis.Rango{C1: c1 + 1, F1: f1 + 1, C2: c2 + 1, F2: f2 + 1}.A1())
			}
		})
	}
	if len(out) > 12 {
		return nil
	}
	return out
}

// formConsolidar es el cuadro abierto. Las casillas de los rangos se crean UNA vez: rehacer al
// teclear no les quita el foco.
type formConsolidar struct {
	c      *Lienzo
	q      *cuadro
	orden  analisis.OrdenConsolidar
	fn     *ui.Selector
	rangos []*ui.Entrada
	marcas []fyne.CanvasObject
}

func (c *Lienzo) cuadroConsolidar() *formConsolidar {
	f := &formConsolidar{c: c, orden: analisis.OrdenConsolidar{Fn: analisis.FuncionesConsolidar[0][0], Top: true, Left: true}}
	f.fn = ui.NuevoSelector(mapear(analisis.FuncionesConsolidar, func(x [2]string) string { return c.t(x[1], nil) }),
		func(i int) { f.orden.Fn = analisis.FuncionesConsolidar[i][0] })
	f.fn.Rotulo = c.t("pivot.fn", nil)
	for _, texto := range c.Libro.rangosDeOtrasHojas() {
		f.anadir(texto)
	}
	if len(f.rangos) == 0 {
		f.anadir("") // siempre queda una casilla en la que escribir
	}
	marca := func(clave string, en *bool) {
		f.marcas = append(f.marcas, casillaDeCuadro(c.t(clave, nil), *en, func(si bool) { *en = si }))
	}
	marca("sheet.consolidate.top", &f.orden.Top)
	marca("sheet.consolidate.left", &f.orden.Left)
	marca("sheet.consolidate.link", &f.orden.Link)
	f.q = c.abrirCuadro("sheet.consolidate", "action.ok", func() {
		if f.leer() {
			c.mandar(CmdConsolidar, f.orden)
		}
	}, f.filas()...)
	f.rehacer()
	return f
}

func (f *formConsolidar) anadir(texto string) {
	e := ui.NuevaEntrada("")
	e.PonerTexto(texto)
	e.AlCambiar(func(string) { f.rehacer() })
	f.rangos = append(f.rangos, e)
}

// leer deja en la orden los rangos escritos y dice si se entienden todos y hay alguno.
func (f *formConsolidar) leer() bool {
	f.orden.Ranges = nil
	bien := true
	for i, e := range f.rangos {
		texto := strings.TrimSpace(e.Texto())
		mal := false
		if texto != "" {
			_, ok := analisis.LeerRangoDeHoja(texto, f.c.Libro.Hoja(), f.c.Libro.Hojas())
			f.orden.Ranges, mal = append(f.orden.Ranges, texto), !ok
		}
		e.Rotulo = f.c.t("sheet.consolidate.range", i18n.Vars{"n": i + 1})
		if e.Invalida != mal {
			e.Invalida = mal
			e.Refresh()
		}
		bien = bien && !mal
	}
	return bien && len(f.orden.Ranges) > 0
}

func (f *formConsolidar) filas() []fyne.CanvasObject {
	f.leer()
	t := func(clave string, vars i18n.Vars) string { return f.c.t(clave, vars) }
	bloque := []fyne.CanvasObject{ui.NuevoRotulo(t("sheet.consolidate.ranges", nil), tema.TextoSM, ui.SemiNegrita, "text")}
	mal := false
	for i, e := range f.rangos {
		mal = mal || e.Invalida
		quitar := ui.NuevoBotonIcono(iconos.Cerrar, t("sheet.consolidate.remove", i18n.Vars{"n": i + 1}), func() {
			f.rangos = slices.Delete(f.rangos, i, i+1)
			f.rehacer()
		})
		quitar.Inerte = len(f.rangos) == 1
		bloque = append(bloque, container.New(filaElastica{hueco: tema.Espacio(1)}, e, quitar))
	}
	if mal {
		bloque = append(bloque, ui.NuevoParrafo(t("sheet.consolidate.bad", nil), tema.TextoSM, ui.Normal, "danger-text", varianteActual()))
	}
	mas := ui.NuevoBoton(t("sheet.consolidate.add", nil), func() { f.anadir(""); f.rehacer() }).Con(ui.Fantasma, ui.TallaSM)
	mas.Inerte = len(f.rangos) >= analisis.MaxRangosConsolidar
	bloque = append(bloque, container.New(ui.Fila{}, mas))
	return []fyne.CanvasObject{
		ui.NuevoParrafo(t("sheet.consolidate.at", i18n.Vars{"ref": Ref(f.c.Rejilla.sel.C, f.c.Rejilla.sel.F)}), tema.TextoSM, ui.Normal, "text-muted", varianteActual()),
		ui.GrupoCampo(f.fn.Rotulo, false, f.fn, "", ""),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, bloque...),
		container.New(ui.Columna{Hueco: huecoOpcion}, f.marcas...),
	}
}

func (f *formConsolidar) rehacer() {
	if f.q == nil {
		return
	}
	f.q.rehacer(f.filas()...)
	f.q.aceptar.Inerte = !f.leer()
	f.q.aceptar.Refresh()
}

// ---- evaluar una fórmula ----

// marcoEvaluacion es la fórmula de una celda, para verla paso a paso, y por cuál va.
type marcoEvaluacion struct {
	hoja  string
	celda Celda
	pasos []formula.Paso
	i     int
}

// marcoDeEvaluacion son los pasos de la fórmula de una celda de cualquier hoja; false si no
// tiene, no hay nada que calcular o está oculta por la protección.
func (l *Libro) marcoDeEvaluacion(hoja string, k Celda) (marcoEvaluacion, bool) {
	l.sincronizarOcultas()
	i := slices.IndexFunc(l.Hojas(), func(h string) bool { return strings.EqualFold(h, hoja) })
	if i < 0 {
		return marcoEvaluacion{}, false
	}
	m := marcoEvaluacion{hoja: l.f.hojas[i].nombre, celda: k}
	l.enHoja(i, func() {
		if esFormula(l.HTML(k.C, k.F)) && !l.FormulaOculta(k.C, k.F) {
			m.pasos = l.motor.Pasos(m.hoja, l.Crudo(k.C, k.F), k.C, k.F)
		}
	})
	return m, len(m.pasos) > 0
}

// formEvaluar es el cuadro: la fórmula de la celda, calculada por partes. Cada una se subraya
// antes de cambiarla por lo que da; si es una celda con otra fórmula, se puede entrar en ella.
type formEvaluar struct {
	c    *Lienzo
	q    *cuadro
	pila []marcoEvaluacion
}

func (c *Lienzo) evaluarFormula() *formEvaluar {
	m, ok := c.Libro.marcoDeEvaluacion(c.Libro.Hoja(), c.Rejilla.sel)
	if !ok {
		c.advertir("sheet.evaluate", "sheet.evaluate.none")
		return nil
	}
	f := &formEvaluar{c: c, pila: []marcoEvaluacion{m}}
	f.q = c.abrirCuadro("sheet.evaluate", "", nil, f.filas()...)
	if f.q != nil {
		f.q.cerrar.Con(ui.Fantasma, ui.TallaMD).Refresh() // la acción principal es «Calcular»
	}
	return f
}

func (f *formEvaluar) actual() *marcoEvaluacion { return &f.pila[len(f.pila)-1] }

func (f *formEvaluar) filas() []fyne.CanvasObject {
	t := func(clave string) string { return f.c.t(clave, nil) }
	var out []fyne.CanvasObject
	for _, m := range f.pila {
		out = append(out, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(formula.PrefijoHoja(m.hoja)+Ref(m.celda.C, m.celda.F), tema.TextoSM, ui.SemiNegrita, "text"),
			m.caja()))
	}
	boton := func(clave string, v ui.Variante, hacer func()) fyne.CanvasObject {
		return ui.NuevoBoton(t(clave), func() { hacer(); f.q.rehacer(f.filas()...) }).Con(v, ui.TallaMD)
	}
	avanzar := func() { f.actual().i++ }
	m, ayuda := f.actual(), "sheet.evaluate.end"
	var botones []fyne.CanvasObject
	vuelve := ui.Primario
	if m.i < len(m.pasos) {
		ayuda, vuelve = "sheet.evaluate.help", ui.Secundario
		botones = append(botones, boton("sheet.evaluate.step", ui.Primario, avanzar))
		if k := m.pasos[m.i].Celda; k != nil {
			hoja := k.Sheet
			if hoja == "" {
				hoja = m.hoja
			}
			if dentro, ok := f.c.Libro.marcoDeEvaluacion(hoja, Celda{C: k.Col, F: k.Row}); ok {
				botones = append(botones, boton("sheet.evaluate.in", ui.Secundario, func() { f.pila = append(f.pila, dentro) }))
			}
		}
	} else if len(f.pila) == 1 {
		botones = append(botones, boton("sheet.evaluate.restart", ui.Primario, func() { m.i = 0 }))
	}
	if len(f.pila) > 1 {
		botones = append(botones, boton("sheet.evaluate.out", vuelve, func() { f.pila = f.pila[:len(f.pila)-1]; avanzar() }))
	}
	return append(out,
		ui.NuevoParrafo(t(ayuda), tema.TextoSM, ui.Normal, "text-muted", varianteActual()),
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(botones), Partir: true, SaltoFila: tema.Espacio(2)}, botones...))
}

// caja es la fórmula por donde va, con lo que se calcula ahora subrayado; al acabar, su valor.
func (m marcoEvaluacion) caja() fyne.CanvasObject {
	ver := func(s string) string { return formula.AlEnsenar(s, region) }
	antes, parte, despues := "", "", ver(m.pasos[len(m.pasos)-1].Valor)
	if m.i < len(m.pasos) {
		p := m.pasos[m.i]
		antes, parte, despues = "="+ver(p.Antes), ver(p.Parte), ver(p.Despues)
	}
	v := varianteActual()
	p := ui.NuevoParrafo(antes+parte+despues, tema.TextoSM, ui.Normal, "text", v)
	p.PartirPalabras = true
	p.Trozos = func(lineas []string) [][]ui.TrozoDeParrafo {
		return subrayar(p.Texto, len(antes), len(antes)+len(parte), lineas)
	}
	return ui.DentroDeCaja(ui.NuevaCaja(tema.Color("bg-subtle", v), ui.BordeSobre("border", "bg-subtle", v), tema.RadioMD).ConTrazo(),
		ui.MargenXY(tema.Espacio(3), tema.Espacio(2)), p)
}

// subrayar parte las líneas de un texto para subrayar lo que va de `ini` a `fin` en él.
func subrayar(texto string, ini, fin int, lineas []string) [][]ui.TrozoDeParrafo {
	out := make([][]ui.TrozoDeParrafo, len(lineas))
	pos := 0
	for i, l := range lineas {
		if salto := strings.Index(texto[pos:], l); salto > 0 { // el espacio por el que se partió
			pos += salto
		}
		a, z := min(max(ini-pos, 0), len(l)), min(max(fin-pos, 0), len(l))
		for _, t := range []ui.TrozoDeParrafo{{Texto: l[:a]}, {Texto: l[a:z], Subrayado: true}, {Texto: l[z:]}} {
			if t.Texto != "" {
				out[i] = append(out[i], t)
			}
		}
		pos = min(pos+len(l), len(texto))
	}
	return out
}
