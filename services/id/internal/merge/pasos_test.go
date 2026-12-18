// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"errors"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// pasosAnotados son los pasos de MoveService con dobles que apuntan en qué orden se
// llaman.
func pasosAnotados(inventory pg.TenantMergeInventory, inspection pg.ScopeMergeInspection, orden *[]string) pasosDeServicio {
	return pasosDeServicio{
		inventario: func() (pg.TenantMergeInventory, error) {
			*orden = append(*orden, "inventario")
			return inventory, nil
		},
		inspeccionar: func(pg.TenantMergeInventory) (pg.ScopeMergeInspection, error) {
			*orden = append(*orden, "inspeccionar")
			return inspection, nil
		},
		purgar: func(pg.ScopeMergeInspection) ([]pg.PurgedRows, error) {
			*orden = append(*orden, "purgar")
			return []pg.PurgedRows{{Table: "notes_private_storage_snapshot", People: 1, Rows: 2}}, nil
		},
		preparar: func() (string, error) {
			*orden = append(*orden, "preparar")
			return "", nil
		},
		mover: func(_ *ServiceResult, table string, estado bool) error {
			paso := "mover " + table
			if estado {
				paso += " (estado)"
			}
			*orden = append(*orden, paso)
			return nil
		},
	}
}

// El orden de MoveService: la purga de lo muerto va después de comprobar lo que
// bloquea y antes del gancho y de mover. Con algo vivo, o sin contrato en alguna
// tabla, no se borra nada.
//
// VISTO EN ROJO (2026-12-13): con la purga antes de inspeccionar, el orden salía
// «inventario, purgar, inspeccionar…»; y sin cortar ante los bloqueos, se purgaba y
// se movía con una fuente viva en el origen.
func TestMoveServicePurgaLoMuertoDespuesDeComprobarYAntesDeMover(t *testing.T) {
	inventory := pg.TenantMergeInventory{
		Movable:       []string{"notes", "notes_private_storage_snapshot", "notes_private_storage_states"},
		PrivateStates: []string{"notes_private_storage_states"},
	}
	muerta := pg.ScopeMergeInspection{Dead: []pg.DeadScopeRows{{Table: "notes_private_storage_snapshot", Org: "source", Kind: pg.DeadCapture, Rows: 2}}}

	var orden []string
	var res ServiceResult
	if err := recorrerPasos(pasosAnotados(inventory, muerta, &orden), &res); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"inventario", "inspeccionar", "purgar", "preparar",
		"mover notes", "mover notes_private_storage_snapshot", "mover notes_private_storage_states (estado)",
	}
	if !slices.Equal(orden, want) {
		t.Fatalf("orden %v, quería %v", orden, want)
	}
	if len(res.Purged) != 1 || res.Purged[0].Rows != 2 {
		t.Fatalf("lo purgado no llega al resultado: %+v", res.Purged)
	}

	// Algo vivo: ni purga, ni gancho, ni movimiento.
	viva := muerta
	viva.Blockers = []pg.ScopeBoundBlocker{{Table: "notes_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1}}
	orden, res = nil, ServiceResult{}
	err := recorrerPasos(pasosAnotados(inventory, viva, &orden), &res)
	var bound *pg.ScopeBoundError
	if !errors.As(err, &bound) || !errors.Is(err, pg.ErrScopeBoundMerge) || len(bound.Blockers) != 1 {
		t.Fatalf("con algo vivo tenía que parar con los bloqueos: %v", err)
	}
	if !slices.Equal(orden, []string{"inventario", "inspeccionar"}) {
		t.Fatalf("con algo vivo se siguió: %v", orden)
	}

	// Sin contrato en alguna tabla: ni siquiera se inspecciona.
	sinContrato := inventory
	sinContrato.Missing = []string{"bases_private_storage_snapshot"}
	orden = nil
	if err := recorrerPasos(pasosAnotados(sinContrato, muerta, &orden), &ServiceResult{}); err == nil {
		t.Fatal("una tabla sin contrato no paró la fusión")
	}
	if !slices.Equal(orden, []string{"inventario"}) {
		t.Fatalf("sin contrato se siguió: %v", orden)
	}
}
