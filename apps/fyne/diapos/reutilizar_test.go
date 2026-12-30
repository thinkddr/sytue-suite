// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

func comoArbol(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Los vectores que recorre también `packages/office/test/slides-reutilizar.test.ts`.
func TestReutilizarComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-reutilizar.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Serie  []Diseno
		Estilo []struct{ HTML, Sale string }
		Casos  []struct {
			Nombre          string
			Destino, Origen json.RawMessage
			Indices         []int
			Tras            int
			Conservar       bool
			Slides, Master  any
		}
		Secciones []struct {
			Nombre                string
			Destino, Origen, Sale []string // null es ninguna: ""
			Indices               []int
			Tras                  int
		}
		Comentarios struct {
			Nuevas        map[string]string
			Entran, Salen json.RawMessage
		}
		ComentariosDeFichero struct {
			Entran []model.ImportedComment
			Salen  []api.ImportadoComentario
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Estilo {
		if s := conEstilo(c.HTML, "color:#FF0000"); s != c.Sale {
			t.Errorf("%s\nsale %s\nse esperaba %s", c.HTML, s, c.Sale)
		}
	}
	con := func(marcas []string, p string) *Modelo {
		m := &Modelo{}
		for i, s := range marcas {
			m.Diapos = append(m.Diapos, Diapo{ID: p + strconv.Itoa(i), Seccion: s})
		}
		return m
	}
	for _, c := range v.Secciones {
		n := 0
		diapos, _, _ := reutilizar(con(c.Destino, "d"), con(c.Origen, "o"), c.Indices, opcionesReutilizar{
			tras: c.Tras, secciones: "Resto", serie: func() []Diseno { return nil },
			nuevoID: func() string { n++; return strconv.Itoa(n) },
		})
		marcas := make([]string, len(diapos))
		for i, d := range diapos {
			marcas[i] = d.Seccion
		}
		if !slices.Equal(marcas, c.Sale) {
			t.Errorf("%s: queda %q y se esperaba %q", c.Nombre, marcas, c.Sale)
		}
	}
	var hilos []api.DocComment
	var salen []api.ImportadoComentario
	if err := errors.Join(json.Unmarshal(v.Comentarios.Entran, &hilos), json.Unmarshal(v.Comentarios.Salen, &salen)); err != nil {
		t.Fatal(err)
	}
	if got := comentariosParaLlevar(hilos, v.Comentarios.Nuevas, func(id string) string { return "En " + id }); len(got) == 0 || !slices.Equal(got, salen) {
		t.Errorf("se llevan\n%s\ny se esperaba\n%s", comoJSON(got), comoJSON(salen))
	}
	f := v.ComentariosDeFichero
	if got := comentariosParaLlevar(comentariosDeFichero(f.Entran), map[string]string{"s2": "n1"}, func(id string) string { return "En " + id }); len(got) == 0 || !slices.Equal(got, f.Salen) {
		t.Errorf("de un fichero se llevan\n%s\ny se esperaba\n%s", comoJSON(got), comoJSON(f.Salen))
	}
	for _, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			destino, err := Leer(c.Destino)
			if err != nil {
				t.Fatal(err)
			}
			origen, err := Leer(c.Origen)
			if err != nil {
				t.Fatal(err)
			}
			antes, n := comoJSON(destino)+comoJSON(origen), 0
			diapos, patron, ids := reutilizar(destino, origen, c.Indices, opcionesReutilizar{
				tras: c.Tras, conservar: c.Conservar, titulo: "Origen",
				nuevoID: func() string { n++; return "n" + strconv.Itoa(n) },
				serie:   func() []Diseno { return v.Serie },
			})
			cuantas := len(ids)
			if got := comoArbol(t, diapos[c.Tras+1:c.Tras+1+cuantas]); !reflect.DeepEqual(got, c.Slides) {
				t.Errorf("entran\n%s\nse esperaba\n%s", comoJSON(got), comoJSON(c.Slides))
			}
			if len(diapos) != len(destino.Diapos)+cuantas {
				t.Errorf("quedan %d", len(diapos))
			}
			switch {
			case c.Master == nil && patron != destino.Patron:
				t.Errorf("ha cambiado el patrón: %s", comoJSON(patron))
			case c.Master != nil && !reflect.DeepEqual(comoArbol(t, patron), c.Master):
				t.Errorf("el patrón es\n%s\nse esperaba\n%s", comoJSON(patron), comoJSON(c.Master))
			}
			if comoJSON(destino)+comoJSON(origen) != antes {
				t.Error("ha tocado las presentaciones de partida")
			}
		})
	}
}

const otraPresentacion = `{"theme":"arena","slides":[
 {"id":"q","boxes":[{"id":"q1","x":8,"y":8,"w":84,"h":20,"html":"<h1>Uno</h1>"}]},
 {"id":"r","section":"Cifras","boxes":[{"id":"r1","x":8,"y":8,"w":84,"h":20,"html":"<h1>Dos</h1>"}],"notes":"n"},
 {"id":"s","boxes":[{"id":"s1","x":8,"y":8,"w":84,"h":20,"html":"<h1>Tres</h1>"}]}]}`

func conOtras(e *Editor, leer func(string) (string, error)) {
	e.Otras = &OtrasPresentaciones{
		Listar: func(_ context.Context, q, _ string) (api.PaginaSuite, error) {
			if q != "" {
				return api.PaginaSuite{}, nil
			}
			return api.PaginaSuite{Elegibles: []api.Elegible{{ID: "v", Nombre: "Ventas", URL: "v"}}}, nil
		},
		Leer: func(_ context.Context, id string) (string, error) { return leer(id) },
	}
	e.Lanzar = func(f func()) { f() }
}

func botonDe(w fyne.Window, rotulo string) *ui.Boton {
	for _, b := range buscar[*ui.Boton](w.Canvas().Overlays().Top()) {
		if b.AccessibilityLabel() == rotulo {
			return b
		}
	}
	return nil
}

// Los bloqueos de la otra se quedan en ella, y se dice.
func TestReutilizarDeUnaPresentacionBloqueada(t *testing.T) {
	for protegida, avisa := range map[string]bool{
		``: false, `"protect":{"hasPassword":true},`: false, `"protect":{"slides":["r"]},`: true, `"protect":{"master":true},`: true,
	} {
		e, _, w := montar(t, cuatroDiapos)
		w.Resize(fyne.NewSize(1100, 760))
		e.ReutilizarDiapositivas()
		d := e.reutiliza
		var err error
		if d.otra, err = leerOtra(strings.Replace(otraPresentacion, "{", "{"+protegida, 1)); err != nil {
			t.Fatal(err)
		}
		d.pintarLista()
		dicho := slices.ContainsFunc(buscar[*ui.AyudaEnLinea](w.Canvas().Overlays().Top()), func(a *ui.AyudaEnLinea) bool {
			return a.Cuerpo == e.t("slides.reuse.locks")
		})
		if dicho != avisa {
			t.Errorf("con %q se avisa: %v", protegida, dicho)
		}
		if avisa {
			guarda(t, "diapos-reutilizar-bloqueada.png", w.Canvas().Capture())
		}
		d.traer([]int{1})
		if len(e.m.Diapos) != 5 || e.m.Proteccion.bloquea() {
			t.Errorf("con %q entran %d y se bloquea algo", protegida, len(e.m.Diapos))
		}
	}
}

// De otra presentación se eligen diapositivas y entran detrás de la activa, en un solo paso.
func TestDialogoDeReutilizar(t *testing.T) {
	e, _, w := montar(t, cuatroDiapos)
	w.Resize(fyne.NewSize(1100, 760))
	pedida := ""
	conOtras(e, func(id string) (string, error) { pedida = id; return otraPresentacion, nil })
	hilo := func(id, slide, body string) api.DocComment {
		return api.DocComment{ID: id, Body: body, AuthorName: "Ana", Anchor: json.RawMessage(`{"slide":"` + slide + `","text":"Diapositiva 9"}`)}
	}
	e.Otras.Comentarios = func(context.Context, string) ([]api.DocComment, error) {
		return []api.DocComment{hilo("1", "r", "Más grande"), hilo("2", "s", "De otra")}, nil
	}
	var traidos []api.ImportadoComentario
	e.Otras.Traer = func(_ context.Context, cs []api.ImportadoComentario) error {
		traidos = cs
		return errors.New("sin red")
	}
	antes := e.Serializar()
	e.ReutilizarDiapositivas()
	d := e.reutiliza
	if d == nil || !d.insertar.Inerte || botonDe(w, e.t("list.new.open")) == nil {
		t.Fatalf("el diálogo empieza %+v", d)
	}
	test.Tap(botonDe(w, e.t("list.heading.presentation")))
	var fila *ui.FilaSelector
	for fin := time.Now().Add(5 * time.Second); fila == nil && time.Now().Before(fin); time.Sleep(5 * time.Millisecond) {
		if f := buscar[*ui.FilaSelector](w.Canvas().Overlays().Top()); len(f) > 0 {
			fila = f[0]
		}
	}
	if fila == nil {
		t.Fatal("no sale la presentación que hay")
	}
	test.Tap(fila)
	if pedida != "v" || len(d.casillas) != 3 {
		t.Fatalf("ha leído %q y enseña %d", pedida, len(d.casillas))
	}
	test.Tap(d.casillas[1])
	if minis := buscar[*miniQueMarca](w.Canvas().Overlays().Top()); len(minis) == 3 {
		test.Tap(minis[2])
	}
	if !d.todas.Parcial || d.todas.Marcada || d.insertar.Inerte {
		t.Error("con dos de tres, «todas» va a medias y se puede insertar")
	}
	guarda(t, "diapos-reutilizar.png", w.Canvas().Capture())
	test.Tap(d.todas)
	if len(d.marcadas) != 3 {
		t.Errorf("«todas» marca %v", d.marcadas)
	}
	test.Tap(d.casillas[0])
	test.Tap(d.casillas[2])
	for _, k := range buscar[*ui.Eleccion](w.Canvas().Overlays().Top()) {
		if slices.Contains([]string{e.t("slides.reuse.keepTheme"), e.t("slides.reuse.sections"), e.t("slides.reuse.comments")}, k.AccessibilityLabel()) {
			test.Tap(k)
		}
	}
	test.Tap(d.insertar)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("el diálogo sigue abierto")
	}
	if len(e.m.Diapos) != 5 || e.activa != 1 {
		t.Fatalf("hay %d y la activa es %d", len(e.m.Diapos), e.activa)
	}
	if n := e.m.Diapos[1]; n.ID == "r" || n.Notas != "n" || n.Fondo != "#FED7AA" ||
		n.Cajas[0].HTML != `<h1><span style="font-family:Georgia">Dos</span></h1>` {
		t.Errorf("ha entrado %s", comoJSON(n))
	}
	pre := e.t("slides.section.default")
	if a, b, c := e.m.Diapos[0].Seccion, e.m.Diapos[1].Seccion, e.m.Diapos[2].Seccion; a != pre || b != "Cifras" || c != pre {
		t.Errorf("las secciones quedan %q, %q y %q", a, b, c)
	}
	if len(traidos) != 1 || traidos[0].Slide != e.m.Diapos[1].ID || traidos[0].Quote != e.rotuloDiapo(2) || traidos[0].Text != "Ana: Más grande" {
		t.Errorf("los comentarios que se traen: %+v", traidos)
	}
	if avisos := e.avisos.Avisos(); len(avisos) != 1 || avisos[0].Titulo != e.t("slides.reuse.commentsFailed") {
		t.Errorf("si no se pueden traer se dice: %+v", avisos)
	}
	e.Deshacer(false)
	if e.Serializar() != antes {
		t.Error("no se deshace en un paso")
	}
}

// Lo que no se puede leer lo dice y se puede volver a intentar; un .odp del equipo se lee aquí.
func TestReutilizarDeUnFichero(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, cuatroDiapos)
	w.Resize(fyne.NewSize(390, 740))
	e.Lanzar = func(f func()) { f() }
	e.ReutilizarDiapositivas()
	d := e.reutiliza
	if botonDe(w, e.t("list.heading.presentation")) != nil {
		t.Error("ofrece presentaciones que no hay")
	}
	d.deFichero("/no/existe.pptx")
	if !d.aviso.Visible() || d.lista.Visible() || !d.insertar.Inerte {
		t.Error("no dice que no se ha podido leer")
	}
	ruta := filepath.Join(t.TempDir(), "charla.odp")
	if err := os.WriteFile(ruta, []byte(webref.Read(t, "apps/nucleo/office/model/testdata/odf/impress-7-1.odp")), 0o600); err != nil {
		t.Fatal(err)
	}
	d.deFichero(ruta)
	if d.aviso.Visible() || !d.lista.Visible() || len(d.casillas) < 2 {
		t.Fatalf("no enseña el fichero: %d", len(d.casillas))
	}
	test.Tap(d.casillas[0])
	guarda(t, "diapos-reutilizar-movil.png", w.Canvas().Capture())
	test.Tap(d.insertar)
	if len(e.m.Diapos) != 5 {
		t.Errorf("hay %d diapositivas", len(e.m.Diapos))
	}
	e.reutiliza = nil
	ctx.SoloLectura = true
	e.ReutilizarDiapositivas()
	if e.reutiliza != nil {
		t.Error("en solo lectura se ofrece reutilizar")
	}
}
