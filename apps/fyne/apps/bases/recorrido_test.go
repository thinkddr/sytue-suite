// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"fmt"
	"os"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada capa que se abre (ver `ui/recorrido`): primero «Mis bases» y
// después una base abierta como propietario, que es quien lo ve todo.
//
// Con `SYTUE_CAPTURAS_PLAY=<dir>` no comprueba: retrata cada pantalla a tamaño de
// teléfono, que es de donde salen las capturas de la ficha de Google Play
// (apps/fyne/play/README.md).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		f := falsoDeEscaparate()
		_, base := abrir(t, f)
		recorrido.AMedida(base)
		recorrido.GuardarEscena(t, base, dir, "901-tabla")

		_, _, lista := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
		recorrido.AMedida(lista)
		recorrido.GuardarEscena(t, lista, dir, "902-lista")
		return
	}
	_, _, lista := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
	montaje.ComprobarRotacion(t, lista, "bases/lista", iconos.Bases, false)
	recorrido.Comprobar(t, lista, 100)

	_, base := abrir(t, nuevoFalso(12))
	montaje.ComprobarRotacion(t, base, "bases/base", iconos.Bases, true)
	recorrido.Comprobar(t, base, 400)
}

func falsoDeEscaparate() *falso {
	f := nuevoFalso(0)
	f.registros["t2"] = []m{
		{"id": "e1", "table_id": "t2", "rev": 1, "data": m{"raz": "Estudio Norte S.L."}, "links": m{}},
		{"id": "e2", "table_id": "t2", "rev": 1, "data": m{"raz": "Construcciones Almagro"}, "links": m{}},
		{"id": "e3", "table_id": "t2", "rev": 1, "data": m{"raz": "Ferretería Lobo"}, "links": m{}},
		{"id": "e4", "table_id": "t2", "rev": 1, "data": m{"raz": "Arquitectura Soler"}, "links": m{}},
	}
	filas := []struct {
		nom, alt, niv, emp string
		eda                float64
		act                bool
		eti                []string
	}{
		{"Elena Ruiz", "2026-03-14", "Oro", "e1", 34, true, []string{"vip"}},
		{"Carlos Mendoza", "2026-04-02", "Oro", "e2", 41, true, []string{"vip"}},
		{"Lucía Navarro", "2026-05-19", "Plata", "e3", 29, true, []string{"nuevo"}},
		{"Javier Ortiz", "2026-06-08", "Oro", "e4", 38, true, []string{"vip"}},
		{"Marta Serrano", "2026-07-22", "Plata", "e1", 32, true, []string{"nuevo"}},
		{"Diego Morales", "2026-08-11", "Oro", "e2", 45, true, []string{"vip"}},
		{"Sofía Castillo", "2026-09-01", "Plata", "e3", 27, true, []string{"nuevo"}},
		{"Pablo Herrera", "2026-09-12", "Oro", "e4", 36, true, []string{"vip"}},
		{"Alba Romero", "2026-09-18", "Plata", "e1", 31, true, []string{"nuevo"}},
		{"Nicolás Vidal", "2026-09-25", "Oro", "e2", 43, true, []string{"vip"}},
	}
	for i, r := range filas {
		f.registros["t1"] = append(f.registros["t1"], m{
			"id": fmt.Sprintf("r%03d", i+1), "table_id": "t1", "rev": 1,
			"data": m{
				"nom": r.nom, "eda": r.eda, "alt": r.alt, "act": r.act,
				"niv": r.niv, "eti": r.eti, "dob": r.eda * 2,
			},
			"links": m{"emp": []string{r.emp}},
		})
	}
	return f
}

// TestLaCabeceraDeLaBaseCabeEnUnTelefono: a 360 px (< 640 px) la cabecera va en una sola
// fila con el botón de volver (chevron izquierdo), título en dos líneas sin icono de
// tarjeta, «Compartir» solo icono y el menú «⋯», sin pisarse ni salirse de la ventana;
// desde 640 px vuelve el icono de tarjeta, el rótulo en una línea y «Compartir» con texto.
func TestLaCabeceraDeLaBaseCabeEnUnTelefono(t *testing.T) {
	p, w := abrir(t, nuevoFalso(3))
	w.Resize(fyne.NewSize(360, 640))
	p.tam = fyne.NewSize(360, 640)
	p.abierta.Datos.Name = "Clientes de la delegación de Castilla y León, 2026"
	p.Repintar()
	var nombre *ui.Parrafo
	var volver *ui.BotonIcono
	var iconoBase bool
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Parrafo:
			if x.Texto == p.abierta.Datos.Name {
				nombre = x
			}
		case *ui.BotonIcono:
			if x.Rotulo == p.t("base.back") {
				volver = x
			}
		case *fyne.Container:
			if _, ok := x.Layout.(*iconoBaseLayout); ok {
				iconoBase = true
			}
		}
	})
	if nombre == nil || nombre.Lineas != 2 {
		t.Fatalf("a 360 px el nombre debe ir en Parrafo de 2 líneas: %v", nombre)
	}
	if volver == nil || volver.Icono != iconos.ChevronIzquierda {
		t.Fatalf("falta el botón de volver con chevron izquierdo: %v", volver)
	}
	if iconoBase {
		t.Error("por debajo de 640 px el icono de tarjeta de la cabecera debe ocultarse")
	}
	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject
	compartir := boton(w, p.t("share.open"))
	if compartir == nil || !compartir.SoloIcono {
		t.Fatalf("a 360 px «%s» debe ir solo como icono: %v", p.t("share.open"), compartir)
	}
	if n, c := donde(nombre), donde(compartir); c.Y < n.Y+nombre.Size().Height && c.X < n.X+nombre.Size().Width {
		t.Errorf("«%s» (en %v) pisa el nombre (en %v, %v de ancho)", p.t("share.open"), c, n, nombre.Size().Width)
	}
	mas := menuMasDe(w, p.abierta.Datos.Name)
	if mas == nil {
		t.Fatal("no se ve el menú «⋯» de la base")
	}
	for _, o := range []fyne.CanvasObject{volver, compartir, mas} {
		x := donde(o).X
		if x < 0 || x+o.Size().Width > 360 {
			t.Errorf("%T va de %.0f a %.0f en una ventana de 360", o, x, x+o.Size().Width)
		}
	}

	// Desde 640 px: icono de tarjeta visible, rótulo en una línea y «Compartir» con texto.
	w.Resize(fyne.NewSize(800, 640))
	p.tam = fyne.NewSize(800, 640)
	p.Repintar()
	var rotulo *ui.Rotulo
	iconoBase = false
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Rotulo:
			if x.Texto == p.abierta.Datos.Name {
				rotulo = x
			}
		case *fyne.Container:
			if _, ok := x.Layout.(*iconoBaseLayout); ok {
				iconoBase = true
			}
		}
	})
	if rotulo == nil || !iconoBase {
		t.Fatalf("a 800 px deben verse el rótulo (%v) y el icono de tarjeta (%v)", rotulo != nil, iconoBase)
	}
	if comp := boton(w, p.t("share.open")); comp == nil || comp.SoloIcono {
		t.Fatalf("a 800 px «%s» debe llevar su texto", p.t("share.open"))
	}
}

// TestParidadMovilBases comprueba el armazón sin título redundante, el margen 16px
// (< 768px), el formulario de crear base apilado (< 640px), barraLectura apilada
// (< 640px) y las acciones con filete superior y flujo en FichaRegistro.
func TestParidadMovilBases(t *testing.T) {
	p, _, w := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "]"})
	var arm *ui.Armazon
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if a, ok := o.(*ui.Armazon); ok {
			arm = a
		}
	})
	if arm == nil || arm.Titulo != "" {
		t.Fatalf("en la lista arm.Titulo debe ir vacío para no duplicar la marca: %q", func() string {
			if arm != nil {
				return arm.Titulo
			}
			return "<nil>"
		}())
	}
	p.tam = fyne.NewSize(390, 800)
	if got := p.margenPagina(); got != tema.Espacio(4) {
		t.Errorf("margenPagina a 390 px = %v, quiero %v", got, tema.Espacio(4))
	}
	p.tam = fyne.NewSize(800, 800)
	if got := p.margenPagina(); got != tema.Espacio(6) {
		t.Errorf("margenPagina a 800 px = %v, quiero %v", got, tema.Espacio(6))
	}

	p2, w2 := abrir(t, nuevoFalso(2))
	p2.tam = fyne.NewSize(390, 800)
	p2.Repintar()
	bl, ok := p2.barraLectura().(*fyne.Container)
	if !ok {
		t.Fatal("barraLectura debe devolver un contenedor")
	}
	if _, esCol := bl.Layout.(ui.Columna); !esCol {
		t.Errorf("a 390 px barraLectura debe apilarse en ui.Columna, layout=%T", bl.Layout)
	}
	pulsar(t, w2, "Abrir la fila 1")
	var conFlujo, conBorde bool
	enCapas(w2, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *fyne.Container:
			if _, ok := x.Layout.(ui.Flujo); ok {
				conFlujo = true
			}
		case *ui.Liso:
			if x.Token == "border" {
				conBorde = true
			}
		}
	})
	if !conFlujo || !conBorde {
		t.Errorf("FichaRegistro debe separar sus acciones con filete (%v) y envolverlas con ui.Flujo (%v)", conBorde, conFlujo)
	}
}
