// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"slices"
	"strings"
	"testing"
)

var (
	botonArchivar  = Accion{ID: "archivar", Titulo: "Archivar"}
	botonResponder = Accion{ID: "responder", Titulo: "Responder", Texto: true}
)

// TestElAvisoSaleDondeSirvenSusBotones: contestar en el aviso solo se puede en Plasma y por
// freedesktop, así que manda sobre el portal; un aviso sin respuesta va por donde el clic
// sobrevive a cerrar la app. VISTO EN ROJO con el portal por delante de la respuesta.
func TestElAvisoSaleDondeSirvenSusBotones(t *testing.T) {
	plasma := escritorioDeAvisos{portal: true, texto: true}
	gnome := escritorioDeAvisos{gtk: true, portal: true}
	for _, c := range []struct {
		nombre string
		donde  escritorioDeAvisos
		a      []Accion
		quiere caminoDeAviso
	}{
		{"Plasma, contestar", plasma, []Accion{botonResponder}, porFreedesktop},
		{"Plasma, archivar", plasma, []Accion{botonArchivar}, porPortal},
		{"GNOME, contestar", gnome, []Accion{botonResponder}, porGtk},
		{"GNOME, sin botones", gnome, nil, porGtk},
		{"dunst", escritorioDeAvisos{}, []Accion{botonArchivar}, porFreedesktop},
	} {
		if got := c.donde.camino(c.a); got != c.quiere {
			t.Errorf("%s: sale por %d, y se esperaba %d", c.nombre, got, c.quiere)
		}
	}
	if got := sinRespuesta([]Accion{botonResponder, botonArchivar}); len(got) != 1 || got[0] != botonArchivar {
		t.Errorf("sin dónde escribir quedan %+v", got)
	}
}

// TestLaListaDeAccionesDeUnAviso: lo que se le manda al servidor según lo que admite.
// «default» va siempre, o pulsar el aviso no hace nada. VISTO EN ROJO mandando el
// identificador de la respuesta en vez de `inline-reply`, que es el que pinta el campo.
func TestLaListaDeAccionesDeUnAviso(t *testing.T) {
	dos := []Accion{botonResponder, botonArchivar}
	for _, c := range []struct {
		botones, texto bool
		quiere         []string
	}{
		{true, true, []string{"default", "Sytue", "inline-reply", "Responder", "archivar", "Archivar"}},
		{true, false, []string{"default", "Sytue", "archivar", "Archivar"}},
		{false, false, []string{"default", "Sytue"}},
	} {
		if got := accionesFreedesktop("Sytue", dos, c.botones, c.texto); !slices.Equal(got, c.quiere) {
			t.Errorf("con botones=%v y texto=%v se piden %q", c.botones, c.texto, got)
		}
	}
	if a, ok := accionContestada(dos); !ok || a.ID != "responder" {
		t.Errorf("lo escrito contesta a %+v", a)
	}
	if _, ok := accionContestada([]Accion{botonArchivar}); ok {
		t.Error("se contesta a un botón que no pide texto")
	}
	if got := respuestaAcotada("a" + strings.Repeat("ñ", maxRespuesta)); len(got) != maxRespuesta-1 || !strings.HasSuffix(got, "ñ") {
		t.Errorf("una respuesta enorme queda en %d bytes", len(got))
	}
}
