// SPDX-License-Identifier: Apache-2.0
package photos

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	privatePhotos "git.sytue.eu/sytue/one/apps/nucleo/photos"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// La galería de una cuenta lleva Sytue AI, que se cayó al pasar al almacenamiento privado
// (3689001ca3) sin que nada fallara. Con repositorio, no: ahí todas son privadas y
// describirlas las sacaría del cifrado sin decirlo (ADR 0098).
//
// VISTO EN ROJO sin asignarla y asignándola también con repositorio.
func TestLaGaleriaDeUnaCuentaLlevaSytueAI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDePhotos{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.invalid")
	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	cuenta := cuentaDePrueba{scope: storage.Scope{Tenant: "acme", Subject: "ada", Product: "photos"}, session: sesionDePrueba{}}
	w := a.NewWindow("Sytue Photos")
	defer w.Close()
	p, err := newPhotosPresenter(a, w, s, tr, almacenPhotos{cuenta: cuenta})
	if err != nil {
		t.Fatal(err)
	}
	if p.app.IA == nil {
		t.Error("la galería se monta sin Sytue AI")
	}
	if ia := (almacenPhotos{cuenta: cuenta, repository: &privatePhotos.Repository{}}).asistente("https://ai.sytue.invalid"); ia != nil {
		t.Error("con repositorio se ofrece describir lo cifrado sin aviso")
	}
}
