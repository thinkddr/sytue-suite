// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servicioEquipos contesta las unidades de equipo y apunta las escrituras.
type servicioEquipos struct {
	mu         sync.Mutex
	escrituras []string
}

func (s *servicioEquipos) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/team-drives":
			_, _ = io.WriteString(w, `{"items":[{"id":"u1","name":"Ventas","role":"viewer"},{"id":"u2","name":"Legal","role":"manager","archived_at":"2026-09-01T10:00:00Z"}]}`)
			return
		case "GET /api/v1/team-drives/u1/children":
			_, _ = io.WriteString(w, `{"role":"viewer","can_write":false,"folders":[{"id":"c1","name":"Ofertas"}],"files":[{"id":"f1","name":"informe 10.pdf","size_bytes":3},{"id":"f2","name":"informe 2.pdf","size_bytes":3},{"id":"f3","name":"zorro.pdf","size_bytes":3},{"id":"f4","name":"Ángulo.pdf","size_bytes":3}]}`)
			return
		case "GET /api/v1/team-drives/u2/children":
			w.WriteHeader(http.StatusNotFound) // el acceso se revocó mientras se miraba
			return
		case "GET /api/v1/team-drives/u2/trash":
			_, _ = io.WriteString(w, `{"folders":[{"id":"c9","name":"Planos"}],"files":[{"id":"f9","name":"`+strings.Repeat("acta", 30)+`.txt","size_bytes":3}],"retention_seconds":2592000}`)
			return
		case "POST /api/v1/team-drives/u2/files/f9/restore":
			s.mu.Lock()
			s.escrituras = append(s.escrituras, "restaurado f9")
			s.mu.Unlock()
			_, _ = io.WriteString(w, `{"id":"f9","name":"acta (2).txt"}`)
			return
		case "GET /api/v1/team-drives/u2/members":
			_, _ = io.WriteString(w, `{"members":[{"subject":"ana","role":"manager"}]}`)
			return
		}
		s.mu.Lock()
		s.escrituras = append(s.escrituras, strings.TrimSpace(r.Method+" "+r.URL.Path+" "+string(cuerpo)))
		s.mu.Unlock()
		if r.URL.Path == "/api/v1/team-drives/u2/members" && strings.Contains(string(cuerpo), "viewer") {
			w.WriteHeader(http.StatusConflict) // se quedaría sin gestor
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestLasUnidadesDeEquipoYaNoSeQuedanCargando: la sección cargaba para siempre. Ahora
// lista las unidades con su rol, entra en una y enseña su contenido, y un lector no ve
// ni borrar ni subir. Un 404 dentro es «sin acceso a esta unidad».
//
// VISTO EN ROJO (2026-09-23, en el frontal): quitando el `case UnidadesDeEquipo` de
// `cargadorDe`, la sección no tiene carga.
func TestLasUnidadesDeEquipoYaNoSeQuedanCargando(t *testing.T) {
	s := &servicioEquipos{}
	p := pantallaDePrueba(t, s.servidor(t))
	q := p.sec.equipos
	carga := p.cargadorDe(UnidadesDeEquipo)
	if carga == nil {
		t.Fatal("las unidades de equipo no tienen carga")
	}
	carga()
	if q.Fase != Exito || len(q.Unidades) != 2 || q.Unidades[1].ArchivedAt == nil {
		t.Fatalf("la lista: %d %+v", q.Fase, q.Unidades)
	}

	lector := q.Unidades[0]
	q.Abierta = &lector
	p.cargarUnidad()
	// El servicio ordena por `lower(name)`: lo que llega entero se ordena como «Mi unidad».
	quiero := []string{"Ofertas", "Ángulo.pdf", "informe 2.pdf", "informe 10.pdf", "zorro.pdf"}
	got := make([]string, 0, len(quiero))
	for _, el := range q.Contenido {
		got = append(got, el.Nombre)
	}
	if q.FaseDetalle != Exito || !slices.Equal(got, quiero) {
		t.Fatalf("el contenido: %d %q", q.FaseDetalle, got)
	}
	for _, el := range q.Contenido {
		for _, b := range q.filaContenido(el, false, tema.Claro).Botones {
			if b.Cuerpo == glifoPapelera {
				t.Errorf("un lector puede borrar «%s»", el.Nombre)
			}
		}
	}

	gestor := q.Unidades[1]
	q.Abierta = &gestor
	p.cargarUnidad()
	if !q.Denegada {
		t.Error("un 404 dentro de la unidad no se lee como acceso retirado")
	}
}

// TestLosMiembrosSeGestionan: añadir con su rol, y el 409 de «se quedaría sin gestor»
// dice eso y no un fallo genérico.
func TestLosMiembrosSeGestionan(t *testing.T) {
	s := &servicioEquipos{}
	p := pantallaDePrueba(t, s.servidor(t))
	q := p.sec.equipos
	q.Abierta = &api.UnidadEquipo{ID: "u2", Name: "Legal", Role: api.RolGestionar}
	dm := p.pedirMiembros()
	if dm == nil || len(dm.miembros) != 1 {
		t.Fatalf("los miembros no llegan: %+v", dm)
	}
	dm.sujeto.PonerTexto("luis@acme.test")
	dm.rol.Elegida = 1
	dm.agregar()
	dm.poner("ana", api.RolVer, func(err error) {
		if codigo(err) != http.StatusConflict {
			t.Errorf("dejar la unidad sin gestor no llega como 409: %v", err)
		}
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	quiero := []string{
		`PUT /api/v1/team-drives/u2/members {"role":"editor","subject":"luis@acme.test"}`,
		`PUT /api/v1/team-drives/u2/members {"role":"viewer","subject":"ana"}`,
	}
	if !slices.Equal(s.escrituras, quiero) {
		t.Errorf("al servicio ha llegado %q", s.escrituras)
	}
}

// TestLasFilasDeEquipoMidenLoDeLaWeb: una unidad de la lista es `py-2.5` alrededor del
// nombre con su meta (22+18) → 60; una fila de contenido, `py-2` y su `border-b` → 57.
func TestLasFilasDeEquipoMidenLoDeLaWeb(t *testing.T) {
	tr := traductor(t)
	q := NuevaVistaEquipos(tr)
	q.Fase, q.Unidades = Exito, []api.UnidadEquipo{{ID: "u1", Name: "Ventas", Role: api.RolEditar}}
	f := q.filaContenido(Elemento{ID: "f1", Nombre: "a.pdf", Tamano: 3}, true, tema.Claro)
	casi(t, "la fila de contenido", f.AltoFilaPlana(), 57)
	unidad := NuevaFilaPlana("Ventas")
	unidad.Glifo = f.Glifo
	unidad.LadoGlifo, unidad.CajaGlifo, unidad.Meta = LadoGlifoEquipo, CajaGlifoEquipo, "x"
	unidad.RellenoY, unidad.Filete = RellenoYFilaUnidad, SinFilete
	casi(t, "la última unidad de la lista", unidad.AltoFilaPlana(), 60)
	casi(t, "la cabecera de una unidad", AltoCabeceraEquipo(), 53)
}

// TestLaListaDeUnidadesEsElMarcoDeAjustes: la página es el `SettingsShell` y la
// `SettingsSection` de la suite, con «Nueva unidad» a la derecha del título y el margen
// `sm:px-6` resuelto contra la VENTANA: en una ventana de 1280, la hoja de 600 lleva 24 a
// cada lado. Las filas de la lista se reparten al ancho de dentro de la tarjeta.
//
// Visto en ROJO a mano: midiendo el corte en la hoja, la sección empieza en 16.
func TestLaListaDeUnidadesEsElMarcoDeAjustes(t *testing.T) {
	tr := traductor(t)
	q := NuevaVistaEquipos(tr)
	q.Fase, q.Ventana = Exito, 1280
	q.Unidades = []api.UnidadEquipo{{ID: "u1", Name: "Ventas", Role: api.RolGestionar}}
	w := test.NewWindow(q.Objeto(tema.Claro))
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(600, 800))

	marco, ok := q.desplazable.Content.(*ui.MarcoAjustes)
	if !ok {
		t.Fatalf("la página es %T y tiene que ser el marco de ajustes de la suite", q.desplazable.Content)
	}
	sec, ok := marco.Secciones[0].(*ui.SeccionAjustes)
	if !ok || sec.Titulo != tr.T("team.listTitle", nil) {
		t.Fatalf("la sección es %T y tiene que ser la de la suite con su título", marco.Secciones[0])
	}
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if x, ancho := abs(sec).X, sec.Size().Width; x != 24 || ancho != 552 {
		t.Errorf("la sección empieza en %v y mide %v; con la ventana a 1280, 24 y 552", x, ancho)
	}
	nueva := marco.Acciones[0]
	if fin := abs(nueva).X + nueva.Size().Width; fin != 576 {
		t.Errorf("«Nueva unidad» acaba en %v y va pegada al margen derecho (576)", fin)
	}
	var fila *FilaPlana
	var buscar func(fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *FilaPlana:
			fila = x
		case *fyne.Container:
			for _, h := range x.Objects {
				buscar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				buscar(h)
			}
		}
	}
	buscar(sec)
	if fila == nil {
		t.Fatal("la sección no lleva la lista de unidades")
	}
	if got, quiero := fila.AnchoDe(), ui.InteriorSeccionAjustes(552)-2*tema.Borde; got != quiero {
		t.Errorf("la fila se reparte a %v y lo de dentro de la tarjeta mide %v", got, quiero)
	}
}

// TestLasUnidadesSePintan pinta la lista y el detalle en sus fases y en los dos temas.
func TestLasUnidadesSePintan(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	tr := traductor(t)
	for _, nombre := range []string{"claro", "oscuro"} {
		tema.Elegir(nombre)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		for _, fase := range []Fase{Cargando, Exito, Vacia, Fallo, SinSesion, SinConexion} {
			q := NuevaVistaEquipos(tr)
			q.Fase, q.Ventana = fase, 1280
			q.Unidades = []api.UnidadEquipo{{ID: "u1", Name: "Ventas", Role: api.RolGestionar}}
			pintar(t, q.Objeto(v))
			q.Abierta = &api.UnidadEquipo{ID: "u1", Name: "Ventas", Role: api.RolGestionar}
			q.FaseDetalle, q.HayMas = fase, true
			q.Contenido = []Elemento{{ID: "c1", Nombre: "Ofertas", Carpeta: true, Tamano: -1}, {ID: "f1", Nombre: "a.pdf", Tamano: 3}}
			pintar(t, q.Objeto(v))
		}
	}
}

func pintar(t *testing.T, o fyne.CanvasObject) {
	t.Helper()
	w := test.NewWindow(o)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1020, 744))
	w.Canvas().Capture()
	w.Close()
}

// TestLaMetaDeLaUnidadPasaDeLineaEnElMovil: lo que se puede hacer en una unidad
// (`sytue-meta block`, sin `truncate`) parte en varias líneas cuando no cabe, y la fila
// crece con ellas; a ancho de escritorio cabe en una.
//
// VISTO EN ROJO (2026-09-23, en el frontal): sin `MetaParte`, la fila mide lo mismo a
// 360 que a 1280 y la meta sale cortada con puntos suspensivos.
func TestLaMetaDeLaUnidadPasaDeLineaEnElMovil(t *testing.T) {
	ancho := float32(0)
	f := NuevaFilaPlana("Ventas")
	f.Meta = strings.Repeat("Puede ver, comentar y descargar lo que hay dentro ", 2)
	f.MetaParte, f.AnchoDe = true, func() float32 { return ancho }
	f.Botones = []BotonFila{{Texto: "Abrir"}}
	ancho = 1200
	escritorio := f.MinSize().Height
	ancho = 300
	movil := f.MinSize().Height
	if movil < escritorio+tema.TextoXS.Linea {
		t.Fatalf("a 300 la fila mide %v y a 1200 %v: la meta no pasa de línea", movil, escritorio)
	}
	w := test.NewWindow(f)
	defer w.Close()
	w.Resize(fyne.NewSize(300, movil))
	f.Resize(fyne.NewSize(300, movil))
	w.Canvas().Capture()
}

// Lo tirado en una unidad se puede ver y devolver, y se dice con qué nombre queda.
func TestLaPapeleraDeUnaUnidadDevuelveLoTirado(t *testing.T) {
	s := &servicioEquipos{}
	p := pantallaDePrueba(t, s.servidor(t))
	q := p.sec.equipos
	q.Abierta = &api.UnidadEquipo{ID: "u2", Name: "Legal", Role: api.RolGestionar}
	dp := p.abrirPapeleraDeEquipo()
	if dp == nil || len(dp.tirados) != 2 {
		t.Fatalf("la papelera no llega: %+v", dp)
	}
	for _, el := range dp.tirados {
		o := dp.fila(el, true, tema.Claro)
		o.Resize(fyne.NewSize(300, o.MinSize().Height))
		b := botonCon(o, p.tr.T("trash.restore", nil))
		if b == nil || b.Position().X+b.Size().Width > 300 || b.Position().X < 60 {
			t.Fatalf("«Restaurar» no cabe junto al nombre: %+v", b)
		}
		if !el.Carpeta {
			dp.restaurar(el)
		}
	}
	if len(dp.tirados) != 1 || !slices.Equal(s.escrituras, []string{"restaurado f9"}) {
		t.Errorf("quedan %d y al servicio llega %q", len(dp.tirados), s.escrituras)
	}
	if got := ultimoAviso(p).Titulo; got != p.tr.T("trash.restored", map[string]any{"name": "acta (2).txt"}) {
		t.Errorf("dice %q", got)
	}
}
