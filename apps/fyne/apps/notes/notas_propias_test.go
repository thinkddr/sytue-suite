// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnaNotaProtegidaNoCambia: ni su texto, ni su título, ni a la papelera, por ninguna vía;
// fijarla sí, y quitarle la protección conserva las claves de `data` que no son suyas.
func TestUnaNotaProtegidaNoCambia(t *testing.T) {
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, map[string]string{
		"PUT /notes/a": `{"id":"a","notebook_id":"c1","kind":"text","title":"Acta","data":{"icon":"pin","otra":1,"bloqueada":true}}`,
	}, api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Acta", Data: json.RawMessage(`{"icon":"pin","otra":1,"bloqueada":true}`)})
	otro := "Otro"
	_ = p.editar("a", Parche{Titulo: &otro}, true)
	_ = p.borrar("a", true)
	if r := falso.rutas(); len(r) != 0 {
		t.Fatalf("protegida, y han viajado %v", r)
	}
	if n, ok := p.nota("a"); !ok || n.Titulo != "Acta" || n.Editable(false, false) {
		t.Errorf("queda %q (%v) y se puede editar: %v", n.Titulo, ok, n.Editable(false, false))
	}
	if got, want := ultimoAviso(t, p).Titulo, p.tr.T("note.protectedHint", nil); got != want {
		t.Errorf("dice %q, quiero %q", got, want)
	}
	si := true
	_ = p.editar("a", Parche{Fijada: &si}, true)
	if falso.ultima(t, "PUT /notes/a")["pinned"] != true {
		t.Error("fijarla no toca lo escrito y no deja")
	}
	if err := p.alternarMarca("a", claveProtegida); err != nil {
		t.Fatal(err)
	}
	datos, _ := json.Marshal(falso.ultima(t, "PUT /notes/a")["data"])
	if string(datos) != `{"icon":"pin","otra":1}` {
		t.Errorf("al quitar la protección viaja data %s", datos)
	}
}

// TestUnaNotaComoPlantilla: se ofrece, y usarla crea una nota con lo que tiene ahora, sin ser
// plantilla ni protegida; si ya no lo es, se olvida y se dice.
func TestUnaNotaComoPlantilla(t *testing.T) {
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks/c1/notes": `{"id":"n9","notebook_id":"c1","kind":"text"}`,
	}, api.Note{
		ID: "a", NotebookID: "c1", Kind: "text", Title: "Acta", Content: "<p>Asisten</p>",
		Data: json.RawMessage(`{"icon":"pin","plantilla":true,"bloqueada":true}`),
	}, api.Note{ID: "b", NotebookID: "c1", Kind: "text"})
	p.Almacen = almacenDePrueba(t)
	p.cuadernoLeido = "c1"
	p.apuntarLugar()
	ps := p.plantillasPropias()
	if len(ps) != 1 || ps[0].Nota != "a" || ps[0].Titulo != "Acta" {
		t.Fatalf("se ofrecen %+v", ps)
	}
	p.usarPlantilla(ps[0])
	esperarVeces(t, falso, "POST /notebooks/c1/notes", 1)
	cuerpo := falso.ultima(t, "POST /notebooks/c1/notes")
	datos, _ := cuerpo["data"].(map[string]any)
	if cuerpo["title"] != "Acta" || cuerpo["content"] != "<p>Asisten</p>" || datos["icon"] != "pin" || datos["plantilla"] != nil || datos["bloqueada"] != nil {
		t.Errorf("la nota nueva viaja con %v", cuerpo)
	}
	p.recuerdos.plantillas = []Reciente{{Cuaderno: "c1", Nota: "b", Titulo: "Ya no"}}
	p.usarPlantilla(p.recuerdos.plantillas[0])
	for i := 0; i < 200 && len(p.avisos.Avisos()) == 0; i++ {
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
	if got := ultimoAviso(t, p).Titulo; got != p.tr.T("template.gone", nil) || len(p.recuerdos.plantillas) != 0 {
		t.Errorf("dice %q y quedan %v", got, p.recuerdos.plantillas)
	}
}

// TestDuplicarUnCuaderno contra un servicio que crea de verdad: lo agrupado cuelga de la copia
// de su nota, y de un cuaderno cifrado no sale nada en claro.
func TestDuplicarUnCuaderno(t *testing.T) {
	type visto struct {
		ruta   string
		cuerpo map[string]any
	}
	servicio := func(t *testing.T, notas string) (*api.Notes, func() []visto) {
		var mu sync.Mutex
		var vistos []visto
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			crudo, _ := io.ReadAll(r.Body)
			var c map[string]any
			_ = json.Unmarshal(crudo, &c)
			ruta := strings.TrimPrefix(r.URL.Path, "/api/v1")
			mu.Lock()
			defer mu.Unlock()
			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, `{"notes":`+notas+`}`)
				return
			}
			vistos = append(vistos, visto{ruta, c})
			switch {
			case ruta == "/notebooks":
				_, _ = io.WriteString(w, `{"id":"copia"}`)
			case strings.HasSuffix(ruta, "notes"):
				_, _ = fmt.Fprintf(w, `{"id":"copia-%v%v","notebook_id":"copia"}`, c["title"], c["content_cipher"])
			default:
				w.WriteHeader(http.StatusNoContent)
			}
		}))
		t.Cleanup(srv.Close)
		return api.NewNotes(srv.URL, nil, nil), func() []visto { mu.Lock(); defer mu.Unlock(); return slices.Clone(vistos) }
	}
	svc, vistos := servicio(t, `[{"id":"h","kind":"text","title":"Hija","group_id":"m","data":{"carry_count":3,"icon":"pin","client_id":"el-del-original"}},
		{"id":"m","kind":"text","title":"Madre","states":[{"tag_id":"t1","state_id":"alta"}]}]`)
	copia, mal, err := copiarCuaderno(context.Background(), svc, api.Notebook{ID: "c1", Title: "Casa", Visibility: "org"}, "Copia de Casa", nil)
	if err != nil || mal != 0 || copia.ID != "copia" {
		t.Fatalf("copia %+v, %d mal, %v", copia, mal, err)
	}
	orden := make([]string, 0, 4)
	for _, v := range vistos() {
		orden = append(orden, fmt.Sprint(v.ruta, " ", v.cuerpo["title"]))
		switch v.cuerpo["title"] {
		case "Copia de Casa":
			if v.cuerpo["visibility"] != "personal" {
				t.Errorf("la copia nace %v, y es solo de quien la hace", v.cuerpo["visibility"])
			}
		case "Hija":
			d, _ := v.cuerpo["data"].(map[string]any)
			if v.cuerpo["group_id"] != "copia-Madre<nil>" || d["icon"] != "pin" || d["carry_count"] != nil || d["client_id"] == "el-del-original" {
				t.Errorf("la hija viaja con grupo %v y data %v", v.cuerpo["group_id"], d)
			}
		}
	}
	if want := []string{"/notebooks Copia de Casa", "/notebooks/copia/notes Madre", "/notes/copia-Madre<nil>/state <nil>", "/notebooks/copia/notes Hija"}; !slices.Equal(orden, want) {
		t.Errorf("han viajado %q, quiero %q", orden, want)
	}

	cifrado := api.Notebook{ID: "c3", Title: "Diario", Encrypted: true, Crypto: json.RawMessage(`{"v":1}`)}
	svc, vistos = servicio(t, `[{"id":"s","kind":"text","content_cipher":"ZZZ","data":{"carry_count":1}}]`)
	if _, _, err = copiarCuaderno(context.Background(), svc, cifrado, "Copia de Diario", nil); err != nil {
		t.Fatal(err)
	}
	v := vistos()
	if len(v) != 2 || v[1].ruta != "/notebooks/copia/encrypted-notes" || v[1].cuerpo["content_cipher"] != "ZZZ" {
		t.Errorf("del cifrado viaja %+v", v)
	}
	// Con restos de antes de cifrar no se copia NADA.
	for _, resto := range []string{
		`{"id":"s","kind":"text","title":"A la vista"}`, `{"id":"s","kind":"text","content_cipher":"ZZZ","title":"A la vista"}`,
		`{"id":"s","kind":"text","content_cipher":"ZZZ","data":{"bloqueada":true}}`, `{"id":"s","kind":"text","content_cipher":"ZZZ","links":[{"kind":"note"}]}`,
	} {
		svc, vistos = servicio(t, `[`+resto+`]`)
		if _, _, err = copiarCuaderno(context.Background(), svc, cifrado, "Copia", nil); !errors.Is(err, errSinCifrar) || len(vistos()) != 0 {
			t.Errorf("%s: %v, y han viajado %v", resto, err, vistos())
		}
	}
}

// TestLlevarUnTextoAUnaNotaNueva: su primera línea es el título, se queda en la nota que se
// está escribiendo y da su enlace.
func TestLlevarUnTextoAUnaNotaNueva(t *testing.T) {
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks/c1/notes": `{"id":"n9","notebook_id":"c1","kind":"text","title":"Compra"}`,
	}, api.Note{ID: "a", NotebookID: "c1", Kind: "text"})
	p.AppURL = func(string) string { return "https://notas.es" }
	p.lienzo.Seleccionada = "a"
	var enlace [2]string
	p.llevarANotaNueva("a", "<p>Compra</p><p>Pan <b>de pueblo</b></p>", func(url, rotulo string) { enlace = [2]string{url, rotulo} })
	for i := 0; i < 200 && enlace[0] == ""; i++ {
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(enlace[0], "n9") || enlace[1] != "Compra" {
		t.Errorf("el enlace es %q", enlace)
	}
	c := falso.ultima(t, "POST /notebooks/c1/notes")
	if c["title"] != "Compra" || c["content"] != "<p>Pan <b>de pueblo</b></p>" {
		t.Errorf("viaja %v", c)
	}
	if p.lienzo.Seleccionada != "a" {
		t.Errorf("se ha ido a %q", p.lienzo.Seleccionada)
	}
	largo := strings.Repeat("a", 90)
	if titulo, cuerpo := repartirEnNota("<p>" + largo + "</p>"); len([]rune(titulo)) != maxTituloNota || cuerpo != "<p>"+largo+"</p>" {
		t.Errorf("una línea que no cabe en el título: %q y %q", titulo, cuerpo)
	}
}

// TestAnadirUnaTareaDesdeTareas: a un cuaderno, o a su día del diario, que se abre si hace falta.
func TestAnadirUnaTareaDesdeTareas(t *testing.T) {
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /daily": `{"id":"d1","title":"martes"}`, "POST /notebooks/d1/notes": `{"id":"x"}`, "POST /notebooks/c2/notes": `{"id":"y"}`,
	})
	if !p.crearTarea("Llamar", api.Notebook{ID: "c2", Title: "Trabajo"}, time.Time{}) {
		t.Fatal("no la crea en el cuaderno")
	}
	if c := falso.ultima(t, "POST /notebooks/c2/notes"); c["kind"] != "todo" || c["title"] != "Llamar" {
		t.Errorf("viaja %v", c)
	}
	if !p.crearTarea("Comprar", api.Notebook{}, time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)) {
		t.Fatal("no la crea en el día")
	}
	if c := falso.ultima(t, "POST /daily"); c["date"] != "2026-12-24" || c["carry"] != false {
		t.Errorf("abre el día con %v", c)
	}
	if c := falso.ultima(t, "POST /notebooks/d1/notes"); c["title"] != "Comprar" {
		t.Errorf("viaja %v", c)
	}
}

func TestLosRecordatoriosPorCuando(t *testing.T) {
	ahora := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	r := func(id string, d time.Duration, todoElDia bool) api.NoteReminder {
		return api.NoteReminder{NoteID: id, DueAt: ahora.Add(d), AllDay: todoElDia}
	}
	var got []string
	for _, g := range porCuando([]api.NoteReminder{
		r("mañana", 24*time.Hour, false), r("luego", time.Hour, false), r("hace-un-rato", -time.Minute, false),
		r("hoy-entero", -time.Hour, true), r("ayer-entero", -24*time.Hour, true),
	}, ahora) {
		for _, x := range g.lista {
			got = append(got, g.clave+" "+x.NoteID)
		}
	}
	want := []string{"reminders.overdue ayer-entero", "reminders.overdue hace-un-rato", "daily.today hoy-entero", "daily.today luego", "reminders.upcoming mañana"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, quiero %q", got, want)
	}
}

// TestLoRecienteDeIrA: lo último abierto, con el nombre de ahora, sin el sitio en el que se
// está ni lo que ya no está en el árbol.
func TestLoRecienteDeIrA(t *testing.T) {
	cs := []Cuaderno{DeCuaderno(api.Notebook{ID: "c1", Title: "Casa"}), DeCuaderno(api.Notebook{ID: "c2", Title: "Trabajo"})}
	notas := []Nota{{ID: "n1", Titulo: "Nombre nuevo"}}
	rs := []Reciente{
		{Cuaderno: "c1", Nota: "n1", Titulo: "Nombre viejo"},
		{Cuaderno: "c2", Titulo: "Trabajo"},
		{Cuaderno: "borrado", Titulo: "Ya no"},
		{Cuaderno: "c2", Nota: "n7"},
	}
	got := make([]string, 0, len(rs))
	for _, o := range opcionesRecientes(rs, cs, notas, "Sin título", lugar{cuaderno: "c2"}) {
		got = append(got, o.Titulo+"/"+o.Detalle)
	}
	if want := []string{"Nombre nuevo/Casa", "Sin título/Trabajo"}; !slices.Equal(got, want) {
		t.Errorf("%q, quiero %q", got, want)
	}
}
