// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var (
	personaA = auth.IdentitySnapshot{Issuer: "https://id", Client: "contacts", Subject: "persona-a", Organization: "acme"}
	personaB = auth.IdentitySnapshot{Issuer: "https://id", Client: "contacts", Subject: "persona-b", Organization: "acme"}
)

type bancoRegistros struct {
	t         *testing.T
	host      *registros
	sinSesion fyne.CanvasObject
	ui        chan func()
	owner     auth.IdentitySnapshot
	inside    bool
	modos     map[string]string
	fallo     error
	mu        sync.Mutex
	pedidos   []storage.Scope
	montajes  []*CuentaAPI
	soltadas  int
	apiVista  fyne.CanvasObject
}

func nuevoBancoRegistros(t *testing.T) *bancoRegistros {
	t.Helper()
	fynetest.NewTempApp(t)
	b := &bancoRegistros{t: t, ui: make(chan func(), 8), owner: personaA, inside: true, modos: map[string]string{}, apiVista: widget.NewLabel("api")}
	b.sinSesion = widget.NewLabel("sin sesión")
	b.host = &registros{
		product:   "contacts",
		translate: func(k string) string { return k },
		identity:  func() (auth.IdentitySnapshot, bool) { return b.owner, b.inside },
		session:   func(auth.IdentitySnapshot) api.Session { return nil },
		modo: func(_ context.Context, _ api.Session, scope storage.Scope) (string, error) {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.pedidos = append(b.pedidos, scope)
			if b.fallo != nil {
				return "", b.fallo
			}
			return b.modos[scope.Subject], nil
		},
		montar: func(c Cuenta) (ApplicationView, error) {
			cuenta, _ := c.(*CuentaAPI)
			b.montajes = append(b.montajes, cuenta)
			return ApplicationView{Object: b.apiVista, Detach: func() { b.soltadas++ }}, nil
		},
		dispatch:  func(f func()) { b.ui <- f },
		slot:      container.NewStack(),
		sinSesion: func() fyne.CanvasObject { return b.sinSesion },
	}
	return b
}

// esperar corre en el «hilo de la interfaz» la vuelta de leer el modo.
func (b *bancoRegistros) esperar() {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(5 * time.Second):
		b.t.Fatal("la decisión no volvió")
	}
}

func (b *bancoRegistros) enseña() fyne.CanvasObject {
	if len(b.host.slot.Objects) != 1 {
		b.t.Fatalf("la app enseña %d objetos", len(b.host.slot.Objects))
	}
	return b.host.slot.Objects[0]
}

// retenida es lo que dice la fuente retenida que enseña la app, o "" si enseña otra cosa.
func (b *bancoRegistros) retenida() string {
	b.t.Helper()
	pila, ok := b.enseña().(*fyne.Container)
	if !ok || len(pila.Objects) != 1 {
		return ""
	}
	if v, ok := pila.Objects[0].(*ui.Desbloqueo); ok {
		return v.Descripcion
	}
	return ""
}

// Una cuenta en `legacy` va por la API, como la web.
func TestRegistrosLegacyVaPorLaAPI(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = FuenteLegacy
	b.host.adoptar()
	b.esperar()
	if len(b.montajes) != 1 || b.enseña() != b.apiVista {
		t.Fatalf("montajes %d; enseña %v", len(b.montajes), b.enseña())
	}
	want := storage.Scope{Tenant: "acme", Subject: "persona-a", Product: "contacts"}
	if len(b.pedidos) != 1 || b.pedidos[0] != want || b.montajes[0].PrivateStorageScope() != want {
		t.Fatalf("ámbito %v", b.pedidos)
	}
	if err := b.montajes[0].Check(context.Background()); err != nil {
		t.Fatalf("la cuenta de la vista no vale: %v", err)
	}
}

// Una fuente que ya no está en `legacy` (sus datos se copiaron a Matrix) no monta la
// API, que el servidor no deja escribir, ni Matrix, que las apps ya no usan: enseña la
// fuente retenida. Sin Soltar, la vista dice dónde se suelta; con la fuente a medio
// construir, que todavía no se puede.
//
// VISTO EN ROJO (2026-12-06) con la rama de Matrix de antes (destinoMatrix y la app de
// Matrix en el hueco): «frozen: la app enseña "" en vez de la fuente retenida».
func TestRegistrosFueraDeLegacyEnseñaLaFuenteRetenida(t *testing.T) {
	soltar := func(context.Context, api.Session, storage.Scope) error { return nil }
	for _, c := range []struct {
		modo   string
		soltar SoltarFuente
		dice   string
	}{
		{"frozen", soltar, "vault.retiredBody vault.releaseSignIn"},
		{"private", soltar, "vault.retiredBody vault.releaseSignIn"},
		{"building", soltar, "vault.releaseBuilding"},
		{"frozen", nil, "vault.releaseElsewhere"},
	} {
		b := nuevoBancoRegistros(t)
		b.modos["persona-a"] = c.modo
		b.host.devolver = c.soltar
		b.host.adoptar()
		b.esperar()
		if len(b.montajes) != 0 {
			t.Fatalf("%s: montó la API", c.modo)
		}
		if dice := b.retenida(); dice != c.dice {
			t.Fatalf("%s: la app enseña %q en vez de la fuente retenida", c.modo, dice)
		}
	}
}

// Cambiar de cuenta suelta la vista de la API, su cuenta deja de valer y se vuelve
// a decidir para la nueva; mientras tanto Matrix no arranca.
func TestRegistrosOtraCuentaSueltaLaVistaYVuelveADecidir(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = FuenteLegacy
	b.modos["persona-b"] = "private"
	b.host.adoptar()
	b.esperar()
	vieja := b.montajes[0]
	b.owner = personaB
	b.host.adoptar()
	if b.soltadas != 1 {
		t.Fatalf("la vista de la cuenta anterior no se soltó (%d)", b.soltadas)
	}
	if err := vieja.Check(context.Background()); err == nil {
		t.Fatal("la cuenta de la vista anterior sigue valiendo")
	}
	b.esperar()
	if b.retenida() == "" {
		t.Fatal("la cuenta nueva, migrada, no enseña la fuente retenida")
	}
	// Refrescar el token (misma cuenta) no vuelve a decidir.
	b.host.adoptar()
	if len(b.pedidos) != 2 {
		t.Fatalf("pedidos %d", len(b.pedidos))
	}
}

// Una respuesta que llega tarde, de la cuenta anterior, no monta nada.
func TestRegistrosRespuestaDeOtraCuentaSeDescarta(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = FuenteLegacy
	b.modos["persona-b"] = FuenteLegacy
	b.host.adoptar()
	b.owner = personaB
	b.host.adoptar()
	// Las dos vueltas, en el orden en que lleguen.
	b.esperar()
	b.esperar()
	if len(b.montajes) != 1 || b.montajes[0].PrivateStorageScope().Subject != "persona-b" {
		t.Fatalf("montajes %d", len(b.montajes))
	}
}

// Sin poder leer el modo no se elige nada: ni la API ni la fuente retenida, y se puede
// reintentar.
func TestRegistrosSinModoNoEligeNada(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.fallo = errors.New("sin red")
	b.host.adoptar()
	b.esperar()
	if len(b.montajes) != 0 || b.retenida() == "vault.releaseElsewhere" {
		t.Fatal("eligió destino sin saber el modo")
	}
	b.fallo = nil
	b.modos["persona-a"] = FuenteLegacy
	b.host.decidir()
	b.esperar()
	if len(b.montajes) != 1 {
		t.Fatal("reintentar no montó la API")
	}
}

// Los atajos (en el Hub, «Mi cuenta» y «Tus datos») van con la fuente retenida y con
// el fallo de leer su modo, que tapan la vista entera de la app; con la vista de la API
// no hacen falta, porque esa ya los tiene.
//
// VISTO EN ROJO (2026-12-07), sin pasarlos en decidido: «frozen: la fuente retenida no
// lleva el atajo»; sin pasarlos en fallar: «el fallo no lleva el atajo».
func TestRegistrosRetenidaYFalloLlevanLosAtajos(t *testing.T) {
	for _, c := range []struct {
		modo  string
		fallo error
		lleva bool
		que   string
	}{
		{"frozen", nil, true, "frozen: la fuente retenida no lleva el atajo"},
		{"building", nil, true, "building: la fuente retenida no lleva el atajo"},
		{"", errors.New("sin red"), true, "el fallo no lleva el atajo"},
		{FuenteLegacy, nil, false, "la vista de la API lleva el atajo"},
	} {
		b := nuevoBancoRegistros(t)
		abiertos := 0
		b.host.atajos = []AtajoRetenida{{Etiqueta: "Tus datos", Abrir: func() { abiertos++ }}}
		b.modos["persona-a"], b.fallo = c.modo, c.fallo
		b.host.adoptar()
		b.esperar()
		atajo := atajoEn(b.enseña(), "Tus datos")
		if (atajo != nil) != c.lleva {
			t.Fatal(c.que)
		}
		if atajo == nil {
			continue
		}
		fynetest.Tap(atajo)
		if abiertos != 1 || len(b.montajes) != 0 {
			t.Fatalf("%s: el atajo abrió %d veces o montó la API", c.modo, abiertos)
		}
	}
	// El fallo sigue dejando reintentar, con el atajo debajo.
	b := nuevoBancoRegistros(t)
	b.host.atajos = []AtajoRetenida{{Etiqueta: "Tus datos", Abrir: func() {}}}
	b.fallo = errors.New("sin red")
	b.host.adoptar()
	b.esperar()
	if atajoEn(b.enseña(), "action.retry") == nil {
		t.Fatal("con el atajo, el fallo ya no deja reintentar")
	}
}

// La app los recibe en su configuración y los enseña con la fuente retenida.
//
// VISTO EN ROJO (2026-12-07), sin copiarlos de la configuración: «la fuente retenida
// de la app no lleva el atajo de su configuración».
func TestAplicacionRegistrosPasaLosAtajosDeSuConfiguracion(t *testing.T) {
	s := suiteConCuenta(t)
	app, err := NuevaAplicacionRegistros(AplicacionRegistrosConfig[*MailApplicationRepository]{
		Matrix: PrivateApplicationConfig[*MailApplicationRepository]{Suite: s, Product: "hub", Translate: func(k string) string { return k }},
		Modo:   (&modoDePrueba{modo: "frozen"}).leer,
		API:    func(Cuenta) (ApplicationView, error) { return ApplicationView{Object: widget.NewLabel("api")}, nil },
		Atajos: []AtajoRetenida{{Etiqueta: "Tus datos", Abrir: func() {}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fyne.DoAndWait(app.Close) })
	fyne.DoAndWait(app.Start)
	hastaQue(t, "una fuente congelada no enseña la fuente retenida", func() bool { return enseñaRetenida(app) })
	fyne.DoAndWait(func() {
		if atajoEn(app.Objeto(), "Tus datos") == nil {
			t.Error("la fuente retenida de la app no lleva el atajo de su configuración")
		}
	})
}

// Fuera de la sesión no se pregunta nada: la app enseña su página de «Iniciar sesión»,
// que ya no es la de Matrix.
//
// VISTO EN ROJO (2026-12-06) enseñando otra vista sin sesión, como la de Matrix de
// antes: «preguntó el modo sin sesión, o no enseña la página de iniciar sesión».
func TestRegistrosFueraNoPregunta(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.inside = false
	b.host.adoptar()
	if len(b.pedidos) != 0 || b.enseña() != b.sinSesion {
		t.Fatal("preguntó el modo sin sesión, o no enseña la página de iniciar sesión")
	}
}

type sesionFalsa struct {
	actual     auth.IdentitySnapshot
	tokens     int
	invalidada int
}

func (s *sesionFalsa) AccessToken(context.Context) (string, error) { s.tokens++; return "t", nil }
func (s *sesionFalsa) Invalidate(string)                           { s.invalidada++ }
func (s *sesionFalsa) SnapshotIdentity() auth.IdentitySnapshot     { return s.actual }

// La sesión de una vista no da el token de otra cuenta.
func TestSesionDeCuentaNoDaElTokenDeOtra(t *testing.T) {
	falsa := &sesionFalsa{actual: personaA}
	s := sesionDeCuenta{session: falsa, owner: personaA, capturar: func(ctx context.Context) (context.Context, auth.IdentitySnapshot) { return ctx, falsa.actual }}
	if _, err := s.AccessToken(context.Background()); err != nil || falsa.tokens != 1 {
		t.Fatalf("la dueña no obtiene su token: %v", err)
	}
	falsa.actual = personaB
	if _, err := s.AccessToken(context.Background()); !errors.Is(err, auth.ErrAuthorizationChanged) || falsa.tokens != 1 {
		t.Fatalf("dio el token de otra cuenta: %v", err)
	}
	s.Invalidate("x")
	if falsa.invalidada != 0 {
		t.Fatal("invalidó la sesión de otra cuenta")
	}
}

// Con la sesión real de la suite: la vista de alice no recibe el token de bob.
func TestSesionDeCuentaRealSigueALaDueña(t *testing.T) {
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	alice := session.SnapshotIdentity()
	cuenta := nuevaSesionDeCuenta(session, alice)
	if token, err := cuenta.AccessToken(t.Context()); err != nil || token != "synthetic-factory-access" {
		t.Fatalf("la dueña no obtiene su token: %q %v", token, err)
	}
	session.Adoptar(factoryTokens("bob"))
	if _, err := cuenta.AccessToken(t.Context()); !errors.Is(err, auth.ErrAuthorizationChanged) {
		t.Fatalf("dio el token de bob a la vista de alice: %v", err)
	}
}

// Salir y volver a entrar con la misma cuenta (A→fuera→A) no revive la vista vieja.
func TestRegistrosVolverAEntrarNoReviveLaVistaVieja(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = FuenteLegacy
	b.host.adoptar()
	b.esperar()
	vieja := b.montajes[0]
	b.inside = false
	b.host.adoptar()
	b.inside = true
	b.host.adoptar()
	b.esperar()
	if err := vieja.Check(context.Background()); err == nil {
		t.Fatal("la vista de antes de salir sigue valiendo")
	}
	if len(b.montajes) != 2 || b.montajes[1].Check(context.Background()) != nil {
		t.Fatal("la vista nueva no se montó")
	}
}

// «Soltar la fuente» desde la fuente retenida: solo para la cuenta que la enseña, con
// una reidentificación si el servicio la pide y para la MISMA cuenta y la MISMA época
// (las dos peticiones llevan la pulsación de epocaVista); después la cuenta pasa a la API.
func TestRegistrosSoltarLaFuenteVuelveALaAPI(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "frozen"
	var llamadas []storage.Scope
	var vistas []*epocaVista
	respuestas := []error{api.ErrReautenticacion, nil}
	b.host.devolver = func(ctx context.Context, _ api.Session, scope storage.Scope) error {
		llamadas = append(llamadas, scope)
		vistas = append(vistas, epocaVistaDe(ctx))
		err := respuestas[0]
		respuestas = respuestas[1:]
		if err == nil {
			b.mu.Lock()
			b.modos["persona-a"] = FuenteLegacy
			b.mu.Unlock()
		}
		return err
	}
	reidentificaciones := 0
	b.host.reidentificar = func(context.Context) error { reidentificaciones++; return nil }
	b.host.adoptar()
	b.esperar()
	if b.retenida() == "" {
		t.Fatal("una fuente congelada no enseña la fuente retenida")
	}
	if err := b.host.soltarFuente(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := storage.Scope{Tenant: "acme", Subject: "persona-a", Product: "contacts"}
	if reidentificaciones != 1 || len(llamadas) != 2 || llamadas[1] != want {
		t.Fatalf("reidentificaciones %d, llamadas %v", reidentificaciones, llamadas)
	}
	if vistas[0] != vistas[1] {
		t.Fatal("tras identificarse otra vez, la petición no lleva la época de la primera")
	}
	b.esperar() // soltada
	b.esperar() // el modo nuevo
	if len(b.montajes) != 1 || b.enseña() != b.apiVista {
		t.Fatalf("montajes %d", len(b.montajes))
	}
	// Ya por la API: no hay nada que soltar.
	if err := b.host.soltarFuente(context.Background()); !errors.Is(err, auth.ErrAuthorizationChanged) || len(llamadas) != 2 {
		t.Fatal("soltó una cuenta que no enseña la fuente retenida", err)
	}
}

// Si la fuente ya no está en la época que se pulsó (api.ErrFuenteCambiada), no se soltó
// nada y no se repite: repetir soltaba la época de ahora, que nadie había visto, y lo
// escrito en ella se perdía. Se vuelve a mirar: la vista retenida se monta otra vez, con
// la casilla sin marcar.
//
// VISTO EN ROJO (2026-12-06): repitiendo tras ErrFuenteCambiada, «soltó 2 veces tras
// cambiar la época (<nil>)».
func TestRegistrosSoltarConLaEpocaCambiadaVuelveAMirar(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "private"
	llamadas := 0
	b.host.devolver = func(context.Context, api.Session, storage.Scope) error {
		llamadas++
		if llamadas == 1 {
			return api.ErrFuenteCambiada
		}
		return nil
	}
	b.host.adoptar()
	b.esperar()
	antes := b.enseña()
	if err := b.host.soltarFuente(context.Background()); err != nil || llamadas != 1 {
		t.Fatalf("soltó %d veces tras cambiar la época (%v)", llamadas, err)
	}
	b.esperar() // volver a mirar
	b.esperar() // el modo de ahora
	if b.retenida() == "" || b.enseña() == antes || len(b.montajes) != 0 {
		t.Fatal("no volvió a enseñar la fuente retenida de ahora")
	}
}

// Si una fusión tiene cerrada la organización (api.ErrFusionEnCurso), no se soltó nada
// y no se repite: la fusión puede durar, y soltar es algo que la persona confirma. El
// error vuelve tal cual a la vista de la fuente retenida, que dice vault.releaseMerging
// (TestFuenteRetenidaDuranteUnaFusionLoDiceSinError), y la vista no se cambia: tratarlo
// como ErrFuenteCambiada la montaba otra vez, con la casilla sin marcar y sin aviso.
//
// VISTO EN ROJO (2026-12-13) tratándola como la época cambiada: «error <nil>, quería
// api: se está fusionando la organización (1 peticiones)».
func TestRegistrosSoltarDuranteUnaFusionNoRepiteNiVuelveAMirar(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "frozen"
	llamadas := 0
	b.host.devolver = func(context.Context, api.Session, storage.Scope) error {
		llamadas++
		if llamadas == 1 {
			return api.ErrFusionEnCurso
		}
		return nil
	}
	b.host.reidentificar = func(context.Context) error {
		t.Fatal("una fusión no se arregla identificándose otra vez")
		return nil
	}
	b.host.adoptar()
	b.esperar()
	antes := b.enseña()
	if err := b.host.soltarFuente(context.Background()); !errors.Is(err, api.ErrFusionEnCurso) || llamadas != 1 {
		t.Fatalf("error %v, quería %v (%d peticiones)", err, api.ErrFusionEnCurso, llamadas)
	}
	b.sinDecision("volvió a mirar o soltó durante la fusión")
	if b.enseña() != antes {
		t.Fatal("la vista de la fuente retenida cambió durante la fusión")
	}
}

// La época que suelta SoltarEn la fija la primera petición de la pulsación. Si el
// servicio pide identificarse otra vez y, mientras tanto, otro dispositivo soltó esa época
// y empezó otra, la segunda petición no suelta la nueva: ErrFuenteCambiada sin pedir nada.
//
// VISTO EN ROJO (2026-12-06): leyendo la época en cada petición, «tras identificarse
// soltó la época [6ba7b810-9dad-41d1-80b4-00c04fd430c8], y la vista era
// 12345678-1234-4234-8234-123456789abc (<nil>)».
func TestSoltarEnRepiteLaEpocaDeLaPulsacion(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "persona-a", Product: "contacts"}
	const vista = "12345678-1234-4234-8234-123456789abc"
	var (
		mu       sync.Mutex
		epoca    = vista
		pedidas  []string
		reautent = true
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/private-storage/migration":
			empezo := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
			_ = json.NewEncoder(w).Encode(storage.LegacyMigrationState{Scope: scope, Mode: "frozen", Epoch: epoca, StartedAt: &empezo})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/private-storage/migration/release":
			var body struct {
				Epoch string `json:"epoch"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if reautent {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":{"code":"insufficient_user_authentication"}}`))
				return
			}
			pedidas = append(pedidas, body.Epoch)
			_, _ = w.Write([]byte(`{"mode":"legacy"}`))
		default:
			t.Errorf("petición %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()
	soltar := SoltarEn(server.URL)
	ctx := conEpocaVista(t.Context())
	if err := soltar(ctx, nil, scope); !errors.Is(err, api.ErrReautenticacion) {
		t.Fatal("sin reautenticación:", err)
	}
	// Mientras se identifica: otro dispositivo soltó esa época y empezó otra.
	mu.Lock()
	epoca, reautent = "6ba7b810-9dad-41d1-80b4-00c04fd430c8", false
	mu.Unlock()
	err := soltar(ctx, nil, scope)
	mu.Lock()
	defer mu.Unlock()
	if !errors.Is(err, api.ErrFuenteCambiada) || len(pedidas) != 0 {
		t.Fatalf("tras identificarse soltó la época %v, y la vista era %s (%v)", pedidas, vista, err)
	}
}

// Si al volver de Sytue ID la cuenta es otra, no se suelta nada de nadie.
func TestRegistrosSoltarLaFuenteNoCruzaDeCuenta(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "frozen"
	llamadas := 0
	b.host.devolver = func(context.Context, api.Session, storage.Scope) error {
		llamadas++
		return api.ErrReautenticacion
	}
	b.host.reidentificar = func(context.Context) error { b.owner = personaB; return nil }
	b.host.adoptar()
	b.esperar()
	if err := b.host.soltarFuente(context.Background()); !errors.Is(err, auth.ErrAuthorizationChanged) || llamadas != 1 {
		t.Fatalf("err %v, llamadas %d", err, llamadas)
	}
	if len(b.ui) != 0 || len(b.pedidos) != 1 {
		t.Fatal("volvió a decidir sin haber soltado la fuente")
	}
}

// sinDecision falla si, en un rato, la app vuelve con otra decisión.
func (b *bancoRegistros) sinDecision(que string) {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
		b.t.Fatal(que)
	case <-time.After(100 * time.Millisecond):
	}
}

// Volver a mirar ya montó la API (la fuente se soltó a la vez en otro sitio, o el aviso
// de otra app llegó antes): la vuelta del propio Soltar no la desmonta ni monta otra
// encima, que se quedaría sin soltar.
//
// VISTO EN ROJO (2026-12-06): «después de soltar, la vista de la API se cambió por
// otra».
func TestRegistrosSoltadaConLaAPIYaMontadaNoMontaOtra(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "frozen"
	b.host.adoptar()
	b.esperar()
	b.mu.Lock()
	b.modos["persona-a"] = FuenteLegacy
	b.mu.Unlock()
	b.host.revisar()
	b.esperar()
	if len(b.montajes) != 1 || b.enseña() != b.apiVista {
		t.Fatalf("volver a mirar no montó la API (%d)", len(b.montajes))
	}
	b.host.soltada(personaA)
	if b.enseña() != b.apiVista {
		t.Fatal("después de soltar, la vista de la API se cambió por otra")
	}
	b.sinDecision("después de soltar se volvió a decidir con la API montada")
}

// Dos lecturas del modo que se cruzan montan UNA vista: «Reintentar» pulsado dos veces
// antes de que se pinte la de cargar.
//
// VISTO EN ROJO (2026-12-06) sin comparar la ronda en decidido: «2 vistas montadas por
// dos decisiones».
func TestRegistrosDosLecturasCruzadasMontanUnaVista(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.fallo = errors.New("sin red")
	b.host.adoptar()
	b.esperar()
	b.mu.Lock()
	b.fallo = nil
	b.modos["persona-a"] = FuenteLegacy
	b.mu.Unlock()
	b.host.decidir()
	b.host.decidir()
	b.esperar()
	b.esperar()
	if len(b.montajes) != 1 {
		t.Fatalf("%d vistas montadas por dos decisiones", len(b.montajes))
	}
}

// Volver a mirar con una decisión en marcha no monta otra vista: vale la última.
//
// VISTO EN ROJO (2026-12-06) sin comparar la ronda en la vuelta de revisar: «2 vistas
// montadas al volver a mirar con una decisión en marcha».
func TestRegistrosVolverAMirarConUnaDecisionEnMarcha(t *testing.T) {
	b := nuevoBancoRegistros(t)
	b.modos["persona-a"] = "frozen"
	b.host.adoptar()
	b.esperar()
	b.mu.Lock()
	b.modos["persona-a"] = FuenteLegacy
	b.mu.Unlock()
	b.host.revisar()
	b.host.decidir()
	b.esperar()
	b.esperar()
	if len(b.montajes) != 1 {
		t.Fatalf("%d vistas montadas al volver a mirar con una decisión en marcha", len(b.montajes))
	}
}

// modoDePrueba es el servidor de la prueba con la suite de verdad: el modo de la fuente
// de la cuenta, que cambia cuando alguien la suelta.
type modoDePrueba struct {
	mu       sync.Mutex
	modo     string
	lecturas int
}

func (m *modoDePrueba) leer(context.Context, api.Session, storage.Scope) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lecturas++
	return m.modo, nil
}

func (m *modoDePrueba) leidas() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lecturas
}

func (m *modoDePrueba) poner(modo string) {
	m.mu.Lock()
	m.modo = modo
	m.mu.Unlock()
}

// suiteConCuenta es la suite de verdad con alice dentro: lo que se prueba es lo que la
// app engancha a la suite, no solo el anfitrión suelto.
func suiteConCuenta(t *testing.T) *sesion.Suite {
	t.Helper()
	home := t.TempDir()
	// La bóveda puede estar acabando de guardar su espejo cuando la prueba ya la ha cerrado, y
	// t.TempDir borra una sola vez: «directory not empty», de vez en cuando.
	t.Cleanup(func() {
		for range 100 {
			if os.RemoveAll(home) == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("APPDATA", home)
	keyring.MockInit()
	a := appDeOne{fynetest.NewApp()}
	t.Cleanup(a.Quit)
	s := sesion.Abrir(a, "sytue.eu")
	tokens := auth.Tokens{Issuer: s.URL("id"), Cliente: auth.ClientID, Access: "tok", Refresh: "r", Subject: "alice", Organizacion: "acme", Expiry: time.Now().Add(time.Hour)}
	if err := s.Sesion.AdoptarCon(t.Context(), tokens); err != nil || !s.Estado().Dentro() {
		t.Fatalf("alice no está dentro: %v", err)
	}
	return s
}

// registrosDePrueba monta una app de registros de `producto` sobre la suite; su vista de
// la API es `vista`.
func registrosDePrueba(t *testing.T, s *sesion.Suite, producto string, modo *modoDePrueba, soltar SoltarFuente, vista fyne.CanvasObject) *AplicacionRegistros[*MailApplicationRepository] {
	t.Helper()
	app, err := NuevaAplicacionRegistros(AplicacionRegistrosConfig[*MailApplicationRepository]{
		Matrix: PrivateApplicationConfig[*MailApplicationRepository]{Suite: s, Product: producto, Translate: func(k string) string { return k }},
		Modo:   modo.leer,
		API:    func(Cuenta) (ApplicationView, error) { return ApplicationView{Object: vista}, nil },
		Soltar: soltar,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fyne.DoAndWait(app.Close) })
	return app
}

// hastaQue espera, corriendo lo que la app dejó para el hilo de la interfaz, a que se
// cumpla `cond`.
func hastaQue(t *testing.T, que string, cond func() bool) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for {
		var ok bool
		fyne.DoAndWait(func() { ok = cond() })
		if ok {
			return
		}
		if time.Now().After(limite) {
			t.Fatal(que)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// enseñaRetenida dice si la app enseña la fuente retenida.
func enseñaRetenida(app interface{ Objeto() fyne.CanvasObject }) bool {
	pila, ok := app.Objeto().(*fyne.Container)
	if !ok || len(pila.Objects) != 1 {
		return false
	}
	raiz, ok := pila.Objects[0].(*fyne.Container)
	if !ok || len(raiz.Objects) != 1 {
		return false
	}
	_, ok = raiz.Objects[0].(*ui.Desbloqueo)
	return ok
}

func enseñaVista(app interface{ Objeto() fyne.CanvasObject }, vista fyne.CanvasObject) bool {
	pila, ok := app.Objeto().(*fyne.Container)
	return ok && len(pila.Objects) == 1 && pila.Objects[0] == vista
}

// Quien suelta la fuente en la web o en otro dispositivo y vuelve a la app la encuentra
// por la API, sin cerrarla del todo: One se queda semanas en la bandeja con su agenda
// vacía, y una fuente retenida sin Soltar no tenía ningún botón. Mientras la fuente siga
// retenida, volver no cambia la vista (la casilla sigue como estaba).
//
// VISTO EN ROJO (2026-12-06): «tras volver a la app sigue la fuente retenida».
func TestRegistrosVolverALaAppMiraOtraVezLaFuente(t *testing.T) {
	s := suiteConCuenta(t)
	modo := &modoDePrueba{modo: "frozen"}
	vista := widget.NewLabel("api")
	app := registrosDePrueba(t, s, "contacts", modo, nil, vista)
	fyne.DoAndWait(app.Start)
	hastaQue(t, "una fuente congelada no enseña la fuente retenida", func() bool { return enseñaRetenida(app) })
	var retenida fyne.CanvasObject
	fyne.DoAndWait(func() { retenida = app.Objeto().(*fyne.Container).Objects[0] })

	fyne.DoAndWait(func() { s.ProbarPrimerPlano(true) })
	// Hasta que la vuelta de esa lectura haya pasado por el hilo de la interfaz.
	hastaQue(t, "volver a la app no volvió a leer el modo", func() bool { return modo.leidas() == 2 && !app.host.revisando })
	fyne.DoAndWait(func() {
		if app.Objeto().(*fyne.Container).Objects[0] != retenida {
			t.Error("la vista cambió con la fuente aún retenida")
		}
	})

	modo.poner(FuenteLegacy)
	fyne.DoAndWait(func() { s.ProbarPrimerPlano(true) })
	hastaQue(t, "tras volver a la app sigue la fuente retenida", func() bool { return enseñaVista(app, vista) })
}

// Soltar la fuente en una app avisa a las demás de ese producto en el mismo proceso: en
// Sytue One, la agenda del Hub y la libreta de Mail no tienen Soltar ni se ven, y al
// cambiar de sección no se vuelve a la app.
//
// VISTO EN ROJO (2026-12-06): «la otra vista de la misma cuenta sigue en la fuente
// retenida».
func TestRegistrosSoltarAvisaALasDelMismoProducto(t *testing.T) {
	s := suiteConCuenta(t)
	modo := &modoDePrueba{modo: "frozen"}
	soltar := func(context.Context, api.Session, storage.Scope) error { modo.poner(FuenteLegacy); return nil }
	propia, otra := widget.NewLabel("contacts"), widget.NewLabel("libreta")
	contactos := registrosDePrueba(t, s, "contacts", modo, soltar, propia)
	libreta := registrosDePrueba(t, s, "contacts", modo, nil, otra)
	ajena := &modoDePrueba{modo: "frozen"}
	notas := registrosDePrueba(t, s, "notes", ajena, nil, widget.NewLabel("notes"))
	fyne.DoAndWait(func() { contactos.Start(); libreta.Start(); notas.Start() })
	hastaQue(t, "las fuentes congeladas no enseñan la fuente retenida", func() bool {
		return enseñaRetenida(contactos) && enseñaRetenida(libreta) && enseñaRetenida(notas)
	})
	// Notes ya está en legacy en el servidor: si el aviso le llegara, lo montaría.
	ajena.poner(FuenteLegacy)
	if err := contactos.host.soltarFuente(t.Context()); err != nil {
		t.Fatal(err)
	}
	hastaQue(t, "la app que soltó no pasa a la API", func() bool { return enseñaVista(contactos, propia) })
	hastaQue(t, "la otra vista de la misma cuenta sigue en la fuente retenida", func() bool { return enseñaVista(libreta, otra) })
	fyne.DoAndWait(func() {})
	if n := ajena.leidas(); n != 1 || !enseñaRetenida(notas) {
		t.Fatalf("soltar Contacts hizo mirar otra vez a Notes (%d lecturas)", n)
	}
}

// La cuenta de Rooms vale mientras siga la misma persona dentro: ni sin sesión ni tras
// entrar otra da nada.
func TestCuentaDeAhoraEsDeQuienEstaDentro(t *testing.T) {
	s := suiteConCuenta(t)
	cuenta, err := CuentaDeAhora(t.Context(), s)
	if err != nil {
		t.Fatal(err)
	}
	if a := cuenta.PrivateStorageScope(); a.Tenant != "acme" || a.Subject != "alice" || a.Product != "drive" {
		t.Errorf("ámbito %+v", a)
	}
	if err := cuenta.Check(t.Context()); err != nil {
		t.Errorf("la dueña no la puede usar: %v", err)
	}
	tokens := auth.Tokens{Issuer: s.URL("id"), Cliente: auth.ClientID, Access: "otro", Refresh: "r", Subject: "bob", Organizacion: "acme", Expiry: time.Now().Add(time.Hour)}
	if err := s.Sesion.AdoptarCon(t.Context(), tokens); err != nil {
		t.Fatal(err)
	}
	if cuenta.Check(t.Context()) == nil {
		t.Error("con bob dentro, sigue valiendo la cuenta de alice")
	}
	if _, err := cuenta.HTTP().AccessToken(t.Context()); err == nil {
		t.Error("da el token de bob a la cuenta de alice")
	}
	if _, err := CuentaDeAhora(t.Context(), nil); !errors.Is(err, ErrPrivateResources) {
		t.Errorf("sin sesión da %v", err)
	}
}

// D5: el modo local de AplicacionRegistros sirve en tres escenarios:
//  1. Sin sesión con LocalSinSesion=true (Docus, Calcus, Diapos, Cast): enseña Local en
//     lugar de «Iniciar sesión» y la suelta al iniciar sesión.
//  2. Con la fuente retenida: enseña el botón EtiquetaLocal; al entrar en modo local
//     (o llamar a AbrirLocal), monta Local debajo de la franja de fuente retenida, y al
//     soltar la fuente desmonta Local y pasa a la vista de la API.
//  3. Sin LocalSinSesion (Photos): sin sesión se queda «Iniciar sesión», y con la fuente
//     retenida AbrirLocal abre la vista pública bajo la franja sin bloquear el soltar.
func TestRegistrosModoLocalSinSesionYConFuenteRetenida(t *testing.T) {
	b := nuevoBancoRegistros(t)
	localVista := widget.NewLabel("local")
	var montajesLocal, soltadasLocal int
	b.host.local = func() (ApplicationView, error) {
		montajesLocal++
		return ApplicationView{Object: localVista, Detach: func() { soltadasLocal++ }}, nil
	}
	b.host.localSinSesion = true
	b.host.etiquetaLocal = "Abrir un archivo"
	b.host.devolver = func(context.Context, api.Session, storage.Scope) error {
		b.modos["persona-a"] = FuenteLegacy
		return nil
	}

	// 1. Sin sesión con LocalSinSesion=true: monta Local directamente.
	b.inside = false
	b.owner = auth.IdentitySnapshot{}
	b.host.adoptar()
	if montajesLocal != 1 || b.enseña() != localVista {
		t.Fatalf("sin sesión con LocalSinSesion: montajesLocal=%d enseña=%v", montajesLocal, b.enseña())
	}

	// 2. Al entrar con fuente retenida, suelta Local y enseña la fuente retenida con el atajo.
	b.inside = true
	b.owner = personaA
	b.modos["persona-a"] = "frozen"
	b.host.adoptar()
	b.esperar()
	if soltadasLocal != 1 {
		t.Fatalf("al pasar a cuenta con sesión no soltó la vista local: %d", soltadasLocal)
	}
	pila, ok := b.enseña().(*fyne.Container)
	if !ok || len(pila.Objects) != 1 {
		t.Fatalf("esperaba la fuente retenida, vi %T", b.enseña())
	}
	desbloqueo, ok := pila.Objects[0].(*ui.Desbloqueo)
	if !ok {
		t.Fatalf("esperaba Desbloqueo de fuente retenida, vi %T", pila.Objects[0])
	}
	var btnLocal *ui.Boton
	for _, a := range desbloqueo.Acciones {
		if bt, ok := a.(*ui.Boton); ok && bt.Texto == "Abrir un archivo" {
			btnLocal = bt
		}
	}
	if btnLocal == nil {
		t.Fatal("la fuente retenida no incluye el botón EtiquetaLocal")
	}
	// Pulsar el botón monta Local debajo de la franja de fuente retenida.
	btnLocal.AlPulsar()
	if montajesLocal != 2 || !b.host.enLocal {
		t.Fatalf("pulsar EtiquetaLocal no montó Local: montajes=%d enLocal=%v", montajesLocal, b.host.enLocal)
	}
	borde, ok := b.enseña().(*fyne.Container)
	if !ok || len(borde.Objects) != 2 {
		t.Fatalf("esperaba Local con franja de fuente retenida encima, vi %T (%d)", b.enseña(), len(borde.Objects))
	}
	// Soltar la fuente desde modo local sigue funcionando y cambia a la API soltando Local.
	if err := b.host.soltarFuente(t.Context()); err != nil {
		t.Fatalf("soltarFuente en modo local: %v", err)
	}
	b.esperar() // soltada -> decidir
	b.esperar() // decidido -> API
	if b.host.enLocal || soltadasLocal != 2 || len(b.montajes) != 1 || b.enseña() != b.apiVista {
		t.Fatalf("tras soltar desde local: enLocal=%v soltadasLocal=%d montajesAPI=%d enseña=%v", b.host.enLocal, soltadasLocal, len(b.montajes), b.enseña())
	}

	// 3. Con LocalSinSesion=false (Photos): sin sesión enseña sinSesion; AbrirLocal abre Local.
	b2 := nuevoBancoRegistros(t)
	pubVista := widget.NewLabel("publico")
	b2.host.local = func() (ApplicationView, error) {
		return ApplicationView{Object: pubVista}, nil
	}
	b2.host.localSinSesion = false
	b2.inside = false
	b2.owner = auth.IdentitySnapshot{}
	b2.host.adoptar()
	if b2.enseña() != b2.sinSesion {
		t.Fatalf("con LocalSinSesion=false debía enseñar sinSesion, vi %v", b2.enseña())
	}
	if !b2.host.abrirLocal() || b2.enseña() != pubVista {
		t.Fatalf("AbrirLocal no abrió la vista pública: %v", b2.enseña())
	}
}
