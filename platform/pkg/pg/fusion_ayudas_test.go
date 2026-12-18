// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// Las ayudas de los ganchos de fusión llegan enteras a la migración que las pide, la
// de bajada las retira, y cada marcador solo vale en su sentido: el de subida en una
// de bajada instalaría lo que se está retirando.
//
// VISTO EN ROJO (2026-12-13): con el marcador de bajada sin `suffix` (que por omisión
// es el de subida), la migración de bajada fallaba con «invalid … marker» y el gancho
// no se podía retirar.
func TestLasAyudasDeFusionSeExpandenEnSuSentido(t *testing.T) {
	src := fstest.MapFS{
		"m/0030_gancho.up.sql":   {Data: []byte("-- cabecera\n" + MarcadorFusionAyudas + "\nCREATE FUNCTION platform_merge_prepare() ...;\n")},
		"m/0030_gancho.down.sql": {Data: []byte(MarcadorFusionAyudasBajada + "\nDROP FUNCTION platform_merge_prepare;\n")},
		"m/0031_mal.up.sql":      {Data: []byte(MarcadorFusionAyudasBajada + "\n")},
	}
	expandido := WithFusionAyudasDDL(src)
	up, err := fs.ReadFile(expandido, "m/0030_gancho.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"sytue_fusion_nombre_con_origen", "sytue_fusion_nombre_libre", "sytue_fusion_descartar_repetidas", "sytue_fusion_apartar_colecciones"} {
		if !strings.Contains(string(up), "CREATE OR REPLACE FUNCTION "+f+"(") {
			t.Errorf("la subida no crea %s", f)
		}
	}
	if strings.Contains(string(up), "-- sytue:fusion-ayudas") || !strings.HasSuffix(string(up), "CREATE FUNCTION platform_merge_prepare() ...;\n") {
		t.Fatalf("la subida no se ha expandido en su sitio:\n%s", up)
	}
	down, err := fs.ReadFile(expandido, "m/0030_gancho.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(down), "DROP FUNCTION IF EXISTS sytue_fusion_nombre_con_origen(") || strings.Contains(string(down), "CREATE") {
		t.Fatalf("la bajada no retira las ayudas:\n%s", down)
	}
	if _, err := fs.ReadFile(expandido, "m/0031_mal.up.sql"); err == nil {
		t.Fatal("el marcador de bajada en una subida no puede expandirse")
	}
}
