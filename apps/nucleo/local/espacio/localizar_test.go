// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package espacio

import (
	"os"
	"path/filepath"
	"testing"
)

// Mirar si alguien trabajó aquí sin cuenta no crea nada, y si lo hizo da el mismo espacio
// que abrió la app: con su carpeta elegida y, en iOS, con sus ajustes en el grupo.
func TestLocalizarNoCreaNada(t *testing.T) {
	t.Setenv("SYTUE_OFFICE_DATOS", "")
	casa := t.TempDir()
	for k, v := range map[string]string{"HOME": "", "USERPROFILE": "", "XDG_CONFIG_HOME": ".config", "XDG_CACHE_HOME": ".cache", "AppData": "AppData", "LocalAppData": "LocalAppData"} {
		t.Setenv(k, filepath.Join(casa, v))
	}
	movil := t.TempDir()
	for _, raiz := range []string{"", movil} {
		if e, err := Localizar(raiz); e != nil || err != nil {
			t.Fatalf("sin nada: %+v %v", e, err)
		}
	}
	for _, d := range []string{casa, movil} {
		if hay, _ := os.ReadDir(d); len(hay) != 0 {
			t.Fatalf("ha creado %v", hay)
		}
	}
	comparar := func(raiz string, quiero *Espacio) {
		t.Helper()
		e, err := Localizar(raiz)
		if err != nil || e == nil || e.ID != quiero.ID || e.Rutas.Datos != quiero.Rutas.Datos || e.ID == "" {
			t.Fatalf("%+v %v; quiero %+v", e, err, quiero)
		}
	}
	abierto, err := Abrir("")
	if err != nil {
		t.Fatal(err)
	}
	comparar("", abierto)
	elegida := filepath.Join(casa, "Mis cosas")
	if err := os.MkdirAll(elegida, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := abierto.GuardarPerfil(Perfil{Nombre: "Yo", Datos: elegida}); err != nil {
		t.Fatal(err)
	}
	abierto, err = Abrir("")
	if err != nil || abierto.Rutas.Datos != elegida {
		t.Fatalf("%+v %v", abierto, err)
	}
	comparar("", abierto)
	// Con el disco de los datos sin conectar no hay nada que ofrecer.
	if err := os.Remove(elegida); err != nil {
		t.Fatal(err)
	}
	if e, err := Localizar(""); e != nil || err != nil {
		t.Errorf("sin la carpeta: %+v %v", e, err)
	}
	enGrupo, err := AbrirMovil(movil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	comparar(movil, enGrupo)
}
