// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// TestLaPurgaSinAdmisionBarreLosNombresQueDaSytueID: Cloud y Pages tienen cola de
// objetos y no admisión de ámbito, así que no saben qué nombres absorbió el tenant
// que se purga. Se los da Sytue ID, y la base solo manda barrer los que ya no
// guardan ninguna fila suya: un nombre que aún tiene filas aquí no es un resto, y
// sus objetos se quedan (en la duda no se borra). Lo que no es un slug, tampoco.
func TestLaPurgaSinAdmisionBarreLosNombresQueDaSytueID(t *testing.T) {
	t.Parallel()
	const (
		absorbida = "absorbida"
		conFilas  = "con-filas"
	)
	for _, svc := range []string{"cloud", "pages"} {
		t.Run(svc, func(t *testing.T) {
			ctx := context.Background()
			e := esquemasPurga[svc]
			h := pgtest.New(t, e.fsys, e.dir)
			admin := h.PoolSinRLS(t)
			for _, slug := range []string{sePurga, conFilas} {
				for _, q := range e.siembra {
					if _, err := admin.Exec(ctx, q, slug); err != nil {
						t.Fatalf("sembrar %s: %v\n%s", slug, err, q)
					}
				}
			}

			nombres := []string{conFilas, absorbida, "../fuera", sePurga, absorbida}
			e1 := purgarEnServicioConAbsorbidos(ctx, sePurga, nombres, svc, store.ProgresoServicio{}, abrirUna(h.Pool), true)
			if e1.Error != "" || e1.Retenido != "" || !e1.BaseVacia || !e1.EsperaObjetos {
				t.Fatalf("purga: %+v", e1)
			}
			if !slices.Equal(e1.Absorbidos, []string{absorbida}) {
				t.Fatalf("absorbidos en el progreso: %v; quiero solo %s", e1.Absorbidos, absorbida)
			}

			alm := &almacenAnotado{}
			w := purgatenant.Trabajador{
				DB: h.Pool, Almacen: alm,
				PrefijosDeAbsorbido: func(n string) []string { return []string{"backups/" + n + "/"} },
			}
			if n, err := w.Pasada(ctx); err != nil || n != 1 {
				t.Fatalf("trabajador: %d, %v", n, err)
			}
			if !slices.Equal(alm.tenants, []string{sePurga}) {
				t.Fatalf("el trabajador barrió %v", alm.tenants)
			}
			// Los prefijos que el propio gancho de la base anota van aparte: Pages
			// deja `shared/sitios/<id>/` del sitio sembrado, y ReclamarPurgasDeObjetos
			// lee las claves por orden, así que ese sale el primero. Lo que se compara
			// es lo que viene del nombre absorbido.
			var propios, deAbsorbidos []string
			for _, p := range alm.prefijos {
				if strings.HasPrefix(p, "shared/sitios/") {
					propios = append(propios, p)
					continue
				}
				deAbsorbidos = append(deAbsorbidos, p)
			}
			if quiero := []string{"tenants/" + absorbida + "/", "backups/" + absorbida + "/"}; !slices.Equal(deAbsorbidos, quiero) {
				t.Fatalf("prefijos barridos de lo absorbido: %v; quiero %v", deAbsorbidos, quiero)
			}
			if quiero := map[string]int{"cloud": 0, "pages": 1}[svc]; len(propios) != quiero {
				t.Fatalf("prefijos propios del gancho: %v; quiero %d", propios, quiero)
			}
			if quedan, err := merge.LeftoversIn(ctx, h.Pool, svc, conFilas); err != nil || len(quedan) == 0 {
				t.Fatalf("la purga tocó las filas del nombre que aún las tiene: %v, %v", quedan, err)
			}
		})
	}
}
