// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// Lo que la ficha dice de la gente que rodea a un contacto, sacado de la libreta ya
// cargada: quién más trabaja en su organización y quién es la persona de «Relaciones». Es
// `client/entorno.ts` de la web.

// TopeCompaneros es cuántos enseña la ficha: con más, el sitio para verlos es la lista.
const TopeCompaneros = 6

func claveDeNombre(s string) string { return buscar.Plegar(strings.TrimSpace(s)) }

// companeros son los demás contactos con la misma organización, en el orden de la libreta.
func companeros(c api.Contact, libreta []api.Contact) []api.Contact {
	org := claveDeNombre(c.Organization)
	if org == "" {
		return nil
	}
	var out []api.Contact
	for _, x := range libreta {
		if x.ID != c.ID && claveDeNombre(x.Organization) == org {
			out = append(out, x)
		}
	}
	return out
}

// contactoPorNombre es el contacto que se llama como una persona relacionada. Solo si hay
// UNO: con dos «Ana García» no se sabe cuál es, y abrir la que no es peor que no enlazar.
func contactoPorNombre(nombre string, libreta []api.Contact) *api.Contact {
	n := claveDeNombre(nombre)
	if n == "" {
		return nil
	}
	var hay *api.Contact
	for i := range libreta {
		if claveDeNombre(libreta[i].DisplayName()) != n {
			continue
		}
		if hay != nil {
			return nil
		}
		hay = &libreta[i]
	}
	return hay
}

// yaGuardado es quién tiene ya uno de estos correos o teléfonos: el aviso de «ya existe»
// del formulario. El teléfono se compara por sus nueve últimos dígitos, para que
// «600 11 22 33» y «+34 600 11 22 33» sean el mismo; con menos de seis no se compara.
func yaGuardado(correos, telefonos []string, libreta []api.Contact) *api.Contact {
	cola := func(t string) string {
		d := soloDigitos(t)
		return d[max(len(d)-9, 0):]
	}
	correo := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	buscados, numeros := map[string]bool{}, map[string]bool{}
	for _, c := range correos {
		if c = correo(c); c != "" {
			buscados[c] = true
		}
	}
	for _, t := range telefonos {
		if t = cola(t); len(t) >= 6 {
			numeros[t] = true
		}
	}
	if len(buscados)+len(numeros) == 0 {
		return nil
	}
	i := slices.IndexFunc(libreta, func(c api.Contact) bool {
		return slices.ContainsFunc(c.Emails, func(e api.ContactEmail) bool { return buscados[correo(e.Email)] }) ||
			slices.ContainsFunc(c.Phones, func(t api.ContactPhone) bool { return numeros[cola(t.Phone)] })
	})
	if i < 0 {
		return nil
	}
	return &libreta[i]
}

// movilDe es el teléfono al que llega un SMS: con un fijo o un fax no se ofrece.
func movilDe(c api.Contact) string {
	for _, t := range telefonosTipados(c) {
		if tipo := strings.ToLower(t.tipo); tipo == "cell" || tipo == "mobile" {
			return t.valor
		}
	}
	return ""
}
