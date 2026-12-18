// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/nube"
)

func TestDriveSistemaArrancaSinConfiguracionYRetiraAntesDeCambiarCuenta(t *testing.T) {
	var mu sync.Mutex
	var hechos []string
	apuntar := func(s string) { mu.Lock(); hechos = append(hechos, s); mu.Unlock() }
	a := estadoDriveSistema{auth.IdentitySnapshot{Issuer: "https://id.a.eu", Client: "desktop", Subject: "ana", Organization: "acme"}, true}
	b := a
	b.identidad.Organization = "beta"
	actual := a
	c := &controladorDriveSistema{
		leer: func() estadoDriveSistema { return actual },
		conectar: func(ctx context.Context, e estadoDriveSistema) error {
			apuntar("+" + e.identidad.Organization)
			<-ctx.Done()
			apuntar("-" + e.identidad.Organization)
			return ctx.Err()
		},
		retirar: func(context.Context, estadoDriveSistema) error { apuntar("fuera"); return nil },
	}
	esperar := func(n int) {
		t.Helper()
		for fin := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			mu.Lock()
			l := len(hechos)
			mu.Unlock()
			if l >= n {
				return
			}
			if time.Now().After(fin) {
				t.Fatal("no terminó la transición de Drive")
			}
		}
	}
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	c.seguir(ctx)
	esperar(1)    // sin carpeta previamente conectada ni clic
	c.seguir(ctx) // tema/notificación de la misma cuenta no duplica conexión
	actual = b
	c.seguir(ctx)
	esperar(3)
	actual.habilitado = false
	c.seguir(ctx)
	esperar(5)
	actual = b
	c.seguir(ctx)
	esperar(6)
	actual = estadoDriveSistema{}
	c.seguir(ctx)
	esperar(8)
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(hechos, []string{"+acme", "-acme", "+beta", "-beta", "fuera", "+beta", "-beta", "fuera"}) {
		t.Fatalf("orden: %v", hechos)
	}
}

func TestDriveSistemaReintentaAlVolverTrasFallo(t *testing.T) {
	n := 0
	c := &controladorDriveSistema{
		leer: func() estadoDriveSistema {
			return estadoDriveSistema{auth.IdentitySnapshot{Subject: "ana", Organization: "acme"}, true}
		},
		conectar: func(context.Context, estadoDriveSistema) error { n++; return errors.New("sin red") },
	}
	ctx := context.Background()
	for intento := 1; intento <= 2; intento++ {
		c.seguir(ctx)
		for fin := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			c.mu.Lock()
			finito := c.cancelar == nil
			c.mu.Unlock()
			if finito {
				break
			}
			if time.Now().After(fin) {
				t.Fatal("no liberó el intento")
			}
		}
	}
	if n != 2 {
		t.Fatalf("intentos: %d", n)
	}
}

func TestLaFuenteDriveSistemaNuncaAdoptaElTokenDeOtraCuenta(t *testing.T) {
	s := auth.NewSession(auth.Tokens{Access: "token-a", Refresh: "refresh-a", Expiry: time.Now().Add(time.Hour), Issuer: "https://id.a.eu", Cliente: "desktop", Subject: "ana", Organizacion: "acme"}, nil, nil)
	f := sesionDriveSistema{sesion: s, identidad: s.SnapshotIdentity()}
	token, alcance, err := f.AccessTokenScoped(t.Context())
	if err != nil || token != "token-a" || alcance == nil || !alcance.Current("Bearer "+token) {
		t.Fatalf("token propio: %q,%v", token, err)
	}
	s.Sincronizar(auth.Tokens{Access: "token-b", Refresh: "refresh-b", Expiry: time.Now().Add(time.Hour), Issuer: "https://id.a.eu", Cliente: "desktop", Subject: "ana", Organizacion: "beta"})
	if _, err := f.AccessToken(context.Background()); !errors.Is(err, nube.ErrOtraCuenta) {
		t.Fatalf("adoptó la organización nueva: %v", err)
	}
	if alcance.Current("Bearer " + token) {
		t.Fatal("la autorización capturada sobrevivió al cambio de cuenta")
	}
}

func TestDriveSistemaInicioYRetiradaDeCredencialSiguenLaSesion(t *testing.T) {
	e := estadoDriveSistema{auth.IdentitySnapshot{Subject: "ana", Organization: "acme"}, true}
	activa, conexiones := false, 0
	var inicios []bool
	c := &controladorDriveSistema{
		leer:       func() estadoDriveSistema { return e },
		inicio:     func(e estadoDriveSistema) error { inicios = append(inicios, e.dentro()); return nil },
		conectar:   func(context.Context, estadoDriveSistema) error { activa = true; conexiones++; return nil },
		conservada: func(estadoDriveSistema) bool { return activa },
		retirar:    func(context.Context, estadoDriveSistema) error { activa = false; return nil },
	}
	esperar := func() {
		t.Helper()
		for fin := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			c.mu.Lock()
			hecho := c.cancelar == nil
			c.mu.Unlock()
			if hecho {
				return
			}
			if time.Now().After(fin) {
				t.Fatal("no terminó la conexión")
			}
		}
	}
	ctx := context.Background()
	c.seguir(ctx)
	esperar()
	c.seguir(ctx) // renovar el token o cambiar el tema no repite el inicio del SO
	if conexiones != 1 || len(inicios) != 1 || !inicios[0] {
		t.Fatal("no configuró el inicio automático por defecto")
	}
	activa = false // otra app cerró y volvió a abrir la misma cuenta entre dos avisos
	c.seguir(ctx)
	esperar()
	if conexiones != 2 {
		t.Fatal("conservó un resultado viejo tras retirar la credencial")
	}
	e.habilitado = false
	c.seguir(ctx)
	e = estadoDriveSistema{}
	c.seguir(ctx)
	if !slices.Equal(inicios, []bool{true, true, false, false}) {
		t.Fatalf("inicio del SO: %v", inicios)
	}
}

// Sytue ID contesta app_password_reauth a crear la contraseña de aplicación de Drive
// en el sistema cuando la sesión con la que entró la app no es de hace menos de cinco
// minutos (D21): lo normal si reutilizó la sesión que el navegador abrió hace días.
// Repetirlo cada vez que la app vuelve al primer plano daba el mismo 403 sin fin (y en
// las versiones publicadas gastaba el cubo del login de la IP), y nada le decía a la
// persona qué hacer. Ahora se queda esperando: lo dice (pideEntrar, con su aviso a la
// interfaz) y solo repite cuando hay un inicio de sesión nuevo, o deja de esperar si
// otra app de la suite ya montó la credencial.
//
// VISTO EN ROJO (2026-12-13): sin la espera, «al volver tres veces al primer plano se
// repitió la creación 4 veces» y no se avisó a la interfaz.
func TestDriveSistemaEsperaAVolverAEntrarSinRepetirElAlta(t *testing.T) {
	e := estadoDriveSistema{auth.IdentitySnapshot{Subject: "ana", Organization: "acme"}, true}
	reauth := &api.Error{Status: 403, Body: `{"error":{"code":"app_password_reauth","message":"Creating an app password needs a fresh sign-in."}}`}
	var (
		entradas       uint64
		intentos       int
		avisos         atomic.Int32
		montadaPorOtra bool
		respuesta      error = reauth
	)
	c := &controladorDriveSistema{
		leer:       func() estadoDriveSistema { return e },
		conectar:   func(context.Context, estadoDriveSistema) error { intentos++; return respuesta },
		conservada: func(estadoDriveSistema) bool { return montadaPorOtra },
		entrada:    func() uint64 { return entradas },
		avisar:     func() { avisos.Add(1) },
	}
	esperar := func() {
		t.Helper()
		for fin := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			c.mu.Lock()
			libre := c.cancelar == nil
			c.mu.Unlock()
			if libre {
				return
			}
			if time.Now().After(fin) {
				t.Fatal("no terminó el intento")
			}
		}
	}
	// El aviso a la interfaz sale después de soltar el cerrojo: se espera a verlo.
	avisosHasta := func(n int32) int32 {
		for fin := time.Now().Add(5 * time.Second); avisos.Load() < n && time.Now().Before(fin); time.Sleep(time.Millisecond) {
		}
		return avisos.Load()
	}
	ctx := context.Background()
	c.seguir(ctx)
	esperar()
	for range 3 { // la app vuelve al primer plano
		c.seguir(ctx)
		esperar()
	}
	if a := avisosHasta(1); intentos != 1 || !c.pideEntrar.Load() || a != 1 {
		t.Fatalf("al volver tres veces al primer plano se repitió la creación %d veces (pide volver a entrar: %v, avisos: %d)", intentos, c.pideEntrar.Load(), a)
	}

	// La persona vuelve a entrar: se repite una vez, sale bien y el aviso se quita.
	entradas++
	respuesta = nil
	c.seguir(ctx)
	esperar()
	if a := avisosHasta(2); intentos != 2 || c.pideEntrar.Load() || a != 2 {
		t.Fatalf("tras volver a entrar: %d intentos, pide volver a entrar: %v, avisos: %d", intentos, c.pideEntrar.Load(), a)
	}

	// Otra vez sin identificación reciente (otra organización), y otra app de la suite
	// vuelve a entrar y monta la credencial: esta deja de esperar sin pedir nada.
	e.identidad.Organization = "beta"
	respuesta = reauth
	c.seguir(ctx)
	esperar()
	if intentos != 3 || !c.pideEntrar.Load() {
		t.Fatalf("otra organización sin identificación reciente: %d intentos, pide volver a entrar: %v", intentos, c.pideEntrar.Load())
	}
	montadaPorOtra = true
	c.seguir(ctx)
	esperar()
	if intentos != 3 || c.pideEntrar.Load() {
		t.Fatalf("con la credencial montada por otra app: %d intentos, pide volver a entrar: %v", intentos, c.pideEntrar.Load())
	}

	// Cerrar sesión quita el aviso.
	montadaPorOtra, respuesta = false, reauth
	e.identidad.Organization = "gamma"
	c.seguir(ctx)
	esperar()
	c.retirar = func(context.Context, estadoDriveSistema) error { return nil }
	e = estadoDriveSistema{}
	c.seguir(ctx)
	if c.pideEntrar.Load() {
		t.Fatal("sin sesión sigue pidiendo volver a entrar")
	}
}
