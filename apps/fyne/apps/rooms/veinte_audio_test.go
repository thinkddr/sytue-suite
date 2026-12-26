// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// tarjetaDeSonido es una tarjeta de sonido que la prueba mueve a mano.
type tarjetaDeSonido struct {
	capturado, reproducir func([]int16)
	abiertas, cerradas    int
	err                   error
}

func (d *tarjetaDeSonido) Abrir(capturado, reproducir func([]int16)) (func(), error) {
	if d.err != nil {
		return nil, d.err
	}
	d.abiertas++
	d.capturado, d.reproducir = capturado, reproducir
	return func() { d.cerradas++ }, nil
}

// hablar mete ese tiempo de voz por el micrófono, en tramos como los de verdad.
func (d *tarjetaDeSonido) hablar(t time.Duration) {
	tramo := make([]int16, llamada.Tramo)
	for i := range tramo {
		tramo[i] = 9000
	}
	for range int(t * llamada.Muestreo / time.Second / llamada.Tramo) {
		d.capturado(tramo)
	}
}

func salaConTarjeta(t *testing.T) (*Sala, *servicioFalso, *ficherosFalso, *tarjetaDeSonido, map[time.Duration]func()) {
	t.Helper()
	s := servicioConMio()
	sa, plazos, _ := salaEn(t, s, 1280)
	fs, d := &ficherosFalso{}, &tarjetaDeSonido{}
	sa.Almacen, sa.Ficheros = almacenFalso{}, fs
	sa.AudioDe = func(string, string) llamada.Dispositivo { return d }
	sa.Arrancar(context.Background())
	return sa, s, fs, d, plazos
}

// La voz se graba solo al pulsar el botón, se escucha antes de mandarla y se sube como un
// adjunto WAV normal: nada se manda hasta que la persona manda el mensaje.
//
// VISTO EN ROJO (2026-12-22): sin `g.cerrar()` en `soltar`, el micrófono se queda abierto
// al parar.
func TestGrabarUnMensajeDeVoz(t *testing.T) {
	sa, s, fs, d, plazos := salaConTarjeta(t)
	c := sa.P.Canal.Compositor
	if c.AlVoz == nil || d.abiertas != 0 {
		t.Fatal("no hay botón de grabar, o el micrófono se abre sin pulsarlo")
	}
	c.AlVoz()
	if sa.voz == nil || sa.voz.panel.fase != vozGraba || c.objPanel == nil {
		t.Fatal("pulsar no empieza a grabar a la vista")
	}
	d.hablar(2 * time.Second)
	plazos[cadaVoz]()
	if sa.voz.panel.reloj.Texto != "0:02" || sa.voz.panel.nivel.Fraccion <= 0 {
		t.Errorf("el panel dice %q y nivel %v", sa.voz.panel.reloj.Texto, sa.voz.panel.nivel.Fraccion)
	}

	sa.voz.panel.alParar()
	if d.cerradas != 1 || sa.voz.panel.fase != vozLista {
		t.Fatalf("parar no suelta el micrófono: %d, fase %d", d.cerradas, sa.voz.panel.fase)
	}
	antes := len(sa.voz.pcm)
	d.hablar(time.Second)
	if len(sa.voz.pcm) != antes {
		t.Error("parada, sigue guardando lo que llega")
	}

	sa.voz.panel.alEscuchar()
	if sa.sonando != idPropia || d.capturado != nil {
		t.Fatal("no se escucha, o para escucharla se abre el micrófono")
	}
	sa.voz.panel.alEscuchar()
	if sa.sonando != "" || d.cerradas != 2 {
		t.Error("pulsar otra vez no la para")
	}

	sa.voz.panel.alAnadir()
	if sa.voz != nil || c.objPanel != nil || len(c.Pendientes) != 1 || c.Pendientes[0].Subido == nil {
		t.Fatalf("añadir no la deja de adjunto: %+v", c.Pendientes)
	}
	if n := len(fs.llamadas); n != 1 || !strings.HasPrefix(fs.llamadas[0], "subir c1 audio-") || !strings.Contains(fs.llamadas[0], ".wav audio/wav RIFF") {
		t.Errorf("se sube %q", fs.llamadas)
	}
	if slices.ContainsFunc(s.llamadas, func(l string) bool { return strings.HasPrefix(l, "Post") }) {
		t.Error("grabar manda un mensaje por su cuenta")
	}
}

// Descartarla, cambiar de canal o guardar la app en el teléfono sueltan el micrófono.
func TestLaGrabacionNoSeQuedaAbierta(t *testing.T) {
	sa, _, fs, d, _ := salaConTarjeta(t)
	c := sa.P.Canal.Compositor
	c.AlVoz()
	d.hablar(time.Second)
	sa.voz.panel.alDescartar()
	if d.cerradas != 1 || sa.voz != nil || c.objPanel != nil || len(fs.llamadas) != 0 {
		t.Fatal("descartar no lo suelta y lo tira")
	}

	c.AlVoz()
	sa.Elegir(sa.P.Lateral.Canales[1])
	if d.cerradas != 2 || sa.voz != nil {
		t.Error("cambiar de canal deja el micrófono abierto")
	}

	// Se descarta mientras el sistema aún abre el micrófono: se cierra en cuanto abre.
	var tarde func()
	sa.Lanzar = func(f func()) { tarde = f }
	c.AlVoz()
	sa.descartarVoz()
	tarde()
	if d.abiertas != 3 || d.cerradas != 3 {
		t.Errorf("abierto %d veces y cerrado %d", d.abiertas, d.cerradas)
	}
}

// En el teléfono, guardar la app para la grabación y manda ya lo que se dijo borrado; en el
// escritorio, cambiar de ventana no toca ninguna de las dos cosas.
func TestGuardarLaAppEnElTelefono(t *testing.T) {
	for _, movil := range []bool{false, true} {
		volver := ui.MovilDePrueba(movil)
		sa, s, _, d, plazos := salaConTarjeta(t)
		sa.PedirBorrar(sa.mensajeDePrueba(t, "mio"))
		sa.P.Canal.Compositor.AlVoz()
		d.hablar(time.Second)
		sa.EnSegundoPlano()
		if (d.cerradas == 1) != movil || s.pidio("Delete(mio)") != movil {
			t.Errorf("teléfono=%v: micrófono cerrado %d veces, borrado mandado %v", movil, d.cerradas, s.pidio("Delete(mio)"))
		}
		if movil {
			// Y si se fue mientras el micrófono aún se abría.
			sa.descartarVoz()
			sa.P.Canal.Compositor.AlVoz()
			d.hablar(time.Second)
			plazos[cadaVoz]()
			if d.cerradas != 2 || sa.voz.panel.fase != vozLista {
				t.Error("con la app guardada, sigue grabando")
			}
		}
		volver()
	}
}

func TestLoQueNoSePudoGrabarSeDice(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		poner  func(*Sala, *tarjetaDeSonido)
		fase   faseVoz
	}{
		{"sin permiso", func(sa *Sala, _ *tarjetaDeSonido) { sa.PedirMicro = func() error { return errors.New("no") } }, vozDenegada},
		{"sin tarjeta", func(_ *Sala, d *tarjetaDeSonido) { d.err = errors.New("no") }, vozFallida},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			sa, _, _, d, _ := salaConTarjeta(t)
			caso.poner(sa, d)
			sa.P.Canal.Compositor.AlVoz()
			if sa.voz.panel.fase != caso.fase || d.abiertas != 0 {
				t.Errorf("fase %d", sa.voz.panel.fase)
			}
		})
	}
	// macOS sin permiso no falla: graba silencio.
	sa, _, _, d, _ := salaConTarjeta(t)
	sa.P.Canal.Compositor.AlVoz()
	d.capturado(make([]int16, llamada.Tramo))
	sa.voz.panel.alParar()
	if sa.voz.panel.fase != vozDenegada {
		t.Errorf("todo silencio, y la fase es %d", sa.voz.panel.fase)
	}
}

func TestLaGrabacionTieneTope(t *testing.T) {
	sa, _, _, d, plazos := salaConTarjeta(t)
	sa.P.Canal.Compositor.AlVoz()
	sa.voz.pcm = append(sa.voz.pcm, make([]int16, muestrasDeVoz-1)...)
	d.hablar(time.Second)
	plazos[cadaVoz]()
	if len(sa.voz.pcm) > muestrasDeVoz+llamada.Tramo || sa.voz.panel.fase != vozLista || !sa.voz.panel.tope || d.cerradas != 1 {
		t.Errorf("al llegar al tope: %d muestras, fase %d", len(sa.voz.pcm), sa.voz.panel.fase)
	}
}

// Una llamada necesita la tarjeta: lo que se estuviera grabando se para y se guarda, y
// durante la llamada no hay botón.
func TestLaLlamadaSeLlevaElMicrofono(t *testing.T) {
	sa, _, _, d, _ := salaConTarjeta(t)
	c := sa.P.Canal.Compositor
	c.AlVoz()
	d.hablar(time.Second)
	w := test.NewWindow(widget.NewLabel(""))
	defer w.Close()
	sa.ventanaLlamada = w
	sa.guardarVoz()
	sa.pintarFranjaLlamada()
	if d.cerradas != 1 || sa.voz == nil || sa.voz.panel.fase != vozLista {
		t.Error("la llamada no la para guardándola")
	}
	if c.AlVoz != nil {
		t.Error("en una llamada se ofrece grabar")
	}
	sa.ventanaLlamada = nil
	sa.pintarFranjaLlamada()
	if c.AlVoz == nil {
		t.Error("al colgar no vuelve")
	}
}

// ficheroDe es un ficherosFalso que da esos bytes.
type ficheroDe struct {
	*ficherosFalso

	datos []byte
}

func (f ficheroDe) ChannelContent(ctx context.Context, canal, id string, mini bool) (io.ReadCloser, error) {
	_, err := f.ficherosFalso.ChannelContent(ctx, canal, id, mini)
	return io.NopCloser(bytes.NewReader(f.datos)), err
}

// Una nota recibida se escucha en la app, sin bajarla al disco; el botón vuelve a
// «Reproducir» solo cuando acaba.
func TestEscucharUnaNotaRecibida(t *testing.T) {
	sa, _, fs, d, plazos := salaConTarjeta(t)
	sa.Ficheros = ficheroDe{fs, WAVDe(slices.Repeat([]int16{500}, MuestreoVoz))}
	nota := Adjunto{ID: "n1", Nombre: "audio.wav", Tipo: TipoVoz, Bytes: 32_044}
	if !seEscucha(nota) || seEscucha(Adjunto{Tipo: "audio/ogg"}) || seEscucha(Adjunto{Tipo: TipoVoz, Bytes: maxVoz + 1}) {
		t.Fatal("lo que se escucha no es lo que se sabe tocar")
	}
	b := sa.botonEscuchar("c1", nota).(*ui.BotonIcono)
	b.Tapped(nil)
	if sa.sonando != "n1" || d.reproducir == nil || b.Rotulo != sa.P.T.T("voice.stop", nil) {
		t.Fatalf("no suena: %q", b.Rotulo)
	}
	out := make([]int16, llamada.Muestreo)
	d.reproducir(out)
	if out[100] != 500 {
		t.Errorf("suena %d", out[100])
	}
	d.reproducir(out)
	if out[100] != 0 {
		t.Error("acabada, no da silencio")
	}
	plazos[cadaVoz/2]()
	plazos[cadaVoz]()
	if sa.sonando != "" || d.cerradas != 1 || b.Rotulo != sa.P.T.T("voice.play", nil) {
		t.Errorf("acabada, sigue sonando: %q", b.Rotulo)
	}

	fs.err = errors.New("sin red")
	b.Tapped(nil)
	if sa.sonando != "" || len(sa.P.Avisos.Avisos()) == 0 {
		t.Error("lo que no se puede bajar no se dice")
	}
}

// Guardar en Drive descifra en el dispositivo y lo da ya en claro a quien lo cifra para la
// bóveda; al servicio no se le pide la copia, que no puede hacer. Si el Drive no abre, dice
// por qué.
//
// VISTO EN ROJO (2026-12-22): sin mirar `GuardarEnMiDrive`, se pide la copia al servicio.
func TestGuardarEnDriveCifraAqui(t *testing.T) {
	sa, _, fs, _, _ := salaConTarjeta(t)
	sa.Ficheros = ficheroDe{fs, []byte("en claro")}
	motivo, guardado := "", ""
	sa.GuardarEnMiDrive = func(_ context.Context, nombre, tipo string, datos []byte) (string, error) {
		guardado = nombre + "|" + tipo + "|" + string(datos)
		if motivo != "" {
			return motivo, errors.New("cerrado")
		}
		return "", nil
	}
	a := Adjunto{ID: "f1", Nombre: "acta.txt", Tipo: "text/plain"}
	sa.GuardarEnDrive("c1", a)
	if guardado != "acta.txt|text/plain|en claro" || slices.Contains(fs.llamadas, "guardar c1 f1") {
		t.Fatalf("se guarda %q, y al servicio se le pide %q", guardado, fs.llamadas)
	}
	dice := func(clave string, tono ui.TonoAviso) bool {
		txt := sa.P.T.T(clave, i18n.Vars{"name": a.Nombre})
		return slices.ContainsFunc(sa.P.Avisos.Avisos(), func(x *ui.Aviso) bool { return x.Titulo == txt && x.Tono == tono })
	}
	if !dice("attachment.savedToDrive", ui.AvisoExito) {
		t.Error("no dice que se ha guardado")
	}
	motivo = "drive.vaultPending"
	sa.GuardarEnDrive("c1", a)
	if !dice("drive.vaultPending", ui.AvisoAdvertencia) {
		t.Error("no dice que el Drive no ha pasado a la bóveda")
	}
}

// ---- El visor ----

func TestElVisorAmplia(t *testing.T) {
	m := nuevaImagenAmpliable()
	m.img.Image = image.NewNRGBA(image.Rect(0, 0, 400, 200))
	w := test.NewWindow(m)
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 400))
	if m.img.Size() != fyne.NewSize(400, 200) || m.img.Position() != fyne.NewPos(0, 100) {
		t.Fatalf("entera mide %v en %v", m.img.Size(), m.img.Position())
	}

	m.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if m.img.Position() != fyne.NewPos(0, 100) {
		t.Error("sin ampliar, se arrastra")
	}
	m.DoubleTapped(nil)
	if m.zoom != 2 || m.img.Size() != fyne.NewSize(800, 400) {
		t.Fatalf("dos toques la dejan a %v", m.zoom)
	}
	m.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(5000, 5000)})
	if m.img.Position() != (fyne.Position{}) {
		t.Errorf("arrastrada hasta dejar hueco: %v", m.img.Position())
	}
	m.TypedRune('0')
	if m.zoom != 1 || m.img.Position() != fyne.NewPos(0, 100) {
		t.Errorf("el 0 no la deja entera: %v en %v", m.zoom, m.img.Position())
	}

	m.TypedRune('+')
	a := m.zoom
	m.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)})
	b := m.zoom
	m.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)}) // el mismo gesto
	if a <= 1 || b <= a || m.zoom != b {
		t.Errorf("la rueda: %v → %v → %v", a, b, m.zoom)
	}
	paso := 0
	m.alPasar = func(p int) { paso = p }
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if paso != -1 {
		t.Error("la flecha no pasa de imagen")
	}
}

// Una imagen que no carga lo dice: la rueda se quedaba girando.
func TestElVisorDiceQueNoCargo(t *testing.T) {
	sa, _, fs, _, _ := salaConTarjeta(t)
	fs.err = errors.New("sin red")
	sa.AbrirVisor("c1", []Adjunto{{ID: "i1", Nombre: "foto.png", Tipo: "image/png"}}, 0)
	defer sa.pregunta.Cerrar()
	capa := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto()).Overlays().Top()
	if !hayTexto(capa, sa.P.T.T("error.loadFailed", nil)) {
		t.Error("no lo dice")
	}
}

func hayTexto(o fyne.CanvasObject, s string) bool {
	switch x := o.(type) {
	case *ui.Rotulo:
		return x.Texto == s
	case *fyne.Container:
		return slices.ContainsFunc(x.Objects, func(h fyne.CanvasObject) bool { return hayTexto(h, s) })
	case *container.Scroll:
		return hayTexto(x.Content, s)
	case fyne.Widget:
		return slices.ContainsFunc(test.WidgetRenderer(x).Objects(), func(h fyne.CanvasObject) bool { return hayTexto(h, s) })
	}
	return false
}

// ---- Dentro de la llamada ----

// vistaEnMarcha es la vista en marcha, con su reloj y sus temporizadores.
type vistaEnMarcha struct {
	v      *VistaLlamada
	en     *enCursoFalsa
	sa     *Sala
	c      fyne.Canvas
	ahora  time.Time
	plazos map[time.Duration]func()
}

func vistaDePrueba(t *testing.T) *vistaEnMarcha {
	t.Helper()
	sa, _, _, _, plazos := salaConTarjeta(t)
	en := &enCursoFalsa{ps: []llamada.Participante{{Identidad: "yo", Yo: true}, {Identidad: "ana", Nombre: "Ana"}}}
	v := NuevaVistaLlamada(sa.P.T, "Equipo", en, false)
	v.Lanzar, v.Esperar = sa.Lanzar, sa.Esperar
	v.ConCamara = true
	p := &vistaEnMarcha{v: v, en: en, sa: sa, ahora: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC), plazos: plazos}
	v.Ahora = func() time.Time { return p.ahora }
	sa.prepararBarra(v, api.RoomsCall{Room: api.RoomsMeeting{ID: "r1"}}, "c1", en)
	w := test.NewWindow(v)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 600))
	p.c = w.Canvas()
	v.Empezar(p.c)
	return p
}

func pulsarEn(v *VistaLlamada, c fyne.Canvas, k fyne.KeyName) {
	v.TeclaAbajo(c, &fyne.KeyEvent{Name: k})
}

// M, V y H, y ninguna mientras se escribe en el chat de la llamada ni con un menú encima.
//
// VISTO EN ROJO (2026-12-22): sin mirar `c.Focused()`, la M del chat abre el micrófono.
func TestLasTeclasDeLaLlamada(t *testing.T) {
	p := vistaDePrueba(t)
	v, en, c := p.v, p.en, p.c
	pulsarEn(v, c, fyne.KeyM)
	pulsarEn(v, c, fyne.KeyV)
	pulsarEn(v, c, fyne.KeyH)
	if !slices.Equal(en.micro, []bool{true}) || len(en.senales) != 1 {
		t.Fatalf("micro %v, señales %v", en.micro, en.senales)
	}
	v.AbrirPanel(PanelChat)
	c.Focus(v.entradaChat)
	pulsarEn(v, c, fyne.KeyM)
	pulsarEn(v, c, fyne.KeySpace)
	if len(en.micro) != 1 {
		t.Error("escribiendo en el chat, las teclas mandan en la llamada")
	}
	c.Unfocus()
	c.Overlays().Add(widget.NewLabel("menú"))
	pulsarEn(v, c, fyne.KeyM)
	if len(en.micro) != 1 {
		t.Error("con un menú encima, también")
	}
}

// Espacio abre el micrófono solo con el ajuste puesto y solo mientras se mantiene: soltarla,
// perder el foco o irse a otra cosa lo cierra.
//
// VISTO EN ROJO (2026-12-22): sin el `Callar` de `latir`, enfocar el chat con la tecla
// pulsada lo dejaba abierto.
func TestPulsarParaHablar(t *testing.T) {
	p := vistaDePrueba(t)
	v, en, sa, c, plazos := p.v, p.en, p.sa, p.c, p.plazos
	pulsarEn(v, c, fyne.KeySpace)
	if len(en.micro) != 0 {
		t.Fatal("sin el ajuste, Espacio abre el micrófono")
	}
	v.PulsarHablar = true
	v.AlAjustar()
	otra := false
	sa.leerJSON(ClavePulsarHablar, &otra)
	if !otra {
		t.Error("el ajuste no se guarda")
	}

	pulsarEn(v, c, fyne.KeySpace)
	pulsarEn(v, c, fyne.KeySpace) // la repetición del teclado
	pulsarEn(v, c, fyne.KeyM)
	if !slices.Equal(en.micro, []bool{true}) || v.avisoMudo == nil || v.avisoMudo.Texto != sa.P.T.T("meet.speaking", nil) {
		t.Fatalf("manteniéndola: %v", en.micro)
	}
	v.Callar()
	v.Callar()
	if !slices.Equal(en.micro, []bool{true, false}) {
		t.Fatalf("al soltarla: %v", en.micro)
	}

	pulsarEn(v, c, fyne.KeySpace)
	v.AbrirPanel(PanelChat)
	c.Focus(v.entradaChat)
	plazos[latidoLlamada]()
	if v.micro {
		t.Error("con el foco en el chat, el micrófono sigue abierto")
	}
	c.Unfocus()

	sa.llamada = v
	pulsarEn(v, c, fyne.KeySpace)
	sa.EnSegundoPlano()
	if v.micro {
		t.Error("con la app detrás, el micrófono sigue abierto")
	}

	// Con el micrófono ya abierto a mano, Espacio no lo toca: soltarla lo cerraría.
	v.AlternarMicro()
	n := len(en.micro)
	pulsarEn(v, c, fyne.KeySpace)
	v.Callar()
	if len(en.micro) != n || !v.micro {
		t.Error("Espacio cierra el que se abrió a mano")
	}
}

// El aviso de «estás silenciado» mide solo estando silenciado y con el ajuste puesto, y el
// nivel no llega a ningún sitio más que a la vista.
//
// VISTO EN ROJO (2026-12-22): midiendo siempre, quitar el ajuste sigue leyendo el micrófono.
func TestElAvisoDeSilenciado(t *testing.T) {
	p := vistaDePrueba(t)
	v, sa, plazos := p.v, p.sa, p.plazos
	d := &tarjetaDeSonido{}
	oido := 0
	if _, err := sa.ConMedidor(d).Abrir(func([]int16) { oido++ }, func([]int16) {}); err != nil {
		t.Fatal(err)
	}
	pasar := func(dt time.Duration) {
		for ; dt > 0; dt -= latidoLlamada {
			d.hablar(20 * time.Millisecond)
			p.ahora = p.ahora.Add(latidoLlamada)
			plazos[latidoLlamada]()
		}
	}
	pasar(time.Second)
	if v.avisoMudo == nil || oido == 0 {
		t.Fatal("hablando en silencio, no se avisa (o la llamada deja de oír)")
	}
	test.Tap(v.avisoMudo.Boton)
	pasar(time.Second)
	if !v.micro || v.avisoMudo != nil || sa.medidor.activo.Load() {
		t.Error("el botón no abre el micrófono, o se sigue midiendo con él abierto")
	}
	v.AlternarMicro()
	v.AvisoSilenciado = false
	pasar(time.Minute)
	if v.avisoMudo != nil || sa.medidor.activo.Load() {
		t.Error("apagado, avisa o mide")
	}
	if v.reloj.texto.Text != "1:02" {
		t.Errorf("el reloj dice %q", v.reloj.texto.Text)
	}
	v.Terminar()
	if plazos[latidoLlamada] != nil {
		t.Error("al colgar sigue latiendo")
	}
}

// Los ajustes salen en «…» con lo que hace cada uno; hablar con Espacio, solo con teclado.
func TestLosAjustesDelMicroEnElMenu(t *testing.T) {
	p := vistaDePrueba(t)
	v, sa := p.v, p.sa
	hay := func(clave string) *ui.ElementoMenu {
		for _, o := range v.elementosMas() {
			if e, es := o.(*ui.ElementoMenu); es && e.Texto == sa.P.T.T(clave, nil) {
				return e
			}
		}
		return nil
	}
	if e := hay("meet.mutedNotice"); e == nil || !e.Marcada {
		t.Fatal("el aviso no sale puesto")
	}
	v.conTeclaLarga = false
	if hay("meet.pushToTalk") != nil {
		t.Error("sin saber cuándo se suelta la tecla, se ofrece")
	}
	v.conTeclaLarga = true
	if e := hay("meet.pushToTalk"); e == nil || e.Marcada {
		t.Error("hablar con Espacio falta o sale puesto")
	}
}

// ---- Emojis recientes ----

func TestLosRecientesVanArribaDelSelector(t *testing.T) {
	sa, _, _, _ := salaConMio(t)
	sa.anotarEmoji("🎉")
	elegido := ""
	sa.AbrirEmojis(sa.P.Canal.Compositor, func(e string) { elegido = e })
	s := sa.emojis
	recientes := func() (out []*celdaEmoji) {
		for _, o := range s.columna.Objects {
			if caja, es := o.(*fyne.Container); es {
				for _, h := range caja.Objects {
					if c, es := h.(*celdaEmoji); es && c.i == fueraDeLaRejilla {
						out = append(out, c)
					}
				}
			}
		}
		return out
	}
	if cs := recientes(); len(cs) != 1 || cs[0].AccessibilityLabel() != "🎉" {
		t.Fatalf("recientes: %d", len(cs))
	}
	s.caja.PonerTexto("cora")
	s.Buscar("cora")
	if len(recientes()) != 0 {
		t.Error("buscando, tapan los resultados")
	}
	s.caja.PonerTexto("")
	s.Buscar("")
	recientes()[0].Tapped(nil)
	if elegido != "🎉" {
		t.Errorf("elige %q", elegido)
	}
}
