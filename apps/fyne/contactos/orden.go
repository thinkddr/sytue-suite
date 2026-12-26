// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"slices"
	"strings"

	"golang.org/x/text/collate"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Ordenar por apellido» (`client/orden.ts`)
//
// La libreta en el orden de la guía de teléfonos, con las cabeceras A–Z por la inicial
// del apellido: quien guarda «Ana García» y «Luis García» los busca juntos, en la G. Un
// contacto sin apellido (una empresa, un «Fontanero») se ordena por su nombre, como en
// Contactos de Apple. «Agrupar por organización» es el tercero: la libreta por empresa, con
// el nombre de cada una de cabecera. Es de quien mira: va al almacén por persona, como en la web va a
// su `localStorage`.

// ClaveOrden es la clave del almacén por persona; «apellido», «organizacion» o nada, que es
// por nombre.
const ClaveOrden = "sytue.contacts.orden"

const (
	ordenNombre       = ""
	ordenApellido     = "apellido"
	ordenOrganizacion = "organizacion"
)

// Almacen es donde se guarda; lo cumple `sesion.PorPersona`. Sin él, por nombre.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// ClaveDeOrden es `claveDeOrden`: el apellido si se ordena por él y lo hay; si no, el
// nombre visible.
func ClaveDeOrden(c api.Contact, porApellido bool) string {
	if a := strings.TrimSpace(c.FamilyName); porApellido && a != "" {
		return a
	}
	return c.DisplayName()
}

// ordenar deja la libreta en el orden del idioma por su clave y, a igualdad, por el
// nombre visible.
func ordenar(lista []api.Contact, l i18n.Locale, porApellido bool) {
	c := cotejador(l)
	slices.SortStableFunc(lista, func(x, y api.Contact) int {
		if n := c.CompareString(ClaveDeOrden(x, porApellido), ClaveDeOrden(y, porApellido)); n != 0 {
			return n
		}
		return c.CompareString(x.DisplayName(), y.DisplayName())
	})
}

// clavesDeOrden son las claves de agrupar por inicial, en el orden de la lista.
func clavesDeOrden(lista []api.Contact, porApellido bool) []string {
	claves := make([]string, len(lista))
	for i, c := range lista {
		claves[i] = ClaveDeOrden(c, porApellido)
	}
	return claves
}

// porOrganizacion devuelve la lista, que llega por nombre, en el orden de sus cabeceras de
// organización; los que no tienen, al final. Es una copia, como porInicial.
func porOrganizacion(lista []api.Contact, l i18n.Locale) []api.Contact {
	// Sin mirar mayúsculas ni tildes (`sensitivity: 'base'`): «Zeta» y «zeta» van bajo la
	// misma cabecera, y dentro de ella la gente sigue por nombre.
	c := cotejador(l, collate.Loose, collate.Numeric)
	fuera := slices.Clone(lista)
	slices.SortStableFunc(fuera, func(x, y api.Contact) int {
		return c.CompareString(strings.TrimSpace(x.Organization), strings.TrimSpace(y.Organization))
	})
	grupos := GruposPorOrganizacion(organizacionesDe(fuera), "")
	out := make([]api.Contact, 0, len(fuera))
	for _, g := range grupos {
		for _, i := range g.Indices {
			out = append(out, fuera[i])
		}
	}
	return out
}

func organizacionesDe(lista []api.Contact) []string {
	out := make([]string, len(lista))
	for i, c := range lista {
		out[i] = c.Organization
	}
	return out
}

// restaurarOrden lee el de quien acaba de entrar.
func (a *App) restaurarOrden() {
	v := ""
	if a.Almacen != nil {
		v = a.Almacen.Leer(ClaveOrden)
	}
	a.Pantalla.PorApellido, a.Pantalla.PorOrganizacion = v == ordenApellido, v == ordenOrganizacion
}

// cambiarOrden es «Ordenar por apellido» / «Ordenar por nombre»; desde «Agrupar por
// organización», lo que ofrece es volver al nombre.
func (a *App) cambiarOrden() {
	if p := a.Pantalla; p.PorApellido || p.PorOrganizacion {
		a.ponerOrden(ordenNombre)
		return
	}
	a.ponerOrden(ordenApellido)
}

// ponerOrden lo guarda, reordena la libreta cargada y repinta.
func (a *App) ponerOrden(orden string) {
	p := a.Pantalla
	p.PorApellido, p.PorOrganizacion = orden == ordenApellido, orden == ordenOrganizacion
	if a.Almacen != nil {
		a.Almacen.Poner(ClaveOrden, orden)
	}
	ordenar(a.todos, p.locale(), p.PorApellido)
	a.repintar()
}
