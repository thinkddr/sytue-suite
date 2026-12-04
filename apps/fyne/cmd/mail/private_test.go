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
)

// La PRUEBA DE CABLEADO de las cuentas externas en la app de verdad. Las del paquete
// `apps/mail` montan el buzón con una pasarela de mentira (`ConCorreoExterno` a mano)
// y por eso estuvieron en verde un mes con la app sin cuentas externas: quien no las
// enchufaba era este `main`. Aquí el buzón sale de `nuevoBuzon`, lo mismo que monta
// `mount`, con la sesión de la suite, el cliente de la pasarela y la vuelta del
// proveedor de verdad; de mentira solo es la red.

const (
	tokenDeAda   = "token-de-ada"
	cuentaGmail  = "11111111-1111-4111-8111-111111111111"
	borradorAlta = "22222222-2222-4222-8222-222222222222"
)

// peticion es una petición que salió de la app.
type peticion struct {
	metodo, host, ruta, token, cuerpo string
}

// redDeMentira contesta por la pasarela de integraciones y por el servicio de Mail, y
// apunta lo que se les pide. Va en `api.Transporte`: los clientes se crean con la
// dirección de producción, que es parte de lo que se comprueba.
type redDeMentira struct {
	mu       sync.Mutex
	pedidas  []peticion
	pasarela string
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
	if req.URL.Host == r.pasarela {
		respuesta = respuestaDeLaPasarela(req.Method + " " + req.URL.Path)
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

// pedida busca una petición a la pasarela.
func (r *redDeMentira) pedida(metodo, ruta string) (peticion, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.pedidas, func(p peticion) bool {
		return p.host == r.pasarela && p.metodo == metodo && p.ruta == ruta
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
	red      *redDeMentira
	app      appDeMail
	pantalla *mailUI.Pantalla
	buzon    *mailUI.Buzon
}

func montarBuzonDeAda(t *testing.T) buzonMontado {
	t.Helper()
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(casa, ".cache"))
	keyring.MockInit()

	// Antes de abrir la sesión: ningún cliente de esta prueba sale a la red de verdad.
	red := &redDeMentira{pasarela: strings.TrimPrefix(api.ServiceURL(api.ApexProd, "integrations"), "https://")}
	anterior := api.Transporte
	api.Transporte = red
	t.Cleanup(func() { api.Transporte = anterior })

	a := appDeMail{App: test.NewApp(), abiertas: make(chan *url.URL, 1), entregar: new(func(*url.URL))}
	t.Cleanup(a.Quit)
	a.Settings().SetTheme(tema.Sytue{})
	s := sesion.Abrir(a, api.ApexProd)

	traductor, err := mailUI.Traductor("es")
	if err != nil {
		t.Fatalf("no se pudo cargar el catálogo: %v", err)
	}
	pantalla := mailUI.NuevaPantalla(traductor, "es")
	w := test.NewWindow(pantalla.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 744))

	cuenta := sesionDeAda{}
	buzon := nuevoBuzon(s, a, pantalla, api.NewMail(s.URL("mail"), cuenta, nil), cuenta)
	buzon.CambiarSesion(t.Context(), "ada")
	t.Cleanup(func() { fyne.DoAndWait(buzon.Parar) })
	return buzonMontado{red: red, app: a, pantalla: pantalla, buzon: buzon}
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
		_, ok := m.red.pedida(http.MethodGet, "/api/v1/external-mail/summary")
		return ok
	})
	if p, _ := m.red.pedida(http.MethodGet, "/api/v1/external-mail/summary"); p.token != tokenDeAda {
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
		_, ok := m.red.pedida(http.MethodGet, "/api/v1/external-mail/accounts")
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
	inicio, _ := m.red.pedida(http.MethodPost, "/api/v1/external-mail/connect")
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
	canje, ok := m.red.pedida(http.MethodPost, "/api/v1/oauth/finish")
	if !ok || canje.token != tokenDeAda || !strings.Contains(canje.cuerpo, `"code":"consentido"`) {
		t.Fatalf("la vuelta no se canjeó en la pasarela con la sesión de la cuenta: %+v", canje)
	}
}

// TestElBuzonMontadoLlevaLoDeLasOtrasApps: el buzón privado lleva lo que la web
// ofrece con el correo en la bóveda —sugerir y elegir de Contactos, «Crear evento» y
// «Compartir en Rooms», Sytue AI, «Clientes de correo» y «Trae tu correo»—, y lo pide
// con la sesión de la cuenta. Drive no: «Guardar en Drive» subiría el adjunto
// descifrado al Drive sin cifrar del servidor.
func TestElBuzonMontadoLlevaLoDeLasOtrasApps(t *testing.T) {
	m := montarBuzonDeAda(t)
	b, l := m.buzon, m.pantalla.Lector
	if b.Contactos == nil || b.Libreta == nil || b.URLContactos != api.ServiceURL(api.ApexProd, "contacts") {
		t.Fatalf("sin Contactos: no sugiere direcciones ni deja elegirlas (libreta %q)", b.URLContactos)
	}
	if b.Hub == nil || l.AlCrearEvento == nil || l.AlCompartirEnRooms == nil {
		t.Fatal("el lector no ofrece «Crear evento» ni «Compartir en Rooms»")
	}
	if b.Asistir == nil {
		t.Fatal("el redactor no lleva el asistente de Sytue AI")
	}
	if b.URLCuenta != api.ServiceURL(api.ApexProd, "id") {
		t.Fatalf("«Clientes de correo» apunta a %q", b.URLCuenta)
	}
	if m.pantalla.Menu.Importar == nil {
		t.Fatal("el lateral no lleva «Trae tu correo»")
	}
	if b.Drive != nil || b.Explorador != nil || l.AlGuardarEnDrive != nil {
		t.Fatal("el correo de la bóveda ofrece guardar o adjuntar en el Drive sin cifrar")
	}

	// Lo que sale a las otras apps sale con la sesión de la cuenta.
	if _, err := b.Contactos.Search(t.Context(), "ada", 5); err != nil {
		t.Fatalf("la búsqueda en Contactos falló: %v", err)
	}
	_, _ = b.Asistir(t.Context(), api.PeticionIA{})
	for _, servicio := range []string{"contacts", "ai"} {
		host := strings.TrimPrefix(api.ServiceURL(api.ApexProd, servicio), "https://")
		m.red.mu.Lock()
		i := slices.IndexFunc(m.red.pedidas, func(p peticion) bool { return p.host == host })
		var p peticion
		if i >= 0 {
			p = m.red.pedidas[i]
		}
		m.red.mu.Unlock()
		if i < 0 || p.token != tokenDeAda {
			t.Fatalf("%s: la petición no salió con la sesión de la cuenta (%+v, encontrada %v)", servicio, p, i >= 0)
		}
	}
}
