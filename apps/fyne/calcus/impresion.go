// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Configurar la impresión de la hoja (`ConfigurarImpresion` de DialogosHoja.tsx): área, títulos
// que se repiten, papel, márgenes y tamaño. Quien pagina es el núcleo
// (apps/nucleo/office/model/sheet_impresion.go).

// Impresion es cómo sale en papel la hoja activa; la de serie si no dice nada.
func (l *Libro) Impresion() analisis.Impresion {
	if p := l.h().impresion; p != nil {
		return *p
	}
	return analisis.Impresion{}
}

// PonerImpresion la cambia; la de serie no se guarda.
func (l *Libro) PonerImpresion(p analisis.Impresion) {
	l.anotar()
	l.version++
	l.h().impresion = p.Sana()
}

// impresionCon es la de la hoja con otra área.
func (h *hojaLibro) impresionCon(area string) *analisis.Impresion {
	p := *h.impresion
	p.Area = area
	return &p
}

// configurarImpresion pone la que trae el comando o, sin valor, abre el cuadro.
func (c *Lienzo) configurarImpresion(valor string) {
	if valor == "" {
		c.cuadroImpresion(c.Libro.Impresion(), c.Rejilla.seleccionParaImprimir())
		return
	}
	var p analisis.Impresion
	if json.Unmarshal([]byte(valor), &p) != nil {
		return
	}
	c.Libro.PonerImpresion(p)
	c.trasCambio()
}

// seleccionParaImprimir es el área elegida. Columnas o filas enteras se piden como tales:
// «B:D» sigue valiendo si la hoja crece. "" es toda la hoja.
func (r *Rejilla) seleccionParaImprimir() string {
	c1, f1, c2, f2 := r.Rango()
	c2, f2 = r.hastaElFin(c1, f1, c2, f2)
	cols, filas := f2 == MaxFilas-1, c2 == MaxColumnas-1
	rg := analisis.Rango{C1: c1 + 1, F1: f1 + 1, C2: c2 + 1, F2: f2 + 1}
	switch {
	case cols && filas:
		return ""
	case cols:
		rg.F1, rg.F2 = 0, 0
	case filas:
		rg.C1, rg.C2 = 0, 0
	}
	return rg.A1()
}

// Cómo se elige el tamaño, en el orden del selector (`sheet.print.fit.*`).
const (
	impresionAncho = iota
	impresionUnaPagina
	impresionPaginas
	impresionEscala
)

var clavesTamanoImpresion = []string{"width", "page", "pages", "scale"}

func tamanoImpresion(p analisis.Impresion) int {
	switch {
	case p.Scale != 0:
		return impresionEscala
	case p.FitW == 1 && p.FitH == 1:
		return impresionUnaPagina
	case p.FitW <= 1 && p.FitH == 0:
		return impresionAncho
	}
	return impresionPaginas
}

// margenesConNombre son los que se eligen sin escribirlos; el siguiente es «a medida».
var margenesConNombre = [][4]float64{analisis.MargenesDeSerie, analisis.MargenesEstrechos, analisis.MargenesAnchos}

// formImpresion es el cuadro abierto: lo escrito, tal cual, y sus controles.
type formImpresion struct {
	c *Lienzo
	q *cuadro

	campos map[string]*ui.Entrada
	texto  map[string]string
	antes  analisis.Impresion // de la que siguen los saltos y el encabezado, que no se eligen aquí
	papel  *ui.Selector
	giro   *ui.Selector
	margen *ui.Selector
	tamano *ui.Selector
	elegir *ui.Boton
}

func (c *Lienzo) cuadroImpresion(antes analisis.Impresion, seleccion string) *formImpresion {
	f := &formImpresion{c: c, antes: antes, campos: map[string]*ui.Entrada{}, texto: map[string]string{}}
	campo := func(id, rotulo, valor string) {
		e := ui.NuevaEntrada("")
		e.PonerTexto(valor)
		e.Rotulo = rotulo
		e.AlCambiar(func(s string) { f.texto[id] = s; f.rehacer() })
		f.campos[id], f.texto[id] = e, valor
	}
	campo("area", c.t("sheet.print.area", nil), strings.ReplaceAll(antes.Area, ",", ", "))
	campo("rows", c.t("sheet.print.rows", nil), antes.Rows)
	campo("cols", c.t("sheet.print.cols", nil), antes.Cols)
	margenes := antes.Margenes()
	for i, m := range margenes {
		campo(ladoImpresion(i), c.t(ladosImpresion[i], nil)+" (mm)", formula.Display(m))
	}
	campo("wide", c.t("sheet.print.wide", nil), oNada(antes.FitW))
	campo("tall", c.t("sheet.print.tall", nil), oNada(antes.FitH))
	escala := antes.Scale
	if escala == 0 {
		escala = 100
	}
	campo("scale", c.t("sheet.print.percent", nil), strconv.Itoa(escala))

	selector := func(rotulo string, elegida int, claves ...string) *ui.Selector {
		s := ui.NuevoSelector(mapear(claves, func(k string) string { return c.t(k, nil) }), func(int) { f.rehacer() })
		s.Elegida, s.Rotulo = elegida, c.t(rotulo, nil)
		return s
	}
	f.papel = selector("layout.size.label", slices.Index(analisis.Papeles, antes.Paper)+1,
		"layout.size.a4", "A3", "A5", "layout.size.letter", "layout.size.legal")
	copy(f.papel.Opciones[1:], analisis.Papeles[:2]) // los ISO se llaman igual en todas partes
	apaisado := 0
	if antes.Landscape {
		apaisado = 1
	}
	f.giro = selector("layout.orientation", apaisado, "layout.orientation.portrait", "layout.orientation.landscape")
	conNombre := slices.Index(margenesConNombre, margenes)
	if conNombre < 0 {
		conNombre = len(margenesConNombre)
	}
	f.margen = selector("layout.margins.label", conNombre,
		"layout.margins.normal", "layout.margins.narrow", "layout.margins.wide", "pdf.tools.size.custom")
	f.margen.AlElegir = func(i int) {
		if i < len(margenesConNombre) { // «a medida» parte de los que había elegidos
			for l, m := range margenesConNombre[i] {
				f.texto[ladoImpresion(l)] = formula.Display(m)
				f.campos[ladoImpresion(l)].PonerTexto(formula.Display(m))
			}
		}
		f.rehacer()
	}
	f.tamano = selector("sheet.print.fit", tamanoImpresion(antes),
		mapear(clavesTamanoImpresion, func(k string) string { return "sheet.print.fit." + k })...)
	f.elegir = ui.NuevoBoton(c.t("sheet.print.useSelection", nil), func() { f.campos["area"].PonerTexto(seleccion) }).Con(ui.Fantasma, ui.TallaSM)

	f.q = c.abrirCuadro("sheet.print.setup", "action.apply", func() {
		if p, errores := f.leer(); len(errores) == 0 {
			c.mandar(CmdImpresion, p)
		}
	}, f.filas()...)
	f.rehacer()
	return f
}

// ladosImpresion son los rótulos de los márgenes, en el orden en que se guardan.
var ladosImpresion = [4]string{"chart.legend.top", "image.align.right", "chart.legend.bottom", "image.align.left"}

func ladoImpresion(i int) string { return "margin" + strconv.Itoa(i) }

func oNada(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// leer es lo escrito, con lo que falla en cada campo (su texto, o "" si basta con marcarlo).
func (f *formImpresion) leer() (analisis.Impresion, map[string]string) {
	errores := map[string]string{}
	t := func(clave string, vars i18n.Vars) string { return f.c.t(clave, vars) }
	leido := func(id, mal string, lee func(string) (string, bool)) string {
		if strings.TrimSpace(f.texto[id]) == "" {
			return ""
		}
		s, ok := lee(f.texto[id])
		if !ok {
			errores[id] = t(mal, nil)
		}
		return s
	}
	p := analisis.Impresion{
		Area:      leido("area", "sheet.print.badArea", analisis.AreaDeImpresion),
		Rows:      leido("rows", "sheet.print.badRows", analisis.FilasDeTitulo),
		Cols:      leido("cols", "sheet.print.badCols", analisis.ColumnasDeTitulo),
		Landscape: f.giro.Elegida == 1,
		RowBreaks: f.antes.RowBreaks,
		ColBreaks: f.antes.ColBreaks,

		HeaderFooter: f.antes.HeaderFooter,
	}
	if f.papel.Elegida > 0 {
		p.Paper = analisis.Papeles[f.papel.Elegida-1]
	}
	f.leerMargenes(&p, errores)
	entero := func(id string, minimo, maximo int) int {
		if strings.TrimSpace(f.texto[id]) == "" {
			return 0
		}
		n, ok := numeroEstricto(f.texto[id])
		if !ok || n != float64(int(n)) || int(n) < minimo || int(n) > maximo {
			errores[id] = ""
		}
		return int(n)
	}
	switch f.tamano.Elegida {
	case impresionUnaPagina:
		p.FitW, p.FitH = 1, 1
	case impresionPaginas:
		p.FitW, p.FitH = entero("wide", 1, analisis.MaxPaginasAjuste), entero("tall", 1, analisis.MaxPaginasAjuste)
		if p.FitW+p.FitH == 0 {
			errores["pages"] = ""
		}
	case impresionEscala:
		p.Scale = entero("scale", analisis.MinEscalaImpresion, analisis.MaxEscalaImpresion)
		if _, mal := errores["scale"]; mal || p.Scale == 0 {
			errores["scale"] = t("sheet.print.badScale", i18n.Vars{"min": analisis.MinEscalaImpresion, "max": analisis.MaxEscalaImpresion})
		}
	}
	return p, errores
}

func (f *formImpresion) leerMargenes(p *analisis.Impresion, errores map[string]string) {
	switch i := f.margen.Elegida; {
	case i == 0: // los de serie no se guardan
	case i < len(margenesConNombre):
		p.Margins = margenesConNombre[i][:]
	default:
		for l := range ladosImpresion {
			n, ok := numeroEstricto(f.texto[ladoImpresion(l)])
			if !ok || !(n >= 0 && n <= analisis.MaxMargenMm) {
				errores[ladoImpresion(l)] = ""
			}
			p.Margins = append(p.Margins, n)
		}
	}
}

func (f *formImpresion) filas() []fyne.CanvasObject {
	_, errores := f.leer()
	campo := func(id, ayuda string) fyne.CanvasObject {
		e := f.campos[id]
		_, mal := errores[id]
		if e.Invalida != mal {
			e.Invalida = mal
			e.Refresh()
		}
		return ui.GrupoCampo(e.Rotulo, false, e, ayuda, errores[id])
	}
	elegir := func(s *ui.Selector) fyne.CanvasObject { return ui.GrupoCampo(s.Rotulo, false, s, "", "") }
	dos := func(os ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(&ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(3)}, os...)
	}
	out := []fyne.CanvasObject{
		container.New(ui.Columna{Hueco: huecoOpcion}, campo("area", f.c.t("sheet.print.areaHelp", nil)), container.New(ui.Fila{}, f.elegir)),
		campo("rows", ""), campo("cols", ""),
		dos(elegir(f.papel), elegir(f.giro)),
		elegir(f.margen),
	}
	if f.margen.Elegida == len(margenesConNombre) {
		out = append(out, dos(campo(ladoImpresion(0), ""), campo(ladoImpresion(1), ""), campo(ladoImpresion(2), ""), campo(ladoImpresion(3), "")))
	}
	out = append(out, elegir(f.tamano))
	switch f.tamano.Elegida {
	case impresionPaginas:
		out = append(out, dos(campo("wide", ""), campo("tall", "")),
			ui.NuevoParrafo(f.c.t("sheet.print.autoHelp", nil), tema.TextoSM, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	case impresionEscala:
		out = append(out, campo("scale", ""))
	}
	return out
}

func (f *formImpresion) rehacer() {
	if f.q == nil {
		return
	}
	f.q.rehacer(f.filas()...)
	_, errores := f.leer()
	f.q.aceptar.Inerte = len(errores) > 0
	f.q.aceptar.Refresh()
}
