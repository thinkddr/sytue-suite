// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servicioVivo es servicioFalso con memoria: las recetas, las descripciones, los álbumes y
// la papelera que se le escriben son los que luego contesta.
type servicioVivo struct {
	*servicioFalso
	recetas map[string]string
	albumes map[string][]string
	// pierde son los ids cuya próxima escritura SÍ se hace pero contesta 502: la respuesta
	// que se pierde a la vuelta. niega, los que no se hacen.
	pierde, niega map[string]bool
	// antesDe corre al releer una foto: lo que otra persona guarda entre medias.
	antesDe func(*api.Photo)
	// escena contesta las variantes con un paisaje (capturas_test.go).
	escena bool
	// imagenes son las de algunas; las demás van a bandas. sinEllas son las que ya no están.
	imagenes map[string]image.Image
	sinEllas map[string]bool
}

func appViva(t *testing.T, n int) (*App, *servicioVivo) {
	t.Helper()
	s := &servicioVivo{
		servicioFalso: &servicioFalso{fotos: fotosDelServicio(n), porPagina: 100},
		recetas:       map[string]string{}, albumes: map[string][]string{}, pierde: map[string]bool{}, niega: map[string]bool{},
		imagenes: map[string]image.Image{}, sinEllas: map[string]bool{},
	}
	return appSobre(t, s), s
}

// appSobre es la app con ese servicio delante, ya en la galería.
func appSobre(t *testing.T, s http.Handler) *App {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	test.NewTempApp(t)
	a := Nueva(api.NewPhotos(srv.URL, nil, nil), vistaDePrueba(t, NuevaFototeca()), nil)
	a.v.TecaGrande = NuevaFototeca()
	a.IA = api.NewIA(srv.URL, nil, nil)
	a.Drive = api.NewDrive(srv.URL, nil, nil)
	a.lanzar = func(f func()) { f() }
	a.espera = 0
	reposo := reposoDeCerca
	reposoDeCerca = 0
	t.Cleanup(func() { reposoDeCerca = reposo })
	a.Arrancar()
	return a
}

func (s *servicioVivo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	s.mu.Lock()
	manejada := len(partes) >= 2 && s.conMemoria(w, r, partes)
	s.mu.Unlock()
	if !manejada {
		s.servicioFalso.ServeHTTP(w, r)
	}
}

func (s *servicioVivo) conMemoria(w http.ResponseWriter, r *http.Request, partes []string) bool {
	id, cola := partes[1], strings.Join(partes[2:], "/")
	if s.niega[r.Method+" "+id] {
		w.WriteHeader(http.StatusBadGateway)
		return true
	}
	if partes[0] == "assets" && (s.sinEllas[id] || posicion(s.fotos, id) < 0) {
		w.WriteHeader(http.StatusNotFound)
		return true
	}
	contestar := func(v any) {
		if s.pierde[id] && r.Method != http.MethodGet {
			delete(s.pierde, id)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	}
	de := func(ids []string) []api.Photo {
		out := make([]api.Photo, 0, len(ids))
		for _, id := range ids {
			out = append(out, s.fotos[posicion(s.fotos, id)])
		}
		return out
	}
	switch ruta := r.Method + " " + partes[0] + " " + cola; {
	case ruta == "GET assets ":
		f := &s.fotos[posicion(s.fotos, id)]
		if s.antesDe != nil {
			s.antesDe(f)
		}
		contestar(*f)
	case ruta == "PUT assets description":
		var c struct {
			Description string   `json:"description"`
			Tags        []string `json:"tags"`
		}
		_ = json.NewDecoder(r.Body).Decode(&c)
		f := &s.fotos[posicion(s.fotos, id)]
		f.Description, f.Tags = c.Description, c.Tags
		contestar(map[string]any{})
	case ruta == "GET assets recipe":
		receta := s.recetas[id]
		if receta == "" {
			receta = `{"version":1,"pasos":[]}`
		}
		contestar(map[string]any{"recipe": json.RawMessage(receta)})
	case ruta == "PUT assets recipe":
		var c struct{ Recipe json.RawMessage }
		_ = json.NewDecoder(r.Body).Decode(&c)
		s.recetas[id] = string(c.Recipe)
		contestar(map[string]string{"fingerprint": "abcabcabcabc"})
	case ruta == "GET albums ":
		contestar(map[string]any{"id": id, "title": "Verano", "count": len(s.albumes[id])})
	case ruta == "GET albums assets":
		contestar(map[string]any{"items": de(s.albumes[id])})
	case ruta == "POST albums assets":
		var c struct{ IDs []string }
		cuerpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(cuerpo, &c)
		for _, x := range c.IDs {
			if !slices.Contains(s.albumes[id], x) {
				s.albumes[id] = append(s.albumes[id], x)
			}
		}
		contestar(map[string]int{"added": len(c.IDs)})
	case r.Method == http.MethodDelete && partes[0] == "albums" && len(partes) == 4:
		if s.niega["quitar "+partes[3]] {
			w.WriteHeader(http.StatusBadGateway)
			return true
		}
		s.albumes[id] = slices.DeleteFunc(s.albumes[id], func(x string) bool { return x == partes[3] })
		w.WriteHeader(http.StatusNoContent)
	case strings.HasPrefix(ruta, "GET assets variants/"):
		s.pedido = append(s.pedido, ruta+" "+id)
		if m := s.imagenes[id]; m != nil {
			_, _ = w.Write(pngDe(m))
			return true
		}
		if s.escena {
			_, _ = w.Write(pngDe(escena(id, 1024, 768)))
			return true
		}
		_, _ = w.Write(pngDe(bandas(40, 20)))
	default:
		return false
	}
	return true
}

func (s *servicioVivo) receta(t *testing.T, id string) api.Receta {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	r := api.RecetaVacia()
	if s.recetas[id] != "" {
		if err := json.Unmarshal([]byte(s.recetas[id]), &r); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func marcar(a *App, ids ...string) {
	a.entrarEnSeleccion()
	for _, id := range ids {
		a.marcas().seleccion[id] = true
	}
	a.pintar()
}

func titulos(a *App) []string {
	out := make([]string, 0, len(a.avisos.Avisos()))
	for _, av := range a.avisos.Avisos() {
		out = append(out, av.Titulo)
	}
	return out
}

// deshacerUltimo pulsa «Deshacer» en el último aviso que lo ofrece.
func deshacerUltimo(t *testing.T, a *App) {
	t.Helper()
	for _, av := range slices.Backward(a.avisos.Avisos()) {
		if av.AlPulsarAccion != nil {
			av.AlPulsarAccion()
			fyne.DoAndWait(func() {})
			return
		}
	}
	t.Fatal("ningún aviso ofrece «Deshacer»")
}

// TestGirarVariasYRepetirNoGiraDosVeces: si la respuesta de una se pierde, la foto se
// queda marcada y se dice; repetir completa ESE giro, no pone otro. Y vale igual para el
// giro del visor.
func TestGirarVariasYRepetirNoGiraDosVeces(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(a.g.fotos[:3])
	s.pierde[ids[1]] = true
	ancho := a.g.fotos[0].Width
	marcar(a, ids...)
	a.girarSeleccion()
	fyne.DoAndWait(func() {})
	if sel := a.g.seleccion; len(sel) != 1 || !sel[ids[1]] {
		t.Fatalf("tenía que quedar marcada solo la que falló: %v", sel)
	}
	if got := titulos(a); !slices.Equal(got, []string{"Fotos giradas: 2", "Fotos que no se pudieron cambiar: 1"}) {
		t.Errorf("no dice cuántas salieron y cuántas no: %q", got)
	}
	if a.g.fotos[0].Height != ancho {
		t.Error("la foto girada conserva los lados de antes")
	}
	a.girarSeleccion()
	fyne.DoAndWait(func() {})
	if a.g.seleccion != nil {
		t.Errorf("con todas giradas se sale de la selección: %v", a.g.seleccion)
	}
	for _, id := range ids {
		if r := s.receta(t, id); !r.Igual(girada(api.RecetaVacia())) {
			t.Errorf("%s ha quedado con %v y tocaba un solo giro de 90", id, r.Pasos)
		}
	}
	// Después, girar otra vez SÍ es otro giro.
	marcar(a, ids[1])
	a.girarSeleccion()
	fyne.DoAndWait(func() {})
	if n := len(s.receta(t, ids[1]).Pasos); n != 2 {
		t.Errorf("un giro nuevo deja %d pasos, y eran 2", n)
	}

	f := a.g.fotos[3]
	s.pierde[f.ID] = true
	a.abrirEnGaleria(f.ID)
	a.girar()
	a.girar()
	fyne.DoAndWait(func() {})
	if r := s.receta(t, f.ID); !r.Igual(girada(api.RecetaVacia())) {
		t.Errorf("repetir el giro del visor deja %v", r.Pasos)
	}
}

// TestCopiarYPegarAjustes: por defecto se pega el color y no el encuadre, lo que tenía cada
// foto de geometría se queda, y «Deshacer» devuelve cada una a la suya.
func TestCopiarYPegarAjustes(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(a.g.fotos)
	s.recetas[ids[0]] = `{"version":1,"pasos":[{"tipo":"giro","params":{"grados":90}},{"tipo":"contraste","params":{"valor":0.3}}]}`
	s.recetas[ids[1]] = `{"version":1,"pasos":[{"tipo":"espejo","eje":"h"},{"tipo":"exposicion","params":{"valor":1}}]}`
	antes := s.receta(t, ids[1])

	marcar(a, ids[2])
	a.copiarAjustes()
	fyne.DoAndWait(func() {})
	if a.ajustes != nil {
		t.Fatal("una foto sin ajustes no tiene nada que copiar")
	}
	a.salirDeSeleccion()
	marcar(a, ids[0])
	a.copiarAjustes()
	fyne.DoAndWait(func() {})
	if a.ajustes == nil || !a.loteDeGaleria(a.g.fotos).HayAjustes {
		t.Fatal("copiados, la barra ofrece pegarlos")
	}
	a.salirDeSeleccion()

	marcar(a, ids[1], ids[2])
	a.pegarEnSeleccion(false)
	fyne.DoAndWait(func() {})
	if r := s.receta(t, ids[1]); len(r.Pasos) != 2 || r.Pasos[0].Tipo != api.PasoEspejo || valorDe(r, api.PasoContraste) != 0.3 || valorDe(r, api.PasoExposicion) != 0 {
		t.Errorf("pegar deja %v: tocaba su espejo y el contraste copiado", r.Pasos)
	}
	if r := s.receta(t, ids[2]); len(r.Pasos) != 1 || valorDe(r, api.PasoContraste) != 0.3 {
		t.Errorf("pegar en una sin tocar deja %v", r.Pasos)
	}
	deshacerUltimo(t, a)
	if r := s.receta(t, ids[1]); !r.Igual(antes) {
		t.Errorf("deshacer deja %v y tenía %v", r.Pasos, antes.Pasos)
	}
	marcar(a, ids[2])
	a.pegarEnSeleccion(true)
	fyne.DoAndWait(func() {})
	if r := s.receta(t, ids[2]); len(r.Pasos) != 2 || r.Pasos[0].Tipo != api.PasoGiro {
		t.Errorf("«con recorte y giro» deja %v", r.Pasos)
	}
}

func abrirAlbum(t *testing.T, a *App, s *servicioVivo, id string, fotos ...string) {
	t.Helper()
	s.albumes[id] = fotos
	a.albumes = []api.Album{{ID: "m1", Title: "Verano"}, {ID: "m2", Title: "Mar"}}
	a.AbrirAlbum(id)
	fyne.DoAndWait(func() {})
	if a.ruta != RutaAlbum || len(a.uno.fotos) != len(fotos) {
		t.Fatalf("el álbum no se ha abierto: %v %d", a.ruta, len(a.uno.fotos))
	}
}

// TestSeleccionDentroDeUnAlbum: quitar varias deja marcada la que no salió y se deshace;
// pasarlas a otro álbum entra primero y sale después.
func TestSeleccionDentroDeUnAlbum(t *testing.T) {
	a, s := appViva(t, 5)
	ids := idsDe(a.g.fotos)
	abrirAlbum(t, a, s, "m1", ids[0], ids[1], ids[2], ids[3])
	s.niega["quitar "+ids[1]] = true
	marcar(a, ids[0], ids[1])
	var otros albumesDelMenu
	a.loteDelAlbum().PedirAlbumes(func(al albumesDelMenu) { otros = al })
	if l := a.loteDelAlbum(); l.Suyas != 2 || l.AlTirar != nil || l.AlQuitar == nil || len(otros.Lista) != 1 || otros.Lista[0].ID != "m2" {
		t.Fatalf("la barra del álbum = %+v", l)
	}
	a.quitarSeleccionDelAlbum()
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.albumes["m1"], ids[1:4]) || len(a.uno.seleccion) != 1 || !a.uno.seleccion[ids[1]] {
		t.Fatalf("quedan %v, marcadas %v", s.albumes["m1"], a.uno.seleccion)
	}
	deshacerUltimo(t, a)
	if len(s.albumes["m1"]) != 4 || len(a.uno.fotos) != 4 {
		t.Fatalf("deshacer deja %v", s.albumes["m1"])
	}

	delete(s.niega, "quitar "+ids[1])
	a.salirDeSeleccion()
	marcar(a, ids[2], ids[3])
	s.niega["POST m2"] = true
	a.pasarSeleccionA(a.albumes[1])
	fyne.DoAndWait(func() {})
	if len(s.albumes["m1"]) != 4 || len(a.uno.seleccion) != 2 {
		t.Fatalf("si no entran en el otro no salen de este: %v, marcadas %v", s.albumes["m1"], a.uno.seleccion)
	}
	delete(s.niega, "POST m2")
	a.pasarSeleccionA(a.albumes[1])
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.albumes["m2"], ids[2:4]) || len(s.albumes["m1"]) != 2 || a.uno.seleccion != nil {
		t.Fatalf("m1 %v, m2 %v, marcadas %v", s.albumes["m1"], s.albumes["m2"], a.uno.seleccion)
	}
}

// TestAnyadirFotosDesdeElAlbum: las que ya están se ven y no se marcan; si la llamada
// falla, las elegidas siguen marcadas y «Añadir» otra vez las mete.
func TestAnyadirFotosDesdeElAlbum(t *testing.T) {
	a, s := appViva(t, 5)
	ids := idsDe(a.g.fotos)
	abrirAlbum(t, a, s, "m1", ids[0])
	a.anyadirDesdeElAlbum()
	fyne.DoAndWait(func() {})
	x := a.eligiendo
	if x == nil || len(x.teselas) != 5 || !x.teselas[0].Fija || x.teselas[1].Fija || !x.anyadir.Inerte {
		t.Fatalf("el diálogo no enseña la galería: %+v", x)
	}
	if x.teselas[0].AlPulsar != nil {
		t.Error("la que ya está no se marca")
	}
	x.alternar(1)
	x.alternar(3)
	if x.anyadir.Inerte || !x.teselas[1].Seleccionada {
		t.Fatal("con dos marcadas se puede añadir")
	}
	s.niega["POST m1"] = true
	x.confirmar()
	fyne.DoAndWait(func() {})
	if a.eligiendo != x || x.error == "" || len(x.marcadas) != 2 || x.anyadir.Cargando {
		t.Fatalf("al fallar sigue abierto con lo elegido: %v %q %v", a.eligiendo == x, x.error, x.marcadas)
	}
	delete(s.niega, "POST m1")
	x.confirmar()
	fyne.DoAndWait(func() {})
	if a.eligiendo != nil || len(a.uno.fotos) != 3 || !slices.Equal(s.albumes["m1"], []string{ids[0], ids[1], ids[3]}) {
		t.Fatalf("en el álbum %v (%d a la vista)", s.albumes["m1"], len(a.uno.fotos))
	}
}

// TestEditarEtiquetasNoPisaLoDeOtros: la escritura sustituye el conjunto, así que se relee
// antes: la etiqueta y la descripción que otra persona guardó entre medias se quedan, y se
// dice.
func TestEditarEtiquetasNoPisaLoDeOtros(t *testing.T) {
	a, s := appViva(t, 2)
	id := a.g.fotos[0].ID
	s.fotos[0].Tags, a.g.fotos[0].Tags = []string{"mar"}, []string{"mar"}
	a.abrirEnGaleria(id)
	a.vis.campoEtiqueta.PonerTexto(" #verano ")
	a.ponerEtiqueta()
	fyne.DoAndWait(func() {})
	if !slices.Equal(s.fotos[0].Tags, []string{"mar", "verano"}) || a.vis.campoEtiqueta.Texto() != "" || a.vis.aviso != a.v.Traduce("viewer.tagsSaved") {
		t.Fatalf("etiquetas %q, campo %q, aviso %q", s.fotos[0].Tags, a.vis.campoEtiqueta.Texto(), a.vis.aviso)
	}
	s.antesDe = func(f *api.Photo) { f.Description, f.Tags = "La cala", []string{"mar", "verano", "familia"} }
	a.quitarEtiqueta("mar")
	fyne.DoAndWait(func() {})
	if f := s.fotos[0]; !slices.Equal(f.Tags, []string{"verano", "familia"}) || f.Description != "La cala" {
		t.Errorf("quitar una ha pisado lo ajeno: %q %q", f.Tags, f.Description)
	}
	if a.vis.aviso != a.v.Traduce("viewer.tagsMerged") {
		t.Errorf("no avisa de que alguien había cambiado la ficha: %q", a.vis.aviso)
	}
	if f, _ := a.vis.foto(); f.Description != "La cala" || len(f.Tags) != 2 {
		t.Errorf("la ficha no enseña lo guardado: %+v", f)
	}

	// Un fallo no borra lo escrito.
	s.antesDe = nil
	s.niega["PUT "+id] = true
	a.vis.campoEtiqueta.PonerTexto("playa")
	a.ponerEtiqueta()
	fyne.DoAndWait(func() {})
	if a.vis.campoEtiqueta.Texto() != "playa" || a.vis.aviso != a.v.Traduce("viewer.tagsFailed") {
		t.Errorf("tras un fallo el campo dice %q y el aviso %q", a.vis.campoEtiqueta.Texto(), a.vis.aviso)
	}

	a.buscarEtiqueta("verano")
	fyne.DoAndWait(func() {})
	if a.vis != nil || a.ruta != RutaFotos || a.buscador.Texto() != "verano" {
		t.Errorf("pulsar una etiqueta tiene que buscarla: %v %q", a.ruta, a.buscador.Texto())
	}
}

// TestLaDescripcionCambiadaFueraNoSePisa: la primera vez se dice y lo escrito se queda; la
// segunda ya es a sabiendas. Y las etiquetas son las de ahora.
func TestLaDescripcionCambiadaFueraNoSePisa(t *testing.T) {
	a, s := appViva(t, 1)
	a.abrirEnGaleria(a.g.fotos[0].ID)
	s.antesDe = func(f *api.Photo) {
		if f.Description == "" {
			f.Description, f.Tags = "De otra persona", []string{"otra"}
		}
	}
	a.editarDescripcion()
	a.vis.campoDesc.PonerTexto("La mía")
	a.guardarDescripcion()
	fyne.DoAndWait(func() {})
	if s.fotos[0].Description != "De otra persona" || !a.vis.editandoDesc || a.vis.campoDesc.Texto() != "La mía" || a.vis.aviso != a.v.Traduce("viewer.descriptionChanged") {
		t.Fatalf("guardada %q, editando %v, aviso %q", s.fotos[0].Description, a.vis.editandoDesc, a.vis.aviso)
	}
	a.guardarDescripcion()
	fyne.DoAndWait(func() {})
	if s.fotos[0].Description != "La mía" || !slices.Equal(s.fotos[0].Tags, []string{"otra"}) || a.vis.editandoDesc {
		t.Fatalf("a la segunda: %q %q", s.fotos[0].Description, s.fotos[0].Tags)
	}
}

// TestElPase: sin bucle acaba en la última; en bucle vuelve a empezar; barajado las enseña
// todas una vez. Los ajustes se recuerdan por persona.
func TestElPase(t *testing.T) {
	a, _ := appViva(t, 4)
	recuerdo := almacenDePrueba{}
	a.Almacen = recuerdo
	a.abrirVisor(desdeGaleria, 2)
	a.alternarPase()
	if !a.vis.pase || a.vis.turno == nil {
		t.Fatal("el pase no ha empezado")
	}
	a.avanzarPase()
	if a.vis.i != 3 || !a.vis.pase {
		t.Fatalf("tras la tercera, la %d (pasando %v)", a.vis.i, a.vis.pase)
	}
	a.avanzarPase()
	if a.vis.i != 3 || a.vis.pase {
		t.Fatalf("sin bucle se para en la última: %d %v", a.vis.i, a.vis.pase)
	}
	a.cambiarPase(func(p *AjustesPase) { p.Bucle, p.Segundos = true, 7 })
	a.alternarPase()
	a.avanzarPase()
	if a.vis.i != 0 || a.vis.turnoSeg != 7 {
		t.Fatalf("en bucle, tras la última la primera: %d, cada %d s", a.vis.i, a.vis.turnoSeg)
	}
	a.cambiarPase(func(p *AjustesPase) { p.Aleatorio, p.Bucle = true, false })
	vistas := map[int]bool{a.vis.i: true}
	for range 3 {
		a.avanzarPase()
		vistas[a.vis.i] = true
	}
	a.avanzarPase()
	if len(vistas) != 4 || a.vis.pase {
		t.Errorf("barajado enseña %d de 4 y sigue %v", len(vistas), a.vis.pase)
	}
	if got := leerComoSeVe(recuerdo[ClaveVista]); got.Pase != (AjustesPase{Segundos: 7, Aleatorio: true}) {
		t.Errorf("se recuerda %+v", got.Pase)
	}
	a.cerrarVisor()
}

// TestDescargarReducidaYCopiarLaImagen: la reducida solo se ofrece si es más pequeña que la
// foto y lleva el tamaño en el nombre; copiar pide la grande y la pone en PNG.
func TestDescargarReducidaYCopiarLaImagen(t *testing.T) {
	a, s := appViva(t, 1)
	a.g.fotos[0].Width, a.g.fotos[0].Height, a.g.fotos[0].Name = 4032, 3024, "IMG_1.heic"
	f := a.g.fotos[0]
	if n := len(reducidasDe(api.Photo{Width: 3000, Height: 2000})); n != 1 || len(reducidasDe(f)) != 2 || len(reducidasDe(api.Photo{Width: 800, Height: 600})) != 0 {
		t.Fatal("solo se ofrecen los tamaños menores que la foto")
	}
	var nombre string
	a.Guardar = func(n string, _ []byte) (string, error) { nombre = n; return n, nil }
	a.abrirEnGaleria(f.ID)
	a.descargarReducida(f, reducidas[0])
	fyne.DoAndWait(func() {})
	if nombre != "IMG_1 (2048).png" || !slices.Contains(s.vistas(), "GET assets variants/previa "+f.ID) {
		t.Errorf("guardada como %q; pedido %q", nombre, s.vistas())
	}

	var copiada []byte
	vieja := ponerImagen
	t.Cleanup(func() { ponerImagen = vieja })
	ponerImagen = func(_ context.Context, png []byte) error { copiada = png; return nil }
	a.copiarImagen(f)
	fyne.DoAndWait(func() {})
	if _, formato, err := image.DecodeConfig(bytes.NewReader(copiada)); err != nil || formato != "png" {
		t.Errorf("al portapapeles va %q (%v)", formato, err)
	}
	if a.vis.copiando || a.vis.aviso != a.v.Traduce("viewer.imageCopied") {
		t.Errorf("copiando %v, aviso %q", a.vis.copiando, a.vis.aviso)
	}
	ponerImagen = func(context.Context, []byte) error { return io.ErrUnexpectedEOF }
	a.copiarImagen(f)
	fyne.DoAndWait(func() {})
	if a.vis.aviso != a.v.Traduce("viewer.copyImageFailed") {
		t.Errorf("si no se puede, se dice: %q", a.vis.aviso)
	}
}

// TestComparar: el encuadre es el mismo en las dos; con dos, la que no se elige va a la
// papelera; con tres es una eliminatoria y no se tira nada hasta el final.
func TestComparar(t *testing.T) {
	a, s := appViva(t, 4)
	ids := idsDe(a.g.fotos)
	marcar(a, ids[0], ids[1])
	if l := a.loteDeGaleria(a.g.fotos); l.Comparar == nil || l.Suyas != 2 {
		t.Fatal("con dos marcadas se ofrece comparar")
	}
	var sobran []string
	c := a.comparar(a.g.fotos[:3], func(_ api.Photo, s []api.Photo) { sobran = idsDe(s) })
	fyne.DoAndWait(func() {})
	if c.imagenes[ids[0]] == nil || c.imagenes[ids[1]] == nil {
		t.Fatal("no han llegado las dos fotos")
	}
	c.lados[1].Resize(fyne.NewSize(400, 300))
	c.lados[1].Scrolled(&fyne.ScrollEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(400, 150)}, Scrolled: fyne.Delta{DY: 40}})
	if e := c.encuadre; e.Z <= 1 || e.X >= 0 {
		t.Errorf("la rueda amplía hacia el puntero: %+v", e)
	}
	c.lados[0].TypedRune('0')
	if c.encuadre != encajada {
		t.Errorf("el 0 la encaja: %+v", c.encuadre)
	}
	c.quedarse(c.duelo[1])
	if sobran != nil || c.duelo[1].ID != ids[1] || c.duelo[0].ID != ids[2] {
		t.Fatalf("la elegida no cambia de lado y entra la tercera: %v %v", c.duelo[0].ID, c.duelo[1].ID)
	}
	c.quedarse(c.duelo[1])
	if !slices.Equal(sobran, []string{ids[0], ids[2]}) {
		t.Fatalf("sobran %v", sobran)
	}

	a.compararSeleccion()
	fyne.DoAndWait(func() {})
	if n := contar(s.servicioFalso, "DELETE /api/v1/assets/"); n != 0 {
		t.Fatalf("abrir la comparación no tira nada: %d", n)
	}
}

// TestLasRepetidasSeComparanYSeQuedaLaElegida ata la comparación al grupo de repetidas.
func TestLasRepetidasSeComparanYSeQuedaLaElegida(t *testing.T) {
	a, s := appViva(t, 3)
	a.Ir(RutaRepetidas)
	a.rep = estadoRepetidas{grupos: [][]api.Photo{slices.Clone(s.fotos[:2])}}
	a.pintar()
	if botonDeLaPantalla(PantallaRepetidas(a.v, a.datosRepetidas()), a.v.Traduce("gallery.compare")) == nil {
		t.Fatal("el grupo no ofrece «Comparar»")
	}
	a.quedarse(a.rep.grupos[0], s.fotos[1])
	fyne.DoAndWait(func() {})
	if ver, _ := a.gruposRepetidos(); contar(s.servicioFalso, "DELETE /api/v1/assets/"+s.fotos[0].ID) != 1 || len(ver) != 0 {
		t.Fatalf("pedido %q", s.vistas())
	}
}

// ---- El editor ----

func abrirEditorVivo(t *testing.T, a *App) *estadoEditor {
	t.Helper()
	a.AbrirEditor(a.g.fotos[0], "")
	fyne.DoAndWait(func() {})
	if a.ed == nil || !a.ed.editable() {
		t.Fatal("el editor no ha cargado")
	}
	return a.ed
}

// TestElEditorRehace: rehacer devuelve lo deshecho y un cambio nuevo lo olvida.
func TestElEditorRehace(t *testing.T) {
	a, _ := appViva(t, 1)
	e := abrirEditorVivo(t, a)
	a.moverAjuste(api.PasoContraste, 0.25)
	a.espejarMarco("h")
	a.deshacerEditor()
	if len(e.receta.Pasos) != 1 {
		t.Fatalf("deshacer deja %v", e.receta.Pasos)
	}
	a.rehacerEditor()
	if len(e.receta.Pasos) != 2 || e.receta.Pasos[0].Tipo != api.PasoEspejo { // la geometría va delante
		t.Fatalf("rehacer deja %v", e.receta.Pasos)
	}
	a.deshacerEditor()
	a.moverAjuste(api.PasoExposicion, 1)
	a.rehacerEditor()
	if len(e.receta.Pasos) != 2 || e.receta.Pasos[1].Tipo != api.PasoExposicion {
		t.Fatalf("lo deshecho antes de un cambio nuevo no se rehace: %v", e.receta.Pasos)
	}
}

// TestFiltrosYEnderezar: un filtro pone los cuatro deslizadores y otro toque lo quita;
// enderezar va de medio en medio grado, con su cuadrícula mientras se mueve, y si el
// servicio no lo conoce se dice y la edición sigue ahí.
func TestFiltrosYEnderezar(t *testing.T) {
	a, s := appViva(t, 1)
	e := abrirEditorVivo(t, a)
	a.cambiarReceta(conFiltro(e.receta, Filtros[0]))
	if !Filtros[0].puesto(e.receta) || e.mandos[api.PasoTemperatura].Valor != Filtros[0].Valores[3] {
		t.Fatalf("el filtro deja %v y el deslizador en %v", e.receta.Pasos, e.mandos[api.PasoTemperatura].Valor)
	}
	a.cambiarReceta(conFiltro(e.receta, Filtros[0]))
	if len(e.receta.Pasos) != 0 {
		t.Fatalf("otro toque lo quita: %v", e.receta.Pasos)
	}

	m := e.mandos[api.PasoEnderezar]
	m.Poner(3.3)
	if gradosDe(e.receta) != 3.5 || m.Valor != 3.5 || !e.lienzo.Cuadricula {
		t.Fatalf("a 3,3 deja %v grados, el pulgar en %v y la cuadrícula %v", gradosDe(e.receta), m.Valor, e.lienzo.Cuadricula)
	}
	w, h := e.lienzo.Proporcionada()
	if ow, oh := e.original.Bounds().Dx(), e.original.Bounds().Dy(); w >= ow || h >= oh {
		t.Errorf("enderezada mide %dx%d: no se han recortado las esquinas de %dx%d", w, h, ow, oh)
	}
	m.DragEnd()
	if e.lienzo.Cuadricula {
		t.Error("al soltar, la cuadrícula se va")
	}
	s.mu.Lock()
	s.niega["PUT "+e.foto.ID] = true
	s.mu.Unlock()
	a.guardarEdicion()
	fyne.DoAndWait(func() {})
	if e.aviso != a.v.Traduce("editor.saveFailed") || gradosDe(e.receta) != 3.5 || !e.sucia() {
		t.Errorf("un fallo cualquiera: %q", e.aviso)
	}
	if !noLaEntiende(&api.Error{Status: 400}) || noLaEntiende(&api.Error{Status: 500}) {
		t.Error("solo un 400 con enderezado es de un servicio que no lo conoce")
	}
}

// ---- Las cifradas ----

// TestCifradasALaPapelera: van a la papelera de Drive, la que no se deja se queda marcada,
// y «Deshacer» —o restaurarla desde Drive— la devuelve con su favorita y sus álbumes.
func TestCifradasALaPapelera(t *testing.T) {
	a, almacen, _ := appConCifrada(t)
	foto := a.cif.indice.Fotos[0]
	id := idDeLinea(foto.Fichero.ID)
	album, err := a.cif.galeria.CrearAlbum(t.Context(), "Cifrado")
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice.Albumes = append(a.cif.indice.Albumes, album)
	a.albumCifrado(foto, album.ID, true)
	a.favoritaCifrada(a.cif.indice.Fotos[0], true)

	almacen.noTira = map[string]bool{foto.Fichero.ID: true}
	marcar(a, id)
	a.tirarSeleccion()
	if len(a.cif.indice.Fotos) != 1 || !a.g.seleccion[id] {
		t.Fatal("la que no se deja tirar sigue ahí y marcada")
	}
	almacen.noTira = nil
	a.tirarSeleccion()
	if len(a.cif.indice.Fotos) != 0 || a.g.seleccion != nil || len(almacen.papelera) != 1 {
		t.Fatalf("a la papelera: quedan %d, marcadas %v, en Drive %d", len(a.cif.indice.Fotos), a.g.seleccion, len(almacen.papelera))
	}
	if i := posicion(a.lineaMezclada(), id); i >= 0 {
		t.Error("la galería sigue enseñando lo que está en la papelera")
	}
	deshacerUltimo(t, a)
	devuelta := a.cif.indice.Fotos
	if len(devuelta) != 1 || !devuelta[0].Entrada.Favorita || len(a.cif.indice.DelAlbum(album.ID)) != 1 {
		t.Fatalf("de vuelta = %+v", devuelta)
	}

	// Desde el visor, y restaurada desde Drive: la galería la vuelve a leer entera.
	a.abrirEnGaleria(id)
	a.teclaVisor(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(a.cif.indice.Fotos) != 0 || len(almacen.papelera) != 1 {
		t.Fatal("Supr en el visor la manda a la papelera de Drive")
	}
	if err := almacen.Restore(t.Context(), api.DriveFile, foto.Fichero.ID); err != nil {
		t.Fatal(err)
	}
	indice, err := a.cif.galeria.Leer(t.Context())
	if err != nil || len(indice.Fotos) != 1 || !indice.Fotos[0].Entrada.Favorita || len(indice.DelAlbum(album.ID)) != 1 {
		t.Fatalf("restaurada en Drive = %+v, %v", indice, err)
	}
}

// TestRenombrarYBorrarUnAlbumCifrado: borrar el álbum no toca sus fotos y se deshace.
func TestRenombrarYBorrarUnAlbumCifrado(t *testing.T) {
	a, almacen, _ := appConCifrada(t)
	album, err := a.cif.galeria.CrearAlbum(t.Context(), "Cifrado")
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice.Albumes = append(a.cif.indice.Albumes, album)
	a.albumCifrado(a.cif.indice.Fotos[0], album.ID, true)
	a.ruta = RutaAlbumes
	a.elegirAlbumCifrado(album.ID)
	fotos := len(a.cif.indice.Fotos)
	a.borrarAlbumCifrado(album.ID)
	if len(a.cif.indice.Albumes) != 0 || a.cif.album != "" || len(a.cif.indice.Fotos) != fotos || len(almacen.papelera) != 1 {
		t.Fatalf("borrado: álbumes %d, fotos %d, en la papelera %d", len(a.cif.indice.Albumes), len(a.cif.indice.Fotos), len(almacen.papelera))
	}
	deshacerUltimo(t, a)
	if len(a.cif.indice.Albumes) != 1 || len(a.cif.indice.DelAlbum(album.ID)) != 1 {
		t.Fatalf("deshacer: %+v", a.cif.indice.Albumes)
	}
}
