// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestOtraCuentaPersonalEsNuevaYNoRepiteOAuthAntesDeConfirmarla(t *testing.T) {
	for _, proveedor := range []string{"slack", "microsoft-teams", "google-chat"} {
		t.Run(proveedor, func(t *testing.T) {
			sala, _ := salaDePrueba(t, servicioConDos())
			var mu sync.Mutex
			confirmada, canales := false, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				switch r.Method + " " + r.URL.Path {
				case "GET /api/v1/external-conversations/accounts":
					cuentas := api.ExternalChatAccounts{Items: []api.ExternalChatAccount{{InstanceID: "anterior", Provider: proveedor, Name: "Anterior", Connected: true}}, Providers: []api.ExternalChatProvider{{Provider: proveedor, Available: true}}}
					if confirmada {
						cuentas.Items = append(cuentas.Items, api.ExternalChatAccount{InstanceID: "nueva", Provider: proveedor, Name: "Nueva", Connected: true})
					}
					_ = json.NewEncoder(w).Encode(cuentas)
				case "GET /api/v1/external-conversations/nueva/channels":
					canales++
					_, _ = w.Write([]byte(`{"items":[{"id":"general","name":"General"}]}`))
				default:
					t.Errorf("se consulta otra identidad: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			defer server.Close()
			sala.CuentasApps = api.NewIntegraciones(server.URL, nil, server.Client())
			altas := 0
			sala.AutorizarConversaciones = func(_ context.Context, p, instancia string) (string, error) {
				altas++
				if p != proveedor || instancia != "" {
					t.Error("añadir cuenta reautoriza la identidad anterior")
				}
				return "nueva", nil
			}
			w := test.NewWindow(sala.P.Objeto())
			t.Cleanup(w.Close)
			c := &conversacionExterna{
				sa: sala, ctx: t.Context(), lienzo: w.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), entrada: ui.NuevaAreaTexto(""), proveedor: proveedor, instancia: "anterior", paso: 1,
				cuentas: api.ExternalChatAccounts{Items: []api.ExternalChatAccount{{InstanceID: "anterior", Provider: proveedor, Name: "Anterior", Connected: true}}, Providers: []api.ExternalChatProvider{{Provider: proveedor, Available: true}}},
			}
			c.d = ui.NuevoDialogo("Conectar", c.cuerpo).Con(ui.DialogoLG, c.pie)
			c.autorizarNueva()
			if altas != 1 || c.instancia != "anterior" || c.esperada != "nueva" || c.paso != 1 || c.errorClave == "" {
				t.Fatal("se sustituye la identidad o se repite el consentimiento antes de que la cuenta sea visible")
			}
			mu.Lock()
			if canales != 0 {
				t.Error("se consultan canales antes de verificar la cuenta nueva")
			}
			confirmada = true
			mu.Unlock()
			c.cargarCuentas("")
			if altas != 1 || c.instancia != "nueva" || c.esperada != "" || c.paso != 2 || c.errorClave != "" || len(c.cuentas.Items) != 2 {
				t.Fatal("la cuenta confirmada no se adopta o pierde las identidades anteriores")
			}
			mu.Lock()
			if canales != 1 {
				t.Error("no se consultó una única vez la cuenta nueva")
			}
			mu.Unlock()
		})
	}
}

func TestMeetNoUsaElPrimerBorradorNiComparteLaURLEntreCuentas(t *testing.T) {
	c := &conversacionExterna{cuentas: api.ExternalChatAccounts{Meetings: []api.ExternalMeeting{
		{Provider: "google-meet", InstanceID: "borrador", Available: true},
		{Provider: "google-meet", InstanceID: "activa", Connected: true, Available: true},
	}}}
	c.reconciliarMeet()
	if c.cuentaMeet != "activa" {
		t.Fatal("un borrador oculta la cuenta activa")
	}
	c.cuentas.Meetings = append(c.cuentas.Meetings, api.ExternalMeeting{Provider: "google-meet", InstanceID: "segunda", Connected: true, Available: true})
	c.cuentaMeet, c.enlaceMeet = "", "https://meet.google.com/privada"
	c.reconciliarMeet()
	if c.cuentaMeet != "" || c.enlaceMeet != "" {
		t.Fatal("varias cuentas se seleccionan solas o muestran un enlace sin identidad")
	}
	c.elegirMeet("activa")
	c.enlaceMeet = "https://meet.google.com/privada"
	c.elegirMeet("segunda")
	if c.cuentaMeet != "segunda" || c.enlaceMeet != "" {
		t.Fatal("cambiar de cuenta conserva una URL privada anterior")
	}
	c.esperadaMeet = "tercera"
	c.reconciliarMeet()
	if c.cuentaMeet != "segunda" || c.esperadaMeet != "tercera" || c.errorMeet == "" {
		t.Fatal("el retorno no verificado selecciona otra cuenta")
	}
	c.cuentas.Meetings = append(c.cuentas.Meetings, api.ExternalMeeting{Provider: "google-meet", InstanceID: "tercera", Connected: true, Available: true})
	c.reconciliarMeet()
	if c.cuentaMeet != "tercera" || c.esperadaMeet != "" || c.errorMeet != "" || len(c.cuentas.Meetings) != 4 {
		t.Fatal("el retorno verificado no conserva las otras cuentas")
	}
}

func TestMeetCreaSoloConLaCuentaElegida(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	var mu sync.Mutex
	var peticiones []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/external-conversations/meeting" {
			t.Errorf("petición inesperada %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		if json.NewDecoder(r.Body).Decode(&body) != nil || body["provider"] != "google-meet" {
			t.Error("falta el proveedor de la reunión")
		}
		mu.Lock()
		peticiones = append(peticiones, body["instance_id"])
		mu.Unlock()
		_, _ = w.Write([]byte(`{"url":"https://meet.google.com/abc-defg-hij"}`))
	}))
	defer server.Close()
	sala.CuentasApps = api.NewIntegraciones(server.URL, nil, server.Client())
	w := test.NewWindow(sala.P.Objeto())
	t.Cleanup(w.Close)
	c := &conversacionExterna{
		sa: sala, ctx: t.Context(), lienzo: w.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), entrada: ui.NuevaAreaTexto(""), proveedor: "slack",
		cuentas: api.ExternalChatAccounts{Meetings: []api.ExternalMeeting{
			{Provider: "google-meet", InstanceID: "primera", Connected: true, Available: true},
			{Provider: "google-meet", InstanceID: "segunda", Connected: true, Available: true},
		}},
	}
	c.d = ui.NuevoDialogo("Meet", c.cuerpo).Con(ui.DialogoLG, c.pie)
	c.crearMeet()
	mu.Lock()
	ninguna := len(peticiones) == 0
	mu.Unlock()
	if !ninguna {
		t.Fatal("Meet crea una reunión sin elegir entre varias cuentas")
	}
	c.elegirMeet("segunda")
	c.crearMeet()
	mu.Lock()
	defer mu.Unlock()
	if len(peticiones) != 1 || peticiones[0] != "segunda" || c.enlaceMeet == "" || c.errorMeet != "" {
		t.Fatalf("la reunión usa otra identidad: %v", peticiones)
	}
}

func TestExternalHistoryRefreshRemovesDeletedMessagesWithoutLosingOlderPages(t *testing.T) {
	base := time.Date(2026, 10, 16, 10, 0, 0, 0, time.UTC)
	msg := func(id string, minute int) api.ExternalChatMessage {
		return api.ExternalChatMessage{ID: id, Text: id, CreatedAt: base.Add(time.Duration(minute) * time.Minute)}
	}
	previous := []api.ExternalChatMessage{msg("older", 1), msg("deleted", 3), msg("updated", 4)}
	current := []api.ExternalChatMessage{msg("boundary", 2), msg("updated", 4), msg("new", 5)}
	got := mezclarMensajesExternos(previous, current, false, false)
	if len(got) != 4 || got[0].ID != "older" || got[1].ID != "boundary" || got[2].ID != "updated" || got[3].ID != "new" {
		t.Fatalf("recent authoritative window: %+v", got)
	}
	got = mezclarMensajesExternos(got, []api.ExternalChatMessage{msg("oldest", 0)}, true, false)
	if len(got) != 5 || got[0].ID != "oldest" {
		t.Fatalf("older pagination lost history: %+v", got)
	}
	got = mezclarMensajesExternos(got, nil, false, false)
	if len(got) != 0 {
		t.Fatalf("empty authoritative history retained deleted text: %+v", got)
	}
}

func TestSlackThreadRefreshUsesItsAscendingWindow(t *testing.T) {
	base := time.Date(2026, 10, 16, 10, 0, 0, 0, time.UTC)
	msg := func(id string, minute int) api.ExternalChatMessage {
		return api.ExternalChatMessage{ID: id, CreatedAt: base.Add(time.Duration(minute) * time.Minute)}
	}
	got := mezclarMensajesExternos([]api.ExternalChatMessage{msg("parent", 0), msg("deleted-reply", 1), msg("later-page", 4)}, []api.ExternalChatMessage{msg("parent", 0), msg("new-reply", 2)}, false, true)
	if len(got) != 3 || got[0].ID != "parent" || got[1].ID != "new-reply" || got[2].ID != "later-page" {
		t.Fatalf("thread refreshed wrong end: %+v", got)
	}
}

func TestTeamsMeetingUncertainWriteNeverReplaysAndAccountSwitchClearsLink(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writes++
		var in map[string]any
		if json.NewDecoder(r.Body).Decode(&in) != nil || in["expected_account_id"] != "account-b" || in["instance_id"] != "second" || in["e2ee"] != true {
			t.Error("Teams wrote under the wrong account")
		}
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":{"code":"external_meeting_unknown"}}`))
	}))
	defer server.Close()
	sala.CuentasApps = api.NewIntegraciones(server.URL, nil, server.Client())
	win := test.NewWindow(sala.P.Objeto())
	t.Cleanup(win.Close)
	c := &conversacionExterna{sa: sala, ctx: t.Context(), lienzo: win.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), entrada: ui.NuevaAreaTexto(""), proveedor: "slack", proveedorMeet: "microsoft-teams", cuentas: api.ExternalChatAccounts{Meetings: []api.ExternalMeeting{
		{Provider: "microsoft-teams", InstanceID: "first", AccountID: "account-a", Connected: true, Available: true},
		{Provider: "microsoft-teams", InstanceID: "second", AccountID: "account-b", Connected: true, Available: true},
	}}}
	c.d = ui.NuevoDialogo("Teams", c.cuerpo).Con(ui.DialogoLG, c.pie)
	c.elegirMeet("first")
	c.enlaceMeet, c.envioMeet = "https://teams.microsoft.com/meet/old", "old-txn"
	c.elegirMeet("second")
	if c.enlaceMeet != "" || c.envioMeet != "" {
		t.Fatal("another account retained an old meeting")
	}
	c.crearMeet()
	c.crearMeet()
	c.elegirMeet("first")
	c.elegirMeet("second")
	c.crearMeet()
	if writes != 1 || c.enlaceMeet != "" || !c.inciertasMeet["second"] {
		t.Fatalf("uncertain POST replayed: %d", writes)
	}
	c.cambiarProveedorMeet("google-meet")
	if c.enlaceMeet != "" || c.cuentaMeet != "" {
		t.Fatal("provider change retained a protected link")
	}
}

type emisorTeamsPrueba struct {
	Servicio
	transacciones []string
	enlaces       []string
}

func (e *emisorTeamsPrueba) PostWithTxn(_ context.Context, _, enlace, txn string) (api.RoomsMessage, error) {
	e.transacciones = append(e.transacciones, txn)
	e.enlaces = append(e.enlaces, enlace)
	if len(e.transacciones) == 1 {
		return api.RoomsMessage{}, context.DeadlineExceeded
	}
	return api.RoomsMessage{}, nil
}

func TestTeamsMeetingShareRetainsEncryptedTransactionAndNeverRecreates(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	emisor := &emisorTeamsPrueba{Servicio: sala.S}
	sala.S = emisor
	win := test.NewWindow(sala.P.Objeto())
	t.Cleanup(win.Close)
	c := &conversacionExterna{sa: sala, ctx: t.Context(), lienzo: win.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), entrada: ui.NuevaAreaTexto(""), proveedor: "slack", proveedorMeet: "microsoft-teams", enlaceMeet: "https://teams.microsoft.com/meet/opaque", canalMeet: "general"}
	c.d = ui.NuevoDialogo("Teams", c.cuerpo).Con(ui.DialogoLG, c.pie)
	c.compartirMeet()
	if c.compartidoMeet || c.enlaceMeet == "" || c.envioMeet == "" {
		t.Fatal("uncertain encrypted share lost its recovery state")
	}
	c.compartirMeet()
	c.compartirMeet()
	if len(emisor.transacciones) != 2 || emisor.transacciones[0] != emisor.transacciones[1] || emisor.enlaces[0] != emisor.enlaces[1] || !c.compartidoMeet {
		t.Fatal("encrypted retry changed identity or duplicated a confirmed share")
	}
}

func TestTeamsMeetingGenerationChangeBlocksLateCreation(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	generation := "session-a"
	sala.GeneracionSesion = func() string { return generation }
	c := &conversacionExterna{sa: sala, ctx: t.Context(), generacionMeet: generation}
	guard := c.ambitoMeet()
	generation = "session-b"
	if guard() || c.vigenteMeet() {
		t.Fatal("old meeting scope accepted a new session")
	}
	c.cerrado = true
	generation = "session-a"
	if c.vigenteMeet() {
		t.Fatal("closed wizard accepted a late result")
	}
}

func TestLaPoliticaDeConversacionesExternasBloqueaOAuthYCanales(t *testing.T) {
	for _, provider := range []string{"slack", "microsoft-teams", "google-chat"} {
		for _, available := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", provider, available), func(t *testing.T) {
				sala, _ := salaDePrueba(t, servicioConDos())
				var consultas, autorizaciones atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { consultas.Add(1); _, _ = w.Write([]byte(`{"items":[]}`)) }))
				defer server.Close()
				sala.CuentasApps = api.NewIntegraciones(server.URL, nil, server.Client())
				sala.AutorizarConversaciones = func(context.Context, string, string) (string, error) { autorizaciones.Add(1); return "nueva", nil }
				w := test.NewTempWindow(t, sala.P.Objeto())
				c := &conversacionExterna{sa: sala, ctx: t.Context(), lienzo: w.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), entrada: ui.NuevaAreaTexto(""), proveedor: provider, instancia: "activa", paso: 1}
				c.d = ui.NuevoDialogo("Conectar", c.cuerpo).Con(ui.DialogoLG, c.pie)
				raw := fmt.Sprintf(`{"providers":[{"provider":%q,"available":%v,"disabled_by_org":true}],"items":[{"instance_id":"activa","provider":%q,"connected":true}]}`, provider, available, provider)
				if err := json.Unmarshal([]byte(raw), &c.cuentas); err != nil {
					t.Fatal(err)
				}
				if c.disponible() {
					t.Error("la política no prevalece sobre available")
				}
				c.autorizarNueva()
				c.avanzar()
				if autorizaciones.Load() != 0 || consultas.Load() != 0 || c.paso != 1 {
					t.Fatalf("política ignorada: OAuth=%d canales=%d paso=%d", autorizaciones.Load(), consultas.Load(), c.paso)
				}
				c.paso = 1
				contenido := c.pasoContenido()
				encontrado := false
				for _, objeto := range contenido {
					if texto, ok := objeto.(*ui.Parrafo); ok && texto.Texto == sala.P.T.T("app.disabled", nil) {
						encontrado = true
					}
				}
				if !encontrado {
					t.Error("un bloqueo de la organización se muestra como falta de configuración global")
				}
				if len(c.pie.Objects) == 0 {
					t.Fatal("el bloqueo no actualiza las acciones del asistente")
				}
				if boton, ok := c.pie.Objects[len(c.pie.Objects)-1].(*ui.Boton); !ok || !boton.Inerte {
					t.Error("continuar está habilitado para un proveedor bloqueado")
				}
			})
		}
	}
}

func TestLaIndisponibilidadGlobalDeChatNoSeConfundeConPolitica(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	w := test.NewTempWindow(t, sala.P.Objeto())
	c := &conversacionExterna{sa: sala, lienzo: w.Canvas(), proveedor: "slack", paso: 1, cuentas: api.ExternalChatAccounts{Providers: []api.ExternalChatProvider{{Provider: "slack"}}}}
	encontrado := false
	for _, objeto := range c.pasoContenido() {
		if texto, ok := objeto.(*ui.Parrafo); ok {
			if texto.Texto == sala.P.T.T("app.disabled", nil) {
				t.Error("la falta de configuración global se presenta como bloqueo")
			}
			if texto.Texto == sala.P.T.T("external.unavailable", i18n.Vars{"provider": "Slack"}) {
				encontrado = true
			}
		}
	}
	if !encontrado {
		t.Error("no se explica la falta de configuración del proveedor")
	}
}

func TestSeleccionCanalesFuturosYExclusiones(t *testing.T) {
	s := api.ExternalChannelSelection{All: true, IDs: []string{"D123"}}
	if !canalVisible(s, "C999") || canalVisible(s, "D123") {
		t.Fatal("Todos debe incluir páginas futuras salvo las exclusiones")
	}
	s.All = false
	if canalVisible(s, "C999") || !canalVisible(s, "D123") {
		t.Fatal("La selección manual solo incluye las conversaciones elegidas")
	}
}

func TestConsentirNoConfirmaLaLecturaDeConversaciones(t *testing.T) {
	c := &conversacionExterna{accesoCanales: map[string]bool{"a": false, "b": true}}
	for _, caso := range []struct {
		ids   []string
		clave string
	}{
		{nil, ""},
		{[]string{"a", "b"}, "appConnection.review"},
		{[]string{"b"}, "meet.connected"},
		{[]string{"b", "c"}, "external.linked"},
	} {
		if got := c.estadoAcceso(caso.ids); got != caso.clave {
			t.Errorf("%v: %s", caso.ids, got)
		}
	}
	c.accesoCanales["a"] = true
	if c.estadoAcceso([]string{"a", "b"}) != "meet.connected" {
		t.Error("el reintento correcto debe quitar el aviso")
	}
}

func TestNombreCuentaSinIdentificadorTecnico(t *testing.T) {
	a := api.ExternalChatAccount{Provider: "zoom", Name: "Zoom", AccountID: "cuenta-tecnica", InstanceID: "a"}
	b := a
	b.InstanceID = "b"
	c := &conversacionExterna{}
	c.cuentas.Items = []api.ExternalChatAccount{a}
	if etiqueta := c.nombreCuentaExterna(a); etiqueta != "Zoom" {
		t.Fatalf("cuenta única %q", etiqueta)
	}
	c.cuentas.Items = append(c.cuentas.Items, b)
	if c.nombreCuentaExterna(a) != "Zoom · 1" || c.nombreCuentaExterna(b) != "Zoom · 2" {
		t.Fatal("cuentas indistinguibles")
	}
	b.WorkspaceName = "Equipo"
	c.cuentas.Items[1] = b
	if c.nombreCuentaExterna(b) != "Zoom · Equipo" {
		t.Fatal("falta el nombre del equipo")
	}
}

func TestNoSeDesconectaUnaCuentaSinConsentimiento(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	w := test.NewWindow(sala.P.Objeto())
	t.Cleanup(w.Close)
	const teams = "microsoft-teams"
	c := &conversacionExterna{sa: sala, ctx: t.Context(), lienzo: w.Canvas(), proveedor: teams, proveedorMeet: teams, instancia: "draft", cuentaMeet: "draft", paso: 1}
	c.cuentas.Providers = []api.ExternalChatProvider{{Provider: teams, Available: true}}
	sinCuentas := len(c.pasoCuentas())
	c.cuentas.Items = []api.ExternalChatAccount{{InstanceID: "draft", Provider: teams, PendingConsent: true}}
	c.cuentas.Meetings = []api.ExternalMeeting{{InstanceID: "draft", Provider: teams, PendingConsent: true, Available: true}}
	if len(c.pasoCuentas()) != sinCuentas {
		t.Fatal("un intento rechazado ofrece seleccionar, añadir o desconectar una cuenta")
	}
	if cards, enabled, has := c.tarjetasMeet(); !enabled || has || len(cards) != 0 || c.meetElegida() != nil {
		t.Fatal("se ofrece elegir una reunión con autorización pendiente")
	}
	c.cuentas.Items[0].PendingConsent = false
	c.cuentas.Items[0].Connected = true
	c.cuentas.Meetings[0].PendingConsent = false
	if len(c.pasoCuentas()) <= sinCuentas || !c.ampliaChatMeet(c.meetElegida()) {
		t.Fatal("se perdió una cuenta que puede ampliar el consentimiento")
	}
}

func TestElegirCuentaNoAbreOtraAutorizacion(t *testing.T) {
	sala, _ := salaDePrueba(t, servicioConDos())
	w := test.NewWindow(sala.P.Objeto())
	t.Cleanup(w.Close)
	var altas atomic.Int32
	sala.AutorizarConversaciones = func(_ context.Context, _, _ string) (string, error) {
		altas.Add(1)
		return "", api.ErrOAuthDenied
	}
	c := &conversacionExterna{
		sa: sala, ctx: t.Context(), lienzo: w.Canvas(), cuerpo: container.NewStack(), pie: container.NewStack(), proveedor: "slack", paso: 1,
		cuentas: api.ExternalChatAccounts{
			Providers: []api.ExternalChatProvider{{Provider: "slack", Available: true}},
			Items: []api.ExternalChatAccount{
				{InstanceID: "a", Provider: "slack", Connected: true},
				{InstanceID: "b", Provider: "slack", Connected: true},
				{InstanceID: "otro", Provider: "zoom", Connected: true},
				{InstanceID: "borrador", Provider: "slack", PendingConsent: true},
			},
		},
	}
	c.d = ui.NuevoDialogo("Conectar", c.cuerpo).Con(ui.DialogoLG, c.pie)
	inactivo := func() bool {
		acciones := c.accionesPaso()
		return acciones[len(acciones)-1].(*ui.Boton).Inerte
	}
	if !inactivo() || c.requiereConsentimiento() {
		t.Error("continuar sin escoger cuenta ofrece abrir otra autorización")
	}
	c.avanzar()
	if altas.Load() != 0 {
		t.Fatal("se inició OAuth sin elegir añadir cuenta")
	}
	c.instancia = "b"
	if inactivo() || c.requiereConsentimiento() {
		t.Fatal("no se puede usar la cuenta elegida")
	}
	c.instancia = ""
	c.cuentas.Items = c.cuentas.Items[2:]
	if inactivo() || !c.requiereConsentimiento() {
		t.Fatal("otra app o un borrador impide el primer consentimiento")
	}
	c.cuentas.Items = append(c.cuentas.Items, api.ExternalChatAccount{Provider: "slack", InstanceID: "renovar"})
	c.elegirConversaciones("slack", nil)
	if c.instancia != "renovar" || inactivo() || !c.requiereConsentimiento() {
		t.Fatal("debe reutilizarse la única cuenta que necesita permisos")
	}
}
