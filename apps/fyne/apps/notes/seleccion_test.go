// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var prioridad = api.Tag{ID: "t1", Name: "Prioridad", States: []api.TagState{
	{ID: "alta", Name: "Alta", Emoji: "🔥", Color: "#b0413a"}, {ID: "baja", Name: "Baja", Color: "#16794a"},
}}

func conPrioridad(estado string) []api.NoteState { return conEstado(nil, prioridad, estado) }

// eligiendoNotas monta la pantalla con esas notas, empieza a elegir y marca las filas dadas.
func eligiendoNotas(t *testing.T, notas []api.Note, marcar ...int) (*Pantalla, *servicioFalso) {
	t.Helper()
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, nil, notas...)
	p.sincronizar()
	p.empezarLote()
	_ = p.contenido(p.variante())
	for _, i := range marcar {
		p.lote.filas[i].AlPulsar()
	}
	return p, falso
}

// fueraDelHilo hace `f` donde la hace la app —en otra rutina—, y mientras tanto atiende lo que
// mande al hilo de la interfaz, que en una prueba es esta.
func fueraDelHilo(t *testing.T, f func()) {
	t.Helper()
	hecho := make(chan struct{})
	go func() { defer close(hecho); f() }()
	for plazo := time.After(5 * time.Second); ; {
		select {
		case <-hecho:
			fyne.DoAndWait(func() {})
			return
		case <-plazo:
			t.Fatal("no acaba")
		default:
			fyne.DoAndWait(func() {})
			time.Sleep(time.Millisecond)
		}
	}
}

func idsLote(l *loteNotas) string { return ids(l.elegidas()) }

// TestElegirVariasNotas: pulsar una fila la marca sin rehacer la lista —la fila enfocada sigue
// siendo la misma—, «Seleccionar todo» marca y desmarca, y Escape sale.
func TestElegirVariasNotas(t *testing.T) {
	p, _ := eligiendoNotas(t, []api.Note{
		{ID: "a", NotebookID: "c1", Kind: "text", Title: "A"},
		{ID: "b", NotebookID: "c1", Kind: "text", Title: "B"},
		{ID: "c", NotebookID: "c1", Kind: "text", Title: "C"},
	}, 1)
	l := p.lote
	fila := l.filas[1]
	if idsLote(l) != "b" || !fila.Activa || !l.casillas[1].Marcada || !l.todas.Parcial {
		t.Fatalf("marcada la segunda: %q, activa %v, casilla %v, a medias %v", idsLote(l), fila.Activa, l.casillas[1].Marcada, l.todas.Parcial)
	}
	if len(l.barra.Objects) != 1 {
		t.Fatal("con algo marcado no sale la barra de acciones")
	}
	l.todas.AlCambiar(true)
	if idsLote(l) != "a,b,c" || !l.todas.Marcada || l.filas[1] != fila {
		t.Errorf("«Seleccionar todo» deja %q, y la fila es la misma: %v", idsLote(l), l.filas[1] == fila)
	}
	l.todas.AlCambiar(false)
	if idsLote(l) != "" || len(l.barra.Objects) != 0 {
		t.Errorf("desmarcar todo deja %q y %d barras", idsLote(l), len(l.barra.Objects))
	}
	// Lo que el filtro esconde no se toca, aunque se hubiera marcado antes.
	l.todas.AlCambiar(true)
	p.filtro = "B"
	p.sincronizar()
	_ = p.contenido(p.variante())
	if idsLote(p.lote) != "b" {
		t.Errorf("con el filtro puesto actuaría sobre %q", idsLote(p.lote))
	}
	p.teclaEspecial(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.lote != nil {
		t.Error("Escape no sale de la elección")
	}
}

// TestMoverVariasNotas: viaja una petición por raíz —lo agrupado va con su nota—, y Deshacer
// las trae y las vuelve a poner en su sitio.
func TestMoverVariasNotas(t *testing.T) {
	padre := "a"
	p, falso := eligiendoNotas(t, []api.Note{
		{ID: "a", NotebookID: "c1", Kind: "text", Position: 1},
		{ID: "h", NotebookID: "c1", Kind: "text", GroupID: &padre, Position: 2},
		{ID: "b", NotebookID: "c1", Kind: "text", Col: 2, Position: 3},
		{ID: "c", NotebookID: "c1", Kind: "text", Position: 4},
	}, 0, 1, 2)
	falso.respuesta = map[string]string{"GET /notebooks/c1/notes/page": `{"notes":[{"id":"c","notebook_id":"c1","kind":"text"}]}`}
	l := p.lote
	fueraDelHilo(t, func() { _ = p.moverElegidas(l, l.elegidas(), p.cuadernos[1]) })
	movidas := func() []string {
		return slices.DeleteFunc(falso.rutas(), func(r string) bool { return !strings.HasPrefix(r, "POST") })
	}
	m := movidas()
	slices.Sort(m)
	if want := []string{"POST /notes/a/move", "POST /notes/b/move"}; !slices.Equal(m, want) {
		t.Fatalf("han viajado %v, quiero %v", m, want)
	}
	if ids(p.notas) != "c" || p.lote != nil || p.cuadernos[1].Notas != 8 {
		t.Errorf("quedan %q, sigue eligiendo %v y el destino cuenta %d", ids(p.notas), p.lote != nil, p.cuadernos[1].Notas)
	}
	if got, want := ultimoAviso(t, p).Titulo, p.tr.T("select.moved", i18n.Vars{"count": 2, "name": "Trabajo"}); got != want {
		t.Errorf("dice %q, quiero %q", got, want)
	}
	fueraDelHilo(t, p.deshacer)
	if got := falso.ultima(t, "POST /notes/b/move"); got["col"] != float64(2) || got["position"] != float64(3) {
		t.Errorf("deshacer la deja en %v", got)
	}
	if got := len(movidas()); got != 6 {
		t.Errorf("deshacer dos notas son dos vueltas y dos recolocaciones: %v", movidas())
	}
	if p.cuadernos[1].Notas != 5 {
		t.Errorf("tras deshacer el destino cuenta %d", p.cuadernos[1].Notas)
	}
}

// TestBorrarVariasDejaLasProtegidas: las protegidas no se borran y se dice; las demás son un
// solo paso de deshacer.
func TestBorrarVariasDejaLasProtegidas(t *testing.T) {
	p, falso := eligiendoNotas(t, []api.Note{
		{ID: "a", NotebookID: "c1", Kind: "text"},
		{ID: "b", NotebookID: "c1", Kind: "text", Data: json.RawMessage(`{"bloqueada":true}`)},
		{ID: "c", NotebookID: "c1", Kind: "text"},
	}, 0, 1, 2)
	l := p.lote
	fueraDelHilo(t, func() { p.borrarElegidas(l, l.elegidas()) })
	r := falso.rutas()
	if !slices.Contains(r, "DELETE /notes/a") || !slices.Contains(r, "DELETE /notes/c") || slices.Contains(r, "DELETE /notes/b") {
		t.Fatalf("han viajado %v", r)
	}
	dichos := make([]string, 0, 2)
	for _, a := range p.avisos.Avisos() {
		dichos = append(dichos, a.Titulo)
	}
	for _, k := range []string{p.tr.T("select.protectedKept", i18n.Vars{"count": 1}), p.tr.T("select.trashed", i18n.Vars{"count": 2})} {
		if !slices.Contains(dichos, k) {
			t.Errorf("no dice %q: %q", k, dichos)
		}
	}
	fueraDelHilo(t, p.deshacer)
	r = falso.rutas()
	if !slices.Contains(r, "POST /notes/a/restore") || !slices.Contains(r, "POST /notes/c/restore") {
		t.Errorf("deshacer no las devuelve: %v", r)
	}
}

// TestFijarYEtiquetarVarias: fija solo las que no lo estaban, y las píldoras marcadas son las
// que llevan todas.
func TestFijarYEtiquetarVarias(t *testing.T) {
	p, falso := eligiendoNotas(t, []api.Note{
		{ID: "a", NotebookID: "c1", Kind: "text", Title: "A", Pinned: true, States: conPrioridad("alta")},
		{ID: "b", NotebookID: "c1", Kind: "text", Title: "B", States: conPrioridad("alta")},
	}, 0, 1)
	l := p.lote
	if e := estadosComunes(l.elegidas()); len(e) != 1 || e[0].StateID != "alta" {
		t.Errorf("las dos llevan «Alta» y salen %v", e)
	}
	if e := estadosComunes([]Nota{{Estados: conPrioridad("alta")}, {}}); len(e) != 0 {
		t.Errorf("una sin etiqueta y salen %v", e)
	}
	falso.respuesta = map[string]string{"PUT /notes/b": `{"id":"b","notebook_id":"c1","kind":"text","title":"B","pinned":true}`}
	fueraDelHilo(t, func() { p.fijarElegidas(l, l.elegidas(), true) })
	if r := falso.rutas(); slices.Contains(r, "PUT /notes/a") || !slices.Contains(r, "PUT /notes/b") {
		t.Errorf("han viajado %v", r)
	}
	if falso.ultima(t, "PUT /notes/b")["pinned"] != true {
		t.Error("no la fija")
	}
}

// TestLasColumnasDelTablero: una por estado y delante las que no llevan la etiqueta; un estado
// borrado cuenta como ninguno, y mover quita el que tenía.
func TestLasColumnasDelTablero(t *testing.T) {
	notas := []Nota{
		{ID: "a", Estados: conPrioridad("alta")},
		{ID: "b"},
		{ID: "c", Estados: []api.NoteState{{TagID: "t1", StateID: "ya-no-existe"}}},
		{ID: "d", Estados: conPrioridad("baja")},
	}
	cols := columnasDe(prioridad, notas, "Sin etiqueta")
	got := make([]string, 0, len(cols))
	for _, c := range cols {
		got = append(got, c.Nombre+": "+ids(c.Notas))
	}
	if want := []string{"Sin etiqueta: b,c", "🔥 Alta: a", "Baja: d"}; !slices.Equal(got, want) {
		t.Errorf("%q, quiero %q", got, want)
	}
	otra := api.NoteState{TagID: "t9", StateID: "x"}
	e := conEstado(append([]api.NoteState{otra}, conPrioridad("alta")...), prioridad, "baja")
	if len(e) != 2 || e[0] != otra || e[1].StateID != "baja" || e[1].TagName != "Prioridad" {
		t.Errorf("cambiar de estado deja %+v", e)
	}
	if e = conEstado(e, prioridad, ""); len(e) != 1 || e[0] != otra {
		t.Errorf("quitarlo deja %+v", e)
	}
}

// TestMoverEnElTablero: la tarjeta cambia de columna sin esperar al servicio, y vuelve si falla.
func TestMoverEnElTablero(t *testing.T) {
	test.NewTempApp(t)
	var p *Pantalla
	alLlegar, falla := "", false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			_, _ = io.WriteString(w, `{"notes":[{"id":"a","notebook_id":"c1","kind":"text","title":"Pintar","states":[{"tag_id":"t1","state_id":"alta"}]}]}`)
			return
		}
		n, _ := p.nota("a")
		alLlegar = estadoDe(n, prioridad)
		if falla {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	p, _ = pantallaConServicio(t, nil, api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Pintar"})
	p.svc = api.NewNotes(srv.URL, nil, nil)
	p.etiquetas = []api.Tag{prioridad}
	p.verTablero(p.etiquetaDeTablero())
	p.sincronizar()
	if !p.enTablero() || p.barra.ConTablero {
		t.Fatal("no se mira como tablero")
	}
	p.marcarEstado("a", "t1", "alta")
	n, _ := p.nota("a")
	if alLlegar != "alta" || estadoDe(n, prioridad) != "alta" {
		t.Errorf("al llegar la petición estaba en %q y queda en %q", alLlegar, estadoDe(n, prioridad))
	}
	falla = true
	p.marcarEstado("a", "t1", "baja")
	if n, _ = p.nota("a"); estadoDe(n, prioridad) != "alta" {
		t.Errorf("si falla vuelve a «Alta», y está en %q", estadoDe(n, prioridad))
	}
	// Abrir una tarjeta enseña la nota, y volver a mirarlo así recuerda la etiqueta.
	p.abrirDelTablero(n)
	if p.enTablero() || p.lienzo.Seleccionada != "a" || p.etiquetaDeTablero() != "t1" {
		t.Error("abrir una tarjeta no sale del tablero con ella elegida")
	}
	// En solo lectura, ni asa ni menú.
	p.verTablero("t1")
	p.activo.Crudo.ReadOnly = true
	p.sincronizar()
	recorrerInterno(p.contenido(p.variante()), func(o fyne.CanvasObject) {
		if _, ok := o.(*ui.AsaArrastre); ok {
			t.Error("un tablero de solo lectura deja arrastrar")
		}
	})
}
