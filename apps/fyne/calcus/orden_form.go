// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// formOrden es el cuadro «Ordenar por varias columnas» (`OrdenarVarias`): si va de izquierda a
// derecha, si hay encabezados y los niveles.
type formOrden struct {
	c  *Lienzo
	rc formula.Rect
	o  ordenFilas
	q  *cuadro
	// listas son los días y los meses del idioma, que ya tienen su orden.
	listas [][]string
}

func (c *Lienzo) cuadroOrden(rc formula.Rect) *formOrden {
	f := &formOrden{c: c, rc: rc, listas: listasDelIdioma(i18n.Locale(region.Idioma))}
	f.girar(false)
	f.q = c.abrirCuadro("sheet.sortMulti", "action.apply", func() { c.mandar(CmdOrdenVarias, f.o) }, f.filas()...)
	return f
}

func (f *formOrden) rehacer() { f.q.rehacer(f.filas()...) }

// valor es lo que hay en la celda `i` de la columna k; de izquierda a derecha, de la fila k.
func (f *formOrden) valor(k, i int) formula.Value {
	if f.o.Columnas {
		return f.c.Libro.Valor(i, k)
	}
	return f.c.Libro.Valor(k, i)
}

// girado es el rango con las filas por columnas si se ordena de izquierda a derecha.
func (f *formOrden) girado() formula.Rect {
	if f.o.Columnas {
		return formula.Rect{C1: f.rc.R1, R1: f.rc.C1, C2: f.rc.R2, R2: f.rc.C2}
	}
	return f.rc
}

// girar empieza de nuevo en la otra dirección.
func (f *formOrden) girar(columnas bool) {
	f.o = ordenFilas{Columnas: columnas}
	rc, elegida := f.girado(), f.c.Rejilla.sel.C
	if columnas {
		elegida = f.c.Rejilla.sel.F
	}
	f.o.Cabecera = pareceCabecera(rc, f.valor)
	f.o.Claves = []claveOrden{{Col: min(max(elegida, rc.C1), f.ultima())}}
}

// ultima es la última columna por la que se puede ordenar.
func (f *formOrden) ultima() int {
	rc := f.girado()
	if f.o.Columnas {
		return min(rc.C2, rc.C1+maxFilasEje-1)
	}
	return rc.C2
}

func (f *formOrden) rotulo(k int) string {
	letra := f.c.t("common.columnN", i18n.Vars{"n": formula.NumToCol(k)})
	if f.o.Columnas {
		letra = f.c.t("sheet.sort.row", i18n.Vars{"n": k + 1})
	}
	if titulo := formula.Display(f.valor(k, f.girado().R1)); f.o.Cabecera && titulo != "" {
		return titulo + " (" + letra + ")"
	}
	return letra
}

// libres son las columnas por cuyos valores aún no se ordena, y la del nivel `mio`: por los
// valores de una columna solo se ordena una vez; por colores, una por cada uno.
func (f *formOrden) libres(mio int) []int {
	var out []int
	for k := f.girado().C1; k <= f.ultima(); k++ {
		i := slices.IndexFunc(f.o.Claves, func(x claveOrden) bool { return x.Por == "" && x.Col == k })
		if i < 0 || i == mio || mio >= 0 && f.o.Claves[mio].Por != "" {
			out = append(out, k)
		}
	}
	return out
}

// hay es lo que tiene la columna k, sin su encabezado si lo lleva.
func (f *formOrden) hay(k int) loQueHay {
	rc := f.girado()
	desde := rc.R1
	if f.o.Cabecera {
		desde++
	}
	estilo := f.c.Libro.estiloVisto(f.c.Libro.h())
	return queHay(rc.R2-desde+1, func(i int) (formula.Value, estiloVisto) {
		c, r := k, desde+i
		if f.o.Columnas {
			c, r = r, c
		}
		return f.c.Libro.Valor(c, r), estilo(c, r)
	})
}

func (f *formOrden) filas() []fyne.CanvasObject {
	c := f.c
	var out []fyne.CanvasObject
	if f.rc.C2 > f.rc.C1 {
		out = append(out, casillaDeCuadro(c.t("sheet.sort.across", nil), f.o.Columnas, func(si bool) { f.girar(si); f.rehacer() }))
	}
	cabecera := "sheet.sort.header"
	if f.o.Columnas {
		cabecera = "sheet.sort.headerCol"
	}
	out = append(out, casillaDeCuadro(c.t(cabecera, nil), f.o.Cabecera, func(si bool) { f.o.Cabecera = si; f.rehacer() }))
	for i := range f.o.Claves {
		out = append(out, f.nivel(i))
	}
	if libres := f.libres(-1); len(libres) > 0 && len(f.o.Claves) < maxClaves {
		mas := ui.NuevoBoton(c.t("query.addLevel", nil), func() {
			f.o.Claves = append(slices.Clone(f.o.Claves), claveOrden{Col: libres[0]})
			f.rehacer()
		}).Con(ui.Secundario, ui.TallaMD)
		mas.Icono = iconos.Mas
		out = append(out, container.New(ui.Fila{}, mas))
	}
	return out
}

// nivel es `NivelOrden`: la columna, según qué y en qué orden.
func (f *formOrden) nivel(i int) fyne.CanvasObject {
	c, k := f.c, &f.o.Claves[i]
	nombre := c.t("sheet.sort.then", nil)
	if i == 0 {
		nombre = c.t("sheet.sort.by", nil)
	}
	cols := f.libres(i)
	columna := ui.NuevoSelector(mapear(cols, f.rotulo), func(j int) {
		// Otra columna tiene otros valores y otros colores: se empieza por sus valores.
		*k = claveOrden{Col: cols[j], Desc: k.Desc}
		f.rehacer()
	})
	columna.Elegida, columna.Rotulo = slices.Index(cols, k.Col), nombre+": "+c.t("common.column", nil)
	primera := []fyne.CanvasObject{columna}
	if len(f.o.Claves) > 1 {
		primera = append(primera, ui.NuevoBotonIcono(iconos.Cerrar, c.t("sheet.sort.removeLevel", i18n.Vars{"n": i + 1}), func() {
			f.o.Claves = slices.Delete(slices.Clone(f.o.Claves), i, i+1)
			f.rehacer()
		}))
	}
	hay := f.hay(k.Col)
	out := []fyne.CanvasObject{
		ui.NuevoRotulo(nombre, tema.TextoSM, ui.SemiNegrita, "text"),
		container.New(filaElastica{hueco: tema.Espacio(2)}, primera...),
		container.New(filaElastica{hueco: tema.Espacio(2)}, f.segun(k, nombre, hay), f.sentido(k, nombre)),
	}
	switch {
	case k.Por != "":
		out = append(out, c.muestrasDe(k.Por, hay.colores[k.Por], k.muestra(), nombre+": ", func(s string) { k.ponMuestra(s); f.rehacer() }))
	case k.Lista != nil:
		out = append(out, f.lista(k, nombre, hay)...)
	}
	return container.New(ui.Columna{Hueco: huecoOpcion}, out...)
}

// segun elige por qué ordena el nivel: los valores, un color o un icono de los que hay o una lista propia.
func (f *formOrden) segun(k *claveOrden, nombre string, hay loQueHay) fyne.CanvasObject {
	const valores, lista = "values", "list"
	ids, rotulos := []string{valores}, []string{f.c.t("common.values", nil)}
	poner := func(id, clave string) { ids, rotulos = append(ids, id), append(rotulos, f.c.t(clave, nil)) }
	for _, x := range [][2]string{{porRelleno, "filtro.op.fill"}, {porLetra, "filtro.op.fontColor"}, {porIcono, "filtro.op.icon"}} {
		if len(hay.colores[x[0]]) > 0 {
			poner(x[0], x[1])
		}
	}
	poner(lista, "sheet.sort.list")
	s := ui.NuevoSelector(rotulos, func(j int) {
		nueva := claveOrden{Col: k.Col, Desc: k.Desc}
		switch ids[j] {
		case valores:
		case lista:
			// Vacía pero no nil: así el nivel sigue siendo de lista aunque no haya valores.
			nueva.Lista = append([]string{}, listaSugerida(hay.valores, f.listas)...)
		default:
			nueva.Por = ids[j]
			nueva.ponMuestra(hay.colores[ids[j]][0])
		}
		*k = nueva
		f.rehacer()
	})
	switch {
	case k.Por != "":
		s.Elegida = max(slices.Index(ids, k.Por), 0)
	case k.Lista != nil:
		s.Elegida = len(ids) - 1
	}
	s.Rotulo = nombre + ": " + f.c.t("sheet.sort.on", nil)
	return s
}

func (f *formOrden) sentido(k *claveOrden, nombre string) fyne.CanvasObject {
	asc, desc := "query.sort.asc", "query.sort.desc"
	if k.Por != "" {
		asc, desc = "sheet.sort.first", "sheet.sort.last"
	}
	s := ui.NuevoSelector([]string{f.c.t(asc, nil), f.c.t(desc, nil)}, func(j int) { k.Desc = j == 1 })
	s.Rotulo, s.Ancho = nombre+": "+f.c.t("pivot.order", nil), anchoSentido
	if k.Desc {
		s.Elegida = 1
	}
	return s
}

// lista elige una de las del idioma u otra, que se escribe con un elemento por línea.
func (f *formOrden) lista(k *claveOrden, nombre string, hay loQueHay) []fyne.CanvasObject {
	rotulos := mapear(f.listas, func(l []string) string { return strings.Join(l[:min(3, len(l))], ", ") + "…" })
	rotulos = append(rotulos, f.c.t("sheet.sort.list.other", nil))
	s := ui.NuevoSelector(rotulos, func(j int) {
		elegida := hay.valores
		if j < len(f.listas) {
			elegida = f.listas[j]
		}
		k.Lista = append([]string{}, elegida...)
		f.rehacer()
	})
	s.Rotulo = nombre + ": " + f.c.t("sheet.sort.list", nil)
	s.Elegida = slices.IndexFunc(f.listas, func(l []string) bool { return slices.Equal(l, k.Lista) })
	if s.Elegida >= 0 {
		return []fyne.CanvasObject{s}
	}
	s.Elegida = len(f.listas)
	area := ui.NuevaAreaTexto(f.c.t("sheet.sort.list.items", nil))
	area.Rotulo = nombre + ": " + f.c.t("sheet.sort.list.items", nil)
	area.PonerTexto(strings.Join(k.Lista, "\n"))
	area.AlCambiar(func(s string) { k.Lista = strings.Split(s, "\n") })
	return []fyne.CanvasObject{s, area}
}
