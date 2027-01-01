// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// La PRUEBA DE CABLEADO del buzón privado en la app de verdad. Las del paquete
// `apps/mail` montan el buzón con enchufes de mentira (`ConCorreoExterno`, `ConHub`,
// `ConContactos` a mano) y por eso estuvieron en verde con la app sin cuentas
// externas, sin «Crear evento» y sin Contactos: quien no los enchufaba era el `main`
// de `cmd/mail`, hoy esta sección. Aquí el buzón sale de `nuevoBuzon`, lo mismo que
// monta `mount`, con la sesión de la suite, los clientes y la vuelta del proveedor de
// verdad; de mentira solo son la red y la cuenta privada (bóveda o Matrix), que aquí no
// hace falta.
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
	puestas map[string]string // lo que pone cada prueba (poner)
}

// poner fija lo que contesta un servicio a una petición («GET /ruta»).
func (r *redDeMentira) poner(clave, pedido, respuesta string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.puestas == nil {
		r.puestas = map[string]string{}
	}
	r.puestas[servicio(clave)+" "+pedido] = respuesta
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
	puesta, hay := r.puestas[req.URL.Host+" "+req.Method+" "+req.URL.Path]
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
	if hay {
		respuesta = puesta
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

// bovedaDeAda es el Drive de la bóveda de Ada ya abierto: sus datos privados, en
// memoria y en claro, como los ve este dispositivo tras descifrarlos.
type bovedaDeAda struct {
	api.DriveData
	mu       sync.Mutex
	carpetas []api.Folder
	ficheros []api.File
	datos    map[string][]byte
}

func (*bovedaDeAda) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: orgDeAda, Subject: "ada", Product: "drive"}
}

func (*bovedaDeAda) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "raiz", Name: "Mi unidad", IsRoot: true}, nil
}

func (b *bovedaDeAda) Children(_ context.Context, carpeta, _ string) (api.Children, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var hijos api.Children
	for _, c := range b.carpetas {
		if c.ParentID != nil && *c.ParentID == carpeta {
			hijos.Folders = append(hijos.Folders, c)
		}
	}
	for _, f := range b.ficheros {
		if f.FolderID == carpeta {
			hijos.Files = append(hijos.Files, f)
		}
	}
	return hijos, nil
}

func (b *bovedaDeAda) CreateFolder(_ context.Context, padre, nombre string) (api.Folder, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c := api.Folder{ID: "carpeta-" + nombre, ParentID: &padre, Name: nombre}
	b.carpetas = append(b.carpetas, c)
	return c, nil
}

func (b *bovedaDeAda) Upload(_ context.Context, carpeta, nombre, tipo string, cuerpo io.Reader, _ int64) (api.File, error) {
	datos, err := io.ReadAll(cuerpo)
	if err != nil {
		return api.File{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	f := api.File{ID: "fichero-" + nombre, FolderID: carpeta, Name: nombre, ContentType: tipo, SizeBytes: int64(len(datos))}
	b.ficheros = append(b.ficheros, f)
	if b.datos == nil {
		b.datos = map[string][]byte{}
	}
	b.datos[f.ID] = datos
	return f, nil
}

// en es lo que hay en una carpeta de la raíz, por nombre de fichero.
func (b *bovedaDeAda) en(carpeta string) map[string]string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]string{}
	for _, c := range b.carpetas {
		if c.Name != carpeta || c.ParentID == nil || *c.ParentID != "raiz" {
			continue
		}
		for _, f := range b.ficheros {
			if f.FolderID == c.ID {
				out[f.Name] = string(b.datos[f.ID])
			}
		}
	}
	return out
}

// driveDeAda es el Drive de la bóveda que recibe `nuevoBuzon` (cifrado.DriveOficina
// en la app): Abierto lo da sobre bovedaDeAda y, con `cerrado`, no lo da hasta que se
// cierra ese canal, que es la puerta abriendo.
type driveDeAda struct {
	boveda  *bovedaDeAda
	cerrado chan struct{}
	pedidos atomic.Int32
}

func (d *driveDeAda) Abierto(ctx context.Context, cuenta cifrado.Cuenta) (*api.Drive, error) {
	d.pedidos.Add(1)
	if d.cerrado != nil {
		select {
		case <-d.cerrado:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return api.NewDrive(api.ServiceURL(apexDePrueba, "drive"), cuenta.HTTP(), nil).WithPrivateData(d.boveda)
}

// buzonMontado es el buzón de Ada tal como lo deja `mount`: cableado por `nuevoBuzon`
// y arrancado con CambiarSesion.
type buzonMontado struct {
	red       *redDeMentira
	app       appDeMail
	traductor *i18n.Translator
	pantalla  *mailUI.Pantalla
	buzon     *mailUI.Buzon
	libreta   *libretas
	drive     *driveDeAda
}

// montarBuzonDeAda monta el buzón con la libreta de Ada abierta por la API, como la
// deja la aplicación de Contacts cuando su fuente sigue en `legacy`.
func montarBuzonDeAda(t *testing.T) buzonMontado {
	t.Helper()
	return montarBuzonDeAdaCon(t, func(s *sesion.Suite, l *libretas) {
		l.montar(api.NewContacts(s.URL("contacts"), sesionDeAda{}, nil), storage.Scope{Tenant: orgDeAda, Subject: "ada", Product: "contacts"})
	})
}

// montarBuzonDeAdaCon deja que la prueba decida qué libreta de Contacts está abierta.
func montarBuzonDeAdaCon(t *testing.T, abrirLibreta func(*sesion.Suite, *libretas)) buzonMontado {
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
	libreta := &libretas{}
	abrirLibreta(s, libreta)
	drive := &driveDeAda{boveda: &bovedaDeAda{}}
	buzon := nuevoBuzon(s, a, pantalla, api.NewMail(s.URL("mail"), cuenta.HTTP(), nil), cuenta, libreta, drive)
	scope := cuenta.PrivateStorageScope()
	buzon.CambiarSesion(t.Context(), sesion.IdentidadDeCuenta(s.URL("id"), scope.Subject, scope.Tenant))
	t.Cleanup(func() { fyne.DoAndWait(buzon.Parar) })
	return buzonMontado{red: red, app: a, traductor: traductor, pantalla: pantalla, buzon: buzon, libreta: libreta, drive: drive}
}

// alServidor dice si salió alguna petición al servicio `clave`.
func (r *redDeMentira) alServidor(clave string) bool {
	host := servicio(clave)
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(r.pedidas, func(p peticion) bool { return p.host == host })
}

// avisos son el título y la descripción de los avisos de la pantalla.
func (m buzonMontado) avisos() []string {
	var out []string
	fyne.DoAndWait(func() {
		for _, a := range append(m.pantalla.Avisos.Avisos(), m.pantalla.Avisos.EnCola()...) {
			out = append(out, a.Titulo+" — "+a.Descripcion)
		}
	})
	return out
}

// guardarEnDrive pulsa «Guardar en Drive» en un adjunto del correo abierto: los bytes
// son los del mensaje ya descifrado.
func (m buzonMontado) guardarEnDrive(t *testing.T, nombre, contenido string) {
	t.Helper()
	guardar := m.pantalla.Lector.AlGuardarEnDrive
	if guardar == nil {
		t.Fatal("el lector del buzón privado no ofrece «Guardar en Drive»")
	}
	adjunto := mailUI.AdjuntoVisible{Nombre: nombre, Tipo: "application/pdf", Datos: []byte(contenido)}
	fyne.DoAndWait(func() { guardar(mailUI.Mensaje{ID: "correo-" + contenido}, adjunto) })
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
	if l.AlVerImagenes == nil || l.ImagenesVisibles == nil {
		t.Fatal("el buzón privado no ofrece «Mostrar imágenes»: falta ConImagenesRemotas en nuevoBuzon")
	}
}

// TestGuardarEnDriveVaAAttachmentsDeLaBoveda: «Guardar en Drive» del buzón privado deja
// el adjunto, ya descifrado, en «Attachments» del Drive de la BÓVEDA —creando la
// carpeta la primera vez— con un nombre libre, y el aviso dice el nombre con que quedó.
// Nada sale al Drive del servidor, que lo guardaría en claro. «Adjuntar de Drive»
// navega ese mismo Drive y no lleva enlace al del servidor.
//
// VISTO EN ROJO (2026-12-05): sin Drive en `nuevoBuzon`, «Adjuntar de Drive» no salía
// («no va por el Drive de la bóveda (explorador false…)»); con el Drive del servidor
// (`ConDrive(api.NewDrive(...))`), el adjunto salía en claro al servicio de Drive y a
// la bóveda no llegaba nada («no ha pasado en 5 s: guardar el primer adjunto»).
func TestGuardarEnDriveVaAAttachmentsDeLaBoveda(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.Explorador == nil || m.buzon.URLDrive != "" {
		t.Fatalf("«Adjuntar de Drive» no va por el Drive de la bóveda (explorador %v, enlaces a %q)", m.buzon.Explorador != nil, m.buzon.URLDrive)
	}
	m.guardarEnDrive(t, "factura.pdf", "%PDF factura de marzo")
	hasta(t, "guardar el primer adjunto", func() bool { return len(m.drive.boveda.en("Attachments")) == 1 })
	m.guardarEnDrive(t, "factura.pdf", "%PDF factura de abril")
	quiero := map[string]string{"factura.pdf": "%PDF factura de marzo", "factura (2).pdf": "%PDF factura de abril"}
	hasta(t, "guardar el segundo con un nombre libre", func() bool { return len(m.drive.boveda.en("Attachments")) == 2 })
	if got := m.drive.boveda.en("Attachments"); !maps.Equal(got, quiero) {
		t.Fatalf("en Attachments de la bóveda hay %q, no %q", got, quiero)
	}
	dicho := m.traductor.T("reader.savedToDrive", nil) + " — " + m.traductor.T("reader.savedToDriveIn", i18n.Vars{"name": "factura (2).pdf"})
	hasta(t, "decir con qué nombre quedó", func() bool { return slices.Contains(m.avisos(), dicho) })
	if m.red.alServidor("drive") {
		t.Fatal("el adjunto salió al Drive del servidor")
	}
}

// TestGuardarEnDriveEsperaAQueAbraLaBoveda: con el Drive de la bóveda aún cerrado, la
// persona pulsa una vez y ya está: el buzón espera a que la puerta abra (con la clave
// de Sytue ID del dispositivo, sola) y entonces guarda. Mientras, el botón sigue
// apagado y no se dice nada, ni «vuelve a pulsar».
//
// VISTO EN ROJO (2026-12-05): pidiendo el Drive sin esperar (un plazo de cero, que es
// lo que hace la ofimática al decir «guarda otra vez»), el buzón avisaba enseguida
// «No se ha podido guardar en Drive. — «contrato.pdf» sigue en el mensaje…» y el botón
// volvía a encenderse sin haber guardado.
func TestGuardarEnDriveEsperaAQueAbraLaBoveda(t *testing.T) {
	m := montarBuzonDeAda(t)
	m.drive.cerrado = make(chan struct{})
	m.guardarEnDrive(t, "contrato.pdf", "%PDF contrato")
	hasta(t, "pedir el Drive de la bóveda", func() bool { return m.drive.pedidos.Load() == 1 })
	time.Sleep(20 * time.Millisecond)
	var apagado bool
	fyne.DoAndWait(func() { apagado = len(m.pantalla.Lector.Guardando) == 1 })
	if avisos := m.avisos(); !apagado || len(avisos) != 0 {
		t.Fatalf("con la bóveda abriendo: botón apagado %v, avisos %q", apagado, avisos)
	}
	close(m.drive.cerrado)
	hasta(t, "guardar en cuanto abre", func() bool { return m.drive.boveda.en("Attachments")["contrato.pdf"] == "%PDF contrato" })
	dicho := m.traductor.T("reader.savedToDrive", nil) + " — " + m.traductor.T("reader.savedToDriveIn", i18n.Vars{"name": "contrato.pdf"})
	hasta(t, "decir dónde quedó", func() bool { return slices.Contains(m.avisos(), dicho) })
	if m.drive.pedidos.Load() != 1 {
		t.Fatalf("se pidió el Drive %d veces por una pulsación", m.drive.pedidos.Load())
	}
}

// TestGuardarEnDriveDicePorQueNoAbre: si el Drive de la bóveda no puede abrir por algo
// que reintentar no arregla, el aviso lo dice (aquí, que falta la clave de Sytue ID en
// el dispositivo) en vez de «inténtalo de nuevo en un momento».
//
// VISTO EN ROJO (2026-12-05): sin poner el motivo en el aviso, decía ««factura.pdf»
// sigue en el mensaje. Inténtalo de nuevo en un momento.»: «no ha pasado en 5 s: decir
// que falta entrar en Sytue ID».
func TestGuardarEnDriveDicePorQueNoAbre(t *testing.T) {
	m := montarBuzonDeAda(t)
	fyne.DoAndWait(func() {
		m.buzon.ConDriveCifrado(func(context.Context) (*api.Drive, error) {
			return nil, guardardrive.ErrBovedaSinClave
		}, motivoDriveMail)
	})
	m.guardarEnDrive(t, "factura.pdf", "%PDF")
	dicho := m.traductor.T("reader.saveToDriveFailed", nil) + " — " + m.traductor.T("drive.vaultSignIn", nil)
	hasta(t, "decir que falta entrar en Sytue ID", func() bool { return slices.Contains(m.avisos(), dicho) })
}

// TestLoQueSeQuedaFueraNoVuelveSinDecidirlo: «Clientes de correo» se queda fuera del
// buzón privado A PROPÓSITO, porque con el correo en la bóveda no funciona: un
// cliente IMAP lee un buzón al que ya no llega nada. Si vuelve, que sea cambiando
// también el porqué de `nuevoBuzon` y la deuda `mail-privado-drive-importar-imap` de
// apps/frontend/packages/config/src/paridad.ts. (Drive volvió, sobre el Drive de la
// bóveda: TestGuardarEnDriveVaAAttachmentsDeLaBoveda; y «Trae tus datos» el
// 2026-12-06, cuando la importación pasó a entrar por la cola cifrada de la cuenta:
// se ofrece y pregunta a la pasarela con la sesión de la cuenta.)
//
// VISTO EN ROJO (2026-12-06), sin ConImportar en nuevoBuzon: «el buzón privado no
// ofrece «Trae tus datos»».
func TestLoQueSeQuedaFueraNoVuelveSinDecidirlo(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.URLCuenta != "" {
		t.Error("el buzón privado ofrece «Clientes de correo» (URLCuenta, contraseñas de Sytue ID): se dejó fuera a propósito (ver nuevoBuzon y la deuda mail-privado-drive-importar-imap)")
	}
	fyne.DoAndWait(func() { m.pantalla.Menu.AlAjustes() })
	if m.pantalla.Ajustes == nil {
		t.Fatal("abrir Ajustes no monta la página")
	}
	if m.pantalla.Ajustes.Boton("mail-clients") != nil {
		t.Error("la página de Ajustes enseña la fila muerta «Clientes de correo» en el buzón privado")
	}
	if m.pantalla.Menu.Importar == nil {
		t.Fatal("el buzón privado no ofrece «Trae tus datos»")
	}
	hasta(t, "preguntar a la pasarela de qué orígenes se puede importar", func() bool {
		_, ok := m.red.pedida("integrations", http.MethodGet, "/api/v1/migrations/self/origins")
		return ok
	})
	if p, _ := m.red.pedida("integrations", http.MethodGet, "/api/v1/migrations/self/origins"); p.token != tokenDeAda {
		t.Fatalf("«Trae tus datos» preguntó con el token %q, no con el de la cuenta", p.token)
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

// libretaEnMatrix es la libreta de Ada ya en Matrix (lo que monta la aplicación de
// Contacts con su repositorio privado): una ficha, su libreta por defecto, y apunta
// las altas. Lo que el buzón no usa no está: si lo pidiera, la prueba reventaría.
type libretaEnMatrix struct {
	api.ContactsData
	persona string
	mu      sync.Mutex
	altas   []api.ContactInput
}

var fichaPrivada = api.Contact{ID: "ficha-privada", FormattedName: "Grace Hopper", Emails: []api.ContactEmail{{Email: "grace@example.com", IsPrimary: true}}}

func (l *libretaEnMatrix) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: orgDeAda, Subject: l.persona, Product: "contacts"}
}

func (l *libretaEnMatrix) Search(context.Context, string, int) ([]api.Contact, error) {
	return []api.Contact{fichaPrivada}, nil
}

func (l *libretaEnMatrix) All(context.Context, int, int) ([]api.Contact, int, error) {
	return []api.Contact{fichaPrivada}, 0, nil
}

func (l *libretaEnMatrix) AddressBooks(context.Context) ([]api.AddressBook, error) {
	return []api.AddressBook{{ID: "libreta-privada", Name: "Contactos", IsDefault: true}}, nil
}

func (l *libretaEnMatrix) Create(_ context.Context, _ string, in api.ContactInput) (api.Contact, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.altas = append(l.altas, in)
	return api.Contact{ID: "alta-privada"}, nil
}

func (l *libretaEnMatrix) dadasDeAlta() []api.ContactInput {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.altas)
}

// abrirEnMatrix monta la libreta como lo hace el Mount de Matrix de newMailStorage:
// el cliente de Contacts sobre el repositorio privado.
func abrirEnMatrix(t *testing.T, privada *libretaEnMatrix) func(*sesion.Suite, *libretas) {
	t.Helper()
	return func(s *sesion.Suite, l *libretas) {
		contactos, err := api.NewContacts(s.URL("contacts"), sesionDeAda{}, nil).WithPrivateData(privada)
		if err != nil {
			t.Fatalf("no se pudo montar la libreta privada: %v", err)
		}
		l.montar(contactos, privada.PrivateStorageScope())
	}
}

// alServicioDeContacts son las peticiones que salieron al servicio de Contacts.
func (r *redDeMentira) alServicioDeContacts() []peticion {
	host := servicio("contacts")
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []peticion
	for _, p := range r.pedidas {
		if p.host == host {
			out = append(out, p)
		}
	}
	return out
}

// TestConLaLibretaEnMatrixElBuzonUsaLaPrivada: con la libreta de la persona en
// Matrix, sugerir, «Elegir de Contactos» y «Añadir a Contactos» van a ESA libreta, y
// nada sale al servicio de Contacts, que solo tiene la copia congelada y rechaza el
// alta.
//
// VISTO EN ROJO (2026-12-05) con `nuevoBuzon` como estaba, con el cliente del servicio
// (`api.NewContacts(s.URL("contacts"), sesionCuenta, nil)`): «Elegir de Contactos»
// leyó la libreta del servicio, vacía, y no la privada.
func TestConLaLibretaEnMatrixElBuzonUsaLaPrivada(t *testing.T) {
	privada := &libretaEnMatrix{persona: "ada"}
	m := montarBuzonDeAdaCon(t, abrirEnMatrix(t, privada))
	cs, _, err := m.buzon.Libreta.All(t.Context(), mailUI.PaginaLibreta, 0)
	if err != nil || len(cs) != 1 || cs[0].ID != fichaPrivada.ID {
		t.Fatalf("«Elegir de Contactos» no leyó la libreta privada: %+v (%v)", cs, err)
	}
	sugeridos, err := m.buzon.Contactos.Search(t.Context(), "gra", mailUI.MaxSugerencias)
	if err != nil || len(sugeridos) != 1 || sugeridos[0].ID != fichaPrivada.ID {
		t.Fatalf("las sugerencias no salieron de la libreta privada: %+v (%v)", sugeridos, err)
	}
	var anadir func(nombre, correo string)
	hasta(t, "ofrecer «Añadir a Contactos» en el triaje", func() bool {
		fyne.DoAndWait(func() { anadir = m.pantalla.Acciones.AnadirAContactos })
		return anadir != nil
	})
	fyne.DoAndWait(func() { anadir("Ada Lovelace", "ada.lovelace@example.com") })
	hasta(t, "dar de alta en la libreta privada", func() bool { return len(privada.dadasDeAlta()) == 1 })
	if alta := privada.dadasDeAlta()[0]; len(alta.Emails) != 1 || alta.Emails[0].Email != "ada.lovelace@example.com" {
		t.Fatalf("el alta privada no lleva la dirección: %+v", alta)
	}
	if pedidas := m.red.alServicioDeContacts(); len(pedidas) != 0 {
		t.Fatalf("con la libreta en Matrix se le pidió al servicio de Contacts: %+v", pedidas)
	}
}

// TestSinLibretaAbiertaNoSeLeeLaCopiaCongelada: mientras la aplicación de Contacts no
// ha montado la libreta (decidiendo, configurando el dispositivo o con un fallo), el
// buzón no cae al servicio —para quien la tiene en Matrix, eso es leer la copia
// congelada— y se pide el panel de la libreta.
//
// VISTO EN ROJO (2026-12-05): con `nuevoBuzon` como estaba, «Elegir de Contactos»
// contestó sin error, leyendo del servicio; y quitando la llamada a `pedir` de
// `abierta`, la prueba dijo que no se pidió el panel.
func TestSinLibretaAbiertaNoSeLeeLaCopiaCongelada(t *testing.T) {
	m := montarBuzonDeAdaCon(t, func(*sesion.Suite, *libretas) {})
	var pedidos atomic.Int32
	m.libreta.pedir = func() { pedidos.Add(1) }
	if _, _, err := m.buzon.Libreta.All(t.Context(), mailUI.PaginaLibreta, 0); !errors.Is(err, errLibretaCerrada) {
		t.Fatalf("con la libreta sin abrir, «Elegir de Contactos» contestó %v", err)
	}
	if _, err := m.buzon.Contactos.Search(t.Context(), "gra", mailUI.MaxSugerencias); !errors.Is(err, errLibretaCerrada) {
		t.Fatalf("con la libreta sin abrir, las sugerencias contestaron %v", err)
	}
	if pedidas := m.red.alServicioDeContacts(); len(pedidas) != 0 {
		t.Fatalf("con la libreta sin abrir se le pidió al servicio de Contacts: %+v", pedidas)
	}
	if pedidos.Load() == 0 {
		t.Fatal("con la libreta sin abrir no se pidió su panel")
	}
}

// TestLaLibretaDeOtraPersonaNoEsLaDelBuzon: tras cambiar de cuenta, el buzón de la
// anterior puede tener algo en marcha; si la libreta montada es la de otra persona,
// para él está cerrada.
//
// VISTO EN ROJO (2026-12-05) sin comparar la persona en `abierta`: el buzón de Ada
// leyó la ficha de la libreta de Grace.
func TestLaLibretaDeOtraPersonaNoEsLaDelBuzon(t *testing.T) {
	deGrace := &libretaEnMatrix{persona: "grace"}
	m := montarBuzonDeAdaCon(t, abrirEnMatrix(t, deGrace))
	m.libreta.pedir = func() {}
	if cs, _, err := m.buzon.Libreta.All(t.Context(), mailUI.PaginaLibreta, 0); !errors.Is(err, errLibretaCerrada) {
		t.Fatalf("el buzón de Ada leyó la libreta de Grace: %+v (%v)", cs, err)
	}
}

type almacenMapa map[string]string

func (a almacenMapa) Leer(clave string) string  { return a[clave] }
func (a almacenMapa) Poner(clave, valor string) { a[clave] = valor }

// TestRemitentesConfiadosSalenOrdenados: la lista de «Remitentes de confianza» sale y se
// guarda ordenada alfabéticamente, como en la web (`MailApp.tsx:869`).
func TestRemitentesConfiadosSalenOrdenados(t *testing.T) {
	prefs := almacenMapa{claveRemitentesConfiados: `["zeta@example.com","carlos@example.com"]`}
	img := nuevasImagenesRemotas(prefs)
	if got, want := img.Confiados(), []string{"carlos@example.com", "zeta@example.com"}; !slices.Equal(got, want) {
		t.Fatalf("confiados existentes: %v, quería %v", got, want)
	}
	if err := img.ConfiarRemitente(t.Context(), "Ana@Example.com"); err != nil {
		t.Fatal(err)
	}
	if got, want := img.Confiados(), []string{"ana@example.com", "carlos@example.com", "zeta@example.com"}; !slices.Equal(got, want) {
		t.Fatalf("tras añadir: %v, quería %v", got, want)
	}
}

// TestElBuzonMontadoCableaAvisosDelSistema comprueba que nuevoBuzon conecta los avisos
// nativos del sistema operativo para el correo privado y las cuentas externas.
func TestElBuzonMontadoCableaAvisosDelSistema(t *testing.T) {
	m := montarBuzonDeAda(t)
	if m.buzon.NotificarSistema == nil {
		t.Fatal("nuevoBuzon no ha conectado NotificarSistema para avisos nativos del SO")
	}
}

// TestElBuzonMontadoPideElLogoDeEmpresasRemitentes comprueba que el buzón privado pide
// el logotipo de una empresa remitente a `/api/v1/sender-logo` normalizado al dominio
// registrable y omite buzones personales gratuitos.
func TestElBuzonMontadoPideElLogoDeEmpresasRemitentes(t *testing.T) {
	m := montarBuzonDeAda(t)
	fyne.DoAndWait(func() {
		_ = m.buzon.LogoDe("ana@gmail.com")
		_ = m.buzon.LogoDe("facturas@corp.vodafone.es")
	})
	hasta(t, "pedir el logotipo de la empresa remitente al servicio de Mail", func() bool {
		_, ok := m.red.pedida("mail", http.MethodGet, "/api/v1/sender-logo")
		return ok
	})
	p, _ := m.red.pedida("mail", http.MethodGet, "/api/v1/sender-logo")
	if p.token != tokenDeAda {
		t.Fatalf("el logotipo salió con token %q, esperaba el de la cuenta", p.token)
	}
}
