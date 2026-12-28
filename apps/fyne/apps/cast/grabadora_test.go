// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"errors"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/video"
)

// aparatosFalsos son una cámara, una pantalla y un micrófono de mentira que no paran de dar
// imagen y sonido. Cuentan los que siguen abiertos: es lo que vigila todo esto.
type aparatosFalsos struct {
	mu                  sync.Mutex
	cam, pant, voz      int
	micro               string // el último que se abrió
	sinCamara, sinMicro bool
}

func (d *aparatosFalsos) cuenta(que *int, n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	*que += n
}

// abiertos son los que hay encendidos ahora: cámara, pantalla y micrófono.
func (d *aparatosFalsos) abiertos() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.cam, d.pant, d.voz}
}

type fuenteFalsa struct {
	al     func()
	lados  image.Point
	brillo byte
	una    sync.Once
}

func (f *fuenteFalsa) Leer() (*image.YCbCr, bool) {
	img := camara.I420(f.lados.X, f.lados.Y)
	rellenar(img.Y, f.brillo)
	rellenar(img.Cb, 128)
	rellenar(img.Cr, 128)
	return img, true
}

func (f *fuenteFalsa) Cerrar() { f.una.Do(f.al) }

func (d *aparatosFalsos) camara() (camara.Fuente, error) {
	if d.sinCamara {
		return nil, camara.ErrSinPermiso
	}
	d.cuenta(&d.cam, 1)
	return &fuenteFalsa{al: func() { d.cuenta(&d.cam, -1) }, lados: image.Pt(64, 48), brillo: 220}, nil
}

func (d *aparatosFalsos) pantalla() (camara.Fuente, error) {
	d.cuenta(&d.pant, 1)
	return &fuenteFalsa{al: func() { d.cuenta(&d.pant, -1) }, lados: image.Pt(320, 180), brillo: 60}, nil
}

// tarjetaFalsa da 10 ms de sonido cada 10 ms.
type tarjetaFalsa struct {
	de    *aparatosFalsos
	micro string
}

func (s tarjetaFalsa) Abrir(capturado, _ func([]int16)) (func(), error) {
	if capturado == nil {
		return func() {}, nil // solo altavoz: es el reproductor
	}
	if s.de.sinMicro {
		return nil, errors.New("sin permiso")
	}
	s.de.mu.Lock()
	s.de.micro = s.micro
	s.de.mu.Unlock()
	s.de.cuenta(&s.de.voz, 1)
	parar, hecho := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(hecho)
		pcm := make([]int16, 480)
		for i := range pcm {
			pcm[i] = int16(8192 * (1 - 2*(i/24%2)))
		}
		for {
			select {
			case <-parar:
				return
			case <-time.After(10 * time.Millisecond):
				capturado(pcm)
			}
		}
	}()
	var una sync.Once
	return func() { una.Do(func() { close(parar); <-hecho; s.de.cuenta(&s.de.voz, -1) }) }, nil
}

// conAparatos monta la app con ellos y abre la grabadora.
func conAparatos(t *testing.T) (*App, fyne.Window, func(string, func() bool), *aparatosFalsos) {
	t.Helper()
	a, w := appDePrueba(t, servicioCompleto(), true)
	d := &aparatosFalsos{}
	a.Camara, a.Pantalla, a.Audio = d.camara, d.pantalla, tarjetaFalsa{de: d}
	a.Camaras = func() []camara.Dispositivo { return []camara.Dispositivo{{ID: "c1", Nombre: "FaceTime"}} }
	a.Microfonos = func() []camara.Dispositivo {
		return []camara.Dispositivo{{ID: "m1", Nombre: "Auriculares"}, {ID: "m2"}}
	}
	a.AudioDe = func(m string) llamada.Dispositivo { return tarjetaFalsa{de: d, micro: m} }
	vaciar := colaDeInterfaz(t, a)
	return a, w, vaciar, d
}

// TestLaAntesalaDeEmitirMideYSuelta: nada se abre sin pulsar; el medidor escucha el
// micrófono elegido y se apaga al silenciar, al empezar a emitir y al irse de la pantalla,
// y con él la cámara.
func TestLaAntesalaDeEmitirMideYSuelta(t *testing.T) {
	a, w, vaciar, d := conAparatos(t)
	a.Ir(RutaEmitir)
	vaciar("los aparatos", func() bool { return len(a.micros) == 2 && a.emi.directos != nil })
	if d.abiertos() != [3]int{} || a.medidor != nil {
		t.Fatalf("al entrar ya hay encendidos %v", d.abiertos())
	}
	if _, hay := primero(w.Content(), func(s *ui.Selector) bool {
		return s.Rotulo == a.v.Traduce("studio.browser.mic") && len(s.Opciones) == 3
	}); !hay {
		t.Error("no se puede elegir micrófono")
	}
	a.fuenteCamara()()
	vaciar("el nivel", func() bool { return a.medidor != nil && a.medidor.barra.Fraccion > 0 })
	if f := a.medidor.barra.Fraccion; f != 0.5 {
		t.Errorf("a medio recorrido la barra marca %v", f)
	}
	a.aparatosDeEmitir().AlMicro("m2")
	vaciar("el otro micrófono", func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.micro == "m2" && d.voz == 1
	})
	a.alternarMicro()
	vaciar("el silencio", func() bool { return d.abiertos() == [3]int{1, 0, 0} })
	a.alternarMicro()
	vaciar("el micrófono otra vez", func() bool { return d.abiertos() == [3]int{1, 0, 1} && a.medidor.cerrar != nil })

	a.Ir(RutaInicio)
	vaciar("que se apague todo al salir", func() bool { return d.abiertos() == [3]int{} })
	if a.emi.ahora.camara || a.medidor != nil {
		t.Error("al volver diría que la cámara sigue encendida")
	}

	// Al empezar a emitir el micrófono es de la sala, y es el elegido.
	a.Ir(RutaEmitir)
	a.fuenteCamara()()
	vaciar("la cámara y el nivel", func() bool { return a.medidor != nil && a.medidor.cerrar != nil && a.emi.ahora.camara })
	var micro llamada.Dispositivo
	a.Conectar = func(_, _ string, o llamadaOpciones) (Sala, error) { micro = o.Audio; return &salaFalsa{}, nil }
	a.tituloAhora.PonerTexto("Directo")
	a.empezarEmision()
	vaciar("la sala", func() bool { return a.emi.ahora.fase == EmisionEnDirecto })
	vaciar("que suelte el medidor", func() bool { return d.abiertos() == [3]int{} })
	if s, _ := micro.(tarjetaFalsa); s.micro != "m2" {
		t.Errorf("se emite con %+v y se eligió m2", micro)
	}
	if a.aparatosDeEmitir() != nil {
		t.Error("en directo no se ofrecen los selectores")
	}
}

// TestSinPermisoDeMicrofonoSeDice y no queda como encendido.
func TestSinPermisoDeMicrofonoSeDice(t *testing.T) {
	a, _, vaciar, d := conAparatos(t)
	d.sinMicro = true
	a.Ir(RutaEmitir)
	a.fuenteCamara()()
	vaciar("el aviso", func() bool { return a.emi.ahora.denegado })
	if a.emi.ahora.micro || a.medidor != nil {
		t.Error("el micrófono sale encendido y no lo está")
	}
}

// grabar abre la grabadora, enciende lo pedido y graba un momento.
func grabar(t *testing.T, a *App, vaciar func(string, func() bool), d *aparatosFalsos, pantalla bool) *grabadora {
	t.Helper()
	a.abrirGrabadora()
	g := a.grabadora
	if g == nil || d.abiertos() != [3]int{} {
		t.Fatalf("al abrirla hay encendidos %v", d.abiertos())
	}
	g.empezar()
	if g.paso != pasoAntesala {
		t.Fatal("empezó sin cámara ni pantalla")
	}
	g.alternar(false)
	vaciar("la cámara", func() bool { return g.cam != nil })
	if pantalla {
		g.alternar(true)
		vaciar("la pantalla", func() bool { return g.pant != nil })
	}
	g.ponerMicro(true)
	vaciar("el nivel", func() bool { return a.medidor != nil && a.medidor.cerrar != nil && a.medidor.barra.Fraccion > 0 })
	g.empezar()
	vaciar("un segundo grabado", func() bool { return strings.Contains(g.previa.marca.Texto, "0:01 / 30:00") })
	if !g.previa.marca.Visible() || !strings.Contains(g.previa.marca.Texto, a.v.Traduce("record.recording")) {
		t.Error("no se ve que se está grabando")
	}
	return g
}

// TestGrabarRecortarYUsar: se graban la pantalla con la cámara y el micrófono, se sueltan al
// parar, se recorta y lo que queda va a «Antes de subir», sin subirse solo.
func TestGrabarRecortarYUsar(t *testing.T) {
	a, w, vaciar, d := conAparatos(t)
	s := len(a.sub.cola)
	a.Ir(RutaEmitir)
	g := grabar(t, a, vaciar, d, true)
	img, ok := g.previa.imagen.Image.(*image.YCbCr)
	if !ok || img.Rect.Dx() != 320 {
		t.Fatalf("se graba %v", g.previa.imagen.Image.Bounds())
	}
	if en := sitioDeCamara(320, 180, 64, 48); img.Y[(en.Min.Y+4)*img.YStride+en.Min.X+4] != 220 || img.Y[10*img.YStride+10] != 60 {
		t.Error("la cámara no va en la esquina de la pantalla")
	}
	// Bastante más del segundo que queda al recortar: con uno justo no habría qué quitar.
	masTarde := time.Now().Add(500 * time.Millisecond)
	vaciar("medio segundo más", func() bool { return time.Now().After(masTarde) })
	test.Tap(enCapa(t, w, a.v.Traduce("record.stop")))
	vaciar("que se suelte todo", func() bool { return d.abiertos() == [3]int{} })
	vaciar("la revisión", func() bool { return g.paso == pasoRevisar })
	if g.lo.cinta.Duracion < 1200*time.Millisecond || g.lo.r.Duracion() == 0 {
		t.Errorf("quedaron %v", g.lo.cinta.Duracion)
	}
	entera := g.ruta

	// Con menos de un segundo entre los extremos no se deja.
	g.mover(1, 0)
	if g.hasta != time.Second {
		t.Errorf("el final cayó en %v", g.hasta)
	}
	if !strings.Contains(g.extremos[1].texto.Texto, "0:01") {
		t.Errorf("el rótulo dice %q", g.extremos[1].texto.Texto)
	}
	test.Tap(enCapa(t, w, a.v.Traduce("record.use")))
	vaciar("que llegue a Subir", func() bool { return len(a.sub.preparados) == 1 })
	p := a.sub.preparados[0]
	if a.grabadora != nil || w.Canvas().Overlays().Top() != nil || a.Ruta() != RutaSubir || len(a.sub.cola) != s {
		t.Error("tiene que quedarse en «Antes de subir», con el diálogo cerrado")
	}
	if !strings.HasSuffix(p.Nombre, ".webm") || p.Tamano == 0 {
		t.Errorf("preparado %+v", p)
	}
	f, err := a.Grabaciones.abrir(p.Ruta)
	if err != nil {
		t.Fatal(err)
	}
	c, err := video.AbrirCinta(f)
	if err != nil || c.Duracion > time.Second {
		t.Errorf("recortada dura %v (%v)", c.Duracion, err)
	}
	if _, err := a.Grabaciones.abrir(entera); err == nil {
		t.Error("la entera sigue en el disco")
	}
	a.descartarSubida()
	if n := quedan(t, a.Grabaciones); n != 0 {
		t.Errorf("al descartarla quedan %d en el disco", n)
	}
}

// TestLaGrabadoraLoSueltaTodo: al descartar la grabación, al cerrar a media grabación y si
// algo falla no queda nada encendido ni en el disco. Al cerrar la app, nada encendido: lo
// grabado se queda (TestCerrarGrabandoLaGuarda).
func TestLaGrabadoraLoSueltaTodo(t *testing.T) {
	nada := func(d *aparatosFalsos) func() bool { return func() bool { return d.abiertos() == [3]int{} } }
	fuera := func(a *App) func() bool { return func() bool { return quedan(t, a.Grabaciones) == 0 } }

	t.Run("cerrar a media grabación pregunta", func(t *testing.T) {
		a, w, vaciar, d := conAparatos(t)
		g := grabar(t, a, vaciar, d, true)
		g.dlg.Descartar()
		if a.grabadora == nil || d.abiertos() != [3]int{1, 1, 1} {
			t.Fatal("se perdió la grabación sin preguntar")
		}
		test.Tap(enCapa(t, w, a.v.Traduce("upload.prepare.discard")))
		vaciar("que se suelte todo", nada(d))
		vaciar("que se borre", fuera(a))
		if a.grabadora != nil || g.dlg.Abierto() {
			t.Error("el diálogo sigue abierto")
		}
	})
	t.Run("descartar y volver a grabar", func(t *testing.T) {
		a, w, vaciar, d := conAparatos(t)
		g := grabar(t, a, vaciar, d, false)
		g.terminar()
		vaciar("la revisión", func() bool { return g.paso == pasoRevisar })
		g.otraVez()
		test.Tap(enCapa(t, w, a.v.Traduce("upload.prepare.discard")))
		vaciar("que se borre", fuera(a))
		if g.paso != pasoAntesala || d.abiertos() != [3]int{} || a.grabadora != g {
			t.Errorf("paso %d, encendidos %v", g.paso, d.abiertos())
		}
	})
	t.Run("cerrar la app", func(t *testing.T) {
		a, _, vaciar, d := conAparatos(t)
		grabar(t, a, vaciar, d, true)
		a.Cerrar()
		vaciar("que se suelte todo", nada(d))
	})
	t.Run("falla al empezar", func(t *testing.T) {
		a, w, vaciar, d := conAparatos(t)
		a.abrirGrabadora()
		g := a.grabadora
		g.alternar(false)
		g.alternar(true)
		vaciar("las fuentes", func() bool { return g.cam != nil && g.pant != nil })
		g.micro, d.sinMicro = true, true
		g.empezar()
		vaciar("el fallo", func() bool { return g.fallo })
		if d.abiertos() != [3]int{} || g.paso != pasoAntesala {
			t.Errorf("tras fallar quedan encendidos %v", d.abiertos())
		}
		if !hayTexto(w.Canvas().Overlays().Top(), a.v.Traduce("record.error")) {
			t.Error("no se dice que ha fallado")
		}
		vaciar("que se borre lo empezado", fuera(a))
	})
	t.Run("cerrar mientras se abre la cámara", func(t *testing.T) {
		a, _, vaciar, d := conAparatos(t)
		a.abrirGrabadora()
		g := a.grabadora
		g.alternar(false) // la respuesta espera en la cola de la interfaz
		g.alternar(false) // y otra pulsación, impaciente
		if d.abiertos()[0] != 2 {
			t.Fatalf("abiertas %v", d.abiertos())
		}
		g.salir()
		vaciar("que se suelten las dos", nada(d))
	})
	t.Run("pulsar dos veces deja una", func(t *testing.T) {
		a, _, vaciar, d := conAparatos(t)
		a.abrirGrabadora()
		g := a.grabadora
		g.alternar(false)
		g.alternar(false)
		vaciar("una sola cámara", func() bool { return g.cam != nil && d.abiertos()[0] == 1 })
	})
	t.Run("sin permiso de cámara", func(t *testing.T) {
		a, w, vaciar, d := conAparatos(t)
		d.sinCamara = true
		a.abrirGrabadora()
		g := a.grabadora
		g.alternar(false)
		vaciar("el aviso", func() bool { return g.denegado })
		if !hayTexto(w.Canvas().Overlays().Top(), a.v.Traduce("studio.app.denied")) {
			t.Error("no se dice")
		}
	})
}

// TestSinAparatosNoSeOfreceGrabar: en la edición local no hay cámara ni pantalla.
func TestSinAparatosNoSeOfreceGrabar(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	a.Ir(RutaSubir)
	if _, hay := primero(w.Content(), func(b *ui.Boton) bool { return b.Texto == a.v.Traduce("record.title") }); hay {
		t.Error("se ofrece grabar sin tener con qué")
	}
	a.abrirGrabadora()
	if a.grabadora != nil {
		t.Error("se abrió la grabadora sin aparatos")
	}
	d := &aparatosFalsos{}
	a.Camara = d.camara
	a.pintar()
	test.Tap(buscarBoton(t, w, a.v.Traduce("record.title")))
	if a.grabadora == nil {
		t.Error("el botón de Subir no la abre")
	}
}

// TestLoQueSeGrabaSeEncaja: 720p como mucho, par, tumbado o de pie, y sin deformar.
func TestLoQueSeGrabaSeEncaja(t *testing.T) {
	for _, x := range []struct{ w, h, dw, dh int }{
		{1920, 1080, 1280, 720}, {1280, 720, 1280, 720}, {640, 481, 640, 480}, {1080, 1920, 720, 1280}, {3440, 1440, 1280, 534},
	} {
		if p := tamanoGrabado(x.w, x.h); p != image.Pt(x.dw, x.dh) {
			t.Errorf("%d×%d da %v", x.w, x.h, p)
		}
	}
	// La ventana compartida se estrecha a medias: barras negras, no estirada.
	img := camara.I420(90, 90)
	rellenar(img.Y, 200)
	out := componer(image.Pt(320, 180), img, nil)
	if out.Y[90*out.YStride+10] != 16 || out.Y[90*out.YStride+160] != 200 || out.Rect.Dx() != 320 {
		t.Errorf("a los lados %d y en medio %d", out.Y[90*out.YStride+10], out.Y[90*out.YStride+160])
	}
	if s := sitioDeCamara(1280, 720, 1280, 720); s != image.Rect(998, 550, 1254, 694) {
		t.Errorf("la cámara va en %v", s)
	}
}

// TestElNombreDeLaGrabacionValeEnCualquierDisco: sin barras ni dos puntos.
func TestElNombreDeLaGrabacionValeEnCualquierDisco(t *testing.T) {
	a, _, vaciar, d := conAparatos(t)
	a.abrirGrabadora()
	g := a.grabadora
	g.alternar(false)
	vaciar("la cámara", func() bool { return g.cam != nil })
	g.empezar()
	if n := strings.TrimPrefix(g.ruta, rutaDeGrabacion(idDeGrabacion(g.ruta), "")); !strings.HasSuffix(n, ".webm") || strings.ContainsAny(n, `/\:*?"<>|`) {
		t.Errorf("se llama %q", n)
	}
	vaciar("imagen", func() bool { return g.previa.TieneImagen() })
	g.a.Cerrar()
	vaciar("que se suelte", func() bool { return d.abiertos() == [3]int{} })
}

// TestLoQueSeEnchufaSaleEnLaLista: con la antesala abierta, un micrófono recién enchufado
// se puede elegir sin salir y volver; si se quita el elegido, vuelve el del sistema; y al
// irse se deja de mirar.
func TestLoQueSeEnchufaSaleEnLaLista(t *testing.T) {
	a, w, vaciar, _ := conAparatos(t)
	var mu sync.Mutex
	enchufados := []camara.Dispositivo{{ID: "m1", Nombre: "Auriculares"}}
	a.Microfonos = func() []camara.Dispositivo {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(enchufados)
	}
	poner := func(ds ...camara.Dispositivo) { mu.Lock(); enchufados = ds; mu.Unlock() }
	var otraVuelta []func()
	a.tras = func(d time.Duration, f func()) {
		if d == ritmoAparatos {
			otraVuelta = append(otraVuelta, f)
		}
	}
	mirar := func() {
		t.Helper()
		vaciar("que se vaya a mirar otra vez", func() bool { return len(otraVuelta) == 1 })
		f := otraVuelta[0]
		otraVuelta = nil
		f()
	}
	opciones := func() []string {
		s, _ := primero(w.Content(), func(s *ui.Selector) bool { return s.Rotulo == a.v.Traduce("studio.browser.mic") })
		if s == nil {
			return nil
		}
		return s.Opciones
	}
	a.Ir(RutaEmitir)
	vaciar("los aparatos", func() bool { return len(opciones()) == 2 && a.emi.directos != nil })

	poner(camara.Dispositivo{ID: "m1", Nombre: "Auriculares"}, camara.Dispositivo{ID: "m2", Nombre: "Mesa USB"})
	mirar()
	vaciar("el recién enchufado", func() bool { return len(opciones()) == 3 })
	a.aparatosDeEmitir().AlMicro("m2")

	poner(camara.Dispositivo{ID: "m1", Nombre: "Auriculares"})
	mirar()
	vaciar("que se quite de la lista", func() bool { return len(opciones()) == 2 })
	if a.microID != "" {
		t.Errorf("sigue elegido %q, que ya no está", a.microID)
	}

	a.Ir(RutaInicio)
	a.lanzar = func(f func()) { f() } // que lo que se mire esté en la cola antes que `paso`
	mirar()
	pasos := 0
	var paso func()
	paso = func() {
		pasos++
		if pasos < 4 {
			a.enLaInterfaz(paso)
		}
	}
	a.enLaInterfaz(paso)
	vaciar("lo que quedaba", func() bool { return pasos == 4 })
	if len(otraVuelta) != 0 {
		t.Error("se siguen mirando los aparatos fuera de la antesala")
	}
}
