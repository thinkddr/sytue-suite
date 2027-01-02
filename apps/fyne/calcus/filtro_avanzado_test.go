// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

const datosFiltro = `"name":"Datos","cells":{"A1":"<b>Tienda</b>","B1":"Ventas","C1":"Doble","A2":"Norte","B2":"100","C2":"=B2*2",
"A3":"Sur","B3":"250","C3":"=B3*2","A4":"Este","B4":"300","C4":"=B4*2","A5":"Sur","B5":"250","C5":"=B5*2","E1":"Ventas","E2":">200"},
"formats":{"B3":{"id":"currency"}}`

func libroFiltro(mas string) string {
	return `{"active":0,"sheets":[{` + datosFiltro + mas + `},
{"name":"Otra","cells":{"B2":"Doble","C2":"tienda","B6":"viejo","C6":"viejo","B8":"lejos"}}]}`
}

func mandaFiltro(c *Lienzo, o analisis.OrdenFiltroAvanzado) {
	b, _ := json.Marshal(o)
	c.Mandar(CmdFiltroAvanzado, string(b))
}

// TestElFiltroAvanzadoOculta las filas que no cumplen, y sin criterios vuelven todas: como
// test/sheets-filtro-avanzado.test.tsx, igual que las de debajo.
func TestElFiltroAvanzadoOculta(t *testing.T) {
	c, aviso := lienzoCon(t, libroFiltro(`,"hiddenRows":[{"start":2,"end":2}]`))
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:C5", Criteria: "E1:E2", Unique: true})
	h := c.Libro.h()
	if !slices.Equal(h.ocultFilas, []analisis.Tramo{{Start: 1, End: 1}, {Start: 4, End: 4}}) {
		t.Errorf("ocultas %+v", h.ocultFilas)
	}
	if !strings.Contains(*aviso, "2 de 4") {
		t.Errorf("avisa %q", *aviso)
	}
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:C5"})
	if h.ocultFilas != nil {
		t.Errorf("siguen ocultas %+v", h.ocultFilas)
	}
	c.Libro.Deshacer()
	if len(c.Libro.h().ocultFilas) != 2 {
		t.Error("no se deshace")
	}
}

func TestElFiltroAvanzadoCopiaAOtraHoja(t *testing.T) {
	c, _ := lienzoCon(t, libroFiltro(""))
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A:C", Criteria: "E1:E2", CopyTo: "Otra!B2"})
	sale := map[string]string{}
	for k, x := range c.Libro.f.hojas[1].celdas {
		sale[Ref(k.C, k.F)] = x
	}
	debe := map[string]string{
		"B2": "Doble", "C2": "tienda", "B3": "500", "C3": "Sur", "B4": "600", "C4": "Este", "B5": "500", "C5": "Sur", "B8": "lejos",
	}
	if !maps.Equal(sale, debe) || c.Libro.h().ocultFilas != nil || c.Libro.Activa() != 0 {
		t.Errorf("queda %v", sale)
	}
}

func TestElFiltroAvanzadoCopiaConSuFormato(t *testing.T) {
	c, aviso := lienzoCon(t, libroFiltro(""))
	l := c.Libro
	antes := l.version
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:B5", Criteria: "E1:E2", CopyTo: "A4", Unique: true})
	if l.version != antes || !strings.HasPrefix(*aviso, "Filtro avanzado: ") {
		t.Errorf("escribe encima de los datos; avisa %q", *aviso)
	}
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:B5", Criteria: "E1:E2", CopyTo: "A8", Unique: true})
	if a, b, e, nada := l.HTML(0, 7), l.HTML(1, 8), l.HTML(0, 9), l.HTML(0, 10); a != "<b>Tienda</b>" || b != "250" || e != "Este" || nada != "" {
		t.Errorf("quedan %q %q %q %q", a, b, e, nada)
	}
	if f := l.formatoDe(Celda{C: 1, F: 8}); f == nil || f.ID != "currency" {
		t.Errorf("formato %v", f)
	}
	if c1, f1, c2, f2 := c.Rejilla.Rango(); c1 != 0 || f1 != 7 || c2 != 1 || f2 != 9 {
		t.Errorf("elige %d,%d a %d,%d", c1, f1, c2, f2)
	}
}

func TestElFiltroAvanzadoNoTocaLoProtegido(t *testing.T) {
	c, _ := lienzoCon(t, libroFiltro(`,"protect":{}`))
	antes := c.Libro.version
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:C5", Criteria: "E1:E2"})
	if c.Libro.version != antes {
		t.Error("filtra una hoja protegida")
	}
	c, aviso := lienzoCon(t, strings.Replace(libroFiltro(""), `"name":"Otra"`, `"name":"Otra","protect":{}`, 1))
	antes = c.Libro.version
	mandaFiltro(c, analisis.OrdenFiltroAvanzado{Range: "A1:C5", CopyTo: "Otra!A1"})
	if c.Libro.version != antes || !strings.Contains(*aviso, "protegida") {
		t.Errorf("escribe en una hoja protegida; avisa %q", *aviso)
	}
}

// TestElCuadroDelFiltroAvanzado propone los datos y no deja seguir con un rango mal escrito.
func TestElCuadroDelFiltroAvanzado(t *testing.T) {
	c, _ := lienzoCon(t, libroFiltro(""))
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 1000))
	c.Rejilla.Seleccionar(1, 2, false)
	f := c.cuadroFiltroAvanzado()
	if f.datos.Texto() != "A1:C5" || f.q.aceptar.Inerte {
		t.Fatalf("propone %q; inerte: %v", f.datos.Texto(), f.q.aceptar.Inerte)
	}
	f.criterios.PonerTexto("E1:E")
	f.rehacer()
	if !f.q.aceptar.Inerte || !f.criterios.Invalida {
		t.Error("acepta un rango mal escrito")
	}
	f.criterios.PonerTexto("E1:E2")
	f.rehacer()
	f.q.aceptar.AlPulsar()
	if h := c.Libro.h(); len(h.ocultFilas) != 1 || h.ocultFilas[0] != (analisis.Tramo{Start: 1, End: 1}) {
		t.Errorf("ocultas %+v", h.ocultFilas)
	}
}

// ---- crear nombres desde la selección ----

func TestCrearNombresDesdeLaSeleccion(t *testing.T) {
	c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"Datos","cells":{"A2":"Norte","A3":"Sur","B1":"Enero","C1":"Mes 2","B2":"1","C2":"2","B3":"3"}}]}`)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 1000))
	c.Rejilla.Seleccionar(1, 1, false)
	q := c.cuadroNombres()
	if q.aceptar.Inerte {
		t.Fatal("no propone ningún borde")
	}
	q.aceptar.AlPulsar()
	debe := []Nombre{
		{Name: "Enero", Ref: "Datos!$B$2:$B$3"},
		{Name: "Mes_2", Ref: "Datos!$C$2:$C$3"},
		{Name: "Norte", Ref: "Datos!$B$2:$C$2"},
		{Name: "Sur", Ref: "Datos!$B$3:$C$3"},
	}
	if !slices.Equal(c.Libro.f.nombres, debe) {
		t.Errorf("nombres %+v", c.Libro.f.nombres)
	}
	if v := c.Libro.motor.EvaluarMatriz("Datos", "=SUM(Enero)", 5, 5); v[0][0] != 4.0 {
		t.Errorf("SUM(Enero) = %v", v)
	}
	c.Libro.Deshacer()
	if len(c.Libro.f.nombres) != 0 {
		t.Error("no se deshacen de una vez")
	}
	*aviso = ""
	c.Mandar(CmdNombresDeSeleccion, `{}`)
	if !strings.HasPrefix(*aviso, "Crear nombres desde la selección: ") {
		t.Errorf("sin bordes avisa %q", *aviso)
	}
}

func TestLosNombresQueYaExistenNoCambian(t *testing.T) {
	c, _ := lienzoCon(t, `{"active":0,"names":[{"name":"Norte","ref":"'Mi hoja'!$B$1:$B$2"},{"name":"Sur","ref":"0.21"}],
"sheets":[{"name":"Mi hoja","cells":{"A1":"x","B1":"y"},"tables":[{"name":"Tabla1","range":"A1:B2"}]}]}`)
	rotulos := []string{"Norte", "SUR", "tabla1", "Este"}
	propuestos := make([]analisis.NombrePropuesto, 0, len(rotulos))
	for i, n := range rotulos {
		x := analisis.NombrePropuesto{Nombre: n}
		x.Rect.C1, x.Rect.C2, x.Rect.R1, x.Rect.R2 = 1, 1, i, i+1
		propuestos = append(propuestos, x)
	}
	hechos, ocupados := c.Libro.CrearNombres(propuestos)
	if hechos != 1 || !slices.Equal(ocupados, []string{"SUR", "tabla1"}) || len(c.Libro.f.nombres) != 3 || c.Libro.f.nombres[2].Ref != "'Mi hoja'!$B$4:$B$5" {
		t.Errorf("%d hechos, %v ocupados, quedan %+v", hechos, ocupados, c.Libro.f.nombres)
	}
}

// ---- la ventana de inspección, el esquema automático e ir a especial ----

func TestLaVentanaDeInspeccion(t *testing.T) {
	c, _ := lienzoCon(t, `{"active":0,"names":[{"name":"Total","ref":"'Mes 1'!$B$3"}],"sheets":[{"name":"Resumen","cells":{"A1":"7"}},
{"name":"Mes 1","cells":{"B1":"1.5","B2":"2","B3":"=B1+B2"},"formats":{"B3":{"id":"currency"}},"watches":["b3","$B$3","A1:B2"]}]}`)
	l := c.Libro
	c.Mandar(CmdInspeccion, "")
	if c.inspeccion == nil || len(c.inspeccion.celdas) != 1 {
		t.Fatalf("la ventana: %+v", c.inspeccion)
	}
	x := c.inspeccion.celdas[0]
	x.valor = strings.ReplaceAll(x.valor, "\u00a0", " ")
	if x != (celdaVigilada{hoja: 1, nombreHoja: "Mes 1", ref: "B3", nombre: "Total", valor: "3,50 €", formula: "=B1+B2"}) {
		t.Errorf("enseña %+v", x)
	}
	c.Rejilla.Seleccionar(0, 0, false)
	c.vigilarSeleccion()
	if !slices.Equal(l.h().vigiladas, []string{"A1"}) || len(c.inspeccion.celdas) != 2 {
		t.Errorf("vigila %v y enseña %+v", l.h().vigiladas, c.inspeccion.celdas)
	}
	if g := c.Serializar(); !strings.Contains(g, `"watches":["A1"]`) || !strings.Contains(g, `"watches":["B3"]`) {
		t.Errorf("se guarda %s", g)
	}
	l.Teclear(0, 0, "8")
	c.sincronizar()
	if c.inspeccion.celdas[0].valor != "8" {
		t.Errorf("no sigue al valor: %+v", c.inspeccion.celdas[0])
	}
	l.DejarDeVigilar(0, "A1")
	if l.h().vigiladas != nil {
		t.Errorf("sigue vigilando %v", l.h().vigiladas)
	}
	c.Mandar(CmdInspeccion, "")
	if c.inspeccion != nil || len(c.pieEspecial.Objects) != 0 {
		t.Error("no se cierra")
	}
}

func TestLasVigiladasSiguenASuCeldaYCabenDoscientas(t *testing.T) {
	c, _ := lienzoCon(t, `{"active":0,"sheets":[{"name":"A","cells":{"A1":"1"},"watches":["B2"]},{"name":"B","cells":{}}]}`)
	l := c.Libro
	c.Rejilla.Seleccionar(0, 0, false)
	c.Mandar(CmdInsFila, "")
	if !slices.Equal(l.h().vigiladas, []string{"B3"}) {
		t.Errorf("al insertar: %v", l.h().vigiladas)
	}
	c.Rejilla.Seleccionar(0, 2, false)
	c.Mandar(CmdBorrarFilas, "")
	if l.h().vigiladas != nil {
		t.Errorf("al borrar su fila: %v", l.h().vigiladas)
	}
	l.Deshacer()
	tira := c.Rejilla.rect()
	tira.C1, tira.C2, tira.R1, tira.R2 = 3, 3, 0, maxVigiladas-1
	if l.Vigilar(tira) {
		t.Error("caben más de doscientas en el libro")
	}
	tira.R2--
	if !l.Vigilar(tira) {
		t.Error("no caben doscientas")
	}
}

func TestLaInspeccionNoRevelaUnaFormulaOculta(t *testing.T) {
	c, _ := lienzoCon(t, `{"active":0,"sheets":[{"name":"Hoja","cells":{"A1":"=1+1"},"styles":{"A1":{"hidden":true}},"protect":{},"watches":["A1"]}]}`)
	if v := c.Libro.Vigiladas(); len(v) != 1 || v[0].formula != "" || v[0].valor != "2" {
		t.Errorf("enseña %+v", v)
	}
}

func TestElEsquemaAutomaticoEnLaHoja(t *testing.T) {
	c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"Hoja","cells":{"A1":"1","A2":"2","A3":"=SUM(A1:A2)","B3":"=SUM(Hoja!B1:B2)"},
"rowGroups":[{"start":5,"end":8,"level":1,"collapsed":true}]},{"name":"Vacía","cells":{"A1":"1"}},{"name":"Encima","cells":{"A1":"=SUM(A2:A3)","A2":"1","A3":"2"}}]}`)
	c.Mandar(CmdEsquema, `{"op":"auto"}`)
	if g := c.Libro.h().grupFilas; !slices.Equal(g, []analisis.Grupo{{Start: 0, End: 1, Level: 1}}) {
		t.Errorf("grupos %+v", g)
	}
	c.Libro.Activar(2)
	c.Mandar(CmdEsquema, `{"op":"auto"}`)
	g := c.Libro.GruposFilas()
	if !slices.Equal(g, []analisis.Grupo{{Start: 1, End: 2, Level: 1}}) || !c.Libro.LadoResumen().Arriba() {
		t.Fatalf("con el total encima: %+v, %+v", g, c.Libro.LadoResumen())
	}
	if conmutadorEn(g, 0, 1, MaxFilas, true) == nil || conmutadorEn(g, 3, 1, MaxFilas, true) != nil {
		t.Error("el botón va en la fila del total")
	}
	c.Mandar(CmdEsquema, `{"axis":"row","op":"clear"}`)
	if c.Libro.LadoResumen() != nil {
		t.Error("sin grupos no hay lado")
	}
	c.Libro.Activar(1)
	antes := c.Libro.version
	c.Mandar(CmdEsquema, `{"op":"auto"}`)
	if c.Libro.version != antes || !strings.HasPrefix(*aviso, "Esquema automático: ") {
		t.Errorf("sin fórmulas avisa %q", *aviso)
	}
}

func TestIrALaUltimaCelda(t *testing.T) {
	c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"Hoja","cells":{"A1":"5","A9":"x","C2":"=A1"}},
{"name":"Otra","cells":{"B2":"1"},"protect":{"selectCells":false}}]}`)
	c.Mandar(CmdIrAEspecial, "formula")
	if c.especial == nil {
		t.Fatal("no recorre las fórmulas")
	}
	c.Rejilla.Seleccionar(0, 1, true)
	c.Mandar(CmdIrAEspecial, "last")
	if rc := c.Rejilla.rect(); c.especial != nil || rc != (formula.Rect{C1: 2, R1: 8, C2: 2, R2: 8}) {
		t.Errorf("va a %v, con la barra %v", rc, c.especial)
	}
	c.Libro.Activar(1)
	c.Mandar(CmdIrAEspecial, "last")
	if *aviso == "" {
		t.Error("una celda que la protección no deja elegir se avisa")
	}
}

func TestIrALosDatosQueNoCumplen(t *testing.T) {
	c, _ := lienzoCon(t, `{"active":0,"sheets":[{"name":"Hoja","cells":{"A1":"5","A2":"50","A3":"=60","B2":"50","B3":"4"},"validations":[
{"range":"A1:A3","type":"number","op":"le","a":"10","strict":true},{"range":"B1:B3","type":"number","op":"le","a":"10"}],
"condFormats":[{"range":"B1:B2","kind":"formula","formula":"=B1>3","fill":"#FFEB9C"}]}]}`)
	for _, x := range []struct {
		clase string
		n     int
	}{{"invalid", 2}, {"validation", 6}, {"cond", 2}} {
		c.Mandar(CmdIrAEspecial, x.clase)
		if c.especial == nil || c.especial.n != x.n {
			t.Errorf("%s: %+v; debe dar %d", x.clase, c.especial, x.n)
		}
	}
}
