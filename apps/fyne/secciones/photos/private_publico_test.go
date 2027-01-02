// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"net/url"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// D5: con la fuente de Photos retenida (sin presentador autenticado montado), abrir un
// enlace público (/p/<token>) entra en el modo local de AplicacionRegistros y monta el
// presentador público (sin sesión ni acceso a datos privados), mientras que un enlace a
// un álbum privado queda pendiente hasta que se monte la cuenta real.
func TestPhotosEnlacePublicoAbreModoLocalSinCuentaPrivada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDePhotos{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")
	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Photos")
	defer w.Close()

	host, err := newPhotosStorage(s, a, w, tr)
	if err != nil {
		t.Fatalf("newPhotosStorage: %v", err)
	}
	defer host.Close()

	// Enlace a álbum privado: no entra en modo local, queda pendiente.
	privURL, _ := url.Parse("sytue-photos:/albums/alb-1")
	host.atender(privURL)
	if host.presenter.Load() != nil {
		t.Fatal("un enlace privado no debe abrir el presentador público")
	}

	// Enlace público (/p/tok-pub): abre el modo local y monta el presentador público
	// (sin resources ni repository).
	pubURL, _ := url.Parse("sytue-photos:/p/tok-pub")
	host.atender(pubURL)
	cur := host.presenter.Load()
	if cur == nil {
		t.Fatal("un enlace público no montó el presentador en modo local")
	}
	if cur.resources != nil || cur.repository != nil {
		t.Fatal("el presentador público no debe llevar cuenta ni repositorio privado")
	}
	// OpenDriveFile falla cerrado mientras esté montado el presentador público.
	if err := host.OpenDriveFile(t.Context(), api.Apertura{}); err == nil {
		t.Fatal("OpenDriveFile aceptó abrir un fichero de Drive en modo público")
	}
}
