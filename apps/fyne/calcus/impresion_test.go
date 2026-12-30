// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

const hojaImpresa = `{"active":0,"sheets":[{"name":"Uno","print":{"area":"A1:C9","rows":"2:3","landscape":true},"cells":{"A1":"1","C9":"2"}}]}`

// TestLaImpresionSeConservaYSigueASusCeldas: un libro con `print` se edita, se guarda igual, y
// el área y los títulos van con sus filas, columnas y celdas.
func TestLaImpresionSeConservaYSigueASusCeldas(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(hojaImpresa) {
		t.Fatal("un libro con `print` se abre en solo lectura")
	}
	if out := c.Serializar(); !strings.Contains(out, `"print":{"area":"A1:C9","rows":"2:3","landscape":true}`) {
		t.Fatalf("al guardar: %s", out)
	}
	c.Rejilla.Seleccionar(0, 1, false)
	c.Mandar("insrow", "")
	if p := c.Libro.Impresion(); p.Area != "A1:C10" || p.Rows != "3:4" {
		t.Errorf("tras insertar una fila: %+v", p)
	}
	c.Libro.Deshacer()
	if !c.Libro.MoverRango(0, formula.Rect{C1: 0, R1: 0, C2: 2, R2: 8}, Celda{C: 1, F: 0}) || c.Libro.Impresion().Area != "B1:D9" {
		t.Errorf("tras mover el rango: %+v", c.Libro.Impresion())
	}
	c.Mandar(CmdImpresion, `{}`)
	if out := c.Serializar(); strings.Contains(out, "print") {
		t.Errorf("la de serie no se guarda: %s", out)
	}
	c.Libro.Deshacer()
	if c.Libro.Impresion().Area != "B1:D9" {
		t.Error("configurar la impresión no se deshace")
	}
}

// TestCuadroDeImpresion: lo escrito se comprueba, y lo que se aplica es lo que se ve.
func TestCuadroDeImpresion(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(hojaImpresa) {
		t.Fatal("no se carga")
	}
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 1000))

	f := c.cuadroImpresion(c.Libro.Impresion(), "B2:B4")
	poner := func(id, texto string) { f.campos[id].PonerTexto(texto) }
	poner("area", "esto no")
	poner("cols", "1:2")
	if _, mal := f.leer(); mal["area"] == "" || mal["cols"] == "" || !f.q.aceptar.Inerte {
		t.Errorf("lo que no se entiende: %v", mal)
	}
	f.elegir.AlPulsar()
	poner("cols", "b")
	elegir := func(s *ui.Selector, i int) { s.Elegida = i; s.AlElegir(i) }
	elegir(f.papel, 1)
	elegir(f.giro, 0)
	elegir(f.margen, 1)
	elegir(f.margen, 3)
	poner(ladoImpresion(0), "12,5")
	elegir(f.tamano, impresionPaginas)
	if !f.q.aceptar.Inerte {
		t.Error("sin decir cuántas páginas no se puede aplicar")
	}
	poner("tall", "3")
	p, mal := f.leer()
	quiero := analisis.Impresion{Area: "B2:B4", Rows: "2:3", Cols: "B:B", Paper: "A3", FitH: 3, Margins: []float64{12.5, 6.4, 19, 6.4}}
	if len(mal) > 0 || !reflect.DeepEqual(p, quiero) || f.q.aceptar.Inerte {
		t.Errorf("leído %+v (%v), quiero %+v", p, mal, quiero)
	}
	f.q.aceptar.AlPulsar()
	if got := c.Libro.Impresion(); !reflect.DeepEqual(got, quiero) {
		t.Errorf("aplicado %+v", got)
	}
}

// TestSeleccionParaImprimir: columnas y filas enteras se piden como tales.
func TestSeleccionParaImprimir(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.Seleccionar(1, 1, false)
	if got := r.seleccionParaImprimir(); got != "B2" {
		t.Errorf("una celda: %q", got)
	}
	r.pulsar(zonaCabCol, Celda{C: 2})
	if got := r.seleccionParaImprimir(); got != "C:C" {
		t.Errorf("una columna: %q", got)
	}
	r.pulsar(zonaCabFila, Celda{F: 4})
	if got := r.seleccionParaImprimir(); got != "5:5" {
		t.Errorf("una fila: %q", got)
	}
	r.SeleccionarTodo()
	if got := r.seleccionParaImprimir(); got != "" {
		t.Errorf("toda la hoja: %q", got)
	}
}

// TestImprimirLaSeleccion: lo elegido se compone aquí, con lo escrito hasta ahora aunque no esté
// guardado, y va al diálogo de imprimir; también en solo lectura.
func TestImprimirLaSeleccion(t *testing.T) {
	var nombre string
	var datos []byte
	antes := editor.ImprimirDatos
	defer func() { editor.ImprimirDatos = antes }()
	editor.ImprimirDatos = func(n string, d []byte) error { nombre, datos = n, d; return nil }
	for _, rol := range []string{"editor", "viewer"} {
		nombre, datos = "", nil
		a := appDePrueba(t, &servicioHojas{rol: rol, lamport: 1, hoja: `{"active":0,"sheets":[{"name":"Uno","print":{"area":"A1"},"cells":{"A1":"primera","B2":"segunda","C3":"tercera"}}]}`})
		a.AbrirID("h1", "")
		lz := a.abierto.lz
		if rol == "editor" {
			lz.Libro.Escribir(2, 2, "cambiada")
		}
		if !lz.IrA("B2:C3") {
			t.Fatal("no se puede ir a B2:C3")
		}
		lz.Mandar(CmdImprimirRango, "")
		d, err := model.LeerPDF(datos)
		if err != nil || nombre != "Cuentas.pdf" {
			t.Fatalf("%s: %q, %v", rol, nombre, err)
		}
		texto := strings.Join(must(pdf.TextoPorPaginaPDF(d)), "")
		if strings.Contains(texto, "primera") || !strings.Contains(texto, "segunda") || strings.Contains(texto, "cambiada") != (rol == "editor") {
			t.Errorf("%s: se imprime %q", rol, texto)
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
