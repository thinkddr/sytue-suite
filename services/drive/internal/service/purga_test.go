// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// proxyFalso es el proxy de la plataforma con sitios y recursos por id y nombre.
type proxyFalso struct {
	mu       sync.Mutex
	objetos  map[string]string // "/site/7" → nombre
	borrados []string
	caido    bool
}

func (p *proxyFalso) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer llave" {
			t.Errorf("%s %s sin la llave del proxy", r.Method, r.URL.Path)
		}
		if p.caido {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		ruta := strings.TrimPrefix(r.URL.Path, "/v1")
		nombre, ok := p.objetos[ruta]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(respuesta{Message: "no existe"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			data, _ := json.Marshal(map[string]string{"name": nombre})
			_ = json.NewEncoder(w).Encode(respuesta{Data: data, Success: true})
		case http.MethodDelete:
			delete(p.objetos, ruta)
			p.borrados = append(p.borrados, ruta)
			_ = json.NewEncoder(w).Encode(respuesta{Success: true})
		default:
			t.Errorf("petición inesperada: %s %s", r.Method, ruta)
		}
	}
}

func nuevoProxyFalso(t *testing.T, objetos map[string]string) (*tunnelClient, *proxyFalso) {
	t.Helper()
	p := &proxyFalso{objetos: objetos}
	srv := httptest.NewServer(p.handler(t))
	t.Cleanup(srv.Close)
	return newTunnelClient(srv.URL+"/v1", "llave", "org", "domain1", "clientes.example", "https://proxy.example"), p
}

type objetosAnotados struct{ claves []string }

func (o *objetosAnotados) BorrarTenant(context.Context, tenancy.Tenant) (int, error) { return 0, nil }

func (o *objetosAnotados) BorrarPrefijo(context.Context, string) (int, error) { return 0, nil }

func (o *objetosAnotados) BorrarClave(_ context.Context, k string) error {
	o.claves = append(o.claves, k)
	return nil
}

func almacenConTunel(tunel *tunnelClient, objetos purgatenant.Almacen) purgatenant.Almacen {
	s := &Service{router: &blobRouter{tunnel: tunel}}
	return s.AlmacenDePurga(objetos)
}

// TestLaPurgaDesmontaElTunelDelNAS: el túnel de la organización purgada se
// desmonta (recurso y sitio), y el resto de claves van al almacén de objetos.
// VISTO EN ROJO devolviendo el almacén de objetos tal cual: la clave se daba por
// borrada y `nas-<slug>` seguía publicado.
func TestLaPurgaDesmontaElTunelDelNAS(t *testing.T) {
	tunel, p := nuevoProxyFalso(t, map[string]string{"/site/7": "nas-acme", "/resource/70": "nas-acme", "/site/8": "nas-otra"})
	objetos := &objetosAnotados{}
	a := almacenConTunel(tunel, objetos)
	ctx := context.Background()
	for _, k := range []string{"tunel-nas:acme:7:70", "tenants/acme/x"} {
		if err := a.BorrarClave(ctx, k); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(p.borrados, []string{"/resource/70", "/site/7"}) {
		t.Fatalf("desmontado %v", p.borrados)
	}
	if !slices.Equal(objetos.claves, []string{"tenants/acme/x"}) {
		t.Fatalf("al almacén de objetos fue %v", objetos.claves)
	}
	// Repetir la orden es seguro: lo que ya no está cuenta como desmontado.
	if err := a.BorrarClave(ctx, "tunel-nas:acme:7:70"); err != nil {
		t.Fatalf("la segunda vez: %v", err)
	}
}

// TestLaPurgaNoDesmontaElTunelDeOtro: si el id ya es de un sitio con otro nombre
// (el proxy lo reutilizó), no se toca. VISTO EN ROJO sin comprobar el nombre: se
// llevaba el túnel de otra organización.
func TestLaPurgaNoDesmontaElTunelDeOtro(t *testing.T) {
	tunel, p := nuevoProxyFalso(t, map[string]string{"/site/7": "nas-otra", "/resource/70": "nas-otra"})
	if err := almacenConTunel(tunel, &objetosAnotados{}).BorrarClave(context.Background(), "tunel-nas:acme:7:70"); err != nil {
		t.Fatal(err)
	}
	if len(p.borrados) != 0 {
		t.Fatalf("desmontó el túnel de otra organización: %v", p.borrados)
	}
}

// TestLaPurgaDelTunelSinProxyNoSeDaPorHecha: sin llave del proxy, o con el proxy
// caído, el túnel anotado es un error y la orden se queda abierta; una clave mal
// formada también. VISTO EN ROJO devolviendo nil sin cliente y tragándose el
// fallo del proxy.
func TestLaPurgaDelTunelSinProxyNoSeDaPorHecha(t *testing.T) {
	ctx := context.Background()
	if err := almacenConTunel(nil, &objetosAnotados{}).BorrarClave(ctx, "tunel-nas:acme:7:70"); err == nil {
		t.Fatal("sin llave del proxy dio el túnel por desmontado")
	}
	tunel, p := nuevoProxyFalso(t, map[string]string{"/site/7": "nas-acme"})
	p.caido = true
	if err := almacenConTunel(tunel, &objetosAnotados{}).BorrarClave(ctx, "tunel-nas:acme:7:0"); err == nil {
		t.Fatal("con el proxy caído dio el túnel por desmontado")
	}
	p.caido = false
	for _, mala := range []string{"tunel-nas:acme:7", "tunel-nas:ACME:7:70", "tunel-nas:acme:x:70", "tunel-nas:acme:-1:70", "tunel-nas:acme:7:70:1"} {
		if err := almacenConTunel(tunel, &objetosAnotados{}).BorrarClave(ctx, mala); err == nil {
			t.Errorf("aceptó %q", mala)
		}
	}
	if len(p.borrados) != 0 {
		t.Fatalf("desmontó con una clave mala: %v", p.borrados)
	}
}
