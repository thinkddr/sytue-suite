// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El filtro avanzado
//
// Qué filas valen está en `apps/nucleo/formula/analisis/filtro_avanzado.go`; aquí, lo que se hace
// con ellas (`filtrarAvanzado` de SheetCanvas.tsx) y su cuadro (`FiltroAvanzado`).

// CmdFiltroAvanzado lleva el JSON de analisis.OrdenFiltroAvanzado; sin él, abre el cuadro.
const CmdFiltroAvanzado editor.Comando = "advfilter"

// filtrado son las filas que valen y, si se copian, dónde y con qué columnas.
type filtrado struct {
	datos       analisis.RangoDeHoja
	filas, cols []int
	en          *analisis.RangoDeHoja
}

// falloFiltro es la clave de un aviso y el encabezado que nombra.
type falloFiltro struct{ clave, campo string }

// rangoConDatos es el que dice el texto, recortado a lo usado de su hoja; nil si no vale o si no
// hay nada en él.
func (l *Libro) rangoConDatos(texto string) *analisis.RangoDeHoja {
	if x, ok := l.rangosConDatos([]string{texto}); ok && len(x) == 1 {
		return &x[0]
	}
	return nil
}

// filtrar busca las filas que valen.
func (l *Libro) filtrar(o analisis.OrdenFiltroAvanzado) (r filtrado, mal falloFiltro) {
	l.sincronizarOcultas()
	datos := l.rangoConDatos(o.Range)
	var crit *analisis.RangoDeHoja
	if o.Criteria != "" {
		crit = l.rangoConDatos(o.Criteria)
	}
	if o.CopyTo != "" {
		if x, ok := analisis.LeerRangoDeHoja(o.CopyTo, l.Hoja(), l.Hojas()); ok {
			r.en = &x
		}
	}
	if datos == nil || (crit == nil) != (o.Criteria == "") || (r.en == nil) != (o.CopyTo == "") {
		return r, falloFiltro{clave: "sheet.consolidate.bad"}
	}
	if r.en == nil && datos.Hoja != l.Hoja() {
		return r, falloFiltro{clave: "sheet.advFilter.otherSheet"}
	}
	r.datos = *datos
	campos := analisis.Encabezados(l.motor, r.datos)
	var destino []string
	if r.en != nil {
		puestos := *r.en
		if puestos.C2 == puestos.C1 { // con una celda, los que sigan
			uso, _ := l.motor.UsedRange(r.en.Hoja)
			puestos.C2 = max(puestos.C1, uso)
		}
		destino = analisis.Encabezados(l.motor, puestos)
	}
	cols, campo := analisis.ColumnasQueSeCopian(campos, destino)
	if campo != "" {
		return r, falloFiltro{"sheet.advFilter.badField", campo}
	}
	r.cols = cols
	formulaDe := func(c, f int) string {
		x := textoPlano(l.f.hojas[slices.Index(l.Hojas(), crit.Hoja)].celdas[Celda{C: c, F: f}])
		if strings.HasPrefix(x, "=") {
			return x
		}
		return ""
	}
	var unicas []int
	if o.Unique {
		unicas = cols
	}
	if r.filas, campo = analisis.FilasQueValen(l.motor, r.datos, crit, formulaDe, unicas); campo != "" {
		return r, falloFiltro{"sheet.advFilter.badField", campo}
	}
	if r.en != nil {
		return r, falloFiltro{clave: l.noCabeFiltrado(r, crit)}
	}
	return r, falloFiltro{}
}

// rectFiltrado es lo que ocupa la copia, con lo de debajo de una anterior, que se vacía.
func (l *Libro) rectFiltrado(r filtrado) formula.Rect {
	celdas := l.f.hojas[slices.Index(l.Hojas(), r.en.Hoja)].celdas
	rc := formula.Rect{C1: r.en.C1, R1: r.en.R1, C2: r.en.C1 + len(r.cols) - 1, R2: r.en.R1 + len(r.filas)}
	for {
		hay := false
		for c := rc.C1; c <= rc.C2; c++ {
			hay = hay || celdas[Celda{C: c, F: rc.R2 + 1}] != ""
		}
		if !hay {
			return rc
		}
		rc.R2++
	}
}

// noCabeFiltrado es por qué no se puede copiar ahí, o "".
func (l *Libro) noCabeFiltrado(r filtrado, crit *analisis.RangoDeHoja) (clave string) {
	rc := l.rectFiltrado(r)
	tapa := func(x *analisis.RangoDeHoja) bool {
		return x != nil && x.Hoja == r.en.Hoja && x.C1 <= rc.C2 && x.C2 >= rc.C1 && x.R1 <= rc.R2 && x.R2 >= rc.R1
	}
	if rc.C2 >= MaxColumnas || rc.R2 >= MaxFilas {
		return "sheet.msg.noRoom"
	}
	l.enHoja(slices.Index(l.Hojas(), r.en.Hoja), func() {
		if l.hayCombinadas(rc) {
			clave = "sheet.msg.mergedCells"
		}
	})
	if clave == "" && (tapa(&r.datos) || tapa(crit)) {
		return "sheet.consolidate.overlap"
	}
	return clave
}

// copiarFiltrado es `ponerFiltrado`: las filas con su formato y los valores de sus fórmulas. Los
// encabezados se escriben si no los había.
func (l *Libro) copiarFiltrado(r filtrado) {
	hojas := l.Hojas()
	de := &l.f.hojas[slices.Index(hojas, r.datos.Hoja)]
	i := slices.Index(hojas, r.en.Hoja)
	rc := l.rectFiltrado(r)
	b := nuevoBorrador()
	conTitulos := l.f.hojas[i].celdas[Celda{C: rc.C1, F: rc.R1}] != ""
	for j, col := range r.cols {
		for n, f := range append([]int{r.datos.R1}, r.filas...) {
			if n == 0 && conTitulos {
				continue
			}
			k, a := Celda{C: r.datos.C1 + col, F: f}, Celda{C: rc.C1 + j, F: rc.R1 + n}
			html := de.celdas[k]
			if esFormula(html) {
				v := l.motor.ValueAt(r.datos.Hoja, k.C, k.F)
				texto := formula.Display(v)
				if s, ok := v.(string); ok {
					texto = formula.TextoForzado(s)
				}
				html = conTexto(html, texto)
			}
			b.celdas[a], b.formatos[a] = html, de.formatoDe(k)
			b.estilos[a] = estiloCopiado(de.estilos[k], l.f.hojas[i].estilos[a])
		}
		for f := rc.R1 + len(r.filas) + 1; f <= rc.R2; f++ {
			b.celdas[Celda{C: rc.C1 + j, F: f}] = ""
		}
	}
	l.anotar()
	l.enHoja(i, func() { l.escribirBorrador(b) })
}

// ocultarNoFiltradas deja a la vista las filas que valen, y solo esas, de las de los datos.
func (l *Libro) ocultarNoFiltradas(r filtrado) {
	h := l.h()
	tramos := analisis.MostrarTramo(h.ocultFilas, r.datos.R1, r.datos.R2)
	desde := r.datos.R1 + 1
	for _, f := range append(slices.Clone(r.filas), r.datos.R2+1) {
		if f > desde {
			if n, ok := analisis.OcultarTramo(tramos, desde, f-1, MaxFilas); ok {
				tramos = n
			}
		}
		desde = f + 1
	}
	if len(tramos) == 0 {
		tramos = nil
	}
	rejilla := l.rejillaDe()
	l.anotar()
	l.version++
	h.ocultFilas = tramos
	l.seguirCeldas(rejilla, nil)
}

func (c *Lienzo) filtrarAvanzado(valor string) {
	if valor == "" {
		c.cuadroFiltroAvanzado()
		return
	}
	var o analisis.OrdenFiltroAvanzado
	if json.Unmarshal([]byte(valor), &o) != nil || o.Range == "" {
		return
	}
	l := c.Libro
	r, mal := l.filtrar(o)
	if mal.clave != "" {
		if c.AlAviso != nil {
			c.AlAviso(ui.AvisoAdvertencia, c.t("sheet.advFilter", nil), c.t(mal.clave, i18n.Vars{"name": mal.campo}))
		}
		return
	}
	switch {
	case r.en == nil:
		l.ocultarNoFiltradas(r)
	case l.f.hojas[slices.Index(l.Hojas(), r.en.Hoja)].proteccion != nil:
		c.avisarProtegida(Celda{C: r.en.C1, F: r.en.R1})
		return
	default:
		l.copiarFiltrado(r)
		if r.en.Hoja == l.Hoja() {
			c.Rejilla.elegir(formula.Rect{C1: r.en.C1, R1: r.en.R1, C2: r.en.C1 + len(r.cols) - 1, R2: r.en.R1 + len(r.filas)})
		}
	}
	c.trasCambio()
	c.contar("sheet.advFilter.done", "", i18n.Vars{"n": len(r.filas), "total": r.datos.R2 - r.datos.R1})
}

// ---- el cuadro ----

// formFiltroAvanzado es el cuadro abierto. Los campos se crean UNA vez: rehacer al teclear no les
// quita el foco.
type formFiltroAvanzado struct {
	c                       *Lienzo
	q                       *cuadro
	datos, criterios, copia *ui.Entrada
	unicas                  *ui.Eleccion
}

func (c *Lienzo) cuadroFiltroAvanzado() *formFiltroAvanzado {
	f := &formFiltroAvanzado{c: c}
	entrada := func(clave, texto string) *ui.Entrada {
		e := ui.NuevaEntrada("")
		e.Rotulo = c.t(clave, nil)
		e.PonerTexto(texto)
		e.AlCambiar(func(string) { f.rehacer() })
		return e
	}
	rango := ""
	if z := c.zonaElegida(); z.R2 > z.R1 {
		rango = Ref(z.C1, z.R1) + ":" + Ref(z.C2, z.R2)
	}
	f.datos = entrada("sheet.advFilter.range", rango)
	f.criterios, f.copia = entrada("sheet.advFilter.criteria", ""), entrada("sheet.advFilter.copyTo", "")
	f.unicas = casillaDeCuadro(c.t("sheet.advFilter.unique", nil), false, func(bool) {})
	f.q = c.abrirCuadroDe(ui.DialogoMD, "sheet.advFilter", "action.ok", func() {
		c.mandar(CmdFiltroAvanzado, analisis.OrdenFiltroAvanzado{
			Range: strings.TrimSpace(f.datos.Texto()), Criteria: strings.TrimSpace(f.criterios.Texto()),
			CopyTo: strings.TrimSpace(f.copia.Texto()), Unique: f.unicas.Marcada,
		})
	}, f.filas()...)
	f.rehacer()
	return f
}

func (f *formFiltroAvanzado) mal(e *ui.Entrada) bool {
	t := strings.TrimSpace(e.Texto())
	_, ok := analisis.LeerRangoDeHoja(t, f.c.Libro.Hoja(), f.c.Libro.Hojas())
	return t != "" && !ok
}

func (f *formFiltroAvanzado) filas() []fyne.CanvasObject {
	campo := func(e *ui.Entrada, ayuda string) fyne.CanvasObject {
		err := ""
		if e.Invalida = f.mal(e); e.Invalida {
			err = f.c.t("sheet.consolidate.bad", nil)
		}
		if ayuda != "" {
			ayuda = f.c.t(ayuda, nil)
		}
		e.Refresh()
		return ui.GrupoCampo(e.Rotulo, false, e, ayuda, err)
	}
	return []fyne.CanvasObject{
		campo(f.datos, ""), campo(f.criterios, "sheet.advFilter.criteriaHelp"),
		campo(f.copia, "sheet.advFilter.copyHelp"), f.unicas,
	}
}

func (f *formFiltroAvanzado) rehacer() {
	if f.q == nil {
		return
	}
	f.q.rehacer(f.filas()...)
	f.q.aceptar.Inerte = strings.TrimSpace(f.datos.Texto()) == "" || slices.ContainsFunc([]*ui.Entrada{f.datos, f.criterios, f.copia}, f.mal)
	f.q.aceptar.Refresh()
}
