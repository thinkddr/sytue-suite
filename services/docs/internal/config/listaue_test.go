// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package config

import (
	"encoding/pem"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza/listaprueba"
)

func limpiarListaUE(t *testing.T) {
	t.Helper()
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	for _, k := range []string{
		"SYTUE_DOCS_FIRMA_LISTA_UE", "SYTUE_DOCS_FIRMA_LISTA_UE_ANCLAS", "SYTUE_DOCS_FIRMA_LISTA_UE_URL",
		"SYTUE_DOCS_FIRMA_LISTA_UE_CACHE", "SYTUE_DOCS_FIRMA_RAICES_SISTEMA",
	} {
		t.Setenv(k, "")
	}
}

// Por omisión, ni la lista de la UE ni las raíces del sistema: la verificación se
// queda como estaba, con las anclas del despliegue.
func TestListaUEYRaicesApagadasPorOmision(t *testing.T) {
	limpiarListaUE(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListaUE || cfg.ListaUEAnclas != nil || cfg.RaicesSistema {
		t.Fatalf("lista %v, anclas %d, sistema %v", cfg.ListaUE, len(cfg.ListaUEAnclas), cfg.RaicesSistema)
	}
	// Unas anclas sin encender la lista no la encienden.
	k := listaprueba.NuevaClave(t, "Comisión Europea")
	t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE_ANCLAS", string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: k.Cert.Raw})))
	if cfg, err = Load(); err != nil || cfg.ListaUE {
		t.Fatalf("anclas sin encender: lista %v, %v", cfg.ListaUE, err)
	}
}

// Encendida sin anclas, o con anclas que no son certificados, no arranca.
func TestListaUEEncendidaSinAnclasNoArranca(t *testing.T) {
	for _, anclas := range []string{"", "no es PEM", "-----BEGIN PRIVATE KEY-----\nAQ==\n-----END PRIVATE KEY-----\n"} {
		limpiarListaUE(t)
		t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE", "true")
		t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE_ANCLAS", anclas)
		if _, err := Load(); err == nil {
			t.Errorf("arranca con la lista encendida y anclas %q", anclas)
		}
	}
}

func TestListaUEEncendida(t *testing.T) {
	limpiarListaUE(t)
	k := listaprueba.NuevaClave(t, "Comisión Europea")
	t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE", "true")
	t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE_ANCLAS", string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: k.Cert.Raw})))
	t.Setenv("SYTUE_DOCS_FIRMA_LISTA_UE_CACHE", "/tmp/lista-ue")
	t.Setenv("SYTUE_DOCS_FIRMA_RAICES_SISTEMA", "true")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ListaUE || len(cfg.ListaUEAnclas) != 1 || !cfg.ListaUEAnclas[0].Equal(k.Cert) || cfg.ListaUECarpeta != "/tmp/lista-ue" || !cfg.RaicesSistema {
		t.Fatalf("cfg = lista %v, anclas %d, carpeta %q, sistema %v", cfg.ListaUE, len(cfg.ListaUEAnclas), cfg.ListaUECarpeta, cfg.RaicesSistema)
	}
}
