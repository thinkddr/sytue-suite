// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestBuscarOrdenarYFijarAlbumes: lo escrito filtra sin tildes, los fijados van delante y
// lo fijado se guarda en el dispositivo.
func TestBuscarOrdenarYFijarAlbumes(t *testing.T) {
	a, _ := appViva(t, 3)
	a.Ir(RutaAlbumes)
	a.alb.lista = []api.Album{{ID: "a", Title: "Ávila"}, {ID: "b", Title: "Boda"}, {ID: "c", Title: "Cabo de Gata"}}
	a.alb.cargando = false
	a.pintar()
	ver := func() []string { ts, _, _ := recorrerAlbumes(a.scroll.Content); return ts }
	a.alternarFijado("c")
	if got := ver(); len(got) != 3 || got[0] != "Cabo de Gata" {
		t.Fatalf("con «Cabo de Gata» fijado se ven %q", got)
	}
	if a.leerPersonal(claveAlbumesFijados) != `["c"]` {
		t.Errorf("guardado %q", a.leerPersonal(claveAlbumesFijados))
	}
	a.campoBuscarAlbum.PonerTexto("avila")
	if got := ver(); !slices.Equal(got, []string{"Ávila"}) {
		t.Fatalf("buscando «avila» se ven %q", got)
	}
	a.campoBuscarAlbum.PonerTexto("nada")
	a.pintar()
	if !seLee(a.scroll.Content, a.v.T.T("albums.noResults", i18n.Vars{"query": "nada"})) {
		t.Error("sin coincidencias no se dice")
	}
}

// TestElVisorRecorreLasDelAlbumQueSeVen: ordenadas y filtradas, como en la página.
func TestElVisorRecorreLasDelAlbumQueSeVen(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(s.fotos)
	abrirAlbum(t, a, s, "m1", ids[2], ids[0], ids[3])
	a.ordenarEl("m1")(fotosAntiguas)
	quiero := idsDe(ordenarFotos(a.uno.fotos, fotosAntiguas, a.v.T.Locale()))
	if got := idsDe(a.visiblesDelAlbum()); !slices.Equal(got, quiero) || slices.Equal(got, idsDe(a.uno.fotos)) {
		t.Fatalf("se ven %v", got)
	}
	a.abrirVisor(desdeAlbum, 0)
	if got := idsDe(a.vis.lista()); !slices.Equal(got, quiero) {
		t.Errorf("el visor recorre %v", got)
	}
}

// TestPasarAOtroAlbumSeDeshace: vuelven aquí y salen del otro, menos la que ya estaba en él.
func TestPasarAOtroAlbumSeDeshace(t *testing.T) {
	a, s := appViva(t, 5)
	ids := idsDe(s.fotos)
	s.albumes["m2"] = []string{ids[1]} // esta ya estaba en el otro
	abrirAlbum(t, a, s, "m1", ids[0], ids[1], ids[2])
	marcar(a, ids[0], ids[1])
	a.pasarSeleccionA(api.Album{ID: "m2", Title: "Mar"})
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.albumes["m1"], ids[2:3]) || !slices.Contains(s.albumes["m2"], ids[0]) {
		t.Fatalf("m1 %v, m2 %v", s.albumes["m1"], s.albumes["m2"])
	}
	deshacerUltimo(t, a)
	slices.Sort(s.albumes["m1"])
	if !slices.Equal(s.albumes["m1"], ids[:3]) || !slices.Equal(s.albumes["m2"], ids[1:2]) {
		t.Fatalf("tras deshacer m1 %v y m2 %v", s.albumes["m1"], s.albumes["m2"])
	}
}

// conAlbumDeSubida abre «m1» en una app con Drive, y anota lo que entra en él.
func conAlbumDeSubida(t *testing.T) (*App, *driveFalso, *[]string) {
	t.Helper()
	d := &driveFalso{}
	a := appConCopia(t, nuevaGaleria(t), d)
	var entran []string
	resto := d.resto
	d.resto = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/albums/m1/assets" {
			entran = append(entran, "nueva")
			_, _ = w.Write([]byte(`{"added":1}`))
			return
		}
		resto.ServeHTTP(w, r)
	})
	a.Arrancar()
	a.AbrirAlbum("m1")
	esperar(t, "el álbum no se abre", func() bool { return a.uno.fotos != nil })
	return a, d, &entran
}

// TestSubirAlAlbumAbierto: lo que se suelta en la página de un álbum se sube y entra en él,
// y lo que no es una imagen se dice.
func TestSubirAlAlbumAbierto(t *testing.T) {
	a, d, entran := conAlbumDeSubida(t)
	dir := t.TempDir()
	foto, pdf := filepath.Join(dir, "IMG_1.jpg"), filepath.Join(dir, "carta.pdf")
	for _, r := range []string{foto, pdf} {
		if err := os.WriteFile(r, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a.subirA(encargoSubida{rutas: []string{foto, pdf}, album: a.albumDeSubida()})
	esperar(t, "la subida no acaba", func() bool { return a.sub == nil && len(*entran) == 1 })
	if d.subidos["IMG_1.jpg"] != "x" || len(d.subidos) != 1 {
		t.Fatalf("subidos %v", d.subidos)
	}
	esperar(t, "no se dice que una quedó fuera", func() bool {
		return slices.Contains(titulos(a), a.v.T.T("gallery.skippedFiles", i18n.Vars{"count": 1}))
	})
}

// TestReintentarSubeSoloLasQueFallaron: la que no está en el disco falla; cuando aparece,
// «Reintentar» sube esa y no repite la otra.
func TestReintentarSubeSoloLasQueFallaron(t *testing.T) {
	d := &driveFalso{}
	a := appConCopia(t, nuevaGaleria(t), d)
	a.Arrancar()
	dir := t.TempDir()
	bien, falta := filepath.Join(dir, "a.jpg"), filepath.Join(dir, "b.jpg")
	if err := os.WriteFile(bien, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.subir([]string{bien, falta})
	esperar(t, "no se dice cuántas fallaron", func() bool {
		return a.sub == nil && slices.Contains(titulos(a), a.v.T.T("gallery.uploadFailedCount", i18n.Vars{"count": 1}))
	})
	if err := os.WriteFile(falta, []byte("b"), 0o600); err != nil {
		t.Fatal(err)
	}
	deshacerUltimo(t, a) // el botón del aviso: aquí, «Reintentar»
	esperar(t, "no se reintentó", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return a.sub == nil && d.subidos["b.jpg"] == "b" })
	if len(d.subidos) != 2 {
		t.Fatalf("se volvió a subir la que ya estaba: %v", d.subidos)
	}
}

// TestPararUnaSubida: acaba la foto en curso, no empieza otra y dice por dónde se quedó.
func TestPararUnaSubida(t *testing.T) {
	a, _, _ := conAlbumDeSubida(t)
	a.sub = &subidaEnCurso{total: 3}
	a.pararSubida()
	var res resultadoSubida
	if ids := a.subirCadaUna(t.Context(), a.sub, []string{"a.jpg", "b.jpg", "c.jpg"}, &res); len(ids) != 0 {
		t.Fatalf("parada, subió %v", ids)
	}
	s := a.sub
	s.hechas, a.sub = 1, nil
	a.subidaAcabada(encargoSubida{}, s, res, nil)
	if quiero := a.v.T.T("gallery.uploadStopped", i18n.Vars{"done": 1, "total": 3}); !slices.Contains(titulos(a), quiero) {
		t.Fatalf("avisos %q; quiero %q", titulos(a), quiero)
	}
}

// TestSoltarMasDuranteUnaSubidaEspera: lo que se suelta con una tanda en marcha sube cuando
// acaba, como en la web. Antes se perdía sin decirlo. Y «Parar» también para lo que espera:
// lo cuenta entre lo que falta y borra sus temporales.
//
// VISTO EN ROJO (2026-12-28): sin `siguienteTanda` al acabar, b.jpg no sube nunca; sin
// `vaciarCola` en pararSubida, el aviso dice «1 de 3» y el temporal se queda.
func TestSoltarMasDuranteUnaSubidaEspera(t *testing.T) {
	d := &driveFalso{}
	a := appConCopia(t, nuevaGaleria(t), d)
	a.Arrancar()
	dir := t.TempDir()
	una, otra := filepath.Join(dir, "a.jpg"), filepath.Join(dir, "b.jpg")
	for _, r := range []string{una, otra} {
		if err := os.WriteFile(r, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// `alAcabar` corre con la primera todavía en marcha.
	a.subirA(encargoSubida{rutas: []string{una}, alAcabar: func() { a.subir([]string{otra}) }})
	esperar(t, "la segunda tanda no sube", func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return a.sub == nil && d.subidos["a.jpg"] == "x" && d.subidos["b.jpg"] == "x"
	})

	s, limpia := &subidaEnCurso{total: 3}, false
	a.sub = s
	a.subirA(encargoSubida{rutas: []string{otra}, alAcabar: func() { limpia = true }})
	if limpia || len(a.enCola) != 1 {
		t.Fatalf("no espera: %d en cola", len(a.enCola))
	}
	a.pararSubida()
	s.hechas, a.sub = 1, nil
	a.subidaAcabada(encargoSubida{}, s, resultadoSubida{}, nil)
	if quiero := a.v.T.T("gallery.uploadStopped", i18n.Vars{"done": 1, "total": 4}); !limpia || len(a.enCola) != 0 || !slices.Contains(titulos(a), quiero) {
		t.Fatalf("parada: %d en cola, temporal borrado %v, avisos %q", len(a.enCola), limpia, titulos(a))
	}
}

// TestPegarUnaImagenLaSube: con nombre «Imagen pegada…», y sin dejar el temporal.
func TestPegarUnaImagenLaSube(t *testing.T) {
	d := &driveFalso{}
	a := appConCopia(t, nuevaGaleria(t), d)
	a.Arrancar()
	antes := leerImagenPegada
	t.Cleanup(func() { leerImagenPegada = antes })
	leerImagenPegada = func(context.Context) ([]byte, error) { return []byte("png"), nil }
	t.Setenv("TMPDIR", t.TempDir())
	a.pegarImagen()
	esperar(t, "no se subió la imagen pegada", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return a.sub == nil && len(d.subidos) == 1 })
	for nombre := range d.subidos {
		if !strings.HasSuffix(nombre, ".png") || strings.Contains(nombre, ":") {
			t.Errorf("se llama %q", nombre)
		}
	}
	if restos, _ := os.ReadDir(os.TempDir()); len(restos) != 0 {
		t.Errorf("queda el temporal: %v", restos)
	}
	leerImagenPegada = func(context.Context) ([]byte, error) { return nil, nil }
	n := len(a.avisos.Avisos())
	a.pegarImagen()
	if a.sub != nil || len(a.avisos.Avisos()) != n {
		t.Error("pegar sin imagen hizo algo")
	}
}

// TestLasTeclasDeLaSeleccion: Ctrl+A marca lo cargado, F es el corazón y Supr, la papelera;
// en un álbum, Supr las quita de él.
func TestLasTeclasDeLaSeleccion(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(s.fotos)
	a.marcarTodo()
	if len(a.marcadas()) != 4 {
		t.Fatalf("marcadas %d de 4", len(a.marcadas()))
	}
	a.salirDeSeleccion()
	a.runaSuelta('f')
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if contar(s.servicioFalso, "DELETE ")+contar(s.servicioFalso, "PUT ") != 0 {
		t.Fatal("sin nada marcado las teclas hicieron algo")
	}
	marcar(a, ids[1])
	a.runaSuelta('f')
	fyne.DoAndWait(func() {})
	if contar(s.servicioFalso, "PUT /api/v1/assets/"+ids[1]+"/favorite") != 1 {
		t.Fatal("F no cambió el corazón de la marcada")
	}
	marcar(a, ids[1])
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete})
	fyne.DoAndWait(func() {})
	if contar(s.servicioFalso, "DELETE /api/v1/assets/"+ids[1]) != 1 {
		t.Fatal("Supr no mandó la marcada a la papelera")
	}
	abrirAlbum(t, a, s, "m1", ids[0], ids[2])
	marcar(a, ids[2])
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete})
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.albumes["m1"], ids[:1]) || contar(s.servicioFalso, "DELETE /api/v1/assets/"+ids[2]) != 0 {
		t.Fatalf("en el álbum queda %v", s.albumes["m1"])
	}
}

// TestLasFavoritasDeLaBarraSeDeshacen: vuelve el corazón de las que cambiaron y solo de
// ellas, también en la lista del álbum.
func TestLasFavoritasDeLaBarraSeDeshacen(t *testing.T) {
	a, s := appViva(t, 4)
	for i := range s.fotos {
		s.fotos[i].Favorite = i == 0
	}
	ids := idsDe(s.fotos)
	abrirAlbum(t, a, s, "m1", ids...)
	marcar(a, ids[0], ids[1])
	a.favoritasDeLaSeleccion()
	fyne.DoAndWait(func() {})
	if !a.uno.fotos[0].Favorite || !a.uno.fotos[1].Favorite {
		t.Fatal("el corazón no se ve en el álbum")
	}
	deshacerUltimo(t, a)
	if !a.uno.fotos[0].Favorite || a.uno.fotos[1].Favorite {
		t.Fatal("deshacer no devolvió cada corazón a como estaba")
	}
}

// TestElVisorPasaALaSiguiente: quitar del álbum desde el visor enseña la siguiente, la
// anterior si era la última, y se cierra cuando no queda ninguna.
func TestElVisorPasaALaSiguiente(t *testing.T) {
	a, s := appViva(t, 3)
	ids := idsDe(s.fotos)
	abrirAlbum(t, a, s, "m1", ids...)
	a.abrirVisor(desdeAlbum, 1)
	for _, quiero := range []string{ids[2], ids[0]} {
		f, _ := a.vis.foto()
		a.quitarDelAlbum(f)
		fyne.DoAndWait(func() {})
		if a.vis == nil || !enLaFoto(a.vis, quiero) {
			t.Fatalf("tras quitar %s el visor no está en %s", f.ID, quiero)
		}
	}
	f, _ := a.vis.foto()
	a.quitarDelAlbum(f)
	fyne.DoAndWait(func() {})
	if a.vis != nil {
		t.Fatal("sin fotos, el visor sigue abierto")
	}
	deshacerUltimo(t, a)
	if !slices.Contains(s.albumes["m1"], ids[0]) {
		t.Errorf("«Deshacer» no la volvió a meter: %v", s.albumes["m1"])
	}
}

// TestAlCerrarElVisorSeVuelveALaUltimaVista: con el foco en ella.
func TestAlCerrarElVisorSeVuelveALaUltimaVista(t *testing.T) {
	a, w := appDePrueba(t, &servicioFalso{fotos: fotosDelServicio(30), porPagina: 100})
	a.Arrancar()
	a.abrirEnGaleria(a.g.fotos[2].ID)
	for range 20 {
		a.siguiente()
	}
	quiero := a.g.fotos[22].ID
	test.WidgetRenderer(a.vis.capa)
	a.salirDelVisor()
	m, ok := w.Canvas().Focused().(*Miniatura)
	if !ok || m.Foto.ID != quiero {
		t.Fatalf("el foco está en %T; quiero la foto %s", w.Canvas().Focused(), quiero)
	}
	if a.scroll.Offset.Y == 0 {
		t.Error("la página no ha bajado hasta ella")
	}
}
