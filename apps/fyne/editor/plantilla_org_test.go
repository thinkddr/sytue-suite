// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// menuConPlantilla abre «Archivo» contra un servicio que contesta con esa ficha (vacía, 404)
// y devuelve el menú y lo que se le pide y se avisa.
func menuConPlantilla(t *testing.T, ficha string, administra, soloLectura bool, antes func() error) (m *ui.Menu, pedido, avisos *[]string) {
	t.Helper()
	pedido, avisos = &[]string{}, &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		ruta := strings.TrimPrefix(r.URL.Path, "/api/v1")
		switch {
		case r.Method != http.MethodGet:
			*pedido = append(*pedido, strings.TrimSpace(r.Method+" "+ruta+" "+string(cuerpo)))
			w.WriteHeader(http.StatusNoContent)
		case ruta == "/templates" && administra:
			_, _ = io.WriteString(w, `{"templates":[],"can_manage":true}`)
		case ruta == "/templates":
			_, _ = io.WriteString(w, `{"templates":[]}`)
		case ficha != "":
			_, _ = io.WriteString(w, ficha)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	ctx := &Contexto{Tipo: Documento, SoloLectura: soloLectura}
	ctx.PlantillaOrg = &PlantillaOrg{
		Servicio: Servicio{
			Svc: api.NewDocs(srv.URL, nil, srv.Client()), Lanzar: func(f func()) { f() },
			T:      func(k string, _ i18n.Vars) string { return k },
			Avisar: func(_ ui.TonoAviso, titulo string) { *avisos = append(*avisos, titulo) },
		},
		ID: "d1", Antes: func() func() error { return antes },
	}
	b := NuevoBotonArchivo(ctx)
	w := test.NewTempWindow(t, b)
	w.Resize(fyne.NewSize(900, 700))
	b.abrir()
	return b.menu, pedido, avisos
}

// TestLasPlantillasDeLaOrganizacionEnArchivo: cada persona ve lo que puede hacer con ESTE
// documento, entre «Hacer una copia» y «volver»; quien no puede nada, el menú de siempre.
func TestLasPlantillasDeLaOrganizacionEnArchivo(t *testing.T) {
	const marcada = `{"template":{"key":"org:d1","name":"Acta"}`
	for _, c := range []struct {
		nombre, ficha           string
		administra, soloLectura bool
		quiero                  []string
	}{
		{"administra y no es plantilla", "", true, false, []string{"orgTemplate.mark", "orgBlock.mark"}},
		{"ni administra ni es plantilla", "", false, false, nil},
		{"administra, solo lectura", "", true, true, nil},
		{"es plantilla y edita", marcada + `}`, false, false, []string{"orgTemplate.publish"}},
		{"es plantilla y administra", marcada + `,"can_manage":true}`, true, false, []string{"orgTemplate.publish", "orgTemplate.unmark"}},
		{"es plantilla y solo la lee", marcada + `}`, false, true, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			m, _, _ := menuConPlantilla(t, c.ficha, c.administra, c.soloLectura, nil)
			got := textos(m)
			if got[len(got)-1] != "ui.backToList" {
				t.Fatalf("«volver» ya no es la última: %q", got)
			}
			var org []string
			for _, s := range got {
				if strings.HasPrefix(s, "org") {
					org = append(org, s)
				}
			}
			if !slices.Equal(org, c.quiero) {
				t.Errorf("se ofrece %q, quiero %q", org, c.quiero)
			}
		})
	}
}

// TestCadaEntradaDePlantillaPideLoSuyo: la petición de cada una, su aviso, y que lo pendiente
// se guarda antes: si eso falla no se publica una versión a la que le falta lo último escrito.
func TestCadaEntradaDePlantillaPideLoSuyo(t *testing.T) {
	const marcada = `{"template":{"key":"org:d1","name":"Acta"},"can_manage":true}`
	for _, c := range []struct{ clave, ficha, pide, avisa string }{
		{"orgTemplate.mark", "", `PUT /org-templates/d1 {}`, "orgTemplate.msg.marked"},
		{"orgBlock.mark", "", `PUT /org-templates/d1 {"block":true}`, "orgBlock.msg.marked"},
		{"orgTemplate.publish", marcada, `POST /org-templates/d1/versions {}`, "orgTemplate.msg.published"},
		{"orgTemplate.unmark", marcada, `DELETE /org-templates/d1`, "orgTemplate.msg.removed"},
	} {
		pulsar := func(antes func() error) (pedido, avisos []string) {
			m, p, a := menuConPlantilla(t, c.ficha, true, false, antes)
			for _, e := range m.Elementos {
				if it, ok := e.(*ui.ElementoMenu); ok && it.Texto == c.clave {
					it.AlPulsar()
				}
			}
			return *p, *a
		}
		guardado := false
		pedido, avisos := pulsar(func() error { guardado = true; return nil })
		if !guardado || !slices.Equal(pedido, []string{c.pide}) || !slices.Equal(avisos, []string{c.avisa}) {
			t.Errorf("%s: guardado %v, pide %q y avisa %q", c.clave, guardado, pedido, avisos)
		}
		pedido, avisos = pulsar(func() error { return errors.New("conflicto") })
		if len(pedido) != 0 || !slices.Equal(avisos, []string{"orgTemplate.msg.failed"}) {
			t.Errorf("%s sin poder guardar: pide %q y avisa %q", c.clave, pedido, avisos)
		}
	}
}
