// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// D4: NuevaPuertaBovedaDeSesion registra CancelarEsperas en la suite (una sola vez
// aunque se monten varias puertas o paneles), así que mientras la puerta espera al
// navegador, «Cerrar sesión» (AutorizarSalida) corta la espera al instante y el cierre
// no tropieza con sesion.ErrTransicionPrivada.
func TestAutorizarSalidaCancelaEsperaDePuertaBoveda(t *testing.T) {
	s := suiteConCuenta(t)
	// Montar varias veces (y desde una sección) para verificar la deduplicación.
	noop := func(context.Context, *pqvault.Vault) {}
	tr := func(k string) string { return k }
	p1, err := NuevaPuertaBovedaDeSesion(s.Seccion("drive"), "drive", tr, noop)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p1.Cerrar)
	p2, err := NuevaPuertaBovedaDeSesion(s, "mail", tr, noop)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p2.Cerrar)

	esperando := make(chan struct{}, 1)
	cancelado := make(chan struct{})
	p1.cfg.SoloConBoton = true
	// Lo de la interfaz corre en UN hilo, este, como con fyne.Do: hecho donde se pide, la
	// puerta se pintaría a la vez desde la rutina que abre y desde VolverAEntrar.
	interfaz := make(chan func(), 16)
	p1.cfg.Dispatch = func(fn func()) { interfaz <- fn }
	p1.cfg.Clave = func() []byte { return nil }
	p1.cfg.SalidasSinClave = nil
	p1.cfg.Entrar = func(ctx context.Context) error {
		esperando <- struct{}{}
		<-ctx.Done()
		close(cancelado)
		return ctx.Err()
	}
	p1.Iniciar(t.Context())
	tope := time.After(3 * time.Second)
	for p1.Estado() != BovedaEntrar {
		select {
		case fn := <-interfaz:
			fn()
		case <-tope:
			t.Fatalf("estado inicial=%v, quería BovedaEntrar", p1.Estado())
		}
	}

	p1.VolverAEntrar()
	select {
	case <-esperando:
	case <-time.After(3 * time.Second):
		t.Fatal("PuertaBoveda no entró en espera al navegador")
	}

	// «Cerrar sesión» desde el menú llama a AutorizarSalida().
	captured, err := s.AutorizarSalida()
	if err != nil {
		t.Fatalf("AutorizarSalida falló: %v", err)
	}
	select {
	case <-cancelado:
	case <-time.After(3 * time.Second):
		t.Fatal("AutorizarSalida no cortó la espera de PuertaBoveda")
	}
	if err := captured.Cerrar(t.Context(), false); errors.Is(err, sesion.ErrTransicionPrivada) {
		t.Fatalf("Cerrar devolvió ErrTransicionPrivada tras cortar la espera: %v", err)
	}
}

// D4: Panel.ConSesion registra CancelarEsperas en la suite (idempotente), de modo que
// mientras el panel espera la vuelta del navegador (IniciarSesion o AnadirPasskey),
// Suite.AutorizarSalida corta esa espera cleanly.
func TestAutorizarSalidaCancelaEsperaDePanelConSesion(t *testing.T) {
	s := suiteConCuenta(t)
	c, _ := panelEn(t, 360)
	c.ctx = t.Context()
	c.client = &mx.Client{}
	defer func() { c.client = nil; c.Cerrar() }()

	// Llamar varias veces para verificar idempotencia/deduplicación.
	c.ConSesion(s)
	c.ConSesion(s.Seccion("rooms"))
	c.ConSesion(s)

	var avisos atomic.Int32
	c.Avisar = func(string) { avisos.Add(1) }
	esperando := make(chan struct{}, 1)
	cancelado := make(chan struct{})
	c.AnadirPasskey = func(ctx context.Context) error {
		esperando <- struct{}{}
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
		t.Fatal("Panel.AnadirPasskey no arrancó")
	}

	if _, err := s.AutorizarSalida(); err != nil {
		t.Fatalf("AutorizarSalida falló: %v", err)
	}
	select {
	case <-cancelado:
	case <-time.After(3 * time.Second):
		t.Fatal("AutorizarSalida no cortó la espera al navegador del Panel")
	}
	esperarLibre(t, c)
	if avisos.Load() != 0 {
		t.Fatalf("cortar la espera al salir no debía avisar de error: %d", avisos.Load())
	}
}
