// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// El diálogo de cuentas externas, como lo usa la persona: por lo que hay a la vista y no por
// los campos de correoExterno (ExternalMail.tsx).

// correoQueFalla responde con error al pedir la lista o al desconectar.
type correoQueFalla struct {
	*correoFalso
	lista, desconectar error
}

func (s *correoQueFalla) MailAccounts(ctx context.Context) (api.ExternalMailAccounts, error) {
	if s.lista != nil {
		return api.ExternalMailAccounts{}, s.lista
	}
	return s.correoFalso.MailAccounts(ctx)
}

func (s *correoQueFalla) MailDisconnect(context.Context, string) error {
	if s.desconectar == nil {
		s.cuentas.Items = s.cuentas.Items[1:]
	}
	return s.desconectar
}

// proveedoresDePrueba son todos, disponibles menos los que se nombren.
func proveedoresDePrueba(menos ...string) (out []api.ExternalMailProvider) {
	for _, p := range []string{"gmail", "microsoft", "yahoo", "imap", "pop3"} {
		out = append(out, api.ExternalMailProvider{Provider: p, Available: !slices.Contains(menos, p)})
	}
	return out
}

func correoConVentana(t *testing.T, s CorreoExterno, ancho float32) (*Buzon, fyne.Window) {
	t.Helper()
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(ancho, 800))
	b.ConCorreoExterno(s, nil)
	return b, w
}

// enCapas son los objetos de un tipo que hay a la vista en los diálogos abiertos.
func enCapas[T fyne.CanvasObject](w fyne.Window) (out []T) {
	for _, capa := range w.Canvas().Overlays().List() {
		for _, o := range recorrido.Buscar(capa, func(o fyne.CanvasObject) bool { _, es := o.(T); return es }) {
			if x, es := o.(T); es {
				out = append(out, x)
			}
		}
	}
	return out
}

func diceEnCapas(w fyne.Window, texto string) bool {
	return slices.ContainsFunc(w.Canvas().Overlays().List(), func(o fyne.CanvasObject) bool {
		return strings.Contains(parrafosDe(o), texto)
	})
}

// elegirTarjeta pulsa el proveedor con ese nombre.
func elegirTarjeta(t *testing.T, w fyne.Window, nombre string) {
	t.Helper()
	for _, x := range enCapas[*ui.TarjetaEleccion](w) {
		if x.Titulo == nombre {
			w.Canvas().Focus(x)
			pulsarIntro(w)
			return
		}
	}
	t.Fatalf("no hay tarjeta de %q", nombre)
}

// La pregunta de desconectar no se cerraba nunca al decir que sí, y su botón seguía vivo:
// cada pulsación pedía desconectar otra vez.
//
// VISTO EN ROJO (2026-12-29): desconectada, la pregunta sigue abierta.
func TestDesconectarEsperaYSeCierra(t *testing.T) {
	s := &correoQueFalla{correoFalso: &correoFalso{cuentas: api.ExternalMailAccounts{
		Items:     []api.ExternalMailAccount{{InstanceID: "una", Provider: "gmail", Name: "Ana", Address: "ana@example.eu", Connected: true, Services: []string{"mail"}}},
		Providers: proveedoresDePrueba(),
	}}, desconectar: errors.New("sin red")}
	b, w := correoConVentana(t, s, 1280)
	tr := b.P.T
	pregunta := func() bool { return diceEnCapas(w, tr.T("externalMail.disconnectBody", nil)) }
	b.abrirCorreoExterno()
	// La fila identifica el buzón en el nombre accesible. La confirmación
	// que se abre después lleva solo el verbo.
	rotulo := tr.T("externalMail.disconnect", nil) + " · ana@example.eu"
	desconectar := ofrece(w, rotulo)
	if desconectar == nil {
		t.Fatalf("no se ofrece %q en la lista de cuentas", rotulo)
	}
	desconectar.Tapped(&fyne.PointEvent{})
	if !pregunta() {
		t.Fatal("al pulsar desconectar no se abre la confirmación")
	}

	contestar := enCola(b)
	confirmar(t, b, "externalMail.disconnect")
	if cancelar := ofrece(w, tr.T("common.cancel", nil)); cancelar == nil || !cancelar.Inerte {
		t.Error("mientras se desconecta, la pregunta se puede cancelar como si no hubiera pasado nada")
	}
	contestar()
	if !pregunta() || !diceEnCapas(w, tr.T("externalMail.error", nil)) {
		t.Fatal("si no se ha podido, la pregunta sigue abierta y el motivo a la vista")
	}

	s.desconectar = nil
	b.Lanzar = func(f func()) { f() }
	confirmar(t, b, "externalMail.disconnect")
	if pregunta() {
		t.Error("desconectada, la pregunta sigue abierta")
	}
	if len(enCapas[*ui.Vacio](w)) != 1 || diceEnCapas(w, "ana@example.eu") {
		t.Error("la cuenta desconectada sigue en la lista")
	}
}

// Mientras se pide la lista solo está la rueda. Decía «No hay cuentas» a quien las tiene.
//
// VISTO EN ROJO (2026-12-29): «cargando, tiene que verse la rueda y no la lista vacía».
func TestLaListaDeCuentasSeEspera(t *testing.T) {
	s := &correoFalso{cuentas: cuentaGmailNueva()}
	b, w := correoConVentana(t, s, 1280)
	vacia := func() bool { return len(enCapas[*ui.Vacio](w)) > 0 }
	contestar := enCola(b)
	b.abrirCorreoExterno()
	if vacia() || len(enCapas[*ui.Rueda](w)) == 0 {
		t.Error("cargando, tiene que verse la rueda y no la lista vacía")
	}
	contestar()
	if vacia() || !diceEnCapas(w, "ana@example.eu") {
		t.Error("con la lista en casa no se ve la cuenta")
	}
}

// Si la lista no llega, el aviso trae con qué volver a pedirla (`common.retry`), y no se
// queda el foco del teclado en un botón que ya no está.
//
// VISTO EN ROJO (2026-12-29): no había «Reintentar»; y sin soltarFoco, el foco se queda en él.
func TestLaListaDeCuentasSeReintenta(t *testing.T) {
	s := &correoQueFalla{correoFalso: &correoFalso{cuentas: cuentaGmailNueva()}, lista: errors.New("sin red")}
	b, w := correoConVentana(t, s, 1280)
	b.abrirCorreoExterno()
	otra := ofrece(w, b.P.T.T("common.retry", nil))
	if otra == nil {
		t.Fatal("no se puede volver a pedir la lista")
	}
	s.lista = nil
	w.Canvas().Focus(otra)
	pulsarIntro(w)
	if !diceEnCapas(w, "ana@example.eu") || diceEnCapas(w, b.P.T.T("externalMail.error", nil)) {
		t.Fatal("al reintentar no sale la lista")
	}
	if w.Canvas().Focused() == fyne.Focusable(otra) {
		t.Error("el foco se queda en «Reintentar», que ya no está: Intro volvería a pedirla")
	}
}

// Una cuenta solo se puede conectar si el servidor ofrece SU proveedor, y la conectada dice
// para qué.
//
// VISTO EN ROJO (2026-12-29): «Conectar» inerte [false false].
func TestLaListaDeCuentasDiceLoQuePuede(t *testing.T) {
	s := &correoFalso{cuentas: api.ExternalMailAccounts{
		Items: []api.ExternalMailAccount{
			{InstanceID: "una", Provider: "yahoo", Name: "Ana", Address: "ana@yahoo.example"},
			{InstanceID: "dos", Provider: "gmail", Name: "Obra", Address: "obra@example.eu", Connected: true, Services: []string{"mail", "calendar"}},
		},
		Providers: proveedoresDePrueba("yahoo"),
	}}
	b, w := correoConVentana(t, s, 1280)
	tr := b.P.T
	b.abrirCorreoExterno()
	var inertes []bool
	for _, x := range enCapas[*ui.Boton](w) {
		if x.Texto == tr.T("externalMail.connect", nil) {
			inertes = append(inertes, x.Inerte)
		}
	}
	if !slices.Equal(inertes, []bool{true, false}) {
		t.Errorf("«Conectar» inerte: %v; quiero solo el de Yahoo, que no se ofrece", inertes)
	}
	servicios := tr.T("linkedServices.connected", nil) + ": " + tr.T("dataflow.item.mail", nil) + " · " + tr.T("dataflow.item.events", nil)
	if !diceEnCapas(w, servicios) {
		t.Errorf("la cuenta conectada no dice %q", servicios)
	}
}

// El alta son los pasos de la web: las tarjetas de los proveedores y, según el elegido, lo
// que se conecta o el formulario con su revisión.
//
// VISTO EN ROJO (2026-12-29): no había tarjetas ni pasos.
func TestElAltaVaPorPasos(t *testing.T) {
	s := &correoFalso{cuentas: api.ExternalMailAccounts{Providers: proveedoresDePrueba()}}
	b, w := correoConVentana(t, s, 1280)
	tr := b.P.T
	b.abrirCorreoExterno()
	w.Canvas().Focus(ofrece(w, tr.T("externalMail.add", nil)))
	pulsarIntro(w)
	pasos := func() []string {
		if xs := enCapas[*ui.Pasos](w); len(xs) == 1 {
			return xs[0].Titulos
		}
		return nil
	}
	proveedor, servicios := tr.T("externalMail.provider", nil), tr.T("linkedServices.services", nil)
	if got := pasos(); !slices.Equal(got, []string{proveedor, servicios}) {
		t.Fatalf("pasos con Gmail: %q", got)
	}
	tarjetas := enCapas[*ui.TarjetaEleccion](w)
	nombres := make([]string, 0, len(tarjetas))
	for _, x := range tarjetas {
		nombres = append(nombres, x.Titulo)
		if x.Elegida != (x.Titulo == "Gmail") {
			t.Errorf("%s elegida: %v", x.Titulo, x.Elegida)
		}
	}
	if _, es := w.Canvas().Focused().(*ui.Boton); es {
		t.Error("el foco se queda en «Añadir», que ya no está")
	}
	if len(nombres) != 6 || !slices.Contains(nombres, "iCloud Mail") {
		t.Fatalf("proveedores: %q", nombres)
	}

	elegirTarjeta(t, w, "IMAP")
	if x, es := w.Canvas().Focused().(*ui.TarjetaEleccion); !es || x.Titulo != "IMAP" || !x.Elegida {
		t.Error("al elegir con el teclado, el foco no sigue en la tarjeta elegida")
	}
	revisar := tr.T("externalMail.review", nil)
	if got := pasos(); !slices.Equal(got, []string{proveedor, tr.T("externalMail.account", nil), revisar}) {
		t.Fatalf("pasos con IMAP: %q", got)
	}
	ofrece(w, tr.T("ui.wizard.next", nil)).AlPulsar()

	// Las opciones avanzadas de cada servidor se abren por su lado.
	avanzadas := func() []*todoPulsable { return enCapas[*todoPulsable](w) }
	hay := func(rotulo string) bool {
		return slices.ContainsFunc(enCapas[*ui.Entrada](w), func(e *ui.Entrada) bool { return e.AccessibilityLabel() == tr.T(rotulo, nil) })
	}
	if len(avanzadas()) != 2 {
		t.Fatalf("%d «Opciones avanzadas»; quiero las de entrada y las de salida", len(avanzadas()))
	}
	// Plegadas dejan 24 px hasta lo siguiente, como el `<details>` cerrado de la web, y no
	// los 12 que separan dos campos.
	rotulo := enCapas[*ui.Rotulo](w)
	siguiente := slices.IndexFunc(rotulo, func(r *ui.Rotulo) bool { return r.Texto == tr.T("externalMail.password", nil) })
	donde := func(o fyne.CanvasObject) float32 { return fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Y }
	if siguiente < 0 {
		t.Fatal("no está el rótulo de la contraseña")
	}
	if hueco := donde(rotulo[siguiente]) - donde(avanzadas()[0]) - avanzadas()[0].Size().Height; hueco != tema.Espacio(6) {
		t.Errorf("bajo «Opciones avanzadas» quedan %v px; quiero %v", hueco, tema.Espacio(6))
	}
	avanzadas()[1].AlPulsar()
	if !hay("externalMail.smtpPassword") || hay("externalMail.username") && len(enCapas[*ui.Selector](w)) != 1 {
		t.Error("al abrir las de salida no salen las suyas")
	}
	enCapas[*ui.Selector](w)[0].AlElegir(1) // STARTTLS
	for rotulo, valor := range map[string]string{"common.address": "ana@example.eu", "externalMail.incomingHost": "imap.example.eu", "externalMail.outgoingHost": "smtp.example.eu", "externalMail.password": "synthetic-password"} {
		campoConRotulo(t, w, tr.T(rotulo, nil)).PonerTexto(valor)
	}
	ofrece(w, revisar).AlPulsar()
	for _, x := range []string{"ana@example.eu", "imap.example.eu:993 · TLS", "smtp.example.eu:587 · STARTTLS"} {
		if !diceEnCapas(w, x) {
			t.Errorf("la revisión no dice %q", x)
		}
	}
	if ofrece(w, tr.T("externalMail.connect", nil)) == nil {
		t.Error("la revisión no deja conectar")
	}
}

// Al revisar se señala el campo que está mal, como hace el navegador; salía un aviso general
// y había que adivinar cuál era. El puerto, además, está plegado.
//
// VISTO EN ROJO (2026-12-29): sin MostrarFoco, el servidor de salida queda señalado bajo el pie.
func TestElAltaSenalaElCampoQueFalta(t *testing.T) {
	s := &correoFalso{cuentas: api.ExternalMailAccounts{Providers: proveedoresDePrueba()}}
	b, w := correoConVentana(t, s, 1280)
	tr := b.P.T
	b.abrirCorreoExterno()
	ofrece(w, tr.T("externalMail.add", nil)).AlPulsar()
	elegirTarjeta(t, w, "IMAP")
	ofrece(w, tr.T("ui.wizard.next", nil)).AlPulsar()
	enfocado := func() string {
		e := ui.CampoDe(w.Canvas().Focused())
		if e == nil || !e.Invalida {
			return "ninguno señalado"
		}
		return e.AccessibilityLabel()
	}
	aviso := tr.T("externalMail.invalidConfiguration", nil)
	for _, x := range []struct{ rotulo, valor string }{
		{"common.address", "ana@example.eu"},
		{"externalMail.incomingHost", "imap.example.eu"},
		{"externalMail.password", "synthetic-password"},
		{"externalMail.outgoingHost", "smtp.example.eu"},
	} {
		ofrece(w, tr.T("externalMail.review", nil)).AlPulsar()
		if got, quiero := enfocado(), tr.T(x.rotulo, nil); got != quiero {
			t.Fatalf("el foco está en %q; falta %q", got, quiero)
		}
		if !diceEnCapas(w, aviso) {
			t.Error("no se dice qué hay que rellenar")
		}
		d := b.correoAbierto.d.Desplazador()
		e, _ := w.Canvas().Focused().(fyne.CanvasObject)
		y := fyne.CurrentApp().Driver().AbsolutePositionForObject(e).Y - fyne.CurrentApp().Driver().AbsolutePositionForObject(d).Y
		if y < 0 || y+e.Size().Height > d.Size().Height {
			t.Errorf("%s: señalado en %v, fuera de lo que se ve (%v)", x.rotulo, y, d.Size().Height)
		}
		campo := campoConRotulo(t, w, tr.T(x.rotulo, nil))
		campo.PonerTexto(x.valor)
		if campo.Invalida || diceEnCapas(w, aviso) {
			t.Errorf("%s: al escribir sigue marcado", x.rotulo)
		}
	}
	enCapas[*todoPulsable](w)[0].AlPulsar()
	campoConRotulo(t, w, tr.T("externalMail.port", nil)).PonerTexto("99999")
	enCapas[*todoPulsable](w)[0].AlPulsar() // plegadas, con el puerto mal dentro
	// Intro en un campo es «Revisar», como en un formulario.
	w.Canvas().Focus(campoConRotulo(t, w, tr.T("common.address", nil)))
	pulsarIntro(w)
	if got, quiero := enfocado(), tr.T("externalMail.port", nil); got != quiero {
		t.Fatalf("el foco está en %q; el puerto no vale y tenía que verse", got)
	}
	campoConRotulo(t, w, tr.T("externalMail.port", nil)).PonerTexto("993")
	pulsarIntro(w)
	if !diceEnCapas(w, "imap.example.eu:993 · TLS") {
		t.Error("con todo bien, Intro no pasa a la revisión")
	}
}

// El nombre lleva el tope de la web, 200 letras.
//
// VISTO EN ROJO (2026-12-29): admite 300 letras.
func TestElNombreDeLaCuentaTieneTope(t *testing.T) {
	c := correoDePrueba(t, &correoFalso{})
	c.asistente, c.paso = true, 1
	c.pintar()
	c.campos["name"].PonerTexto(strings.Repeat("a", 300))
	if n := len(c.campos["name"].Texto()); n != 200 {
		t.Errorf("el nombre admite %d letras", n)
	}
}

// Cambiar de cuenta con la lista en camino se lleva la respuesta: al volver se pide otra vez,
// en vez de esperar para siempre con la rueda.
//
// VISTO EN ROJO (2026-12-29): sin reanudar, su lista no llega nunca.
func TestVolverALaCuentaPideOtraVezLaLista(t *testing.T) {
	b, w := correoConVentana(t, &correoFalso{cuentas: cuentaGmailNueva()}, 1280)
	b.CambiarSesion(context.Background(), "emisor-a\x00persona\x00org-a")
	contestar := enCola(b)
	b.abrirCorreoExterno()
	b.CambiarSesion(context.Background(), "emisor-a\x00persona\x00org-b")
	contestar()
	b.Lanzar = func(f func()) { f() }
	b.CambiarSesion(context.Background(), "emisor-a\x00persona\x00org-a")
	if !diceEnCapas(w, "ana@example.eu") {
		t.Error("al volver a la cuenta, su lista no llega nunca")
	}
}
