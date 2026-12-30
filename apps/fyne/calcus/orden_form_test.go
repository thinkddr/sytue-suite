// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// todas son las piezas de ese tipo que hay dentro, en su orden.
func todas[W fyne.CanvasObject](objs []fyne.CanvasObject) []W {
	var out []W
	for _, o := range objs {
		if w, ok := o.(W); ok {
			out = append(out, w)
		}
		if c, ok := o.(*fyne.Container); ok {
			out = append(out, todas[W](c.Objects)...)
		}
	}
	return out
}

const tareas = `"cells":{"A1":"Tarea","B1":"Urgencia","C1":"Horas","A2":"uno","B2":"Baja","C2":"3","A3":"dos","B3":"Alta","C3":"9","A4":"tres","B4":"Media","C4":"5"}`

// columnaA es lo que hay en la columna A de la fila 2 abajo.
func columnaA(l *Libro) []string {
	return []string{l.Crudo(0, 1), l.Crudo(0, 2), l.Crudo(0, 3)}
}

// TestCuadroDeOrden: por una lista escrita, por un color de los que hay —también el del
// formato condicional— y de izquierda a derecha.
func TestCuadroDeOrden(t *testing.T) {
	lz := conHoja(t, tareas+`,"styles":{"A3":{"fill":"#FEF08A"}},"condFormats":[{"range":"C2:C4","op":"gt","value":"4","fill":"#bbf7d0"},{"range":"C2:C4","op":"gt","value":"","kind":"iconSet","icons":"traffic"}]`)
	test.NewTempWindow(t, lz).Resize(fyne.NewSize(900, 1000))
	marcar(t, lz, "A1:C4")
	rc := lz.Rejilla.rect()
	f := lz.cuadroOrden(rc)
	if !f.o.Cabecera {
		t.Error("la primera fila son encabezados y no lo ve")
	}
	pon := func(rotulo, opcion string) {
		t.Helper()
		for _, s := range todas[*ui.Selector](f.filas()) {
			if s.Rotulo == rotulo {
				if i := slices.Index(s.Opciones, opcion); i >= 0 {
					s.AlElegir(i)
					return
				}
				t.Fatalf("%s no tiene «%s»: %v", rotulo, opcion, s.Opciones)
			}
		}
		t.Fatalf("no hay «%s»", rotulo)
	}
	pon("Ordenar por: Columna", "Urgencia (Columna B)")
	pon("Ordenar por: Según", "Lista propia")
	areas := todas[*ui.AreaTexto](f.filas())
	if len(areas) != 1 || areas[0].Texto() != "Baja\nAlta\nMedia" {
		t.Fatalf("la lista empieza con lo que hay en la columna: %v", areas)
	}
	areas[0].PonerTexto("Alta\nMedia\nBaja")
	f.q.aceptar.AlPulsar()
	if g := columnaA(lz.Libro); !slices.Equal(g, []string{"dos", "tres", "uno"}) {
		t.Errorf("por la lista queda %v", g)
	}

	// El color de la regla se elige como el puesto a mano, y va al final.
	f = lz.cuadroOrden(rc)
	pon("Ordenar por: Columna", "Horas (Columna C)")
	pon("Ordenar por: Según", "Color de relleno")
	pon("Ordenar por: Orden", "Al final")
	if k := f.o.Claves[0]; !reflect.DeepEqual(k, claveOrden{Col: 2, Desc: true, Por: porRelleno, Color: "#bbf7d0"}) {
		t.Errorf("la clave por color es %+v", k)
	}
	f.q.aceptar.AlPulsar()
	if g := columnaA(lz.Libro); !slices.Equal(g, []string{"uno", "dos", "tres"}) {
		t.Errorf("por el color de la regla queda %v", g)
	}

	// Por el icono de una regla: se ofrecen los que hay, con su nombre.
	f = lz.cuadroOrden(rc)
	pon("Ordenar por: Columna", "Horas (Columna C)")
	pon("Ordenar por: Según", "Icono de la celda")
	nombres := mapear(todas[*muestraRegla](f.filas()), (*muestraRegla).AccessibilityLabel)
	if !slices.Equal(nombres, []string{"Ordenar por: Círculo rojo", "Ordenar por: Círculo verde", "Ordenar por: Círculo ámbar"}) {
		t.Fatalf("los iconos que se ofrecen: %q", nombres)
	}
	todas[*muestraRegla](f.filas())[2].Tapped(nil)
	if k := f.o.Claves[0]; !reflect.DeepEqual(k, claveOrden{Col: 2, Por: porIcono, Icono: "traffic:1"}) {
		t.Errorf("la clave por icono es %+v", k)
	}
	f.q.aceptar.AlPulsar()
	if g := columnaA(lz.Libro); !slices.Equal(g, []string{"tres", "uno", "dos"}) {
		t.Errorf("por el icono queda %v", g)
	}

	// De izquierda a derecha, por la fila de encabezados.
	f = lz.cuadroOrden(rc)
	todas[*ui.Eleccion](f.filas())[0].AlCambiar(true)
	if f.o.Cabecera || f.rotulo(1) != "Fila 2" {
		t.Errorf("sin encabezados, el rótulo de la fila es «%s»", f.rotulo(1))
	}
	todas[*ui.Eleccion](f.filas())[1].AlCambiar(true)
	if f.rotulo(1) != "tres (Fila 2)" {
		t.Errorf("con encabezados, el rótulo de la fila es «%s»", f.rotulo(1))
	}
	f.o.Cabecera = false
	f.o.Claves = []claveOrden{{Col: 0}}
	f.q.aceptar.AlPulsar()
	if g := []string{lz.Libro.Crudo(0, 0), lz.Libro.Crudo(1, 0), lz.Libro.Crudo(2, 0), lz.Libro.Crudo(0, 1)}; !slices.Equal(g, []string{"Horas", "Tarea", "Urgencia", "5"}) {
		t.Errorf("de izquierda a derecha queda %v", g)
	}
	if lz.Libro.Estilo(1, 3).Relleno != "#FEF08A" {
		t.Error("el color de la celda no va con su columna")
	}
	lz.Libro.Deshacer()
	if lz.Libro.Crudo(0, 0) != "Tarea" {
		t.Error("no se deshace de una vez")
	}
}

// TestOrdenarDeIzquierdaADerecha: las fórmulas van con su columna, lo oculto se queda en su
// sitio y con la hoja protegida hace falta el permiso de ordenar.
func TestOrdenarDeIzquierdaADerecha(t *testing.T) {
	const orden = `{"across":true,"keys":[{"col":0,"desc":true}]}`
	lz := conHoja(t, `"cells":{"A1":"1","B1":"2","C1":"3","A2":"=A1*2","B2":"=B1*2","C2":"=C1*2"},"hiddenCols":[{"start":1,"end":1}]`)
	marcar(t, lz, "A1:C2")
	lz.Mandar(CmdOrdenVarias, orden)
	if g := escritas(lz.Libro); !reflect.DeepEqual(g, map[string]string{"A1": "3", "B1": "2", "C1": "1", "A2": "=A1*2", "B2": "=B1*2", "C2": "=C1*2"}) {
		t.Errorf("queda %v", g)
	}

	for permisos, a1 := range map[string]string{`"sort":true`: "2", `"sort":false`: "1"} {
		lz = conHoja(t, `"cells":{"A1":"1","B1":"2","A2":"x"},"protect":{`+permisos+`}`)
		marcar(t, lz, "A1:B2")
		lz.Mandar(CmdOrdenVarias, orden)
		if g := lz.Libro.Crudo(0, 0); g != a1 {
			t.Errorf("protegida con %s: %q en A1", permisos, g)
		}
	}
}

// TestFiltrarPorElColorQueSeVe: el del formato condicional cuenta; el de una escala, no.
func TestFiltrarPorElColorQueSeVe(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"n","A2":"1","A3":"7","A4":"9"},"styles":{"A2":{"fill":"#FF0000"},"A3":{"fill":"#ff0000"}},`+
		`"condFormats":[{"range":"A2:A4","op":"gt","value":"5","fill":"#00FF00","textColor":"#0000ff"},{"range":"A2:A4","op":"gt","value":"","kind":"colorScale","scale":["#111111","#222222"]}],`+
		`"autofilter":{"row":0,"c1":0,"c2":0,"cond":{"0":{"op":"fill","color":"#00ff00"}}}`)
	l := lz.Libro
	if g := l.ColoresFiltro(0, porRelleno); !slices.Equal(g, []string{"#ff0000", "#00ff00"}) {
		t.Errorf("los rellenos que se ofrecen: %v", g)
	}
	if g := l.ColoresFiltro(0, porLetra); !slices.Equal(g, []string{"#0000ff"}) {
		t.Errorf("los colores de texto que se ofrecen: %v", g)
	}
	if g := l.FilasOcultas(); !slices.Equal(g[:4], []bool{false, true, false, false}) {
		t.Errorf("ocultas %v", g)
	}
	l.Teclear(0, 1, "8")
	if g := l.FilasOcultas(); slices.Contains(g, true) {
		t.Errorf("al cambiar el valor, su color cambia: ocultas %v", g)
	}
}

// TestFiltrarPorElIconoQueSeVe: el formulario ofrece los iconos de la columna, y la hoja que se
// filtra así pide la forma nueva.
func TestFiltrarPorElIconoQueSeVe(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"n","A2":"1","A3":"7","A4":"9"},"condFormats":[{"range":"A2:A4","op":"gt","value":"","kind":"iconSet","icons":"arrows"}],"autofilter":{"row":0,"c1":0,"c2":0}`)
	l := lz.Libro
	f := nuevoFormFiltro(0, nil)
	f.op = "icon"
	form := func() []fyne.CanvasObject {
		return []fyne.CanvasObject{lz.formularioFiltro(f, func() {}, func() {})}
	}
	ms := todas[*muestraRegla](form())
	if len(ms) != 2 || ms[0].AccessibilityLabel() != "Flecha hacia abajo" || ms[1].AccessibilityLabel() != "Flecha hacia arriba" {
		t.Fatalf("se ofrecen %d iconos", len(ms))
	}
	if _, ok := f.cond(); ok {
		t.Error("sin elegir ninguno no se puede aplicar")
	}
	ms[1].Tapped(nil)
	cond, ok := f.cond()
	if !ok || cond != (CondFiltro{Op: "icon", Icon: "arrows:2"}) {
		t.Fatalf("la condición es %+v", cond)
	}
	if ms = todas[*muestraRegla](form()); ms[0].elegida || !ms[1].elegida {
		t.Error("el elegido no se ve")
	}
	lz.ponerCondFiltro(0, &cond)
	if g := l.FilasOcultas(); !slices.Equal(g[:4], []bool{false, true, false, false}) {
		t.Errorf("ocultas %v", g)
	}
	if l.f.hojas[0].forma() != model.FormaHoja {
		t.Error("una app de antes la abriría y perdería el filtro")
	}
	if g := nuevoFormFiltro(0, l.CondicionFiltro(0)); g.op != "icon" || g.color != "arrows:2" {
		t.Errorf("al volver a abrirlo sale %+v", g)
	}
}
