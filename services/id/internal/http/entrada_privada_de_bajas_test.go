// SPDX-License-Identifier: Apache-2.0

package http

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// El log y la auditoría de la organización de una entrada privada borrada solo
// llevan números, el producto, el motivo y el tenant: ni claves, ni aparatos, ni
// siquiera qué tablas.
//
// VISTO EN ROJO (2026-12-14): añadiendo las tablas (`"tables": r.PorTabla`) al
// detalle, «detalle con claves [product reason rows tables tenant]»; y sin el
// producto en el log, «log producto = <nil>; quiero "hub"».
func TestElRegistroDeLaEntradaPrivadaSoloLlevaNumeros(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	var auditadas []store.AuditEntry
	r := merge.EntradaPrivadaPurgada{Filas: 6, PorTabla: map[string]int{"private_ingress_devices": 1, "private_ingress_tasks": 5}}
	registrarEntradaPrivada(t.Context(), log, func(e store.AuditEntry) error {
		auditadas = append(auditadas, e)
		return nil
	}, "org-1", "u-1", "hub", "acme", pg.DepartedErasure, r)

	if len(auditadas) != 1 {
		t.Fatalf("%d entradas de auditoría", len(auditadas))
	}
	a := auditadas[0]
	if a.OrgID != "org-1" || a.Action != "org.private_ingress.purged" || a.Target != "u-1" {
		t.Fatalf("entrada %+v", a)
	}
	claves := slices.Sorted(maps.Keys(a.Detail))
	if !slices.Equal(claves, []string{"product", "reason", "rows", "tenant"}) {
		t.Fatalf("detalle con claves %v", claves)
	}
	if a.Detail["rows"] != 6 || a.Detail["product"] != "hub" {
		t.Fatalf("detalle %v", a.Detail)
	}

	var linea map[string]any
	if err := json.Unmarshal(buf.Bytes(), &linea); err != nil {
		t.Fatalf("log: %v (%s)", err, buf.String())
	}
	quiero := map[string]any{"motivo": "erasure", "producto": "hub", "tenant": "acme", "objetivo": "u-1", "filas": 6.0}
	for k, v := range quiero {
		if linea[k] != v {
			t.Errorf("log %s = %#v; quiero %#v", k, linea[k], v)
		}
	}
	delete(linea, "time")
	delete(linea, "level")
	delete(linea, "msg")
	if len(linea) != len(quiero) {
		t.Errorf("el log lleva más de lo que debe: %v", linea)
	}
}
