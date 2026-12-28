// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// servicioPlano da «Recientes» y «Favoritos» con cosas de carpetas distintas, y apunta lo
// que se cambia.
type servicioPlano struct {
	mu        sync.Mutex
	cambios   []string
	carpetas  map[string]string // dónde está cada fichero que se ha movido
	sinQuitar bool              // rechaza quitar la estrella
}

func (s *servicioPlano) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	s.carpetas = map[string]string{"f1": "actas", "f2": "fotos"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			cuerpo, _ := io.ReadAll(r.Body)
			s.mu.Lock()
			s.cambios = append(s.cambios, r.Method+" "+r.URL.Path+" "+string(cuerpo))
			var mover struct {
				A string `json:"new_folder_id"`
			}
			if json.Unmarshal(cuerpo, &mover) == nil && mover.A != "" {
				s.carpetas[path.Base(r.URL.Path)] = mover.A
			}
			s.mu.Unlock()
			if s.sinQuitar {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		switch r.URL.Path {
		case "/api/v1/folders/root":
			_, _ = io.WriteString(w, `{"id":"raiz","is_root":true}`)
		case "/api/v1/recent":
			_, _ = io.WriteString(w, `{"items":[{"id":"f1","name":"acta.odt","path":"/Actas/acta.odt","size_bytes":10},`+
				`{"id":"f2","name":"foto.png","path":"/Fotos/foto.png","size_bytes":10}]}`)
		case "/api/v1/favorites":
			_, _ = io.WriteString(w, `{"items":[{"id":"f1","name":"acta.odt","path":"/Actas/acta.odt"},{"id":"c1","name":"Actas","is_directory":true,"path":"/Actas"}]}`)
		case "/api/v1/files/f1", "/api/v1/files/f2":
			id := path.Base(r.URL.Path)
			s.mu.Lock()
			_, _ = io.WriteString(w, `{"id":"`+id+`","folder_id":"`+s.carpetas[id]+`"}`)
			s.mu.Unlock()
		default:
			_, _ = io.WriteString(w, `{"folders":[],"files":[{"id":"x","name":"de-la-carpeta.txt"}]}`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *servicioPlano) vistos() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cambios)
}

// pantallaPlana está en esa sección, cargada, pintada y con el teclado puesto.
func pantallaPlana(t *testing.T, s *servicioPlano, sec Seccion) (*Pantalla, *lienzoEspia) {
	t.Helper()
	p := pantallaDePrueba(t, s.servidor(t))
	p.dentro = true
	p.win.SetContent(p.Objeto())
	p.entrarEn(sec)
	p.cargadorDe(sec)()
	c := &lienzoEspia{Canvas: p.win.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	con := func(fn func(*Pantalla)) { fn(p) }
	EngancharAtajos(c, con, con)
	return p, c
}

// TestEnRecientesSeSeleccionaYSeTira: ⌘/Ctrl+A marca lo que se ve, la barra de la selección
// sale con sus acciones y Supr la manda a la papelera; el filtro por tipo filtra, y «u», «n» y
// «/», que necesitan una carpeta, no hacen nada.
//
// VISTO EN ROJO (27-12-2026) con `atajo` mirando solo «Mi unidad», y con las tres teclas fuera
// de `soloEnCarpeta`.
func TestEnRecientesSeSeleccionaYSeTira(t *testing.T) {
	s := &servicioPlano{}
	p, c := pantallaPlana(t, s, Recientes)
	if got := ids(p.explor.Visibles()); !slices.Equal(got, []string{"f1", "f2"}) {
		t.Fatalf("Recientes enseña %q", got)
	}
	for _, r := range "un" {
		if p.Atajo(r) || p.hayCapa() {
			t.Errorf("«%c» hace algo en Recientes, y ahí no hay carpeta", r)
		}
	}
	if p.Atajo('/') {
		t.Error("«/» busca en Recientes, que no tiene buscador")
	}
	p.filtrarPorTipo(FiltroImagenes)
	if got := ids(p.explor.Visibles()); !slices.Equal(got, []string{"f2"}) {
		t.Errorf("con «Imágenes» se ve %q", got)
	}
	p.filtrarPorTipo(FiltroTodo)

	marcarTodoCon(c)
	if n := p.explor.Marcados(); n != 2 {
		t.Fatalf("⌘A marca %d", n)
	}
	for _, k := range []string{"files.selection.move", "files.selection.download", "files.selection.trash"} {
		if !contieneTexto(p.raiz, p.tr.T(k, nil)) {
			t.Errorf("la barra de la selección no ofrece %q", p.tr.T(k, nil))
		}
	}
	if got := textos(p.accionesMasLote()); slices.Contains(got, p.tr.T("files.selection.newFolder", nil)) {
		t.Error("«Más» ofrece crear una carpeta con la selección, y no se sabría dónde")
	}
	pulsar(c, fyne.KeyEscape)
	if p.explor.Marcados() != 0 {
		t.Error("Esc no suelta la selección")
	}
	p.mandarAPapelera(p.explor.Visibles())
	if got := s.vistos(); len(got) != 2 || !strings.HasPrefix(got[0], "DELETE ") {
		t.Errorf("lo que se tira es %q", got)
	}
	if p.explor.Plana != Recientes || len(p.explor.Elementos) != 2 {
		t.Errorf("tras tirarlo no se vuelve a pedir Recientes: %+v", p.explor.Elementos)
	}
}

// TestLaCarpetaNoPisaRecientes: la carga de una carpeta que llega con «Recientes» delante —la
// del arranque, si se entra por un enlace— no lo tapa; y al volver a «Mi unidad» se ve la
// carpeta, sin lo de antes ni mientras carga.
//
// VISTO EN ROJO (27-12-2026) sin `esPlana` en `vigente`.
func TestLaCarpetaNoPisaRecientes(t *testing.T) {
	p, _ := pantallaPlana(t, &servicioPlano{}, Recientes)
	p.cargarCarpeta("")
	if got := ids(p.explor.Elementos); p.explor.Fase != Exito || !slices.Equal(got, []string{"f1", "f2"}) {
		t.Errorf("la carpeta pisa Recientes: fase %d, %q", p.explor.Fase, got)
	}
	p.explor.Seleccion["f1"] = true
	p.explor.Tipo = FiltroImagenes
	p.entrarEn(MiUnidad)
	if e := p.explor; e.Fase != Cargando || len(e.Elementos) != 0 || e.Marcados() != 0 || e.filtrando() {
		t.Errorf("al volver queda lo de Recientes: fase %d, %+v", e.Fase, e.Elementos)
	}
	p.cargadorDe(MiUnidad)()
	if got := ids(p.explor.Elementos); !slices.Equal(got, []string{"x"}) {
		t.Errorf("Mi unidad enseña %q", got)
	}
	// Y lo de Recientes que llega tarde tampoco pisa la carpeta.
	p.cargarRecientes()
	if got := ids(p.explor.Elementos); !slices.Equal(got, []string{"x"}) {
		t.Errorf("Recientes pisa la carpeta: %q", got)
	}
}

// TestQuitarLaEstrellaEnFavoritosRetiraLaFila: al momento, desde el «⋯» y desde la barra; y si
// el servicio no la acepta, la fila vuelve.
//
// VISTO EN ROJO (27-12-2026) sin quitar los elementos en `ponerFavoritos` y sin `recargarFavoritos`.
func TestQuitarLaEstrellaEnFavoritosRetiraLaFila(t *testing.T) {
	s := &servicioPlano{}
	p, _ := pantallaPlana(t, s, Favoritos)
	p.alternarFavorito(p.explor.Elementos[0], false)
	if got := ids(p.explor.Elementos); !slices.Equal(got, []string{"c1"}) || p.favoritos["f1"] {
		t.Fatalf("queda %q", got)
	}
	p.explor.Seleccion["c1"] = true
	p.favoritosLote()
	if e := p.explor; e.Fase != Vacia || len(e.Elementos) != 0 || e.Marcados() != 0 {
		t.Errorf("tras quitar la última: fase %d, %+v", e.Fase, e.Elementos)
	}
	if n := len(s.vistos()); n != 2 {
		t.Errorf("se mandan %d cambios", n)
	}
	s.sinQuitar = true
	p.cargarDestacados()
	p.alternarFavorito(p.explor.Elementos[0], false)
	if got := ids(p.explor.Elementos); !slices.Equal(got, []string{"f1", "c1"}) || !p.favoritos["f1"] {
		t.Errorf("rechazada, la lista se queda en %q", got)
	}
}

// TestMoverDesdeRecientesSePuedeDeshacer: el servicio no dice en qué carpeta está lo reciente;
// se pregunta antes de moverlo, y cada cosa vuelve a la suya.
//
// VISTO EN ROJO (27-12-2026) sin `dondeEsta` en `moverVarios`: el aviso no trae «Deshacer».
func TestMoverDesdeRecientesSePuedeDeshacer(t *testing.T) {
	s := &servicioPlano{}
	p, _ := pantallaPlana(t, s, Recientes)
	p.moverVarios(p.explor.Elementos, "destino", func(int) string { return "movido" })
	a := ultimoAviso(p)
	if a == nil || a.AlPulsarAccion == nil {
		t.Fatal("mover desde Recientes no se puede deshacer")
	}
	a.AlPulsarAccion()
	got := s.vistos()
	if len(got) != 4 || !strings.Contains(got[2]+got[3], `"actas"`) || !strings.Contains(got[2]+got[3], `"fotos"`) {
		t.Errorf("deshacer no devuelve cada cosa a su carpeta: %q", got)
	}
}

// TestActualizarVuelveAPedirLoQueSeMira: el botón de la cabecera y F5 traen lo que haya ahora;
// una pulsación con la carga en marcha no hace nada, sin red el botón está inerte, y con el
// dedo no sale (se tira de la lista).
//
// VISTO EN ROJO (27-12-2026) sin KeyF5 en `AtajoTecla`, sin `Inerte` y sin mirar el dedo.
func TestActualizarVuelveAPedirLoQueSeMira(t *testing.T) {
	for _, s := range []Seccion{MiUnidad, Recientes} {
		p, c := pantallaPlana(t, &servicioPlano{}, s)
		boton := func() (b *ui.Boton) {
			recorrer(p.raiz, func(o fyne.CanvasObject) {
				if x, ok := o.(*ui.Boton); ok && x.Texto == p.tr.T("files.refresh", nil) {
					b = x
				}
			})
			return b
		}
		llega := func() bool { return p.explor.Fase == Exito && len(p.explor.Elementos) > 0 }
		for _, pedir := range []func(){func() { test.Tap(boton()) }, func() { pulsar(c, fyne.KeyF5) }} {
			p.explor.Elementos = nil
			pedir()
			esperarQue(t, "lo que se vuelve a pedir", llega)
		}
		p.explor.Fase = Cargando
		if p.refrescar() {
			t.Errorf("sección %d: se pide otra vez con la carga en marcha", s)
		}
		p.explor.Fase, p.explor.Desconectado = Exito, true
		p.Repintar()
		if b := boton(); b == nil || !b.Inerte {
			t.Errorf("sección %d: sin red, «Actualizar» se puede pulsar", s)
		}
		raton := ui.TactilDePrueba(true)
		p.Repintar()
		if boton() != nil {
			t.Errorf("sección %d: con el dedo sale «Actualizar»", s)
		}
		raton()
	}
}

// TestAnteriorYSiguienteEnRecientes: la vista previa de algo reciente pasa a lo demás que se
// ve. Iba solo.
//
// VISTO EN ROJO (27-12-2026) con `pedirVista` sin lista en las secciones planas.
func TestAnteriorYSiguienteEnRecientes(t *testing.T) {
	p, _ := pantallaPlana(t, &servicioPlano{}, Recientes)
	vp := p.pedirVista(p.explor.Elementos[1])
	if vp == nil || len(vp.lista) != 2 || vp.i != 1 {
		t.Fatalf("no hay a dónde pasar: %+v", vp)
	}
}

// recientesDePrueba es «Recientes» con siete de hoy, dos de ayer y cuatro de antes.
func recientesDePrueba(t *testing.T, rejilla bool) *Explorador {
	t.Helper()
	e := NuevoExplorador(traductor(t))
	e.Plana, e.Rejilla, e.Fase, e.Ventana = Recientes, rejilla, Exito, 1280
	e.Ahora = time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	for i := range 13 {
		dias := 0
		if i >= 9 {
			dias = 60
		} else if i >= 7 {
			dias = 1
		}
		id := string(rune('a' + i))
		e.Elementos = append(e.Elementos, Elemento{ID: id, Nombre: id + ".txt", Modificado: e.Ahora.AddDate(0, 0, -dias).Add(-time.Minute)})
	}
	return e
}

// TestLasFilasDeRecientesCuentanSinLosRotulos: el rótulo va dentro de la primera fila de su
// tramo, así que el arrastre encuentra la fila de debajo del puntero y no la de al lado; y
// al filtrar, la que deja de ser primera pierde su alto.
//
// VISTO EN ROJO (27-12-2026) sin sumar los rótulos en `filaEnY`, y sin devolver el alto en
// `ajustarTramos`.
func TestLasFilasDeRecientesCuentanSinLosRotulos(t *testing.T) {
	e := recientesDePrueba(t, false)
	w := test.NewWindow(e.Objeto(tema.Claro))
	defer w.Close()
	w.Resize(fyne.NewSize(1020, 1200))
	fila := ui.AltoFilaDriveCon(e.filasLineas)
	for _, c := range []struct {
		y      float32
		quiero int
	}{
		{4, -1},
		{AltoRotuloTramo + 4, 0},
		{AltoRotuloTramo + 7*fila - 4, 6},
		{AltoRotuloTramo + 7*fila + 4, -1},
		{2*AltoRotuloTramo + 7*fila + 4, 7},
		{3*AltoRotuloTramo + 13*fila - 4, 12},
	} {
		if got := e.filaEnY(c.y); got != c.quiero {
			t.Errorf("a %v está la fila %d y quiero %d", c.y, got, c.quiero)
		}
	}
	// Al repintar la lista, los rótulos siguen donde estaban y no en la esquina de su fila.
	e.filas.Refresh()
	if _, y := dondeEmpiezaElRotulo(e, 0); y < ArribaRotuloTramo/2 {
		t.Errorf("tras repintar, el rótulo de la primera fila empieza a %v de arriba", y)
	}
	// El alto de verdad de la lista: trece filas, tres rótulos y la reserva del «+».
	alto := func(n, rotulos int) float32 { return float32(n)*fila + float32(rotulos)*AltoRotuloTramo }
	fin := func() float32 {
		e.filas.ScrollToBottom()
		defer e.filas.ScrollToTop()
		return e.filas.GetScrollOffset() + e.filas.Size().Height
	}
	e.filas.Resize(fyne.NewSize(900, 200))
	reserva := fin() - alto(13, 3)
	e.Elementos = e.Elementos[2:] // los tramos empiezan ahora en 0, 5 y 7
	w.SetContent(e.Objeto(tema.Claro))
	e.filas.Resize(fyne.NewSize(900, 200))
	casi(t, "la lista con los tramos corridos", fin(), alto(11, 3)+reserva)
}

// TestLaCuadriculaDeRecientesVaPorTramos: cada tramo empieza fila, debajo de su rótulo, y ↑ y ↓
// pasan de uno a otro por la misma columna.
//
// VISTO EN ROJO (27-12-2026) con `bloques` devolviendo uno solo.
func TestLaCuadriculaDeRecientesVaPorTramos(t *testing.T) {
	e := recientesDePrueba(t, true)
	w := test.NewWindow(e.Objeto(tema.Claro))
	defer w.Close()
	w.Resize(fyne.NewSize(1020, 1400))
	r := e.rejillaViva
	cols := r.rej.Columnas(*r.ancho)
	if cols != 5 || len(e.tarjetas) != 13 {
		t.Fatalf("%d columnas y %d tarjetas", cols, len(e.tarjetas))
	}
	y := func(i int) float32 { return e.tarjetas[i].objeto.Position().Y }
	x := func(i int) float32 { return e.tarjetas[i].objeto.Position().X }
	alto := e.tarjetas[0].objeto.Size().Height
	casi(t, "la primera de hoy", y(0), altoRotuloRejilla)
	casi(t, "la segunda fila de hoy", y(5), altoRotuloRejilla+alto+r.rej.Hueco)
	casi(t, "la primera de ayer", y(7), y(5)+alto+altoRotuloRejilla)
	casi(t, "la primera de ayer, a la izquierda", x(7), x(0))
	casi(t, "la primera de antes", y(9), y(7)+alto+altoRotuloRejilla)
	for _, c := range []struct {
		de     int
		tecla  fyne.KeyName
		quiero int
	}{
		{1, fyne.KeyDown, 6},
		{4, fyne.KeyDown, 6},
		{6, fyne.KeyDown, 8},
		{7, fyne.KeyDown, 9},
		{12, fyne.KeyDown, -1},
		{12, fyne.KeyUp, 8},
		{7, fyne.KeyUp, 5},
		{6, fyne.KeyUp, 1},
		{0, fyne.KeyUp, -1},
	} {
		if got := r.vecino(c.de, c.tecla); got != c.quiero {
			t.Errorf("de %d con %s se va a %d y quiero %d", c.de, c.tecla, got, c.quiero)
		}
	}
	// Con la ventana baja solo se montan las que se ven, y al bajar, las de abajo.
	w.Resize(fyne.NewSize(1020, 300))
	if len(e.tarjetas) == 13 {
		t.Error("con la ventana baja se montan todas")
	}
	if tp, ok := r.irA(12); !ok || tp.el.ID != "m" {
		t.Errorf("la última no se monta: %v %q", ok, tp.el.ID)
	}
}

// dondeEmpiezaElRotulo es dónde queda la primera letra del rótulo de una fila recién puesta.
func dondeEmpiezaElRotulo(e *Explorador, i int) (x, y float32) {
	o := e.filas.CreateItem()
	o.Resize(fyne.NewSize(900, AltoRotuloTramo+ui.AltoFilaDriveCon(e.filasLineas)))
	e.filas.UpdateItem(i, o)
	e.filas.UpdateItem(i, o) // la segunda vez mide lo mismo que la primera
	f := o.(*fyne.Container).Layout.(*filaConRotulo)
	letra := f.rotulo.Objects[0].(*fyne.Container).Objects[0]
	return letra.Position().X, letra.Position().Y
}
