// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// memoria es el almacén de una persona.
type memoria map[string]string

func (m memoria) Leer(c string) string { return m[c] }
func (m memoria) Poner(c, v string)    { m[c] = v }

// conMemoria le da a la app dónde recordar y quién es.
func conMemoria(a *App) memoria {
	m := memoria{}
	a.Almacen, a.Yo = m, func() string { return "u-Ana Pérez" }
	return m
}

// primero es el primer objeto de ese tipo, dentro de `o`, que cumple `vale`.
func primero[T fyne.CanvasObject](o fyne.CanvasObject, vale func(T) bool) (hallado T, hay bool) {
	if o == nil || !o.Visible() {
		return hallado, false
	}
	if x, es := o.(T); es && vale(x) {
		return x, true
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if x, es := primero(h, vale); es {
			return x, true
		}
	}
	return hallado, false
}

// enCapa es el botón con ese texto de lo que está abierto encima.
func enCapa(t *testing.T, w fyne.Window, texto string) *ui.Boton {
	t.Helper()
	b, hay := primero(w.Canvas().Overlays().Top(), func(b *ui.Boton) bool { return b.Texto == texto })
	if !hay {
		t.Fatalf("en lo que hay abierto no está el botón «%s»", texto)
	}
	return b
}

// asentar deja correr un momento lo que espera en la cola de la interfaz.
func asentar(vaciar func(string, func() bool)) {
	fin := time.Now().Add(80 * time.Millisecond)
	vaciar("nada", func() bool { return time.Now().After(fin) })
}

func hayTexto(o fyne.CanvasObject, texto string) bool {
	return o != nil && strings.Contains(textosDe(o), texto)
}

// conCapitulos es una descripción con índice y con texto alrededor.
const conCapitulos = "Lo que se vio.\n0:00 Inicio\n0:01 Las cuentas\nGracias."

// verConMemoria abre un vídeo de dos segundos con capítulos y recordando los gustos.
func verConMemoria(t *testing.T) (*App, fyne.Window, func(string, func() bool), *servicioFalso, memoria) {
	t.Helper()
	s := servicioCompleto()
	s.escalera = true
	s.mios[0].Description = conCapitulos
	a, w := appDePrueba(t, s, true)
	m := conMemoria(a)
	vaciar := colaDeInterfaz(t, a)
	a.AbrirMedia = nil
	a.AbrirVideo("v01")
	vaciar("el vídeo y sus comentarios", func() bool {
		if a.reproductor == nil || a.visor.Mando == nil || len(a.ver.comentarios) == 0 {
			return false
		}
		img, _ := a.reproductor.UltimoFotograma()
		return img != nil
	})
	return a, w, vaciar, s, m
}

// TestLosGustosDelReproductorSeRecuerdan: velocidad, volumen, silencio y calidad pasan al
// vídeo siguiente, y se guardan para quien está dentro.
func TestLosGustosDelReproductorSeRecuerdan(t *testing.T) {
	a, _, vaciar, _, m := verConMemoria(t)
	a.elegirVelocidad(1.5)
	a.visor.AlVolumen(0.4)
	a.alternarSilencio()
	if g := ValidarGustos(m[claveGustos]); g.Velocidad != 1.5 || g.Volumen != 0.4 || !g.Silencio {
		t.Fatalf("se guardó %q", m[claveGustos])
	}
	viejo := a.reproductor
	a.AbrirVideo("v02")
	vaciar("el segundo vídeo", func() bool { return a.reproductor != nil && a.reproductor != viejo })
	if r := a.reproductor; r.Velocidad() != 1.5 || !r.Silenciado() || a.visor.volumen != 0.4 || a.visor.Velocidad != 1.5 {
		t.Errorf("el segundo sale a %v×, silencio %v, volumen %v", r.Velocidad(), r.Silenciado(), a.visor.volumen)
	}
}

// TestCapitulosTramoYPaso: los botones de capítulo saltan, el tramo A–B da la vuelta
// mientras suena y el fotograma a fotograma solo anda en pausa.
func TestCapitulosTramoYPaso(t *testing.T) {
	a, _, vaciar, _, _ := verConMemoria(t)
	r := a.reproductor
	if len(a.visor.Capitulos) != 2 || a.visor.vecinos[1] == nil {
		t.Fatalf("no salen los capítulos: %+v", a.visor.Capitulos)
	}
	a.saltarCapitulo(1)
	if r.Posicion() != time.Second {
		t.Errorf("el siguiente capítulo lleva a %v", r.Posicion())
	}
	a.saltarCapitulo(-1)
	if r.Posicion() != 0 {
		t.Errorf("el anterior lleva a %v", r.Posicion())
	}

	vaciar("el fotograma", func() bool { img, en := r.UltimoFotograma(); return img != nil && en == 0 })
	a.runa('.')
	vaciar("el de al lado", func() bool { _, en := r.UltimoFotograma(); return en > 0 })
	if _, en := r.UltimoFotograma(); en > 100*time.Millisecond {
		t.Errorf("un paso llevó a %v", en)
	}

	r.Buscar(300 * time.Millisecond)
	a.marcarTramo()
	r.Buscar(1400 * time.Millisecond)
	a.marcarTramo()
	if tr := a.ver.tramo; tr.A != 300*time.Millisecond || tr.B != 1400*time.Millisecond || !a.visor.MasActivo {
		t.Fatalf("el tramo es %+v (resaltado %v)", tr, a.visor.MasActivo)
	}
	r.Buscar(time.Second)
	r.Reproducir()
	vueltas, antes, lejos := 0, time.Duration(0), time.Duration(0)
	vaciar("dos vueltas", func() bool {
		pos := r.Posicion()
		if pos < antes-100*time.Millisecond {
			vueltas++
		}
		antes, lejos = pos, max(lejos, pos)
		return vueltas >= 2
	})
	if lejos > 1700*time.Millisecond {
		t.Errorf("con el tramo hasta 1,4 s llegó a %v", lejos)
	}
	antesDePaso := r.Posicion()
	a.pasoFotograma(-1)
	if d := r.Posicion() - antesDePaso; d < 0 {
		t.Error("con el vídeo en marcha «,» no hace nada")
	}
	a.marcarTramo()
	if a.ver.tramo.HayA || a.visor.MasActivo {
		t.Error("la tercera vez se quita")
	}
}

// TestElTemporizadorMandaAlAcabar: «al acabar el vídeo» gana a repetir y a la lista; a la
// hora se para lo que suene.
func TestElTemporizadorMandaAlAcabar(t *testing.T) {
	a, _, vaciar, _, m := verConMemoria(t)
	m[claveDespues] = `["v01","v02"]`
	r := a.reproductor
	a.ver.repetir = true
	a.ponerApagado(0, true)
	if !a.visor.MasActivo {
		t.Error("con el temporizador puesto el botón se resalta")
	}
	r.Buscar(1800 * time.Millisecond)
	r.Reproducir()
	vaciar("el final", r.Terminado)
	vaciar("el temporizador", func() bool { return !a.apagado.activo() })
	if a.ver.cuenta != nil || a.ver.id != "v01" || !r.Terminado() {
		t.Error("al acabar no sigue nada: ni repite ni pasa al siguiente")
	}

	r.Buscar(0)
	r.Reproducir()
	a.ponerApagado(15, false)
	a.ponerApagado(30, false)
	if a.apagado.minutos != 30 {
		t.Errorf("quedan %d minutos", a.apagado.minutos)
	}
	a.apagar()
	if !r.Pausado() || a.apagado.activo() {
		t.Error("a la hora no se paró")
	}
}

// TestLosSubtitulosDelDispositivo: se leen y se pintan a su hora; uno roto o enorme se dice
// y deja los que hubiera.
func TestLosSubtitulosDelDispositivo(t *testing.T) {
	a, w, vaciar, _, _ := verConMemoria(t)
	dir := t.TempDir()
	elegir := func(nombre, texto string) {
		t.Helper()
		ruta := filepath.Join(dir, nombre)
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
		a.ElegirSubtitulos = func() (string, error) { return ruta, nil }
		a.elegirSubtitulos()
		asentar(vaciar)
	}
	elegir("bien.srt", "1\n00:00:00,000 --> 00:00:09,000\n<b>Hola</b> a <script>todos\n")
	if len(a.ver.frases) != 1 || a.ver.subtitulos != "bien.srt" || a.visor.frase.texto == "" {
		t.Fatalf("frases %+v, en pantalla %q", a.ver.frases, a.visor.frase.texto)
	}
	if en := a.visor.frase.texto; strings.Contains(en, "<b>") {
		t.Errorf("las marcas no se enseñan: %q", en)
	}
	for nombre, x := range map[string]struct{ texto, clave string }{
		"roto.srt":   {"esto no son subtítulos", "player.captionsBad"},
		"enorme.vtt": {strings.Repeat("x", SubtitulosMax+1), "player.captionsTooBig"},
	} {
		elegir(nombre, x.texto)
		if a.ver.subtitulos != "bien.srt" || len(a.ver.frases) != 1 {
			t.Errorf("%s quitó los que había", nombre)
		}
		if !hayTexto(w.Content(), a.v.Traduce(x.clave)) {
			t.Errorf("%s: no se dice «%s»", nombre, a.v.Traduce(x.clave))
		}
	}
	a.quitarSubtitulos()
	if a.visor.frase.texto != "" || a.ver.frases != nil {
		t.Error("no se quitaron")
	}
}

// TestGuardarElFotograma deja un PNG del tamaño del vídeo con el título y el momento.
func TestGuardarElFotograma(t *testing.T) {
	a, w, vaciar, _, _ := verConMemoria(t)
	var nombre string
	var ancho int
	a.Guardar = func(n string, r io.Reader) (string, error) {
		img, err := png.Decode(r)
		if err == nil {
			nombre, ancho = n, img.Bounds().Dx()
		}
		return "/Descargas/" + n, err
	}
	a.guardarFotograma()
	asentar(vaciar)
	if suyo, _ := a.reproductor.Tamano(); ancho == 0 || ancho != suyo || !strings.HasSuffix(nombre, "0.00.png") {
		t.Errorf("guardó %q de %d", nombre, ancho)
	}
	var copiado []byte
	antes := ponerImagen
	t.Cleanup(func() { ponerImagen = antes })
	ponerImagen = func(_ context.Context, b []byte) error { copiado = b; return nil }
	a.copiarFotograma()
	asentar(vaciar)
	if img, err := png.Decode(bytes.NewReader(copiado)); err != nil || img.Bounds().Dx() != ancho {
		t.Errorf("no se copió la misma imagen (%v)", err)
	}
	if !hayTexto(w.Content(), a.v.Traduce("player.frameCopied")) {
		t.Error("no se dice que se ha copiado")
	}
	a.Guardar = func(string, io.Reader) (string, error) { return "", errors.New("disco lleno") }
	a.guardarFotograma()
	asentar(vaciar)
	if !hayTexto(w.Content(), a.v.Traduce("player.frameError")) {
		t.Error("si no se puede guardar, se dice")
	}
}

// TestLasTeclasDeLetra: solo en la página de un vídeo, sin nada encima, y todas en la hoja.
func TestLasTeclasDeLetra(t *testing.T) {
	a, w, vaciar, _, _ := verConMemoria(t)
	r := a.reproductor
	a.runa('>')
	if r.Velocidad() != 1.25 {
		t.Errorf("«>» la dejó en %v", r.Velocidad())
	}
	a.runa('<')
	if r.Velocidad() != 1 {
		t.Errorf("«<» la dejó en %v", r.Velocidad())
	}
	a.HojaPropia = true
	al := a.runa
	al('?')
	hoja := w.Canvas().Overlays().Top()
	if hoja == nil {
		t.Fatal("«?» no abre la hoja")
	}
	leido := textosDe(hoja)
	if titulo := a.v.Traduce("shell.shortcuts.title"); titulo == "shell.shortcuts.title" {
		t.Error("el título de la hoja sale sin traducir")
	}
	for _, clave := range []string{"shortcuts.frame", "shortcuts.speed", "player.cinema", "player.fullscreen", "shell.shortcuts.title"} {
		if !strings.Contains(leido, a.v.Traduce(clave)) {
			t.Errorf("la hoja no dice «%s»: %s", a.v.Traduce(clave), leido)
		}
	}
	al('>') // con la hoja abierta no se toca el vídeo
	if r.Velocidad() != 1 {
		t.Error("con algo abierto encima las teclas no van al vídeo")
	}
	w.Canvas().Overlays().Remove(hoja)
	a.Ir(RutaInicio)
	asentar(vaciar)
	if a.GruposDeAtajos() != nil {
		t.Error("fuera del vídeo no hay teclas que enseñar")
	}
	a.Arrancar()
	if w.Canvas().OnTypedRune() == nil {
		t.Error("nadie escucha las teclas de letra")
	}
}

// TestElModoCineEsDeEscritorio: ocupa el ancho entero en una ventana ancha; en el teléfono
// no se ofrece.
func TestElModoCineEsDeEscritorio(t *testing.T) {
	a, w, _, _, _ := verConMemoria(t)
	antes := a.visor.fondo.Size().Width
	a.tecla(&fyne.KeyEvent{Name: fyne.KeyT})
	if !a.cine || a.visor.fondo.Size().Width <= antes {
		t.Errorf("cine %v, de %v a %v", a.cine, antes, a.visor.fondo.Size().Width)
	}
	if alto := a.visor.fondo.Size().Height; alto > w.Canvas().Size().Height {
		t.Errorf("el cuadro mide %v y no cabe en la ventana", alto)
	}
	a.tecla(&fyne.KeyEvent{Name: fyne.KeyT})
	if a.cine {
		t.Error("la misma tecla sale")
	}
	a.Movil = true
	a.alternarCine()
	if a.cine || a.ajustarCine() {
		t.Error("en el teléfono no hay modo cine")
	}
}

// TestLasNotasSonDeEsteDispositivo: el minuto se fija al empezar a escribir, se guardan con
// su vídeo, se cambian, se exportan y se borran preguntando.
func TestLasNotasSonDeEsteDispositivo(t *testing.T) {
	a, w, vaciar, s, m := verConMemoria(t)
	pedidas := len(s.vistas())
	a.reproductor.Buscar(1100 * time.Millisecond)
	a.nota.PonerTexto("Revisar")
	a.reproductor.Buscar(0)
	a.nota.PonerTexto("Revisar la suma")
	a.ponerNota()
	notas := a.todasLasNotas()["v01"]
	if len(notas) != 1 || notas[0].S != 1 || notas[0].Texto != "Revisar la suma" || a.nota.Texto() != "" {
		t.Fatalf("notas %+v, campo %q", notas, a.nota.Texto())
	}
	if !strings.Contains(m[claveNotas], "Revisar la suma") {
		t.Errorf("no está en el almacén: %q", m[claveNotas])
	}
	a.datosNotas().AlCambiar(notas[0])
	a.nota.PonerTexto("Revisar la resta")
	a.ponerNota()
	if n := a.todasLasNotas()["v01"]; len(n) != 1 || n[0].Texto != "Revisar la resta" || n[0].S != 1 {
		t.Errorf("al cambiarla quedó %+v", n)
	}
	var nombre, texto string
	a.Guardar = func(n string, r io.Reader) (string, error) {
		b, err := io.ReadAll(r)
		nombre, texto = n, string(b)
		return n, err
	}
	a.exportarNotas()
	asentar(vaciar)
	if !strings.HasSuffix(nombre, ".txt") || !strings.Contains(texto, "0:01") || !strings.Contains(texto, "Revisar la resta") {
		t.Errorf("exportó %q: %q", nombre, texto)
	}
	a.datosNotas().AlBorrar(a.todasLasNotas()["v01"][0])
	if len(a.todasLasNotas()["v01"]) != 1 {
		t.Fatal("se borró sin preguntar")
	}
	test.Tap(enCapa(t, w, a.v.Traduce("comments.delete")))
	if len(a.todasLasNotas()["v01"]) != 0 {
		t.Error("no se borró")
	}
	if n := s.vistas()[pedidas:]; len(n) > 0 {
		t.Errorf("las notas no salen de aquí, y se pidió %q", n)
	}
}

// TestVerDespuesSigueConElSiguiente: al acabar uno de la lista se ofrece el siguiente que se
// pueda ver, con cuenta atrás; cancelar no lo abre y «Ver ahora» sí, ya en marcha.
func TestVerDespuesSigueConElSiguiente(t *testing.T) {
	a, _, vaciar, _, m := verConMemoria(t)
	m[claveDespues] = `["v01","borrado","v03"]`
	a.reproductor.Buscar(1800 * time.Millisecond)
	a.reproductor.Reproducir()
	vaciar("la cuenta atrás", func() bool { return a.ver.cuenta != nil })
	if m[claveDespues] != `["v03"]` {
		t.Errorf("en la lista queda %s: el visto y el borrado se van solos", m[claveDespues])
	}
	if !hayTexto(a.visor.encima, "Bienvenida al equipo de soporte") {
		t.Error("no dice cuál viene")
	}
	no, _ := primero(a.visor.encima, func(b *ui.Boton) bool { return b.Texto == a.v.Traduce("ui.cancel") })
	test.Tap(no)
	if a.ver.cuenta != nil || a.visor.encima != nil || a.ver.id != "v01" {
		t.Fatal("cancelar no paró la cuenta")
	}
	a.contarSiguiente(misVideos()[2])
	si, _ := primero(a.visor.encima, func(b *ui.Boton) bool { return b.Texto == a.v.Traduce("later.playNow") })
	test.Tap(si)
	vaciar("el siguiente en marcha", func() bool {
		return a.ver.id == "v03" && a.reproductor != nil && !a.reproductor.Pausado()
	})
	a.AbrirVideo("v02")
	vaciar("otro abierto a mano", func() bool { return a.ver.id == "v02" && a.reproductor != nil })
	if !a.reproductor.Pausado() {
		t.Error("solo empieza solo el de la lista")
	}
}

// TestSeguirViendoEnInicio: salen los empezados y los de la lista; uno borrado se olvida sin
// decir nada y «Quitar» lo quita.
func TestSeguirViendoEnInicio(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	m := conMemoria(a)
	m[claveDespues] = `["v20","borrado"]`
	hoy := time.Now().UnixMilli()
	GuardarPuntos(a.persona(), Puntos{"v01": {S: 60, T: 600, En: hoy}, "quitado": {S: 60, T: 600, En: hoy}, "v02": {S: 30, T: 600, En: hoy - 60_000}})
	t.Cleanup(func() { GuardarPuntos("u-Ana Pérez", Puntos{}) })
	a.Ir(RutaInicio)
	var d Inicio
	d.Mios = a.ini.d.Mios
	a.completarInicio(&d)
	if ids := idsDe(d.Continuar); !slices.Equal(ids, []string{"v01", "v02"}) {
		t.Errorf("seguir viendo: %v", ids)
	}
	if m[claveDespues] != `["v20"]` {
		t.Errorf("el que ya no está sigue en la lista: %s", m[claveDespues])
	}
	if _, hay := LeerPuntos(a.persona())["quitado"]; hay {
		t.Error("el punto del que ya no está sigue")
	}
	if hayTexto(w.Content(), a.v.Traduce("errors.title")) {
		t.Error("un vídeo que ya no está no es un error")
	}
	d.AlOlvidar("v01")
	a.completarInicio(&d)
	if ids := idsDe(d.Continuar); !slices.Equal(ids, []string{"v02"}) {
		t.Errorf("tras quitarlo quedan %v", ids)
	}
}

func idsDe(vs []api.CastVideo) []string {
	out := make([]string, 0, len(vs))
	for _, x := range vs {
		out = append(out, x.ID)
	}
	return out
}

// TestVariosVideosALaVez: borrar pregunta, va de uno en uno, y el que falla se dice por su
// título y se queda marcado; enseñarlos a cualquiera pregunta otra vez.
func TestVariosVideosALaVez(t *testing.T) {
	s := servicioCompleto()
	a, w := appDePrueba(t, s, true)
	a.Ir(RutaInicio)
	a.ini.elegidos = map[string]bool{}
	for _, id := range []string{"v01", "v02", "v03"} {
		a.marcar(id)
	}
	borrados := func() int {
		n := 0
		for _, v := range s.vistas() {
			if strings.HasPrefix(v, "DELETE ") {
				n++
			}
		}
		return n
	}
	s.estados = map[string]int{"DELETE v02": 500, "DELETE v03": 404}
	test.Tap(buscarBoton(t, w, a.v.Traduce("comments.delete")))
	if borrados() != 0 {
		t.Fatal("se borró sin preguntar")
	}
	if capa := w.Canvas().Overlays().Top(); !hayTexto(capa, "3") || !hayTexto(capa, a.v.Traduce("select.deleteDescription")) {
		t.Errorf("la pregunta no dice cuántos ni que no se recuperan: %s", textosDe(capa))
	}
	test.Tap(enCapa(t, w, a.v.Traduce("comments.delete")))
	if borrados() != 3 {
		t.Errorf("%d peticiones para tres vídeos", borrados())
	}
	if len(a.ini.elegidos) != 1 || !a.ini.elegidos["v02"] {
		t.Errorf("siguen marcados %v y solo falló v02 (el 404 ya no estaba)", a.ini.elegidos)
	}
	if !hayTexto(w.Content(), "Formación: firma electrónica en Sytue Docs") {
		t.Error("no dice cuál falta")
	}

	publicar := func() int {
		n := 0
		for _, v := range s.vistas() {
			if strings.HasPrefix(v, "PATCH ") && strings.Contains(v, `"visibility":"public"`) {
				n++
			}
		}
		return n
	}
	a.ponerVisibilidadDeLote(misVideos()[:2], api.CastPublic)
	if publicar() != 0 {
		t.Fatal("se hicieron públicos sin preguntar")
	}
	test.Tap(enCapa(t, w, a.v.Traduce("ui.save")))
	if publicar() != 2 {
		t.Errorf("%d peticiones para dos vídeos", publicar())
	}
	a.ponerVisibilidadDeLote(misVideos()[:1], api.CastOrg)
	if w.Canvas().Overlays().Top() != nil || !contiene(s.vistas(), `PATCH /api/v1/videos/v01? {"visibility":"org"}`) {
		t.Error("cerrarlos no pregunta")
	}
}

// TestLosComentariosSeOrdenanYSeBuscan, y el minuto se escribe donde está el cursor.
func TestLosComentariosSeOrdenanYSeBuscan(t *testing.T) {
	a, w, _, _, _ := verConMemoria(t)
	a.busca.PonerTexto("region norte") // sin el acento
	if hayTexto(w.Content(), "Muy claro, gracias") || !hayTexto(w.Content(), "Las cifras de la región norte") {
		t.Error("la búsqueda no filtra")
	}
	a.busca.PonerTexto("nada de nada")
	if !hayTexto(w.Content(), a.v.Traduce("comments.noMatch", i18n.Vars{"query": "nada de nada"})) {
		t.Error("sin resultados no se dice")
	}
	a.busca.PonerTexto("")
	a.reproductor.Buscar(time.Second)
	a.comentario.PonerTextoAlFinal("Mirad")
	a.ponerMinuto()
	if c := a.comentario.Texto(); c != "Mirad 0:01 " {
		t.Errorf("quedó %q", c)
	}
}

// TestLasOpcionesDeInsertar cambian el código y no el enlace.
func TestLasOpcionesDeInsertar(t *testing.T) {
	a, _, _, _, _ := verConMemoria(t)
	a.ver.video.Visibility = api.CastPublic
	d := a.datosCompartir()
	viejo := d.Insercion
	if strings.Contains(viejo, "?") {
		t.Errorf("sin opciones el código es el de siempre: %s", viejo)
	}
	d.AlInsertar(OpcionesInsercion{Autoplay: true, Bucle: true})
	d2 := a.datosCompartir()
	if d2.Insercion == viejo || !strings.Contains(d2.Insercion, "autoplay=1") || d2.Enlace != d.Enlace {
		t.Errorf("código %s, enlace %s", d2.Insercion, d2.Enlace)
	}
}

// TestElEditorDeCapitulosNoPierdeNada: escribe sus líneas en la descripción, deja las demás
// como están y se guarda con el Guardar de siempre.
func TestElEditorDeCapitulosNoPierdeNada(t *testing.T) {
	s := servicioCompleto()
	s.mios[0].Description = conCapitulos
	a, w := appDePrueba(t, s, true)
	vaciar := colaDeInterfaz(t, a)
	a.AbrirMedia = nil
	a.AbrirGestionar("v01")
	vaciar("el reproductor", func() bool { return a.visor != nil && a.visor.Mando != nil })
	if n := len(a.ges.capitulos); n != 2 || !hayTexto(w.Content(), a.v.Traduce("chapters.hint")) {
		t.Fatalf("salen %d capítulos", n)
	}
	a.gCapitulos[1].PonerTexto("Las cuentas del trimestre")
	a.gCapitulos[1].AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if d := a.gDescripcion.Texto(); d != "Lo que se vio.\n0:00 Inicio\n0:01 Las cuentas del trimestre\nGracias." {
		t.Errorf("al cambiar el título quedó %q", d)
	}
	a.irAlMinuto(2 * time.Second)
	a.gCapitulo.PonerTexto("Final")
	test.Tap(buscarBoton(t, w, a.v.Traduce("chapters.addHere")))
	quiero := []Capitulo{{0, "Inicio"}, {time.Second, "Las cuentas del trimestre"}, {2 * time.Second, "Final"}}
	if !slices.Equal(LineasDeCapitulo(a.gDescripcion.Texto()), quiero) || a.gCapitulo.Texto() != "" {
		t.Errorf("al añadir quedó %q", a.gDescripcion.Texto())
	}
	quitar := hayIcono(w, a.v.Traduce("chapters.remove", i18n.Vars{"title": "Las cuentas del trimestre"}))
	if quitar == nil {
		t.Fatal("no se puede quitar")
	}
	test.Tap(quitar)
	d := a.gDescripcion.Texto()
	if strings.Contains(d, "cuentas") || !strings.HasPrefix(d, "Lo que se vio.\n0:00 Inicio\n") || !strings.Contains(d, "Gracias.") {
		t.Errorf("al quitar quedó %q", d)
	}
	// Lo escrito a mano en el campo entra en la lista.
	a.gDescripcion.PonerTexto(d + "\n1:00 A mano")
	if n := len(a.ges.capitulos); n != 3 {
		t.Errorf("la línea escrita a mano no sale: %d", n)
	}
	// Lo que no cabe se dice y no se escribe a medias.
	lleno := "0:00 Inicio\n" + strings.Repeat("x", descripcionMax-12)
	a.gDescripcion.PonerTexto(lleno)
	a.gCapitulo.PonerTexto("Uno más")
	a.anadirCapitulo()
	if a.gDescripcion.Texto() != lleno || !hayTexto(w.Content(), a.v.Traduce("chapters.tooLong")) || a.gCapitulo.Texto() == "" {
		t.Error("lo que no cabe ni se dice ni se conserva")
	}
	a.gDescripcion.PonerTexto(d)
	a.guardar()
	asentar(vaciar)
	if !slices.ContainsFunc(s.vistas(), func(v string) bool {
		return strings.HasPrefix(v, "PATCH ") && strings.Contains(v, fmt.Sprintf(`"description":%q`, d))
	}) {
		t.Errorf("no se guardó la descripción: %q", s.vistas())
	}
}

// TestElVisorEnPausaCambiaDeTema: con el vídeo parado nadie rehacía los mandos, y al pasar
// a oscuro se quedaban en blanco (visto en las capturas).
func TestElVisorEnPausaCambiaDeTema(t *testing.T) {
	a, _, _, _, _ := verConMemoria(t)
	antes := a.visor.fondoBarra.FillColor
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir("") })
	fyne.CurrentApp().Settings().SetTheme(fyne.CurrentApp().Settings().Theme())
	a.pintar()
	if a.visor.v.Variante != tema.Oscuro || a.visor.fondoBarra.FillColor == antes {
		t.Error("los mandos siguen con los colores de antes")
	}
}
