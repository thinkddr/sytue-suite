// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// # Los operadores del buscador (`client/consulta.ts`)
//
// `org:acme`, `label:clientes`, `-has:email`… El texto suelto se busca entero y como
// siempre; los operadores acotan DÓNDE se mira, y un guion delante niega. Los nombres van
// en inglés y no se traducen, como los de Mail. Las dos pasan los mismos casos
// (testdata/consulta.json).

// camposDeConsulta son los operadores; lo que no está aquí es texto.
var camposDeConsulta = []string{"name", "email", "phone", "org", "title", "city", "note", "label", "has"}

// condicion es un operador escrito: el campo, lo que se busca —ya plegado— y si niega.
type condicion struct {
	campo, valor string
	niega        bool
}

// Consulta es lo escrito en el buscador, ya leído.
type Consulta struct {
	// texto es lo que no era un operador, junto y plegado: se busca como una sola aguja.
	texto       string
	condiciones []condicion
}

// Un trozo es `-campo:"con espacios"`, `campo:valor` o una palabra. La comilla sin cerrar
// llega hasta el final: es como está la consulta mientras se escribe.
var trozoDeConsulta = regexp.MustCompile(`(?i)(-?)([a-z]+):(?:"([^"]*)"?|([^\s\p{Z}]*))|[^\s\p{Z}]+`)

// LeerConsulta es `leerConsulta`.
func LeerConsulta(s string) Consulta {
	var q Consulta
	var palabras []string
	for _, m := range trozoDeConsulta.FindAllStringSubmatch(s, -1) {
		campo := strings.ToLower(m[2])
		if !slices.Contains(camposDeConsulta, campo) {
			palabras = append(palabras, m[0])
			continue
		}
		// `org:` a medio escribir no acota todavía: vaciaría la lista en cada tecla.
		if valor := strings.TrimSpace(m[3] + m[4]); valor != "" {
			q.condiciones = append(q.condiciones, condicion{campo, buscar.Plegar(valor), m[1] == "-"})
		}
	}
	q.texto = buscar.Plegar(strings.Join(palabras, " "))
	return q
}

// Vacia dice si la consulta no acota nada.
func (q Consulta) Vacia() bool { return q.texto == "" && len(q.condiciones) == 0 }

// miraEtiquetas dice si algún operador pregunta por las etiquetas, que hay que buscar en
// los grupos: sin él, no se recorren.
func (q Consulta) miraEtiquetas() bool {
	return slices.ContainsFunc(q.condiciones, func(c condicion) bool {
		return c.campo == "label" || c.campo == "has" && c.valor == "label"
	})
}

// casaAlguno busca una aguja ya plegada.
func casaAlguno(aguja string, donde ...string) bool {
	return slices.ContainsFunc(donde, func(s string) bool { return strings.Contains(buscar.Plegar(s), aguja) })
}

// tieneTelefono busca por DÍGITOS, y desde tres: nadie teclea «+34 600 00 00 00» tal y
// como está guardado, y con menos cifras saldría media libreta.
func tieneTelefono(c api.Contact, aguja string) bool {
	d := soloDigitos(aguja)
	return len(d) >= 3 && slices.ContainsFunc(c.Phones, func(t api.ContactPhone) bool {
		return strings.Contains(soloDigitos(t.Phone), d)
	})
}

func correosDeFicha(c api.Contact) []string {
	out := make([]string, len(c.Emails))
	for i, e := range c.Emails {
		out[i] = e.Email
	}
	return out
}

func ciudadesDe(c api.Contact) []string {
	out := make([]string, len(c.Addresses))
	for i, d := range c.Addresses {
		out[i] = d.Locality
	}
	return out
}

// Casa es `casa`: si el contacto, con esas etiquetas, sale en la búsqueda.
func (q Consulta) Casa(c api.Contact, etiquetas []string) bool {
	if q.texto != "" && !casaAlguno(q.texto, c.DisplayName(), c.Organization, c.Nickname, c.Title, c.Note) &&
		!casaAlguno(q.texto, ciudadesDe(c)...) && !casaAlguno(q.texto, correosDeFicha(c)...) && !tieneTelefono(c, q.texto) {
		return false
	}
	for _, x := range q.condiciones {
		if x.cumple(c, etiquetas) == x.niega {
			return false
		}
	}
	return true
}

func (x condicion) cumple(c api.Contact, etiquetas []string) bool {
	switch x.campo {
	case "name":
		return casaAlguno(x.valor, c.DisplayName(), c.Nickname)
	case "email":
		return casaAlguno(x.valor, correosDeFicha(c)...)
	case "phone":
		return tieneTelefono(c, x.valor)
	case "org":
		return casaAlguno(x.valor, c.Organization)
	case "title":
		return casaAlguno(x.valor, c.Title)
	case "city":
		return casaAlguno(x.valor, ciudadesDe(c)...)
	case "note":
		return casaAlguno(x.valor, c.Note)
	case "label":
		return casaAlguno(x.valor, etiquetas...)
	}
	// `has:`
	switch x.valor {
	case "email":
		return len(c.Emails) > 0
	case "phone":
		return len(c.Phones) > 0
	case "address":
		return len(c.Addresses) > 0
	case "label":
		return len(etiquetas) > 0
	case "photo":
		return c.HasPhoto
	case "birthday":
		_, _, _, ok := cumpleDe(c)
		return ok
	}
	return false
}

// etiquetasPorUID es el nombre de las etiquetas de cada contacto, por su UID.
func etiquetasPorUID(grupos []api.ContactGroup) map[string][]string {
	m := map[string][]string{}
	for _, g := range grupos {
		for _, uid := range g.Members {
			m[uid] = append(m[uid], g.Name)
		}
	}
	return m
}
