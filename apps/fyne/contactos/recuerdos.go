// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"encoding/json"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Lo que este equipo recuerda de la libreta (`client/recuerdos.ts`)
//
// Las últimas fichas abiertas y los grupos de duplicados que alguien ya miró y no lo son.
// Son de quien mira, como el orden de la lista: van al almacén por persona.

const (
	// ClaveVistos y ClaveDistintos son sus claves del almacén por persona: listas JSON.
	ClaveVistos    = "sytue.contacts.vistos"
	ClaveDistintos = "sytue.contacts.distintos"
	// TopeVistos es cuántas fichas se recuerdan y VistosEnMenu cuántas enseña el menú.
	TopeVistos   = 8
	VistosEnMenu = 5
)

func (a *App) leerRecuerdo(clave string) []string {
	if a.Almacen == nil {
		return nil
	}
	var v []string
	if json.Unmarshal([]byte(a.Almacen.Leer(clave)), &v) != nil {
		return nil // vacío o roto: se empieza de cero
	}
	return v
}

func (a *App) guardarRecuerdo(clave string, v []string) {
	if a.Almacen == nil {
		return
	}
	// Una lista de cadenas no falla al serializarse.
	b, _ := json.Marshal(v)
	a.Almacen.Poner(clave, string(b))
}

// restaurarRecuerdos lee los de quien acaba de entrar.
func (a *App) restaurarRecuerdos() {
	a.vistos, a.distintos = a.leerRecuerdo(ClaveVistos), a.leerRecuerdo(ClaveDistintos)
}

// anotarVisto pone la ficha la primera de «Vistos recientemente», sin repetirla.
func (a *App) anotarVisto(c api.Contact) {
	if c.UID == "" || len(a.vistos) > 0 && a.vistos[0] == c.UID {
		return
	}
	lista := append([]string{c.UID}, slices.DeleteFunc(slices.Clone(a.vistos), func(u string) bool { return u == c.UID })...)
	a.vistos = lista[:min(len(lista), TopeVistos)]
	a.guardarRecuerdo(ClaveVistos, a.vistos)
}

// recientes son los vistos que siguen en la libreta abierta, los que caben en el menú.
func (a *App) recientes() []api.Contact {
	var out []api.Contact
	for _, uid := range a.vistos {
		if i := slices.IndexFunc(a.todos, func(c api.Contact) bool { return c.UID == uid }); i >= 0 {
			if out = append(out, a.todos[i]); len(out) == VistosEnMenu {
				break
			}
		}
	}
	return out
}

// claveDeGrupo es la de un grupo de duplicados: sus UID en orden. Si entra una ficha nueva
// en el grupo la clave cambia y se vuelve a preguntar, que es lo que se quiere.
func claveDeGrupo(g []api.Contact) string {
	uids := make([]string, len(g))
	for i, c := range g {
		uids[i] = c.UID
	}
	slices.Sort(uids)
	return strings.Join(uids, "|")
}

// anotarDistintos es «No son la misma persona»: el grupo deja de proponerse aquí.
func (a *App) anotarDistintos(g []api.Contact) {
	if clave := claveDeGrupo(g); !slices.Contains(a.distintos, clave) {
		a.distintos = append(a.distintos, clave)
		a.guardarRecuerdo(ClaveDistintos, a.distintos)
	}
	a.cuentas.listas = false // el contador del botón se vuelve a hacer
}

// duplicados son los grupos de posibles duplicados sin los descartados.
func (a *App) duplicados() [][]api.Contact {
	return slices.DeleteFunc(GruposDuplicados(a.todos), func(g []api.Contact) bool {
		return slices.Contains(a.distintos, claveDeGrupo(g))
	})
}
