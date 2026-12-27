// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestLasVistasDeFiltroSonLasDeLaWeb: leer, unir y mover, con los mismos casos que lee
// `packages/office/test/sheets-filtro.test.ts`.
func TestLasVistasDeFiltroSonLasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/vistas-filtro.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Leer []struct {
			Nombre string
			Entra  json.RawMessage
			Sale   any
		}
		Unir []struct {
			Nombre      string
			Base, Extra json.RawMessage
			Sale        any
		}
		Mover []struct {
			Nombre          string
			Desde, Cantidad int
			Sale            any
		}
		Vista VistaFiltro
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Leer) == 0 || len(casos.Unir) == 0 || len(casos.Mover) == 0 {
		t.Fatal("faltan casos")
	}
	for _, c := range casos.Leer {
		if got := comoJSON(t, leerVistas(c.Entra)); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("leer, %s:\n%v\n%v", c.Nombre, got, c.Sale)
		}
	}
	for _, c := range casos.Unir {
		if got := comoJSON(t, unirVistas(leerVistas(c.Base), leerVistas(c.Extra))); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("unir, %s:\n%v\n%v", c.Nombre, got, c.Sale)
		}
	}
	for _, c := range casos.Mover {
		d := formula.Desplazamiento{Desde: c.Desde, Cantidad: c.Cantidad, Tope: MaxColumnas}
		if got := comoJSON(t, casos.Vista.movida(d)); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("mover, %s:\n%v\n%v", c.Nombre, got, c.Sale)
		}
	}
}

// lienzoConVistas es hojaConFiltro (esconde «Norte», filas 2 y 4) con dónde guardar vistas;
// cuenta los avisos de guardarlas y los de guardar el libro.
func lienzoConVistas(t *testing.T) (lz *Lienzo, vistas, libro *int) {
	t.Helper()
	lz = lienzoDePrueba()
	if !lz.Cargar(hojaConFiltro) {
		t.Fatal("no se abre")
	}
	vistas, libro = new(int), new(int)
	lz.Libro.vistas = &vistasFiltro{estado: sinVistas(), AlCambiar: func() { *vistas++ }}
	lz.AlCambiar = func() { *libro++ }
	return lz, vistas, libro
}

func ocultasDe(l *Libro) string {
	var out []string
	for f, si := range l.FilasOcultas() {
		if si {
			out = append(out, itoa(uint64(f)+1))
		}
	}
	return strings.Join(out, ",")
}

// TestUnaVistaDeFiltroSoloCambiaLoQueSeVe: con una vista activa se filtra la vista; el libro
// ni cambia, ni se guarda, ni gana pasos de deshacer, y al volver al filtro compartido está
// como estaba. «Aplicar a todos» sí lo escribe.
func TestUnaVistaDeFiltroSoloCambiaLoQueSeVe(t *testing.T) {
	lz, vistas, libro := lienzoConVistas(t)
	l, antes := lz.Libro, lz.Serializar()
	if l.GuardarVista("   ") {
		t.Error("una vista sin nombre no se guarda")
	}
	if !l.GuardarVista("  Sin Sur ") || l.VistaActiva() == nil || l.VistaActiva().Name != "Sin Sur" {
		t.Fatalf("la vista nueva queda activa y con su nombre recortado: %+v", l.VistaActiva())
	}
	lz.filtrar(0, []string{"Norte"}, false)
	lz.filtrar(0, []string{"Sur"}, true)
	if got := ocultasDe(l); got != "3" {
		t.Errorf("con la vista se esconden las filas %q y tiene que ser la 3 («Sur»)", got)
	}
	if lz.Serializar() != antes || *libro != 0 || l.PuedeDeshacer() {
		t.Error("la vista ha tocado el libro")
	}
	if *vistas != 3 {
		t.Errorf("hay que guardar las vistas en cada cambio: %d avisos", *vistas)
	}
	// También donde no se puede escribir: filtrar es ver.
	lz.SoloLectura(true)
	lz.filtrar(0, []string{"Este"}, true)
	if got := ocultasDe(l); got != "3,5" {
		t.Errorf("en solo lectura la vista esconde %q", got)
	}
	lz.SoloLectura(false)
	id := l.VistaActiva().ID
	l.ElegirVista("")
	if got := ocultasDe(l); got != "2,4" {
		t.Errorf("el filtro compartido esconde %q", got)
	}
	l.ElegirVista(id)
	if !l.AplicarVista() || l.VistaActiva() != nil || ocultasDe(l) != "3,5" || !l.PuedeDeshacer() {
		t.Errorf("aplicar a todos: activa %+v, ocultas %q", l.VistaActiva(), ocultasDe(l))
	}
	if guardado := lz.Serializar(); !strings.Contains(guardado, `"0":["Sur","Este"]`) {
		t.Errorf("el filtro de todos no lleva los criterios de la vista: %s", guardado)
	}
	l.ElegirVista(id)
	l.BorrarVista()
	if len(l.VistasFiltro()) != 0 || l.VistaActiva() != nil {
		t.Error("borrar la activa vuelve al filtro compartido")
	}
}

// TestLasVistasSiguenASusColumnas: insertar una columna antes mueve los criterios de la vista
// con la suya, y volver a cargar el libro no pierde las vistas.
func TestLasVistasSiguenASusColumnas(t *testing.T) {
	lz, _, _ := lienzoConVistas(t)
	l := lz.Libro
	l.GuardarVista("Mía")
	l.Estructura("inscol", "left", 0, 0, 0, 0)
	if v := l.VistaActiva(); v == nil || len(v.Excl["1"]) != 1 || len(v.Excl["0"]) != 0 || ocultasDe(l) != "2,4" {
		t.Errorf("tras insertar una columna la vista es %+v y esconde %q", v, ocultasDe(l))
	}
	lz.Cargar(hojaConFiltro)
	if len(lz.Libro.VistasFiltro()) != 1 {
		t.Error("recargar el libro pierde las vistas")
	}
}

// TestLaBarraDeVistasDelDesplegable: sin servicio no hay barra; con él, «Guardar como vista…»
// pide el nombre, guardarla la deja elegida, y con la hoja en solo lectura no se ofrece
// aplicarla a todos.
func TestLaBarraDeVistasDelDesplegable(t *testing.T) {
	lz, _, _ := lienzoConVistas(t)
	w := test.NewTempWindow(t, lz)
	w.Resize(fyne.NewSize(560, 420))
	capa := func() fyne.CanvasObject {
		capas := w.Canvas().Overlays().List()
		if len(capas) != 1 {
			t.Fatalf("hay %d capas abiertas", len(capas))
		}
		return capas[0]
	}
	boton := func(clave string) *editor.BotonPequeno {
		for _, x := range todos(capa()) {
			if b, ok := x.(*editor.BotonPequeno); ok && b.Texto == lz.t(clave, nil) {
				return b
			}
		}
		return nil
	}
	lz.abrirFiltro(0)
	guardar := boton("filtro.view.save")
	if guardar == nil || boton("filtro.view.delete") != nil || boton("filtro.view.promote") != nil {
		t.Fatal("con el filtro compartido solo se ofrece guardar una vista")
	}
	guardar.Tapped(nil)
	var campo *ui.Entrada
	for _, x := range todos(capa()) {
		if e, ok := x.(*ui.Entrada); ok {
			campo = e
			break
		}
	}
	ok := boton("action.save")
	if campo == nil || ok == nil || !ok.Inerte {
		t.Fatal("falta el campo del nombre, o «Guardar» está encendido sin nombre")
	}
	campo.PonerTexto("Mía")
	if ok.Inerte {
		t.Fatal("con nombre, «Guardar» se enciende")
	}
	ok.Tapped(nil)
	if v := lz.Libro.VistaActiva(); v == nil || v.Name != "Mía" {
		t.Fatalf("la vista activa es %+v", v)
	}
	if boton("filtro.view.promote") == nil || boton("filtro.view.delete") == nil {
		t.Error("con una vista activa se ofrece aplicarla a todos y eliminarla")
	}
	guarda(t, w.Canvas().Capture())
	w.Canvas().Overlays().Remove(capa())
	lz.SoloLectura(true)
	lz.abrirFiltro(0)
	if boton("filtro.view.promote") != nil {
		t.Error("en solo lectura no se puede aplicar a todos")
	}
	boton("filtro.view.delete").Tapped(nil)
	if lz.Libro.VistaActiva() != nil {
		t.Error("«Eliminar vista» no la quita")
	}
	w.Canvas().Overlays().Remove(capa())
	lz.Libro.vistas = nil
	lz.abrirFiltro(0)
	if boton("filtro.view.save") != nil {
		t.Error("sin dónde guardarlas no hay barra de vistas")
	}
}

// TestLasVistasViajanConLaPersona: se leen del servicio al abrir, se guardan enteras en su
// ruta, cerrar con una sin guardar la manda, y si no se han podido leer se unen antes de
// guardar en vez de pisarlas.
func TestLasVistasViajanConLaPersona(t *testing.T) {
	const suya = `{"views":{"H":[{"id":"a","name":"De la web","excl":{"0":["Sur"]}}]},"active":{"H":"a"}}`
	s := &servicioHojas{rol: "viewer", lamport: 4, hoja: hojaConFiltro, vistas: suya}
	a := appDePrueba(t, s)
	a.AbrirID("h1", "")
	ab := a.abierto
	l := ab.lz.Libro
	if v := l.VistaActiva(); v == nil || v.Name != "De la web" || ocultasDe(l) != "3" {
		t.Fatalf("la vista guardada en la web no se ve: %+v, %q", v, ocultasDe(l))
	}
	if ab.Debe() != 0 {
		t.Error("leer las vistas no es un cambio que guardar")
	}
	l.GuardarVista("De Fyne")
	if ab.Debe() == 0 {
		t.Fatal("hay una vista sin guardar y no consta")
	}
	a.Volver() // la manda sin esperar a la pausa
	s.mu.Lock()
	guardadas := leerVistas([]byte(s.vistas))
	s.mu.Unlock()
	if len(guardadas.Views["H"]) != 2 || ab.Debe() != 0 {
		t.Errorf("tras cerrar, el servicio tiene %+v y se deben %d", guardadas, ab.Debe())
	}

	// Sin haber podido leerlas, lo que se guarda lleva también las del servicio.
	s.mu.Lock()
	s.vistas, s.sinVistas = suya, true
	s.mu.Unlock()
	a.AbrirID("h1", "")
	ab = a.abierto
	ab.vistas.auto.Parar()
	if ab.vistas.leidas || len(ab.lz.Libro.VistasFiltro()) != 0 {
		t.Fatal("el servicio no ha contestado")
	}
	ab.lz.Libro.GuardarVista("Otra")
	s.mu.Lock()
	s.sinVistas = false
	s.mu.Unlock()
	if err := ab.vistas.auto.Volcar(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	guardadas = leerVistas([]byte(s.vistas))
	s.mu.Unlock()
	if len(guardadas.Views["H"]) != 2 || guardadas.Active["H"] == "a" {
		t.Errorf("se han pisado las vistas de otro dispositivo: %+v", guardadas)
	}
}
