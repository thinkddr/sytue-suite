// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLeerUnEnlaceEntrante: lo que `pages/index.astro` lee de la query, y el cuaderno de
// la dirección canónica `/notebooks/<id>` que redirige a ella.
func TestLeerUnEnlaceEntrante(t *testing.T) {
	casos := []struct {
		url    string
		quiero Entrante
		ok     bool
	}{
		{"sytue-notes:/?notebook=c1&note=n1&h=destino-2", Entrante{Cuaderno: "c1", Nota: "n1", Ancla: "destino-2"}, true},
		{"sytue-notes:/notebooks/c2?note=n7", Entrante{Cuaderno: "c2", Nota: "n7"}, true},
		{"sytue-notes:/?link=calendar_event:e1&label=Reuni%C3%B3n", Entrante{Vinculo: "calendar_event:e1", Rotulo: "Reunión"}, true},
		{"sytue-notes:/?action=create", Entrante{Crear: true}, true},
		{"sytue-notes:/?action=create&title=x", Entrante{}, false},
		{"sytue-notes:/", Entrante{}, false},
		{"sytue-notes:/ajustes", Entrante{}, false},
	}
	for _, c := range casos {
		u, err := url.Parse(c.url)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := LeerEntrante(u); got != c.quiero || ok != c.ok {
			t.Errorf("%s da %+v (%v), quiero %+v (%v)", c.url, got, ok, c.quiero, c.ok)
		}
	}
}

// TestUnEnlaceEntranteLlegaAntesDeCargar: el enlace llega con la app recién abierta,
// sin cuadernos todavía. Al cargarlos se abre el SUYO y no el primero, se selecciona su
// nota y, cuando están sus notas, se crea UNA nota vinculada del tipo que toca
// (`TIPO_POR_DESTINO`), con el rótulo de título y de enlace, que es lo que hace la web.
//
// VISTO EN ROJO (2026-09-24, en el frontal): sin `aplicarEntrante` en `cargarCuadernos`
// se abre «Mudanza», el primero; y sin quitar el enlace al usarlo, cargar las notas
// otra vez creaba una segunda nota vinculada.
func TestUnEnlaceEntranteLlegaAntesDeCargar(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"GET /notebooks":               `{"notebooks":[{"id":"c1","title":"Mudanza"},{"id":"c2","title":"Trabajo"}]}`,
		"GET /notebooks/c2/notes/page": `{"notes":[{"id":"n7","notebook_id":"c2","kind":"text"}]}`,
		"POST /notebooks/c2/notes":     `{"id":"n9","notebook_id":"c2","kind":"event","title":"Reunión"}`,
	})
	p.cuadernos, p.activo, p.notas = nil, Cuaderno{}, nil
	u, _ := url.Parse("sytue-notes:/notebooks/c2?note=n7&link=calendar_event:e1&label=Reuni%C3%B3n")
	if !p.AtenderEnlace(u) {
		t.Fatal("el enlace no se reconoce")
	}
	p.cargarCuadernos()
	creada := func() bool {
		return slices.Contains(falso.rutas(), "POST /notebooks/c2/notes")
	}
	// La nota vinculada se PREGUNTA (TestUnEnlaceNoCreaLaNotaSinPreguntar): aquí se dice que sí.
	esperar(t, func() bool {
		var preguntada bool
		fyne.DoAndWait(func() { preguntada = p.vinculoPendiente != nil })
		return preguntada
	})
	fyne.DoAndWait(p.aceptarVinculo)
	esperar(t, func() bool {
		var listo bool
		fyne.DoAndWait(func() { _, listo = p.nota("n9") })
		return listo && creada()
	})
	var activo string
	fyne.DoAndWait(func() { activo = p.activo.ID })
	if activo != "c2" {
		t.Fatalf("se ha abierto %q y no el cuaderno del enlace", activo)
	}
	c := falso.ultima(t, "POST /notebooks/c2/notes")
	links, _ := c["links"].([]any)
	l, _ := links[0].(map[string]any)
	if c["kind"] != "event" || c["title"] != "Reunión" || l["target_kind"] != "calendar_event" ||
		l["target_id"] != "e1" || l["label"] != "Reunión" {
		t.Errorf("la nota vinculada viaja con %v", c)
	}
	// Volver a cargar las notas no la crea otra vez.
	fyne.DoAndWait(func() { p.aplicarEntrante() })
	n := 0
	for _, r := range falso.rutas() {
		if strings.HasPrefix(r, "POST ") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("el enlace ha creado %d notas", n)
	}
}

// esperar espera a que algo que corre en segundo plano se cumpla, con un tope.
func esperar(t *testing.T, listo func() bool) {
	t.Helper()
	esperarDurante(t, 10*time.Second, listo)
}

// esperarDurante es esperar con otro tope, para lo que es lento a propósito.
func esperarDurante(t *testing.T, tope time.Duration, listo func() bool) {
	t.Helper()
	fin := time.Now().Add(tope)
	for !listo() {
		if time.Now().After(fin) {
			t.Fatal("no ha llegado a tiempo")
		}
		fyne.DoAndWait(func() {}) // lo que el fondo encoló con fyne.Do corre en esta rutina
		time.Sleep(10 * time.Millisecond)
	}
}

// TestElVinculoEsperaAlCuadernoCifrado: en un cuaderno cifrado cerrado la nota vinculada
// no se crea —la web espera a `!bloqueado`—, y abierto se pregunta. Aceptarla tampoco
// la manda: el cifrado v2 no lleva enlaces (`encrypted links require v3` en la web,
// ErrDatosCifradosNotas aquí), así que el enlace no sale ni en claro ni cifrado y se
// avisa del fallo en vez de crear una nota sin él.
func TestElVinculoEsperaAlCuadernoCifrado(t *testing.T) {
	_, clave, err := api.NuevoCifradoNotas("contraseña larga de prueba")
	if err != nil {
		t.Fatal(err)
	}
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks/c1/encrypted-notes": `{"id":"n9","notebook_id":"c1","kind":"event"}`,
	})
	p.activo.Cifrado, p.bloqueado = true, true
	u, _ := url.Parse("sytue-notes:/?link=calendar_event:e1&label=Reuni%C3%B3n")
	p.AtenderEnlace(u)
	fyne.DoAndWait(func() {})
	if r := falso.rutas(); len(r) != 0 {
		t.Fatalf("cerrado, el enlace ya ha pedido %v", r)
	}
	p.abrirCon("c1", clave)
	// Abierto, la nota se pregunta; se dice que sí.
	esperar(t, func() bool {
		var preguntada bool
		fyne.DoAndWait(func() { preguntada = p.vinculoPendiente != nil })
		return preguntada
	})
	fyne.DoAndWait(p.aceptarVinculo)
	esperar(t, func() bool {
		var avisado bool
		fyne.DoAndWait(func() { avisado = len(p.avisos.Avisos()) > 0 })
		return avisado
	})
	if r := falso.rutas(); len(r) != 0 {
		t.Errorf("el enlace ha salido hacia el cuaderno cifrado: %v", r)
	}
	if _, creada := p.nota("n9"); creada {
		t.Error("la nota vinculada se ha creado sin su enlace")
	}
}

// TestUnEnlaceNoCreaLaNotaSinPreguntar: un enlace `sytue-notes:…?link=` lo abre cualquier
// página, cualquier correo o cualquier otra app del teléfono. Con el cuaderno abierto y
// sus notas cargadas, atenderlo creaba la nota en el acto, con el título que trajera
// (NAT-05). Ahora queda preguntada y no se pide nada al servicio hasta que se acepta.
func TestUnEnlaceNoCreaLaNotaSinPreguntar(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks/c1/notes": `{"id":"n9","notebook_id":"c1","kind":"event","title":"Reunión"}`,
	})
	u, _ := url.Parse("sytue-notes:/?link=calendar_event:e1&label=Reuni%C3%B3n")
	if !p.AtenderEnlace(u) {
		t.Fatal("el enlace no se reconoce")
	}
	// Lo que el fondo fuera a pedir, que le dé tiempo a pedirlo.
	for range 30 {
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
	if r := falso.rutas(); len(r) != 0 {
		t.Fatalf("sin que nadie haya dicho que sí, el enlace ya ha pedido %v", r)
	}
}

// TestLaNuevaNotaDelWidgetSePreguntaYSeCrea: la acción «Nueva nota» del widget
// (`sytue-notes:/?action=create`) llega con la app recién abierta. Al cargar el cuaderno
// y sus notas se PREGUNTA —el enlace solo no escribe nada— y con el sí se crea UNA nota
// de texto en el cuaderno abierto, la de la barra.
func TestLaNuevaNotaDelWidgetSePreguntaYSeCrea(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"GET /notebooks":               `{"notebooks":[{"id":"c1","title":"Mudanza"}]}`,
		"GET /notebooks/c1/notes/page": `{"notes":[]}`,
		"POST /notebooks/c1/notes":     `{"id":"n9","notebook_id":"c1","kind":"text"}`,
	})
	p.cuadernos, p.activo, p.notas = nil, Cuaderno{}, nil
	u, _ := url.Parse("sytue-notes:/?action=create")
	if !p.AtenderEnlace(u) {
		t.Fatal("la acción del widget no se reconoce")
	}
	p.cargarCuadernos()
	esperar(t, func() bool {
		var preguntada bool
		fyne.DoAndWait(func() { preguntada = p.nuevaPendiente })
		return preguntada
	})
	posts := func() int {
		n := 0
		for _, r := range falso.rutas() {
			if strings.HasPrefix(r, "POST ") {
				n++
			}
		}
		return n
	}
	if posts() != 0 {
		t.Fatal("la nota se creó sin preguntar")
	}
	fyne.DoAndWait(p.aceptarNueva)
	esperar(t, func() bool { return posts() == 1 })
	if c := falso.ultima(t, "POST /notebooks/c1/notes"); c["kind"] != "text" {
		t.Fatalf("la nota nueva viaja con %v", c)
	}
	// Ni volver a cargar ni otro «sí» la crean otra vez.
	fyne.DoAndWait(func() { p.aplicarEntrante(); p.aceptarNueva() })
	if n := posts(); n != 1 {
		t.Fatalf("la acción ha creado %d notas", n)
	}
}

// TestUnTextoDeOtraAppSeGuardaEnUnaNota: «Nueva nota en Sytue Notepads», del menú Servicios
// de macOS, con la app recién abierta: espera al cuaderno, pregunta y crea UNA nota con el
// texto. Y ningún enlace puede traer ese texto. VISTO EN ROJO sin `aplicarTexto`, que lo
// dejaba esperando para siempre.
func TestUnTextoDeOtraAppSeGuardaEnUnaNota(t *testing.T) {
	p, falso := pantallaConServicio(t, map[string]string{
		"GET /notebooks":               `{"notebooks":[{"id":"c1","title":"Mudanza"}]}`,
		"GET /notebooks/c1/notes/page": `{"notes":[]}`,
		"POST /notebooks/c1/notes":     `{"id":"n9","notebook_id":"c1","kind":"text"}`,
	})
	p.cuadernos, p.activo, p.notas = nil, Cuaderno{}, nil
	fyne.DoAndWait(func() { p.Anotar("pan < leche\nhuevos") })
	p.cargarCuadernos()
	esperar(t, func() bool {
		var preguntada bool
		fyne.DoAndWait(func() { preguntada = p.vinculoPendiente != nil })
		return preguntada
	})
	const post = "POST /notebooks/c1/notes"
	if slices.Contains(falso.rutas(), post) {
		t.Fatal("la nota se creó sin preguntar")
	}
	fyne.DoAndWait(p.aceptarVinculo)
	esperar(t, func() bool { return slices.Contains(falso.rutas(), post) })
	if c := falso.ultima(t, post); c["kind"] != "text" || c["content"] != "<p>pan &lt; leche<br>huevos</p>" {
		t.Errorf("la nota viaja con %v", c)
	}
	fyne.DoAndWait(func() { p.aplicarEntrante(); p.aceptarVinculo() })
	if n := len(slices.DeleteFunc(falso.rutas(), func(r string) bool { return r != post })); n != 1 {
		t.Errorf("se han creado %d notas", n)
	}

	u, _ := url.Parse("sytue-notes:/?action=create&text=hola&texto=hola")
	if e, _ := LeerEntrante(u); e.texto != "" {
		t.Errorf("un enlace trae el texto %q", e.texto)
	}
}

// TestUnEnlaceAUnCuadernoQueNoEstabaEnLaLista: el aviso de una nota de un cuaderno creado o
// compartido después de abrir la app la abre igual, y si de verdad no está, se dice.
//
// VISTO EN ROJO: elegía esa nota en el cuaderno que hubiera abierto, donde no existe, y el aviso
// no llevaba a ningún sitio.
func TestUnEnlaceAUnCuadernoQueNoEstabaEnLaLista(t *testing.T) {
	p, _ := pantallaConServicio(t, map[string]string{
		"GET /notebooks":               `{"notebooks":[{"id":"c1","title":"Mudanza"},{"id":"c7","title":"Nuevo"}]}`,
		"GET /notebooks/c7/notes/page": `{"notes":[{"id":"z","notebook_id":"c7","kind":"text"}]}`,
	}, api.Note{ID: "a", NotebookID: "c1"})
	u, _ := url.Parse("sytue-notes:/?notebook=c7&note=z")
	p.AtenderEnlace(u)
	esperar(t, func() bool { return p.activo.ID == "c7" && len(p.notas) == 1 })
	if p.lienzo.Seleccionada != "z" || p.entrante != nil {
		t.Errorf("queda elegida %q y pendiente %v", p.lienzo.Seleccionada, p.entrante)
	}
	u, _ = url.Parse("sytue-notes:/?notebook=c8&note=y")
	p.AtenderEnlace(u)
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	if a := ultimoAviso(t, p); a.Titulo != p.tr.T("note.notebookGone", nil) || p.activo.ID != "c7" || p.lienzo.Seleccionada != "z" {
		t.Errorf("avisa %q, con el cuaderno %s y la nota %q", a.Titulo, p.activo.ID, p.lienzo.Seleccionada)
	}
}
