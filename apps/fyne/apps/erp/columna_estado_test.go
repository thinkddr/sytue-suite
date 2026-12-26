// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import "testing"

// TestLaColumnaDelEstadoDiceEstado: la columna de las insignias (Pagado, Borrador…)
// no tenía rótulo y salía el de respaldo, «Ordenar», que no dice qué hay debajo
// (auditoría del 2026-12-20, erp-lista). Ahora dice «Estado» (`list.status`), como la
// web (`col === 'estado' ? t('list.status')` en ErpApp.tsx).
// VISTO EN ROJO (2026-12-20) con `list.sortBy`.
func TestLaColumnaDelEstadoDiceEstado(t *testing.T) {
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Fase = facturaArnes(), facturasArnes(), Exito
	visto := false
	for _, c := range l.columnasERP() {
		if c.clave == "estado" {
			visto = true
			if c.rotulo != "Estado" {
				t.Errorf("la columna del estado dice %q; quiero «Estado»", c.rotulo)
			}
		}
	}
	if !visto {
		t.Fatal("la factura de prueba no tiene columna de estado")
	}
}
