// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build !js

package sesion

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// reubicacionDe deja en el App Group la reubicación del diario de Matrix de `app`
// terminada (retired), como la dejaba la fábrica nativa de Matrix al abrirlo, con un
// pendiente de `owner` en el destino.
func reubicacionDe(t *testing.T, suite *Suite, app, owner string) string {
	t.Helper()
	source := t.TempDir()
	t.Cleanup(func() { _ = os.Chmod(source, 0o700) })
	if _, err := offline.OpenContext(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	target, err := directorioAlmacenAplicacion(app)
	if err != nil {
		t.Fatal(err)
	}
	witness, err := suite.TestigoTrabajo(t.Context(), storage.Scope{Tenant: "acme", Subject: "ana", Product: "notes"})
	if err != nil {
		t.Fatal(err)
	}
	journal, err := offline.RelocateJournalContext(t.Context(), source, target, witness.Exclusivo)
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.Write(owner, storage.PendingUploadsNamespace, "pending", "matrix"); err != nil {
		t.Fatal(err)
	}
	return target
}

// Y en la propia app: su almacén de siempre (la caché HTTP y la cola y los borradores
// de Notepads) no puede quedarse sin abrir porque la reubicación que lo iba a mover no
// la termina nadie. Mientras la caché de siempre no esté sellada, sigue siendo la suya;
// sellada, lo es el destino. Mail y Rooms siguen esperando a su fábrica.
//
// VISTO EN ROJO (2026-12-06): copying: el almacén de la app no abre  offline: pending journal cannot be safely enumerated.
func TestElAlmacenDeUnaAppSinMatrixNoEsperaASuReubicacion(t *testing.T) {
	for _, caso := range []struct {
		nombre   string
		copying  bool
		esperado func(source, target string) string
	}{
		{"copying", true, func(source, _ string) string { return source }},
		{"archivo dañado", false, func(_, target string) string { return target }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			suite, _, _ := privateSuiteFixture(t)
			source := t.TempDir()
			t.Cleanup(func() { _ = os.Chmod(source, 0o700) })
			store, err := offline.OpenContext(t.Context(), source)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Write("ana/acme", notas.EspacioCapturas, "captura", "texto que no es de Matrix"); err != nil {
				t.Fatal(err)
			}
			target, err := directorioAlmacenAplicacion("calendar")
			if err != nil {
				t.Fatal(err)
			}
			witness, err := suite.TestigoTrabajo(t.Context(), storage.Scope{Tenant: "acme", Subject: "ana", Product: "notes"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := offline.RelocateJournalContext(t.Context(), source, target, witness.Exclusivo); err != nil {
				t.Fatal(err)
			}
			if caso.copying {
				// A medias: la caché de siempre aún sin sellar y el manifiesto en copying.
				if err := os.Chmod(source, 0o700); err != nil {
					t.Fatal(err)
				}
				manifest := filepath.Join(filepath.Dir(target), ".journal-relocation-v1.json")
				raw, err := os.ReadFile(manifest)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(manifest, bytes.Replace(raw, []byte(`"phase":"retired"`), []byte(`"phase":"copying"`), 1), 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				retained := filepath.Join(filepath.Dir(target), "retained")
				directories, err := os.ReadDir(retained)
				if err != nil || len(directories) != 1 {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(retained, directories[0].Name(), "unknown.tmp"), []byte{0x01}, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := directorioReubicado(t.Context(), "mail", source, target); err == nil {
				t.Fatal(caso.nombre + ": la duda de Mail dejó de esperar a su fábrica")
			}
			dir, err := directorioReubicado(t.Context(), "calendar", source, target)
			if err != nil {
				t.Fatal(caso.nombre+": el almacén de la app no abre ", err)
			}
			if dir != caso.esperado(source, target) {
				t.Fatal(caso.nombre+": almacén equivocado", dir)
			}
			opened, err := offline.OpenContext(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			var text string
			if found, err := opened.Read("ana/acme", notas.EspacioCapturas, "captura", &text); err != nil || !found || text != "texto que no es de Matrix" {
				t.Fatal(caso.nombre+": la captura de Notepads no se lee", found, err)
			}
		})
	}
}

// Una reubicación del diario de Matrix que se quedó a medias (copying o verified) o
// cuyo archivo o destino se dañó solo la termina la fábrica nativa de Matrix, y desde
// la 0091 ningún producto salvo Mail y Rooms la abre. Sin esto, cada Salir de
// cualquier app recorría ese directorio, recibía ErrPendingJournal y la sesión no se
// podía cerrar en ningún sitio, ni descartando. Lo de Mail y Rooms sigue cerrado
// (TestClosedRelocationUncertaintyBlocksGlobalLogoutWithoutOpeningItsSource).
//
// VISTO EN ROJO (2026-12-06): copying: PendientesSalida 0 offline: pending journal cannot be safely enumerated.
func TestUnaReubicacionDeMatrixRetiradaNoRetieneLaSalida(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		danar  func(t *testing.T, target string)
	}{
		{"copying", func(t *testing.T, target string) {
			manifest := filepath.Join(filepath.Dir(target), ".journal-relocation-v1.json")
			raw, err := os.ReadFile(manifest)
			if err != nil {
				t.Fatal(err)
			}
			copying := bytes.Replace(raw, []byte(`"phase":"retired"`), []byte(`"phase":"copying"`), 1)
			if bytes.Equal(copying, raw) {
				t.Fatal("el manifiesto no estaba en retired")
			}
			if err := os.WriteFile(manifest, copying, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"archivo dañado", func(t *testing.T, target string) {
			retained := filepath.Join(filepath.Dir(target), "retained")
			directories, err := os.ReadDir(retained)
			if err != nil || len(directories) != 1 {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(retained, directories[0].Name(), "unknown.tmp"), []byte{0x01}, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"destino perdido", func(t *testing.T, target string) {
			if err := os.RemoveAll(target); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			suite, _, _ := privateSuiteFixture(t)
			owner := "acme\x00ana\x00calendar"
			target := reubicacionDe(t, suite, "calendar", owner)
			caso.danar(t, target)
			if count, err := suite.PendientesSalida(); err != nil || count != 0 {
				t.Fatal(caso.nombre+": PendientesSalida", count, err)
			}
			if err := suite.SalirConError(); err != nil {
				t.Fatal(caso.nombre+": la salida no se cerró", err)
			}
			if suite.Sesion.Subject() != "" {
				t.Fatal(caso.nombre + ": la sesión sigue abierta")
			}
			if count, err := offline.CountDirectoryOwner(target, owner, storage.PendingUploadsNamespace); err != nil || count != 0 {
				t.Fatal(caso.nombre+": el diario de Matrix retirado se quedó tras salir", count, err)
			}
		})
	}
}
