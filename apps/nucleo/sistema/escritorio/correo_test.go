// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"errors"
	"slices"
	"testing"
)

// La casilla de Ajustes solo sale si esta app se instaló como candidata: se mira el
// `MimeType` de su entrada y no el de una acción, y en las carpetas del entorno.
//
// VISTO EN ROJO (24-12-2026) buscando el esquema como texto suelto: valía el de otra app que
// abre `x-scheme-handler/mailto-interno`.
func TestQuienSeOfreceParaElCorreo(t *testing.T) {
	for entrada, va := range map[string]bool{
		"[Desktop Entry]\nName=Sytue Mail\nMimeType=x-scheme-handler/sytue-mail;x-scheme-handler/mailto;message/rfc822;\n": true,
		"[Desktop Entry]\nMimeType=x-scheme-handler/mailto\n":                                                              true,
		"[Desktop Entry]\nMimeType=x-scheme-handler/mailto-interno;\n":                                                     false,
		"[Desktop Entry]\nComment=x-scheme-handler/mailto;\n":                                                              false,
		"": false,
	} {
		if ofreceCorreo(entrada) != va {
			t.Errorf("%q: se ofrece = %v", entrada, !va)
		}
	}
	entorno := map[string]string{"XDG_DATA_HOME": "suelta", "XDG_DATA_DIRS": "/opt/x/share::relativa:/usr/share"}
	if got := carpetasDeDatos(func(k string) string { return entorno[k] }, "/casa"); !slices.Equal(got, []string{"/casa/.local/share", "/opt/x/share", "/usr/share"}) {
		t.Errorf("se mira en %q", got)
	}
	if got := carpetasDeDatos(func(string) string { return "" }, "/casa"); !slices.Equal(got, []string{"/casa/.local/share", "/usr/local/share", "/usr/share"}) {
		t.Errorf("sin entorno se mira en %q", got)
	}
}

// Una prueba, o `go run`, no es una app instalada: no hay nada que ofrecer ni que cambiar.
func TestSinInstalarNoHayEnlacesDeCorreo(t *testing.T) {
	const id = "eu.sytue.prueba.que.no.existe"
	if _, err := EnlacesDeCorreo(id); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("sin instalar se puede preguntar: %v", err)
	}
	if err := PedirEnlacesDeCorreo(id, "Prueba"); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("sin instalar se puede pedir: %v", err)
	}
}
