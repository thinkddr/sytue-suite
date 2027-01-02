// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func suiteConSesionSalida(t *testing.T, extra ...func(http.RoundTripper, *http.Request) (*http.Response, error)) *sesion.Suite {
	t.Helper()
	var baseURL string
	base := transporteFunc(func(request *http.Request) (*http.Response, error) {
		var body any = map[string]any{}
		if strings.HasSuffix(request.URL.Path, "/.well-known/openid-configuration") {
			body = map[string]string{"issuer": baseURL, "authorization_endpoint": baseURL + "/authorize", "token_endpoint": baseURL + "/token", "revocation_endpoint": baseURL + "/revoke"}
		}
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(string(raw))), Request: request}, nil
	})
	var transport http.RoundTripper = base
	for _, fn := range extra {
		prev := transport
		transport = transporteFunc(func(request *http.Request) (*http.Response, error) {
			return fn(prev, request)
		})
	}
	prevDefault := http.DefaultTransport
	prevAPI := api.Transporte
	http.DefaultTransport = transport
	api.Transporte = transport
	t.Cleanup(func() {
		http.DefaultTransport = prevDefault
		api.Transporte = prevAPI
	})
	suite := suiteConSesion(t)
	baseURL = suite.URL("id")
	if err := suite.Sesion.AdoptarCon(t.Context(), auth.Tokens{Issuer: baseURL, Cliente: auth.ClientID, Access: "tok", Refresh: "r", Subject: "ada", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	return suite
}

// NAT-08, «avisar y luego borrar» (decisión del dueño, 2026-10-16): cerrar sesión con
// un borrador de Notepads sin subir pregunta antes —subir, descartar o no salir— y,
// descartado, el borrador no se queda en el disco.
func TestCerrarSesionAvisaDeLoQueNotepadsNoHaSubido(t *testing.T) {
	suite := suiteConSesionSalida(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	alm, err := sesion.Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if err := alm.Write("ada/", notas.EspacioBorradores, "nb-1", "sin subir"); err != nil {
		t.Fatal(err)
	}
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))

	n := sesion.PendientesNotepads()
	if n != 1 {
		t.Fatalf("pendientes %d; quiero 1", n)
	}
	c.salir(n)
	cp, _ := w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("cerrar sesión con un borrador sin subir no ha preguntado")
	}
	d, _ := cp.panel.(*Dialogo)
	if d == nil || d.Titulo != c.t.T("account.signOutPending.title", nil) {
		t.Fatalf("el diálogo no es el de lo no subido: %+v", cp.panel)
	}
	if !suite.Estado().Dentro() {
		t.Fatal("ha cerrado sesión sin esperar la respuesta")
	}
	var descartar *Boton
	for _, o := range d.Pie.(*fyne.Container).Objects {
		if b, ok := o.(*Boton); ok && b.Texto == c.t.T("account.signOutPending.discard", nil) {
			descartar = b
		}
	}
	if descartar == nil || len(d.Pie.(*fyne.Container).Objects) != 3 {
		t.Fatal("el diálogo no ofrece cancelar, descartar y subir")
	}
	test.Tap(descartar)
	esperarCierreCuenta(t, c)
	if suite.Estado().Dentro() {
		t.Error("descartar no ha cerrado la sesión")
	}
	if n := sesion.PendientesNotepads(); n != 0 {
		t.Errorf("tras cerrar sesión quedan %d cosas de Notepads en el disco", n)
	}
}

// TestCerrarSesionSubeLoPendienteYApagaDescartarMientrasSube: elegir «Subir y cerrar
// sesión» envía el borrador antes de salir y, mientras sube, apaga también «Descartar y
// cerrar sesión» para que un clic a destiempo no borre el almacén a mitad de subida.
func TestCerrarSesionSubeLoPendienteYApagaDescartarMientrasSube(t *testing.T) {
	suite := suiteConSesionSalida(t)
	if err := suite.Sesion.AdoptarCon(t.Context(), auth.Tokens{Issuer: suite.URL("id"), Cliente: auth.ClientID, Access: "tok", Refresh: "r", Subject: "ada", Organizacion: "acme", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	alm, err := sesion.Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if err := alm.Write("ada/acme", notas.EspacioBorradores, "nb-1", "borrador por subir"); err != nil {
		t.Fatal(err)
	}
	llegada := make(chan struct{})
	soltar := make(chan struct{})
	var subidas, stateChecks atomic.Int32
	var liberar sync.Once
	t.Cleanup(func() { liberar.Do(func() { close(soltar) }); fyne.DoAndWait(func() {}) })
	prev := api.Transporte
	t.Cleanup(func() { api.Transporte = prev })
	mock := transporteFunc(func(r *http.Request) (*http.Response, error) {
		var response any
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/private-storage/migration"):
			scope := storage.Scope{Tenant: "acme", Subject: "ada", Product: "notes"}
			if err := storage.ValidateRequestScope(r.Header, scope); err != nil {
				t.Error("missing exact legacy capability scope", err)
			}
			stateChecks.Add(1)
			response = storage.AppMigrationState{Version: 1, Scope: scope, Mode: "legacy"}
		case strings.HasSuffix(r.URL.Path, "/.well-known/openid-configuration"):
			response = map[string]string{"issuer": suite.URL("id"), "authorization_endpoint": suite.URL("id") + "/authorize", "token_endpoint": suite.URL("id") + "/token", "revocation_endpoint": suite.URL("id") + "/revoke"}
		}
		if response != nil {
			raw, err := json.Marshal(response)
			if err != nil {
				return nil, err
			}
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(string(raw)))}, nil
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/notebooks/nb-1/notes") {
			if subidas.Add(1) == 1 {
				close(llegada)
			}
			<-soltar
			return &http.Response{
				StatusCode: http.StatusCreated,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"id":"n-1"}`)),
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
		}, nil
	})
	api.Transporte = mock
	previousHTTP := http.DefaultTransport
	http.DefaultTransport = mock
	t.Cleanup(func() { http.DefaultTransport = previousHTTP })

	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))

	c.salir(sesion.PendientesNotepads())
	cp, _ := w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("no se abrió el diálogo de aviso al salir")
	}
	d := cp.panel.(*Dialogo)
	var descartar, subir *Boton
	for _, o := range d.Pie.(*fyne.Container).Objects {
		b, ok := o.(*Boton)
		if !ok {
			continue
		}
		switch b.Texto {
		case c.t.T("account.signOutPending.discard", nil):
			descartar = b
		case c.t.T("account.signOutPending.upload", nil):
			subir = b
		}
	}
	if descartar == nil || subir == nil {
		t.Fatal("faltan los botones de descartar o subir")
	}
	test.Tap(subir)
	select {
	case <-llegada:
	case <-time.After(5 * time.Second):
		t.Fatal("la subida del borrador no llegó a empezar")
	}
	if !descartar.Inerte {
		t.Error("mientras sube lo pendiente, «Descartar y cerrar sesión» sigue activo")
	}
	test.Tap(descartar)
	if !suite.Estado().Dentro() {
		t.Fatal("pulsar «Descartar» mientras sube cerró la sesión a mitad de subida")
	}
	// La subida y el cierre son asíncronos. Esperamos la notificación de
	// sesión y dejamos que el controlador procese los eventos pendientes.
	var fuera atomic.Bool
	suite.AlCambiar(func(e sesion.Estado) {
		if !e.Dentro() {
			fuera.Store(true)
		}
	})
	liberar.Do(func() { close(soltar) })
	esperarEstadoCuenta(t, fuera.Load, 30*time.Second, "no se notificó el cierre tras terminar la subida")
	esperarCierreCuenta(t, c)
	if suite.Estado().Dentro() {
		t.Error("tras terminar de subir, la sesión sigue abierta")
	}
	if stateChecks.Load() != 1 {
		t.Fatal("legacy capture was not explicitly classified before plaintext submission", stateChecks.Load())
	}
	if subidas.Load() != 1 {
		t.Errorf("subidas = %d; quiero 1", subidas.Load())
	}
	if n := sesion.PendientesNotepads(); n != 0 {
		t.Errorf("tras subir y salir quedan %d pendientes en el disco", n)
	}
}

// cuerpoDelAviso es el texto del diálogo que está encima.
func cuerpoDelAviso(t *testing.T, w fyne.Window) (*Dialogo, string) {
	t.Helper()
	cp, _ := w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("no hay aviso")
	}
	d, _ := cp.panel.(*Dialogo)
	if d == nil {
		t.Fatal("el aviso no es un diálogo")
	}
	p, _ := d.Cuerpo.(*Parrafo)
	if p == nil {
		t.Fatal("el aviso no tiene párrafo")
	}
	return d, p.Texto
}

// Lo pendiente al salir no es solo de Notepads: cuenta también los diarios de la
// bóveda de todas las apps (un correo en cola, una subida a Drive) y lo de Mail y
// Rooms. Llamarlo «notas de Notepads» hacía que alguien descartara un correo sin
// enviar creyendo que perdía una nota.
//
// VISTO EN ROJO (2026-12-06): el diálogo llama notas de Notepads a lo que no lo es: "Notepads has notes on this device that have not been uploaded yet (2). Signing out deletes them from it."
// y, con el cuerpo ya bien, «el título llama notas a lo que no lo es: "Notes not uploaded"».
func TestLoPendienteQueNoEsDeNotepadsNoSeLlamaNotas(t *testing.T) {
	suite := suiteConSesionSalida(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	c.pendientes = func() (int, error) { return 2, nil } // p. ej., dos correos en la cola de la bóveda
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	c.pedirSalida()
	d, texto := cuerpoDelAviso(t, w)
	if texto != c.t.T("account.signOutPending.bodyMixed", map[string]any{"count": 2}) {
		t.Fatalf("el diálogo llama notas de Notepads a lo que no lo es: %q", texto)
	}
	if d.Titulo != c.t.T("account.signOutPending.titleMixed", nil) {
		t.Fatalf("el título llama notas a lo que no lo es: %q", d.Titulo)
	}
}

// Con la fuente de Notes retenida (fuera de `legacy`, ADR 0091), «Subir» no puede
// enviar las notas de Notepads: la cola no sale nunca en claro hacia una fuente
// congelada. El diálogo volvía igual, con la misma cifra, y lo único que hacía algo
// era «Descartar», que borra texto que nunca fue de Matrix. Si subir no avanza, el
// diálogo dice qué hacer: volver a los datos del servidor en Notes, y subir después.
//
// VISTO EN ROJO (2026-12-06): subir sin avance no dice cómo salir sin perder nada: "Notepads has notes on this device that have not been uploaded yet (1). Signing out deletes them from it."
// y, con el cuerpo ya bien, «subir sin avance deja el título de Notepads: "Notes not uploaded"».
func TestSubirSinAvanceDiceComoSalirSinPerderNada(t *testing.T) {
	suite := suiteConSesionSalida(t)
	if err := suite.Sesion.AdoptarCon(t.Context(), auth.Tokens{Issuer: suite.URL("id"), Cliente: auth.ClientID, Access: "tok", Refresh: "r", Subject: "ada", Organizacion: "acme", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	alm, err := sesion.Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if err := alm.Write("ada/acme", notas.EspacioBorradores, "nb-1", "borrador por subir"); err != nil {
		t.Fatal(err)
	}
	var escrituras atomic.Int32
	prev := api.Transporte
	t.Cleanup(func() { api.Transporte = prev })
	api.Transporte = transporteFunc(func(r *http.Request) (*http.Response, error) {
		var response any = map[string]any{}
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/private-storage/migration") {
			scope := storage.Scope{Tenant: "acme", Subject: "ada", Product: "notes"}
			now := time.Now().UTC()
			response = storage.AppMigrationState{Version: 1, Scope: scope, Mode: "frozen", Epoch: "12345678-1234-1234-1234-123456789abc", StartedAt: &now, Rows: 1}
		} else if r.Method != http.MethodGet {
			escrituras.Add(1)
		}
		raw, err := json.Marshal(response)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(string(raw))), Request: r}, nil
	})
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	c.salir(sesion.PendientesNotepads())
	d, texto := cuerpoDelAviso(t, w)
	if texto != c.t.T("account.signOutPending.body", map[string]any{"count": 1}) {
		t.Fatalf("con solo Notepads pendiente, el aviso no es el de Notepads: %q", texto)
	}
	test.Tap(botonDelPie(d, c.t.T("account.signOutPending.upload", nil)))
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		fyne.DoAndWait(func() {})
		if cp, _ := w.Canvas().Overlays().Top().(*capa); cp != nil && cp.panel != d {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if d, texto = cuerpoDelAviso(t, w); texto != c.t.T("account.signOutPending.bodyMixed", map[string]any{"count": 1}) {
		t.Fatalf("subir sin avance no dice cómo salir sin perder nada: %q", texto)
	}
	if d.Titulo != c.t.T("account.signOutPending.titleMixed", nil) {
		t.Fatalf("subir sin avance deja el título de Notepads: %q", d.Titulo)
	}
	if escrituras.Load() != 0 || !suite.Estado().Dentro() {
		t.Fatal("la cola salió hacia una fuente congelada, o se cerró la sesión", escrituras.Load())
	}
}

// Las claves del aviso, en los 26 idiomas.
func TestElAvisoDeSalirEstaTraducido(t *testing.T) {
	for _, locale := range i18n.Locales {
		tr, err := i18n.New(locale, i18n.Common())
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []string{"title", "titleMixed", "body", "bodyMixed", "upload", "discard"} {
			clave := "account.signOutPending." + l
			if got := tr.T(clave, i18n.Vars{"count": 2}); got == clave || strings.TrimSpace(got) == "" || strings.HasPrefix(l, "body") && !strings.Contains(got, "2") {
				t.Errorf("%s: falta %s (%q)", locale, clave, got)
			}
		}
	}
}

func TestCerrarSesionMuestraFalloCompartidoYPermiteReintentar(t *testing.T) {
	var intentos atomic.Int32
	suite := suiteConSesionSalida(t, func(next http.RoundTripper, request *http.Request) (*http.Response, error) {
		if strings.HasSuffix(request.URL.Path, "/revoke") && intentos.Add(1) == 1 {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"error":"temporarily_unavailable"}`)), Request: request}, nil
		}
		return next.RoundTrip(request)
	})
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	c.salir(0)
	esperarCierreCuenta(t, c)
	cp, _ := w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("el cierre fallido no avisa a la persona")
	}
	d, _ := cp.panel.(*Dialogo)
	if d == nil || d.Titulo != c.t.T("account.signOut", nil) {
		t.Fatal("no muestra el fallo de cierre")
	}
	p, ok := d.Cuerpo.(*Parrafo)
	if !ok || p.Texto != c.t.T("account.signOutFailed", nil) {
		t.Fatal("no explica el acceso compartido pendiente")
	}
	if !suite.Estado().Dentro() {
		t.Fatal("failed revocation erased the active session")
	}
	var reintentar *Boton
	for _, o := range d.Pie.(*fyne.Container).Objects {
		if b, ok := o.(*Boton); ok && b.Texto == c.t.T("action.retry", nil) {
			reintentar = b
		}
	}
	if reintentar == nil {
		t.Fatal("no ofrece reintentar")
	}
	test.Tap(reintentar)
	esperarCierreCuenta(t, c)
	if intentos.Load() != 2 || w.Canvas().Overlays().Top() != nil || suite.Estado().Dentro() {
		t.Fatal("reintentar no completó el cierre")
	}
}

func esperarCierreCuenta(t *testing.T, c *cuentaBarra) {
	t.Helper()
	terminado := func() bool { c.mu.Lock(); defer c.mu.Unlock(); return !c.cerrando }
	esperarEstadoCuenta(t, terminado, 10*time.Second, "el cierre compartido no terminó")
}

func esperarEstadoCuenta(t *testing.T, terminado func() bool, maximo time.Duration, fallo string) {
	t.Helper()
	// La marca compartida requiere sincronizar el disco, que bajo race y la carga
	// del CI puede tardar más que una animación. El presupuesto de respuesta de la
	// interfaz se comprueba aparte en TestCerrarSesionNoBloqueaUIYNoDuplicaRetirada.
	plazo := time.NewTimer(maximo)
	defer plazo.Stop()
	paso := time.NewTicker(20 * time.Millisecond)
	defer paso.Stop()
	for {
		fyne.DoAndWait(func() {})
		if terminado() {
			return
		}
		select {
		case <-plazo.C:
			t.Fatal(fallo)
		case <-paso.C:
		}
	}
}

func TestCerrarSesionNoBloqueaUIYNoDuplicaRetirada(t *testing.T) {
	var intentos atomic.Int32
	suite := suiteConSesionSalida(t, func(next http.RoundTripper, request *http.Request) (*http.Response, error) {
		if strings.HasSuffix(request.URL.Path, "/revoke") {
			intentos.Add(1)
		}
		return next.RoundTrip(request)
	})
	release, err := ajustes.CerrojoSesion(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var liberar sync.Once
	t.Cleanup(func() { liberar.Do(release) })
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	vuelve := make(chan struct{})
	go func() { c.cerrarSesion(); close(vuelve) }()
	select {
	case <-vuelve:
	case <-time.After(5 * time.Second):
		t.Fatal("cerrar sesión bloquea la interfaz esperando el almacén")
	}
	deadline := time.Now().Add(5 * time.Second)
	account := (&auth.OIDC{Issuer: suite.URL("id")}).Almacen()
	paused := false
	for time.Now().Before(deadline) {
		access, err := ajustes.LeerAccesoSesion(account.Identificador())
		if err == nil && access.Suspendido {
			paused = true
			break
		}
		fyne.DoAndWait(func() {})
		time.Sleep(10 * time.Millisecond)
	}
	if !paused {
		t.Fatal("close did not reach its shared-session barrier")
	}

	c.cerrarSesion()
	if intentos.Load() != 0 {
		t.Fatal("una segunda pulsación duplicó la retirada")
	}
	liberar.Do(release)
	esperarCierreCuenta(t, c)
	if suite.Estado().Dentro() || intentos.Load() != 1 {
		t.Fatal("el cierre no terminó una sola vez")
	}
}

func TestElDialogoDeSalidaConservaSuCuentaOriginalYPermiteRefresh(t *testing.T) {
	for _, scenario := range []string{"other-account", "aba", "shared-refresh"} {
		t.Run(scenario, func(t *testing.T) {
			suite := suiteConSesionSalida(t)
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			journal, err := sesion.Almacen()
			if err != nil {
				t.Fatal(err)
			}
			if err := journal.Write("ada/", notas.EspacioBorradores, "retained-a", "A's unsent content"); err != nil {
				t.Fatal(err)
			}
			c := nuevaCuentaBarra(traductorPrueba(t), suite)
			window := test.NewTempWindow(t, c.boton)
			window.Resize(fyne.NewSize(1280, 800))
			c.salir(1)
			overlay, _ := window.Canvas().Overlays().Top().(*capa)
			if overlay == nil {
				t.Fatal("exit dialog absent")
			}
			d := overlay.panel.(*Dialogo)
			var discard *Boton
			for _, object := range d.Pie.(*fyne.Container).Objects {
				if button, ok := object.(*Boton); ok && button.Texto == c.t.T("account.signOutPending.discard", nil) {
					discard = button
				}
			}
			if discard == nil {
				t.Fatal("discard action absent")
			}
			tokens := auth.Tokens{Issuer: suite.URL("id"), Cliente: auth.ClientID, Access: "tok", Refresh: "new-refresh", Subject: "ada", Expiry: time.Now().Add(time.Hour)}
			account := (&auth.OIDC{Issuer: suite.URL("id")}).Almacen()
			if scenario == "shared-refresh" {
				release, err := ajustes.CerrojoSesion(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				err = account.Guardar(tokens)
				release()
				if err != nil {
					t.Fatal(err)
				}
				suite.Sesion.Sincronizar(tokens)
			} else {
				tokens.Subject = "bea"
				if err := suite.Sesion.AdoptarCon(t.Context(), tokens); err != nil {
					t.Fatal(err)
				}
				if scenario == "aba" {
					tokens.Subject = "ada"
					if err := suite.Sesion.AdoptarCon(t.Context(), tokens); err != nil {
						t.Fatal(err)
					}
				}
			}
			test.Tap(discard)
			esperarCierreCuenta(t, c)
			remaining, err := journal.CountOwner("ada/", notas.EspacioBorradores)
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "shared-refresh" {
				if suite.Estado().Dentro() || remaining != 0 {
					t.Fatal("same nonce refresh blocked authorized close", remaining)
				}
			} else {
				saved, err := account.Cargar()
				if err != nil || saved.Subject != tokens.Subject || !suite.Estado().Dentro() || remaining != 1 {
					t.Fatal("old dialog closed a newer login or discarded A", remaining, err)
				}
			}
		})
	}
}

// botonDelPie es el botón del pie del diálogo con ese texto, o nil.
func botonDelPie(d *Dialogo, texto string) *Boton {
	for _, o := range d.Pie.(*fyne.Container).Objects {
		if b, ok := o.(*Boton); ok && b.Texto == texto {
			return b
		}
	}
	return nil
}

// Si no se puede saber qué hay sin subir (PendientesSalida falla), el aviso no se
// queda en «Reintentar», que volvería a fallar: ofrece también «Descartar y cerrar
// sesión», el mismo botón del diálogo de lo pendiente, y descartar cierra la sesión.
// Un reintento que vuelve a fallar lo sigue ofreciendo. Un fallo que no es de contar
// no lo ofrece: no hay nada que descartar para arreglarlo.
//
// VISTO EN ROJO (2026-12-06): sin el botón en mostrarFalloCierre, «el fallo al contar
// lo pendiente no ofrece descartar»; y llevando a los reintentos solo la cuenta y el
// descarte, como antes, «el reintento fallido dejó de ofrecer descartar».
func TestCerrarSesionSinPoderContarOfreceDescartar(t *testing.T) {
	var intentos atomic.Int32
	suite := suiteConSesionSalida(t, func(next http.RoundTripper, request *http.Request) (*http.Response, error) {
		if strings.HasSuffix(request.URL.Path, "/revoke") && intentos.Add(1) == 1 {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"error":"temporarily_unavailable"}`)), Request: request}, nil
		}
		return next.RoundTrip(request)
	})
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	c.pendientes = func() (int, error) { return 0, errors.New("el diario no se deja leer") }
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	dialogo := func() *Dialogo {
		t.Helper()
		cp, _ := w.Canvas().Overlays().Top().(*capa)
		if cp == nil {
			t.Fatal("no hay aviso")
		}
		d, _ := cp.panel.(*Dialogo)
		if d == nil || d.Titulo != c.t.T("account.signOut", nil) {
			t.Fatal("el aviso no es el del fallo al cerrar")
		}
		return d
	}
	descartar := c.t.T("account.signOutPending.discard", nil)

	c.pedirSalida()
	d := dialogo()
	if b := botonDelPie(d, descartar); b == nil || b.Variante != Peligro {
		t.Fatal("el fallo al contar lo pendiente no ofrece descartar")
	}
	if !suite.Estado().Dentro() {
		t.Fatal("se cerró la sesión sin que nadie lo eligiera")
	}
	// Reintentar sin descartar: el cierre falla (Sytue ID no revoca) y el aviso
	// sigue ofreciendo descartar.
	test.Tap(botonDelPie(d, c.t.T("action.retry", nil)))
	esperarCierreCuenta(t, c)
	d = dialogo()
	if botonDelPie(d, descartar) == nil {
		t.Fatal("el reintento fallido dejó de ofrecer descartar")
	}
	test.Tap(botonDelPie(d, descartar))
	esperarCierreCuenta(t, c)
	if suite.Estado().Dentro() {
		t.Fatal("descartar no cerró la sesión")
	}

	// Un fallo que no es de contar, sin el botón.
	c.mostrarFalloCierre(intentoCierre{})
	if botonDelPie(dialogo(), descartar) != nil {
		t.Fatal("un fallo que no es de contar ofrece descartar")
	}
}

// El descarte del aviso «sin poder contar» borra a ciegas lo que haya. Si al pulsarlo
// ya se puede contar (el fallo era pasajero), lo que hay se enseña antes, con su
// cifra, en el diálogo de lo pendiente: nadie borra un correo en cola sin haberlo
// visto contado. Si sigue sin poder contarse, el descarte sigue siendo la salida.
//
// VISTO EN ROJO (2026-12-06): el descarte sin cifra borró sin enseñar lo que ya se podía contar.
func TestDescartarSinPoderContarEnseñaLoQueYaSePuedeContar(t *testing.T) {
	suite := suiteConSesionSalida(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	c := nuevaCuentaBarra(traductorPrueba(t), suite)
	var veces atomic.Int32
	c.pendientes = func() (int, error) {
		if veces.Add(1) == 1 {
			return 0, errors.New("el diario no se deja leer")
		}
		return 2, nil
	}
	w := test.NewTempWindow(t, c.boton)
	w.Resize(fyne.NewSize(1280, 800))
	c.pedirSalida()
	cp, _ := w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("no hay aviso")
	}
	d, _ := cp.panel.(*Dialogo)
	if d == nil {
		t.Fatal("no hay aviso")
	}
	boton := botonDelPie(d, c.t.T("account.signOutPending.discard", nil))
	if boton == nil {
		t.Fatal("el fallo al contar no ofrece descartar")
	}
	test.Tap(boton)
	esperarCierreCuenta(t, c)
	if !suite.Estado().Dentro() {
		t.Fatal("el descarte sin cifra borró sin enseñar lo que ya se podía contar")
	}
	cp, _ = w.Canvas().Overlays().Top().(*capa)
	if cp == nil {
		t.Fatal("no se enseñó lo pendiente")
	}
	// Las dos cosas pendientes no son de Notepads (su almacén está vacío): el diálogo es el mixto.
	if d, _ = cp.panel.(*Dialogo); d == nil || d.Titulo != c.t.T("account.signOutPending.titleMixed", nil) {
		t.Fatal("no se enseñó el diálogo de lo pendiente")
	}
}
