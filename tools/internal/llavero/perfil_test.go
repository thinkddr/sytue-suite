// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// PerfilIOSVerificado autentica el perfil con tools/internal/perfilcms (aquí el
// CMS se cambia por el perfil ya leído) y valida sus derechos con el código real:
// el grupo de la suite y el Keychain del equipo de la ficha, solo para apps del
// catálogo.
func TestPerfilIOSVerificadoValidaElPerfilYSoloAceptaElCatalogo(t *testing.T) {
	raiz := t.TempDir()
	fyne := filepath.Join(raiz, "apps", "fyne")
	ficheros := map[string]string{
		"appstore/ficha.json":              `{"equipo": "ABCDE12345", "apps": ["contacts"]}`,
		"cmd/contacts/FyneApp.toml":        "[Details]\nID = \"eu.sytue.contacts\"\nName = \"Contactos\"\n",
		"../nucleo/ajustes/grupo_apple.go": "package ajustes\n\nconst GrupoSuite = \"ABCDE12345.eu.sytue.suite\"\n",
		"scripts/.mantener":                "",
	}
	for nombre, contenido := range ficheros {
		ruta := filepath.Join(fyne, nombre)
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SYTUE_APPLE_FYNE", fyne)
	perfil := func() map[string]any {
		return map[string]any{
			"UUID": "11111111-2222-3333-4444-555555555555", "TeamIdentifier": []any{"ABCDE12345"}, "Platform": []any{"iOS"},
			"ExpirationDate": time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC),
			"Entitlements": map[string]any{
				"application-identifier":                "ABCDE12345.eu.sytue.contacts",
				"com.apple.security.application-groups": []any{"group.eu.sytue.suite"},
				"keychain-access-groups":                []any{"ABCDE12345.*"},
			},
		}
	}
	var leido any
	var errLectura error
	var llamadas []string
	previo := leerPerfil
	t.Cleanup(func() { leerPerfil = previo })
	leerPerfil = func(ruta, plataforma string) (any, error) {
		llamadas = append(llamadas, ruta+" "+plataforma)
		return leido, errLectura
	}
	verificar := func(appid string) (uuid string, err error) {
		defer atrapar(&err)
		return PerfilIOSVerificado("/job/perfiles-apple/p.mobileprovision", appid), nil
	}
	leido = perfil()
	if uuid, err := verificar("eu.sytue.contacts"); err != nil || uuid != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid %q, %v", uuid, err)
	}
	if len(llamadas) != 1 || llamadas[0] != "/job/perfiles-apple/p.mobileprovision ios" {
		t.Fatalf("lecturas del perfil: %q", llamadas)
	}
	var e *ErrorLlavero
	if _, err := verificar("eu.sytue.otra"); !errors.As(err, &e) || e.Motivo != "perfil_fuera_del_catalogo" {
		t.Fatalf("fuera del catálogo: %v", err)
	}
	sinKeychain := perfil()
	sinKeychain["Entitlements"].(map[string]any)["keychain-access-groups"] = []any{"OTRO123456.*"}
	otroGrupo := perfil()
	otroGrupo["Entitlements"].(map[string]any)["com.apple.security.application-groups"] = []any{"group.eu.sytue.otro"}
	for que, p := range map[string]any{"sin el Keychain de la suite": sinKeychain, "sin el grupo de la suite": otroGrupo, "no es un diccionario": []any{}} {
		leido = p
		if _, err := verificar("eu.sytue.contacts"); TipoDeError(err) != "PerfilInvalido" {
			t.Errorf("%s: %v", que, err)
		}
	}
	leido, errLectura = nil, errors.New("CMS no válido")
	if _, err := verificar("eu.sytue.contacts"); TipoDeError(err) != "PerfilInvalido" {
		t.Fatalf("CMS rechazado: %v", err)
	}
	errLectura = nil
	leido = perfil()
	leido.(map[string]any)["UUID"] = "no-es-uuid"
	if _, err := verificar("eu.sytue.contacts"); !errors.As(err, &e) || e.Motivo != "uuid_perfil_invalido" {
		t.Fatalf("uuid inválido: %v", err)
	}
}
