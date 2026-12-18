// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// synapseDeCuentas es un Synapse de prueba con una cuenta humana y otra de
// almacenamiento: cuenta cómo está cada una y qué se le pide.
type synapseDeCuentas struct {
	humana, almacen string
	// existeHumana es false si la cuenta humana no existe (404).
	existeHumana bool
	// cerradas son las cuentas bloqueadas o suspendidas al empezar.
	cerradas map[string]bool
	// fallaCierre hace que el PUT que bloquea conteste 500.
	fallaCierre bool
	pedidas     map[string][]string
	listadas    int
}

func (s *synapseDeCuentas) servir(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_synapse/admin/v2/users" {
			s.listadas++
			encode(t, w, map[string]any{"users": []map[string]string{{"name": s.humana}, {"name": s.almacen}}})
			return
		}
		if strings.HasPrefix(r.URL.Path, "/_synapse/admin/v1/suspend/") {
			mxid := strings.TrimPrefix(r.URL.Path, "/_synapse/admin/v1/suspend/")
			var body map[string]bool
			_ = json.NewDecoder(r.Body).Decode(&body)
			s.pedidas[mxid] = append(s.pedidas[mxid], map[bool]string{true: "suspender", false: "reanudar"}[body["suspend"]])
			encode(t, w, map[string]any{})
			return
		}
		mxid := strings.TrimPrefix(r.URL.Path, "/_synapse/admin/v2/users/")
		switch {
		case strings.HasSuffix(mxid, "/devices"):
			encode(t, w, map[string]any{"devices": []map[string]string{}, "total": 0})
		case mxid == s.humana && !s.existeHumana:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet:
			cerrada := s.cerradas[mxid]
			encode(t, w, map[string]any{"name": mxid, "admin": false, "locked": cerrada, "suspended": cerrada})
		default:
			var body map[string]bool
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["locked"] && s.fallaCierre {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			s.pedidas[mxid] = append(s.pedidas[mxid], map[bool]string{true: "cerrar", false: "abrir"}[body["locked"]])
			encode(t, w, map[string]any{})
		}
	}
}

func nuevoSynapseDeCuentas() *synapseDeCuentas {
	return &synapseDeCuentas{
		humana:       "@sytue_" + subject + ":matrix.sytue.eu",
		almacen:      "@sytue_storage_drive_acme_" + subject + ":matrix.sytue.eu",
		existeHumana: true,
		cerradas:     map[string]bool{},
		pedidas:      map[string][]string{},
	}
}

// Una retirada anota si cierra en Synapse la cuenta humana que estaba abierta,
// para que deshacer su marca sepa que tiene que abrirla otra vez. Se anota antes
// del PUT: si no contesta, Synapse pudo bloquearla igual. No se anota lo que ya
// estaba cerrado (deshacer no abre lo que cerró otra orden), ni las cuentas de
// almacenamiento, que no se reabren al activar sino al volver a usarlas.
//
// VISTO EN ROJO (2026-12-14): sin la anotación, «la humana abierta», «un borrado
// de la humana abierta» y «el cierre no contesta» salían sin anotar; anotando
// después del PUT, «el cierre no contesta» salía sin anotar; sin mirar cómo
// estaba, «la humana ya cerrada» salía anotada; y anotando también en
// RevokeStorageAccess, «solo almacenamiento» salía anotada.
func TestSoloSeAnotaElCierreDeLaCuentaHumanaQueEstabaAbierta(t *testing.T) {
	casos := []struct {
		nombre   string
		preparar func(*synapseDeCuentas)
		estado   string
		quiero   bool
	}{
		{"la humana abierta", func(*synapseDeCuentas) {}, "suspended", true},
		{"un borrado de la humana abierta", func(*synapseDeCuentas) {}, "deleted", true},
		{"el cierre no contesta", func(s *synapseDeCuentas) { s.fallaCierre = true }, "suspended", true},
		{"la humana ya cerrada", func(s *synapseDeCuentas) { s.cerradas[s.humana] = true }, "suspended", false},
		{"solo almacenamiento", func(s *synapseDeCuentas) { s.existeHumana = false }, "suspended", false},
		{"una activación", func(s *synapseDeCuentas) { s.cerradas[s.humana] = true }, "active", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			synapse := nuevoSynapseDeCuentas()
			c.preparar(synapse)
			cliente := testClient(t, synapse.servir(t))
			var cierre domain.CierreEnSynapse
			_ = cliente.SetAccountAccess(domain.ConCierreEnSynapse(t.Context(), &cierre), subject, c.estado)
			if cierre.Cerro() != c.quiero {
				t.Fatalf("%s: anotado %v; quiero %v (pedidas %v)", c.nombre, cierre.Cerro(), c.quiero, synapse.pedidas)
			}
		})
	}
}

// Deshacer la marca abre solo la cuenta humana; las de almacenamiento se
// reabren al volver a usarlas, como tras cualquier activación. Y si la marca no
// se pudo deshacer, se vuelve a cerrar solo la humana, sin anotar nada: no es
// la orden la que cierra.
//
// VISTO EN ROJO (2026-12-14): con CerrarCuentaHumana hecha con SetAccountAccess
// («suspended»), listaba las cuentas de almacenamiento, cerraba la de drive y
// anotaba el cierre.
func TestAbrirYCerrarLaCuentaHumanaNoTocaElAlmacenamiento(t *testing.T) {
	synapse := nuevoSynapseDeCuentas()
	synapse.cerradas[synapse.humana] = true
	cliente := testClient(t, synapse.servir(t))
	if err := cliente.AbrirCuentaHumana(t.Context(), subject); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(synapse.pedidas[synapse.humana], []string{"reanudar", "abrir"}) || len(synapse.pedidas) != 1 || synapse.listadas != 0 {
		t.Fatalf("abrir tocó otra cosa que la cuenta humana: %v, %d listados", synapse.pedidas, synapse.listadas)
	}

	synapse = nuevoSynapseDeCuentas()
	cliente = testClient(t, synapse.servir(t))
	var cierre domain.CierreEnSynapse
	if err := cliente.CerrarCuentaHumana(domain.ConCierreEnSynapse(t.Context(), &cierre), subject); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(synapse.pedidas[synapse.humana], []string{"cerrar", "suspender"}) || len(synapse.pedidas) != 1 || synapse.listadas != 0 {
		t.Fatalf("cerrar tocó otra cosa que la cuenta humana: %v, %d listados", synapse.pedidas, synapse.listadas)
	}
	if cierre.Cerro() {
		t.Fatal("volver a cerrar anotó un cierre de la orden")
	}
}
