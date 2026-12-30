// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// conexionMuda deja de entregar lo que llega sin cerrarse: lo que ve un móvil que pasó
// de la wifi a los datos con la app suspendida.
type conexionMuda struct {
	net.Conn
	muda *atomic.Bool
}

func (c conexionMuda) Read(b []byte) (int, error) {
	for {
		n, err := c.Conn.Read(b)
		if err != nil || !c.muda.Load() {
			return n, err
		}
	}
}

func transporteMudo(t *testing.T) (*http.Client, *atomic.Bool, string) {
	t.Helper()
	servidor := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Proto)
	}))
	servidor.EnableHTTP2 = true
	servidor.StartTLS()
	t.Cleanup(servidor.Close)
	base, ok := nuevoTransporte(100*time.Millisecond, 100*time.Millisecond).(*http.Transport)
	if !ok {
		t.Fatal("el transporte por defecto no es el de Go")
	}
	var muda atomic.Bool
	base.TLSClientConfig = &tls.Config{RootCAs: servidor.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs, ServerName: "example.com"} //nolint:gosec,errcheck,forcetypeassert // certificado de httptest
	base.DialContext = func(_ context.Context, red, _ string) (net.Conn, error) {
		c, err := net.Dial(red, servidor.Listener.Addr().String())
		// Solo enmudece la que ya estaba abierta: la siguiente va por la red nueva.
		propia := &muda
		if muda.Load() {
			propia = &atomic.Bool{}
		}
		return conexionMuda{c, propia}, err
	}
	cliente := &http.Client{Transport: base}
	t.Cleanup(cliente.CloseIdleConnections)
	return cliente, &muda, servidor.URL
}

func pedirProto(cliente *http.Client, u string) (string, error) {
	r, err := cliente.Get(u) //nolint:noctx // la prueba mide el plazo del transporte
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(r.Body)
	return string(b), err
}

// VISTO EN ROJO sin HTTP2Config: la segunda petición esperaba el minuto entero.
func TestUnaConexionMuertaNoRetieneLaSiguientePeticion(t *testing.T) {
	cliente, muda, u := transporteMudo(t)
	if proto, err := pedirProto(cliente, u); err != nil || proto != "HTTP/2.0" {
		t.Fatalf("primera: %q %v", proto, err)
	}
	muda.Store(true)
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		_, _ = pedirProto(cliente, u) // puede fallar: quien llama reintenta
	}()
	select {
	case <-hecho:
	case <-time.After(5 * time.Second):
		t.Fatal("la petición sigue esperando en una conexión muerta")
	}
	if proto, err := pedirProto(cliente, u); err != nil || proto != "HTTP/2.0" {
		t.Fatalf("tras descubrirla: %q %v", proto, err)
	}
}

// Al volver a la app no se espera ni eso: las ociosas se sueltan (CerrarOciosas).
func TestCerrarOciosasEstrenaConexion(t *testing.T) {
	cliente, muda, u := transporteMudo(t)
	if _, err := pedirProto(cliente, u); err != nil {
		t.Fatal(err)
	}
	muda.Store(true)
	antes := Transporte
	Transporte = cliente.Transport
	defer func() { Transporte = antes }()
	CerrarOciosas()
	if proto, err := pedirProto(cliente, u); err != nil || proto != "HTTP/2.0" {
		t.Fatalf("al volver: %q %v", proto, err)
	}
}
