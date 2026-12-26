// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaConsultaEsLaDeLaWeb pasa los casos de testdata/consulta.json, los mismos que
// `client/consulta.test.ts`: un operador que acota distinto en cada una es una búsqueda
// que en el escritorio encuentra a otra gente.
func TestLaConsultaEsLaDeLaWeb(t *testing.T) {
	b, err := os.ReadFile("testdata/consulta.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Fichas []struct {
			ID, Nombre, Apodo, Organizacion, Cargo, Nota string
			Correos, Telefonos, Ciudades, Etiquetas      []string
			Foto, Cumple                                 bool
		}
		Casos []struct {
			Consulta string
			Salen    []string
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Fichas) < 3 || len(v.Casos) < 20 {
		t.Fatalf("faltan vectores: %d fichas y %d casos", len(v.Fichas), len(v.Casos))
	}
	libreta := make([]api.Contact, 0, len(v.Fichas))
	grupos := map[string]*api.ContactGroup{}
	for _, f := range v.Fichas {
		c := persona(f.ID, f.Nombre)
		c.Nickname, c.Organization, c.Title, c.Note, c.HasPhoto = f.Apodo, f.Organizacion, f.Cargo, f.Nota, f.Foto
		for _, x := range f.Correos {
			c.Emails = append(c.Emails, api.ContactEmail{Email: x})
		}
		for _, x := range f.Telefonos {
			c.Phones = append(c.Phones, api.ContactPhone{Phone: x})
		}
		for _, x := range f.Ciudades {
			c.Addresses = append(c.Addresses, api.ContactAddress{Locality: x})
		}
		if f.Cumple {
			d := time.Date(1990, 5, 17, 0, 0, 0, 0, time.UTC)
			c.Birthday = &d
		}
		for _, e := range f.Etiquetas {
			if grupos[e] == nil {
				grupos[e] = &api.ContactGroup{ID: e, Name: e}
			}
			grupos[e].Members = append(grupos[e].Members, c.UID)
		}
		libreta = append(libreta, c)
	}
	etiquetas := make([]api.ContactGroup, 0, len(grupos))
	for _, g := range grupos {
		etiquetas = append(etiquetas, *g)
	}
	for _, x := range v.Casos {
		salen := []string{}
		for _, c := range filtrar(libreta, x.Consulta, nil, false, false, nil, etiquetas) {
			salen = append(salen, c.ID)
		}
		if !iguales(salen, x.Salen) {
			t.Errorf("«%s» encuentra %v y en la web %v", x.Consulta, salen, x.Salen)
		}
	}
}
