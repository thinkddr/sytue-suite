// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// dinamicaDeVentas es un lienzo con la tabla de ventas por zona en D1.
func dinamicaDeVentas(t *testing.T) *Lienzo {
	t.Helper()
	lz := NuevoLienzo(NuevoLibro())
	lz.T = nil
	if !lz.Cargar(hojaVentas) {
		t.Fatal("no se entiende el origen")
	}
	lz.Mandar(CmdDinamica, `{"source":"A1:B4","anchor":"D1","rows":[{"field":0}],"cols":[],"values":[{"field":1,"fn":"sum"}]}`)
	return lz
}

// TestAgruparRotulosDesdeLaHoja: los rótulos elegidos se juntan en un grupo y el grupo se deshace
// con su rótulo; en un valor, avisa. Es la prueba gemela de la web.
func TestAgruparRotulosDesdeLaHoja(t *testing.T) {
	lz := dinamicaDeVentas(t)
	l := lz.Libro
	var avisos []string
	lz.AlAviso = func(_ ui.TonoAviso, titulo, _ string) { avisos = append(avisos, titulo) }
	filas := func() []analisis.CampoDinamica { return l.Dinamicas()[0].Rows }
	lz.Rejilla.Seleccionar(4, 1, false)
	lz.Mandar(CmdDinamicaAgrupar, "")
	if !slices.Equal(avisos, []string{"pivot.group.pick"}) || len(filas()) != 1 {
		t.Fatalf("agrupar un valor: avisos %v, filas %+v", avisos, filas())
	}
	lz.Rejilla.Seleccionar(3, 1, false)
	lz.Rejilla.Seleccionar(3, 2, true)
	lz.Mandar(CmdDinamicaAgrupar, "")
	quiero := []analisis.CampoDinamica{
		{Field: 0, Groups: []analisis.GrupoDinamica{{Name: "pivot.group.name", Items: []string{"Norte", "Sur"}}}}, {Field: 0},
	}
	if !reflect.DeepEqual(filas(), quiero) || l.HTML(3, 1) != "pivot.group.name" || l.HTML(4, 1) != "Norte" {
		t.Fatalf("el grupo queda %+v, con %q y %q", filas(), l.HTML(3, 1), l.HTML(4, 1))
	}
	lz.Rejilla.Seleccionar(3, 1, false)
	lz.Mandar(CmdDinamicaSoltar, "")
	if !reflect.DeepEqual(filas(), []analisis.CampoDinamica{{Field: 0}}) {
		t.Errorf("deshecho queda %+v", filas())
	}
	l.Deshacer()
	if !reflect.DeepEqual(filas(), quiero) {
		t.Errorf("deshacer no devuelve el grupo: %+v", filas())
	}
	lz.Mandar(CmdProteger, "{}")
	lz.Mandar(CmdDinamicaSoltar, "")
	if !reflect.DeepEqual(filas(), quiero) {
		t.Error("con la hoja protegida se deshace el grupo")
	}
}

// TestElCuadroHaceCamposDeLaDinamica: el campo calculado se escribe en el idioma de la persona y no
// se acepta si no se entiende; los grupos a mano y el filtro por rótulo quedan en el borrador.
func TestElCuadroHaceCamposDeLaDinamica(t *testing.T) {
	lz := dinamicaDeVentas(t)
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	f := &formDinamica{d: copiaDinamica(lz.Libro.Dinamicas()[0])}
	cab, rejilla := lz.cabecerasDinamica(ctx, f)
	nada := func() {}
	campo := func() []fyne.CanvasObject { return todos(lz.opcionesCampo(ctx, f, "rows", 0, cab, rejilla, nada)) }
	entrada := func(objs []fyne.CanvasObject, texto string) *ui.Entrada {
		t.Helper()
		for _, o := range objs {
			if e, ok := o.(*ui.Entrada); ok && e.Texto() == texto {
				return e
			}
		}
		t.Fatalf("no hay campo con «%s»", texto)
		return nil
	}

	f.anadirCalculo(ctx, cab)
	if f.abierto != "values:1" {
		t.Errorf("el campo calculado nuevo no se abre: %q", f.abierto)
	}
	objs := todos(lz.opcionesValor(ctx, f, 1, cab, rejilla, nada))
	formula := entrada(objs, "=0")
	elegirOpcion(t, objs, "Importe", 0)
	if f.d.Values[1].Formula != "=Importe" {
		t.Errorf("insertar el campo deja %q", f.d.Values[1].Formula)
	}
	formula.PonerTexto("=Importe*1,5+Nada")
	if f.valido(cab, rejilla) {
		t.Error("se acepta una fórmula con un campo que no existe")
	}
	formula.PonerTexto("=SI(Importe>100;Importe*1,5;0)")
	if got := f.d.Values[1].Formula; got != "=IF(Importe>100,Importe*1.5,0)" || !f.valido(cab, rejilla) {
		t.Errorf("la fórmula queda %q", got)
	}

	elegirOpcion(t, campo(), "pivot.group.items", 0)
	if g := f.d.Rows[0].Groups; g == nil || len(g) != 0 {
		t.Fatalf("agrupar a mano empieza con %+v", g)
	}
	elegirOpcion(t, campo(), "pivot.group.new", 0)
	elegirOpcion(t, campo(), "pivot.group.name", 1) // Sur, con Norte
	if g := f.d.Rows[0].Groups; !reflect.DeepEqual(g, []analisis.GrupoDinamica{{Name: "pivot.group.name", Items: []string{"Norte", "Sur"}}}) {
		t.Fatalf("los grupos quedan %+v", g)
	}
	nombre := entrada(campo(), "pivot.group.name")
	nombre.PonerTexto(" Costa ")
	nombre.AlEnfocar(false)
	if g := f.d.Rows[0].Groups[0].Name; g != "Costa" {
		t.Errorf("el grupo se llama %q", g)
	}
	elegirOpcion(t, campo(), "pivot.text.notBegins", 0)
	entrada(campo(), "").PonerTexto("cos")
	if x := f.d.Rows[0].Text; !reflect.DeepEqual(x, &analisis.FiltroDeRotulo{Op: "notBegins", V: "cos"}) {
		t.Errorf("el filtro por rótulo queda %+v", x)
	}
	elegirOpcion(t, campo(), "pivot.group.none", 0)
	if f.d.Rows[0].Groups != nil {
		t.Error("«Sin agrupar» deja los grupos")
	}
	for _, op := range analisis.FiltrosDeRotulo {
		if !strings.Contains(rotulosPorTexto[op], ".") {
			t.Errorf("el filtro de rótulo %s sin nombre", op)
		}
	}
}

// TestLaSegmentacionNoTocaLasOtrasAgrupaciones: elegir en la de un campo agrupado deja como estaban
// los ocultos del mismo campo sin agrupar.
func TestLaSegmentacionNoTocaLasOtrasAgrupaciones(t *testing.T) {
	grupos := []analisis.GrupoDinamica{{Name: "Costa", Items: []string{"Norte", "Este"}}}
	var d analisis.Dinamica
	d.Rows = []analisis.CampoDinamica{{Field: 0, Groups: grupos}, {Field: 0, Hidden: []string{"Sur"}}}
	d.Cols = []analisis.CampoDinamica{{Field: 0, Groups: grupos}}
	o := conOcultos(d, 0, []string{"g:Costa"})
	costa := analisis.CampoDinamica{Field: 0, Groups: grupos, Hidden: []string{"g:Costa"}}
	if !reflect.DeepEqual(o.Rows, []analisis.CampoDinamica{costa, d.Rows[1]}) || !reflect.DeepEqual(o.Cols, []analisis.CampoDinamica{costa}) || o.HiddenFilters != nil {
		t.Errorf("queda %+v", o.DefDinamica)
	}
}

// TestElCuadroDisenaYFiltraPorFecha: el diseño, el filtro por fecha y los elementos calculados
// quedan en el borrador como los guarda la web.
func TestElCuadroDisenaYFiltraPorFecha(t *testing.T) {
	lz := dinamicaDeVentas(t)
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	f := &formDinamica{d: copiaDinamica(lz.Libro.Dinamicas()[0])}
	cab, rejilla := lz.cabecerasDinamica(ctx, f)
	nada := func() {}
	diseno := func() []fyne.CanvasObject {
		return todos(container.NewVBox(f.diseno(ctx, 1280, nada)...))
	}
	casilla := func(clave string) *ui.Eleccion {
		t.Helper()
		for _, o := range diseno() {
			if c, ok := o.(*ui.Eleccion); ok && c.Etiqueta == clave {
				return c
			}
		}
		t.Fatalf("no hay casilla «%s»", clave)
		return nil
	}
	elegirOpcion(t, diseno(), "pivot.layout.outline", 0)
	if f.d.Layout != "outline" || !f.d.SubtotalsTop {
		t.Errorf("el esquema deja %+v", f.d.DefDinamica)
	}
	casilla("pivot.repeat").Tapped(nil)
	casilla("pivot.blankRows").Tapped(nil)
	casilla("pivot.bandCols").Tapped(nil)
	casilla("pivot.grandRows").Tapped(nil)
	elegirOpcion(t, diseno(), "table.style.green", 0)
	if d := f.d; !d.Repeat || !d.Blank || !d.BandCols || d.BandRows || d.Style != "green" || d.GrandRows == nil || *d.GrandRows {
		t.Errorf("el diseño queda %+v", d.DefDinamica)
	}
	elegirOpcion(t, diseno(), "pivot.subtotals.none", 0)
	if d := f.d; d.Subtotals == nil || *d.Subtotals || d.SubtotalsTop {
		t.Errorf("sin subtotales queda %+v", d.DefDinamica)
	}
	elegirOpcion(t, diseno(), "pivot.subtotals.top", 0)
	elegirOpcion(t, diseno(), "pivot.layout.compact", 0)
	if !casilla("pivot.repeat").Disabled() {
		t.Error("el compacto deja repetir los rótulos")
	}
	elegirOpcion(t, diseno(), "pivot.layout.tabular", 0)
	if d := f.d; d.Layout != "" || d.SubtotalsTop || d.Subtotals != nil {
		t.Errorf("el tabular queda %+v", d.DefDinamica)
	}

	campo := func() []fyne.CanvasObject { return todos(lz.opcionesCampo(ctx, f, "rows", 0, cab, rejilla, nada)) }
	elegirOpcion(t, campo(), "sheet.period.lastMonth", 0)
	if w := f.d.Rows[0].When; !reflect.DeepEqual(w, &analisis.FiltroDeFechas{Op: "lastMonth"}) {
		t.Errorf("el periodo queda %+v", w)
	}
	elegirOpcion(t, campo(), "pivot.when.after", 0)
	hoy := aspecto.SerialDeHoy()
	if w := f.d.Rows[0].When; !reflect.DeepEqual(w, &analisis.FiltroDeFechas{Op: "after", A: hoy}) {
		t.Errorf("«después de» empieza en %+v", w)
	}
	var fechas []*ui.Entrada
	for _, o := range campo() {
		if e, ok := o.(*ui.Entrada); ok && e.AlPulsarIcono != nil {
			fechas = append(fechas, e)
		}
	}
	if len(fechas) != 1 {
		t.Fatalf("«después de» pide %d fechas", len(fechas))
	}
	fechas[0].PonerTexto("05/03/2026")
	fechas[0].PonerTexto("05/03/")
	if w := f.d.Rows[0].When; w.A != 46086 || !fechas[0].Invalida {
		t.Errorf("la fecha queda %+v", w)
	}
	elegirOpcion(t, campo(), "pivot.where.none", 1)
	if f.d.Rows[0].When != nil {
		t.Error("«Sin filtro» deja el de fechas")
	}
	for _, op := range analisis.FiltrosDeFechas {
		if !strings.Contains(rotuloPorFecha(op), ".") {
			t.Errorf("el filtro por fecha %s sin nombre", op)
		}
	}

	for _, o := range campo() {
		if b, ok := o.(*ui.Boton); ok && b.Texto == "pivot.calcItem.add" {
			b.Tapped(nil)
		}
	}
	if x := f.d.Rows[0].Calc; !reflect.DeepEqual(x, []analisis.ElementoCalculado{{Name: "pivot.calcItem.name", Formula: "=0"}}) {
		t.Fatalf("el elemento nuevo es %+v", x)
	}
	for _, o := range campo() {
		if e, ok := o.(*ui.Entrada); ok && e.Texto() == "=0" {
			e.PonerTexto("=Norte+Oeste")
			if f.valido(cab, rejilla) {
				t.Error("se acepta un elemento que no existe")
			}
			e.PonerTexto("=Norte-Sur*0,5")
		}
	}
	if x := f.d.Rows[0].Calc[0].Formula; x != "=Norte-Sur*0.5" || !f.valido(cab, rejilla) {
		t.Errorf("la fórmula queda %q", x)
	}
	f.d.Values[0].Fn = "avg"
	if f.valido(cab, rejilla) {
		t.Error("se deja promediar con un elemento calculado")
	}
}

// TestElDisenoDeLaDinamicaEnLaHoja: la compacta sangra sus rótulos, el estilo da su color a la
// cabecera, a las bandas y al total, y al cambiar de forma o quitarla no queda nada. Con
// `SYTUE_CAPTURA` deja cómo se ve.
func TestElDisenoDeLaDinamicaEnLaHoja(t *testing.T) {
	lz := NuevoLienzo(NuevoLibro())
	lz.T = nil
	if !lz.Cargar(hojaSegmentada) {
		t.Fatal("no se entiende el origen")
	}
	l := lz.Libro
	poner := func(diseno string) {
		t.Helper()
		lz.Mandar(CmdDinamica, `{"name":"T1","source":"A1:C5","anchor":"E1","rows":[{"field":0},{"field":1}],"cols":[],"values":[{"field":2,"fn":"sum"}]`+diseno+`}`)
	}
	poner(`,"layout":"compact","subtotalsTop":true,"blank":true,"style":"green","bandRows":true`)
	var sangradas []string
	for f := range 12 {
		if l.h().estilos[Celda{C: 4, F: f}].Sangria == 1 {
			sangradas = append(sangradas, l.Crudo(4, f))
		}
	}
	if !slices.Equal(sangradas, []string{"Mesas", "Sillas", "Mesas", "Sillas"}) || l.Dinamicas()[0].Range != "E1:F10" || l.HTML(4, 1) != "<b>Norte</b>" {
		t.Errorf("la compacta sangra %q en %s", sangradas, l.Dinamicas()[0].Range)
	}
	if l.f.hojas[0].forma() != model.FormaHoja {
		t.Error("una versión de antes la abriría y perdería el diseño")
	}
	colores := func(f int) (string, string) {
		i, _ := infoTablaEn(aspecto.CompilarDinamicas(l.Dinamicas()), 4, f)
		return i.Colores()
	}
	if fondo, tinta := colores(0); fondo != "#16A34A" || tinta != "#FFFFFF" {
		t.Errorf("la cabecera va de %s y %s", fondo, tinta)
	}
	if fondo, _ := colores(9); fondo != "#F0FDF4" {
		t.Errorf("el total general va de %q", fondo)
	}
	w := test.NewTempWindow(t, lz)
	w.Resize(fyne.NewSize(900, 420))
	lz.Rejilla.Seleccionar(0, 12, false)
	guarda(t, w.Canvas().Capture())
	poner(`,"layout":"outline"`)
	if len(l.h().estilos) != 0 || l.HTML(4, 1) != "<b>Norte</b>" || l.HTML(5, 1) != "" || l.HTML(5, 2) != "Mesas" {
		t.Errorf("el esquema deja %d estilos, %q, %q y %q", len(l.h().estilos), l.HTML(4, 1), l.HTML(5, 1), l.HTML(5, 2))
	}
	poner(`,"layout":"compact"`)
	lz.Mandar(CmdDinamicaQuitarla, "T1")
	if len(l.h().estilos) != 0 || l.HTML(4, 0) != "" {
		t.Error("quitar la tabla deja algo")
	}
}
