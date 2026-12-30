// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// Lo que el redactor web hace y a este le faltaba. Cada prueba se vio en rojo sin su arreglo.

// borradorWeb es un .eml como los que deja la web en Borradores, con ese HTML.
func borradorWeb(html string) string {
	return "From: Ada <ada@example.org>\r\nTo: Ana <ana@example.org>\r\nSubject: Obra\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=x\r\n\r\n" +
		"--x\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nMira esto\r\n" +
		"--x\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" + html + "\r\n--x--\r\n"
}

// abrirBorradorWeb abre ese borrador, que en el servidor es «m2».
func abrirBorradorWeb(t *testing.T, html string) (*Buzon, *servicioFalso, *redaccion) {
	t.Helper()
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	s.crudo["m2"] = borradorWeb(html)
	b.abrirBorrador(MensajeDe(sobre("m2", "h2", "dr", "Obra", true, 0)))
	if b.redaccion == nil {
		t.Fatal("el borrador no se abre")
	}
	return b, s, b.redaccion
}

// ---- El borrador de la web (1) ----

// La web pone `rel` a sus enlaces sin `target`: por eso solo, su borrador se abría en texto
// plano y el primer autoguardado le quitaba todo el formato.
func TestElBorradorWebConEnlaceVuelveConSuFormato(t *testing.T) {
	b, s, rd := abrirBorradorWeb(t, `<div>Mira <b>esto</b>: <a href="https://sytue.eu/a?b=1&amp;c=2" rel="noopener noreferrer">la obra</a></div>`)
	if h := rd.r.rico.HTML(); !strings.Contains(h, "<b>esto</b>") || !strings.Contains(h, `href="https://sytue.eu/a?b=1&amp;c=2"`) {
		t.Fatalf("se abre sin su formato: %q", h)
	}
	escribir(rd.r, "Hola. ")
	b.guardarBorrador(rd, true, false)
	if !strings.Contains(s.guardado, "<b>esto</b>") || !slices.Contains(s.llamadas, "SaveDraft(m2)") {
		t.Errorf("guardar no conserva el formato o no sustituye el borrador: %v\n%s", s.llamadas, s.guardado)
	}
}

// Lo que el editor no sabe reescribir se abre por su texto: se dice, y en cuanto se toca el
// cuerpo se guarda en un borrador aparte. El original no se sustituye ni se borra al enviar.
func TestElBorradorQueNoEsFielNoSePisa(t *testing.T) {
	const raro = `<div class="cartel"><b>Mira</b> esto</div>`
	b, s, rd := abrirBorradorWeb(t, raro)
	avisoDe(t, b, b.P.T.T("reader.plainTextOnly", nil))

	// Sin tocar el cuerpo no se pierde nada: sigue siendo el mismo borrador, con su HTML.
	rd.r.B.Asunto = "Obra nueva"
	b.guardarBorrador(rd, true, false)
	if !slices.Contains(s.llamadas, "SaveDraft(m2)") || !strings.Contains(s.guardado, `class=3D"cartel"`) {
		t.Fatalf("cambiar el asunto ya pierde el formato: %v\n%s", s.llamadas, s.guardado)
	}

	escribir(rd.r, "Hola. ")
	b.guardarBorrador(rd, true, false)
	if !slices.Contains(s.llamadas, "SaveDraft()") || slices.Contains(s.llamadas, "SaveDraft(d1)") {
		t.Fatalf("el autoguardado pisa el borrador con formato: %v", s.llamadas)
	}
	b.enviar(rd, avisosVistos{asunto: true, adjunto: true, muchas: true})
	if s.pidio("Send") != 1 || slices.Contains(s.llamadas, "Delete(d1)") || !slices.Contains(s.llamadas, "Delete(d2)") {
		t.Errorf("enviar borra el original: %v", s.llamadas)
	}
}

// ---- De, Para y sus nombres (2, 3, 5) ----

func enviado(t *testing.T, br Borrador) *servicioFalso {
	t.Helper()
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	br.Asunto, br.Cuerpo = "Obra", "Hola"
	b.abrirRedactor(br)
	b.enviar(b.redaccion, avisosVistos{asunto: true, adjunto: true, muchas: true})
	return s
}

// «De» lleva el nombre de quien ha entrado, solo con su dirección: con un alias sería el de
// quien escribe y no el del buzón. Es el mismo .eml que se sella para la bóveda.
func TestElRemitenteLlevaSuNombre(t *testing.T) {
	s := servicioConTodas()
	s.alias = []string{"obras@example.org"}
	b, _, _ := ventanaConTodas(t, s)
	b.Nombre = func(context.Context) (string, error) { return "Ada Núñez, arq.", nil }
	b.cargarIdentidad()
	for de, nombre := range map[string]string{"": "Ada Núñez, arq.", "ADA@example.org": "Ada Núñez, arq.", "obras@example.org": ""} {
		_, _, crudo, err := b.componer(Borrador{De: de, Para: "luz@example.org"}, false)
		if m := leerEml(t, string(crudo)); err != nil || m.DeNombre != nombre {
			t.Errorf("De %q lleva el nombre %q; quiero %q (%v)", de, m.DeNombre, nombre, err)
		}
	}
	b.olvidarBuzon()
	if b.nombre != "" {
		t.Error("el nombre pasa a la siguiente persona")
	}
}

// Los nombres con lo que RFC 5322 reserva —una coma, unos corchetes, dos puntos, una arroba—
// se envían y llegan con su nombre, como en la web; antes, «revisa las direcciones».
func TestLosNombresConSignosSeEnvian(t *testing.T) {
	para := strings.Join([]string{
		direccionDeCampo(Direccion{Nombre: "Pérez, Ana", Correo: "ana@example.org"}),
		Sugerencia{Nombre: "Obras; Sur", Correo: "obras@example.org"}.Ficha(),
		"GitLab [Equipo] <git@example.org>", "luz@example.org <luz@example.org>", "Turno: noche <noche@example.org>",
	}, ", ")
	s := enviado(t, Borrador{Para: para})
	if s.pidio("Send") != 1 {
		t.Fatalf("no sale: %v", s.llamadas)
	}
	if !slices.ContainsFunc(s.llamadas, func(l string) bool {
		return strings.HasPrefix(l, "Send(") &&
			strings.HasSuffix(l, ",ana@example.org,obras@example.org,git@example.org,luz@example.org,noche@example.org)")
	}) {
		t.Errorf("el sobre no lleva solo las direcciones: %v", s.llamadas)
	}
	br := borradorDe(leerEml(t, s.enviado))
	want := `"Pérez, Ana" <ana@example.org>, "Obras; Sur" <obras@example.org>, GitLab [Equipo] <git@example.org>, luz@example.org <luz@example.org>, Turno: noche <noche@example.org>`
	if br.Para != want {
		t.Errorf("Para\n%s\nquiero\n%s", br.Para, want)
	}
}

// Una dirección que no lo es sigue sin enviarse, y un nombre no puede colar otra cabecera.
func TestUnaDireccionMalaNoSaleYUnNombreNoEsUnaCabecera(t *testing.T) {
	for _, mala := range []string{"Ana ana@example.org", "Ana <>", "ana@", "ana"} {
		if s := enviado(t, Borrador{Para: "luz@example.org, " + mala}); s.pidio("Send") != 0 {
			t.Errorf("%q sale: %v", mala, s.llamadas)
		}
	}
	s := enviado(t, Borrador{Para: "Ana\r\nBcc: otro@example.org <ana@example.org>"})
	if s.pidio("Send") != 1 || strings.Contains(s.enviado, "\nBcc:") {
		t.Errorf("el nombre cuela una cabecera: %v\n%s", s.llamadas, s.enviado)
	}
}

// El borrador guarda los nombres de Para, CC y CCO, y reabierto los tiene.
func TestElBorradorGuardaLosNombres(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.abrirRedactor(Borrador{Para: "Ana Ruiz <ana@example.org>", Cc: `"Núñez, Luz" <luz@example.org>`, Cco: "Eva <eva@example.org>, a medias", Asunto: "Obra"})
	b.guardarBorrador(b.redaccion, true, false)
	br := borradorDe(leerEml(t, s.guardado))
	if br.Para != "Ana Ruiz <ana@example.org>" || br.Cc != `"Núñez, Luz" <luz@example.org>` || !strings.HasPrefix(br.Cco, "Eva <eva@example.org>") {
		t.Errorf("Para %q, CC %q, CCO %q", br.Para, br.Cc, br.Cco)
	}
}

// ---- El cuerpo, como el de la web (4, 10, 12, 17) ----

// En un correo, «- uno» y «/h» son lo que se ha escrito: ni se convierten ni abren un menú que
// no se ve y al que Intro obedecía borrándolo.
func TestElCuerpoNoConvierteLoQueSeTeclea(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{})
	r := b.redaccion.r
	for _, l := range []string{"- leche", "1. pan", "# nota", "---", "/h", ":son"} {
		escribir(r, l)
		r.rico.Zona().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	}
	if r.B.Cuerpo != "- leche\n1. pan\n# nota\n---\n/h\n:son\n" {
		t.Errorf("el cuerpo queda %q\n%s", r.B.Cuerpo, r.B.HTML)
	}
}

// «Quitar formato» quita también el enlace, como el `unlink` de la web.
func TestQuitarFormatoQuitaElEnlace(t *testing.T) {
	r := NuevoRedactor(traductor(t), "es", Borrador{HTML: `<div>ver <b><a href="https://sytue.eu">la obra</a></b></div>`}, nil, 600)
	if z, ok := r.rico.Zona().(fyne.Shortcutable); ok {
		z.TypedShortcut(&fyne.ShortcutSelectAll{})
	}
	r.barra.aplicar("limpiar", "")
	if h := r.rico.HTML(); strings.Contains(h, "<a") || strings.Contains(h, "<b>") {
		t.Errorf("queda %q", h)
	}
}

// El cuerpo es un lienzo y no un campo: con el foco se ve el cursor, sin aro alrededor.
func TestElCuerpoNoLlevaAro(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Cuerpo: "Hola"})
	r := b.redaccion.r
	w.Canvas().Focus(r.rico.Zona())
	zona, ok := r.rico.Zona().(fyne.Widget)
	if !ok {
		t.Fatal("la zona no es un widget")
	}
	for _, o := range test.WidgetRenderer(zona).Objects() {
		if _, es := o.(*canvas.Raster); es { // las franjas del aro abierto (ui/foco.go)
			t.Fatal("el cuerpo lleva su aro")
		}
	}
}

// ---- Cerrar y escribir durante el envío (6, 7) y guardar a mano (8) ----

// caminosDeEnvio abre un redactor por cada camino que tiene un correo de salir y lo deja a
// medio enviar: `acabar` contesta con `falla` o sin fallo.
func caminosDeEnvio(t *testing.T, prueba func(t *testing.T, b *Buzon, rd *redaccion, acabar func(falla error))) {
	t.Helper()
	br := Borrador{Para: "grace@example.org", Asunto: "Obra", Cuerpo: "Lo escrito"}
	servidor := func(enviar func(b *Buzon, rd *redaccion), fallo func(s *servicioFalso, err error)) func(t *testing.T) {
		return func(t *testing.T) {
			s := servicioConTodas()
			b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
			b.abrirRedactor(br)
			rd, lanzar := b.redaccion, b.Lanzar
			siguiente := aPasos(b)
			enviar(b, rd)
			prueba(t, b, rd, func(falla error) { fallo(s, falla); b.Lanzar = lanzar; siguiente() })
		}
	}
	t.Run("servidor", servidor(func(b *Buzon, rd *redaccion) { b.enviar(rd, avisosVistos{}) },
		func(s *servicioFalso, err error) { s.errEnvio = err }))
	t.Run("programado", servidor(func(b *Buzon, rd *redaccion) {
		rd.r.AlternarProgramar()
		b.programar(rd, time.Now().Add(time.Hour), true)
	},
		func(s *servicioFalso, err error) { s.errEnvio = err }))
	t.Run("cuenta externa", func(t *testing.T) {
		externo := &correoFalso{}
		b, rd := redactorDeCuenta(t, externo)
		rd.r.B.Para, rd.r.B.Asunto, rd.r.B.Cuerpo = br.Para, br.Asunto, br.Cuerpo
		lanzar := b.Lanzar
		siguiente := aPasos(b)
		b.enviar(rd, avisosVistos{})
		prueba(t, b, rd, func(falla error) { externo.sendErr = falla; b.Lanzar = lanzar; siguiente() })
	})
	t.Run("bóveda", func(t *testing.T) {
		probe := &outboxD6Falso{}
		b, w, _ := abrirPrivadoD6(t, probe, nil, br)
		rd, lanzar := b.redaccion, b.Lanzar
		b.enviar(rd, avisosVistos{})
		siguiente := aPasos(b)
		tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
		prueba(t, b, rd, func(falla error) {
			probe.prepareErr = func(int, api.MailOutgoing) error { return falla }
			b.Lanzar = lanzar
			siguiente()
		})
	})
}

// En pleno envío ni Escape ni el aspa cierran, y lo escrito no se puede tocar: si no sale,
// sigue delante y se puede corregir. Cerraba sin guardar, y un fallo después lo perdía; y lo
// que se escribía entretanto no iba en el correo.
func TestEnPlenoEnvioNiSeCierraNiSeEscribe(t *testing.T) {
	caminosDeEnvio(t, func(t *testing.T, b *Buzon, rd *redaccion, acabar func(error)) {
		if !rd.enviando {
			t.Fatal("no se está enviando")
		}
		if !rd.r.Bloqueado {
			t.Error("se puede seguir escribiendo en lo que ya sale")
		}
		rd.d.AlCerrar()
		rd.d.AlPulsarAspa()
		if b.redaccion != rd || b.P.Lienzo().Overlays().Top() == nil {
			t.Fatal("se cierra en pleno envío")
		}
		acabar(errors.New("sin respuesta"))
		if b.redaccion != rd || rd.r.B.Cuerpo != "Lo escrito" || rd.r.Bloqueado || rd.enviando {
			t.Errorf("tras el fallo: abierto %v, cuerpo %q, bloqueado %v, enviando %v", b.redaccion == rd, rd.r.B.Cuerpo, rd.r.Bloqueado, rd.enviando)
		}
	})
}

// Mientras sale, las herramientas del pie tampoco se pueden usar; si no sale, vuelven.
func TestElPieNoSeUsaDuranteElEnvio(t *testing.T) {
	caminosDeEnvio(t, func(t *testing.T, _ *Buzon, rd *redaccion, acabar func(error)) {
		inertes := func() map[string]bool {
			return map[string]bool{
				"formato": rd.formato.Inerte, "programar": rd.reloj.Inerte, "descartar": rd.descartar.Inerte,
				"adjuntar": rd.adjuntar.Inerte, "guardar": rd.guardar.Inerte, "minimizar": rd.minimizar.Inerte,
			}
		}
		for que, inerte := range inertes() {
			if !inerte {
				t.Errorf("«%s» se puede pulsar durante el envío", que)
			}
		}
		acabar(errors.New("sin respuesta"))
		for que, inerte := range inertes() {
			// En la bóveda, lo dudoso no se minimiza hasta resolverlo (sePuedeMinimizar).
			if inerte && (que != "minimizar" || rd.privado == nil) {
				t.Errorf("«%s» sigue apagado tras el fallo", que)
			}
		}
	})
}

// La papelera se apaga con su botón, y no solo deja de responder.
func TestLaPapeleraDelPieSeApaga(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Asunto: "Obra"})
	rd := b.redaccion
	pintada := func() image.Image {
		w := test.NewWindow(container.NewCenter(rd.descartar))
		defer w.Close()
		w.Resize(fyne.NewSize(60, 60))
		return w.Canvas().Capture()
	}
	viva := pintada()
	b.fijarEnviando(rd, true)
	if reflect.DeepEqual(viva, pintada()) {
		t.Error("durante el envío se pinta igual que cuando se puede pulsar")
	}
}

// «Aa» no se rellena con la barra a la vista: en la web solo lleva `aria-pressed`. El reloj sí.
func TestElBotonDeFormatoNoSeRellena(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{})
	rd := b.redaccion
	if !rd.formato.Pulsado || rd.formato.FondoPulsado != "" {
		t.Errorf("pulsado %v, relleno %q", rd.formato.Pulsado, rd.formato.FondoPulsado)
	}
	test.Tap(rd.reloj)
	if !rd.reloj.Pulsado || rd.reloj.FondoPulsado != "selected" {
		t.Errorf("el reloj, pulsado %v, relleno %q", rd.reloj.Pulsado, rd.reloj.FondoPulsado)
	}
}

// Otro correo (un `mailto:`, unos ficheros con «Enviar con Sytue Mail») espera a que acabe el
// envío: cerraba el que estaba saliendo. Vale el último que se pide.
func TestOtroRedactorEsperaAlEnvio(t *testing.T) {
	caminosDeEnvio(t, func(t *testing.T, b *Buzon, rd *redaccion, acabar func(error)) {
		b.abrirRedactor(Borrador{Asunto: "Primero"})
		b.abrirRedactor(Borrador{Asunto: "Segundo"})
		if b.redaccion != rd {
			t.Fatal("quita de delante el que se está enviando")
		}
		acabar(nil)
		if b.redaccion == nil || b.redaccion == rd || b.redaccion.r.B.Asunto != "Segundo" {
			t.Fatalf("tras enviar no se abre el que esperaba: %v", b.redaccion)
		}
		b.cerrar(b.redaccion)
		if b.redaccion != nil {
			t.Error("se abre dos veces")
		}
	})
}

// Sin almacén en el equipo, cerrar espera a que el borrador llegue: si no llega, el redactor
// se queda abierto y se dice, en vez de perder lo escrito.
func TestCerrarSinDondeGuardarEsperaAlServicio(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Asunto: "Obra", Cuerpo: "Lo escrito"})
	rd := b.redaccion
	s.errGuardar = &api.Error{Status: 500}
	rd.d.AlCerrar()
	if b.redaccion != rd {
		t.Fatal("cierra sin que lo escrito esté en ningún sitio")
	}
	avisoDe(t, b, b.P.T.T("compose.draftFailed", nil))
	// Con un autoguardado en marcha, detrás de él y con lo último escrito.
	s.errGuardar = nil
	siguiente := aPasos(b)
	b.guardarBorrador(rd, true, false)
	escribir(rd.r, "Y más. ")
	rd.d.AlCerrar()
	if b.redaccion != rd {
		t.Fatal("cierra con lo último sin guardar")
	}
	for range 6 {
		siguiente()
	}
	if b.redaccion != nil || !strings.Contains(s.guardado, "Y m=C3=A1s.") && !strings.Contains(s.guardado, "Y más.") {
		t.Errorf("no guarda lo último y cierra: %v\n%s", s.llamadas, s.guardado)
	}
}

// «Guardar borrador» con el autoguardado en marcha se quedaba girando por él y no hacía nada
// al pulsarlo: ahora no gira, y pulsado guarda detrás y cierra.
func TestGuardarEsperaAlAutoguardado(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.abrirRedactor(Borrador{Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	siguiente := aPasos(b)
	b.guardarBorrador(rd, true, false)
	if rd.guardar.Cargando || rd.guardar.Inerte {
		t.Error("el autoguardado se queda con el botón de guardar")
	}
	test.Tap(rd.guardar)
	if !rd.guardar.Cargando || rd.enviar.Cargando {
		t.Errorf("pulsado: guardar gira %v, enviar gira %v", rd.guardar.Cargando, rd.enviar.Cargando)
	}
	for range 6 {
		siguiente()
	}
	if b.redaccion != nil || s.pidio("SaveDraft") != 2 {
		t.Errorf("no guarda detrás y cierra: %v", s.llamadas)
	}
	avisoDe(t, b, b.P.T.T("compose.draftSaved", nil))
}

// Descartar con el guardado en marcha espera a que acabe y borra el borrador que deja; antes
// cerraba sin preguntar y lo dejaba en Borradores.
func TestDescartarConElGuardadoEnMarcha(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Asunto: "Obra", Cuerpo: "Hola"})
	rd, lanzar := b.redaccion, b.Lanzar
	siguiente := aPasos(b)
	test.Tap(rd.guardar)
	rd.d.AlPulsarAspa()
	confirmar(t, b, "compose.discardConfirm")
	b.Lanzar = lanzar
	siguiente()
	if b.redaccion != nil || s.pidio("SaveDraft") != 1 || s.pidio("Delete") != 1 {
		t.Errorf("abierto %v, llamadas %v", b.redaccion != nil, s.llamadas)
	}
}

// ---- Las listas no vuelven arriba (9) ----

// Marcar a alguien de la libreta deja la lista donde estaba, con el foco en su fila: con
// ochenta contactos, cada marca la devolvía al principio.
func TestLaLibretaNoVuelveArribaAlMarcar(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	l := &libretaFalsa{}
	for i := range 80 {
		l.cs = append(l.cs, api.Contact{FormattedName: fmt.Sprintf("Persona %02d", i), Emails: []api.ContactEmail{{Email: fmt.Sprintf("p%02d@example.org", i)}}})
	}
	b.ConLibreta(l, "")
	b.Redactar()
	g := b.verLibreta(b.redaccion, b.redaccion.r.para)
	lista := unDesplazador(t, g.caja)
	lista.ScrollToOffset(fyne.NewPos(0, 600))
	var fila *filaLibreta
	for _, o := range recorrido.Buscar(lista, func(o fyne.CanvasObject) bool { f, es := o.(*filaLibreta); return es && f.s.Nombre == "Persona 20" }) {
		fila, _ = o.(*filaLibreta)
	}
	if fila == nil {
		t.Fatal("no está la fila")
	}
	w.Canvas().Focus(fila)
	test.Tap(fila)
	despues := unDesplazador(t, g.caja)
	if despues.Offset.Y != 600 || w.Canvas().Focused() != fyne.Focusable(fila) || !fila.casilla.Marcada || g.anadir.Inerte {
		t.Errorf("al marcar: en %v, foco en %T, marcada %v, añadir inerte %v", despues.Offset, w.Canvas().Focused(), fila.casilla.Marcada, g.anadir.Inerte)
	}
	test.Tap(fila)
	if fila.casilla.Marcada || !g.anadir.Inerte {
		t.Error("desmarcar no la quita")
	}
	// Filtrar sí empieza por arriba.
	for _, x := range "persona" {
		g.buscar.TypedRune(x)
	}
	if y := unDesplazador(t, g.caja).Offset.Y; y != 0 {
		t.Errorf("al filtrar se queda en %v", y)
	}
}

// driveLargo es una carpeta de dos páginas que no caben a la vista.
type driveLargo struct{ driveNavegable }

func (*driveLargo) Children(_ context.Context, _, cursor string) (api.Children, error) {
	var h api.Children
	for i := range 40 {
		h.Files = append(h.Files, api.File{ID: cursor + strconv.Itoa(i), Name: "Fichero " + cursor + strconv.Itoa(i)})
	}
	if cursor == "" {
		h.NextCursor = "c2"
	}
	return h, nil
}

// «Cargar más» del selector de Drive añade detrás sin mover la lista; otra carpeta empieza
// por arriba.
func TestElSelectorDeDriveNoVuelveArribaAlCargarMas(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.ConDrive(&driveLargo{})
	b.Redactar()
	g := b.elegirDeDrive(b.redaccion)
	lista := unDesplazador(t, g.caja)
	lista.ScrollToBottom()
	antes := lista.Offset.Y
	if antes == 0 {
		t.Fatal("el fixture cabe entero")
	}
	g.masFicheros()
	if y := unDesplazador(t, g.caja).Offset.Y; len(g.ficheros) != 80 || y != antes {
		t.Errorf("tras cargar más, %d ficheros y la lista en %v; estaba en %v", len(g.ficheros), y, antes)
	}
	g.abrir(g.ruta)
	if y := unDesplazador(t, g.caja).Offset.Y; y != 0 {
		t.Errorf("al abrir una carpeta se queda en %v", y)
	}
}

// unDesplazador es la lista de ese diálogo: el último, que el del buscador va antes.
func unDesplazador(t *testing.T, o fyne.CanvasObject) (lista *container.Scroll) {
	t.Helper()
	for _, x := range recorrido.Buscar(o, func(o fyne.CanvasObject) bool { _, es := o.(*container.Scroll); return es }) {
		lista, _ = x.(*container.Scroll)
	}
	if lista == nil {
		t.Fatal("no hay lista que se desplace")
	}
	return lista
}

// ---- Los campos (11, 15, 16, 18, 19) ----

// redactorConDe abre una respuesta con dos direcciones que elegir: la de Sytue y la de la
// cuenta de prueba, que es la elegida.
func redactorConDe(t *testing.T, responde string) (*Buzon, *redaccion) {
	t.Helper()
	b, rd := redactorDeCuenta(t, &correoFalso{})
	b.cerrar(rd)
	b.principal = "ada@example.org"
	b.abrirRedactor(Borrador{De: cuentaFixture.Address, Cuenta: cuentaFixture.InstanceID, Responde: responde, Para: "bea@example.eu, "})
	return b, b.redaccion
}

// «Enviar y archivar» es de Sytue: sale o se va según el «De» de ahora, no el de al abrir.
func TestEnviarYArchivarSigueAlDe(t *testing.T) {
	b, rd := redactorConDe(t, "m1")
	b.cerrar(rd)
	b.P.Acciones.Archivar = func(Conversacion) {}
	b.abrirRedactor(rd.r.B)
	rd = b.redaccion
	if rd.enviarArchivar == nil || rd.enviarArchivar.Visible() {
		t.Fatal("con una cuenta externa se ofrece archivar, o no se ofrecerá nunca")
	}
	elegir := func(direccion string) {
		i := slices.IndexFunc(rd.r.Remitentes, func(x OpcionDe) bool { return x.Direccion == direccion })
		rd.r.selectorDe.AlElegir(i)
	}
	elegir("ada@example.org")
	if !rd.enviarArchivar.Visible() {
		t.Error("al pasar a la dirección de Sytue no aparece")
	}
	elegir(cuentaFixture.Address)
	if rd.enviarArchivar.Visible() {
		t.Error("al volver a la cuenta externa sigue")
	}
}

// Una sugerencia que ya está en el campo no entra otra vez, y se dice.
func TestUnaSugerenciaRepetidaNoEntraDosVeces(t *testing.T) {
	c := NuevoCampoDirecciones("Para")
	repetidas := 0
	c.AlRepetida = func() { repetidas++ }
	c.Poner("ana@example.org, an")
	c.elegir(Sugerencia{Nombre: "Ana", Correo: "ANA@example.org"})
	if c.Valor != "ana@example.org, " || repetidas != 1 {
		t.Errorf("queda %q y se dice %d veces", c.Valor, repetidas)
	}
	c.elegir(Sugerencia{Nombre: "Pérez, Luis", Correo: "luis@example.org"})
	if c.Valor != `ana@example.org, "Pérez, Luis" <luis@example.org>, ` {
		t.Errorf("la que no estaba queda %q", c.Valor)
	}
}

// Al pasar por encima, una ficha dice su dirección —o qué le pasa— y un adjunto, su nombre
// entero: el `title` de la web.
func TestLasFichasDicenLoQueSon(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{
		Para: "Ana <ana@example.org>, luis@example.org, eva, ", Cc: "Luis <luis@example.org>, ", Asunto: "Obra",
		Adjuntos: []eml.Adjunto{{Nombre: "Acta de la junta de vecinos.pdf", Tipo: "application/pdf", Datos: []byte("x")}},
	})
	r := b.redaccion.r
	tr := b.P.T
	for i, quiero := range []string{
		"ana@example.org",
		"luis@example.org. " + tr.T("compose.duplicateAddress", nil),
		tr.T("compose.invalidAddress", nil),
	} {
		p := r.para.fichas[i].pista
		if len(r.pistas.Objects) != 0 {
			t.Fatal("ya hay un letrero")
		}
		p.Abrir()
		if p.Rotulo != quiero || len(r.pistas.Objects) == 0 {
			t.Errorf("la ficha %d dice %q; quería %q, a la vista", i, p.Rotulo, quiero)
		}
		p.Cerrar()
	}
	p := r.fichas[0].pista
	p.Abrir()
	if p.Rotulo != "Acta de la junta de vecinos.pdf" || len(r.pistas.Objects) == 0 {
		t.Errorf("el adjunto dice %q", p.Rotulo)
	}
	// Quitarla con su letrero abierto no lo deja colgado.
	r.quitarAdjunto(0)
	if len(r.pistas.Objects) != 0 {
		t.Error("el letrero de lo quitado se queda en pantalla")
	}
}

// El pelo de «Asunto» y el de «De» se oscurecen con el foco, como los de las direcciones.
func TestElPeloDeAsuntoYDeSigueAlFoco(t *testing.T) {
	_, rd := redactorConDe(t, "")
	r := rd.r
	if r.selectorDe == nil {
		t.Fatal("el fixture no tiene «De»")
	}
	for _, x := range []struct {
		que  string
		foco fyne.Focusable
		fila *filaCabecera
	}{{"Asunto", r.asunto, r.filaAsunto}, {"De", r.selectorDe, r.filaDe}} {
		x.foco.FocusGained()
		if !x.fila.Enfocada {
			t.Errorf("con el foco en «%s», su pelo no cambia", x.que)
		}
		x.foco.FocusLost()
		if x.fila.Enfocada {
			t.Errorf("sin el foco, «%s» sigue marcado", x.que)
		}
	}
}

// ⌘/Ctrl+Intro envía desde cualquier campo del redactor (la web lo oye en el documento).
func TestCtrlIntroEnviaDesdeLosPaneles(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Cuerpo: "Hola"})
	r := b.redaccion.r
	envios := 0
	r.AlEnviar = func() { envios++ }
	campos := map[string]*ui.Entrada{}
	r.abrirEnlace()
	campos["texto del enlace"], campos["dirección del enlace"] = r.panel.texto, r.panel.url
	r.abrirImagen()
	for _, o := range recorrido.Buscar(r.panel.caja, func(o fyne.CanvasObject) bool {
		x, es := o.(*ui.Boton)
		return es && x.AccessibilityLabel() == b.P.T.T("editor.imageByUrl", nil)
	}) {
		if x, es := o.(*ui.Boton); es {
			test.Tap(x)
		}
	}
	campos["dirección de la imagen"] = r.panel.url
	r.AlternarProgramar()
	campos["fecha"], campos["hora"] = r.cuando.fecha, r.cuando.hora
	for que, e := range campos {
		antes := envios
		e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl})
		if envios != antes+1 {
			t.Errorf("desde «%s» envía %d veces", que, envios-antes)
		}
	}
}

// ---- Programar (13, 14) ----

// El panel de «Programar» sale al final del redactor: se trae a la vista, con el foco en la
// fecha, y las fechas fijas son las de ahora aunque el redactor lleve abierto desde ayer.
func TestProgramarSeVeYEstaAlDia(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 620))
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Asunto: "Obra", Cuerpo: strings.Repeat("renglón\n", 40)})
	rd := b.redaccion
	r := rd.r
	test.Tap(rd.reloj)
	if w.Canvas().Focused() != fyne.Focusable(r.cuando.fecha) {
		t.Errorf("el foco se queda en %T", w.Canvas().Focused())
	}
	d, driver := rd.d.Desplazador(), fyne.CurrentApp().Driver()
	fin := driver.AbsolutePositionForObject(r.BotonProgramar).Y + r.BotonProgramar.Size().Height
	if visto := driver.AbsolutePositionForObject(d).Y + d.Size().Height; d.Content.Size().Height <= d.Size().Height || fin > visto {
		t.Errorf("«Programar» acaba en %v y se ve hasta %v (el redactor mide %v en %v)", fin, visto, d.Content.Size().Height, d.Size().Height)
	}

	rotulos := func() (out []string) {
		for _, o := range r.atajosProgramar.Objects {
			if x, es := o.(*ui.Boton); es {
				out = append(out, x.Texto)
			}
		}
		return out
	}
	deHoy := rotulos()
	r.montarProgramar(time.Now().AddDate(0, 0, -9))
	if slices.Equal(deHoy, rotulos()) {
		t.Fatal("el fixture no las cambia")
	}
	r.cuando.hora.PonerTexto("23:45")
	test.Tap(rd.reloj) // lo pliega
	test.Tap(rd.reloj)
	if !slices.Equal(deHoy, rotulos()) || r.cuando.hora.Texto() != "23:45" {
		t.Errorf("al reabrir ofrece %q, y la hora es %q; quería %q y la que se había puesto", rotulos(), r.cuando.hora.Texto(), deHoy)
	}
}

// ---- La copia en el equipo (20) ----

// La copia del equipo va a medio segundo de dejar de escribir, sin esperar a los dos del
// borrador: es lo único que queda tras un cierre forzado. Al vaciarlo, se quita.
func TestLaCopiaDelEquipoNoEsperaAlBorrador(t *testing.T) {
	s, st := servicioConTodas(), almacenDePrueba(t)
	b, _ := buzonConCopia(t, s, st)
	var esperas []time.Duration
	var hechas []func()
	b.Esperar = func(d time.Duration, f func()) func() {
		esperas, hechas = append(esperas, d), append(hechas, f)
		return func() {}
	}
	b.abrirRedactor(Borrador{Asunto: "Obra"})
	esperas, hechas = nil, nil
	escribir(b.redaccion.r, "x")
	if !slices.Equal(esperas, []time.Duration{EsperaCopia, EsperaAutoguardado}) || EsperaCopia != 500*time.Millisecond {
		t.Fatalf("esperas %v", esperas)
	}
	hechas[0]()
	if len(copiasDe(st)) != 1 || s.pidio("SaveDraft") != 0 {
		t.Fatalf("a medio segundo hay %d copias y %d guardados", len(copiasDe(st)), s.pidio("SaveDraft"))
	}
	esperas, hechas = nil, nil
	b.redaccion.r.asunto.PonerTexto("")
	b.redaccion.r.rico.Zona().TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if b.redaccion.r.B.ConContenido() || len(hechas) == 0 {
		t.Fatalf("el fixture no lo vacía: %+v", b.redaccion.r.B)
	}
	hechas[len(hechas)-1]()
	if len(copiasDe(st)) != 0 {
		t.Error("vaciado, la copia de lo borrado sigue en el equipo")
	}
}

func leerEml(t *testing.T, crudo string) eml.Mensaje {
	t.Helper()
	m, err := eml.Leer(strings.NewReader(crudo))
	if err != nil {
		t.Fatal(err)
	}
	return m
}
