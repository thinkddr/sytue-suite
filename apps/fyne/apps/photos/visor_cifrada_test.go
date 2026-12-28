// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// redApuntada es una red de prueba que no contesta y apunta lo que le piden. La
// Fototeca la llama desde sus trabajadores mientras el test lee lo apuntado, así que
// las dos cosas van con candado: leer el slice a pelo, sin él, era una carrera que
// salió en el -race completo (TestVisorDeCifradaSinLoDelServidor).
type redApuntada struct {
	mu    sync.Mutex
	pedio []string
}

func (r *redApuntada) Pedir(_ context.Context, id, _ string) ([]byte, error) {
	r.mu.Lock()
	r.pedio = append(r.pedio, id)
	r.mu.Unlock()
	return nil, errors.New("sin red en la prueba")
}

// pedidas es una copia de lo que se ha pedido hasta ahora.
func (r *redApuntada) pedidas() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.pedio)
}

// appConCifrada es una App con una foto cifrada indexada (IMG_1, 30×20) entre dos del
// servidor, una más reciente y otra más antigua, y la línea del servidor ya entera. Las
// Fototecas apuntan lo que piden a la red.
func appConCifrada(t *testing.T) (*App, *almacenCifrado, *redApuntada) {
	t.Helper()
	test.NewTempApp(t)
	red := &redApuntada{}
	teca, grande := NuevaFototeca(), NuevaFototeca()
	teca.Pedir, grande.Pedir = red.Pedir, red.Pedir
	grande.Variante = VarianteGrande
	v := vistaDePrueba(t, teca)
	v.TecaGrande = grande
	a := Nueva(nil, v, nil)
	a.lanzar = func(f func()) { f() }
	a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
	a.desviarCifradas()
	almacen, _ := galeriaDePrueba(t, a)
	tomada := a.cif.indice.Fotos[0].Entrada.Tomada
	a.g.fotos = []api.Photo{
		{ID: "s1", Name: "nueva.jpg", TakenAt: tomada.Add(24 * time.Hour), Width: 4, Height: 3},
		{ID: "s2", Name: "vieja.jpg", TakenAt: tomada.Add(-24 * time.Hour), Width: 4, Height: 3},
	}
	a.g.fin = true
	return a, almacen, red
}

// TestVisorPasaPorLaLineaMezclada: el visor a pantalla completa recorre la línea que se
// ve, con las cifradas en su sitio: de la del servidor a la cifrada y a la siguiente, y
// vuelta. Una cifrada se abre en el mismo visor, no en un diálogo, y su foto grande se
// descifra en el dispositivo sin pedir nada a la red.
func TestVisorPasaPorLaLineaMezclada(t *testing.T) {
	a, _, alServidor := appConCifrada(t)
	cifrada := idDeLinea(a.cif.indice.Fotos[0].Fichero.ID)

	a.abrirEnGaleria("s1")
	if a.vis == nil || !enLaFoto(a.vis, "s1") {
		t.Fatal("no se abrió la del servidor")
	}
	ids := func() string { return idsDeLinea(a.vis.lista()) }
	if got := ids(); got != "s1 "+cifrada+" s2" {
		t.Fatalf("lista del visor = %q", got)
	}
	a.siguiente()
	if !enLaFoto(a.vis, cifrada) || a.textoPosicion(a.vis) != "2 / 3" {
		t.Fatalf("tras s1 va la cifrada; está en %d (%q)", a.vis.i, a.textoPosicion(a.vis))
	}
	a.siguiente()
	if !enLaFoto(a.vis, "s2") {
		t.Fatal("tras la cifrada va s2")
	}
	a.anterior()
	if !enLaFoto(a.vis, cifrada) {
		t.Fatal("hacia atrás, otra vez la cifrada")
	}
	a.cerrarVisor()

	// Abierta desde su tesela, en el visor y en su sitio.
	a.abrirDeLinea(FotoDeLinea(a.cif.indice.Fotos[0]))
	if a.vis == nil || a.vis.i != 1 || !enLaFoto(a.vis, cifrada) {
		t.Fatal("la cifrada no se abrió en el visor")
	}
	// La foto grande del visor, descifrada en el dispositivo.
	grande, err := a.v.TecaGrande.Pedir(t.Context(), cifrada, VarianteGrande)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(grande)); err != nil || cfg.Width != 30 || cfg.Height != 20 {
		t.Fatalf("la grande mide %+v (%v)", cfg, err)
	}
	// Y la foto entera del tamaño real.
	a.alternarTamanyoReal()
	if a.vis.original == nil || a.vis.original.img.Bounds().Dx() != 30 {
		t.Fatal("el tamaño real no tiene la foto entera descifrada")
	}
	if pedidas := alServidor.pedidas(); slices.Contains(pedidas, cifrada) {
		t.Fatalf("se pidió la cifrada a la red: %q", pedidas)
	}
}

// TestVisorDeCifradaSinLoDelServidor: con una cifrada, el visor no ofrece lo que pasa
// por el servidor (parecidas, describir, girar, preguntar, la galería del sistema) y la
// ficha dice por qué con el candado; sí la favorita, sus álbumes cifrados (marcar es
// meterla), «Descargar», «Editar» y la papelera, que es la de Drive. Con una del servidor,
// todo sigue.
func TestVisorDeCifradaSinLoDelServidor(t *testing.T) {
	a, almacen, _ := appConCifrada(t)
	a.DestinoGaleria = GaleriaImagenes
	a.Galeria = nuevaGaleria(t)
	foto := a.cif.indice.Fotos[0]
	cifrada := idDeLinea(foto.Fichero.ID)
	album, err := a.cif.galeria.CrearAlbum(t.Context(), "Cifrado")
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice.Albumes = append(a.cif.indice.Albumes, album)

	a.abrirEnGaleria("s1")
	servidor := a.datosVisor(a.vis, api.Photo{ID: "s1"})
	if servidor.Cifrada || !slices.Contains(rotulosDeMandos(a.v, servidor), a.v.Traduce("viewer.similar")) {
		t.Fatal("una del servidor tiene sus mandos")
	}

	a.abrirEnGaleria(cifrada)
	f, _ := a.vis.foto()
	d := a.datosVisor(a.vis, f)
	if !d.Cifrada || !d.ConFavorita || !d.ConBorrar || d.ConDescribir || d.AlEtiqueta != nil || d.AlSistema != nil || d.AlPreguntar != nil || d.AlParecidas != nil || d.AlGirar != nil {
		t.Fatalf("visor de una cifrada = %+v", d)
	}
	rotulos := rotulosDeMandos(a.v, d)
	for _, fuera := range []string{"viewer.similar", "viewer.describe", "viewer.rotate"} {
		if slices.Contains(rotulos, a.v.Traduce(fuera)) {
			t.Errorf("una cifrada no ofrece %s: %q", fuera, rotulos)
		}
	}
	for _, dentro := range []string{"gallery.favorite", "viewer.download", "gallery.encrypted.albums", "viewer.delete"} {
		if !slices.Contains(rotulos, a.v.Traduce(dentro)) {
			t.Errorf("falta %s: %q", dentro, rotulos)
		}
	}
	ficha := textosConDesplazamiento(FichaDelVisor(a.v, d))
	if !slices.Contains(ficha, a.v.Traduce("gallery.encrypted.note")) || slices.Contains(ficha, a.v.Traduce("viewer.ask")) {
		t.Fatalf("ficha de una cifrada = %q", ficha)
	}

	// Los atajos tampoco: ni Sytue AI la describe ni el servidor la gira.
	a.describirFoto()
	a.girar()
	if a.vis == nil || !enLaFoto(a.vis, cifrada) || a.vis.describiendo || a.vis.girando {
		t.Fatal("un atajo hizo con la cifrada lo que pasa por el servidor")
	}

	// La favorita y el álbum, solo en el índice de la bóveda.
	d.AlFavorita()
	if !a.cif.indice.Fotos[0].Entrada.Favorita {
		t.Fatal("la favorita no se apuntó")
	}
	var lista []api.Album
	d.AlMenuAlbumes(func(al albumesDelMenu) { lista = al.Lista })
	if len(lista) != 1 || lista[0].ID != album.ID || d.EnAlbumes[album.ID] || d.AlNuevoAlbum == nil {
		t.Fatalf("menú de álbumes = %+v, %v", lista, d.EnAlbumes)
	}
	d.AlAnyadirA(lista[0])
	if len(a.cif.indice.DelAlbum(album.ID)) != 1 {
		t.Fatal("no se metió en el álbum cifrado")
	}
	f, _ = a.vis.foto()
	d = a.datosVisor(a.vis, f)
	if !d.EnAlbumes[album.ID] || !f.Favorite {
		t.Fatalf("el visor no ve lo que cambió: %+v, %v", f, d.EnAlbumes)
	}
	d.AlAnyadirA(lista[0])
	if len(a.cif.indice.DelAlbum(album.ID)) != 0 {
		t.Fatal("desmarcarlo la saca del álbum")
	}
	if almacen.ficheros[foto.Fichero.ID].Version != 1 {
		t.Fatal("la favorita y los álbumes no tocan la foto")
	}

	// Desde el álbum cifrado, el visor pasa por las fotos del álbum.
	f, _ = a.vis.foto()
	a.datosVisor(a.vis, f).AlAnyadirA(lista[0])
	a.cerrarVisor()
	a.cif.album = album.ID
	a.abrirVisor(desdeAlbumCifrado, 0)
	if !enLaFoto(a.vis, cifrada) || len(a.vis.lista()) != 1 {
		t.Fatal("el visor del álbum cifrado no tiene su foto")
	}
}

// TestDescargarUnaCifradaSoloVaAlDestino: «Descargar» de una cifrada escribe la foto
// descifrada solo por Guardar —ni en el Drive, ni en un fichero temporal—, con el
// nombre y el formato pedidos.
func TestDescargarUnaCifradaSoloVaAlDestino(t *testing.T) {
	a, almacen, alServidor := appConCifrada(t)
	cifrada := idDeLinea(a.cif.indice.Fotos[0].Fichero.ID)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	type guardada struct {
		nombre string
		datos  []byte
	}
	var guardadas []guardada
	a.Guardar = func(nombre string, datos []byte) (string, error) {
		guardadas = append(guardadas, guardada{nombre, bytes.Clone(datos)})
		return filepath.Join("descargas", nombre), nil
	}
	almacen.mu.Lock()
	antes := len(almacen.ficheros)
	almacen.mu.Unlock()

	a.abrirEnGaleria(cifrada)
	f, _ := a.vis.foto()
	a.datosVisor(a.vis, f).AlDescargar("png")
	a.descargar(f, "jpeg")
	if len(guardadas) != 2 || guardadas[0].nombre != "IMG_1.png" || guardadas[1].nombre != "IMG_1.jpg" {
		t.Fatalf("guardadas = %d %+v", len(guardadas), guardadas)
	}
	for _, g := range guardadas {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(g.datos))
		if err != nil || cfg.Width != 30 || cfg.Height != 20 {
			t.Fatalf("%s no es la foto descifrada: %+v (%v)", g.nombre, cfg, err)
		}
	}
	almacen.mu.Lock()
	despues := len(almacen.ficheros)
	almacen.mu.Unlock()
	if despues != antes {
		t.Fatalf("descargar escribió en el Drive: %d → %d", antes, despues)
	}
	if entradas, _ := os.ReadDir(tmp); len(entradas) != 0 {
		t.Fatalf("descargar dejó ficheros temporales: %v", entradas)
	}
	if pedidas := alServidor.pedidas(); slices.Contains(pedidas, cifrada) {
		t.Fatalf("descargar una cifrada pidió a la red: %q", pedidas)
	}
}

// textosConDesplazamiento es textosDePantalla bajando también por los desplazamientos.
func textosConDesplazamiento(o fyne.CanvasObject) []string {
	switch x := o.(type) {
	case *fyne.Container:
		out := make([]string, 0, len(x.Objects))
		for _, h := range x.Objects {
			out = append(out, textosConDesplazamiento(h)...)
		}
		return out
	case *container.Scroll:
		return textosConDesplazamiento(x.Content)
	}
	return textosDePantalla(o)
}

// rotulosDeMandos son los nombres accesibles de los mandos de la cabecera del visor.
func rotulosDeMandos(v Vista, d Visor) []string {
	mandos := mandosVisor(v, d)
	out := make([]string, 0, 2*len(mandos))
	for _, h := range mandos {
		switch x := h.(type) {
		case *ui.BotonIcono:
			out = append(out, x.Rotulo)
		case *ui.Boton:
			out = append(out, x.Texto, x.Rotulo)
		}
	}
	return out
}

// TestPreguntarPorUnaCifrada: a Sytue AI se le pregunta también por una foto de la bóveda
// (ADR 0098). La ficha lleva el aviso de lo que se envía, abrirla no manda nada y, al
// preguntar, viaja la foto reducida por el dispositivo y la pregunta: ni el nombre, ni el
// identificador, ni nada pedido al servidor.
//
// VISTO EN ROJO (2026-12-28): con `fotoDelServidor` en preguntarFoto no se pregunta nada;
// con `Vista(…, 0)` viajan 1.200 px; sin la nota, la ficha no dice qué se envía.
func TestPreguntarPorUnaCifrada(t *testing.T) {
	a, almacen, red := appConCifrada(t)
	foto := a.cif.indice.Fotos[0]
	almacen.contenido[foto.Fichero.ID] = jpegDePrueba(t, 1200, 800)
	var pedidas []api.PeticionIA
	a.IA = api.AsistenteFunc(func(_ context.Context, q api.PeticionIA) (string, error) {
		pedidas = append(pedidas, q)
		return " Un faro. ", nil
	})
	a.abrirEnGaleria(idDeLinea(foto.Fichero.ID))
	ficha := func() []string {
		f, _ := a.vis.foto()
		return textosConDesplazamiento(FichaDelVisor(a.v, a.datosVisor(a.vis, f)))
	}
	textos := ficha()
	for _, clave := range []string{"viewer.encryptedNote", "viewer.ask", "vault.aiNote"} {
		if texto := a.v.Traduce(clave); texto == clave || !slices.Contains(textos, texto) {
			t.Errorf("falta %s: %q", clave, textos)
		}
	}
	a.describirFoto()
	if len(pedidas) != 0 {
		t.Fatalf("salió del cifrado sin pedirlo: %d", len(pedidas))
	}

	a.preguntarFoto("¿Qué se ve?")
	if len(pedidas) != 1 || a.vis.respuesta != "Un faro." || !slices.Contains(ficha(), "Un faro.") {
		t.Fatalf("peticiones = %d, respuesta = %q", len(pedidas), a.vis.respuesta)
	}
	img, _, err := image.DecodeConfig(bytes.NewReader(pedidas[0].Imagen))
	if err != nil || img.Width != 512 || img.Height >= 512 {
		t.Fatalf("imagen enviada = %dx%d, %v", img.Width, img.Height, err)
	}
	pedidas[0].Imagen = nil
	if cuerpo := fmt.Sprintf("%+v", pedidas[0]); pedidas[0].Contexto != "¿Qué se ve?" ||
		strings.Contains(cuerpo, foto.Fichero.ID) || strings.Contains(cuerpo, foto.Fichero.Name) {
		t.Fatalf("la petición dice cuál es la foto: %s", cuerpo)
	}
	if p := red.pedidas(); slices.Contains(p, idDeLinea(foto.Fichero.ID)) {
		t.Fatalf("se pidió la cifrada a la red: %q", p)
	}
}

// TestLaRespuestaDeOtraFotoNoSePinta: si se pasa de foto con la pregunta en marcha, la
// respuesta no aparece debajo de la siguiente.
//
// VISTO EN ROJO (2026-12-28): sin `enLaFoto`, «Un faro.» sale en la ficha de la otra.
func TestLaRespuestaDeOtraFotoNoSePinta(t *testing.T) {
	a, _, _ := appConCifrada(t)
	a.IA = api.AsistenteFunc(func(context.Context, api.PeticionIA) (string, error) {
		a.siguiente() // se pasa de foto mientras contesta
		return "Un faro.", nil
	})
	a.abrirEnGaleria(idDeLinea(a.cif.indice.Fotos[0].Fichero.ID))
	a.preguntarFoto("¿Qué se ve?")
	if !enLaFoto(a.vis, "s2") || a.vis.respuesta != "" || a.vis.pensando {
		t.Fatalf("respuesta = %q, pensando = %v", a.vis.respuesta, a.vis.pensando)
	}
}

// TestUnaFusionNoEsUnFalloDeLasFotos: con la organización fusionándose, la bóveda no deja
// escribir. Se dice como la puerta, sin rojo, y una subida nombra las que esperan.
//
// VISTO EN ROJO (2026-12-28): sin `ErrFusionEnCurso` en motivoSubida, la sección y la subida
// dicen que no se pudo; sin el suyo en avisarFalloCifrado, también la favorita; y sin
// `EnFusion`, el texto de la sección sale en rojo.
func TestUnaFusionNoEsUnFalloDeLasFotos(t *testing.T) {
	a, _, _ := appConCifrada(t)
	fusion := fmt.Errorf("%w: 503", api.ErrFusionEnCurso)
	quiero := a.v.Traduce("vault.releaseMerging")
	if quiero == "vault.releaseMerging" {
		t.Fatal("el texto no está en el catálogo")
	}

	a.avisarFalloCifrado(fusion)
	if x := ultimoAviso(a); x.Titulo != quiero || x.Tono != ui.AvisoInfo {
		t.Errorf("al escribir: %q, tono %v", x.Titulo, x.Tono)
	}
	a.avisarFalloCifrado(errors.New("red"))
	if x := ultimoAviso(a); x.Titulo != a.v.Traduce("gallery.encrypted.actionFailed") || x.Tono != ui.AvisoPeligro {
		t.Errorf("otro fallo: %q, tono %v", x.Titulo, x.Tono)
	}

	var res resultadoSubida
	res.anotar("/fotos/IMG_7.jpg", fusion)
	a.avisarSubida(1, res)
	if x := ultimoAviso(a); x.Titulo != quiero || x.Tono != ui.AvisoInfo || !strings.Contains(x.Descripcion, "IMG_7.jpg") {
		t.Errorf("al subir: %q · %q, tono %v", x.Titulo, x.Descripcion, x.Tono)
	}

	a.recibirCifradas(estadoCifradas{}, fusion, true, nil, a.gen)
	var visto *ui.Parrafo
	recorrer(a.seccionCifradas(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if p, ok := o.(*ui.Parrafo); ok && p.Texto == quiero {
			visto = p
		}
	})
	if visto == nil || visto.Tinta != tema.Color("text-muted", a.v.Variante) {
		t.Errorf("la sección no lo dice, o lo dice en rojo: %+v", visto)
	}
}
