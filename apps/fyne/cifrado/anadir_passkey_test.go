// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"testing"
	"time"

	fynetest "fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// D4: una cuenta que entra por el SSO de su organización y no tiene clave de
// desbloqueo no la consigue volviendo a entrar: no tiene contraseña de Sytue que la
// cree, y el relevo volvía sin nada. Si Sytue ID dice que una passkey la crearía y la
// cuenta no tiene ninguna (SalidasSinClave), la puerta no va sola a Sytue ID y ofrece
// «Añadir una passkey», que abre el alta con la autorización de la app de vuelta: al
// volver, con la clave que trae, abre sin más pasos.
//
// VISTO EN ROJO (2026-12-14): con los dos campos sin usar, la puerta iba sola a Sytue
// ID (estado BovedaAbriendo, «matrix.unlocking») y el botón de la passkey seguía
// oculto.
func TestPuertaBovedaCuentaSSOSinClaveOfreceAnadirPasskey(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SoloConBoton = false
	b.clave = nil
	entradas, altas, preguntas := 0, 0, 0
	b.entrar = func(context.Context) error { entradas++; return nil }
	b.puerta.cfg.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
		preguntas++
		return api.SalidasDelCandado{PasskeyCreaLaClave: true}, nil
	}
	b.puerta.cfg.AnadirPasskey = func(context.Context) error {
		altas++
		b.clave = claveBoveda(1)
		return nil
	}
	b.puerta.Iniciar(t.Context())
	v := b.puerta.vista
	if got := b.esperar(); got != BovedaEntrar || !v.ofrece(v.anadir) || v.ofrece(v.entrar) || v.pantalla.Descripcion != "vault.addPasskeyBody" {
		t.Fatalf("sin clave y con la passkey como salida: %v, «Añadir» visible=%v, «Iniciar sesión» visible=%v, %q",
			got, v.ofrece(v.anadir), v.ofrece(v.entrar), v.pantalla.Descripcion)
	}
	select {
	case <-b.ui:
		t.Fatal("no va sola a Sytue ID: volvería sin clave")
	case <-time.After(50 * time.Millisecond):
	}
	if entradas != 0 || preguntas != 1 {
		t.Fatalf("entró %d veces y preguntó %d", entradas, preguntas)
	}
	fynetest.Tap(v.anadir)
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || altas != 1 || entradas != 0 {
		t.Fatalf("tras añadir la passkey abre sin más pasos: %v, %d altas, %d entradas", got, altas, entradas)
	}
}

// Si Sytue ID dice que no (la cuenta tiene contraseña, o la clave ya existe y está en
// otro navegador), o no contesta, la puerta hace lo de siempre: «Iniciar sesión». Y con
// la clave en el dispositivo no se pregunta nada.
//
// VISTO EN ROJO (2026-12-14), cambiando la puerta a mano: tomando la respuesta sin
// mirar el error, con «sin red» salía «Añadir» y vault.addPasskeyBody; preguntando sin
// mirar si falta la clave, «con la clave en el dispositivo no hay nada que preguntar».
func TestPuertaBovedaSinLaPasskeyComoSalidaSigueComoSiempre(t *testing.T) {
	for _, respuesta := range []struct {
		salidas api.SalidasDelCandado
		err     error
	}{{api.SalidasDelCandado{ConPasskeys: true}, nil}, {api.SalidasDelCandado{PasskeyCreaLaClave: true}, errors.New("sin red")}} {
		b := nuevoBancoBoveda(t)
		b.clave = nil
		b.puerta.cfg.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) { return respuesta.salidas, respuesta.err }
		b.puerta.cfg.AnadirPasskey = func(context.Context) error { return nil }
		b.puerta.Iniciar(t.Context())
		v := b.puerta.vista
		if got := b.esperar(); got != BovedaEntrar || v.ofrece(v.anadir) || !v.ofrece(v.entrar) || v.pantalla.Descripcion != "matrix.signInBody" {
			t.Fatalf("%+v: %v, «Añadir» visible=%v, «Iniciar sesión» visible=%v, %q", respuesta, got, v.ofrece(v.anadir), v.ofrece(v.entrar), v.pantalla.Descripcion)
		}
	}
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
		t.Error("con la clave en el dispositivo no hay nada que preguntar")
		return api.SalidasDelCandado{PasskeyCreaLaClave: true}, nil
	}
	b.puerta.cfg.AnadirPasskey = func(context.Context) error { return nil }
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("con la clave, abre: %v", got)
	}
}

// Una cuenta SSO que ya tiene una passkey sin sobre (dada de alta en «Mi cuenta» sin
// pasar por /e2e/passkey, o cerrando la pestaña de los códigos) tampoco tiene clave, y
// una passkey nueva la crearía; pero si la que tiene vive en el autenticador del
// navegador, el alta de otra la rechaza (excludeCredentials) con «ya la tienes
// registrada». Entrar con ella sí crea la clave en el relevo. Así que la puerta hace lo
// de siempre —va sola a Sytue ID una vez y luego enseña «Iniciar sesión»— y además
// ofrece «Añadir una passkey», como el aviso del puente con ConPasskeys.
//
// VISTO EN ROJO (2026-12-14): con la puerta mirando solo si una passkey crearía la
// clave (soloLaPasskey devolviendo PasskeyCreaLaClave), «va sola a Sytue ID: 1» (se
// quedaba en BovedaEntrar sin ir); y con solo la ida arreglada, «Iniciar sesión»
// visible=false y "vault.addPasskeyBody".
func TestPuertaBovedaCuentaSSOConPasskeyConservaIniciarSesion(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SoloConBoton = false
	b.clave = nil
	entradas := 0
	b.entrar = func(context.Context) error { entradas++; return nil }
	b.puerta.cfg.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
		return api.SalidasDelCandado{PasskeyCreaLaClave: true, ConPasskeys: true}, nil
	}
	b.puerta.cfg.AnadirPasskey = func(context.Context) error { return nil }
	b.puerta.Iniciar(t.Context())
	// Sin clave va sola a Sytue ID, una vez, como siempre.
	if got := b.esperar(); got != BovedaAbriendo {
		t.Fatalf("sin clave y con una passkey con la que entrar, va sola a Sytue ID: %v", got)
	}
	v := b.puerta.vista
	if got := b.esperar(); got != BovedaEntrar || entradas != 1 || !v.ofrece(v.entrar) || !v.ofrece(v.anadir) || v.pantalla.Descripcion != "matrix.signInBody" {
		t.Fatalf("vuelve sin clave: %v, %d entradas, «Iniciar sesión» visible=%v, «Añadir» visible=%v, %q",
			got, entradas, v.ofrece(v.entrar), v.ofrece(v.anadir), v.pantalla.Descripcion)
	}
}

// Mientras la puerta espera la vuelta del navegador («Iniciar sesión» o «Añadir una
// passkey», hasta quince minutos el alta) enseña «Cancelar»: quien cerró la pestaña,
// canceló el diálogo de la passkey o tiene un autenticador sin PRF no se queda mirando
// «Desbloqueando…» sin ningún botón, con el inicio de sesión de la suite cogido.
// Cancelar corta el contexto de la espera (el de sesion.Suite.entrarCon, que suelta el
// puerto de vuelta y la transición privada) y la puerta vuelve a lo que había, sin ir
// sola a Sytue ID otra vez.
//
// VISTO EN ROJO (2026-12-14): con CancelarEspera sin cortar el contexto, «la puerta no
// terminó» a los diez segundos; y sin el botón, «esperando al navegador: «Cancelar»
// visible=false».
func TestPuertaBovedaCancelarLaEsperaDelNavegador(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SoloConBoton = false
	b.clave = nil
	esperando := make(chan struct{}, 1)
	entradas := 0
	b.entrar = func(ctx context.Context) error {
		entradas++
		esperando <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	}
	b.puerta.Iniciar(t.Context())
	v := b.puerta.vista
	if got := b.esperar(); got != BovedaAbriendo {
		t.Fatalf("sin clave va sola a Sytue ID: %v", got)
	}
	select {
	case <-esperando:
	case <-time.After(10 * time.Second):
		t.Fatal("no llegó a esperar al navegador")
	}
	if v.pantalla.Estado != ui.DesbloqueoNavegador || !v.ofrece(v.dejarDeEsperar) {
		t.Fatalf("esperando al navegador: «Cancelar» visible=%v", v.ofrece(v.dejarDeEsperar))
	}
	fynetest.Tap(v.dejarDeEsperar)
	if got := b.esperar(); got != BovedaEntrar || !v.ofrece(v.entrar) || v.ofrece(v.dejarDeEsperar) || v.pantalla.Codigo != "" {
		t.Fatalf("tras cancelar: %v, «Iniciar sesión» visible=%v, «Cancelar» visible=%v, código=%q",
			got, v.ofrece(v.entrar), v.ofrece(v.dejarDeEsperar), v.pantalla.Codigo)
	}
	select {
	case <-b.ui:
		t.Fatal("tras cancelar no vuelve sola a Sytue ID")
	case <-time.After(50 * time.Millisecond):
	}
	// Y la segunda vez, con el botón, igual.
	fynetest.Tap(v.entrar)
	<-esperando
	fynetest.Tap(v.dejarDeEsperar)
	if got := b.esperar(); got != BovedaEntrar || entradas != 2 {
		t.Fatalf("tras cancelar otra vez: %v, %d entradas", got, entradas)
	}
	// Sin espera no hay nada que cancelar.
	if v.ofrece(v.dejarDeEsperar) {
		t.Fatal("«Cancelar» sin espera al navegador")
	}
}
