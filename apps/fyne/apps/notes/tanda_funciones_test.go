// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// notaTexto es una nota de texto del cuaderno «Mudanza».
func notaTexto(id, titulo, contenido string) api.Note {
	return api.Note{ID: id, NotebookID: "c1", Kind: "text", Title: titulo, Content: contenido}
}

// entradaCon es el campo con ese nombre en lo que haya encima, o nil.
func entradaCon(w fyne.Window, rotulo string) *ui.Entrada {
	var e *ui.Entrada
	recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Entrada); ok && e == nil && (rotulo == "" || x.Rotulo == rotulo) {
			e = x
		}
	})
	return e
}

// TestJuntarNotasYDeshacer: lo escrito acaba en la primera, las demás
// se borran después de guardarla, y «Deshacer» las devuelve todas.
func TestJuntarNotasYDeshacer(t *testing.T) {
	notas := []api.Note{notaTexto("a", "Lista", "<p>Uno</p>"), notaTexto("b", "Más", "<p>Dos</p>"), notaTexto("c", "Otra", "<p>Tres</p>")}
	for i := range notas {
		notas[i].Position = i
	}
	p, _ := eligiendoNotas(t, notas, 0, 1)
	falso := contra(t, p, nil, notas...)
	p.juntarElegidas(p.lote, p.lote.elegidas())
	esperar(t, func() bool { return len(p.notas) == 2 })
	cuerpo := fmt.Sprint(falso.ultima(t, "PUT /notes/a")["content"])
	if !strings.Contains(cuerpo, "Uno") || !strings.Contains(cuerpo, "Dos") {
		t.Fatalf("la nota junta se guarda con %q", cuerpo)
	}
	rutas := falso.rutas()
	if slices.Index(rutas, "PUT /notes/a") > slices.Index(rutas, "DELETE /notes/b") {
		t.Fatalf("la otra se borra antes de guardar la primera: %v", rutas)
	}
	if ids(p.notas) != "a,c" {
		t.Fatalf("quedan %s", ids(p.notas))
	}
	deshacerFuera(t, p)
	if ids(p.notas) != "a,b,c" || !strings.Contains(p.notas[0].Contenido, "Uno") || strings.Contains(p.notas[0].Contenido, "Dos") {
		t.Fatalf("deshecho queda %s con %q", ids(p.notas), p.notas[0].Contenido)
	}
}

// TestDividirCreaAntesDeRecortar: si crear una de las partes falla, la original no se toca.
func TestDividirCreaAntesDeRecortar(t *testing.T) {
	p, falso, w := conVentana(t, 1280, 800, nil, notaTexto("a", "Viaje", "<h2>Ida</h2><p>Tren</p><h2>Vuelta</h2><p>Avión</p>"))
	falso.sinCrear = true
	n, _ := p.nota("a")
	if !p.puedeDividir(n) {
		t.Fatal("una nota con dos títulos no se ofrece dividir")
	}
	partir := func() {
		p.dividir(n)
		esperar(t, func() bool { return w.Canvas().Overlays().Top() != nil })
		pulsarRotulo(t, w, p.tr.T("note.split", nil))
	}
	partir()
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	if slices.Contains(falso.rutas(), "PUT /notes/a") {
		t.Fatal("sin las partes creadas, se ha recortado la original")
	}
	// Y cuando sí se crean, cada apartado es una nota.
	falso.sinCrear = false
	esperar(t, func() bool { return w.Canvas().Overlays().Top() == nil })
	partir()
	esperar(t, func() bool {
		a, _ := p.nota("a")
		return len(p.notas) == 2 && strings.Contains(a.Contenido, "Tren") && !strings.Contains(a.Contenido, "Avión")
	})
}

// TestReemplazarEnElCuadernoYDeshacer: cambia las notas que coinciden y ninguna más, y un solo
// «Deshacer» las devuelve.
func TestReemplazarEnElCuadernoYDeshacer(t *testing.T) {
	bloqueada := notaTexto("c", "Casa", "<p>casa</p>")
	bloqueada.Data = []byte(`{"bloqueada":true}`)
	p, falso, w := conVentana(t, 1280, 800, nil,
		notaTexto("a", "Casa nueva", "<p>La casa de Ana</p>"), notaTexto("b", "Otra", "<p>Nada</p>"), bloqueada)
	p.dialogoReemplazar()
	entradaCon(w, p.tr.T("editor.find", nil)).PonerTexto("casa")
	entradaCon(w, p.tr.T("editor.replaceWith", nil)).PonerTexto("piso")
	pulsarRotulo(t, w, p.tr.T("editor.replaceAll", nil))
	esperar(t, func() bool { return slices.Contains(falso.rutas(), "PUT /notes/a") })
	esperar(t, func() bool { n, _ := p.nota("a"); return n.Titulo == "piso nueva" })
	if n, _ := p.nota("a"); !strings.Contains(n.Contenido, "La piso de Ana") {
		t.Fatalf("queda %q", n.Contenido)
	}
	for _, r := range []string{"PUT /notes/b", "PUT /notes/c"} {
		if slices.Contains(falso.rutas(), r) {
			t.Fatalf("se ha escrito %s", r)
		}
	}
	esperar(t, func() bool { return p.hist.SiguienteDeshacer() != "" })
	deshacerFuera(t, p)
	if n, _ := p.nota("a"); n.Titulo != "Casa nueva" || !strings.Contains(n.Contenido, "La casa de Ana") {
		t.Fatalf("deshecho queda %q / %q", n.Titulo, n.Contenido)
	}
}

// TestFavoritosDelCarril: marcar un cuaderno lo pone arriba, con su nombre, y se recuerda.
func TestFavoritosDelCarril(t *testing.T) {
	p, _, w := conVentana(t, 1280, 800, nil)
	fav := p.tr.T("sidebar.favourites", nil)
	if slices.Contains(textosInternos(w.Content()), fav) {
		t.Fatal("sin favoritos se pinta su apartado")
	}
	p.alternarFavorito(p.cuadernos[1])
	textos := textosInternos(w.Content())
	if !slices.Contains(textos, fav) || !slices.Equal(p.recuerdos.favoritos, []string{"c2"}) {
		t.Fatalf("favoritos %v, textos %q", p.recuerdos.favoritos, textos)
	}
	p.alternarFavorito(p.cuadernos[1])
	if len(p.recuerdos.favoritos) != 0 || slices.Contains(textosInternos(w.Content()), fav) {
		t.Fatal("quitarlo no lo quita")
	}
}

// TestBloqueoPorInactividad: pasado el plazo sin tocar nada se cierra el cifrado; con actividad,
// no. El reloj es el de la pared: el portátil suspendido cuenta. VISTO EN ROJO (2026-12-24)
// contando el plazo en segundos: se cierra antes de tiempo.
func TestBloqueoPorInactividad(t *testing.T) {
	p, _, _ := conVentana(t, 1280, 800, nil, notaTexto("a", "Secreto", "<p>x</p>"))
	p.activo.Cifrado, p.cuadernos[0].Cifrado = true, true
	p.clave = make([]byte, 32)
	p.recuerdos.autobloqueo = 5
	p.vigilarInactividad()
	ahora := p.inactivo.ultima
	p.mirarInactividad(ahora.Add(4*time.Minute), false)
	if p.bloqueado {
		t.Fatal("se cierra antes de tiempo")
	}
	p.mirarInactividad(ahora.Add(6*time.Minute), false)
	esperar(t, func() bool { return p.bloqueado && p.clave == nil })
	for _, n := range p.notas {
		if n.Titulo != "" || n.Contenido != "" {
			t.Fatalf("cerrado queda en memoria %q", n.Titulo)
		}
	}
}

// TestModoConcentracion: solo queda el texto y cómo salir.
func TestModoConcentracion(t *testing.T) {
	p, _, w := conVentana(t, 1280, 800, nil, notaTexto("a", "Lista", "<p>Uno</p>"))
	carril := p.tr.T("sidebar.search", nil)
	p.alternarConcentracion()
	textos := textosInternos(w.Content())
	if slices.Contains(textos, carril) || !slices.Contains(textos, p.tr.T("note.focusExit", nil)) || !slices.Contains(textos, "Lista") {
		t.Fatalf("concentrado pinta %q", textos)
	}
	p.alternarConcentracion()
	if !slices.Contains(textosInternos(w.Content()), carril) {
		t.Fatal("al salir no vuelve el carril")
	}
}

// TestIrACreaLaNota: con algo escrito, la última opción la crea en el cuaderno abierto.
func TestIrACreaLaNota(t *testing.T) {
	p, falso, w := conVentana(t, 1280, 800, map[string]string{
		"POST /notebooks/c1/notes": `{"id":"n9","notebook_id":"c1","kind":"text","title":"Comprar cinta"}`,
	})
	p.abrirIrA()
	e := entradaCon(w, "")
	e.PonerTexto("Comprar cinta")
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	esperar(t, func() bool { return slices.Contains(falso.rutas(), "POST /notebooks/c1/notes") })
	if got := falso.ultima(t, "POST /notebooks/c1/notes")["title"]; got != "Comprar cinta" {
		t.Fatalf("se crea con %v", got)
	}
	// Se cierra el diálogo y la nota queda lista para escribir.
	esperar(t, func() bool {
		return w.Canvas().Overlays().Top() == nil && p.edicion != nil && p.edicion.nota == "n9"
	})
}

// TestElMesDelDiario: empieza en lunes, pinta cada día una vez y pulsar uno lo abre.
func TestElMesDelDiario(t *testing.T) {
	ds := diasDelMes(time.Date(2026, 10, 14, 0, 0, 0, 0, time.Local))
	if len(ds) != 31 || ds[0].Day() != 1 || ds[30].Day() != 31 {
		t.Fatalf("octubre: %d días, de %v a %v", len(ds), ds[0], ds[len(ds)-1])
	}
	// 31 de enero + un mes es febrero, no marzo.
	if m := mesVecino(time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local), 1); m.Month() != time.February || m.Day() != 28 {
		t.Fatalf("un mes después del 31 de enero es %v", m)
	}
}

// TestLosArchivosDelCuaderno: los de todas las notas, y «Imágenes» deja solo esas. VISTO EN
// ROJO (2026-12-24) sin el Cerrar de `AlCerrar`: no se quitaba con nada.
func TestLosArchivosDelCuaderno(t *testing.T) {
	const punto = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	con := notaTexto("a", "Obra", "")
	con.Data = []byte(`{"attachments":[{"id":"f1","name":"plano.png","size":70,"type":"image/png","dataUrl":"` + punto + `"},{"id":"f2","name":"contrato.pdf","size":2,"type":"application/pdf","dataUrl":"data:application/pdf;base64,AA=="}]}`)
	p, _, w := conVentana(t, 1280, 800, nil, con, notaTexto("b", "Nada", ""))
	p.dialogoArchivos()
	textos := func() []string { return textosInternos(w.Canvas().Overlays().Top()) }
	if x := textos(); !slices.Contains(x, "plano.png") || !slices.Contains(x, "contrato.pdf") {
		t.Fatalf("se ven %q", x)
	}
	// Con la miniatura aún sin leer también se puede pintar.
	_ = w.Canvas().Capture()
	recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if s, ok := o.(*ui.Segmentado); ok {
			s.Elegir(1)
		}
	})
	if x := textos(); !slices.Contains(x, "plano.png") || slices.Contains(x, "contrato.pdf") {
		t.Fatalf("en «Imágenes» se ven %q", x)
	}
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("cerrarlo no lo quita")
	}
	p.dialogoArchivos()
	recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == p.tr.T("note.open", nil)+": Obra" && p.lienzo.Seleccionada == "" {
			b.AlPulsar()
		}
	})
	esperar(t, func() bool { return w.Canvas().Overlays().Top() == nil && p.lienzo.Seleccionada == "a" })
}

// TestElIndiceMarcaDondeEstas: el último título que ha pasado por arriba, y al final de la nota,
// el último. En un cuaderno cifrado no se ofrece copiar enlaces.
func TestElIndiceMarcaDondeEstas(t *testing.T) {
	largo := strings.Repeat("<p>Una línea más.</p>", 40)
	p, _, _ := conVentana(t, 1280, 700, nil, notaTexto("a", "Guía", "<h2>Uno</h2>"+largo+"<h2>Dos</h2>"+largo+"<h2>Tres</h2><p>Fin.</p>"))
	p.AppURL = func(r string) string { return "https://notes.example.eu" + r }
	p.activo.Vista, p.lienzo.Seleccionada, p.lienzo.Indice = VistaArbol, "a", "a"
	p.Repintar()
	marcada := func() string {
		out := ""
		for _, f := range p.lienzo.vivas["a"].filasIndice {
			if f.aqui {
				out += f.Rotulo
			}
		}
		return out
	}
	tar := p.lienzo.vivas["a"]
	y, ok := p.sitioDeBloque(tar, tar.filasIndice[1].bloque)
	if !ok {
		t.Fatal("no se sabe dónde está el segundo título")
	}
	for _, c := range []struct {
		y      float32
		quiere string
	}{{y + 1, "Dos"}, {y - 200, "Uno"}, {1e6, "Tres"}} {
		p.desplazador.ScrollToOffset(fyne.NewPos(0, c.y))
		p.desplazador.OnScrolled(p.desplazador.Offset) // desde el código, Fyne no lo llama
		if got := marcada(); got != c.quiere {
			t.Errorf("a %v se marca %q y toca %q", c.y, got, c.quiere)
		}
	}
	if tar.AlCopiarTitulo == nil {
		t.Error("no se puede copiar el enlace a un título")
	}
	p.activo.Cifrado = true
	p.Repintar()
	if p.lienzo.vivas["a"].AlCopiarTitulo != nil {
		t.Error("en un cuaderno cifrado se ofrece copiar el enlace a un título")
	}
}

// TestElObjetivoDePalabras guarda el número con lo demás de la nota, y vacío lo quita.
func TestElObjetivoDePalabras(t *testing.T) {
	n := notaTexto("a", "Artículo", "<p>Uno dos</p>")
	n.Data = []byte(`{"icon":"pin"}`)
	p, falso, w := conVentana(t, 1280, 800, nil, n)
	p.abrirEditor(p.notas[0])
	p.dialogoObjetivo("a", p.edicion.editor)
	entradaCon(w, "").PonerTexto("500")
	pulsarRotulo(t, w, p.tr.T("common.save", nil))
	esperar(t, func() bool { return slices.Contains(falso.rutas(), "PUT /notes/a") })
	datos := fmt.Sprint(falso.ultima(t, "PUT /notes/a")["data"])
	if !strings.Contains(datos, "objetivo_palabras:500") || !strings.Contains(datos, "icon:pin") {
		t.Fatalf("se guarda %s", datos)
	}
}

// TestRecientesDeLaBusqueda: sin repetir, la última arriba, y se pueden borrar.
func TestRecientesDeLaBusqueda(t *testing.T) {
	p, _, w := conVentana(t, 1280, 800, map[string]string{"GET /search": `{"notes":[{"id":"a","notebook_id":"c1","kind":"text","title":"Casa"}]}`})
	for _, q := range []string{"casa", "obra", "Casa"} {
		p.apuntarBusqueda(q)
	}
	if !slices.Equal(p.recuerdos.busquedas, []string{"Casa", "obra"}) {
		t.Fatalf("se recuerdan %q", p.recuerdos.busquedas)
	}
	p.irA(VistaBusqueda)
	textos := textosInternos(w.Content())
	if !slices.Contains(textos, "obra") || slices.Contains(textos, p.tr.T("search.empty", nil)) {
		t.Fatalf("la búsqueda sin estrenar pinta %q", textos)
	}
	pulsarRotulo(t, w, p.tr.T("search.clearRecent", nil))
	if len(p.recuerdos.busquedas) != 0 || slices.Contains(textosInternos(w.Content()), "obra") {
		t.Fatal("borrar las recientes no las borra")
	}
}
