// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// conTarea registra una tarea de mentira para «fotos» y la quita al acabar.
func conTarea(t *testing.T, tarea TareaEnFondo) {
	t.Helper()
	RegistrarTareaEnFondo("fotos", tarea)
	t.Cleanup(func() {
		tareasMu.Lock()
		delete(tareas, "fotos")
		tareasMu.Unlock()
	})
}

var fotosSinVentana = SinVentana{Bundle: "eu.sytue.photos", Producto: "fotos", Zona: time.UTC}

// TestTareaSinVentanaConLaSesionGuardada: despertada por TareaFondo, sin `main` ni Suite,
// la tarea registrada del producto corre con la sesión guardada —que habla con los
// servicios con el token de esa sesión— y con la misma clave de cuenta que usa la app
// abierta. Sin tarea registrada, o con un paquete que no es de la suite, no corre nada.
func TestTareaSinVentanaConLaSesionGuardada(t *testing.T) {
	b := nuevoBancoSinVentana(t)
	guardarMovil(t, "ana")
	var vista EnFondo
	conTarea(t, func(ctx context.Context, f EnFondo) Resultado {
		vista = f
		resp, err := api.New(f.URL("photos"), f.Sesion, nil).Do(ctx, api.Request{Method: http.MethodGet, Path: "/x"})
		if err != nil {
			t.Errorf("la tarea no ha podido hablar con el servicio: %v", err)
			return Fallo
		}
		_ = resp.Body.Close()
		return Nuevos
	})
	if r := TareaSinVentana(t.Context(), fotosSinVentana); r != Nuevos {
		t.Fatalf("resultado %v", r)
	}
	if want := IdentidadDeCuenta(urlSinVentana("id"), "ana", ""); vista.Cuenta != want {
		t.Errorf("cuenta %q, quiero %q", vista.Cuenta, want)
	}
	b.mu.Lock()
	tokens := append([]string(nil), b.tokens...)
	b.mu.Unlock()
	if len(tokens) != 1 || tokens[0] != "Bearer acceso-ana" {
		t.Errorf("tokens enviados %q", tokens)
	}
	if r := TareaSinVentana(t.Context(), SinVentana{Bundle: "eu.sytue.photos", Producto: "otra"}); r != SinCambios {
		t.Errorf("sin tarea registrada: %v", r)
	}
	if r := TareaSinVentana(t.Context(), SinVentana{Bundle: "com.ajena.app", Producto: "fotos"}); r != SinCambios {
		t.Errorf("con un paquete ajeno: %v", r)
	}
}

// TestTareaSinVentanaSinSesion: sin nadie que haya entrado, la tarea no corre.
func TestTareaSinVentanaSinSesion(t *testing.T) {
	nuevoBancoSinVentana(t)
	corrio := false
	conTarea(t, func(context.Context, EnFondo) Resultado { corrio = true; return Nuevos })
	if r := TareaSinVentana(t.Context(), fotosSinVentana); r != SinCambios || corrio {
		t.Fatalf("sin sesión: %v, corrió %v", r, corrio)
	}
}

// TestEnFondoAbrirTrabajoPrivado: una tarea sin ventana captura el testigo de trabajo,
// abre el diario cifrado de la bóveda de Photos con la clave de desbloqueo intacta en Auth,
// y su HTTP vinculado deja de entregar tokens en cuanto se pausa el testigo (cierre de sesión).
func TestEnFondoAbrirTrabajoPrivado(t *testing.T) {
	nuevoBancoSinVentana(t)
	clave := bytes.Repeat([]byte{9}, recoverywrap.UnlockKeyLen)
	soltar, err := ajustes.CerrojoSesion(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tok := auth.Tokens{
		Refresh: "r-ana", Subject: "ana", Organizacion: "acme",
		Expiry:     time.Now().Add(time.Hour),
		Desbloqueo: &auth.Desbloqueo{Clave: clave},
	}
	if err := oidcDe(apexSinVentana, true).Almacen().Guardar(tok); err != nil {
		soltar()
		t.Fatal(err)
	}
	soltar()

	var comprobado bool
	tareasMu.Lock()
	anterior, teniaAnterior := tareas["photos"]
	tareasMu.Unlock()
	t.Cleanup(func() {
		tareasMu.Lock()
		if teniaAnterior {
			tareas["photos"] = anterior
		} else {
			delete(tareas, "photos")
		}
		tareasMu.Unlock()
	})
	RegistrarTareaEnFondo("photos", func(ctx context.Context, f EnFondo) Resultado {
		if f.Auth == nil || f.Almacen == nil {
			t.Fatal("EnFondo sin Auth o sin Almacen")
		}
		gotClave, _ := f.Auth.Desbloqueo()
		if !bytes.Equal(gotClave, clave) {
			t.Fatal("la sesión sin ventana no conserva la clave de desbloqueo")
		}
		trabajo, err := f.AbrirTrabajoPrivado(ctx, "drive")
		if err != nil {
			t.Fatalf("AbrirTrabajoPrivado falló: %v", err)
		}
		wantScope := storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}
		if trabajo.Scope != wantScope || trabajo.Journal == nil || !trabajo.Journal.Encrypted() {
			t.Fatalf("trabajo privado incompleto: scope=%+v journal=%v", trabajo.Scope, trabajo.Journal)
		}
		if tok, err := trabajo.HTTP.AccessToken(ctx); err != nil || tok != "acceso-ana" {
			t.Fatalf("HTTP vinculado falló con testigo activo: %q %v", tok, err)
		}
		if err := trabajo.Witness.Pausar(ctx, true); err != nil {
			t.Fatal(err)
		}
		if _, err := trabajo.HTTP.AccessToken(ctx); err == nil {
			t.Fatal("HTTP vinculado siguió dando token con el testigo pausado")
		}
		comprobado = true
		return Nuevos
	})

	if r := TareaSinVentana(t.Context(), SinVentana{Bundle: "eu.sytue.photos", Producto: "photos", Zona: time.UTC}); r != Nuevos || !comprobado {
		t.Fatalf("resultado=%v comprobado=%v", r, comprobado)
	}
}
