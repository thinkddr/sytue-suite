// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
)

// La pantalla de una cuenta sale con todos sus servicios. Sytue AI se cayó al pasar Drive a
// la bóveda (a3df339782) y «Resumir» dejó de ofrecerse sin que nada fallara.
//
// VISTO EN ROJO quitando cualquiera de los dos.
func TestLaPantallaDeUnaCuentaLlevaSytueAI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeDrive{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.invalid")
	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Drive")
	defer w.Close()
	screen, data, account, err := pantallaPrivada(t.Context(), s, tr, w, nil, nil, sesionPruebaDrive{}, &repoServidorPrueba{})
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Cerrar()
	if screen.IA == nil || screen.Directorio == nil {
		t.Errorf("sin Sytue AI (%v) o sin directorio (%v)", screen.IA, screen.Directorio)
	}
	if !data.Privado() || account.Privado() || screen.Cuenta != account {
		t.Errorf("los datos no van por la bóveda o la cuenta sí: datos %v, cuenta %v", data.Privado(), account.Privado())
	}
}
