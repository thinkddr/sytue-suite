// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func montar(t *testing.T, p *Pantalla) {
	t.Helper()
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	p.Repintar()
}

// enEsteOrden son las notas tal como las pinta el cuaderno.
func enEsteOrden(p *Pantalla) string { return ids(p.lienzo.Notas) }

// TestAltFlechaCambiaElOrdenDeLaLista: Alt+↑ y Alt+↓ pasan la nota por encima o por debajo de
// la de al lado, como en NoteCanvas.tsx, aunque estén todas en la misma posición: así las
// dejaba la edición local. En los extremos no hacen nada, ni pasan de las fijadas.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): restaban uno a la posición, y con las
// posiciones iguales, o ya en la primera, la nota se quedaba donde estaba.
func TestAltFlechaCambiaElOrdenDeLaLista(t *testing.T) {
	p, falso := pantallaConServicio(t, nil,
		api.Note{ID: "f", NotebookID: "c1", Kind: "text", Title: "Fijada", Pinned: true},
		api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Una"},
		api.Note{ID: "b", NotebookID: "c1", Kind: "text", Title: "Dos", Col: 1},
		api.Note{ID: "c", NotebookID: "c1", Kind: "text", Title: "Tres", Col: 2})
	p.activo.Vista = Lista
	montar(t, p)
	p.lienzo.Seleccionada = "c"
	pulsar := func(k fyne.KeyName, quiere string) {
		t.Helper()
		p.moverConTeclado(k)
		esperar(t, func() bool { p.Repintar(); return enEsteOrden(p) == quiere && len(p.enMovimiento) == 0 })
	}
	pulsar(fyne.KeyUp, "f,a,c,b")
	pulsar(fyne.KeyUp, "f,c,a,b")
	antes := len(falso.rutas())
	p.moverConTeclado(fyne.KeyUp)
	p.moverConTeclado(fyne.KeyLeft)
	hasta := time.Now().Add(100 * time.Millisecond)
	esperar(t, func() bool { return time.Now().After(hasta) })
	p.Repintar()
	if len(falso.rutas()) != antes || enEsteOrden(p) != "f,c,a,b" {
		t.Errorf("en el extremo escribe %v y queda %s", falso.rutas()[antes:], enEsteOrden(p))
	}
	pulsar(fyne.KeyDown, "f,a,c,b")
	pulsar(fyne.KeyDown, "f,a,b,c")
	if n, _ := p.nota("c"); n.Col != 2 {
		t.Errorf("ordenar la lista la cambia a la columna %d", n.Col)
	}
	p.deshacer()
	esperar(t, func() bool { p.Repintar(); return enEsteOrden(p) == "f,a,c,b" })
}

// TestAltFlechaEnColumnas: arriba y abajo, entre las de su columna; a los lados, al final de la
// de al lado, también con el cuaderno ordenado por título.
func TestAltFlechaEnColumnas(t *testing.T) {
	p, _ := pantallaConServicio(t, nil,
		api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Una", Position: 1},
		api.Note{ID: "x", NotebookID: "c1", Kind: "text", Title: "Otra", Col: 1, Position: 2},
		api.Note{ID: "b", NotebookID: "c1", Kind: "text", Title: "Dos", Position: 3})
	p.activo.Vista = Columnas
	montar(t, p)
	p.lienzo.Seleccionada = "b"
	donde := func(id string) (n Nota) { n, _ = p.nota(id); return n }
	p.moverConTeclado(fyne.KeyUp)
	esperar(t, func() bool { return donde("b").Posicion < donde("a").Posicion && len(p.enMovimiento) == 0 })
	if donde("x").Posicion != 2 {
		t.Errorf("mueve también la de otra columna, a la posición %d", donde("x").Posicion)
	}
	p.orden = OrdenTitulo
	p.moverConTeclado(fyne.KeyLeft) // en la primera no hay más a la izquierda
	p.moverConTeclado(fyne.KeyRight)
	esperar(t, func() bool {
		return donde("b").Col == 1 && donde("b").Posicion > donde("x").Posicion && len(p.enMovimiento) == 0
	})
}

// TestOrdenarSoloEscribeLoQueCambia: en un cuaderno de cien notas, cruzar dos vecinas son, como
// mucho, dos escrituras. Las posiciones que da el servicio empiezan en 1 y dejan huecos al borrar; volver
// a numerarlas desde 0 escribía las cien, una tras otra.
//
// VISTO EN ROJO (2026-12-27): cien cambios.
func TestOrdenarSoloEscribeLoQueCambia(t *testing.T) {
	crudas := make([]api.Note, 100)
	for i := range crudas {
		crudas[i] = api.Note{ID: fmt.Sprintf("n%02d", i), NotebookID: "c1", Kind: "text", Col: i % 3, Position: 1 + i*2}
	}
	notas := DeNotas(crudas)
	if plan := planOrdenNotas(notas, "n50", "n49", false, -1); len(plan) > 2 {
		t.Errorf("cruzar dos vecinas escribe %d notas", len(plan))
	}
	if plan := planOrdenNotas(notas, "n99", "", false, 1); len(plan) != 1 || plan[0].despues.Col != 1 {
		t.Errorf("llevar una al final de otra columna escribe %+v", plan)
	}
}

// TestLasPulsacionesSeguidasLleganEnOrden: con Alt+↓ mantenido, la segunda vuelta sale cuando
// ha terminado la primera; cruzadas en la red, en el servicio quedaba la primera.
//
// VISTO EN ROJO (2026-12-27): las dos a la vez.
func TestLasPulsacionesSeguidasLleganEnOrden(t *testing.T) {
	var mu sync.Mutex
	dentro, juntas, posiciones := 0, 0, map[string]int{"a": 0, "b": 1, "c": 2}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var pos api.NotePosition
		_ = json.NewDecoder(r.Body).Decode(&pos)
		mu.Lock()
		dentro++
		juntas = max(juntas, dentro)
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		dentro--
		posiciones[strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/notes/"), "/move")] = pos.Position
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	p, _ := pantallaConServicio(t, nil, notasOrdenadasParaArrastre()...)
	p.svc = api.NewNotes(srv.URL, nil, nil)
	p.activo.Vista = Lista
	montar(t, p)
	p.lienzo.Seleccionada = "a"
	p.moverConTeclado(fyne.KeyDown)
	esperar(t, func() bool { return enEsteOrden(p) == "b,a,c" })
	p.moverConTeclado(fyne.KeyDown)
	esperar(t, func() bool { return enEsteOrden(p) == "b,c,a" && len(p.enMovimiento) == 0 })
	mu.Lock()
	defer mu.Unlock()
	if juntas != 1 {
		t.Errorf("han llegado a estar %d en la red a la vez", juntas)
	}
	if posiciones["b"] >= posiciones["c"] || posiciones["c"] >= posiciones["a"] {
		t.Errorf("en el servicio quedan %v", posiciones)
	}
}

// TestUnaNotaNuevaVaDetrasDeTodas: la posición la pone la app, que sabe la vista. El servicio
// cuenta solo las de su columna, y en una lista ordenada a mano la nueva salía en medio.
//
// VISTO EN ROJO (2026-12-27): viajaba sin posición.
func TestUnaNotaNuevaVaDetrasDeTodas(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks/c1/notes": `{"id":"n9","notebook_id":"c1","kind":"text"}`,
	}, api.Note{ID: "a", NotebookID: "c1", Position: 0}, api.Note{ID: "b", NotebookID: "c1", Col: 1, Position: 7})
	p.cuadernoLeido = "c1"
	if err := p.crear(api.NoteInput{Kind: "text"}); err != nil {
		t.Fatal(err)
	}
	if c := falso.ultima(t, "POST /notebooks/c1/notes"); c["position"] != float64(8) {
		t.Errorf("viaja a la posición %v", c["position"])
	}
	// Sin haber leído las que hay no se sabe: la pone el servicio.
	p.cuadernoLeido = ""
	if err := p.crear(api.NoteInput{Kind: "text"}); err != nil {
		t.Fatal(err)
	}
	if c := falso.ultima(t, "POST /notebooks/c1/notes"); c["position"] != nil {
		t.Errorf("sin leer el cuaderno viaja a la posición %v", c["position"])
	}
}

// TestALaMismaPosicionVaAntesLaPrimera: los cuadernos que ya se han escrito con todas las notas
// en la misma posición salen en el orden en que se crearon, y no columna a columna.
func TestALaMismaPosicionVaAntesLaPrimera(t *testing.T) {
	hora := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	notas := DeNotas([]api.Note{
		{ID: "1", CreatedAt: hora},
		{ID: "4", CreatedAt: hora.Add(3 * time.Minute)},
		{ID: "2", Col: 1, CreatedAt: hora.Add(time.Minute)},
		{ID: "3", Col: 2, CreatedAt: hora.Add(2 * time.Minute)},
	})
	if got := ids(Ordenar(notas, OrdenManual, "es")); got != "1,2,3,4" {
		t.Errorf("salen %s", got)
	}
}
