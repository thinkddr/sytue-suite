// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// guardadas apunta lo que se deja en la carpeta de descargas: nombre → contenido.
type guardadas struct{ nombres, datos []string }

func (g *guardadas) enganchar(a *App) {
	a.Guardar = func(nombre string, r io.Reader) (string, error) {
		b, err := io.ReadAll(r)
		if err != nil {
			return "", err
		}
		g.nombres, g.datos = append(g.nombres, nombre), append(g.datos, string(b))
		return "/descargas/" + nombre, nil
	}
}

// botonesDe son los botones con ese texto, en el orden en que se pintan.
func botonesDe(o fyne.CanvasObject, texto string) []*ui.Boton {
	var out []*ui.Boton
	var mirar func(o fyne.CanvasObject)
	mirar = func(o fyne.CanvasObject) {
		if o == nil {
			return
		}
		if b, ok := o.(*ui.Boton); ok && b.Texto == texto {
			out = append(out, b)
		}
		switch x := o.(type) {
		case *fyne.Container:
			for _, h := range x.Objects {
				mirar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				mirar(h)
			}
		}
	}
	mirar(o)
	return out
}

// TestDescargarConvierteYBajaConSuExtension: «Descargar» abre el menú, que pide la
// lista; «Convertir» encola el formato y se sondea mientras se convierte, hasta que
// termina o se cierra el menú; el original se guarda con SU extensión (no siempre
// .mp4) y cada conversión con la suya.
func TestDescargarConvierteYBajaConSuExtension(t *testing.T) {
	s := servicioCompleto()
	s.conv = &api.CastConversions{
		Formats: formatosDePrueba(), Original: api.CastFormat{Extension: ".mov", Name: "MOV"}, HasAudio: true,
		Items: []api.CastConversion{
			{Format: "mp4", Status: api.CastConversionReady, Bytes: 12_345_678, DownloadURL: "/media/v01/tok/conversions/mp4.mp4"},
			{Format: "gif", Status: api.CastConversionFailed, Failure: "ffmpeg: sin memoria"},
		},
	}
	a, w := appDePrueba(t, s, true)
	var g guardadas
	g.enganchar(a)
	a.AbrirVideo("v01")
	test.Tap(buscarBoton(t, w, a.v.Traduce("watch.download")))
	if a.ver.descargas == nil || !contiene(s.vistas(), "GET /api/v1/videos/v01/conversions") {
		t.Fatalf("el menú no se abrió o no pidió la lista: %q", s.vistas())
	}
	d := a.datosDescargas()
	if !d.Convertir || d.Lista == nil || d.Original.Name != "MOV" {
		t.Fatalf("menú: %+v", d)
	}
	capa := w.Canvas().Overlays().Top()
	texto := textosDe(capa)
	for _, quiere := range []string{
		a.v.Traduce("convert.original", i18n.Vars{"format": "MOV"}), a.v.Traduce("convert.originalHint"),
		a.v.Traduce("convert.title"), a.v.Traduce("convert.hint"), "MP4", "Opus",
		a.v.Traduce("convert.remuxNote"), a.v.Traduce("convert.gifNote", i18n.Vars{"seconds": 60}), a.v.Traduce("convert.audioOnly"),
	} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("el menú no dice %q:\n%s", quiere, texto)
		}
	}
	// Una fila por estado: «Descargar» en el original y en el MP4 listo, «Reintentar»
	// en el GIF fallido y «Convertir» en los otros seis.
	if n := len(botonesDe(capa, a.v.Traduce("watch.download"))); n != 2 {
		t.Errorf("%d «Descargar»; se esperaban 2", n)
	}
	if n := len(botonesDe(capa, a.v.Traduce("errors.retry"))); n != 1 {
		t.Errorf("%d «Reintentar»; se esperaba 1", n)
	}
	convertir := botonesDe(capa, a.v.Traduce("convert.start"))
	if len(convertir) != 6 {
		t.Fatalf("%d «Convertir»; se esperaban 6", len(convertir))
	}
	// El primero es el de WebM: se encola y se sondea mientras se convierte.
	test.Tap(convertir[0])
	if !contiene(s.vistas(), `POST /api/v1/videos/v01/conversions? {"format":"webm"}`) {
		t.Fatalf("no se pidió el WebM: %q", s.vistas())
	}
	if it, _ := a.ver.conv.lista.Item("webm"); it.Status != api.CastConversionPending || a.ver.conv.parar == nil {
		t.Fatalf("WebM en cola sin sondeo: %+v, sondeo %v", it, a.ver.conv.parar != nil)
	}
	if len(botonesDe(w.Canvas().Overlays().Top(), a.v.Traduce("convert.start"))) != 5 {
		t.Fatal("el menú no se repintó con el WebM en curso")
	}
	// El servicio termina: el siguiente sondeo lo ve y deja de sondear.
	s.mu.Lock()
	s.conv.Poner(api.CastConversion{Format: "webm", Status: api.CastConversionReady, Bytes: 2048, DownloadURL: "/media/v01/tok/conversions/webm.webm"})
	s.mu.Unlock()
	a.pedirConversiones()
	if it, _ := a.ver.conv.lista.Item("webm"); it.Status != api.CastConversionReady || a.ver.conv.parar != nil {
		t.Fatalf("terminado y se sigue sondeando: %+v", it)
	}
	// El original, como MOV; el MP4 y el WebM, con la suya.
	test.Tap(botonesDe(w.Canvas().Overlays().Top(), a.v.Traduce("watch.download"))[0])
	a.bajarConversion("mp4")
	a.bajarConversion("webm")
	titulo := s.mios[0].Title
	if !slices.Equal(g.nombres, []string{titulo + ".mov", titulo + ".mp4", titulo + ".webm"}) || g.datos[0] != "bytes de original" || g.datos[1] != "bytes de mp4.mp4" {
		t.Fatalf("guardado: %q %q", g.nombres, g.datos)
	}
	if !avisado(a, "/descargas/"+titulo+".mov") {
		t.Fatal("no se dijo dónde quedó")
	}
	// Otra en curso y se cierra el menú: deja de sondear.
	a.convertir("mkv")
	if a.ver.conv.parar == nil {
		t.Fatal("el MKV en cola no se sondea")
	}
	a.ver.descargas.AlCerrar()
	if a.ver.descargas != nil || a.ver.conv.parar != nil {
		t.Fatal("cerrar el menú no paró el sondeo")
	}
}

// TestConvertirSinSitioNiSonido: 507 dice que no cabe en el plan y cuánto queda; sin
// pista de audio, los formatos de solo audio no se ofrecen, y si el servicio lo dice
// (422) se explica.
func TestConvertirSinSitioNiSonido(t *testing.T) {
	s := servicioCompleto()
	s.sinSitio = true
	s.conv = &api.CastConversions{Formats: formatosDePrueba(), HasAudio: false}
	a, w := appDePrueba(t, s, true)
	var g guardadas
	g.enganchar(a)
	a.AbrirVideo("v01")
	a.abrirDescargas()
	capa := w.Canvas().Overlays().Top()
	// Sin nombre del original: «Original» a secas.
	solo := strings.TrimSpace(strings.TrimSuffix(a.v.Traduce("convert.original", i18n.Vars{"format": "MOV"}), "(MOV)"))
	if d := a.datosDescargas(); RotuloOriginal(a.v, d.Original.Name) != solo || !strings.Contains(textosDe(capa), a.v.Traduce("convert.noAudio")) {
		t.Fatalf("original sin formato o sin «sin sonido»: %q", RotuloOriginal(a.v, d.Original.Name))
	}
	inertes := 0
	for _, b := range botonesDe(capa, a.v.Traduce("convert.start")) {
		if b.Inerte {
			inertes++
		}
	}
	if inertes != 3 {
		t.Fatalf("%d formatos desactivados; se esperaban los tres de audio", inertes)
	}
	a.convertir("mp4")
	quiere := a.v.Traduce("quality.overQuota") + " " + a.v.Traduce("quality.available", i18n.Vars{"available": Tamano(a.v, 2048)})
	if got := a.datosDescargas().Errores["mp4"]; got != quiere {
		t.Fatalf("507: %q; se esperaba %q", got, quiere)
	}
	if !strings.Contains(textosDe(w.Canvas().Overlays().Top()), quiere) {
		t.Fatal("el menú no enseña que no cabe")
	}
	s.mu.Lock()
	s.sinSitio = false
	s.mu.Unlock()
	a.convertir("mp3")
	if got := a.datosDescargas().Errores["mp3"]; got != a.v.Traduce("convert.noAudio") {
		t.Fatalf("422: %q", got)
	}
	if _, hay := a.ver.conv.lista.Item("mp3"); hay || a.ver.conv.parar != nil {
		t.Fatal("un fallo dejó una conversión o un sondeo")
	}
}

// TestDescargarSinSesionSoloElOriginal: sin sesión no se pregunta por las conversiones
// (el servicio pide persona) y el original sale con la extensión de su Content-Type.
func TestDescargarSinSesionSoloElOriginal(t *testing.T) {
	s := servicioCompleto()
	a, w := appDePrueba(t, s, false)
	var g guardadas
	g.enganchar(a)
	a.AbrirVideo("v01")
	a.abrirDescargas()
	if d := a.datosDescargas(); d.Convertir || contiene(s.vistas(), "GET /api/v1/videos/v01/conversions") {
		t.Fatalf("sin sesión se ofreció convertir: %+v", d)
	}
	capa := w.Canvas().Overlays().Top()
	if strings.Contains(textosDe(capa), a.v.Traduce("convert.title")) {
		t.Fatal("el menú enseña «Convertir a otro formato» sin sesión")
	}
	test.Tap(botonesDe(capa, a.v.Traduce("watch.download"))[0])
	if !slices.Equal(g.nombres, []string{s.mios[0].Title + ".mov"}) {
		t.Fatalf("el original sin lista: %q", g.nombres)
	}
}

// privadoConOriginal es un repositorio privado cuyo original guarda su extensión.
type privadoConOriginal struct{ privateShareFixture }

func (privadoConOriginal) Play(context.Context, string) (api.CastPlay, error) {
	return api.CastPlay{Kind: "upload", WebMURL: "sytue-private-cast:privado/720p.webm", DownloadURL: "sytue-private-cast:privado/original.MKV"}, nil
}

func (privadoConOriginal) OpenMedia(context.Context, string) (api.CastPrivateMedia, error) {
	return &medioPrivado{strings.NewReader("bytes privados")}, nil
}

type medioPrivado struct{ *strings.Reader }

func (*medioPrivado) Close() error { return nil }

// TestDescargarPrivadoNoConvierte: con los datos privados no se ofrece convertir (no
// sale ninguna petición) y el original se baja con la extensión de su ruta.
func TestDescargarPrivadoNoConvierte(t *testing.T) {
	s := servicioCompleto()
	a, w := appDePrueba(t, s, true)
	var g guardadas
	g.enganchar(a)
	privado, err := a.cli.WithPrivateData(privadoConOriginal{})
	if err != nil {
		t.Fatal(err)
	}
	a.cli = privado
	a.AbrirVideo("privado")
	antes := len(s.vistas())
	a.abrirDescargas()
	if d := a.datosDescargas(); d.Convertir || len(s.vistas()) != antes {
		t.Fatalf("privado: se ofreció convertir o se preguntó al servicio: %+v %q", d, s.vistas()[antes:])
	}
	test.Tap(botonesDe(w.Canvas().Overlays().Top(), a.v.Traduce("watch.download"))[0])
	if !slices.Equal(g.nombres, []string{"Vídeo privado.mkv"}) || g.datos[0] != "bytes privados" {
		t.Fatalf("original privado: %q %q", g.nombres, g.datos)
	}
}

// TestOriginalSinFormatoEnCadaIdioma: «Original» a secas sale de «Original ({format})»
// en los 26 idiomas sin dejar paréntesis ni el hueco.
func TestOriginalSinFormatoEnCadaIdioma(t *testing.T) {
	for _, l := range i18n.Locales {
		tr, err := Traductor(l)
		if err != nil {
			t.Fatal(err)
		}
		v := Vista{T: tr}
		if got := RotuloOriginal(v, ""); got == "" || strings.ContainsAny(got, "(){}（）\uE000") {
			t.Errorf("%s: «%s»", l, got)
		}
	}
}

// TestExtensionDeLaDescarga: la de la lista, la del Content-Type, la de la ruta y, si
// no se sabe nada, la de antes.
func TestExtensionDeLaDescarga(t *testing.T) {
	for _, c := range []struct{ ext, tipo, ruta, quiere string }{
		{".mov", "video/mp4", "/media/v/t/original", ".mov"},
		{"", "video/x-matroska", "/media/v/t/original", ".mkv"},
		{"", "video/webm; codecs=vp9", "/media/v/t/original", ".webm"},
		{"", "", "sytue-private-cast:v/original.MTS?x=1", ".mts"},
		{"", "application/octet-stream", "/media/v/t/original", ".mp4"},
	} {
		if got := extensionDescarga(c.ext, c.tipo, c.ruta); got != c.quiere {
			t.Errorf("extensionDescarga(%q, %q, %q) = %q; se esperaba %q", c.ext, c.tipo, c.ruta, got, c.quiere)
		}
	}
	if got := nombreDescarga(` Acta: 3/4 `, ".mkv"); got != "Acta- 3-4.mkv" {
		t.Errorf("nombreDescarga = %q", got)
	}
}

// TestGestionarConversiones: la sección enseña las que hay con su estado y tamaño;
// borrar pregunta antes y, al aceptar, borra y lo dice. La que se está convirtiendo no
// se puede borrar.
func TestGestionarConversiones(t *testing.T) {
	s := servicioCompleto()
	s.conv = &api.CastConversions{
		Formats: formatosDePrueba(), HasAudio: true,
		Items: []api.CastConversion{
			{Format: "mp4", Status: api.CastConversionReady, Bytes: 12_345_678},
			{Format: "mp3", Status: api.CastConversionRunning},
		},
	}
	a, w := appDePrueba(t, s, true)
	a.AbrirGestionar("v01")
	tc := a.tarjetaConversiones()
	if tc == nil || len(tc.Lista.Items) != 2 || a.ges.conv.parar == nil {
		t.Fatalf("la sección no cargó o no se sondea la que está en curso: %+v", tc)
	}
	texto := textosDe(w.Content())
	listo, _ := EstadoConversion(a.v, tc.Lista.Items[0])
	for _, quiere := range []string{a.v.Traduce("manage.conversions"), "MP4", listo, "MP3", a.v.Traduce("convert.converting")} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("Gestionar no dice %q", quiere)
		}
	}
	if !strings.Contains(listo, Tamano(a.v, 12_345_678)) {
		t.Errorf("sin tamaño: %q", listo)
	}
	borrar := botonesDe(w.Content(), a.v.Traduce("convert.delete"))
	if len(borrar) != 2 || borrar[0].Inerte || !borrar[1].Inerte {
		t.Fatalf("«Borrar la conversión»: %d botones", len(borrar))
	}
	test.Tap(borrar[0])
	if contiene(s.vistas(), "DELETE /api/v1/videos/v01/conversions/mp4") {
		t.Fatal("borrar no preguntó")
	}
	test.Tap(botonEnCapa(t, w, a.v.Traduce("convert.delete")))
	if !contiene(s.vistas(), "DELETE /api/v1/videos/v01/conversions/mp4") || !avisado(a, a.v.Traduce("convert.deleted")) {
		t.Fatalf("no se borró: %q", s.vistas())
	}
	if tc = a.tarjetaConversiones(); len(tc.Lista.Items) != 1 || tc.Lista.Items[0].Format != "mp3" {
		t.Fatalf("tras borrar: %+v", tc.Lista.Items)
	}
	// El servicio no deja borrar la que se convierte: se dice y se vuelve a pedir.
	pedidas := strings.Count(strings.Join(s.vistas(), "\n"), "GET /api/v1/videos/v01/conversions")
	a.borrarConversion("mp3")
	if strings.Count(strings.Join(s.vistas(), "\n"), "GET /api/v1/videos/v01/conversions") != pedidas+1 {
		t.Fatal("tras el 409 no se volvió a pedir la lista")
	}
	// Termina: el sondeo lo ve y para.
	s.mu.Lock()
	s.conv.Poner(api.CastConversion{Format: "mp3", Status: api.CastConversionReady, Bytes: 100})
	s.mu.Unlock()
	a.pedirConversionesGestion()
	if a.ges.conv.parar != nil {
		t.Fatal("terminadas todas, se sigue sondeando")
	}
	// Sin ninguna, lo dice.
	a.ges.conv.lista.Items = nil
	a.pintar()
	if !strings.Contains(textosDe(w.Content()), a.v.Traduce("manage.conversionsEmpty")) {
		t.Fatal("no dice que no hay ninguna")
	}
}

// TestLasDescargasEnElMovil: la hoja de «Descargar» y la sección de Gestionar caben en
// un teléfono de 360 de ancho, con todos los estados a la vez.
func TestLasDescargasEnElMovil(t *testing.T) {
	if conRaza {
		t.Skip("el barrido de píxeles se ejecuta en el gate de capturas sin -race; las interacciones conservan el detector")
	}
	conVariante(t, tema.Claro)
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana, v.Movil = 360, true
	l := &api.CastConversions{
		Formats: formatosDePrueba(), Original: api.CastFormat{Extension: ".mov", Name: "MOV"}, HasAudio: false,
		Items: []api.CastConversion{
			{Format: "mp4", Status: api.CastConversionReady, Bytes: 1_234_567_890, DownloadURL: "/m"},
			{Format: "webm", Status: api.CastConversionRunning},
			{Format: "gif", Status: api.CastConversionFailed},
		},
	}
	d := Descargas{
		Original: l.Original, Convertir: true, Lista: l,
		Errores: map[string]string{"mov": v.Traduce("quality.overQuota") + " " + v.Traduce("quality.available", i18n.Vars{"available": Tamano(v, 2048)})},
	}
	w := test.NewWindow(nil)
	w.SetPadded(false)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(360, 760))
	ancho := ui.AnchoCuerpoTalla(ui.DialogoMD, w.Canvas().Size())
	cuerpo := ui.AlAncho(ancho, CuerpoDescargas(v, d))
	dlg := ui.NuevoDialogo(v.Traduce("watch.download"), cuerpo)
	dlg.Mostrar(w.Canvas())
	img := w.Canvas().Capture()
	guardar(t, "movil-descargas", img)
	// Lo que se mira es el cuerpo: el marco de la hoja es del diálogo.
	if fuera := desbordado(cuerpo, 360); fuera != "" {
		t.Errorf("la hoja se sale: %s", fuera)
	}
	ges := tarjetaConversiones(v, TarjetaConversiones{Lista: *l})
	w2 := test.NewWindow(ui.AlAncho(360-2*tema.Espacio(4), ges))
	w2.SetPadded(false)
	t.Cleanup(w2.Close)
	w2.Resize(fyne.NewSize(360-2*tema.Espacio(4), 600))
	guardar(t, "movil-gestionar-conversiones", w2.Canvas().Capture())
	if fuera := desbordado(w2.Content(), 360-2*tema.Espacio(4)); fuera != "" {
		t.Errorf("Gestionar se sale: %s", fuera)
	}
}
