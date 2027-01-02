// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// servicioConectores contesta por «MÉTODO ruta» y apunta lo que recibe, con su cuerpo.
func servicioConectores(t *testing.T, respuestas map[string]string) (*Docs, *[]string) {
	t.Helper()
	var visto []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		clave := r.Method + " " + r.URL.Path
		visto = append(visto, clave+" "+string(cuerpo))
		out, ok := respuestas[clave]
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, out)
	}))
	t.Cleanup(srv.Close)
	return NewDocs(srv.URL, nil, nil), &visto
}

func TestConectoresHablaConElServicio(t *testing.T) {
	d, visto := servicioConectores(t, map[string]string{
		"GET /api/v1/connectors/":            `{"connections":[{"id":"c 1","name":"Ventas","kind":"rest","config":{"base_url":"https://a.test"},"has_credentials":true,"can_edit":false},{"id":"x","name":"Rara","kind":"otra"}]}`,
		"POST /api/v1/connectors/":           `{"connection":{"id":"c2","name":"CRM","kind":"bases","config":{},"has_credentials":true}}`,
		"GET /api/v1/connectors/c 1/queries": `{"queries":[{"id":"q1","name":"Mes","spec":{"rest":{"path":"/m"}}},{"id":"q2","name":"Rota","spec":{}}]}`,
	})
	ctx := t.Context()
	cs, err := d.Conexiones(ctx)
	if err != nil || len(cs) != 1 || cs[0].Nombre != "Ventas" || cs[0].Editable() {
		t.Fatalf("conexiones: %+v, %v", cs, err)
	}
	nueva, err := d.CrearConexion(ctx, consulta.FormConexion{Clase: "bases", Nombre: "CRM", Secreto: "sbc_inventado"}.Cuerpo())
	if err != nil || nueva.ID != "c2" {
		t.Fatalf("crear: %+v, %v", nueva, err)
	}
	qs, err := d.ConsultasDe(ctx, "c 1")
	if err != nil || len(qs) != 1 || qs[0].Spec.Rest.Ruta != "/m" {
		t.Fatalf("consultas: %+v, %v", qs, err)
	}
	for _, err := range []error{
		d.RenovarCredencial(ctx, cs[0], "inventado"),
		d.GuardarConsulta(ctx, "c 1", consulta.Guardada{Nombre: "Nueva", Spec: consulta.Spec{Bases: &consulta.Bases{}}}),
		d.GuardarConsulta(ctx, "c 1", qs[0]),
		d.BorrarConsulta(ctx, "c 1", "q1"),
		d.BorrarConexion(ctx, "c 1"),
	} {
		if err != nil {
			t.Error(err)
		}
	}
	quiero := []string{
		"GET /api/v1/connectors/ ",
		`POST /api/v1/connectors/ {"name":"CRM","kind":"bases","config":{},"credentials":{"secret":"sbc_inventado"}}`,
		"GET /api/v1/connectors/c 1/queries ",
		`PATCH /api/v1/connectors/c 1/ {"name":"Ventas","kind":"rest","config":{"base_url":"https://a.test"},"credentials":{"secret":"inventado"}}`,
		`POST /api/v1/connectors/c 1/queries {"name":"Nueva","spec":{"bases":{}}}`,
		`PATCH /api/v1/connectors/c 1/queries/q1 {"name":"Mes","spec":{"rest":{"path":"/m"}}}`,
		"DELETE /api/v1/connectors/c 1/queries/q1 ",
		"DELETE /api/v1/connectors/c 1/ ",
	}
	if !slices.Equal(*visto, quiero) {
		t.Errorf("pide\n%q\nquiero\n%q", *visto, quiero)
	}
}

func TestEjecutarConsulta(t *testing.T) {
	d, visto := servicioConectores(t, map[string]string{
		"POST /api/v1/connectors/execute": `{"columns":[{"name":"a","type":"number"}],"rows":[[1.5],[null]]}`,
	})
	r, err := d.EjecutarConsulta(t.Context(), "c1", consulta.Spec{Postgres: &consulta.Postgres{SQL: "SELECT 1"}})
	if err != nil || len(r.Filas) != 2 || r.Filas[0][0] != 1.5 {
		t.Fatalf("%+v, %v", r, err)
	}
	if (*visto)[0] != `POST /api/v1/connectors/execute {"connection_id":"c1","query":{"postgres":{"sql":"SELECT 1"}}}` {
		t.Errorf("pide %s", (*visto)[0])
	}
	otra, _ := servicioConectores(t, map[string]string{"POST /api/v1/connectors/execute": `{"ok":true}`})
	if _, err := otra.EjecutarConsulta(t.Context(), "c1", consulta.Spec{}); !errors.Is(err, ErrNoEsTabla) {
		t.Errorf("lo que no es una tabla da %v", err)
	}
}

// Un documento que solo vive en el dispositivo no tiene quién guarde la credencial.
func TestSinServicioNoHayConectores(t *testing.T) {
	var d *Docs
	if d.HayConectores() {
		t.Error("sin servicio dice que hay")
	}
	if _, err := d.Conexiones(t.Context()); !errors.Is(err, ErrPrivateDataOnly) {
		t.Errorf("Conexiones: %v", err)
	}
	if _, err := d.EjecutarConsulta(t.Context(), "c", consulta.Spec{}); !errors.Is(err, ErrPrivateDataOnly) {
		t.Errorf("EjecutarConsulta: %v", err)
	}
	if err := d.BorrarConexion(t.Context(), "c"); !errors.Is(err, ErrPrivateDataOnly) {
		t.Errorf("BorrarConexion: %v", err)
	}
}
