// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// La PRUEBA DE CABLEADO del buzón privado en la app de verdad. Las del paquete
// `apps/mail` montan el buzón con enchufes de mentira (`ConCorreoExterno`, `ConHub`,
// `ConContactos` a mano) y por eso estuvieron en verde con la app sin cuentas
// externas, sin «Crear evento» y sin Contactos: quien no los enchufaba era este
// `main`. Aquí el buzón sale de `nuevoBuzon`, lo mismo que monta `mount`, con la
// sesión de la suite, los clientes y la vuelta del proveedor de verdad; de mentira
// solo son la red y la cuenta privada (bóveda o Matrix), que aquí no hace falta.
//
// Hay una prueba por enchufe que vuelve con el correo privado, y una más que vigila
// que no vuelvan los que `nuevoBuzon` deja fuera a propósito.

const (
	// apexDePrueba no es el de producción: si un enlace o un cliente se compusiera con
	// el apex por defecto en vez del de la suite, se vería aquí.
	apexDePrueba = "staging.sytue.eu"
	// orgDeAda es la organización de la cuenta privada. La suite de la prueba no tiene
	// sesión (su organización es ""), así que un enlace con `acme` solo puede salir de
	// la cuenta.
	orgDeAda     = "acme"
	tokenDeAda   = "token-de-ada"
	cuentaGmail  = "11111111-1111-4111-8111-111111111111"
	borradorAlta = "22222222-2222-4222-8222-222222222222"
	libretaDeAda = "libreta-de-ada"
	fichaNueva   = "ficha-de-grace"
	// enlaceCalendar es el que compone el Hub para «Crear evento» (services/hub/internal/intents).
	enlaceCalendar = "https://calendar.staging.sytue.eu/calendar/events/new?action=create&title=Revisi%C3%B3n"
)

// servicio es el host de un servicio de la suite en el apex de la prueba.
func servicio(clave string) string {
	return strings.TrimPrefix(api.ServiceURL(apexDePrueba, clave), "https://")
}

// peticion es una petición que salió de la app.
type peticion struct {
	metodo, host, ruta, token, cuerpo string
}

// redDeMentira contesta por la pasarela de integraciones, el Hub, Contacts y el
// servicio de Mail, y apunta lo que se les pide. Va en `api.Transporte`: los clientes
// se crean con la dirección del apex de la suite, que es parte de lo que se comprueba.
type redDeMentira struct {
	mu      sync.Mutex
	pedidas []peticion
}

func (r *redDeMentira) RoundTrip(req *http.Request) (*http.Response, error) {
	cuerpo := ""
	if req.Body != nil {
		datos, _ := io.ReadAll(req.Body)
		_ = req.Body.Close()
		cuerpo = string(datos)
	}
	r.mu.Lock()
	r.pedidas = append(r.pedidas, peticion{
		metodo: req.Method, host: req.URL.Host, ruta: req.URL.Path,
		token: strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer "), cuerpo: cuerpo,
	})
	r.mu.Unlock()
	respuesta := "{}" // el servicio de Mail: un buzón vacío
	switch pedido := req.Method + " " + req.URL.Path; req.URL.Host {
	case servicio("integrations"):
		respuesta = respuestaDeLaPasarela(pedido)
	case servicio("hub"):
		respuesta = respuestaDelHub(pedido)
	case servicio("contacts"):
		respuesta = respuestaDeContacts(pedido)
	}
	return &http.Response{
		StatusCode: http.StatusOK, Request: req,
		Header: http.Header{"Content-Type": []string{"application/json"}},
		Body:   io.NopCloser(strings.NewReader(respuesta)),
	}, nil
}

// respuestaDeLaPasarela son las respuestas del gateway con la forma que les da
// `services/integrations` (handlers_external_mail.go).
func respuestaDeLaPasarela(peticion string) string {
	cuenta := `"instance_id":"` + cuentaGmail + `","provider":"gmail","name":"Ada","address":"ada@example.com","connected":true,` +
		`"configuration":{"address":"ada@example.com","incoming":{"host":"","port":0,"username":"","security":""},"outgoing":{"host":"","port":0,"username":"","security":""}},` +
		`"capabilities":{"read":true,"send":true,"actions":true,"attachments":true,"continuous_sync":false},"services":["mail"]`
	switch peticion {
	case "GET /api/v1/external-mail/summary":
		return `{"items":[{` + cuenta + `,"state":"ok","folders":[{"id":"INBOX","name":"INBOX","role":"inbox","total":3,"unread":2}]}]}`
	case "GET /api/v1/external-mail/accounts":
		return `{"items":[{` + cuenta + `}],"providers":[{"provider":"gmail","available":true,"authorization":"oauth2","services":[{"service":"mail","available":true}]}]}`
	case "POST /api/v1/external-mail/connect":
		return `{"instance_id":"` + borradorAlta + `","authorize_url":"https://accounts.google.com/o/oauth2/v2/auth?state=unico","scopes":[]}`
	case "POST /api/v1/oauth/finish":
		return `{"section":"native-mail","instance":"` + borradorAlta + `"}`
	}
	return "{}"
}

// respuestaDelHub es el intent resuelto con la forma de `services/hub` (POST /intents):
// el Hub solo compone el enlace a Calendar.
func respuestaDelHub(peticion string) string {
	if peticion == "POST /api/v1/intents" {
		return `{"type":"create-event-from-mail","target":"calendar","label":"Crear evento","url":"` + enlaceCalendar + `"}`
	}
	return "{}"
}

// respuestaDeContacts es la libreta de Ada con la forma de `services/contacts`: sin
// fichas, con su libreta por defecto, y el alta que devuelve la ficha creada.
func respuestaDeContacts(peticion string) string {
	switch peticion {
	case "GET /api/v1/contacts":
		return `{"contacts":[]}`
	case "GET /api/v1/contacts/all":
		return `{"contacts":[],"next_offset":0}`
	case "GET /api/v1/address-books":
		return `{"address_books":[{"id":"` + libretaDeAda + `","name":"Contactos","is_default":true}]}`
	case "POST /api/v1/address-books/" + libretaDeAda + "/contacts":
		return `{"id":"` + fichaNueva + `"}`
	}
	return "{}"
}

// pedida busca una petición a un servicio (por su clave: "integrations", "hub"…).
func (r *redDeMentira) pedida(clave, metodo, ruta string) (peticion, bool) {
	host := servicio(clave)
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.pedidas, func(p peticion) bool {
		return p.host == host && p.metodo == metodo && p.ruta == ruta
	})
	if i < 0 {
		return peticion{}, false
	}
	return r.pedidas[i], true
}

// sesionDeAda es la sesión ligada a la cuenta que `mount` saca de sus recursos
// privados.
type sesionDeAda struct{}

func (sesionDeAda) AccessToken(context.Context) (string, error) { return tokenDeAda, nil }
func (sesionDeAda) Invalidate(string)                           {}

// cuentaDeAda son los recursos privados de la cuenta (cifrado.Cuenta) que recibe
// `mount`: su ámbito en el almacenamiento privado y su sesión.
type cuentaDeAda struct{}

func (cuentaDeAda) Context() context.Context { return context.Background() }
func (cuentaDeAda) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: orgDeAda, Subject: "ada", Product: "mail"}
}
func (cuentaDeAda) HTTP() api.Session           { return sesionDeAda{} }
func (cuentaDeAda) Check(context.Context) error { return nil }

// appDeMail es la app de pruebas con lo que el sistema le da a Sytue Mail instalada:
// su esquema (`FyneApp.toml`), el navegador que abre y los enlaces que le entrega.
type appDeMail struct {
	fyne.App
	abiertas chan *url.URL
	entregar *func(*url.URL)
}

func (a appDeMail) Metadata() fyne.AppMetadata {
	m := a.App.Metadata()
	m.Custom = map[string]string{"esquema": api.Esquema("mail")}
	return m
}

func (a appDeMail) OpenURL(u *url.URL) error {
	a.abiertas <- u
	return nil
}

// SetOnOpenURL guarda el receptor de enlaces de la sesión: llamarlo es lo que hace el
// sistema cuando el navegador vuelve por `sytue-mail://`.
func (a appDeMail) SetOnOpenURL(f func(*url.URL)) { *a.entregar = f }

// buzonMontado es el buzón de Ada tal como lo deja `mount`: cableado por `nuevoBuzon`
// y arrancado con CambiarSesion.
type buzonMontado struct {
	red       *redDeMentira
	app       appDeMail
	traductor *i18n.Translator
	pantalla  *mailUI.Pantalla
	buzon     *mailUI.Buzon
}

func montarBuzonDeAda(t *testing.T) buzonMontado {
	t.Helper()
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(casa, ".cache"))
	keyring.MockInit()

	// Antes de abrir la sesión: ningún cliente de esta prueba sale a la red de verdad.
	red := &redDeMentira{}
	anterior := api.Transporte
	api.Transporte = red
	t.Cleanup(func() { api.Transporte = anterior })

	a := appDeMail{App: test.NewApp(), abiertas: make(chan *url.URL, 1), entregar: new(func(*url.URL))}
	t.Cleanup(a.Quit)
	a.Settings().SetTheme(tema.Sytue{})
	s := sesion.Abrir(a, apexDePrueba)

	traductor, err := mailUI.Traductor("es")
	if err != nil {
		t.Fatalf("no se pudo cargar el catálogo: %v", err)
	}
	pantalla := mailUI.NuevaPantalla(traductor, "es")
	w := test.NewWindow(pantalla.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 744))

	cuenta := cuentaDeAda{}
	buzon := nuevoBuzon(s, a, pantalla, api.NewMail(s.URL("mail"), cuenta.HTTP(), nil), cuenta)
	scope := cuenta.PrivateStorageScope()
	buzon.CambiarSesion(t.Context(), sesion.IdentidadDeCuenta(s.URL("id"), scope.Subject, scope.Tenant))
	t.Cleanup(func() { fyne.DoAndWait(buzon.Parar) })
	return buzonMontado{red: red, app: a, traductor: traductor, pantalla: pantalla, buzon: buzon}
}

// hasta da vueltas al hilo de la interfaz —donde el conductor de pruebas ejecuta lo
// que las goroutines encolan con fyne.Do— hasta que `listo`.
func hasta(t *testing.T, que string, listo func() bool) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for !listo() {
		if time.Now().After(limite) {
			t.Fatalf("no ha pasado en 5 s: %s", que)
		}
		fyne.DoAndWait(func() {})
		time.Sleep(time.Millisecond)
	}
}

// TestElBuzonMontadoTraeLasCuentasExternasDeLaPasarela: al arrancar, el buzón pide el
// resumen a la pasarela de integraciones con la sesión de la cuenta, y la cuenta que
// la persona conectó (desde la web o desde otra app) sale en el lateral con su Entrada.
func TestElBuzonMontadoTraeLasCuentasExternasDeLaPasarela(t *testing.T) {
	m := montarBuzonDeAda(t)
	hasta(t, "pedir el resumen de las cuentas externas a la pasarela", func() bool {
		_, ok := m.red.pedida("integrations", http.MethodGet, "/api/v1/external-mail/summary")
		return ok
	})
	if p, _ := m.red.pedida("integrations", http.MethodGet, "/api/v1/external-mail/summary"); p.token != tokenDeAda {
		t.Fatalf("el resumen salió con el token %q, no con el de la cuenta", p.token)
	}
	hasta(t, "pintar la cuenta externa en el lateral", func() bool { return len(m.pantalla.Menu.Cuentas) == 1 })
	cuenta := m.pantalla.Menu.Cuentas[0]
	if cuenta.ID != cuentaGmail || cuenta.Titulo != "ada@example.com" || cuenta.Estado != api.ExternalMailOK || cuenta.NoLeidos != 2 {
		t.Fatalf("la cuenta del lateral no es la del resumen: %+v", cuenta)
	}
}

// TestAnadirCuentaDeCorreoAbreElDialogo: «Añadir cuenta de correo» del lateral abre
// el diálogo de las cuentas externas y lista las que hay. Sin pasarela, la fila
// estaba y no hacía nada.
func TestAnadirCuentaDeCorreoAbreElDialogo(t *testing.T) {
	m := montarBuzonDeAda(t)
	fyne.DoAndWait(m.pantalla.Menu.AlAnadirExterna)
	if m.pantalla.Lienzo().Overlays().Top() == nil {
		t.Fatal("«Añadir cuenta de correo» no abrió el diálogo de las cuentas externas")
	}
	hasta(t, "pedir la lista de cuentas y proveedores a la pasarela", func() bool {
		_, ok := m.red.pedida("integrations", http.MethodGet, "/api/v1/external-mail/accounts")
		return ok
	})
}

// TestElAltaConProveedorVuelveAEstaApp: el «Autorizar» del asistente (Gmail, Outlook,
// Yahoo) pide el consentimiento con vuelta a Sytue Mail, abre el navegador del sistema
// en el proveedor y, cuando el sistema entrega `sytue-mail://connect/callback`, lo
// canjea en la pasarela con la sesión de la cuenta.
func TestElAltaConProveedorVuelveAEstaApp(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.AutorizarCorreo == nil {
		t.Fatal("el buzón montado no puede iniciar sesión en un proveedor de correo")
	}
	type resultado struct {
		id  string
		err error
	}
	fin := make(chan resultado, 1)
	go func() {
		id, err := m.buzon.AutorizarCorreo(t.Context(), "gmail", "", "mail")
		fin <- resultado{id, err}
	}()
	var abierta *url.URL
	hasta(t, "abrir el navegador en el proveedor", func() bool {
		select {
		case abierta = <-m.app.abiertas:
			return true
		case r := <-fin:
			t.Fatalf("el alta terminó sin abrir el navegador: %+v", r)
		default:
		}
		return false
	})
	if abierta.Host != "accounts.google.com" || abierta.Query().Get("state") != "unico" {
		t.Fatalf("se abrió otra autorización: %s", abierta)
	}
	inicio, _ := m.red.pedida("integrations", http.MethodPost, "/api/v1/external-mail/connect")
	var pedido struct {
		Provider string   `json:"provider"`
		ReturnTo string   `json:"return_to"`
		Services []string `json:"services"`
	}
	if err := json.Unmarshal([]byte(inicio.cuerpo), &pedido); err != nil ||
		pedido.Provider != "gmail" || pedido.ReturnTo != "native-mail" || !slices.Equal(pedido.Services, []string{"mail"}) || inicio.token != tokenDeAda {
		t.Fatalf("el consentimiento no se pidió para Mail nativo con la sesión de la cuenta: %+v (%v)", inicio, err)
	}

	// El proveedor redirige a la pasarela y esta al esquema de la app: el sistema se
	// lo entrega a la sesión de la suite.
	if *m.app.entregar == nil {
		t.Fatal("la sesión no recibe los enlaces que el sistema entrega a la app")
	}
	(*m.app.entregar)(&url.URL{Scheme: api.Esquema("mail"), Host: "connect", Path: "/callback", RawQuery: "state=unico&code=consentido"})
	select {
	case r := <-fin:
		if r.err != nil || r.id != borradorAlta {
			t.Fatalf("el alta no terminó con la cuenta conectada: %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("la vuelta del proveedor no llegó al alta")
	}
	canje, ok := m.red.pedida("integrations", http.MethodPost, "/api/v1/oauth/finish")
	if !ok || canje.token != tokenDeAda || !strings.Contains(canje.cuerpo, `"code":"consentido"`) {
		t.Fatalf("la vuelta no se canjeó en la pasarela con la sesión de la cuenta: %+v", canje)
	}
}

// TestCrearEventoPideElEnlaceAlHubYAbreCalendar: «Crear evento» del lector le pide al
// Hub, con la sesión de la cuenta, el enlace a Calendar con lo mismo que manda la web
// —el asunto, el extracto y los participantes— y lo abre en la app de Calendar. Sin
// Hub en `nuevoBuzon`, el botón no aparecía.
func TestCrearEventoPideElEnlaceAlHubYAbreCalendar(t *testing.T) {
	m := montarBuzonDeAda(t)
	crear := m.pantalla.Lector.AlCrearEvento
	if crear == nil {
		t.Fatal("el lector del buzón montado no ofrece «Crear evento»: falta ConHub en nuevoBuzon")
	}
	mensaje := mailUI.Mensaje{
		ID: "correo-1", Asunto: "Revisión", Extracto: "¿El jueves a las diez?",
		De:   []mailUI.Direccion{{Nombre: "Grace", Correo: "grace@example.com"}},
		Para: []mailUI.Direccion{{Nombre: "Ada", Correo: "ada@example.com"}},
	}
	fyne.DoAndWait(func() { crear(mensaje) })
	abierta := abiertaPorLaApp(t, m, "abrir Calendar con el enlace del Hub")
	if abierta.Scheme != api.Esquema("calendar") || abierta.Path != "/calendar/events/new" {
		t.Fatalf("«Crear evento» no abrió el enlace del Hub en Calendar: %s", abierta)
	}
	intent, ok := m.red.pedida("hub", http.MethodPost, "/api/v1/intents")
	var pedido struct {
		Type   string            `json:"type"`
		Params map[string]string `json:"params"`
	}
	if !ok || json.Unmarshal([]byte(intent.cuerpo), &pedido) != nil || intent.token != tokenDeAda {
		t.Fatalf("el intent no se pidió al Hub con la sesión de la cuenta: %+v", intent)
	}
	if pedido.Type != "create-event-from-mail" || pedido.Params["subject"] != "Revisión" ||
		pedido.Params["attendees"] != "grace@example.com,ada@example.com" {
		t.Fatalf("el intent no lleva el asunto y los participantes del correo: %+v", pedido)
	}
}

// TestCompartirEnRoomsLlevaElEnlaceDelApexYLaOrganizacion: «Compartir en Rooms» abre
// la pantalla de compartir de Rooms con el asunto y el enlace al correo en la web de
// ESTA suite y de la organización de la cuenta. Sin `Apex` el enlace salía con el
// dominio de producción, y sin `Org`, sin organización (ADR 0056): un enlace que,
// en la sala, lleva a otro sitio.
func TestCompartirEnRoomsLlevaElEnlaceDelApexYLaOrganizacion(t *testing.T) {
	m := montarBuzonDeAda(t)
	compartir := m.pantalla.Lector.AlCompartirEnRooms
	if compartir == nil {
		t.Fatal("el lector del buzón montado no ofrece «Compartir en Rooms»")
	}
	fyne.DoAndWait(func() { compartir(mailUI.Mensaje{ID: "correo-1", Asunto: "Revisión"}) })
	abierta := abiertaPorLaApp(t, m, "abrir la pantalla de compartir de Rooms")
	c, ok := api.LeerCompartir(abierta)
	enlace := api.AppURL(apexDePrueba, "mail", orgDeAda, "/messages/correo-1")
	if !ok || c.Origen != "mail" || c.ID != "correo-1" || c.Texto != mailUI.TextoParaRooms("Revisión", enlace) {
		t.Fatalf("Rooms no recibió el asunto y el enlace %s: %s (%+v)", enlace, abierta, c)
	}
}

// TestAnadirAContactosDaDeAltaEnLaLibretaDeLaCuenta: «Añadir a Contactos» del triaje
// busca la dirección y, si no está, crea la ficha en la libreta por defecto, con la
// sesión de la cuenta. Sin Contactos en `nuevoBuzon`, la entrada no aparecía.
func TestAnadirAContactosDaDeAltaEnLaLibretaDeLaCuenta(t *testing.T) {
	m := montarBuzonDeAda(t)
	// La entrada se pone con el triaje, cuando llegan las carpetas.
	var anadir func(nombre, correo string)
	hasta(t, "ofrecer «Añadir a Contactos» en el triaje", func() bool {
		fyne.DoAndWait(func() { anadir = m.pantalla.Acciones.AnadirAContactos })
		return anadir != nil
	})
	fyne.DoAndWait(func() { anadir("Grace Hopper", "grace@example.com") })
	alta := "/api/v1/address-books/" + libretaDeAda + "/contacts"
	hasta(t, "dar de alta la ficha en la libreta por defecto", func() bool {
		_, ok := m.red.pedida("contacts", http.MethodPost, alta)
		return ok
	})
	p, _ := m.red.pedida("contacts", http.MethodPost, alta)
	if p.token != tokenDeAda || !strings.Contains(p.cuerpo, "grace@example.com") {
		t.Fatalf("el alta no salió con la sesión de la cuenta y la dirección: %+v", p)
	}
}

// TestElegirDeContactosLeeLaLibretaDeLaCuenta: «Elegir de Contactos» del redactor lee
// la libreta de Contacts con la sesión de la cuenta, y su enlace va a la app de
// Contacts de esta suite.
func TestElegirDeContactosLeeLaLibretaDeLaCuenta(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.Libreta == nil {
		t.Fatal("el redactor del buzón montado no ofrece «Elegir de Contactos»: falta ConLibreta en nuevoBuzon")
	}
	if want := api.ServiceURL(apexDePrueba, "contacts"); m.buzon.URLContactos != want {
		t.Fatalf("«Elegir de Contactos» lleva a %q, no a %q", m.buzon.URLContactos, want)
	}
	if _, _, err := m.buzon.Libreta.All(t.Context(), mailUI.PaginaLibreta, 0); err != nil {
		t.Fatalf("la libreta no se pudo leer: %v", err)
	}
	if p, ok := m.red.pedida("contacts", http.MethodGet, "/api/v1/contacts/all"); !ok || p.token != tokenDeAda {
		t.Fatalf("la libreta no se pidió a Contacts con la sesión de la cuenta: %+v", p)
	}
}

// TestRedactarRecuperaLaCopiaLocal: lo que el redactor dejó en el equipo sin subir
// —sin red, o al cerrarse la app— vuelve al pulsar «Redactar», y se dice. La copia
// se planta en el almacén de la suite (`sesion.Almacen`), que es también donde
// cerrar sesión la busca: sin `Almacen` en `nuevoBuzon`, el redactor no guardaba
// nada y lo escrito se perdía.
func TestRedactarRecuperaLaCopiaLocal(t *testing.T) {
	m := montarBuzonDeAda(t)
	almacen, err := sesion.Almacen()
	if err != nil {
		t.Fatalf("no se pudo abrir el almacén de la suite: %v", err)
	}
	estado, err := json.Marshal(mailUI.Borrador{Para: "grace@example.com", Asunto: "Lo que quedó sin subir"})
	if err != nil {
		t.Fatal(err)
	}
	if err := correo.Guardar(almacen, "ada/"+orgDeAda, "copia-1", correo.Copia{Borrador: estado}); err != nil {
		t.Fatalf("no se pudo plantar la copia: %v", err)
	}
	fyne.DoAndWait(m.buzon.Redactar)
	titulo := m.traductor.T("compose.draftRestoredOffline", nil)
	var avisos []string
	fyne.DoAndWait(func() {
		for _, a := range m.pantalla.Avisos.Avisos() {
			avisos = append(avisos, a.Titulo)
		}
	})
	if !slices.Contains(avisos, titulo) {
		t.Fatalf("«Redactar» no recuperó la copia local del redactor (avisos: %q)", avisos)
	}
}

// TestElAsistenteDeSytueAIVaConLaSesionDeLaCuenta: el redactor lleva el asistente de
// Sytue AI, como en la web, y se lo pide al servicio de IA de esta suite con la sesión
// de la cuenta.
func TestElAsistenteDeSytueAIVaConLaSesionDeLaCuenta(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.Asistir == nil {
		t.Fatal("el redactor del buzón montado no lleva el asistente de Sytue AI: falta Asistir en nuevoBuzon")
	}
	if _, err := m.buzon.Asistir(t.Context(), api.PeticionIA{Accion: "mejorar", Contexto: "Hola, Grace"}); err != nil {
		t.Fatalf("el asistente no contestó: %v", err)
	}
	if p, ok := m.red.pedida("ai", http.MethodPost, "/api/v1/assist"); !ok || p.token != tokenDeAda {
		t.Fatalf("el asistente no se pidió al servicio de IA con la sesión de la cuenta: %+v", p)
	}
}

// TestElLectorPintaElHTMLDelCorreo: el buzón privado lee el correo con formato, como
// la web: el HTML con su maqueta, saneado, y las imágenes incrustadas del mensaje.
// «Mostrar imágenes» solo si el servicio sabe traer las remotas (`ImagenesRemotas`).
//
// VISTO EN ROJO (2026-12-05, «En fyne apps no se renderiza»): nuevoBuzon no llamaba a
// ConFormato, y Sytue Mail enseñaba todo correo en texto plano.
func TestElLectorPintaElHTMLDelCorreo(t *testing.T) {
	m := montarBuzonDeAda(t)
	l := m.pantalla.Lector
	if l.Imagen == nil {
		t.Fatal("el buzón privado lee el correo en texto plano: falta ConFormato en nuevoBuzon")
	}
	if _, trae := m.buzon.S.(mailUI.ImagenesRemotas); (l.AlVerImagenes != nil) != trae {
		t.Fatalf("«Mostrar imágenes» (%v) no casa con que el servicio sepa traerlas (%v)", l.AlVerImagenes != nil, trae)
	}
}

// TestLoQueSeQuedaFueraNoVuelveSinDecidirlo: Drive, «Trae tus datos» y «Clientes de
// correo» se quedan fuera del buzón privado A PROPÓSITO, porque con el correo en la
// bóveda no funcionan: el Drive del servidor está congelado (y guardar subiría el
// adjunto en claro), la importación entra por un JMAP que contesta «congelado» y un
// cliente IMAP lee un buzón al que ya no llega nada. Si alguno vuelve, que sea
// cambiando también el porqué de `nuevoBuzon` y la deuda
// `mail-privado-drive-importar-imap` de apps/frontend/packages/config/src/paridad.ts.
func TestLoQueSeQuedaFueraNoVuelveSinDecidirlo(t *testing.T) {
	m := montarBuzonDeAda(t)
	b := m.buzon
	fuera := map[string]bool{
		"«Guardar en Drive» (ConDrive)":                             b.Drive != nil || m.pantalla.Lector.AlGuardarEnDrive != nil,
		"«Adjuntar de Drive» (ConDrive, URLDrive)":                  b.Explorador != nil || b.URLDrive != "",
		"«Trae tus datos» (ConImportar)":                            m.pantalla.Menu.Importar != nil,
		"«Clientes de correo» (URLCuenta, contraseñas de Sytue ID)": b.URLCuenta != "",
	}
	for que, enchufado := range fuera {
		if enchufado {
			t.Errorf("el buzón privado ofrece %s: se dejó fuera a propósito (ver nuevoBuzon y la deuda mail-privado-drive-importar-imap)", que)
		}
	}
}

// abiertaPorLaApp espera la dirección que la app le da al sistema para abrir.
func abiertaPorLaApp(t *testing.T, m buzonMontado, que string) *url.URL {
	t.Helper()
	var abierta *url.URL
	hasta(t, que, func() bool {
		select {
		case abierta = <-m.app.abiertas:
			return true
		default:
			return false
		}
	})
	return abierta
}
