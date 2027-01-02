// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// seVe dice si ese texto se pinta dentro de `o`: lo que cuelga de algo escondido no cuenta.
func seVe(o fyne.CanvasObject, texto string) bool {
	if o == nil || !o.Visible() {
		return false
	}
	var dentro []fyne.CanvasObject
	switch x := o.(type) {
	case *canvas.Text:
		return x.Text == texto
	case *fyne.Container:
		dentro = x.Objects
	case *container.Scroll:
		dentro = []fyne.CanvasObject{x.Content}
	case fyne.Widget:
		dentro = test.WidgetRenderer(x).Objects()
	}
	return slices.ContainsFunc(dentro, func(h fyne.CanvasObject) bool { return seVe(h, texto) })
}

// TestDiasRapidos: el lunes que viene es mañana en domingo y dentro de siete días en lunes, y
// «En 3 horas» sube a los cinco minutos siguientes.
func TestDiasRapidos(t *testing.T) {
	dia := func(d int) time.Time { return time.Date(2026, 11, d, 23, 58, 10, 0, time.Local) } // el 1 es domingo
	for _, c := range []struct {
		cual   string
		de, a  int
		quiere time.Weekday
	}{
		{"lunes", 1, 2, time.Monday},
		{"lunes", 2, 9, time.Monday},
		{"lunes", 7, 9, time.Monday},
		{"lunes", 3, 9, time.Monday},
		{"manana", 3, 4, time.Wednesday},
		{"semana", 3, 10, time.Tuesday},
	} {
		if got := diaRapido(c.cual, dia(c.de)); got.Day() != c.a || got.Weekday() != c.quiere {
			t.Errorf("%s desde el %d da el %d (%v)", c.cual, c.de, got.Day(), got.Weekday())
		}
	}
	if got := enTresHoras(dia(3)); got.Format("2 15:04:05") != "4 03:00:00" {
		t.Errorf("tres horas después de las 23:58:10 es %v", got)
	}
	if got := enTresHoras(time.Date(2026, 11, 3, 10, 5, 0, 0, time.Local)); got.Format("15:04") != "13:05" {
		t.Errorf("en punto no se redondea: %v", got)
	}
}

// TestUnRecordatorioEnElPasado: solo si no se repite; el «Todo el día» de hoy todavía vale.
func TestUnRecordatorioEnElPasado(t *testing.T) {
	ahora := time.Date(2026, 11, 3, 12, 0, 0, 0, time.Local)
	for _, c := range []struct {
		cuando time.Time
		todo   bool
		rep    string
		tarde  bool
	}{
		{ahora.Add(-time.Minute), false, "none", true},
		{ahora, false, "none", true},
		{ahora.Add(time.Minute), false, "none", false},
		{ahora.Add(-3 * time.Hour), true, "none", false},
		{ahora.AddDate(0, 0, -1), true, "none", true},
		{ahora.AddDate(0, 0, -9), false, "weekly", false},
	} {
		if got := esTarde(c.cuando, c.todo, c.rep, ahora); got != c.tarde {
			t.Errorf("%v todo el día=%v rep=%s: %v", c.cuando, c.todo, c.rep, got)
		}
	}
	p, falso, w := conVentana(t, 1280, 800, nil, notaTexto("a", "Llamar", ""))
	p.dialogoRecordatorio(p.notas[0])
	entradaCon(w, "").PonerTexto(ui.EscribirFecha(time.Now().AddDate(0, 0, -2)))
	pulsarRotulo(t, w, p.tr.T("common.save", nil))
	if !seVe(w.Canvas().Overlays().Top(), p.tr.T("reminder.past", nil)) || slices.Contains(falso.rutas(), "PUT /notes/a/reminder") {
		t.Fatalf("un momento pasado se ha enviado o no se dice: %v", falso.rutas())
	}
}

// TestLasEtiquetasSeDeshacen: vuelve el estado que tenía de ESA etiqueta, y las demás no se
// tocan. VISTO EN ROJO (2026-12-24) deshaciendo con el estado nuevo.
func TestLasEtiquetasSeDeshacen(t *testing.T) {
	n := notaTexto("a", "Lista", "")
	n.States = []api.NoteState{{TagID: "t1", StateID: "s1", Name: "Alta"}, {TagID: "t2", StateID: "z", Name: "Casa"}}
	p, falso := pantallaConServicio(t, nil, n)
	p.etiquetas = []api.Tag{{ID: "t1", Name: "Prioridad", States: []api.TagState{{ID: "s1", Name: "Alta"}, {ID: "s2", Name: "Baja"}}}}
	p.marcarEstado("a", "t1", "s2")
	if got := p.hist.SiguienteDeshacer(); got != p.tr.T("history.tag", nil) {
		t.Fatalf("«Deshacer» ofrece %q", got)
	}
	antes := len(falso.rutas())
	deshacerFuera(t, p)
	var escritas []peticion
	falso.mu.Lock()
	for _, x := range falso.vistas[antes:] {
		if x.metodo != "GET" {
			escritas = append(escritas, x)
		}
	}
	falso.mu.Unlock()
	if len(escritas) != 1 || !strings.Contains(fmt.Sprint(escritas[0]), "s1") {
		t.Fatalf("deshacer escribe %v", escritas)
	}
}

// TestPulsarUnaEtiquetaFiltra y volverla a pulsar quita el filtro; el «…» dice qué filtra y la
// barra, cuántas quedan.
func TestPulsarUnaEtiquetaFiltra(t *testing.T) {
	n := notaTexto("a", "Lista", "")
	n.States = []api.NoteState{{TagID: "t1", StateID: "s1", Name: "Alta"}}
	p, _, w := conVentana(t, 1280, 800, nil, n, notaTexto("b", "Otra", ""))
	p.etiquetas = []api.Tag{{ID: "t1", Name: "Prioridad", States: []api.TagState{{ID: "s1", Name: "Alta"}}}}
	p.Repintar()
	filtrar := p.tr.T("tags.filterBy", nil) + ": Alta"
	insignia := func() *Opcion {
		var o *Opcion
		recorrerInterno(w.Content(), func(x fyne.CanvasObject) {
			if b, ok := x.(*Opcion); ok && b.Rotulo == filtrar {
				o = b
			}
		})
		return o
	}
	if insignia() == nil {
		t.Fatal("la insignia no se puede pulsar")
	}
	insignia().AlPulsar()
	cuantas := p.tr.T("filter.shown", i18n.Vars{"count": 1, "total": 2})
	if p.filtroEstado != "s1" || !slices.Contains(textosInternos(w.Content()), cuantas) {
		t.Fatalf("filtra por %q y pinta %q", p.filtroEstado, textosInternos(w.Content()))
	}
	conNombre := false
	recorrerInterno(w.Content(), func(x fyne.CanvasObject) {
		if b, ok := x.(*ui.BotonIcono); ok && strings.HasSuffix(b.Rotulo, filtrar) {
			conNombre = true
		}
	})
	if !conNombre {
		t.Error("el «…» no dice por qué estado se filtra")
	}
	insignia().AlPulsar()
	if p.filtroEstado != "" {
		t.Fatal("pulsarla otra vez no quita el filtro")
	}
	p.activo.Crudo.ReadOnly = true
	p.Repintar()
	if insignia() != nil {
		t.Error("en un cuaderno publicado la insignia sigue siendo un botón")
	}
}

// TestEscapeCierraElFiltro: lo vacía, lo cierra y deja el foco en la lupa.
func TestEscapeCierraElFiltro(t *testing.T) {
	p, _, w := conVentana(t, 1280, 800, nil, notaTexto("a", "Lista", ""), notaTexto("b", "Otra", ""))
	p.barra.AlAbrirFiltro()
	c := p.barra.campoFiltro()
	c.PonerTexto("lis")
	p.filtro = "lis"
	p.Repintar()
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.filtro != "" || p.barra.Filtrando || c.Texto() != "" {
		t.Fatalf("tras Escape: %q, abierto %v", p.filtro, p.barra.Filtrando)
	}
	if w.Canvas().Focused() != fyne.Focusable(p.barra.lupa) {
		t.Fatalf("el foco queda en %T", w.Canvas().Focused())
	}
}

// TestAlVolverSigueDondeEstaba: el cuaderno se abre por donde se dejó; con una nota concreta a
// la que ir, no.
func TestAlVolverSigueDondeEstaba(t *testing.T) {
	ns, js := make([]api.Note, 40), make([]string, 40)
	for i := range ns {
		id := fmt.Sprint("n", i)
		ns[i] = notaTexto(id, "Nota "+id, "<p>Texto</p>")
		js[i] = `{"id":"` + id + `","notebook_id":"c1","kind":"text","title":"Nota ` + id + `","content":"<p>Texto</p>"}`
	}
	p, _, _ := conVentana(t, 1280, 700, map[string]string{
		"GET /notebooks/c1/notes": `{"notes":[` + strings.Join(js, ",") + `]}`, "GET /notebooks/c2/notes": `{"notes":[]}`,
	}, ns...)
	p.desplazador.ScrollToOffset(fyne.NewPos(0, 400))
	c1, c2 := p.cuadernos[0], p.cuadernos[1]
	p.abrirCuaderno(c2)
	if p.desplazador.Offset.Y != 0 {
		t.Fatalf("el otro cuaderno empieza en %v", p.desplazador.Offset.Y)
	}
	esperar(t, func() bool { return p.cuadernoLeido == "c2" })
	p.abrirCuaderno(c1)
	esperar(t, func() bool { return p.cuadernoLeido == "c1" })
	if p.desplazador.Offset.Y != 400 {
		t.Fatalf("al volver está en %v", p.desplazador.Offset.Y)
	}
	p.abrirCuaderno(c2)
	esperar(t, func() bool { return p.cuadernoLeido == "c2" })
	p.abrirResultado(api.NoteHit{ID: "n1", NotebookID: "c1"})
	esperar(t, func() bool { return p.cuadernoLeido == "c1" })
	if p.desplazador.Offset.Y == 400 {
		t.Fatal("llegar a una nota concreta tiene que ganar")
	}
}

// TestQuitarUnAdjuntoYDevolverlo: vuelve a su sitio de la lista aunque haya otros nuevos.
// VISTO EN ROJO (2026-12-24) devolviéndolo siempre al final.
func TestQuitarUnAdjuntoYDevolverlo(t *testing.T) {
	n := notaTexto("a", "Obra", "")
	n.Data = []byte(`{"attachments":[{"id":"f1","name":"uno.pdf"},{"id":"f2","name":"dos.pdf"},{"id":"f3","name":"tres.pdf"}]}`)
	p, _, _ := conVentana(t, 1280, 800, nil, n)
	nombres := func() string {
		out := make([]string, len(p.notas[0].Adjuntos))
		for i, a := range p.notas[0].Adjuntos {
			out[i] = a.Name
		}
		return strings.Join(out, " ")
	}
	p.quitarAdjunto(p.notas[0], p.notas[0].Adjuntos[1])
	esperar(t, func() bool { return nombres() == "uno.pdf tres.pdf" && p.hist.SiguienteDeshacer() != "" })
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	if a := ultimoAviso(t, p); a.Titulo != p.tr.T("note.attachmentRemoved", i18n.Vars{"name": "dos.pdf"}) || a.RotuloAccion == "" {
		t.Fatalf("avisa %q con %q", a.Titulo, a.RotuloAccion)
	}
	if err := p.cambiarAdjuntos("a", func(as []Adjunto) []Adjunto { return append(as, Adjunto{ID: "f4", Name: "cuatro.pdf"}) }); err != nil {
		t.Fatal(err)
	}
	ultimoAviso(t, p).AlPulsarAccion()
	esperar(t, func() bool { return nombres() == "uno.pdf dos.pdf tres.pdf cuatro.pdf" })
}

// TestUnArchivoDemasiadoGrandeSeDice sin leerlo, y los demás elegidos entran.
func TestUnArchivoDemasiadoGrandeSeDice(t *testing.T) {
	p, _ := pantallaConServicio(t, nil, notaTexto("a", "Obra", ""))
	dir := t.TempDir()
	grande, chico := filepath.Join(dir, "grande.bin"), filepath.Join(dir, "chico.txt")
	if err := os.WriteFile(chico, []byte("hola"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(grande)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxDatosNota); err != nil { // en base64 ya no cabe
		t.Fatal(err)
	}
	_ = f.Close()
	as := p.leerLosQueCaben("a", []string{grande, chico}, false)
	if len(as) != 1 || as[0].Name != "chico.txt" {
		t.Fatalf("entran %v", as)
	}
	if got := ultimoAviso(t, p).Titulo; got != p.tr.T("editor.attachTooLarge", nil) {
		t.Fatalf("avisa %q", got)
	}
}

// TestElFormularioDeEtiquetaDiceQueFalta y lleva el foco allí; al escribir, el error se va.
func TestElFormularioDeEtiquetaDiceQueFalta(t *testing.T) {
	p, falso, w := conVentana(t, 1280, 800, nil)
	p.abrirEtiquetas(nuevaEtiqueta())
	visto := func(clave string) bool { return seVe(w.Canvas().Overlays().Top(), p.tr.T(clave, nil)) }
	guardar := func() { pulsarRotulo(t, w, p.tr.T("common.save", nil)) }
	guardar()
	if !visto("tags.nameNeeded") {
		t.Fatal("sin nombre no dice nada")
	}
	nombre, ok := w.Canvas().Focused().(*ui.Entrada)
	if !ok {
		t.Fatalf("el foco va a %T", w.Canvas().Focused())
	}
	for _, r := range "Prioridad" {
		nombre.TypedRune(r)
	}
	guardar()
	if !visto("tags.stateNeeded") || visto("tags.nameNeeded") {
		t.Fatal("con nombre y sin estados tiene que pedir un estado, y solo eso")
	}
	if len(falso.rutas()) != 0 {
		t.Fatalf("se ha enviado: %v", falso.rutas())
	}
}

// TestLasEtiquetasSinConexionLoDicen en vez de no hacer nada.
func TestLasEtiquetasSinConexionLoDicen(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	p.red = &offline.Monitor{}
	p.red.Report(offline.Offline)
	if p.guardarEtiqueta("", api.TagInput{Name: "x"}) == nil {
		t.Fatal("sin red no puede ir bien")
	}
	if got := ultimoAviso(t, p).Titulo; got != p.tr.T("common.offline", nil) {
		t.Fatalf("avisa %q", got)
	}
}

// TestMoverConBuscador: con más de ocho cuadernos hay campo; las flechas saltan los cifrados e
// Intro mueve al que está marcado.
func TestMoverConBuscador(t *testing.T) {
	p, _, w := conVentana(t, 1280, 800, nil, notaTexto("a", "Lista", ""))
	p.elegirDestino(func(Cuaderno) error { return nil })
	if entradaCon(w, p.tr.T("move.search", nil)) != nil {
		t.Fatal("con un destino no hace falta buscarlo")
	}
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	for i := range 9 {
		p.cuadernos = append(p.cuadernos, DeCuaderno(api.Notebook{ID: fmt.Sprint("m", i), Title: fmt.Sprint("Obra ", i), Encrypted: i == 1}))
	}
	movida := make(chan string, 1)
	p.elegirDestino(func(c Cuaderno) error { movida <- c.ID; return nil })
	e := entradaCon(w, p.tr.T("move.search", nil))
	if e == nil {
		t.Fatal("con diez destinos no hay campo para buscar")
	}
	e.PonerTexto("obra")
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) // de «Obra 0» a «Obra 2»: la 1 está cifrada
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	select {
	case id := <-movida:
		if id != "m2" {
			t.Fatalf("se mueve a %q", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Intro no mueve")
	}
}

// TestLaMarcaVaConLaPrimeraLinea: la marca de una fila —raya, casilla, glifo o el elegido— cae
// centrada en la primera línea, y lo que cuelga de la nota empieza donde su título. VISTO EN
// ROJO (2026-12-24) con la sangría de antes: el cuerpo empezaba 4 px a la izquierda.
func TestLaMarcaVaConLaPrimeraLinea(t *testing.T) {
	test.NewTempApp(t)
	con := notaTexto("c", "Con icono", "<p>Debajo</p>")
	con.Data = []byte(`{"icon":"todo"}`)
	tarea := notaTexto("b", "Tarea", "<p>Debajo</p>")
	tarea.Kind = "todo"
	enlace := notaTexto("d", "Enlace", "<p>Debajo</p>")
	enlace.Kind = "link"
	for _, n := range []api.Note{notaTexto("a", "Texto", "<p>Debajo</p>"), tarea, con, enlace} {
		tar := NuevaTarjeta(trInterno(t), DeNota(n))
		tar.Diario = true
		w := test.NewWindow(tar)
		w.Resize(fyne.NewSize(600, 200))
		r := tar.render
		if r == nil || len(r.izq) != 1 {
			t.Fatalf("%s: sin marca", n.Title)
		}
		m, titulo := r.izq[0].o, r.titulo
		if centro, linea := m.Position().Y+m.Size().Height/2, titulo.Position().Y+tema.TextoMD.Linea/2; centro != linea {
			t.Errorf("%s: la marca cae en %v y la primera línea en %v", n.Title, centro, linea)
		}
		if r.cuerpo.Position().X != titulo.Position().X {
			t.Errorf("%s: el cuerpo empieza en %v y el título en %v", n.Title, r.cuerpo.Position().X, titulo.Position().X)
		}
		w.Close()
	}
}

// TestLaPapeleraFiltraYSePuedeLeer: con más de ocho hay campo, y leer una no la restaura.
func TestLaPapeleraFiltraYSePuedeLeer(t *testing.T) {
	p, falso, w := conVentana(t, 1280, 800, nil)
	p.vista, p.papelera.Fase = VistaPapelera, Exito
	for i := range 9 {
		p.papelera.Notas = append(p.papelera.Notas, DeNota(notaTexto(fmt.Sprint("x", i), fmt.Sprint("Borrador ", i), "<p>Lo de dentro</p>")))
	}
	p.papelera.campoFiltro().PonerTexto("borrador 7")
	p.Repintar()
	textos := textosInternos(w.Content())
	if !slices.Contains(textos, "Borrador 7") || slices.Contains(textos, "Borrador 3") {
		t.Fatalf("filtrada pinta %q", textos)
	}
	p.leerDeLaPapelera(p.papelera.Notas[7])
	if x := strings.Join(textosInternos(w.Canvas().Overlays().Top()), " "); !strings.Contains(x, "Lo de dentro") {
		t.Fatalf("el diálogo dice %q", x)
	}
	if len(falso.rutas()) != 0 {
		t.Fatalf("leer una nota ha llamado a %v", falso.rutas())
	}
}

// TestCompletarUnaTareaSeDeshace desde su aviso, y vuelve a la lista.
func TestCompletarUnaTareaSeDeshace(t *testing.T) {
	p, falso := conTareas(t, api.TareaAbierta)
	falso.respuesta["PUT /notes/t1"] = `{"id":"t1","notebook_id":"dia-ayer","kind":"todo","title":"Llamar a la gestoría"}`
	antes := len(p.tareas.lista)
	p.iniciar(func() { p.cambiarTarea(p.tareas.lista[0], Parche{Marcada: new(true)}) })
	esperar(t, func() bool { return len(p.tareas.lista) == antes-1 && len(p.avisos.Avisos()) > 0 })
	a := ultimoAviso(t, p)
	if a.RotuloAccion != p.tr.T("history.undo", nil) {
		t.Fatalf("el aviso ofrece %q", a.RotuloAccion)
	}
	a.AlPulsarAccion()
	esperar(t, func() bool { return len(p.tareas.lista) == antes && p.tareas.lista[0].ID == "t1" })
	if got := falso.ultima(t, "PUT /notes/t1")["checked"]; got != false {
		t.Fatalf("se deshace con checked=%v", got)
	}
}
