// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// TestElDetalleAbreLosRegistros: el doble toque en un valor de la tabla abre los registros que
// resume en una hoja nueva, como tabla y con su formato; en un rótulo, edita. Es la prueba
// gemela de la web (`sheets-dinamica-panel.test.tsx`).
func TestElDetalleAbreLosRegistros(t *testing.T) {
	lz := NuevoLienzo(NuevoLibro())
	lz.T = nil
	if !lz.Cargar(hojaVentas) {
		t.Fatal("no se entiende el origen")
	}
	w := test.NewTempWindow(t, lz)
	w.Resize(fyne.NewSize(1200, 700))
	l := lz.Libro
	lz.Mandar(CmdDinamica, `{"source":"A1:B4","anchor":"D1","rows":[{"field":0}],"cols":[],"values":[{"field":1,"fn":"sum"}]}`)
	doble := func(k Celda) {
		vw := lz.Rejilla.vista()
		lz.Rejilla.DoubleTapped(&fyne.PointEvent{Position: fyne.NewPos(vw.x(k.C)+4, vw.y(k.F)+4)})
	}
	doble(Celda{C: 3, F: 1})
	if !lz.Rejilla.editando || len(l.Hojas()) != 1 {
		t.Fatalf("el doble toque en un rótulo no edita: hojas %v", l.Hojas())
	}
	lz.Rejilla.Cancelar()
	doble(Celda{C: 4, F: 1})
	if len(l.Hojas()) != 2 || l.Activa() != 1 || lz.Rejilla.editando {
		t.Fatalf("el doble toque en un valor deja las hojas %v y la activa %d", l.Hojas(), l.Activa())
	}
	got := make([]string, 0, 4)
	for f := range 4 {
		got = append(got, l.HTML(0, f)+"|"+l.HTML(1, f))
	}
	if quiero := []string{"<b>Zona</b>|<b>Importe</b>", "Norte|100", "Norte|25", "|"}; !slices.Equal(got, quiero) {
		t.Errorf("los registros son %q y no %q", got, quiero)
	}
	if l.FormatoNumero(1, 2).ID != "currency" {
		t.Error("los registros pierden su formato")
	}
	if ts := l.h().tablas; len(ts) != 1 || ts[0].Range != "A1:B3" || !reflect.DeepEqual(l.Autofiltro(), &Autofiltro{C2: 1}) {
		t.Errorf("la hoja no es una tabla con su filtro: %+v, %+v", ts, l.Autofiltro())
	}
	l.Deshacer()
	if len(l.Hojas()) != 1 {
		t.Error("deshacer no quita la hoja")
	}
}

// TestElDetalleEnElMenu: «Ver los registros» solo sale sobre la tabla dinámica, avisa si la casilla
// no resume nada y no hace hojas con la hoja ni con el libro protegidos.
func TestElDetalleEnElMenu(t *testing.T) {
	lz := NuevoLienzo(NuevoLibro())
	lz.T = nil
	if !lz.Cargar(hojaVentas) {
		t.Fatal("no se entiende el origen")
	}
	var avisos []string
	lz.AlAviso = func(_ ui.TonoAviso, titulo, _ string) { avisos = append(avisos, titulo) }
	l := lz.Libro
	lz.Mandar(CmdDinamica, `{"source":"A1:B4","anchor":"D1","rows":[{"field":0}],"cols":[],"values":[{"field":1,"fn":"sum"}]}`)
	sale := func(c, f int) (vivo, esta bool) {
		lz.Rejilla.Seleccionar(c, f, false)
		for _, o := range lz.opcionesContextuales(menuCeldas) {
			if o.cmd == CmdDinamicaDetalle {
				return o.vivo, true
			}
		}
		return false, false
	}
	if _, esta := sale(0, 0); esta {
		t.Error("el menú ofrece los registros fuera de la tabla dinámica")
	}
	if vivo, esta := sale(3, 0); !esta || !vivo {
		t.Error("el menú no ofrece los registros en la tabla dinámica")
	}
	avisos = nil
	lz.Mandar(CmdDinamicaDetalle, "")
	if len(l.Hojas()) != 1 || !slices.Equal(avisos, []string{"pivot.detail.none"}) {
		t.Errorf("en un encabezado: hojas %v, avisos %v", l.Hojas(), avisos)
	}
	lz.Mandar(CmdProtegerLibro, "{}")
	sale(4, 1)
	lz.Mandar(CmdDinamicaDetalle, "")
	if len(l.Hojas()) != 1 {
		t.Error("con el libro protegido se hace la hoja")
	}
	lz.Mandar(CmdDesprotegerLibro, "")
	lz.Mandar(CmdProteger, "{}")
	if vivo, _ := sale(4, 1); vivo {
		t.Error("con la hoja protegida, los registros siguen vivos")
	}
	lz.Mandar(CmdDinamicaDetalle, "")
	if len(l.Hojas()) != 1 {
		t.Error("con la hoja protegida se hace la hoja")
	}
}

// TestElCuadroOrdenaYFiltraPorUnValor: las opciones de un campo y las de un valor dejan en el
// borrador lo que elige la persona, y se guardan como en la web.
func TestElCuadroOrdenaYFiltraPorUnValor(t *testing.T) {
	lz := NuevoLienzo(NuevoLibro())
	lz.T = nil
	if !lz.Cargar(hojaVentas) {
		t.Fatal("no se entiende el origen")
	}
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	f := &formDinamica{d: borradorDinamica("A1:B4")}
	f.d.Rows = []analisis.CampoDinamica{{Field: 0}}
	f.d.Values = []analisis.ValorDinamica{{Field: 1, Fn: "sum"}, {Field: 1, Fn: "count"}}
	cab, rejilla := lz.cabecerasDinamica(ctx, f)
	campo := func() []fyne.CanvasObject {
		return todos(lz.opcionesCampo(ctx, f, "rows", 0, cab, rejilla, func() {}))
	}
	valor := func() []fyne.CanvasObject {
		return todos(lz.opcionesValor(ctx, f, 0, cab, rejilla, func() {}))
	}
	elegir := func(objs []fyne.CanvasObject, opcion string) { t.Helper(); elegirOpcion(t, objs, opcion, 0) }
	elegir(campo(), "pivot.valueOf") // sin catálogo los dos valores se llaman igual: el primero
	elegir(campo(), "pivot.order.desc")
	elegir(campo(), "sheet.cond.topN")
	if c := f.d.Rows[0]; c.By == nil || *c.By != 0 || c.Order != "desc" || !reflect.DeepEqual(c.Where, &analisis.FiltroPorValor{Op: "top", N: 10}) {
		t.Fatalf("el campo queda %+v (%+v)", c, c.Where)
	}
	elegirOpcion(t, campo(), "filtro.op.between", 1) // el primero es el del filtro por fecha
	if w := f.d.Rows[0].Where; w.Op != "between" || w.N != 10 || w.M == nil || *w.M != 10 {
		t.Errorf("el filtro «entre» queda %+v", w)
	}
	elegirOpcion(t, campo(), "pivot.where.none", 2) // antes van los de los filtros por rótulo y por fecha
	if f.d.Rows[0].Where != nil {
		t.Error("«Sin filtro» no lo quita")
	}
	elegir(valor(), "pivot.show.diff")
	if v := f.d.Values[0]; v.Show != "diff" || !reflect.DeepEqual(v.Base, &analisis.BaseDinamica{Field: 0}) {
		t.Fatalf("la diferencia queda %+v (%+v)", v, v.Base)
	}
	elegir(valor(), "Norte")
	if b := f.d.Values[0].Base; b.Item == nil || *b.Item != "Norte" {
		t.Errorf("el elemento base queda %+v", b)
	}
	elegir(valor(), "pivot.base.next")
	if b := f.d.Values[0].Base; b.Item != nil || b.To != "next" {
		t.Errorf("«(siguiente)» queda %+v", b)
	}
	elegir(valor(), "pivot.show.pctRow")
	if f.d.Values[0].Base != nil {
		t.Error("un porcentaje de la fila se queda con la base")
	}
	// Ningún rótulo sale sin clave: los mapas del cuadro cubren todo lo que calcula el motor.
	for _, s := range analisis.MostrarDinamica {
		if !strings.HasPrefix(mostrarDinamica[s], "pivot.show.") {
			t.Errorf("«mostrar como» %s sin rótulo", s)
		}
	}
	for _, op := range analisis.FiltrosPorValor {
		if filtrosDinamica[op] == "" {
			t.Errorf("el filtro %s sin rótulo", op)
		}
	}
}

// elegirOpcion pulsa esa opción en el selector `n` de los que la tienen.
func elegirOpcion(t *testing.T, objs []fyne.CanvasObject, opcion string, n int) {
	t.Helper()
	for _, o := range objs {
		s, ok := o.(*ui.Selector)
		if !ok || !slices.Contains(s.Opciones, opcion) {
			continue
		}
		if n == 0 {
			s.AlElegir(slices.Index(s.Opciones, opcion))
			return
		}
		n--
	}
	t.Fatalf("no hay selector con «%s»", opcion)
}
