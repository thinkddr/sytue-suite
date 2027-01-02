// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// LOS GUARDIANES DEL EDITOR RÁPIDO: el menú de «/», la burbuja de formato, buscar
// en la nota, las listas plegables, «Ir a» y la ficha de un enlace.

// Los mismos casos que client/comandos.test.ts.
func TestLaBarraAbreElMenuComoEnLaWeb(t *testing.T) {
	si := map[string]string{
		"/":                    "",
		"/tit":                 "tit",
		"Hola /h1":             "h1",
		"Hola\u00a0/":          "",
		"/título ":             "título ",
		"/título\u00a0":        "título ",
		"/título 1":            "título 1",
		"Hola /lista numerada": "lista numerada",
	}
	for antes, quiero := range si {
		if q, ok := consultaDeBarra(antes); !ok || q != quiero {
			t.Errorf("consultaDeBarra(%q) = %q, %v; quiero %q", antes, q, ok, quiero)
		}
	}
	for _, antes := range []string{
		"a/b", "https://sytue.eu/", "/ ", "Hola / ", "/\u00a0",
		"/titulo  ", "/titulo  1", "/titulo\n1", "/titulo\t1",
		"/a/b", "/" + strings.Repeat("x", 21), "sin barra",
	} {
		if q, ok := consultaDeBarra(antes); ok {
			t.Errorf("consultaDeBarra(%q) abre el menú con %q", antes, q)
		}
	}
	tr := trInterno(t)
	rotulo := func(c comando) string { return tr.T(c.clave, nil) }
	desc := func(c comando) string { return tr.T(c.desc, nil) }
	ids := func(cs []comando) string {
		out := make([]string, 0, len(cs))
		for _, c := range cs {
			out = append(out, c.id)
		}
		return strings.Join(out, ",")
	}
	// El índice, por lo que dice que hace («…a los títulos de la nota»), como en la web.
	if got := ids(filtrarComandos("titulo", rotulo, desc)); got != "h1,h2,h3,indice" {
		t.Errorf("«titulo» deja %s", got)
	}
	if got := ids(filtrarComandos("título ", rotulo, desc)); got != "h1,h2,h3,indice" {
		t.Errorf("«título » deja %s", got)
	}
	if got := ids(filtrarComandos("título 1", rotulo, desc)); got != "h1" {
		t.Errorf("«título 1» deja %s", got)
	}
	if got := ids(filtrarComandos("lista numerada", rotulo, desc)); got != "numeros" {
		t.Errorf("«lista numerada» deja %s", got)
	}
	if got := ids(filtrarComandos("todo", rotulo, desc)); got != "tarea" {
		t.Errorf("«todo» deja %s", got)
	}
	if got := ids(filtrarComandos("---", rotulo, desc)); got != "regla" {
		t.Errorf("«---» deja %s", got)
	}
	if len(filtrarComandos("", rotulo, desc)) != len(comandos) || len(filtrarComandos("zzz", rotulo, desc)) != 0 {
		t.Error("sin consulta salen todos y con una que no casa, ninguno")
	}
}

// TestElMenuDeBarraPoneElBloque: «/h2» e Intro convierten la línea en un título y borran
// lo escrito; Escape lo deja como texto; las flechas eligen otra fila; y escribir «/título 1»
// mantiene el menú abierto al teclear el espacio y deja solo «Título 1».
//
// VISTO EN ROJO (2026-10-02, en el frontal): sin `teclaMenu` al principio de `tecla`,
// Intro parte el bloque y «/h2» se queda escrito.
func TestElMenuDeBarraPoneElBloque(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<p>hola</p>"), "")
	z := ed.zona
	z.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	teclear(z, "/h2")
	if ed.menu == nil || ed.menu.q != "h2" {
		t.Fatalf("la barra no abre el menú: %+v", ed.menu)
	}
	z.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	teclear(z, "Plan")
	if got := ed.HTML(); got != "<p>hola</p><h2>Plan</h2>" {
		t.Errorf("«/h2» e Intro dejan %q", got)
	}
	if ed.menu != nil {
		t.Error("el menú sigue abierto tras elegir")
	}

	// «/título 1»: el espacio no cierra el menú y el 1 filtra a Título 1.
	et := NuevoEditorNota(trInterno(t), Leer(""), "")
	teclear(et.zona, "/título ")
	if et.menu == nil || et.menu.q != "título " {
		t.Fatalf("el espacio tras «/título» cerró el menú: %+v", et.menu)
	}
	teclear(et.zona, "1")
	if et.menu == nil || et.menu.q != "título 1" {
		t.Fatalf("«/título 1» cerró el menú: %+v", et.menu)
	}
	et.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	teclear(et.zona, "Portada")
	if got := et.HTML(); got != "<h1>Portada</h1>" {
		t.Errorf("«/título 1» e Intro dejan %q", got)
	}

	es := NuevoEditorNota(trInterno(t), Leer(""), "")
	teclear(es.zona, "/")
	es.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	es.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if es.menu == nil || es.menu.idx != 2 {
		t.Fatalf("las flechas no mueven la fila activa: %+v", es.menu)
	}
	es.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	teclear(es.zona, "x")
	if es.menu != nil || es.HTML() != "<p>/x</p>" && es.HTML() != "<div>/x</div>" && es.HTML() != "/x" {
		t.Errorf("Escape no deja la barra como texto: %q, menú %+v", es.HTML(), es.menu)
	}
}

// TestLaBurbujaSaleConLaSeleccion: con algo seleccionado y el cuerpo enfocado se ve la
// burbuja, y su negrita da formato a lo seleccionado.
func TestLaBurbujaSaleConLaSeleccion(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<p>hola mundo</p>"), "")
	ed.zona.FocusGained()
	if ed.conBurbuja() {
		t.Fatal("sin selección no hay burbuja")
	}
	ed.ancla, ed.cur = Pos{0, 0}, Pos{0, 4}
	if !ed.conBurbuja() || len(ed.flotantes()) != 1 {
		t.Fatal("con selección no sale la burbuja")
	}
	botonDeBurbuja(t, ed, ed.tr.T("editor.bold", nil)).Tapped(&fyne.PointEvent{})
	if got := ed.HTML(); got != "<p><b>hola</b> mundo</p>" {
		t.Errorf("la negrita de la burbuja deja %q", got)
	}
}

// botonDeBurbuja es el botón de la burbuja con ese rótulo.
func botonDeBurbuja(t *testing.T, ed *EditorNota, rotulo string) *botonBarra {
	t.Helper()
	var hallado *botonBarra
	cadaObjeto(ed.burbuja, func(o fyne.CanvasObject) {
		if b, ok := o.(*botonBarra); ok && b.Rotulo == rotulo {
			hallado = b
		}
	})
	if hallado == nil {
		t.Fatalf("la burbuja no tiene %q", rotulo)
	}
	return hallado
}

// TestBuscarEnLaNota: Ctrl+F abre la barra, se encuentra sin acentos, Intro va a la
// siguiente dando la vuelta y Escape deja seleccionada la coincidencia.
//
// VISTO EN ROJO (2026-10-02, en el frontal): con `b.i = i` sin el módulo, la tercera
// pulsación se sale de la lista y la selección no se mueve.
func TestBuscarEnLaNota(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<p>Reunión de equipo</p><p>otra reunion</p>"), "")
	ed.zona.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault})
	if ed.buscador == nil {
		t.Fatal("Ctrl+F no abre la búsqueda")
	}
	ed.buscador.campo.PonerTexto("reunion")
	ed.buscarEnNota("reunion", 0)
	if got := ed.Seleccionado(); got != "Reunión" {
		t.Errorf("la primera coincidencia es %q", got)
	}
	if got := ed.buscador.cuenta.Text; got != "1 de 2" {
		t.Errorf("la cuenta dice %q", got)
	}
	enter := &fyne.KeyEvent{Name: fyne.KeyReturn}
	ed.buscador.campo.AlTeclear(enter)
	ed.buscador.campo.AlTeclear(enter)
	if got := ed.Seleccionado(); got != "Reunión" {
		t.Errorf("dar la vuelta deja %q", got)
	}
	ed.buscador.campo.AlTeclear(enter)
	ed.buscador.campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if ed.buscador != nil || ed.Seleccionado() != "reunion" {
		t.Errorf("Escape deja la búsqueda %v y la selección %q", ed.buscador != nil, ed.Seleccionado())
	}
	ed.buscarEnNota("nada", 0)
	ed.abrirBuscador()
	ed.buscarEnNota("zzz", 0)
	if got := ed.buscador.cuenta.Text; got != ed.tr.T("find.none", nil) {
		t.Errorf("sin coincidencias la cuenta dice %q", got)
	}
}

// TestLaListaPlegadaSeEscondeAlLeer: `<li class="plegada">` es fiel, al leer esconde su
// sublista (y pone «…»), al escribir se ve entera, y plegar y desplegar vuelve al HTML
// de partida.
//
// VISTO EN ROJO (2026-10-02, en el frontal): sin `ocultos` en Maquetar, la sublista se
// sigue pintando al leer.
func TestLaListaPlegadaSeEscondeAlLeer(t *testing.T) {
	fuente := `<ul><li class="plegada">a<ul><li>b</li></ul></li><li>c</li></ul>`
	d := Leer(fuente)
	if !d.Fiel() || d.HTML() != fuente {
		t.Fatalf("una lista plegada no es fiel: %q", d.HTML())
	}
	pintados := func(d *Documento) map[int]bool {
		out := map[int]bool{}
		for _, l := range Maquetar(d, 400, tema.Claro).Lineas {
			out[l.Bloque] = true
		}
		return out
	}
	if l := pintados(d); l[1] || !l[0] || !l[2] {
		t.Errorf("al leer se pintan los bloques %v; la sublista debe esconderse", l)
	}
	if !strings.Contains(textoDeLineas(Maquetar(d, 400, tema.Claro), 0), "…") {
		t.Error("el plegado no lleva sus puntos")
	}
	if l := pintados(d.ParaEditar()); !l[1] {
		t.Error("al escribir la sublista tiene que verse")
	}
	c := d.copia()
	if !c.AlternarPlegado(0) || c.HTML() != `<ul><li>a<ul><li>b</li></ul></li><li>c</li></ul>` {
		t.Errorf("desplegar deja %q", c.HTML())
	}
	if c.AlternarPlegado(2) {
		t.Error("un elemento sin sublista no se pliega")
	}
}

func textoDeLineas(m *Maquetado, bloque int) string {
	var b strings.Builder
	for _, l := range m.Lineas {
		if l.Bloque == bloque {
			for _, tr := range l.Trozos {
				b.WriteString(tr.Texto)
			}
		}
	}
	return b.String()
}

// TestPlegarDesdeLaLecturaGuarda: pulsar la viñeta de una lista con sublista guarda la
// nota plegada.
func TestPlegarDesdeLaLecturaGuarda(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"PUT /notes/n1": `{"id":"n1","notebook_id":"c1","kind":"text"}`,
	}, api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Content: `<ul><li>a<ul><li>b</li></ul></li></ul>`})
	n, _ := p.nota("n1")
	p.plegarLista(n, 0)
	esperarRuta(t, falso, "PUT /notes/n1")
	if c := falso.ultima(t, "PUT /notes/n1"); c["content"] != `<ul><li class="plegada">a<ul><li>b</li></ul></li></ul>` {
		t.Errorf("plegar manda %v", c["content"])
	}
}

// TestIrAEncuentraCuadernosYNotas: sin acentos, los cuadernos primero, las notas del
// abierto después y las de la búsqueda sin repetir.
func TestIrAEncuentraCuadernosYNotas(t *testing.T) {
	cuadernos := []Cuaderno{{ID: "c1", Titulo: "Reuniones"}, {ID: "c2", Titulo: "Casa"}}
	notas := DeNotas([]api.Note{
		{ID: "n1", NotebookID: "c1", Title: "Reunión de lunes"},
		{ID: "n2", NotebookID: "c1", Title: "Compra"},
	})
	remotas := []api.NoteHit{{ID: "n1", NotebookID: "c1", Title: "Reunión de lunes"}, {ID: "n7", NotebookID: "c2", Notebook: "Casa", Title: "reunion vecinos"}}
	got := opcionesIrA("reunion", cuadernos, notas, remotas, "Sin título")
	ids := make([]string, 0, len(got))
	for _, o := range got {
		ids = append(ids, o.ID)
	}
	if strings.Join(ids, ",") != "c1,n1,n7" || !got[0].Cuaderno || got[1].Detalle != "Reuniones" {
		t.Errorf("«Ir a» da %+v", got)
	}
}

// TestLaFichaDeUnEnlaceEsDeLaSuite: un enlace a una nota del cuaderno abierto trae su
// título y su principio; uno a la web no tiene ficha.
func TestLaFichaDeUnEnlaceEsDeLaSuite(t *testing.T) {
	p, _ := pantallaConServicio(t, nil, api.Note{ID: "n9", NotebookID: "c1", Kind: "text", Title: "Lista", Content: "<p>leche y pan</p>"})
	p.AppURL = func(ruta string) string { return "https://notes.sytue.eu" + ruta }
	vp, listo := p.previaDe("https://notes.sytue.eu/?notebook=c1&note=n9", func() {})
	if !listo || !vp.Encontrada || vp.Titulo != "Lista" || vp.Texto != "leche y pan" {
		t.Errorf("la ficha es %+v (lista %v)", vp, listo)
	}
	if _, listo := p.previaDe("https://example.org/", func() {}); listo {
		t.Error("un enlace a la web no debe tener ficha")
	}
	if vp, listo := p.previaDe("https://notes.sytue.eu/?notebook=c1&note=otra", func() {}); !listo || vp.Encontrada {
		t.Errorf("una nota que no está debe decir que no se ve: %+v", vp)
	}
}

// esperarRuta deja pasar el guardado, que va en otra goroutine, hasta que llega la ruta.
func esperarRuta(t *testing.T, falso *servicioFalso, ruta string) {
	t.Helper()
	for i := 0; i < 200 && !slices.Contains(falso.rutas(), ruta); i++ {
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
}

// velosDeBusqueda cuenta, en lo que pinta la zona, los velos de todas las coincidencias y
// los de la actual, por su color.
func velosDeBusqueda(t *testing.T, ed *EditorNota) (todas, actual int) {
	t.Helper()
	r := test.WidgetRenderer(ed.zona).(*zonaRenderer)
	r.Layout(fyne.NewSize(400, 200))
	cTodas, cActual := coloresBuscar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	for _, o := range r.objetos {
		if rc, ok := o.(*canvas.Rectangle); ok {
			switch rc.FillColor {
			case cTodas:
				todas++
			case cActual:
				actual++
			}
		}
	}
	return todas, actual
}

// TestBuscarEnLaNotaPintaTodas: como los `::highlight` de la web, buscar «caja» en una
// nota con tres pinta tres velos, la actual en el tono subido y sin el tinte de
// selección encima; Intro mueve el destacado, escribir con la barra abierta recuenta, y
// cerrar quita los velos dejando la selección.
//
// VISTO EN ROJO (2026-11-09): sin velosBuscar la zona no pinta ningún velo.
func TestBuscarEnLaNotaPintaTodas(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<p>Una caja y otra Caja</p><p>la última cája</p>"), "")
	ed.abrirBuscador()
	ed.buscador.campo.PonerTexto("caja")
	ed.buscarEnNota("caja", 0)
	if todas, actual := velosDeBusqueda(t, ed); todas != 2 || actual != 1 {
		t.Fatalf("pinta %d velos y %d de la actual; quería 2 y 1", todas, actual)
	}
	r := test.WidgetRenderer(ed.zona).(*zonaRenderer)
	if s := r.seleccion(tema.Claro); len(s) != 0 {
		t.Errorf("la actual lleva además el tinte de selección: %d rectángulos", len(s))
	}
	ed.buscador.campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ed.buscador.i != 1 {
		t.Fatalf("Intro deja la actual en %d", ed.buscador.i)
	}
	if todas, actual := velosDeBusqueda(t, ed); todas != 2 || actual != 1 {
		t.Errorf("tras Intro pinta %d y %d", todas, actual)
	}
	// Escribir en el cuerpo con la barra abierta: la tercera deja de serlo.
	ed.ancla, ed.cur = Pos{1, 0}, Pos{1, len([]rune(ed.doc.Bloques[1].Texto()))}
	ed.escribir("nada")
	if got := ed.buscador.cuenta.Text; got != "2 de 2" {
		t.Errorf("tras escribir la cuenta dice %q", got)
	}
	if todas, actual := velosDeBusqueda(t, ed); todas+actual != 2 {
		t.Errorf("tras escribir pinta %d velos", todas+actual)
	}
	ed.buscarEnNota("caja", 0)
	ed.cerrarBuscador()
	if todas, actual := velosDeBusqueda(t, ed); todas+actual != 0 {
		t.Errorf("cerrar deja %d velos", todas+actual)
	}
	if got := ed.Seleccionado(); got != "caja" {
		t.Errorf("cerrar deja seleccionado %q", got)
	}
}

// TestBuscarEnLaNotaSeVeSobreLosFondos: en un bloque de código o en un `<code>` en línea
// el fondo propio no tapa el velo (la web pinta los `::highlight` por encima de los
// fondos); antes la coincidencia actual, que tampoco lleva tinte, quedaba invisible.
//
// VISTO EN ROJO (2026-11-09): con los velos detrás de toda la prosa, el fondo del bloque
// de código y el del `<code>` se pintaban después.
func TestBuscarEnLaNotaSeVeSobreLosFondos(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<pre><code>una caja</code></pre><p>otra <code>caja</code></p>"), "")
	ed.abrirBuscador()
	ed.buscador.campo.PonerTexto("caja")
	ed.buscarEnNota("caja", 0)
	r := test.WidgetRenderer(ed.zona).(*zonaRenderer)
	r.Layout(fyne.NewSize(400, 200))
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cTodas, cActual := coloresBuscar(v)
	ultimoVelo, velos := -1, 0
	for i, o := range r.objetos {
		if rc, ok := o.(*canvas.Rectangle); ok && (rc.FillColor == cTodas || rc.FillColor == cActual) {
			ultimoVelo, velos = i, velos+1
		}
	}
	if velos != 2 {
		t.Fatalf("pinta %d velos; quería 2", velos)
	}
	fondo := tema.Color("bg-subtle", v)
	for i, o := range r.objetos {
		if rc, ok := o.(*canvas.Rectangle); ok && rc.FillColor == fondo && i > ultimoVelo {
			t.Errorf("un fondo de la prosa (objeto %d) se pinta encima de los velos (último en %d)", i, ultimoVelo)
		}
	}
}

// TestTocarDebajoDelUltimoBloqueAbreParrafo: tocar estrictamente por debajo del último
// bloque (tabla, código, regla, panel, título o párrafo con texto) abre un párrafo vacío
// al final, coloca el cursor en él y enfoca el editor; si el último ya es un párrafo
// vacío de primer nivel, solo lo enfoca sin duplicarlo.
func TestTocarDebajoDelUltimoBloqueAbreParrafo(t *testing.T) {
	casos := []struct {
		nombre string
		html   string
		quiero string
	}{
		{"tabla", "<table><tbody><tr><td>A</td><td>B</td></tr></tbody></table>", "<table><tbody><tr><td>A</td><td>B</td></tr></tbody></table><p>después</p>"},
		{"codigo", "<pre><code>x := 1</code></pre>", "<pre><code>x := 1</code></pre><p>después</p>"},
		{"regla", "<p>arriba</p><hr/>", "<p>arriba</p><hr/><p>después</p>"},
		{"panel", `<div data-panel="info"><p>aviso</p></div>`, `<div data-panel="info"><p>aviso</p></div><p>después</p>`},
		{"titulo", "<h2>Sección</h2>", "<h2>Sección</h2><p>después</p>"},
		{"parrafo con texto", "<p>primero</p>", "<p>primero</p><p>después</p>"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ed := NuevoEditorNota(trInterno(t), Leer(c.html), "")
			w := test.NewTempWindow(t, ed)
			w.Resize(fyne.NewSize(400, 400))
			antes := len(ed.doc.Bloques)
			m := ed.zona.maquetado()
			ed.zona.Tapped(&fyne.PointEvent{Position: fyne.NewPos(ed.zona.pxIzq()+10, PYZonaEd+m.FinContenido+20)})
			if len(ed.doc.Bloques) != antes+1 {
				t.Fatalf("tocar debajo dejó %d bloques; quería %d", len(ed.doc.Bloques), antes+1)
			}
			if ed.cur != (Pos{antes, 0}) {
				t.Fatalf("cursor = %+v; quería %+v", ed.cur, Pos{antes, 0})
			}
			if w.Canvas().Focused() != ed.Zona() {
				t.Fatal("el editor no recibió el foco")
			}
			// Un segundo toque debajo reutiliza el párrafo vacío recién abierto sin crear otro.
			m2 := ed.zona.maquetado()
			ed.zona.Tapped(&fyne.PointEvent{Position: fyne.NewPos(ed.zona.pxIzq()+10, PYZonaEd+m2.FinContenido+20)})
			if len(ed.doc.Bloques) != antes+1 {
				t.Fatalf("un segundo toque debajo creó otro párrafo: %d bloques", len(ed.doc.Bloques))
			}
			teclear(ed.zona, "después")
			if got := ed.HTML(); got != c.quiero {
				t.Errorf("HTML = %q; quiero %q", got, c.quiero)
			}
		})
	}

	// Si el último bloque ya es un párrafo vacío, tocar debajo lleva el cursor allí sin añadir otro.
	ed := NuevoEditorNota(trInterno(t), Leer("<p>hola</p><p><br/></p>"), "")
	w := test.NewTempWindow(t, ed)
	w.Resize(fyne.NewSize(400, 400))
	ed.cur, ed.ancla = Pos{0, 0}, Pos{0, 0}
	m := ed.zona.maquetado()
	ed.zona.Tapped(&fyne.PointEvent{Position: fyne.NewPos(ed.zona.pxIzq()+10, PYZonaEd+m.FinContenido+20)})
	if len(ed.doc.Bloques) != 2 || ed.cur != (Pos{1, 0}) {
		t.Fatalf("con párrafo vacío al final: bloques=%d cur=%+v", len(ed.doc.Bloques), ed.cur)
	}
}
