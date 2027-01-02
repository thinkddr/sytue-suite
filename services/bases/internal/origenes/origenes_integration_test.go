// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package origenes

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
	"git.sytue.eu/sytue/one/services/bases/db"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
	"git.sytue.eu/sytue/one/services/bases/internal/store"
)

var ana = domain.Actor{Sub: "ana", Tenant: "acme"}

// De punta a punta con una API de verdad: conectar, mirar, traer, actualizar, y qué pasa
// cuando el origen falla o cuando alguien apunta la conexión a otro servidor.
func TestDeUnaAPIALaTabla(t *testing.T) {
	t.Cleanup(ssrfhttp.SetIPPolicyForTest(func(net.IP) bool { return false }))
	var cuerpo atomic.Value
	cuerpo.Store("ciudad;total\nMadrid;1.234,50\nSoria;3\n")
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer inventado" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		_, _ = w.Write([]byte(cuerpo.Load().(string)))
	}))
	defer api.Close()

	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	sellador, err := connectors.NewSealer(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	s := Nuevo(st, sellador, "")
	ctx := context.Background()
	base, err := st.CrearBase(ctx, ana, "Ventas", "")
	if err != nil {
		t.Fatal(err)
	}
	entrada := Entrada{
		Name: "API", Kind: connectors.KindREST, Credentials: &connectors.Credentials{Secret: "inventado"},
		Config: json.RawMessage(`{"base_url":"` + api.URL + `","auth":{"type":"bearer"}}`),
	}
	o, err := s.Crear(ctx, ana, base.ID, entrada)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(o); strings.Contains(string(b), "inventado") || !o.HasCredentials {
		t.Errorf("el origen se devuelve con su secreto: %s", b)
	}
	spec := json.RawMessage(`{"rest":{}}`)
	if m, err := s.Muestra(ctx, ana, o.ID, spec); err != nil || len(m.Rows) != 2 {
		t.Fatalf("muestra: %+v %v", m, err)
	}
	tb, r, err := s.CrearTabla(ctx, ana, o.ID, Pedido{Name: "Totales", Spec: spec, KeyColumn: "ciudad"})
	if err != nil || r.Added != 2 || tb.Fields[1].Kind != domain.TipoNumero {
		t.Fatalf("crear: %+v %+v %v", tb.Fields, r, err)
	}
	cuerpo.Store("ciudad;total\nMadrid;8\nSoria;muchos\n")
	if r, err = s.Refrescar(ctx, ana, tb.ID); err != nil || r.Updated != 2 || r.Rejected != 1 {
		t.Errorf("actualizar: %+v %v", r, err)
	}

	// Cambiar el servidor sin volver a escribir el secreto lo quita; cambiar el nombre, no.
	entrada.Credentials = nil
	entrada.Name = "API de ventas"
	if o, err = s.Cambiar(ctx, ana, o.ID, entrada); err != nil || !o.HasCredentials {
		t.Errorf("cambiar el nombre: %+v %v", o, err)
	}
	entrada.Config = json.RawMessage(`{"base_url":"` + api.URL + `/otra","auth":{"type":"bearer"}}`)
	if o, err = s.Cambiar(ctx, ana, o.ID, entrada); err != nil || o.HasCredentials {
		t.Errorf("con otro destino la credencial tiene que irse: %+v %v", o, err)
	}
	if _, err = s.Refrescar(ctx, ana, tb.ID); Codigo(err) != "upstream" {
		t.Errorf("sin credencial: %v", err)
	}
	f, err := st.ObtenerAlimentacion(ctx, ana, tb.ID)
	if err != nil || f.LastError != "upstream" || f.Running || f.LastOKAt == nil {
		t.Errorf("el fallo tiene que quedar a la vista: %+v %v", f, err)
	}
}

// Sin clave de cifrado no se guarda ningún secreto, y otra base de Sytue no es un origen.
func TestLoQueNoSeGuarda(t *testing.T) {
	s := Nuevo(nil, nil, "")
	_, err := s.Crear(context.Background(), ana, "", Entrada{
		Name: "BD", Kind: connectors.KindMySQL, Credentials: &connectors.Credentials{Secret: "inventado"},
		Config: json.RawMessage(`{"host":"h","database":"d","user":"u"}`),
	})
	if Codigo(err) != "credentials" {
		t.Errorf("sin cifrado: %v", err)
	}
	if _, err = s.Crear(context.Background(), ana, "", Entrada{Name: "B", Kind: connectors.KindBases}); Codigo(err) != "invalid" {
		t.Errorf("otra base: %v", err)
	}
}
