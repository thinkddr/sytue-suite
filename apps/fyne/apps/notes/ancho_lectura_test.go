// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// hojaDelArbol deja el cuaderno en árbol con la nota «n1» abierta a todo el panel; su
// `data` es `datos` y el servicio devuelve `vuelta` al guardarla.
func hojaDelArbol(t *testing.T, datos, vuelta string) (*Pantalla, *servicioFalso) {
	t.Helper()
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, map[string]string{
		"PUT /notes/n1": `{"id":"n1","notebook_id":"c1","kind":"text","title":"Presupuesto","data":` + vuelta + `}`,
	}, api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Title: "Presupuesto", Data: json.RawMessage(datos)})
	p.activo.Vista = VistaArbol
	p.lienzo.Seleccionada = "n1"
	p.sincronizar()
	return p, falso
}

// entradaDelMenu es la entrada del «…» con ese texto, o nil.
func entradaDelMenu(m *ui.Menu, texto string) *ui.ElementoMenu {
	for _, e := range m.Elementos {
		if it, ok := e.(*ui.ElementoMenu); ok && it.Texto == texto {
			return it
		}
	}
	return nil
}

// hojaColocada pinta el lienzo en un panel de 1600 × 900 y dice dónde queda la hoja.
func hojaColocada(t *testing.T, p *Pantalla) (x, ancho, alto float32) {
	t.Helper()
	p.sincronizar()
	o := p.lienzo.Objeto(tema.Claro)
	o.Resize(fyne.NewSize(1600, 900))
	var hoja *Tarjeta
	recorrerInterno(o, func(x fyne.CanvasObject) {
		if tj, ok := x.(*Tarjeta); ok && hoja == nil {
			hoja = tj
		}
	})
	if hoja == nil {
		t.Fatal("el lienzo no pinta la hoja")
	}
	if hoja == o {
		return 0, hoja.Size().Width, hoja.Size().Height
	}
	return hoja.Position().X, hoja.Size().Width, hoja.Size().Height
}

// esperarDatos espera a que la nota «n1» se quede con la respuesta del servicio.
func esperarDatos(p *Pantalla, quiere bool) {
	for range 200 {
		fyne.DoAndWait(func() {})
		if n, _ := p.nota("n1"); anchoLectura(n.Datos) == quiere {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestLaHojaDelArbolSeEstrechaAlAnchoDeLectura: en árbol, el «…» de la hoja ofrece
// «Ancho de lectura» (tras «Configurar icono…», como NoteCard.tsx), que guarda
// `data.reading_width` sin perder el resto de `data`; con él, la hoja mide 46 rem, va
// centrada y sigue llegando abajo, y el «…» ofrece «Ancho completo», que quita la clave.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones, la paridad con la web (D-NOTA-04),
// donde la hoja ya se estrechaba. Guarda la entrada, lo que viaja, el ancho y la vuelta.
// VISTO EN ROJO (2026-12-05): sin el cambio el «…» no tiene la entrada y una nota con
// `reading_width` se pinta a los 1600 del panel.
func TestLaHojaDelArbolSeEstrechaAlAnchoDeLectura(t *testing.T) {
	p, falso := hojaDelArbol(t, `{"icon":"pin"}`, `{"icon":"pin","reading_width":true}`)
	tr := p.tr.T
	if _, ancho, _ := hojaColocada(t, p); ancho != 1600 {
		t.Fatalf("sin elegirlo la hoja mide %v, quiero todo el panel", ancho)
	}
	n, _ := p.nota("n1")
	m := p.menuNota(n, false)
	estrechar := entradaDelMenu(m, tr("note.readingWidth", nil))
	if estrechar == nil || entradaDelMenu(m, tr("note.fullWidth", nil)) != nil {
		t.Fatal("el «…» de la hoja no ofrece «Ancho de lectura»")
	}
	// Al final de la sección de organizar, tras «Guardar como plantilla».
	for i, e := range m.Elementos {
		if e == estrechar {
			if previa, ok := m.Elementos[i-1].(*ui.ElementoMenu); !ok || previa.Texto != tr("template.save", nil) {
				t.Error("«Ancho de lectura» no va detrás de «Guardar como plantilla»")
			}
		}
	}
	estrechar.AlPulsar()
	esperarRuta(t, falso, "PUT /notes/n1")
	if got, _ := json.Marshal(falso.ultima(t, "PUT /notes/n1")["data"]); string(got) != `{"icon":"pin","reading_width":true}` {
		t.Errorf("«Ancho de lectura» manda data %s", got)
	}
	esperarDatos(p, true)

	x, ancho, alto := hojaColocada(t, p)
	if ancho != 46*tema.Rem || x != (1600-ancho)/2 || alto != 900 {
		t.Errorf("con ancho de lectura la hoja va en x=%v, %v × %v; quiero los 46 rem de la web, centrada y hasta abajo", x, ancho, alto)
	}
	n, _ = p.nota("n1")
	ensanchar := entradaDelMenu(p.menuNota(n, false), tr("note.fullWidth", nil))
	if ensanchar == nil {
		t.Fatal("con ancho de lectura el «…» no ofrece «Ancho completo»")
	}
	falso.mu.Lock()
	falso.respuesta["PUT /notes/n1"] = `{"id":"n1","notebook_id":"c1","kind":"text","title":"Presupuesto","data":{"icon":"pin"}}`
	falso.mu.Unlock()
	antes := len(falso.rutas())
	ensanchar.AlPulsar()
	for i := 0; i < 200 && len(falso.rutas()) == antes; i++ {
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
	if got, _ := json.Marshal(falso.ultima(t, "PUT /notes/n1")["data"]); string(got) != `{"icon":"pin"}` {
		t.Errorf("«Ancho completo» manda data %s; quiero la clave fuera", got)
	}
}

// TestElAnchoDeLecturaEsSoloDeLaHoja: fuera de la hoja del árbol —la fila del árbol, una
// tarjeta de la lista— no hay entrada, y en una lista la nota con `reading_width` se
// pinta como siempre. Solo un `true` cuenta.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la tarjeta y la línea del diario ya tienen su ancho, como
// en la web («fuera de la hoja no hay ancho de lectura», ancho-lectura.test.tsx).
// VISTO EN ROJO (2026-12-05): con la entrada puesta sin mirar `Llenar`, sale también en
// la lista.
func TestElAnchoDeLecturaEsSoloDeLaHoja(t *testing.T) {
	p, _ := hojaDelArbol(t, `{"reading_width":true}`, `{}`)
	tr := p.tr.T
	n, _ := p.nota("n1")
	for _, clave := range []string{"note.readingWidth", "note.fullWidth"} {
		if entradaDelMenu(p.menuNota(n, true), tr(clave, nil)) != nil {
			t.Errorf("la fila del árbol ofrece %q", clave)
		}
	}
	p.activo.Vista = Lista
	p.lienzo.Seleccionada = ""
	p.sincronizar()
	for _, clave := range []string{"note.readingWidth", "note.fullWidth"} {
		if entradaDelMenu(p.menuNota(n, false), tr(clave, nil)) != nil {
			t.Errorf("la tarjeta de una lista ofrece %q", clave)
		}
	}
	for crudo, quiero := range map[string]bool{
		`{"reading_width":true}`: true, `{"reading_width":"true"}`: false,
		`{"reading_width":1}`: false, `[]`: false, ``: false, `{"icon":"pin"}`: false,
	} {
		if anchoLectura(json.RawMessage(crudo)) != quiero {
			t.Errorf("anchoLectura(%s) no es %v", crudo, quiero)
		}
	}
}

// TestElAnchoDeLecturaDeUnaNotaCifradaViajaSellado: en un cuaderno cifrado y abierto, la
// elección va DENTRO del criptograma con el resto de `data`; cerrado, la entrada no se
// puede pulsar (sin la clave no hay con qué sellarla).
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «No rompas el modo bóveda (ADR 0086, notas cifradas)».
// Guarda que la clave no sale en claro y que no se pierde el resto de `data`.
// VISTO EN ROJO (2026-12-05): con la entrada sin `Inerte`, en el cuaderno cerrado se
// podía pulsar.
func TestElAnchoDeLecturaDeUnaNotaCifradaViajaSellado(t *testing.T) {
	test.NewTempApp(t)
	clave := bytes.Repeat([]byte{7}, 32)
	in := api.NoteInput{Title: "secreta", Content: "<p>cuerpo</p>", Data: json.RawMessage(`{"icon":"key"}`)}
	if err := api.CifrarContenidoNota(clave, &in); err != nil {
		t.Fatal(err)
	}
	cruda := api.Note{ID: "n1", NotebookID: "c1", Kind: "text", ContentCipher: in.ContentCipher, Data: in.Data}
	p, falso := pantallaConServicio(t, map[string]string{"PUT /notes/n1": `{"id":"n1","notebook_id":"c1","kind":"text"}`}, cruda)
	p.activo.Cifrado, p.activo.Vista, p.clave = true, VistaArbol, clave
	p.notas = []Nota{p.deNota(cruda)}
	p.lienzo.Seleccionada = "n1"
	p.sincronizar()
	if err := p.alternarAnchoLectura("n1"); err != nil {
		t.Fatal(err)
	}
	falso.mu.Lock()
	cuerpo, _ := json.Marshal(falso.vistas[len(falso.vistas)-1].cuerpo)
	falso.mu.Unlock()
	if bytes.Contains(cuerpo, []byte("reading_width")) || bytes.Contains(cuerpo, []byte("key")) {
		t.Fatalf("la elección viaja en claro: %s", cuerpo)
	}
	var enviada api.NoteInput
	if err := json.Unmarshal(cuerpo, &enviada); err != nil {
		t.Fatal(err)
	}
	claro, err := api.DesempaquetarNota(clave, enviada.ContentCipher)
	if err != nil || !bytes.Contains(claro.Data, []byte(`"reading_width":true`)) || !bytes.Contains(claro.Data, []byte(`"icon":"key"`)) {
		t.Fatalf("dentro del criptograma va data %s (%v)", claro.Data, err)
	}

	p.clave, p.bloqueado = nil, true
	p.notas = []Nota{p.deNota(cruda)}
	n, _ := p.nota("n1")
	if e := entradaDelMenu(p.menuNota(n, false), p.tr.T("note.readingWidth", nil)); e == nil || !e.Inerte {
		t.Error("en el cuaderno cerrado «Ancho de lectura» se puede pulsar")
	}
}

// TestLasHerramientasDeLaHojaOfrecenAnchoCompleto: escribiendo en la hoja del árbol, las
// herramientas del editor llevan «Ancho completo» encendido; pulsarlo estrecha la hoja
// (lo mismo que el «…») y lo apaga. En una tarjeta de la lista no está.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones, la paridad con la barra de la web
// (`onAncho` de RichText.tsx), que lo ofrece sin salir del texto.
// VISTO EN ROJO (2026-12-05): sin `AlAncho` el botón no está disponible en la hoja.
func TestLasHerramientasDeLaHojaOfrecenAnchoCompleto(t *testing.T) {
	p, falso := hojaDelArbol(t, `{}`, `{"reading_width":true}`)
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	if p.edicion == nil {
		t.Fatal("no se ha abierto el editor")
	}
	ed := p.edicion.editor
	accion := accionDeLaBarra(ed, "anchoCompleto")
	if accion == nil || !accion.a.vale() || accion.a.rotulo != p.tr.T("editor.fullWidth", nil) {
		t.Fatal("en la hoja las herramientas no ofrecen «Ancho completo»")
	}
	ed.refrescarBarra()
	if !accion.bt.ConEstado || !accion.bt.Activo {
		t.Error("a todo el panel, «Ancho completo» no sale encendido")
	}
	accion.bt.AlPulsar()
	esperarRuta(t, falso, "PUT /notes/n1")
	esperarDatos(p, true)
	if got, _ := json.Marshal(falso.ultima(t, "PUT /notes/n1")["data"]); string(got) != `{"reading_width":true}` {
		t.Errorf("«Ancho completo» manda data %s", got)
	}
	ed.refrescarBarra()
	if accion.bt.Activo {
		t.Error("con la hoja estrecha, «Ancho completo» sigue encendido")
	}

	p.cerrarEditor()
	p.activo.Vista = Lista
	p.lienzo.Seleccionada = ""
	p.sincronizar()
	n, _ = p.nota("n1")
	p.abrirEditor(n)
	if p.edicion == nil {
		t.Fatal("no se ha abierto el editor en la lista")
	}
	if a := accionDeLaBarra(p.edicion.editor, "anchoCompleto"); a != nil && a.a.vale() {
		t.Error("en una tarjeta de la lista se ofrece «Ancho completo»")
	}
}

// accionDeLaBarra es la acción de la barra de formato con esa clave, o nil.
func accionDeLaBarra(ed *EditorNota, clave string) *itemBarra {
	for _, it := range ed.barraEd.items {
		if it.a.clave == clave {
			return it
		}
	}
	return nil
}
