// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// mesaDibujo es el editor de dibujo abierto sobre un documento, y las manos para usarlo.
type mesaDibujo struct {
	camara
	f  *Folio
	ed *editorDibujo
}

// nuevaMesa abre el dibujo del documento, o uno nuevo si no lo hay.
func nuevaMesa(t *testing.T, html string, tam fyne.Size) *mesaDibujo {
	t.Helper()
	test.NewTempApp(t)
	f := folioCon(t, html)
	f.ctx.T = traductorDeParidad(t)
	w := test.NewTempWindow(t, f)
	w.SetPadded(false)
	w.Resize(tam)
	m := &mesaDibujo{camara: camara{t: t, w: w}, f: f}
	m.abrir()
	return m
}

var escritorio = fyne.NewSize(1280, 860)

func (m *mesaDibujo) abrir() {
	m.t.Helper()
	var il *rico.Ilustracion
	for _, b := range m.f.bloques {
		if b.Tipo == rico.Figura && b.Ilustracion.Clase() == rico.ClaseDibujo {
			il = b.Ilustracion
		}
	}
	if m.ed = m.f.abrirDibujo(il); m.ed == nil || !m.ed.dial.Abierto() {
		m.t.Fatal("el editor de dibujo no se abre")
	}
}

// mando es lo que se ve con ese nombre, que tiene que ser uno solo.
func (m *mesaDibujo) mando(rotulo string) fyne.CanvasObject {
	m.t.Helper()
	var de []fyne.CanvasObject
	for _, o := range m.todos() {
		if l, ok := o.(interface{ AccessibilityLabel() string }); ok && l.AccessibilityLabel() == rotulo {
			if _, toca := o.(fyne.Tappable); toca {
				de = append(de, o)
			}
		}
	}
	if len(de) != 1 {
		m.t.Fatalf("hay %d mandos «%s» a la vista", len(de), rotulo)
	}
	return de[0]
}

func (m *mesaDibujo) tocar(rotulo string) {
	m.t.Helper()
	m.mando(rotulo).(fyne.Tappable).Tapped(&fyne.PointEvent{})
}

func inerte(o fyne.CanvasObject) bool {
	switch x := o.(type) {
	case *editor.BotonCinta:
		return x.Inerte
	case *editor.SelectorCinta:
		return x.Inerte
	case *ui.Boton:
		return x.Inerte
	case interface{ Disabled() bool }:
		return x.Disabled()
	}
	return false
}

// en pasa un punto del dibujo a uno del lienzo.
func (m *mesaDibujo) en(x, y float64) fyne.Position {
	z := m.ed.lienzo.escala()
	return fyne.NewPos(float32(x)*z, float32(y)*z)
}

// raton es un gesto entero, con los eventos en el orden en que los manda Fyne.
func (m *mesaDibujo) raton(mod fyne.KeyModifier, puntos ...[2]float64) {
	l := m.ed.lienzo
	de := func(i int) *desktop.MouseEvent {
		return &desktop.MouseEvent{Position: m.en(puntos[i][0], puntos[i][1]), Button: desktop.MouseButtonPrimary, Modifier: mod}
	}
	l.MouseDown(de(0))
	for i := 1; i < len(puntos); i++ {
		l.Dragged(&fyne.DragEvent{Position: de(i).Position, Dragged: fyne.NewDelta(de(i).Position.X-de(i-1).Position.X, de(i).Position.Y-de(i-1).Position.Y)})
	}
	fin := de(len(puntos) - 1)
	l.MouseUp(fin)
	if len(puntos) > 1 {
		l.DragEnd()
	} else {
		l.Tapped(&fyne.PointEvent{Position: fin.Position})
	}
}

func (m *mesaDibujo) tecla(k fyne.KeyName) { m.ed.lienzo.TypedKey(&fyne.KeyEvent{Name: k}) }

// guardada es la escena que lleva el documento, leída como la leería la web.
func (m *mesaDibujo) guardada() (*rico.Ilustracion, *escena.Escena) {
	m.t.Helper()
	otro := folioCon(m.t, m.f.Serializar())
	for _, b := range otro.bloques {
		if b.Tipo == rico.Figura && b.Ilustracion.Clase() == rico.ClaseDibujo {
			e, err := escena.Leer(b.Ilustracion.Atomico.Escena)
			if err != nil {
				m.t.Fatal(err)
			}
			return b.Ilustracion, e
		}
	}
	m.t.Fatalf("el documento no lleva ningún dibujo: %s", m.f.Serializar())
	return nil, nil
}

// TestDibujarInsertarYVolverAEditar es el camino entero: el botón de la cinta abre uno nuevo,
// se dibuja con el ratón, «Insertar» lo deja en el cursor, y vuelto a abrir se cambia en su
// sitio con el mismo identificador. Deshacer en el documento lo quita.
func TestDibujarInsertarYVolverAEditar(t *testing.T) {
	m := nuevaMesa(t, `<p>Antes</p><p>Después</p>`, escritorio)
	m.f.mover(punto{0, 5}, false)
	if !inerte(m.mando("Deshacer")) || !inerte(m.mando("Conectar los dos objetos seleccionados")) || !inerte(m.mando("Organizar")) {
		t.Error("sin nada dibujado, deshacer, conectar y organizar están apagados")
	}
	m.tocar("Rectángulo")
	m.raton(0, [2]float64{100, 100}, [2]float64{150, 130}, [2]float64{240, 180})
	m.tocar("Flecha")
	m.raton(0, [2]float64{300, 100}, [2]float64{400, 200})
	if m.ed.d.nombres() != "Rectángulo 1, Flecha 1" || inerte(m.mando("Deshacer")) {
		t.Fatalf("se ha dibujado %q", m.ed.d.nombres())
	}
	m.tocar("Insertar")
	if m.ed.dial.Abierto() {
		t.Error("«Insertar» no cierra el editor")
	}
	il, e := m.guardada()
	id := il.Atomico.ID
	if !strings.HasPrefix(id, "dib-") || len(e.Capas[0].Nodos) != 2 || e.Capas[0].Nodos[0].W != 140 || !e.Capas[0].Nodos[1].FlechaFin {
		t.Fatalf("lo insertado es %q con %s", id, escena.Serializar(e))
	}
	if got := m.f.Serializar(); !strings.HasPrefix(got, `<p>Antes</p><figure data-dibujo`) || !strings.HasSuffix(got, `</figure><p><br></p><p>Después</p>`) {
		t.Errorf("no queda en el cursor: %s", got)
	}

	m.abrir()
	m.raton(0, [2]float64{150, 150}, [2]float64{160, 150}, [2]float64{170, 170})
	m.tocar("Aplicar")
	il, e = m.guardada()
	if il.Atomico.ID != id || strings.Count(m.f.Serializar(), "<figure") != 1 || e.Capas[0].Nodos[0].X != 120 || e.Capas[0].Nodos[0].Y != 120 {
		t.Errorf("volver a editar deja %q: %s", il.Atomico.ID, escena.Serializar(e))
	}
	m.f.deshacer()
	if _, e = m.guardada(); e.Capas[0].Nodos[0].X != 100 {
		t.Error("deshacer en el documento no devuelve el dibujo de antes")
	}
	m.f.deshacer()
	if got := m.f.Serializar(); got != `<p>Antes</p><p>Después</p>` {
		t.Errorf("deshacer la inserción deja %s", got)
	}
}

// TestElLienzoRespondeAlTeclado: el mismo recorrido que la prueba de la web, sin ratón.
func TestElLienzoRespondeAlTeclado(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, escritorio)
	if m.w.Canvas().Focused() != fyne.Focusable(m.ed.lienzo) {
		t.Fatal("al abrir, el teclado no es del lienzo")
	}
	m.tocar("Elipse")
	m.tecla(fyne.KeyReturn)
	d := m.ed.d
	n := func() *escena.Nodo {
		v, ok := d.unico()
		if !ok {
			t.Fatal("no hay un solo objeto elegido")
		}
		return v.Nodo
	}
	x, y := n().X, n().Y
	m.tecla(fyne.KeyRight)
	m.tecla(fyne.KeyRight)
	m.tecla(fyne.KeyDown)
	if n().X != x+2 || n().Y != y+1 {
		t.Errorf("las flechas dejan %v, %v desde %v, %v", n().X, n().Y, x, y)
	}
	if got := m.ed.lienzo.AccessibilityLabel(); !strings.Contains(got, "Elipse 1") {
		t.Errorf("el lector de pantalla oye %q y no lo elegido", got)
	}
	if m.ed.lienzo.AcceptsTab() {
		t.Error("una elipse no tiene tiradores, y el lienzo se queda el tabulador")
	}
	m.tecla(fyne.KeyDelete)
	if d.nombres() != "" {
		t.Error("Supr no borra")
	}
	atajo := func(k fyne.KeyName, mod fyne.KeyModifier) {
		m.ed.lienzo.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: mod})
	}
	atajo(fyne.KeyZ, fyne.KeyModifierShortcutDefault)
	if d.nombres() != "Elipse 1" {
		t.Error("Ctrl+Z no deshace el borrado")
	}
	atajo(fyne.KeyZ, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift)
	if d.nombres() != "" {
		t.Error("Ctrl+Mayús+Z no rehace")
	}
	atajo(fyne.KeyZ, fyne.KeyModifierShortcutDefault)
	d.sel = nil
	m.ed.lienzo.TypedRune(']')
	if n().Nombre != "Elipse 1" {
		t.Error("«]» no elige el objeto")
	}

	// Escape: la herramienta, la selección y, ya sin nada, el diálogo, que pregunta.
	m.tocar("Rombo")
	m.tecla(fyne.KeyEscape)
	if d.herr != herrSeleccionar || len(d.seleccion()) != 1 {
		t.Error("el primer Escape no suelta solo la herramienta")
	}
	m.tecla(fyne.KeyEscape)
	if len(d.seleccion()) != 0 || !m.ed.dial.Abierto() {
		t.Error("el segundo no suelta solo la selección")
	}
	m.tecla(fyne.KeyEscape)
	if !m.ed.dial.Abierto() {
		t.Fatal("con cambios sin guardar, Escape cierra sin preguntar")
	}
	m.tocar("Descartar")
	if m.ed.dial.Abierto() || m.f.Serializar() != `<p>Hola</p>` {
		t.Errorf("descartar no cierra o toca el documento: %s", m.f.Serializar())
	}
	// Sin cambios no hay nada que preguntar.
	m.abrir()
	m.tecla(fyne.KeyEscape)
	if m.ed.dial.Abierto() {
		t.Error("sin cambios, Escape no cierra")
	}
}

// TestElTabulador pasa por los tiradores amarillos antes de salir del lienzo.
func TestElTabuladorPasaPorLosTiradores(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, escritorio)
	m.tocar("Triángulo")
	m.tecla(fyne.KeyReturn)
	l, x := m.ed.lienzo, m.ed.d.presente.Capas[0].Nodos[0].X
	if !l.AcceptsTab() {
		t.Fatal("con un triángulo elegido, el tabulador se salta su tirador")
	}
	m.tecla(fyne.KeyTab)
	if l.AcceptsTab() || !strings.Contains(l.AccessibilityLabel(), m.ed.d.tr("slides.shape.adjust", i18n.Vars{"n": 1})) {
		t.Errorf("en el último tirador, el lienzo se llama %q", l.AccessibilityLabel())
	}
	m.tecla(fyne.KeyLeft)
	n := m.ed.d.presente.Capas[0].Nodos[0]
	if !strings.HasPrefix(n.Forma, "triangle:") || n.X != x {
		t.Errorf("la flecha deja la forma %q en %v, y estaba en %v", n.Forma, n.X, x)
	}
	m.tecla(fyne.KeyEscape)
	m.tecla(fyne.KeyLeft)
	if n = m.ed.d.presente.Capas[0].Nodos[0]; n.X != x-1 {
		t.Errorf("suelto el tirador, la flecha deja la forma en %v, y estaba en %v", n.X, x)
	}
}

// TestElDedoDibujaMueveYEstira: en un táctil no hay MouseDown. Un toque elige, y arrastrar
// dibuja, mueve o estira por un asa; un tirón de la zona de alrededor desplaza, no dibuja.
func TestElDedoDibujaMueveYEstira(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, fyne.NewSize(390, 844))
	l, d := m.ed.lienzo, m.ed.d
	dedo := func(puntos ...[2]float64) {
		for i := 1; i < len(puntos); i++ {
			p, q := m.en(puntos[i-1][0], puntos[i-1][1]), m.en(puntos[i][0], puntos[i][1])
			l.Dragged(&fyne.DragEvent{Position: q, Dragged: fyne.NewDelta(q.X-p.X, q.Y-p.Y)})
		}
		l.DragEnd()
	}
	d.herr = "rect"
	dedo([2]float64{100, 100}, [2]float64{150, 150}, [2]float64{300, 250})
	n := func() *escena.Nodo { return d.presente.Capas[0].Nodos[0] }
	if d.nombres() != "Rectángulo 1" || n().X != 100 || n().W != 200 || n().H != 150 {
		t.Fatalf("el dedo dibuja %+v", n())
	}
	dedo([2]float64{200, 175}, [2]float64{230, 175}, [2]float64{240, 185})
	if n().X != 140 || n().Y != 110 {
		t.Errorf("el dedo mueve a %v, %v", n().X, n().Y)
	}
	dedo([2]float64{340, 260}, [2]float64{360, 280}, [2]float64{400, 300})
	if n().W != 260 || n().H != 190 {
		t.Errorf("el asa deja %v × %v", n().W, n().H)
	}
	l.Tapped(&fyne.PointEvent{Position: m.en(600, 30)})
	if len(d.seleccion()) != 0 {
		t.Error("tocar el vacío no suelta la selección")
	}
	l.Tapped(&fyne.PointEvent{Position: m.en(200, 200)})
	if len(d.seleccion()) != 1 {
		t.Error("tocar la forma no la elige")
	}
	// Con el gesto a medias, el sistema se lo queda: no debe quedar nada.
	pasos := len(d.pasado)
	l.Dragged(&fyne.DragEvent{Position: m.en(260, 260), Dragged: fyne.NewDelta(20, 20)})
	l.CancelarArrastre()
	if len(d.pasado) != pasos || d.gesto != nil || d.escena() != d.presente {
		t.Error("un gesto cancelado cambia el dibujo")
	}
}

// TestElPanelCambiaLoElegido: el texto, el tamaño, el relleno y el grosor se aplican al salir
// del campo como UN paso; el panel sigue a lo elegido; las capas se renombran, se ocultan y se
// bloquean, y la lista de objetos elige.
func TestElPanelCambiaLoElegido(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, escritorio)
	d := m.ed.d
	escribir := func(rotulo, texto string) {
		t.Helper()
		e, ok := m.mando(rotulo).(*ui.Entrada)
		if !ok {
			t.Fatalf("«%s» no es un campo", rotulo)
		}
		m.w.Canvas().Focus(e)
		e.PonerTexto(texto)
		m.w.Canvas().Focus(m.ed.lienzo)
	}
	escribir("Título", "Plano de la nave")
	escribir("Ancho del lienzo", "800")
	if e := d.presente; e.Titulo != "Plano de la nave" || e.Ancho != 800 || len(d.pasado) != 2 {
		t.Fatalf("el lienzo queda %q de %v con %d pasos", e.Titulo, e.Ancho, len(d.pasado))
	}
	escribir("Ancho del lienzo", "no es un número")
	if d.presente.Ancho != 800 || m.mando("Ancho del lienzo").(*ui.Entrada).Texto() != "800" {
		t.Error("un ancho que no es un número no vuelve al de antes")
	}

	m.tocar("Rectángulo")
	m.tecla(fyne.KeyReturn)
	n := func() *escena.Nodo { return d.presente.Capas[0].Nodos[0] }
	pasos := len(d.pasado)
	escribir("Ancho", "200")
	escribir("Giro (grados)", "15")
	escribir("Grosor de línea", "6")
	if n().W != 200 || n().Rot != 15 || n().Estilo == nil || *n().Estilo.Grosor != 6 || len(d.pasado) != pasos+3 {
		t.Errorf("la forma queda %+v con %d pasos más", n(), len(d.pasado)-pasos)
	}
	muestra := m.mando("Relleno de la forma").(*editor.MuestraCinta)
	muestra.AlElegir("#dc2626")
	if n().Estilo.Relleno != "#dc2626" || muestra.Color != "#dc2626" {
		t.Errorf("el relleno es %q y la muestra enseña %q", n().Estilo.Relleno, muestra.Color)
	}
	// Un campo a medias se aplica antes que lo que se pulse después.
	e := m.mando("Ancho").(*ui.Entrada)
	m.w.Canvas().Focus(e)
	e.PonerTexto("300")
	m.tocar("Rombo")
	if n().W != 300 || d.herr != "diamond" {
		t.Errorf("lo escrito a medias se pierde: %v", n().W)
	}
	m.tecla(fyne.KeyEscape)

	m.tocar("Añadir capa")
	if len(d.presente.Capas) != 2 || d.capa == "capa1" {
		t.Fatal("no se añade la capa")
	}
	escribir("Nombre de la capa 2", "Cotas")
	if d.presente.Capas[1].Nombre != "Cotas" {
		t.Errorf("la capa se llama %q", d.presente.Capas[1].Nombre)
	}
	m.tocar("Mostrar la capa Cotas")
	m.tocar("Bloquear la capa Cotas")
	if c := d.presente.Capas[1]; c.Visible || !c.Bloqueada {
		t.Errorf("la capa queda %+v", c)
	}
	m.tocar("Mostrar la capa Cotas")
	m.tocar("Bloquear la capa Cotas")
	if c := d.presente.Capas[1]; !c.Visible || c.Bloqueada {
		t.Errorf("la capa queda %+v", c)
	}
}

// TestDescargarElDibujo: el SVG y el PDF salen con el nombre de la web y lo que se está viendo.
func TestDescargarElDibujo(t *testing.T) {
	test.NewTempApp(t)
	f := folioCon(t, `<p>Hola</p>`)
	f.ctx.T = traductorDeParidad(t)
	bajados := map[string]string{}
	f.GuardarFichero = func(nombre string, datos []byte) { bajados[nombre] = string(datos) }
	w := test.NewTempWindow(t, f)
	w.Resize(escritorio)
	m := &mesaDibujo{camara: camara{t: t, w: w}, f: f}
	m.abrir()
	m.ed.d.lienzo(func(e *escena.Escena) { e.Titulo = "Plano: planta 1ª" })
	m.tocar("Rectángulo")
	m.tecla(fyne.KeyReturn)
	m.tocar("Descargar SVG")
	m.tocar("Descargar PDF")
	nombres := make([]string, 0, len(bajados))
	for n := range bajados {
		nombres = append(nombres, n)
	}
	slices.Sort(nombres)
	if len(nombres) != 2 {
		t.Fatalf("se ha bajado %v", nombres)
	}
	if svg := bajados[nombres[1]]; nombres[1] != rico.NombreDibujo("Plano: planta 1ª", "svg") || svg != escena.SVG(m.ed.d.presente, escena.Opciones{}) || !strings.Contains(svg, `width="640"`) {
		t.Errorf("el SVG es %q: %.200s", nombres[1], svg)
	}
	if pdf := bajados[nombres[0]]; !strings.HasPrefix(pdf, "%PDF-") {
		t.Errorf("el PDF es %q: %.20q", nombres[0], pdf)
	}
}

// TestComentarElDibujo: el formulario solo está en un dibujo del documento; apunta a la forma
// elegida o a un punto, no deja comentar una forma sin guardar, y manda el ancla de la web. En
// el panel, el hilo dice a qué señala, lleva al dibujo y se marca si ya no existe.
func TestComentarElDibujo(t *testing.T) {
	cuerpo := rico.Dibujo{ID: "dib-1", Escena: escenaDePrueba(t), Etiqueta: "Dibujo"}.HTML()
	s := &servicioDocs{rol: "editor", html: `<p>Antes</p>` + cuerpo + `<p>Después</p>`}
	a, f := abrirParaEscribir(t, s)
	f.ctx.T = traductorDeParidad(t)
	w := test.NewTempWindow(t, a.Objeto())
	w.Resize(escritorio)
	m := &mesaDibujo{camara: camara{t: t, w: w, a: a}, f: f}
	m.abrir()
	enviar := func(texto string) {
		t.Helper()
		m.ed.panel.comentario.area.PonerTexto(texto)
		m.tocar("Comentar")
	}
	estado := func() string { return m.ed.panel.comentario.estado.Texto }
	m.ed.panel.comentario.x, m.ed.panel.comentario.y = 12.34, 56
	enviar("Aquí falta algo")
	m.ed.d.sel = []string{"r"}
	m.ed.cambio()
	enviar("  Más ancho  ")
	if estado() != "Comentario añadido" || m.ed.panel.comentario.area.Texto() != "" {
		t.Errorf("al enviarlo dice %q y deja %q", estado(), m.ed.panel.comentario.area.Texto())
	}
	s.mu.Lock()
	comentados := slices.Clone(s.comentados)
	s.fallo = http.StatusInternalServerError
	s.mu.Unlock()
	if quiero := []string{
		`{"anchor":{"dibujo":"dib-1","x":12.3,"y":56,"text":"12.3, 56"},"body":"Aquí falta algo"}`,
		`{"anchor":{"dibujo":"dib-1","nodo":"r","text":"Rectángulo"},"body":"Más ancho"}`,
	}; !slices.Equal(comentados, quiero) {
		t.Errorf("lo comentado:\n%q\nquiero:\n%q", comentados, quiero)
	}
	enviar("Otro")
	if estado() != "No se pudo añadir el comentario" || m.ed.panel.comentario.area.Texto() != "Otro" {
		t.Errorf("con el servicio caído dice %q y deja %q", estado(), m.ed.panel.comentario.area.Texto())
	}
	m.tocar("Estrella")
	m.tecla(fyne.KeyReturn)
	if !inerte(m.mando("Comentar")) || !m.ed.panel.comentario.nota.Visible() {
		t.Error("se puede comentar una forma que el documento aún no tiene")
	}

	for _, c := range []struct {
		a                api.AnclaDibujo
		figura, huerfano bool
	}{
		{api.AnclaDeForma("dib-1", "r", "x"), true, false},
		{api.AnclaDeForma("dib-1", "o", "dentro del grupo"), true, false},
		{api.AnclaDeForma("dib-1", "ya-no", "x"), true, true},
		{api.AnclaDePunto("dib-1", 3, 4), true, false},
		{api.AnclaDePunto("dib-9", 3, 4), false, true},
	} {
		if figura, huerfano := f.EstadoAnclaDibujo(c.a); figura != c.figura || huerfano != c.huerfano {
			t.Errorf("%+v: figura %v, huérfano %v", c.a, figura, huerfano)
		}
	}
	f.IrADibujo("dib-1")
	if a, b := f.orden(); a != (punto{1, 0}) || b != (punto{1, 1}) {
		t.Errorf("ir al dibujo deja la selección en %v, %v", a, b)
	}
}

// TestUnDibujoNuevoNoSeComenta: ni uno sin insertar, ni donde no se puede guardar.
func TestUnDibujoNuevoNoSeComenta(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, escritorio)
	if m.f.ComentarDibujo = func(string, destinoDibujo, string, func(error)) {}; m.ed.panel.comentario != nil {
		t.Error("un dibujo sin insertar tiene formulario de comentarios")
	}
	m.tecla(fyne.KeyEscape)
	m.abrir()
	if m.ed.panel.comentario != nil {
		t.Error("un dibujo sin insertar tiene formulario de comentarios")
	}
}

// TestElDibujoAjenoOSinPermisoNoSeAbre: uno de una versión más nueva no se abre —guardarlo
// borraría lo que no se entiende— y en un documento de solo lectura tampoco; uno que ha
// borrado otra persona mientras se dibujaba vuelve al cursor.
func TestElDibujoAjenoOSinPermisoNoSeAbre(t *testing.T) {
	m := nuevaMesa(t, `<p>Hola</p>`, escritorio)
	m.tecla(fyne.KeyEscape)
	f := m.f
	if !f.Cargar(`<p>Hola</p>` + dibujoCon("") + `<p>Fin</p>`) {
		t.Fatal("no se carga")
	}
	antes := f.Serializar()
	if ed := f.abrirDibujo(f.bloques[1].Ilustracion); ed != nil || f.Serializar() != antes {
		t.Error("se ha abierto un dibujo de una versión más nueva")
	}
	d := rico.Dibujo{ID: "dib-1", Escena: escenaDePrueba(t), Etiqueta: "Dibujo"}
	f.Cargar(`<p>Hola</p>` + d.HTML() + `<p>Fin</p>`)
	f.ctx.SoloLectura = true
	if ed := f.abrirDibujo(f.bloques[1].Ilustracion); ed != nil {
		t.Error("se edita un dibujo de un documento de solo lectura")
	}
	f.ctx.SoloLectura = false

	// El doble clic sobre la figura la abre.
	c := f.cajas[1]
	ox, oy := f.pag.origen()
	f.pag.DoubleTapped(&fyne.PointEvent{Position: fyne.NewPos(ox+(c.izq+c.ancho/2)*f.escala(), oy+(c.y+c.alto/2)*f.escala())})
	if m.w.Canvas().Overlays().Top() == nil {
		t.Error("el doble clic no abre el dibujo")
	}
	m.cerrar()

	m.abrir()
	m.raton(0, [2]float64{70, 50}, [2]float64{80, 60})
	f.Cargar(`<p>Hola</p>`)
	m.tocar("Aplicar")
	if il, _ := m.guardada(); il.Atomico.ID != "dib-1" {
		t.Errorf("lo que se estaba dibujando se pierde: %s", f.Serializar())
	}
}

// TestElDibujoSeVe saca las capturas (SYTUE_CAPTURA_EDITOR_DIBUJO, prefijo de los PNG) y
// comprueba lo que una captura no perdona: nada se sale del diálogo.
func TestElDibujoSeVe(t *testing.T) {
	d := rico.Dibujo{ID: "dib-1", Escena: escenaDePrueba(t), Etiqueta: "Dibujo"}
	for _, c := range []struct {
		nombre string
		tam    fyne.Size
	}{{"escritorio", escritorio}, {"bajo", fyne.NewSize(1024, 640)}, {"telefono", fyne.NewSize(390, 844)}} {
		m := nuevaMesa(t, `<p>Hola</p>`+d.HTML()+`<p>Fin</p>`, c.tam)
		m.tecla(fyne.KeyEscape)
		m.f.ComentarDibujo = func(_ string, _ destinoDibujo, _ string, listo func(error)) { listo(errors.New("no")) }
		m.f.GuardarFichero = func(string, []byte) {}
		m.abrir()
		m.ed.d.sel = []string{"r"}
		m.ed.cambio()
		guardarPNGDe(t, m, c.nombre)
		if c.nombre == "telefono" {
			m.ed.dial.Desplazador().ScrollToBottom()
			guardarPNGDe(t, m, c.nombre+"-abajo")
		}
		drv := fyne.CurrentApp().Driver()
		for _, o := range m.todos() {
			l, ok := o.(interface{ AccessibilityLabel() string })
			if _, toca := o.(fyne.Tappable); !ok || !toca || l.AccessibilityLabel() == "" {
				continue
			}
			if p := drv.AbsolutePositionForObject(o); p.X < -0.5 || p.X+o.Size().Width > c.tam.Width+0.5 {
				t.Errorf("%s: «%s» se sale por el lado: de %v a %v", c.nombre, l.AccessibilityLabel(), p.X, p.X+o.Size().Width)
			}
		}
	}
}

func guardarPNGDe(t *testing.T, m *mesaDibujo, nombre string) {
	t.Helper()
	fyne.DoAndWait(func() {})
	clave := "SYTUE_CAPTURA_DIBUJO_" + strings.ToUpper(strings.ReplaceAll(nombre, "-", "_"))
	if os.Getenv(clave) == "" {
		return
	}
	guardarPNG(t, m.w.Canvas().Capture(), clave)
}

// BenchmarkArrastrarEnElDibujo es un fotograma del gesto con sesenta objetos: mover uno,
// rasterizar la escena entera y ponerla. Tiene que caber en un fotograma, o el objeto iría
// detrás del ratón.
func BenchmarkArrastrarEnElDibujo(b *testing.B) {
	test.NewTempApp(b)
	d := sesionDePrueba(b)
	for i := range 60 {
		x, y := float64(20+(i%10)*60), float64(20+(i/10)*60)
		d.dibujar([]herramienta{"rect", "ellipse", "star"}[i%3], pt(x, y), pt(x+40, y+40))
	}
	l := nuevoLienzoDibujo(d, "Lienzo", func() {})
	w := test.NewTempWindow(b, l)
	w.Resize(fyne.NewSize(960, 600))
	d.herr = herrSeleccionar
	d.pulsar(pt(40, 40), "", 5, false)
	b.ResetTimer()
	for i := range b.N {
		d.arrastrar(pt(40+float64(i%200), 60), 5)
		l.Refresh()
	}
}
