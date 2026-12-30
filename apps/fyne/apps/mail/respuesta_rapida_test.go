// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// hiloConRapida abre la primera conversación y devuelve su respuesta rápida.
func hiloConRapida(t *testing.T, s Servicio, tam fyne.Size) (*Buzon, *respuestaRapida, fyne.Canvas) {
	t.Helper()
	b, w, _ := buzonConVentana(t, s, tam)
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	r := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
	if n := len(r.pila.Objects); n == 0 || r.pila.Objects[n-1] != fyne.CanvasObject(r.rapida) {
		t.Fatal("la respuesta rápida no es lo último del hilo")
	}
	return b, r.rapida, w.Canvas()
}

// escribirRapida la despliega y teclea en ella lo que haga falta, con el foco donde queda.
func escribirRapida(t *testing.T, x *respuestaRapida, c fyne.Canvas, texto string) {
	t.Helper()
	test.Tap(x.abrir)
	if !x.est.abierta || c.Focused() == nil || !x.enfocada {
		t.Fatalf("pulsarla no la despliega con el foco puesto: abierta %v, enfocada %v", x.est.abierta, x.enfocada)
	}
	for _, r := range texto {
		c.Focused().TypedRune(r)
	}
	if x.est.texto != texto {
		t.Fatalf("escrito %q, quiero %q", x.est.texto, texto)
	}
}

// TestLaRespuestaRapidaSaleSinRedactor: Ctrl+Intro la manda desde la propia conversación, con
// la firma antes de la cita, y «Deshacer» la devuelve al redactor.
func TestLaRespuestaRapidaSaleSinRedactor(t *testing.T) {
	s := servicioConTodas()
	s.firma = "Ada"
	b, x, c := hiloConRapida(t, s, fyne.NewSize(1280, 744))
	if x.est.abierta || x.enviar.Visible() {
		t.Fatal("empieza desplegada")
	}
	escribirRapida(t, x, c, "Allí estaré.")
	hilos := s.pidio("Thread")
	c.Focused().(fyne.Shortcutable).TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierShortcutDefault})
	if !slices.Contains(s.llamadas, "Send(ada@example.org,10,m1@example.org)") {
		t.Fatalf("envío: %v", s.llamadas)
	}
	if b.redaccion != nil {
		t.Error("ha abierto el redactor")
	}
	yo, firma, cita := strings.Index(s.enviado, "estar=C3=A9."), strings.Index(s.enviado, "--=20\r\nAda"), strings.Index(s.enviado, "> Hola:")
	if yo < 0 || firma < yo || cita < firma || !strings.Contains(s.enviado, "Subject: Re: Calendario") || !strings.Contains(s.enviado, "text/html") {
		t.Errorf("escrito en %d, firma en %d, cita en %d:\n%s", yo, firma, cita, s.enviado)
	}
	if x.est.abierta || x.est.texto != "" || x.area.Texto() != "" {
		t.Errorf("enviada, la caja no se vacía: %+v", *x.est)
	}
	if s.pidio("Thread") != hilos+1 {
		t.Error("no se ha vuelto a leer la conversación: la respuesta no sale debajo")
	}
	av := b.P.Avisos.Avisos()
	if len(av) != 1 || av[0].AlPulsarAccion == nil {
		t.Fatalf("no ofrece deshacer: %+v", av)
	}
	av[0].AlPulsarAccion()
	if b.redaccion == nil || !strings.HasPrefix(b.redaccion.r.B.Cuerpo, "Allí estaré.") {
		t.Error("deshacer no devuelve lo escrito al redactor")
	}
}

// TestLaRespuestaRapidaNoSePierdeSiNoSale: con el servicio caído lo escrito sigue en su caja,
// se puede volver a intentar y no queda además una copia que saldría en «Redactar».
func TestLaRespuestaRapidaNoSePierdeSiNoSale(t *testing.T) {
	for _, fallo := range []error{&api.Error{Status: http.StatusInternalServerError}, errSinRed} {
		s := servicioConTodas()
		s.errEnvio = fallo
		b, x, c := hiloConRapida(t, s, fyne.NewSize(1280, 744))
		// Con sesión, que es de quien serían las copias.
		st := almacenDePrueba(t)
		b.Almacen, b.identidad = st, "emisor\x00ada\x00acme"
		escribirRapida(t, x, c, "Voy")
		test.Tap(x.enviar)
		if s.pidio("Send") != 1 || !x.est.abierta || x.area.Texto() != "Voy" || x.enviar.Cargando || x.enviar.Inerte {
			t.Errorf("%v: envíos %d, caja %+v, cargando %v", fallo, s.pidio("Send"), *x.est, x.enviar.Cargando)
		}
		if n := len(b.P.Avisos.Avisos()); n != 1 {
			t.Errorf("%v: %d avisos", fallo, n)
		}
		if n := len(copiasDe(st)); n != 0 {
			t.Errorf("%v: han quedado %d copias aparte", fallo, n)
		}
		s.errEnvio = nil
		test.Tap(x.enviar)
		if s.pidio("Send") != 2 || x.est.texto != "" {
			t.Errorf("%v: el segundo intento no sale: %v", fallo, s.llamadas)
		}
	}
}

// TestLoEscritoEnLaRespuestaRapidaEsDeSuHilo: cambiar de conversación no lo mezcla ni lo
// pierde, y un mensaje que llega mientras se escribe no toca nada.
func TestLoEscritoEnLaRespuestaRapidaEsDeSuHilo(t *testing.T) {
	b, x, c := hiloConRapida(t, servicioConTodas(), fyne.NewSize(1280, 744))
	uno, otro := b.P.Bandeja.Conversaciones[0], b.P.Bandeja.Conversaciones[1]
	escribirRapida(t, x, c, "A medias")
	b.Abrir(otro)
	if x.est.abierta || x.area.Texto() != "" || !strings.Contains(x.invita.Texto, "Persona m2") {
		t.Fatalf("en el otro hilo: %+v, %q", *x.est, x.invita.Texto)
	}
	b.Abrir(uno)
	if !x.est.abierta || x.area.Texto() != "A medias" {
		t.Fatalf("al volver: %+v, campo %q", *x.est, x.area.Texto())
	}
	l := b.P.Lector
	l.Conversacion.Mensajes = append([]Mensaje{MensajeDe(sobre("m9", "h1", "in", "Calendario", true, 0))}, l.Conversacion.Mensajes...)
	l.Refresh()
	if x.m.ID != "m9" || x.area.Texto() != "A medias" || !x.est.abierta {
		t.Errorf("ha llegado otro mensaje: contesta a %s con %q", x.m.ID, x.area.Texto())
	}
}

// TestDescartarLaRespuestaRapidaSeDeshace: y sin nada escrito, se pliega sin decir nada.
func TestDescartarLaRespuestaRapidaSeDeshace(t *testing.T) {
	b, x, c := hiloConRapida(t, servicioConTodas(), fyne.NewSize(1280, 744))
	test.Tap(x.abrir)
	test.Tap(x.descartar)
	if x.est.abierta || len(b.P.Avisos.Avisos()) != 0 {
		t.Fatalf("vacía: abierta %v, %d avisos", x.est.abierta, len(b.P.Avisos.Avisos()))
	}
	escribirRapida(t, x, c, "Un párrafo")
	test.Tap(x.descartar)
	av := b.P.Avisos.Avisos()
	if x.est.abierta || x.area.Texto() != "" || len(av) != 1 || av[0].Titulo != traductor(t).T("reader.replyDiscarded", nil) {
		t.Fatalf("descartada: %+v, avisos %+v", *x.est, av)
	}
	// Con otra conversación delante, vuelve a la suya.
	uno, otro := b.P.Bandeja.Conversaciones[0], b.P.Bandeja.Conversaciones[1]
	b.Abrir(otro)
	av[0].AlPulsarAccion()
	if x.area.Texto() != "" {
		t.Fatalf("deshacer escribe en la conversación de otro: %q", x.area.Texto())
	}
	b.Abrir(uno)
	if !x.est.abierta || x.area.Texto() != "Un párrafo" {
		t.Errorf("deshacer no la devuelve: %+v", *x.est)
	}
}

// TestLaRespuestaRapidaPasaAlRedactor: «Abrir redactor completo» lleva lo escrito delante de la
// cita y lo quita de aquí, o quedaría dos veces.
func TestLaRespuestaRapidaPasaAlRedactor(t *testing.T) {
	b, x, c := hiloConRapida(t, servicioConTodas(), fyne.NewSize(1280, 744))
	escribirRapida(t, x, c, "Lo sigo allí")
	test.Tap(x.ampliarConTexto)
	if b.redaccion == nil || !strings.HasPrefix(b.redaccion.r.B.Cuerpo, "Lo sigo allí\n\n") || !strings.Contains(b.redaccion.r.B.Cuerpo, "> Hola:") {
		t.Fatal("el redactor no abre con lo escrito y la cita")
	}
	if x.est.abierta || x.est.texto != "" {
		t.Errorf("sigue también en la caja: %+v", *x.est)
	}
}

// TestLaRespuestaRapidaATodos: solo se ofrece si hay alguien más, dice a quién va —sin uno
// mismo— y los pone en copia.
func TestLaRespuestaRapidaATodos(t *testing.T) {
	s := servicioConTodas()
	b, x, c := hiloConRapida(t, s, fyne.NewSize(1280, 744))
	test.Tap(x.abrir)
	if x.modos.Visible() {
		t.Fatal("con una persona sola se ofrece contestar a todos")
	}
	l := b.P.Lector
	l.Conversacion.Mensajes[0].CC = []Direccion{{Correo: "grace@example.org"}}
	l.Refresh()
	if !x.modos.Visible() {
		t.Fatal("con otra persona en copia no se ofrece contestar a todos")
	}
	x.modos.AlElegir(1)
	if !strings.Contains(x.para.Texto, "Persona m1, grace@example.org") || strings.Contains(x.para.Texto, "ada@") {
		t.Errorf("va a %q", x.para.Texto)
	}
	c.Focus(x.area)
	c.Focused().TypedRune('V')
	test.Tap(x.enviar)
	if !slices.Contains(s.llamadas, "Send(ada@example.org,10,m1@example.org,grace@example.org)") {
		t.Errorf("envío: %v", s.llamadas)
	}
}

// TestLaRespuestaRapidaPreguntaPorLosDeFuera: la misma pregunta que el redactor; cancelar no
// envía ni pierde nada, y seguir lo manda.
func TestLaRespuestaRapidaPreguntaPorLosDeFuera(t *testing.T) {
	s := servicioConTodas()
	b, x, c := hiloConRapida(t, s, fyne.NewSize(1280, 744))
	b.P.Lector.Conversacion.Mensajes[0].De = []Direccion{{Correo: "ana@fuera.eu"}}
	b.P.Lector.Refresh()
	escribirRapida(t, x, c, "Voy")
	test.Tap(x.enviar)
	d := dialogoAbierto(t, c)
	if s.pidio("Send") != 0 || d.Titulo != traductor(t).T("compose.externalTitle", nil) {
		t.Fatalf("no pregunta: %q, %v", d.Titulo, s.llamadas)
	}
	d.Cerrar()
	if x.est.enviando || x.area.Texto() != "Voy" {
		t.Fatalf("al cancelar: %+v", *x.est)
	}
	b.recordarDominios([]string{"fuera.eu"})
	t.Cleanup(func() { b.guardarAqui(ClaveDominios, []string{}) })
	test.Tap(x.enviar)
	if s.pidio("Send") != 1 {
		t.Errorf("con el dominio conocido: %v", s.llamadas)
	}
}

// TestLaRespuestaRapidaSaleConLaBoveda: se pide el permiso y sale sin redactor, como en la web,
// con «Deshacer».
//
// VISTO EN ROJO: abría el redactor.
func TestLaRespuestaRapidaSaleConLaBoveda(t *testing.T) {
	probe := &outgoingUIProbe{queued: true}
	b, x, c := hiloConRapida(t, conBoveda(probe), fyne.NewSize(1280, 744))
	escribirRapida(t, x, c, "En privado")
	test.Tap(x.enviar)
	if len(probe.inputs) != 0 {
		t.Fatal("sale sin pedir el permiso")
	}
	pulsarEnDialogo(t, b, c, "common.cancel")
	if x.est.texto != "En privado" || b.redaccion != nil || len(probe.inputs) != 0 {
		t.Fatalf("cancelar el permiso: caja %+v, enviados %d", *x.est, len(probe.inputs))
	}
	test.Tap(x.enviar)
	pulsarEnDialogo(t, b, c, "privateMail.smtpConsentConfirm")
	if len(probe.commits) != 1 || b.redaccion != nil || x.est.texto != "" || !strings.Contains(string(probe.inputs[0].MIME), "En privado") {
		t.Fatalf("confirmados %d, redactor %v, caja %+v", len(probe.commits), b.redaccion != nil, *x.est)
	}
	if !probe.inputs[0].ReleaseAt.After(time.Now()) {
		t.Error("sale sin la ventana de deshacer")
	}
}

// TestLaRespuestaRapidaAMediasPasaAlRedactor: sin saber si salió, otra pulsación en la caja
// sería otro envío. El redactor la reintenta con la misma operación.
func TestLaRespuestaRapidaAMediasPasaAlRedactor(t *testing.T) {
	probe := &outgoingUIProbe{loseACK: true}
	b, x, c := hiloConRapida(t, conBoveda(probe), fyne.NewSize(1280, 744))
	escribirRapida(t, x, c, "En privado")
	test.Tap(x.enviar)
	pulsarEnDialogo(t, b, c, "privateMail.smtpConsentConfirm")
	rd := b.redaccion
	if rd == nil || !rd.estaSinConfirmar() || rd.enviar.Texto != b.P.T.T("common.retry", nil) || !strings.HasPrefix(rd.r.B.Cuerpo, "En privado") || x.est.texto != "" {
		t.Fatalf("redactor %v, caja %+v", rd != nil, *x.est)
	}
	b.enviar(rd, avisosVistos{})
	if len(probe.inputs) != 1 || len(probe.commits) != 2 || probe.commits[0] != probe.commits[1] || b.redaccion != nil {
		t.Errorf("preparados %d, confirmados %v", len(probe.inputs), probe.commits)
	}
}

// TestLaRespuestaRapidaRechazadaSigueEnSuCaja: no salió, así que lo escrito no se mueve y lo que
// el núcleo devolvió a Borradores se quita.
func TestLaRespuestaRapidaRechazadaSigueEnSuCaja(t *testing.T) {
	probe := &outgoingUIProbe{rechazo: &api.Error{Status: 422}}
	s := conBoveda(probe)
	b, x, c := hiloConRapida(t, s, fyne.NewSize(1280, 744))
	escribirRapida(t, x, c, "En privado")
	test.Tap(x.enviar)
	pulsarEnDialogo(t, b, c, "privateMail.smtpConsentConfirm")
	if b.redaccion != nil || x.est.texto != "En privado" || x.est.enviando || len(probe.cancels) != 1 || s.pidio("Delete") != 1 {
		t.Errorf("redactor %v, caja %+v, cancelados %d, borrados %d", b.redaccion != nil, *x.est, len(probe.cancels), s.pidio("Delete"))
	}
}

func conBoveda(probe *outgoingUIProbe) *privateOutgoingUIService {
	return &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: servicioConTodas(), port: &draftRevisionUIProbe{}}, outbox: probe}
}

// TestEscapeEnLaRespuestaRapida: vacía, la pliega; con algo escrito, ni se pierde ni se cierra
// la conversación.
func TestEscapeEnLaRespuestaRapida(t *testing.T) {
	_, x, c := hiloConRapida(t, servicioConTodas(), fyne.NewSize(1280, 744))
	// Lo que llega a la ventana es lo que cierra la conversación (atajos.go).
	subidas := 0
	c.SetOnTypedKey(func(*fyne.KeyEvent) { subidas++ })
	escribirRapida(t, x, c, "a")
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if !x.est.abierta || x.est.texto != "a" || subidas != 0 {
		t.Fatalf("con texto: %+v, a la ventana han llegado %d", *x.est, subidas)
	}
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if x.est.abierta || subidas != 0 {
		t.Errorf("vacía: abierta %v, a la ventana han llegado %d", x.est.abierta, subidas)
	}
}

// TestElMuelleDelTelefonoAbreLaRespuestaRapida: queda a la vista, con el foco, y nada de la
// caja se sale ni se pisa. En una conversación de solo lectura no hay caja.
func TestElMuelleDelTelefonoAbreLaRespuestaRapida(t *testing.T) {
	for _, ancho := range []float32{320, 390, 700, 1280} {
		b, x, c := hiloConRapida(t, servicioConTodas(), fyne.NewSize(ancho, 640))
		l := b.P.Lector
		l.Conversacion.Mensajes[0].CC = []Direccion{{Nombre: "Grace Hopper, del consorcio", Correo: "grace@example.org"}}
		l.Refresh()
		if r := l.r; r.dock != nil && r.dock.Visible() {
			test.Tap(r.dock.Objects[len(r.dock.Objects)-1].(*ui.Boton))
		} else {
			test.Tap(x.abrir)
		}
		if !x.est.abierta || !x.enfocada {
			t.Fatalf("a %v no la abre", ancho)
		}
		c.Capture()
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(x)
		tope := fyne.CurrentApp().Driver().AbsolutePositionForObject(l.r.desplaza).Y + l.r.desplaza.Size().Height
		if pos.X < 0 || pos.X+x.Size().Width > ancho || pos.Y+x.Size().Height > tope {
			t.Errorf("a %v, la caja va de %v a %v y se ve hasta %v", ancho, pos, pos.Add(x.Size()), tope)
		}
		var vistos []fyne.CanvasObject
		for _, o := range []fyne.CanvasObject{x.modos, x.para, x.ampliar, x.ampliarConTexto, x.area, x.tecla, x.pista, x.descartar, x.enviar} {
			if !o.Visible() || o.Size().Width == 0 {
				continue
			}
			p, s := o.Position(), o.Size()
			if p.X < 0 || p.Y < 0 || p.X+s.Width > x.Size().Width+0.5 || p.Y+s.Height > x.Size().Height+0.5 {
				t.Errorf("a %v, %T se sale: %v %v en %v", ancho, o, p, s, x.Size())
			}
			for _, otro := range vistos {
				q, z := otro.Position(), otro.Size()
				if p.X < q.X+z.Width-0.5 && q.X < p.X+s.Width-0.5 && p.Y < q.Y+z.Height-0.5 && q.Y < p.Y+s.Height-0.5 {
					t.Errorf("a %v, %T pisa a %T: %v %v y %v %v", ancho, o, otro, p, s, q, z)
				}
			}
			vistos = append(vistos, o)
		}
		if dir := os.Getenv("SYTUE_CAPTURAS"); dir != "" {
			guardar(t, filepath.Join(dir, fmt.Sprintf("rapida-%v.png", ancho)), c.Capture())
			x.plegar()
			guardar(t, filepath.Join(dir, fmt.Sprintf("rapida-plegada-%v.png", ancho)), c.Capture())
		}
		l.SoloLectura = true
		l.r.hiloID = ""
		l.Refresh()
		if slices.Contains(l.r.pila.Objects, fyne.CanvasObject(x)) {
			t.Errorf("a %v, de solo lectura se puede contestar", ancho)
		}
	}
}
