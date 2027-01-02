// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

// D4: en el panel de Matrix (Rooms), una cuenta que entra por el SSO de su organización
// sin contraseña de Sytue ni passkey no va sola a Sytue ID (volvería sin clave) y ofrece
// «Añadir una passkey» como acción principal; al pulsarla abre el alta de passkey.
func TestPanelCuentaSSOSinClaveOfreceAnadirPasskey(t *testing.T) {
	c, _ := panelEn(t, 360)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()

	var entradas, altas atomic.Int32
	c.IniciarSesion = func(context.Context, string) error {
		entradas.Add(1)
		return errors.New("no debía ir sola a iniciar sesión")
	}
	c.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
		return api.SalidasDelCandado{PasskeyCreaLaClave: true, ConPasskeys: false}, nil
	}
	c.AnadirPasskey = func(context.Context) error {
		altas.Add(1)
		return errors.New("artificial: volvió sin completar")
	}
	c.diag, c.status = Diagnostico{Paso: PasoCrear}, mx.VerificationStatus{}
	c.AbrirPanel()

	c.custodiar(func(context.Context, *mx.Client, Custodia) (Diagnostico, bool, error) {
		return Diagnostico{}, false, ErrSinDesbloqueo
	})
	esperarLibre(t, c)

	if entradas.Load() != 0 {
		t.Fatalf("sin passkey, el panel fue solo a IniciarSesion (%d veces)", entradas.Load())
	}
	dice := textos(c)
	if !slices.Contains(dice, c.t("vault.addPasskeyBody")) {
		t.Fatalf("falta la explicación de añadir passkey: %q", dice)
	}
	if slices.Contains(dice, c.t("matrix.signIn")) {
		t.Fatalf("sin passkey ni contraseña no debe ofrecer Iniciar sesión: %q", dice)
	}
	anadir := boton(t, c, "vault.addPasskey")
	if anadir.Variante != ui.Primario {
		t.Fatalf("Añadir una passkey tiene variante %v, quería Primario", anadir.Variante)
	}

	anadir.AlPulsar()
	esperarLibre(t, c)
	if altas.Load() != 1 {
		t.Fatalf("pulsar Añadir una passkey no llamó a AnadirPasskey: %d", altas.Load())
	}
}

// D4: una cuenta SSO que YA tiene passkey conserva «Iniciar sesión» (y la ida sola una
// vez), con «Añadir una passkey» como opción secundaria.
func TestPanelCuentaSSOConPasskeyConservaIniciarSesion(t *testing.T) {
	c, _ := panelEn(t, 360)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()

	var entradas atomic.Int32
	c.IniciarSesion = func(context.Context, string) error {
		entradas.Add(1)
		return errors.New("artificial: no volvió")
	}
	c.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
		return api.SalidasDelCandado{PasskeyCreaLaClave: true, ConPasskeys: true}, nil
	}
	c.AnadirPasskey = func(context.Context) error { return nil }
	c.diag, c.status = Diagnostico{Paso: PasoCrear}, mx.VerificationStatus{}
	c.AbrirPanel()

	c.custodiar(func(context.Context, *mx.Client, Custodia) (Diagnostico, bool, error) {
		return Diagnostico{}, false, ErrSinDesbloqueo
	})
	esperarLibre(t, c)
	// Esperar a que termine la ida sola disparada por irSoloAEntrar.
	deadline := time.Now().Add(3 * time.Second)
	for entradas.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	esperarLibre(t, c)
	if entradas.Load() != 1 {
		t.Fatalf("con passkey existente debía ir sola a IniciarSesion una vez: %d", entradas.Load())
	}
	boton(t, c, "matrix.signIn")
	anadir := boton(t, c, "vault.addPasskey")
	if anadir.Variante != ui.Secundario {
		t.Fatalf("Añadir una passkey debía ser Secundario junto a Iniciar sesión: %v", anadir.Variante)
	}
}

// D4: mientras el panel espera al navegador (IniciarSesion o AnadirPasskey), ofrece
// «Cancelar» activo y CancelarEspera / CancelarEsperas corta la espera sin avisar de
// error ni relanzar la ida sola.
func TestPanelCancelarEsperaDelNavegadorYCancelarEsperas(t *testing.T) {
	for _, conGlobal := range []bool{false, true} {
		name := "boton-cancelar"
		if conGlobal {
			name = "CancelarEsperas"
		}
		t.Run(name, func(t *testing.T) {
			c, _ := panelEn(t, 360)
			c.ctx = t.Context()
			c.client = &mx.Client{}
			defer func() { c.client = nil; c.Cerrar() }()

			var avisos atomic.Int32
			c.Avisar = func(string) { avisos.Add(1) }
			esperando := make(chan struct{})
			cancelado := make(chan struct{})
			c.AnadirPasskey = func(ctx context.Context) error {
				close(esperando)
				<-ctx.Done()
				close(cancelado)
				return ctx.Err()
			}
			c.SalidasSinClave = func(context.Context) (api.SalidasDelCandado, error) {
				return api.SalidasDelCandado{PasskeyCreaLaClave: true}, nil
			}
			c.salidas = api.SalidasDelCandado{PasskeyCreaLaClave: true}
			c.diag = Diagnostico{Paso: PasoIniciarSesion}
			c.status = mx.VerificationStatus{HasIdentity: true}
			c.AbrirPanel()

			fyne.DoAndWait(func() { boton(t, c, "vault.addPasskey").AlPulsar() })
			select {
			case <-esperando:
			case <-time.After(3 * time.Second):
				t.Fatal("AnadirPasskey no arrancó")
			}

			var btnCancelar *ui.Boton
			fyne.DoAndWait(func() {
				btnCancelar = boton(t, c, "action.cancel")
				if btnCancelar.Inerte {
					t.Error("el botón Cancelar está inerte mientras se espera al navegador")
				}
			})

			if conGlobal {
				CancelarEsperas()
			} else {
				fyne.DoAndWait(func() { btnCancelar.AlPulsar() })
			}

			select {
			case <-cancelado:
			case <-time.After(3 * time.Second):
				t.Fatal("CancelarEspera no cortó el contexto de espera al navegador")
			}
			esperarLibre(t, c)
			if avisos.Load() != 0 {
				t.Fatalf("cancelar la espera no debe avisar de fallo: %d", avisos.Load())
			}
			fyne.DoAndWait(func() { boton(t, c, "vault.addPasskey") })
		})
	}
}

// D4: CancelarEsperas corta también una PuertaBoveda esperando la vuelta del navegador
// (para que «Salir» no tropiece con sesion.ErrTransicionPrivada).
func TestCancelarEsperasCortaPuertaBoveda(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SoloConBoton = false
	b.clave = nil
	esperando := make(chan struct{}, 1)
	cancelado := make(chan struct{})
	b.entrar = func(ctx context.Context) error {
		esperando <- struct{}{}
		<-ctx.Done()
		close(cancelado)
		return ctx.Err()
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaAbriendo {
		t.Fatalf("sin clave va sola a Sytue ID: %v", got)
	}
	select {
	case <-esperando:
	case <-time.After(3 * time.Second):
		t.Fatal("PuertaBoveda no entró en espera al navegador")
	}
	CancelarEsperas()
	select {
	case <-cancelado:
	case <-time.After(3 * time.Second):
		t.Fatal("CancelarEsperas no cortó la espera de PuertaBoveda")
	}
	if got := b.esperar(); got != BovedaEntrar {
		t.Fatalf("tras CancelarEsperas: estado=%v, quería BovedaEntrar", got)
	}
}
