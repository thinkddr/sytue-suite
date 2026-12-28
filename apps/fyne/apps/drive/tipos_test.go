// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Filtrar por tipo» en la app nativa. La web lo tenía en
// «Mi unidad» de la bóveda desde el 2026-11-25 y aquí faltaba (`drive-filtro-tipo`).
// Esto vigila que un fichero cae en el MISMO filtro en las dos: los casos son los de
// `testdata/tipos.json`, que también lee `lib/tipos.test.ts` de la web.
func TestFiltroComoLaWeb(t *testing.T) {
	b, err := os.ReadFile("testdata/tipos.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Casos []struct {
			Name        string `json:"name"`
			IsDirectory bool   `json:"isDirectory"` //nolint:tagliatelle // el JSON es el de la web
			ContentType string `json:"contentType"` //nolint:tagliatelle // el JSON es el de la web
			Tipo        string `json:"tipo"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Casos) < 10 {
		t.Fatalf("solo %d casos", len(casos.Casos))
	}
	for _, c := range casos.Casos {
		el := Elemento{Nombre: c.Name, Carpeta: c.IsDirectory, Tipo: c.ContentType}
		if got := FiltroDe(el); string(got) != c.Tipo {
			t.Errorf("%q (%q): %q y la web dice %q", c.Name, c.ContentType, got, c.Tipo)
		}
	}
}

// exploradorConTipos es un explorador con dos carpetas, dos PDF, una foto y un .zip, y
// el enganche del filtro apuntando lo que se pide.
func exploradorConTipos(t *testing.T) (*Explorador, *[]FiltroTipo) {
	t.Helper()
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 1280
	hoy := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	e.Elementos = []Elemento{
		{ID: "c1", Nombre: "Contratos", Carpeta: true, Tamano: -1, Modificado: hoy},
		{ID: "c2", Nombre: "Fotos", Carpeta: true, Tamano: -1, Modificado: hoy},
		{ID: "f1", Nombre: "acta.pdf", Tamano: 2048, Modificado: hoy},
		{ID: "f2", Nombre: "playa.jpg", Tamano: 4096, Modificado: hoy, Tipo: "image/jpeg"},
		{ID: "f3", Nombre: "copia.zip", Tamano: 9000, Modificado: hoy},
		{ID: "f4", Nombre: "factura.pdf", Tamano: 1024, Modificado: hoy},
	}
	var pedidos []FiltroTipo
	e.AlFiltrar = func(f FiltroTipo) { pedidos = append(pedidos, f) }
	return e, &pedidos
}

// PEDIDO (2026-12-05, «Aplica 20 mejoras…»): la fila de filtros se pinta sobre la lista
// con sus seis botones, deja ver solo lo del tipo elegido en la lista y en la cuadrícula,
// y un filtro que no deja nada tiene su vacío con «Todo» para quitarlo. Visto en rojo
// sin la fila (los botones no estaban) y sin aplicar el filtro a la lista.
func TestFiltrarPorTipoEnElExplorador(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	e, pedidos := exploradorConTipos(t)

	o := e.Objeto(tema.Claro)
	for _, f := range FiltrosTipo {
		if botonCon(o, tr.T(rotuloTipo[f], nil)) == nil {
			t.Fatalf("falta el botón %q en la fila de filtros", tr.T(rotuloTipo[f], nil))
		}
	}
	b := botonCon(o, tr.T("files.type.pdf", nil))
	if b.Variante != ui.Fantasma || botonCon(o, tr.T("files.type.all", nil)).Variante != ui.Secundario {
		t.Error("sin filtro, «Todo» va marcado (secundario) y los demás no (fantasma)")
	}
	test.Tap(b)
	if !slices.Equal(*pedidos, []FiltroTipo{FiltroPDF}) {
		t.Fatalf("pulsar «PDF» pidió %v", *pedidos)
	}

	e.Tipo = FiltroPDF
	nombres := func(els []Elemento) []string {
		out := make([]string, 0, len(els))
		for _, el := range els {
			out = append(out, el.Nombre)
		}
		return out
	}
	if got := nombres(e.Visibles()); !slices.Equal(got, []string{"acta.pdf", "factura.pdf"}) {
		t.Fatalf("con «PDF» se ve %v", got)
	}
	_ = e.Objeto(tema.Claro)
	if got := nombres(e.filasDeLista()); !slices.Equal(got, []string{"acta.pdf", "factura.pdf"}) {
		t.Fatalf("la lista enseña %v con «PDF»", got)
	}
	if e.filas.Length() != 3 { // dos PDF y la fila del hueco del «+» flotante
		t.Errorf("la lista tiene %d filas y quiero las dos de los PDF y la reserva", e.filas.Length())
	}
	e.Rejilla = true
	_ = e.Objeto(tema.Claro)
	if got := nombres(e.rejillaViva.elementos); !slices.Equal(got, []string{"acta.pdf", "factura.pdf"}) {
		t.Fatalf("la cuadrícula enseña %v con «PDF»", got)
	}
	e.Rejilla = false

	// Un filtro que no deja nada: su vacío, con «Todo».
	e.Tipo = FiltroMedia
	o = e.Objeto(tema.Claro)
	if !contieneTexto(o, tr.T("files.type.empty", nil)) {
		t.Fatal("un filtro sin nada no dice «Nada de este tipo en esta carpeta»")
	}
	var todo *ui.Boton
	recorrer(o, func(x fyne.CanvasObject) {
		if y, ok := x.(*ui.Boton); ok && y.Texto == tr.T("files.type.all", nil) && y.Talla == ui.TallaSM {
			todo = y
		}
	})
	if todo == nil {
		t.Fatal("el vacío del filtro no ofrece «Todo»")
	}
	test.Tap(todo)
	if (*pedidos)[len(*pedidos)-1] != FiltroTodo {
		t.Errorf("«Todo» del vacío pidió %v", (*pedidos)[len(*pedidos)-1])
	}
}

// TestElFiltroPorTipoMiraLasPaginasQueFaltan: una carpeta llega por páginas y el filtro es de
// aquí. Mientras quedan por mirar se piden, y no se dice que no hay nada de ese tipo.
//
// VISTO EN ROJO (2026-12-28): «PDF» en una carpeta con los suyos en la segunda página decía
// «Nada de este tipo en esta carpeta», y ahí se quedaba.
func TestElFiltroPorTipoMiraLasPaginasQueFaltan(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	e, _ := exploradorConTipos(t)
	pedidas := 0
	e.AlCargarMas = func() { pedidas++; e.CargandoMas = true }
	e.Tipo, e.HayMas = FiltroMedia, true
	nada := func() bool { return contieneTexto(e.Objeto(tema.Claro), tr.T("files.type.empty", nil)) }
	if nada() || pedidas != 1 {
		t.Fatalf("con páginas por mirar dice que no hay nada, y pide %d", pedidas)
	}
	nada()
	if pedidas != 1 {
		t.Errorf("mientras llega se vuelve a pedir: %d", pedidas)
	}
	// Falla: no se insiste sola, y lo que se ofrece es pedirla.
	e.CargandoMas, e.MasFallida = false, true
	o := e.Objeto(tema.Claro)
	if pedidas != 1 || contieneTexto(o, tr.T("files.type.empty", nil)) {
		t.Errorf("tras el fallo pide %d y dice que no hay nada", pedidas)
	}
	mas := botonCon(o, tr.T("files.loadMore", nil))
	if mas == nil {
		t.Fatal("tras el fallo no ofrece «Cargar más»")
	}
	test.Tap(mas)
	if pedidas != 2 {
		t.Errorf("«Cargar más» no pide la página: %d", pedidas)
	}
	// Y la última página ya mirada, sí.
	e.CargandoMas, e.MasFallida, e.HayMas = false, false, false
	if !nada() {
		t.Error("con todo mirado no dice que no hay nada de ese tipo")
	}
}

// PEDIDO (2026-12-05, «Aplica 20 mejoras…»): sin nada cargado la fila no sale (no hay
// qué filtrar), y con un filtro puesto sí, aunque no deje nada, para poder quitarlo.
// Marcar «Todo» y luego filtrar suelta la selección: lo marcado que el filtro esconde no
// puede ir a la papelera sin verse.
func TestLaFilaDeFiltrosYLaSeleccion(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	e, _ := exploradorConTipos(t)
	vacio := NuevoExplorador(tr)
	vacio.Fase, vacio.AlFiltrar = Vacia, func(FiltroTipo) {}
	if contieneTexto(vacio.Objeto(tema.Claro), tr.T("files.type.pdf", nil)) {
		t.Error("una carpeta vacía pinta la fila de filtros")
	}
	vacio.Tipo = FiltroPDF
	if !contieneTexto(vacio.Objeto(tema.Claro), tr.T("files.type.all", nil)) {
		t.Error("con un filtro puesto la fila tiene que seguir para poder quitarlo")
	}

	p := NuevaPantalla(tr, nil, nil, nil)
	p.explor.Elementos, p.explor.Fase = e.Elementos, Exito
	p.marcarTodo()
	if p.explor.Marcados() != len(e.Elementos) {
		t.Fatalf("«seleccionar todo» marcó %d", p.explor.Marcados())
	}
	p.filtrarPorTipo(FiltroPDF)
	if p.explor.Marcados() != 0 || p.explor.Tipo != FiltroPDF {
		t.Fatalf("filtrar dejó %d marcados (tipo %q)", p.explor.Marcados(), p.explor.Tipo)
	}
	p.marcarTodo()
	if got := p.seleccionados(); len(got) != 2 {
		t.Fatalf("con «PDF», «seleccionar todo» marca %d y quiero los dos PDF", len(got))
	}
	p.filtrarPorTipo(FiltroTodo)
	if p.explor.Tipo != "" {
		t.Errorf("«Todo» deja el filtro en %q", p.explor.Tipo)
	}
}

func TestLaFranjaDeFiltrosDeslizaEnMovilYEnvuelveDesdeSM(t *testing.T) {
	test.NewTempApp(t)
	e, _ := exploradorConTipos(t)

	// Por debajo de 640 px: tira deslizable horizontal con `px-4 pb-3`.
	e.Ventana = 390
	fMovil := e.franjaFiltros(tema.Claro).(*fyne.Container)
	layMovil := fMovil.Layout.(*filaFiltros)
	if _, ok := layMovil.contenido.(*ui.TiraDeslizable); !ok {
		t.Fatalf("a 390 px la franja de filtros debe ser TiraDeslizable, no %T", layMovil.contenido)
	}
	fMovil.Resize(fyne.NewSize(390, layMovil.AltoCon(nil, 390)))
	casi(t, "margen izquierdo < 640 (`px-4`)", layMovil.contenido.Position().X, MargenFiltros)

	// Desde 640 px: `sm:flex-wrap` con `px-4 pb-3` y varias filas si el ancho es ajustado.
	e.Ventana = 640
	fAncho := e.franjaFiltros(tema.Claro).(*fyne.Container)
	layAncho := fAncho.Layout.(*filaFiltros)
	if _, esTira := layAncho.contenido.(*ui.TiraDeslizable); esTira {
		t.Fatal("desde 640 px la franja de filtros debe envolver (`sm:flex-wrap`), no deslizarse")
	}
	unaFila := layAncho.AltoCon(nil, 1280)
	variasFilas := layAncho.AltoCon(nil, 260)
	if variasFilas <= unaFila {
		t.Errorf("la franja de filtros no envuelve a 260 px: alto=%v frente a una fila=%v", variasFilas, unaFila)
	}
	fAncho.Resize(fyne.NewSize(640, layAncho.AltoCon(nil, 640)))
	casi(t, "margen izquierdo >= 640 (`px-4`)", layAncho.contenido.Position().X, MargenFiltros)
}

// TestElFiltroElegidoSeVeEnElTelefono: la franja se rehace al filtrar, con una tira
// nueva que empieza en «Todo», y «Vídeo y audio» —el último— desaparecía detrás del
// difuminado justo al elegirlo. Ahora la tira lo trae a la vista (ui.TiraDeslizable
// Elegido), como la web, donde el DOM conserva lo desplazado.
//
// Visto en ROJO a mano el 2026-12-22: sin `tira.Elegido`, el botón queda a la derecha
// de los 358 px de la tira.
func TestElFiltroElegidoSeVeEnElTelefono(t *testing.T) {
	test.NewTempApp(t)
	e, _ := exploradorConTipos(t)
	e.Ventana, e.Tipo = 390, FiltroMedia
	f := e.franjaFiltros(tema.Claro).(*fyne.Container)
	lay := f.Layout.(*filaFiltros)
	tira := lay.contenido.(*ui.TiraDeslizable)
	test.WidgetRenderer(tira)
	f.Resize(fyne.NewSize(390, lay.AltoCon(nil, 390)))
	ultimo := tira.Objetos[len(tira.Objetos)-1]
	if x := ultimo.Position().X; x < 0 || x+ultimo.Size().Width > tira.Size().Width+0.5 {
		t.Errorf("«Vídeo y audio» elegido queda en x=%.1f (mide %.1f) en una tira de %.1f; desplazada %.1f",
			x, ultimo.Size().Width, tira.Size().Width, tira.Desplazamiento())
	}
}

func TestXLSMClasificaComoDocumento(t *testing.T) {
	el := Elemento{ID: "f1", Nombre: "presupuesto.xlsm"}
	if got := Extension(el.Nombre); got != "xlsm" {
		t.Errorf("Extension(%q) = %q; quiero xlsm", el.Nombre, got)
	}
	if got := FiltroDe(el); got != FiltroDocumentos {
		t.Errorf("FiltroDe(%q) = %q; quiero %q", el.Nombre, got, FiltroDocumentos)
	}
}
