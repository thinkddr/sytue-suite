// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// dispositivo es el almacén de la suite en una carpeta. Pedirle otra vez las grabaciones de
// una cuenta es volver a entrar en la app.
type dispositivo struct {
	dir     string
	llavero *authtest.Secrets
}

func unDispositivo(t *testing.T) dispositivo {
	t.Helper()
	return dispositivo{dir: t.TempDir(), llavero: new(authtest.Secrets)}
}

func (d dispositivo) de(t *testing.T, cuenta string) *Grabaciones {
	t.Helper()
	s, err := offline.OpenWithSecrets(d.dir, d.llavero)
	if err != nil {
		t.Fatal(err)
	}
	g := NuevasGrabaciones(s, cuenta)
	t.Cleanup(g.cerrar)
	return g
}

// quedan son las fichas y los trozos que hay en el disco.
func quedan(t *testing.T, g *Grabaciones) int {
	t.Helper()
	n, err := g.s.CountOwner(g.dueno, espacioGrabaciones, espacioTrozos)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// guardada deja el vídeo de prueba como una grabación que espera en «Antes de subir».
func guardada(t *testing.T, a *App) string {
	t.Helper()
	datos, err := os.ReadFile(fixtureWebM)
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Grabaciones.crear("Grabación.webm", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(datos); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	a.anadir([]string{c.ruta()})
	return c.ruta()
}

// volver abre la app otra vez con la cuenta dicha.
func (d dispositivo) volver(t *testing.T, cuenta string) (*App, fyne.Window, func(string, func() bool)) {
	t.Helper()
	a, w, vaciar, _ := conAparatos(t)
	a.Grabaciones = d.de(t, cuenta)
	a.Arrancar()
	asentar(vaciar)
	return a, w, vaciar
}

func ofrecida(a *App, w fyne.Window) bool {
	return hayTexto(w.Canvas().Overlays().Top(), a.v.Traduce("record.pendingTitle"))
}

// TestCerrarGrabandoLaGuarda: cerrar la app a media grabación no la pierde, y al volver a
// entrar se ofrece a su cuenta y a ninguna otra; se recupera en la revisión, sin subirse
// sola, y descartarla la borra.
func TestCerrarGrabandoLaGuarda(t *testing.T) {
	d := unDispositivo(t)
	a, _, vaciar, aparatos := conAparatos(t)
	a.Grabaciones = d.de(t, "ana")
	grabar(t, a, vaciar, aparatos, true)
	a.Cerrar()
	if aparatos.abiertos() != [3]int{} {
		t.Errorf("tras cerrar siguen encendidos %v", aparatos.abiertos())
	}

	if b, w, _ := d.volver(t, "berta"); ofrecida(b, w) {
		t.Fatal("a otra cuenta se le ofrece la grabación de la anterior")
	}

	a, w, vaciar := d.volver(t, "ana")
	if !ofrecida(a, w) {
		t.Fatal("al volver a entrar no se ofrece")
	}
	test.Tap(enCapa(t, w, a.v.Traduce("record.recover")))
	g := a.grabadora
	vaciar("la revisión", func() bool { return g.paso == pasoRevisar })
	if g.lo.cinta.Duracion < time.Second || g.lo.r.Duracion() == 0 {
		t.Errorf("se recuperan %v, y el fichero dice %v", g.lo.cinta.Duracion, g.lo.r.Duracion())
	}
	if len(a.sub.preparados)+len(a.sub.cola) != 0 {
		t.Error("recuperarla no es subirla")
	}
	g.salir()
	test.Tap(enCapa(t, w, a.v.Traduce("upload.prepare.discard")))
	if n := quedan(t, a.Grabaciones); n != 0 {
		t.Errorf("descartada, quedan %d en el disco", n)
	}
}

// TestDescartarAlVolver: en lo que se ofrece, cerrar lo deja para otro día y «Descartar»
// pregunta antes de borrar.
func TestDescartarAlVolver(t *testing.T) {
	d := unDispositivo(t)
	a, _ := appDePrueba(t, servicioCompleto(), true)
	a.Grabaciones = d.de(t, "ana")
	guardada(t, a)
	a.Cerrar()

	b, w, _ := d.volver(t, "ana")
	if !ofrecida(b, w) {
		t.Fatal("no se ofrece lo que esperaba en «Antes de subir»")
	}
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	b.Cerrar()

	b, w, _ = d.volver(t, "ana")
	if !ofrecida(b, w) {
		t.Fatal("cerrar el diálogo la perdió")
	}
	test.Tap(enCapa(t, w, b.v.Traduce("upload.prepare.discard")))
	if quedan(t, b.Grabaciones) == 0 {
		t.Fatal("se borró sin preguntar")
	}
	test.Tap(enCapa(t, w, b.v.Traduce("upload.prepare.discard")))
	if n := quedan(t, b.Grabaciones); n != 0 || ofrecida(b, w) {
		t.Errorf("quedan %d en el disco", n)
	}
}

// TestUnaCaidaNoPierdeLoGrabado: sin rematar el fichero vale lo guardado hasta ahí. Mientras
// se graba, otra ventana de la misma cuenta no la ofrece; y lo que se sube ya dice su duración.
func TestUnaCaidaNoPierdeLoGrabado(t *testing.T) {
	d := unDispositivo(t)
	g := d.de(t, "ana")
	f, err := g.crear("Grabación.webm", false)
	if err != nil {
		t.Fatal(err)
	}
	f.alDia = time.Now().Add(-guardarCada) // ya toca guardar
	v, err := video.Grabar(f, 320, 180, false)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		img := camara.I420(320, 180)
		rellenar(img.Y, byte(i*5))
		if i == 39 {
			f.alDia = time.Now().Add(-guardarCada)
		}
		if err := v.Imagen(img, time.Duration(i)*50*time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	if b, w, _ := d.volver(t, "ana"); ofrecida(b, w) {
		t.Fatal("se ofrece una que se está grabando")
	}
	g.cerrar() // la caída: el sistema suelta el cerrojo y nadie remata nada

	a, w, vaciar := d.volver(t, "ana")
	test.Tap(enCapa(t, w, a.v.Traduce("record.recover")))
	r := a.grabadora
	vaciar("la revisión", func() bool { return r.paso == pasoRevisar })
	if r.lo.cinta.Duracion < 1900*time.Millisecond {
		t.Errorf("se recuperan %v de dos segundos", r.lo.cinta.Duracion)
	}
	r.usar()
	vaciar("que llegue a Subir", func() bool { return len(a.sub.preparados) == 1 })
	p := a.sub.preparados[0]
	f, err = a.Grabaciones.abrir(p.Ruta)
	if err != nil {
		t.Fatal(err)
	}
	if x, err := video.Abrir(f); err != nil || x.Duracion < 1900*time.Millisecond || p.Tamano != f.ficha.Tamano {
		t.Errorf("va a subirse %+v (%v)", p, err)
	}
	if n := quedan(t, a.Grabaciones); n != 2 {
		t.Errorf("la que se quedó a medias sigue ahí: %d", n)
	}
}

// TestSubirlaLaBorraYFallarNo: una subida que falla la devuelve a «Antes de subir», y una que
// termina la borra.
func TestSubirlaLaBorraYFallarNo(t *testing.T) {
	s := servicioCompleto()
	s.sinSitio = true
	a, _ := appDePrueba(t, s, true)
	a.Grabaciones = unDispositivo(t).de(t, "ana")
	a.Ir(RutaSubir)
	ruta := guardada(t, a)
	a.empezarSubida()
	if a.sub.cola[0].Fase != Fallida || len(a.sub.preparados) != 1 || a.sub.preparados[0].Ruta != ruta || quedan(t, a.Grabaciones) != 2 {
		t.Fatalf("tras fallar: %+v, y en el disco %d", a.sub, quedan(t, a.Grabaciones))
	}
	if a.sub.preparados[0].Estimacion == nil {
		t.Error("sin su estimación no se puede volver a subir")
	}
	s.sinSitio = false
	a.empezarSubida()
	if e := a.sub.cola[1]; e.Fase != Procesando || !contiene(s.vistas(), "PUT /api/v1/videos/v99/original? <17428 bytes video/webm>") {
		t.Errorf("no se subió entera: %+v", e)
	}
	if n := quedan(t, a.Grabaciones); n != 0 || len(a.sub.preparados) != 0 {
		t.Errorf("subida, quedan %d en el disco", n)
	}
}

// TestCerrarPreguntaPorLaGrabacion mientras se graba y mientras espera, y no por lo demás.
func TestCerrarPreguntaPorLaGrabacion(t *testing.T) {
	a, w, vaciar, aparatos := conAparatos(t)
	a.Grabaciones = unDispositivo(t).de(t, "ana")
	a.anadir([]string{fixtureWebM})
	a.abrirGrabadora()
	if a.HayGrabacion() {
		t.Fatal("pregunta sin nada grabado")
	}
	a.grabadora.salir()
	grabar(t, a, vaciar, aparatos, false)
	if !a.HayGrabacion() {
		t.Fatal("cerrar a media grabación no pregunta")
	}
	siguio := 0
	a.PreguntarPorGrabacion(func() { siguio++ })
	if !hayTexto(w.Canvas().Overlays().Top(), a.v.Traduce("record.pendingClose")) || siguio != 0 {
		t.Fatal("no se dice qué pasa con la grabación")
	}
	test.Tap(enCapa(t, w, a.v.Traduce("ui.cancel")))
	if siguio != 0 || !a.HayGrabacion() || a.grabadora.paso != pasoGrabando {
		t.Fatal("cancelar tiene que dejarlo todo como estaba")
	}
	a.PreguntarPorGrabacion(func() { siguio++ })
	test.Tap(enCapa(t, w, a.v.Traduce("ui.close")))
	if siguio != 1 || a.HayGrabacion() {
		t.Errorf("al aceptar sigue %d veces; ¿vuelve a preguntar? %v", siguio, a.HayGrabacion())
	}

	b, _ := appDePrueba(t, servicioCompleto(), true)
	b.Grabaciones = unDispositivo(t).de(t, "ana")
	guardada(t, b)
	if !b.HayGrabacion() {
		t.Error("cerrar con una en «Antes de subir» no pregunta")
	}
}

// TestSinAlmacenSeGrabaIgual, pero se dice que al cerrar se pierde, y no queda nada en la
// carpeta temporal.
func TestSinAlmacenSeGrabaIgual(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	a, w, vaciar, aparatos := conAparatos(t)
	grabar(t, a, vaciar, aparatos, false)
	a.PreguntarPorGrabacion(func() {})
	if !hayTexto(w.Canvas().Overlays().Top(), a.v.Traduce("record.discardBody")) {
		t.Error("no se dice que se pierde")
	}
	carpeta := a.Grabaciones.dePaso
	a.Cerrar()
	if _, err := os.Stat(carpeta); carpeta == "" || err == nil {
		t.Errorf("sigue en %q", carpeta)
	}
}

// TestLoGrabadoVaCifradoYPorTrozos: en el disco no hay nada del vídeo a la vista, se puede
// escribir y leer saltando, y borrarla mientras se graba no deja trozos sueltos.
func TestLoGrabadoVaCifradoYPorTrozos(t *testing.T) {
	d := unDispositivo(t)
	g := d.de(t, "ana")
	c, err := g.crear("Reunión privada.webm", false)
	if err != nil {
		t.Fatal(err)
	}
	quiero := bytes.Repeat([]byte("lo que se dijo en la reunión. "), 25_000) // casi tres trozos
	for x := quiero; len(x) > 0; {
		n := min(len(x), 7001)
		if _, err := c.Write(x[:n]); err != nil {
			t.Fatal(err)
		}
		x = x[n:]
	}
	copy(quiero[100:], "CABECERA") // como la duración, que se escribe al final
	if _, err := c.Seek(100, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("CABECERA")); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := g.abrir(c.ruta())
	if err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(l); err != nil || !bytes.Equal(b, quiero) {
		t.Fatalf("se leen %d bytes de %d (%v)", len(b), len(quiero), err)
	}
	if _, err := l.Seek(-10, io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(l); !bytes.Equal(b, quiero[len(quiero)-10:]) {
		t.Errorf("el final es %q", b)
	}
	err = filepath.WalkDir(d.dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		for _, x := range []string{"reuni", "Reuni", "CABECERA", "bG8gcXVlIHNl"} { // en claro y en base64
			if strings.Contains(p+string(b), x) {
				t.Errorf("en %s se lee %q", filepath.Base(p), x)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	acabar := g.borrar(c.ruta())
	if _, err := g.abrir(c.ruta()); err == nil {
		t.Error("borrada, todavía se abre")
	}
	if _, err := c.Seek(0, io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(make([]byte, 2*trozoGrabado)); err == nil {
		t.Error("borrada, todavía admite más")
	}
	_ = c.Close()
	acabar()
	if n := quedan(t, g); n != 0 {
		t.Errorf("quedan %d trozos sueltos", n)
	}
}
