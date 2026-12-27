// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package rooms

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

func TestNativeCryptoMessageLabelsDoNotImplyOldOrRecoveredContentIsVerified(t *testing.T) {
	sa, _ := salaDePrueba(t, &servicioFalso{})
	sa.Cifrado = &Cifrado{}
	legacy := sa.mensajeDe(api.RoomsMessage{Body: "old message", Encryption: "legacy"})
	if legacy.Cuerpo == "old message" {
		t.Fatal("legacy content was presented without encryption status")
	}
	recovered := sa.mensajeDe(api.RoomsMessage{Body: "recovered history", MatrixEvent: &api.RoomsMatrixEventRef{RoomID: "!room", EventID: "$event"}})
	if !strings.HasPrefix(recovered.Cuerpo, sa.P.T.T("matrix.senderUnverified", nil)) {
		t.Fatal("recovered history was presented as authenticated")
	}
}

func TestNativeLogoutDropsDecryptedViewsAndDrafts(t *testing.T) {
	sa, _ := salaDePrueba(t, &servicioFalso{})
	sa.mensajes = []api.RoomsMessage{{Body: "private content"}}
	sa.borradores = map[ambito]string{{canal: "channel"}: "private draft"}
	sa.P.Canal.Historial.Mensajes = []Mensaje{{Cuerpo: "private content"}}
	sa.P.Abrir(Canal{ID: "channel", Nombre: "Private"})
	sa.Olvidar()
	if len(sa.mensajes) != 0 || len(sa.borradores) != 0 || len(sa.P.Canal.Historial.Mensajes) != 0 || !sa.P.Canal.sinCanal {
		t.Fatal("logout retained decrypted message/draft state")
	}
}

func TestNativeChannelsLoadWithoutAwaitingMatrixVerification(t *testing.T) {
	srv := &servicioFalso{
		canales: []api.RoomsChannel{{ID: "c1", Name: "general", Kind: "public"}},
	}
	sa, _, _ := salaEn(t, srv, 800)
	// Matrix está configurado pero aún no verificado
	c := NuevoCifrado(sa, &api.Rooms{}, mx.Config{}, nil)
	sa.Cifrado = c
	sa.Arrancar(t.Context())

	if sa.P.Lateral.EstadoCanales != Listo {
		t.Fatalf("EstadoCanales = %v; se esperaba Listo", sa.P.Lateral.EstadoCanales)
	}
	if len(sa.P.Lateral.Canales) == 0 {
		t.Fatal("los canales no cargaron al arrancar la sala")
	}
	if sa.P.Lateral.Canales[0].Nombre != "general" {
		t.Fatalf("canal inesperado: %v", sa.P.Lateral.Canales[0].Nombre)
	}
}

// TestLaBusquedaRechazadaPorElServicioCifradoNoEsUnFallo: el servicio cifrado de
// producción (`mx.RoomsService`) ni pregunta al servidor, lo rechaza con
// `mx.ErrUnsupported`, y la búsqueda acaba como con el 409 de
// TestLaBusquedaConCifradoNoEsUnFallo: explicada, sin «Falló la búsqueda».
// VISTO EN ROJO con rechazadoPorCifrado devolviendo siempre false.
func TestLaBusquedaRechazadaPorElServicioCifradoNoEsUnFallo(t *testing.T) {
	s := servicioConDos()
	s.errBuscar = fmt.Errorf("buscar: %w", mx.ErrUnsupported)
	sa, relojes := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	sa.AbrirPanel(PanelBusqueda)
	l := sa.lista
	test.WidgetRenderer(l)
	l.PonerConsulta("hola")
	relojes[EsperaBusqueda]()
	if !s.pidio("Search(hola)") || l.Estado != SinPermiso || l.textoEstado() == "Falló la búsqueda" {
		t.Errorf("mx.ErrUnsupported deja %v, %q (%v)", l.Estado, l.textoEstado(), s.llamadas)
	}
}

// D4: ConSesion en rooms.Cifrado conecta SalidasSinClave y AnadirPasskey en el panel
// de Matrix para que una cuenta SSO sin clave pueda añadir una passkey desde Rooms.
func TestRoomsCifradoConSesionConectaSalidasPasskey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	sa, _, _ := salaEn(t, &servicioFalso{}, 800)
	s := sesion.Abrir(test.NewApp(), "sytue.eu")
	c := NuevoCifrado(sa, &api.Rooms{}, mx.Config{}, nil)
	c.ConSesion(s)
	if c.SalidasSinClave == nil || c.AnadirPasskey == nil {
		t.Fatalf("ConSesion no conectó las salidas D4 en Rooms: SalidasSinClave=%v AnadirPasskey=%v", c.SalidasSinClave != nil, c.AnadirPasskey != nil)
	}
}
