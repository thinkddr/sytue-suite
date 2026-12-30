// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package espacio

import (
	"net/url"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type abridor struct{ u *url.URL }

func (a *abridor) OpenURL(u *url.URL) error { a.u = u; return nil }

// TestLaIdentidadDeLasAppsDeSiempreSinCuenta: por dentro los enlaces son los de Sytue
// Office; con el sistema, los de la app que está instalada. Y deshecho, todo como estaba.
func TestLaIdentidadDeLasAppsDeSiempreSinCuenta(t *testing.T) {
	mirar := func(esquema, hub, docus, ejecutable, grupo, entra string) {
		t.Helper()
		if got := api.EsquemaOfficeInstalado("docs"); got != esquema {
			t.Errorf("esquema instalado: %q; quiero %q", got, esquema)
		}
		if got := api.EnlaceOfficeInstalado("sytueoffice-docs:/abrir?id=1"); got != esquema+":/abrir?id=1" {
			t.Errorf("enlace instalado: %q", got)
		}
		if got := api.EnlaceOfficeInstalado("https://example.org/sytueoffice-docs"); got != "https://example.org/sytueoffice-docs" {
			t.Errorf("un enlace ajeno cambia: %q", got)
		}
		if Paquete("hub") != hub || Paquete("docus") != docus || Ejecutable("docus") != ejecutable || Grupo() != grupo {
			t.Errorf("paquetes %q y %q, ejecutable %q, grupo %q", Paquete("hub"), Paquete("docus"), Ejecutable("docus"), Grupo())
		}
		u, _ := url.Parse("sytue-docs:/abrir?id=1#f")
		if got := DeEntrada(u).String(); got != entra {
			t.Errorf("entra %q; quiero %q", got, entra)
		}
		if u.Scheme != "sytue-docs" {
			t.Error("DeEntrada toca el enlace que le dan")
		}
		var a abridor
		if err := api.AbrirEnOffice(&a, "sytueoffice-docs:/abrir?id=1"); err != nil || a.u.String() != esquema+":/abrir?id=1" {
			t.Errorf("AbrirEnOffice abre %v (%v)", a.u, err)
		}
	}
	mirar("sytueoffice-docs", "eu.sytue.office.hub", "eu.sytue.office.docus", "sytue-office-docus", GrupoApple, "sytue-docs:/abrir?id=1#f")
	deshacer := Incrustar()
	mirar("sytue-docs", "eu.sytue.one", "eu.sytue.docus", "sytue-docus", "group.eu.sytue.suite", "sytueoffice-docs:/abrir?id=1#f")
	if DeEntrada(nil) != nil {
		t.Error("DeEntrada(nil)")
	}
	otro, _ := url.Parse("mailto:a@example.org")
	if DeEntrada(otro) != otro {
		t.Error("un enlace que no es de la suite cambia")
	}
	deshacer()
	mirar("sytueoffice-docs", "eu.sytue.office.hub", "eu.sytue.office.docus", "sytue-office-docus", GrupoApple, "sytue-docs:/abrir?id=1#f")
}
