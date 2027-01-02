// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
)

func errorReauthHub(codigo string) error {
	return &api.Error{Status: http.StatusForbidden, Body: `{"error":{"code":"` + codigo + `","message":"fresh sign-in required"}}`}
}

func vistaClientesReauth(t *testing.T, identidad *auth.IdentitySnapshot) *Vista {
	t.Helper()
	v := NuevaVista(castellano(t), nil, time.Now())
	v.ConCuenta(&cuentaFalsaReauth{sub: func() string { return identidad.Subject }})
	v.ConCoordenadasClientesExternos(func(context.Context) (api.Coordenadas, error) {
		return coordenadasExternas(), nil
	})
	v.ConAutorizacionClientesExternos(
		func() auth.IdentitySnapshot { return *identidad },
		func(ctx context.Context) context.Context { return ctx },
	)
	v.Ir(AClientesExternos)
	esperar(t, "cargar coordenadas de clientes externos", func() bool {
		v.mu.Lock()
		defer v.mu.Unlock()
		return v.controlClientes.pantalla.Estado == Listo
	})
	t.Cleanup(func() { v.Ir(AInicio); fyne.DoAndWait(func() {}) })
	return v
}

type cuentaFalsaReauth struct {
	sub func() string
}

func (c *cuentaFalsaReauth) Reclamos(context.Context) (autorizacion.Reclamos, error) {
	return autorizacion.Reclamos{Sub: c.sub(), Email: c.sub() + "@empresa.example"}, nil
}
func (*cuentaFalsaReauth) Organizacion() string { return "acme" }

func buscarBotonTexto(objetos []fyne.CanvasObject, texto string) *ui.Boton {
	for _, o := range aplanar(objetos) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == texto {
			return b
		}
	}
	return nil
}

// D21: cuando crear la contraseña de aplicación de un cliente externo (Thunderbird,
// Outlook, Android) devuelve app_password_reauth / passkey_reauth / mfa_reauth, la
// pantalla muestra «Volver a entrar» en vez de un fallo genérico, invoca Reidentificar
// y reintenta limpiamente para la misma cuenta.
func TestClientesExternosPideVolverAEntrarYReintenta(t *testing.T) {
	for _, codigo := range []string{"app_password_reauth", "passkey_reauth", "mfa_reauth"} {
		t.Run(codigo, func(t *testing.T) {
			id := auth.IdentitySnapshot{Issuer: "https://id", Client: "hub", Subject: "ana", Organization: "acme"}
			v := vistaClientesReauth(t, &id)
			var creaciones, reauths atomic.Int32
			v.ConClientes(func(context.Context, Plataforma) (string, error) {
				if creaciones.Add(1) == 1 {
					return "", errorReauthHub(codigo)
				}
				return "clave-nueva-123", nil
			}, nil)
			v.ConReidentificarClientesExternos(func(context.Context) error {
				reauths.Add(1)
				return nil
			})

			d := v.controlClientes.pantalla
			d.Plataforma = Thunderbird
			d.Ir(1)
			v.controlClientes.configurar(Thunderbird)
			esperar(t, "mostrar aviso de reauth", func() bool {
				return !d.Cliente.Creando && d.Cliente.PideVolverAEntrar
			})
			if d.Cliente.Fallo {
				t.Fatal("PideVolverAEntrar no debe mostrarse como fallo genérico")
			}

			r := test.WidgetRenderer(d).(*clientesExternosRenderer)
			btn := buscarBotonTexto(r.Objects(), d.T.T("devices.reauth.action", nil))
			if btn == nil {
				t.Fatal("falta el botón «Volver a entrar» en la pantalla de cliente externo")
			}
			btn.AlPulsar()
			esperar(t, "reidentificar y crear contraseña", func() bool {
				return d.Cliente.Clave == "clave-nueva-123" && !d.Cliente.PideVolverAEntrar
			})
			if reauths.Load() != 1 || creaciones.Load() != 2 {
				t.Fatalf("reauths=%d creaciones=%d", reauths.Load(), creaciones.Load())
			}
		})
	}
}

// D21: si el perfil de Apple (nativo o enlace) devuelve app_password_reauth, enseña
// «Volver a entrar», invoca Reidentificar y reintenta la instalación.
func TestPerfilApplePideVolverAEntrarYReintenta(t *testing.T) {
	id := auth.IdentitySnapshot{Issuer: "https://id", Client: "hub", Subject: "ana", Organization: "acme"}
	v := vistaClientesReauth(t, &id)
	var intentos, reauths, aplicados atomic.Int32
	v.ConPerfilApple(Mac, func(context.Context) (func() error, error) {
		if intentos.Add(1) == 1 {
			return nil, errorReauthHub("app_password_reauth")
		}
		return func() error { aplicados.Add(1); return nil }, nil
	})
	v.ConReidentificarClientesExternos(func(context.Context) error {
		reauths.Add(1)
		return nil
	})

	d := v.controlClientes.pantalla
	d.Plataforma = Mac
	d.Ir(1)
	v.controlClientes.perfilApple(Mac)
	esperar(t, "mostrar aviso de reauth del perfil Apple", func() bool {
		return !d.PerfilCreando && d.PerfilPideVolverAEntrar
	})
	if d.PerfilFallo {
		t.Fatal("PideVolverAEntrar del perfil Apple no debe marcar fallo genérico")
	}

	r := test.WidgetRenderer(d).(*clientesExternosRenderer)
	btn := buscarBotonTexto(r.Objects(), d.T.T("devices.reauth.action", nil))
	if btn == nil {
		t.Fatal("falta el botón «Volver a entrar» en el perfil de Apple")
	}
	btn.AlPulsar()
	esperar(t, "instalar perfil Apple tras reidentificar", func() bool {
		return aplicados.Load() == 1 && !d.PerfilPideVolverAEntrar && !d.PerfilFallo
	})
	if reauths.Load() != 1 || intentos.Load() != 2 {
		t.Fatalf("reauths=%d intentos=%d", reauths.Load(), intentos.Load())
	}
}

// D21 seguridad: si durante «Volver a entrar» la persona inicia sesión con OTRA cuenta,
// nunca se reproduce la creación de contraseña ni el perfil de la cuenta anterior.
func TestVolverAEntrarNuncaReproduceEscrituraEnOtraCuenta(t *testing.T) {
	id := auth.IdentitySnapshot{Issuer: "https://id", Client: "hub", Subject: "ana", Organization: "acme"}
	v := vistaClientesReauth(t, &id)
	var creaciones atomic.Int32
	v.ConClientes(func(context.Context, Plataforma) (string, error) {
		creaciones.Add(1)
		return "", errorReauthHub("app_password_reauth")
	}, nil)
	v.ConReidentificarClientesExternos(func(context.Context) error {
		id.Subject = "bob"
		return nil
	})

	d := v.controlClientes.pantalla
	d.Plataforma = Outlook
	d.Ir(1)
	v.controlClientes.configurar(Outlook)
	esperar(t, "mostrar reauth", func() bool { return d.Cliente.PideVolverAEntrar })
	v.controlClientes.volverAEntrar()
	esperar(t, "recargar pantalla tras cambio de cuenta", func() bool {
		return !d.Reidentificando && d.Paso == 0 && d.Correo == "bob@empresa.example"
	})
	if creaciones.Load() != 1 {
		t.Fatalf("se reprodujo la creación de contraseña tras cambiar de cuenta: %d", creaciones.Load())
	}
}

// D21: «Drive en el sistema» en la pantalla Dispositivos del Hub muestra «Volver a
// entrar» cuando DriveEnSistemaPideVolverAEntrar es verdad o abrir/activar falla con
// app_password_reauth, e invoca Reidentificar al pulsarlo.
func TestDispositivosDriveEnSistemaPideVolverAEntrarYReidentifica(t *testing.T) {
	v := NuevaVista(castellano(t), nil, time.Now())
	v.mostrar(ADispositivos)
	var pide atomic.Bool
	pide.Store(true)
	var reauths atomic.Int32
	v.ConDriveEnSistema(func() bool { return true }, func(bool) error { return nil }, func() error { return nil })
	v.ConReidentificarDriveEnSistema(pide.Load, func(context.Context) error {
		reauths.Add(1)
		pide.Store(false)
		return nil
	})

	r := test.WidgetRenderer(v.disp).(*dispositivosRenderer)
	if !v.disp.DrivePideVolverAEntrar {
		t.Fatal("DrivePideVolverAEntrar debía reflejar el estado inicial")
	}
	btn := buscarBotonTexto(r.Objects(), v.t.T("devices.reauth.action", nil))
	if btn == nil {
		t.Fatal("falta el botón «Volver a entrar» en Dispositivos")
	}
	btn.Tapped(nil)
	esperar(t, "completar Reidentificar en Dispositivos", func() bool {
		return reauths.Load() == 1 && !v.disp.DriveReidentificando && !v.disp.DrivePideVolverAEntrar
	})

	// También si abrir devuelve app_password_reauth después.
	v.ConDriveEnSistema(func() bool { return true }, func(bool) error { return nil }, func() error {
		return errorReauthHub("app_password_reauth")
	})
	v.disp.AlAbrirDrive()
	esperar(t, "activar aviso reauth tras fallo al abrir Drive", func() bool {
		return v.disp.DrivePideVolverAEntrar
	})
}
