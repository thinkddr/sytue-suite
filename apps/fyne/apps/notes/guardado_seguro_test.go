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
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// LO ESCRITO NO SE PIERDE AUNQUE LA RED SEA LENTA O FALLE. El servicio falso guarda varias
// notas con su versión, sustituye la nota entera en cada PUT —como el de verdad— y deja
// parar o hacer fallar una petición, que es cuando se cruzan dos escrituras.
type servidorDeNotas struct {
	mu     sync.Mutex
	notas  map[string]api.Note
	orden  []string
	puts   []string // «id:título:contenido» de cada PUT aceptado
	choque int      // cuántos PUT han recibido un 409
	// antes corre fuera del cerrojo con cada petición; el código que devuelva distinto de 0
	// es la respuesta.
	antes func(metodo, ruta string, cuerpo map[string]any) int
}

func (s *servidorDeNotas) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	crudo, _ := io.ReadAll(r.Body)
	var c map[string]any
	_ = json.Unmarshal(crudo, &c)
	ruta := strings.TrimPrefix(r.URL.Path, "/api/v1")
	s.mu.Lock()
	antes := s.antes
	s.mu.Unlock()
	if antes != nil {
		if codigo := antes(r.Method, ruta, c); codigo != 0 {
			w.WriteHeader(codigo)
			_, _ = io.WriteString(w, `{"error":{"code":"prueba"}}`)
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, esNota := strings.CutPrefix(ruta, "/notes/")
	switch {
	case r.Method == http.MethodGet && ruta == "/shared/notes":
		out := []map[string]any{}
		for _, id := range s.orden {
			crudo, _ := json.Marshal(s.notas[id])
			var m map[string]any
			_ = json.Unmarshal(crudo, &m)
			m["permission"], m["shared_by"] = "write", "ana"
			out = append(out, m)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"notes": out})
	case r.Method == http.MethodGet && (strings.HasSuffix(ruta, "/notes") || strings.HasSuffix(ruta, "/notes/page")):
		out := []api.Note{}
		for _, id := range s.orden {
			if n, ok := s.notas[id]; ok && strings.Contains(ruta, "/"+n.NotebookID+"/") {
				out = append(out, n)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"notes": out})
	case r.Method == http.MethodPut && esNota:
		n := s.notas[id]
		esperada, _ := time.Parse(time.RFC3339Nano, anyString(c["expected_updated_at"]))
		if !esperada.IsZero() && !esperada.Equal(n.UpdatedAt) {
			s.choque++
			w.WriteHeader(http.StatusConflict)
			_, _ = io.WriteString(w, `{"error":{"code":"note_edit_conflict"}}`)
			return
		}
		n.Title, n.Content, n.Pinned, n.Checked = anyString(c["title"]), anyString(c["content"]), c["pinned"] == true, c["checked"] == true
		n.UpdatedAt = n.UpdatedAt.Add(time.Second)
		s.notas[id] = n
		s.puts = append(s.puts, id+":"+n.Title+":"+n.Content)
		_ = json.NewEncoder(w).Encode(n)
	case r.Method == http.MethodPost && strings.HasSuffix(ruta, "/notes"):
		n := api.Note{ID: "nueva", NotebookID: strings.Split(ruta, "/")[2], Kind: anyString(c["kind"]), Title: anyString(c["title"]), Content: anyString(c["content"]), UpdatedAt: v0}
		s.notas[n.ID] = n
		s.orden = append(s.orden, n.ID)
		_ = json.NewEncoder(w).Encode(n)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *servidorDeNotas) nota(id string) api.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.notas[id]
}

func (s *servidorDeNotas) alPedir(f func(metodo, ruta string, cuerpo map[string]any) int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.antes = f
}

func (s *servidorDeNotas) choques() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.choque
}

func notaDe(id, titulo, contenido string) api.Note {
	return api.Note{ID: id, NotebookID: "c1", Kind: "text", Title: titulo, Content: contenido, UpdatedAt: v0}
}

// pantallaDeNotas monta la pantalla con esas notas ya leídas y el servicio con las mismas.
func pantallaDeNotas(t *testing.T, notas ...api.Note) (*Pantalla, *servidorDeNotas) {
	t.Helper()
	falso := &servidorDeNotas{notas: map[string]api.Note{}}
	for _, n := range notas {
		falso.notas[n.ID] = n
		falso.orden = append(falso.orden, n.ID)
	}
	srv := httptest.NewServer(falso)
	t.Cleanup(srv.Close)
	w := test.NewTempWindow(t, nil)
	p := NuevaPantalla(trInterno(t), "es", api.NewNotes(srv.URL, nil, nil), nil, w)
	w.SetContent(p.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	c1 := DeCuaderno(api.Notebook{ID: "c1", Title: "Mudanza", NoteCount: len(notas)})
	c2 := DeCuaderno(api.Notebook{ID: "c2", Title: "Trabajo"})
	p.cuadernos, p.activo = []Cuaderno{c1, c2}, c1
	p.notas, p.lienzo.Fase = DeNotas(notas), Exito
	return p, falso
}

// parar deja la primera petición que case esperando a que se llame a soltar.
func parar(falso *servidorDeNotas, casa func(metodo, ruta string, c map[string]any) bool, codigo int) (llegada <-chan struct{}, soltar func()) {
	llega, sigue := make(chan struct{}), make(chan struct{})
	var una sync.Once
	falso.alPedir(func(m, r string, c map[string]any) int {
		salida := 0
		if casa(m, r, c) {
			una.Do(func() { close(llega); <-sigue; salida = codigo })
		}
		return salida
	})
	return llega, sync.OnceFunc(func() { close(sigue) })
}

// recoger espera lo que llegue por el canal sin dejar parada la cola de la interfaz.
func recoger[T any](t *testing.T, c <-chan T) (v T) {
	t.Helper()
	esperar(t, func() bool {
		select {
		case v = <-c:
			return true
		default:
			return false
		}
	})
	return v
}

func esPut(id string) func(string, string, map[string]any) bool {
	return func(m, r string, _ map[string]any) bool { return m == http.MethodPut && r == "/notes/"+id }
}

// Poner el título y seguir escribiendo antes de que vuelva el guardado es lo que hace
// cualquiera con una nota nueva: el segundo guardado no puede devolver el título de antes.
func TestDosCambiosSeguidosDeLaMismaNotaSeQuedanLosDos(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "", "<p>hola</p>"))
	llega, soltar := parar(falso, esPut("n1"), 0)
	defer soltar()
	titulo, texto := "Mudanza", "<p>hola mundo</p>"
	hecho := make(chan error, 2)
	go func() { hecho <- p.editar("n1", Parche{Titulo: &titulo}, true) }()
	recoger(t, llega)
	go func() { hecho <- p.editar("n1", Parche{Contenido: &texto}, true) }()
	esperar(t, func() bool { n, _ := p.nota("n1"); return n.Contenido == texto })
	soltar()
	for range 2 {
		if err := recoger(t, hecho); err != nil {
			t.Fatal(err)
		}
	}
	if n := falso.nota("n1"); n.Title != titulo || n.Content != texto {
		t.Fatalf("en el servicio ha quedado %q / %q", n.Title, n.Content)
	}
	if n, _ := p.nota("n1"); n.Titulo != titulo || n.Contenido != texto {
		t.Fatalf("en pantalla ha quedado %q / %q", n.Titulo, n.Contenido)
	}
}

// Lo mismo con el editor abierto y un borrador en el equipo, que lleva la nota entera.
func TestElAutoguardadoNoDeshaceUnTituloQueVaDeCamino(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "", "<p>hola</p>"))
	p.Almacen, p.Yo = almacenDePrueba(t), func() string { return "ada" }
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	llega, soltar := parar(falso, esPut("n1"), 0)
	defer soltar()
	titulo := "Mudanza"
	hecho := make(chan error, 1)
	go func() { hecho <- p.editar("n1", Parche{Titulo: &titulo}, true) }()
	recoger(t, llega)
	teclear(p.edicion.editor.zona, " mundo")
	p.guardarEdicion(p.edicion)
	soltar()
	if err := recoger(t, hecho); err != nil {
		t.Fatal(err)
	}
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>hola mundo</p>" })
	if got := falso.nota("n1").Title; got != titulo {
		t.Fatalf("el autoguardado ha dejado el título en %q", got)
	}
}

// Un guardado que falla solo devuelve SU nota a como estaba.
func TestUnFalloNoDeshaceLoDeLasDemasNotas(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Uno", ""), notaDe("n2", "Dos", ""), notaDe("n3", "Tres", ""))
	for nombre, f := range map[string]func() error{
		"editar": func() error { return p.editar("n1", Parche{Fijada: new(true)}, true) },
		"borrar": func() error { return p.borrar("n1", true) },
	} {
		t.Run(nombre, func(t *testing.T) {
			llega, soltar := parar(falso, func(_, r string, _ map[string]any) bool { return r == "/notes/n1" }, http.StatusInternalServerError)
			defer soltar()
			hecho := make(chan error, 1)
			go func() { hecho <- f() }()
			recoger(t, llega)
			titulo := "Dos, " + nombre
			if err := p.editar("n2", Parche{Titulo: &titulo}, true); err != nil {
				t.Fatal(err)
			}
			soltar()
			if err := recoger(t, hecho); err == nil {
				t.Fatal("un 500 tiene que llegar como error")
			}
			fyne.DoAndWait(func() {}) // lo que el fallo ha dejado en la cola de la interfaz
			if got := ids(p.notas); got != "n1,n2,n3" {
				t.Errorf("quedan las notas %s", got)
			}
			if n, _ := p.nota("n2"); n.Titulo != titulo {
				t.Errorf("el fallo de n1 ha devuelto n2 a %q", n.Titulo)
			}
		})
	}
}

// «Ver la otra» descarta lo de aquí: tampoco puede volver del borrador del equipo.
func TestVerLaOtraDescartaElBorradorDelEquipo(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	p.Almacen, p.Yo = almacenDePrueba(t), func() string { return "ada" }
	otra := notaDe("n1", "Compra", "<p>pan</p>")
	otra.UpdatedAt = v0.Add(time.Minute)
	falso.mu.Lock()
	falso.notas["n1"] = otra
	falso.mu.Unlock()
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	p.guardarEdicion(p.edicion)
	esperar(t, func() bool { return p.conflicto != nil })
	p.adoptarLaOtra(p.conflicto)
	filas, err := p.Almacen.List(p.claveAlmacen(), espacioBorradores)
	if err != nil || len(filas) != 0 {
		t.Fatalf("queda el borrador de lo descartado: %d, %v", len(filas), err)
	}
	n, _ = p.nota("n1")
	p.abrirEditor(n)
	if got := p.edicion.editor.HTML(); got != "<p>pan</p>" {
		t.Fatalf("al volver a abrirla sale lo descartado: %q", got)
	}
}

// La ronda que vacía lo pendiente cada 30 s puede tocar mientras se escribe: no choca con
// el autoguardado de la misma nota.
func TestLaRondaDePendientesNoChocaConLoQueSeEscribe(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	p.Almacen, p.Yo = almacenDePrueba(t), func() string { return "ada" }
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y")
	p.vaciar()
	teclear(p.edicion.editor.zona, " miel")
	p.guardarEdicion(p.edicion)
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" || p.conflicto != nil })
	if p.conflicto != nil || falso.choques() != 0 {
		t.Fatalf("la nota choca consigo misma: conflicto %v, %d rechazos", p.conflicto != nil, falso.choques())
	}
}

// Un borrador que el servicio rechaza no para los demás.
func TestUnBorradorRechazadoNoParaLosDemas(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Uno", ""), notaDe("n2", "Dos", ""))
	p.Almacen, p.Yo = almacenDePrueba(t), func() string { return "ada" }
	for _, id := range []string{"n1", "n2"} {
		html := "<p>de " + id + "</p>"
		d := borradorEdicion{Version: 2, NoteID: id, NotebookID: "c1", Revision: "r-" + id, FromInput: true, Input: api.NoteInput{Kind: "text", Content: html}, ExpectedUpdatedAt: v0}
		if err := p.escribirEdicion(t.Context(), prefijoEdicion+id, d); err != nil {
			t.Fatal(err)
		}
	}
	// Rechaza siempre el primero que salga: la nota se borró, o ya no se puede escribir.
	malo := ""
	falso.alPedir(func(m, r string, _ map[string]any) int {
		if malo == "" && m == http.MethodPut {
			malo = r
		}
		if m == http.MethodPut && r == malo {
			return http.StatusNotFound
		}
		return 0
	})
	p.vaciar()
	for _, id := range []string{"n1", "n2"} {
		if got := falso.nota(id).Content; "/notes/"+id != malo && got != "<p>de "+id+"</p>" {
			t.Errorf("rechazado %s, %s se ha quedado en %q", malo, id, got)
		}
	}
}

// «Guardar las dos» no suelta lo de aquí hasta que la copia existe.
func TestGuardarLasDosNoPierdeLaMiaSiLaCopiaFalla(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	otra := notaDe("n1", "Compra", "<p>pan</p>")
	otra.UpdatedAt = v0.Add(time.Minute)
	falso.mu.Lock()
	falso.notas["n1"] = otra
	falso.mu.Unlock()
	mia := "<p>leche y miel</p>"
	if err := p.editar("n1", Parche{Contenido: &mia}, true); err != nil || p.conflicto == nil {
		t.Fatalf("no se ha preguntado: %v", err)
	}
	falso.alPedir(func(m, _ string, _ map[string]any) int {
		if m == http.MethodPost {
			return http.StatusInternalServerError
		}
		return 0
	})
	p.guardarLasDos(p.conflicto, func() {})
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	if n, _ := p.nota("n1"); n.Contenido != mia || p.conflicto == nil {
		t.Fatalf("la copia no ha salido y lo de aquí ya no está: %q (conflicto abierto: %v)", n.Contenido, p.conflicto != nil)
	}
}

// Volver a pedir las notas y que falle no quita las que se veían.
func TestRecargarSinExitoNoVaciaElCuaderno(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Uno", ""), notaDe("n2", "Dos", ""))
	falso.alPedir(func(string, string, map[string]any) int { return http.StatusBadGateway })
	p.cargarNotas(p.activo)
	if got := ids(p.notas); got != "n1,n2" {
		t.Fatalf("tras una recarga fallida quedan %q", got)
	}
}

// Cerrar la ventana o mandar la app al fondo con algo recién escrito lo guarda antes,
// también donde no hay borradores en el equipo.
func TestCerrarConAlgoRecienEscritoLoGuarda(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	cerrada := false
	var cerrar func()
	cerrar = func() { cerrada = p.AntesDeCerrar(cerrar) }
	cerrar()
	if cerrada {
		t.Fatal("la ventana se cierra sin esperar a lo que se acaba de escribir")
	}
	esperar(t, func() bool { return cerrada })
	p.Cerrar()
	if err := p.Join(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := falso.nota("n1").Content; got != "<p>leche y miel</p>" {
		t.Fatalf("en el servicio queda %q; los PUT han sido %v", got, slices.Clone(falso.puts))
	}
}

// Ir a un resultado de otro cuaderno con una edición que no se puede soltar no mueve la
// selección a una nota que no está aquí.
func TestUnResultadoNoSaltaSiElEditorNoSePuedeCerrar(t *testing.T) {
	p, _ := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	p.edicion.bloqueoBorrador = true // lo escrito no ha llegado a su diario
	p.abrirResultado(api.NoteHit{ID: "x9", NotebookID: "c2"})
	if p.activo.ID != "c1" || p.lienzo.Seleccionada != "n1" {
		t.Fatalf("cuaderno %q con la nota %q elegida", p.activo.ID, p.lienzo.Seleccionada)
	}
}

// Pasar a otro cuaderno justo después de escribir cierra el editor y se lleva las notas de
// la pantalla: lo escrito tiene que haber salido ya hacia el suyo.
func TestCambiarDeCuadernoConAlgoRecienEscritoLoGuarda(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	p.abrirCuaderno(p.cuadernos[1])
	esperar(t, func() bool { return p.cuadernoLeido == "c2" })
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" })
}

// Si se va la red a mitad de escribir, lo escrito sigue en la nota y sale al volver.
func TestLoEscritoSinRedSigueEnLaNotaYSaleAlVolver(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	falso.alPedir(func(string, string, map[string]any) int { return http.StatusBadGateway })
	teclear(p.edicion.editor.zona, " y miel")
	p.cerrarEditor()
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	quiero := "<p>leche y miel</p>"
	if n, _ := p.nota("n1"); n.Contenido != quiero {
		t.Fatalf("«tu texto sigue aquí», dice el aviso, y la nota tiene %q", n.Contenido)
	}
	falso.alPedir(nil)
	// Releer el cuaderno no lo pierde, y lo vuelve a mandar.
	p.cargarNotas(p.activo)
	esperar(t, func() bool { return falso.nota("n1").Content == quiero })
	if n, _ := p.nota("n1"); n.Contenido != quiero {
		t.Fatalf("tras releer queda %q", n.Contenido)
	}
}

// Una respuesta que se pierde por el camino no hace que la nota choque consigo misma.
func TestUnaRespuestaPerdidaNoAbreUnConflictoConUnoMismo(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	var una sync.Once
	falso.alPedir(func(m, _ string, c map[string]any) int {
		codigo := 0
		if m == http.MethodPut {
			una.Do(func() { // se guarda, y la respuesta no llega
				falso.mu.Lock()
				n := falso.notas["n1"]
				n.Content, n.UpdatedAt = anyString(c["content"]), n.UpdatedAt.Add(time.Second)
				falso.notas["n1"] = n
				falso.mu.Unlock()
				codigo = http.StatusGatewayTimeout
			})
		}
		return codigo
	})
	uno, dos := "<p>leche y</p>", "<p>leche y miel</p>"
	if err := p.editar("n1", Parche{Contenido: &uno}, true); err == nil {
		t.Fatal("la primera no ha contestado")
	}
	if err := p.editar("n1", Parche{Contenido: &dos}, true); err != nil || p.conflicto != nil {
		t.Fatalf("error %v, conflicto abierto: %v", err, p.conflicto != nil)
	}
	if got := falso.nota("n1").Content; got != dos {
		t.Fatalf("queda %q", got)
	}
}

// Irse al fondo guarda ya lo que se está escribiendo, también el título, y no cierra nada.
func TestAlFondoSeGuardaLoQueSeEscribe(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"), notaDe("n2", "Otra", ""))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	p.GuardarYa()
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" })
	if p.edicion == nil {
		t.Error("el editor se ha cerrado")
	}
	p.cerrarEditor()
	n, _ = p.nota("n2")
	p.renombrar(n)
	p.lienzo.CampoTitulo.SeleccionarTodo()
	for _, r := range "Recados" {
		p.lienzo.CampoTitulo.Editor().TypedRune(r)
	}
	p.GuardarYa()
	esperar(t, func() bool { return falso.nota("n2").Title == "Recados" })
}

// Con el servicio caído, cerrar avisa y deja la ventana; cerrar otra vez cierra.
func TestCerrarSinPoderGuardarAvisaYLaSegundaCierra(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	falso.alPedir(func(string, string, map[string]any) int { return http.StatusBadGateway })
	teclear(p.edicion.editor.zona, " y miel")
	if p.AntesDeCerrar(func() { t.Error("se cierra sola sin haber guardado") }) {
		t.Fatal("se cierra con algo sin guardar")
	}
	esperar(t, func() bool { return p.AntesDeCerrar(nil) })
	if len(p.avisos.Avisos()) == 0 {
		t.Error("no se ha dicho que no se ha podido guardar")
	}
}

// Lo que se manda antes de la pausa —al cerrar, al irse la app al fondo— no lo vuelve a mandar el
// autoguardado que quedara armado.
//
// VISTO EN ROJO: fallaba el primero y, al vencer la pausa, salía otro.
func TestMandarYaDesarmaElAutoguardado(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	falso.alPedir(func(string, string, map[string]any) int { return http.StatusBadGateway })
	teclear(p.edicion.editor.zona, "s")
	pausa := time.Now().Add(EsperaDeAutoguardado(p.edicion.sucioDesde, time.Now()) + 300*time.Millisecond)
	p.GuardarYa()
	apuntes := p.apuntes
	esperar(t, func() bool { return time.Now().After(pausa) })
	if p.apuntes != apuntes {
		t.Errorf("el autoguardado lo ha mandado %d veces más", p.apuntes-apuntes)
	}
}

// Con el texto en el diario del equipo se puede cerrar aunque el servicio no conteste: sale al
// volver. Y no se queda preguntándose a sí misma.
func TestCerrarConElTextoEnElDiarioCierra(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	p.Almacen, p.Yo = almacenDePrueba(t), func() string { return "ada" }
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	falso.alPedir(func(string, string, map[string]any) int { return http.StatusBadGateway })
	teclear(p.edicion.editor.zona, " y miel")
	veces, cerrada := 0, false
	var cerrar func()
	cerrar = func() { veces++; cerrada = p.AntesDeCerrar(cerrar) }
	cerrar()
	esperar(t, func() bool { return cerrada })
	if veces != 2 {
		t.Errorf("el gesto de cerrar se ha repetido %d veces", veces)
	}
	filas, err := p.Almacen.List(p.claveAlmacen(), espacioBorradores)
	if err != nil || len(filas) != 1 {
		t.Fatalf("en el diario hay %d borradores (%v)", len(filas), err)
	}
}

// Borrar una nota recién escrita la manda a la papelera con lo último: el borrado espera su
// turno, y restaurarla no devuelve la de antes.
func TestBorrarUnaNotaRecienEscritaSeLlevaLoUltimo(t *testing.T) {
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	orden := make(chan string, 4)
	falso.alPedir(func(metodo, ruta string, _ map[string]any) int {
		if ruta == "/notes/n1" {
			orden <- metodo
		}
		return 0
	})
	hecho := make(chan error, 1)
	go func() { hecho <- p.borrar("n1", true) }()
	if err := recoger(t, hecho); err != nil {
		t.Fatal(err)
	}
	if a, b := <-orden, <-orden; a != http.MethodPut || b != http.MethodDelete {
		t.Fatalf("han salido %s y %s", a, b)
	}
	if got := falso.nota("n1").Content; got != "<p>leche y miel</p>" {
		t.Fatalf("a la papelera va con %q", got)
	}
}

// compartidaConEdicion es «Compartido conmigo» con la nota n1 de otra persona abierta.
func compartidaConEdicion(t *testing.T) (*Pantalla, *servidorDeNotas) {
	t.Helper()
	p, falso := pantallaDeNotas(t, notaDe("n1", "Compra", "<p>leche</p>"))
	p.irA(VistaCompartidas)
	p.cargarCompartidas()
	p.abrirCompartida("n1")
	p.vistaCompartidas(p.variante())
	return p, falso
}

func editarCompartida(t *testing.T, p *Pantalla, texto string) {
	t.Helper()
	nc, ok := p.compartida("n1")
	if !ok {
		t.Fatal("la nota compartida no está")
	}
	p.abrirEditorCompartida(p.deNota(p.vistaCompartida(nc.Note)))
	teclear(p.edicion.editor.zona, texto)
}

// En una nota que me han compartido, dos guardados seguidos no chocan entre sí. VISTO EN ROJO:
// el segundo salía con la versión de antes del primero y se perdía con un 409.
func TestUnaCompartidaNoChocaConsigoMisma(t *testing.T) {
	p, falso := compartidaConEdicion(t)
	llega, soltar := parar(falso, esPut("n1"), 0)
	defer soltar()
	editarCompartida(t, p, " y")
	p.guardarEdicion(p.edicion)
	recoger(t, llega)
	teclear(p.edicion.editor.zona, " miel")
	p.cerrarEditor()
	soltar()
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" })
	esperar(t, func() bool { return len(p.comp.pendientes) == 0 })
	if falso.choques() != 0 || len(p.avisos.Avisos()) != 0 {
		t.Fatalf("%d choques y %d avisos", falso.choques(), len(p.avisos.Avisos()))
	}
}

// Y si no llega, lo escrito sigue en ella y se puede reintentar.
func TestUnaCompartidaQueNoSeGuardaConservaLoEscrito(t *testing.T) {
	p, falso := compartidaConEdicion(t)
	falso.alPedir(func(metodo, _ string, _ map[string]any) int {
		if metodo == http.MethodPut {
			return http.StatusBadGateway
		}
		return 0
	})
	editarCompartida(t, p, " y miel")
	p.cerrarEditor()
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	nc, _ := p.compartida("n1")
	if got := p.vistaCompartida(nc.Note).Content; got != "<p>leche y miel</p>" {
		t.Fatalf("en pantalla queda %q", got)
	}
	falso.alPedir(nil)
	p.avisos.Avisos()[0].AlPulsarAccion()
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" })
}

// Si su dueño la cambia mientras escribo, se pregunta como en las mías.
func TestUnaCompartidaCambiadaPorSuDuenoPregunta(t *testing.T) {
	p, falso := compartidaConEdicion(t)
	falso.mu.Lock()
	n := falso.notas["n1"]
	n.Content, n.UpdatedAt = "<p>pan</p>", n.UpdatedAt.Add(time.Hour)
	falso.notas["n1"] = n
	falso.mu.Unlock()
	editarCompartida(t, p, " y miel")
	p.cerrarEditor()
	esperar(t, func() bool { return p.conflicto != nil })
	c := p.conflicto
	p.iniciar(func() { p.quedarmeConLaMia(c, func() {}) })
	esperar(t, func() bool { return falso.nota("n1").Content == "<p>leche y miel</p>" })
	esperar(t, func() bool { return p.conflicto == nil && len(p.comp.pendientes) == 0 })
}
