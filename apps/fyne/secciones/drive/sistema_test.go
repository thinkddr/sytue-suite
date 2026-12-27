// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func reauthErr() error {
	return &api.Error{Status: http.StatusForbidden, Body: `{"error":{"code":"app_password_reauth","message":"Creating an app password needs a fresh sign-in."}}`}
}

func traductorDrivePrueba(t *testing.T) *i18n.Translator {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common(), catalogos.Drive())
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// D21: si Drive en el sistema está esperando «Volver a entrar», el diálogo lo enseña al
// abrir y pulsar el botón invoca Reidentificar y oculta el aviso al completarse.
func TestDialogoSistemaMuestraVolverAEntrarYReidentifica(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(tema.Sytue{})
	t.Cleanup(app.Quit)

	var pide atomic.Bool
	pide.Store(true)
	var reauths atomic.Int32
	done := make(chan struct{}, 1)
	ds := nuevoDialogoSistema(configSistema{
		tr:                traductorDrivePrueba(t),
		activo:            func() bool { return true },
		pideVolverAEntrar: pide.Load,
		reidentificar: func(context.Context) error {
			reauths.Add(1)
			pide.Store(false)
			return nil
		},
		alHilo: func(fn func()) {
			fn()
			select {
			case done <- struct{}{}:
			default:
			}
		},
	})
	if ds.reauthCaja.Hidden {
		t.Fatal("con pideVolverAEntrar activo, el diálogo ocultó el aviso «Volver a entrar»")
	}
	ds.reauthBoton.AlPulsar()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Reidentificar no volvió a la UI")
	}
	if reauths.Load() != 1 || !ds.reauthCaja.Hidden {
		t.Fatalf("reauths=%d hidden=%v", reauths.Load(), ds.reauthCaja.Hidden)
	}
}

// D21: si «Abrir Sytue Drive» falla con app_password_reauth, el diálogo enseña «Volver
// a entrar» en lugar del error genérico de conexión, y al pulsarlo reidentifica y vuelve
// a abrir automáticamente.
func TestDialogoSistemaAbrirConReauthOfreceVolverAEntrarYReintenta(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(tema.Sytue{})
	t.Cleanup(app.Quit)

	var intentosAbrir, reauths atomic.Int32
	pasos := make(chan struct{}, 4)
	ds := nuevoDialogoSistema(configSistema{
		tr:     traductorDrivePrueba(t),
		activo: func() bool { return true },
		abrir: func() error {
			if intentosAbrir.Add(1) == 1 {
				return reauthErr()
			}
			return nil
		},
		reidentificar: func(context.Context) error {
			reauths.Add(1)
			return nil
		},
		alHilo: func(fn func()) {
			fn()
			pasos <- struct{}{}
		},
	})
	if !ds.reauthCaja.Hidden {
		t.Fatal("sin reauth pendiente, la caja debía empezar oculta")
	}
	ds.abrir.AlPulsar()
	select {
	case <-pasos:
	case <-time.After(3 * time.Second):
		t.Fatal("abrir no volvió a la UI")
	}
	if ds.reauthCaja.Hidden || !ds.errorTexto.Hidden {
		t.Fatalf("tras app_password_reauth: reauthHidden=%v errorHidden=%v", ds.reauthCaja.Hidden, ds.errorTexto.Hidden)
	}
	ds.reauthBoton.AlPulsar()
	select {
	case <-pasos:
	case <-time.After(3 * time.Second):
		t.Fatal("reidentificar no volvió a la UI")
	}
	if reauths.Load() != 1 || intentosAbrir.Load() != 2 || !ds.reauthCaja.Hidden {
		t.Fatalf("reauths=%d abrir=%d hidden=%v", reauths.Load(), intentosAbrir.Load(), ds.reauthCaja.Hidden)
	}
}
