// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"fmt"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
)

// Las plantillas de «Crear base» (`lib/plantillas.ts`): unas tablas ya enlazadas, con sus
// campos y sus vistas, para no empezar de cero. Los nombres salen del catálogo en el idioma
// de quien la crea y después son suyos: nada ata la base a la plantilla. Van escritas como
// tablas normales con ids inventados, y `copiarEsquema` las crea y les pone los de verdad.

// plantillas son las que se ofrecen, en el orden del desplegable; claveDePlantilla, su rótulo.
var (
	plantillas       = []string{"clientes", "inventario", "proyectos"}
	claveDePlantilla = map[string]string{
		"clientes": "template.customers", "inventario": "template.stock", "proyectos": "template.projects",
	}
)

type tablaDePlantilla struct {
	tabla  api.BasesTable
	vistas []api.BasesView
}

// tablasDePlantilla son las de una plantilla, las enlazadas primero.
func (p *Pantalla) tablasDePlantilla(cual string) []tablaDePlantilla {
	// Una clave trae varios textos separados por «|» (los campos de una tabla, las opciones
	// de un campo): una por palabra serían cuarenta más en 26 idiomas.
	lista := func(clave string) []string { return strings.Split(p.t(clave), "|") }
	tabla := func(id, clave string, campos ...api.BasesField) tablaDePlantilla {
		nombres := lista(clave)
		for i := range campos {
			c := &campos[i]
			c.ID, c.TableID, c.Name, c.Position = fmt.Sprintf("%s%d", id, i), id, nombres[i+1], i
			if c.Kind == "" {
				c.Kind = api.BasesKindText
			}
		}
		return tablaDePlantilla{tabla: api.BasesTable{ID: id, Name: nombres[0], Fields: campos}}
	}
	conTablero := func(t tablaDePlantilla, campo string) tablaDePlantilla {
		t.vistas = []api.BasesView{{Name: p.t("view.kind.kanban"), Kind: api.BasesKanban, Config: api.BasesViewConfig{GroupBy: campo}}}
		return t
	}
	var (
		texto, correo, telefono = api.BasesField{}, api.BasesField{Kind: api.BasesKindEmail}, api.BasesField{Kind: api.BasesKindPhone}
		numero, fecha           = api.BasesField{Kind: api.BasesKindNumber}, api.BasesField{Kind: api.BasesKindDate}
		importe                 = api.BasesField{Kind: api.BasesKindCurrency, Currency: "EUR"}
	)
	enlace := func(a string) api.BasesField { return api.BasesField{Kind: api.BasesKindLink, LinkTableID: a} }
	eleccion := func(clave string) api.BasesField {
		return api.BasesField{Kind: api.BasesKindSelect, Choices: lista(clave)}
	}
	switch cual {
	case "clientes":
		return []tablaDePlantilla{
			tabla("c", "template.customers.table", texto, correo, telefono, eleccion("template.customers.status"), texto),
			conTablero(tabla("p", "template.orders.table",
				texto, enlace("c"), api.BasesField{Kind: api.BasesKindDate, Default: api.BasesDefaultToday}, importe,
				eleccion("template.orders.status")), "p4"),
		}
	case "inventario":
		return []tablaDePlantilla{
			tabla("s", "template.suppliers.table", texto, correo, telefono),
			tabla("a", "template.items.table", texto, enlace("s"), numero, numero, importe,
				api.BasesField{Kind: api.BasesKindFormula, Formula: "{a2} * {a4}", Result: api.BasesKindNumber}),
		}
	case "proyectos":
		return []tablaDePlantilla{
			tabla("r", "template.projects.table", texto, eleccion("template.projects.status"), fecha),
			conTablero(tabla("k", "template.tasks.table",
				texto, enlace("r"), eleccion("template.tasks.status"), fecha, texto), "k2"),
		}
	}
	return nil
}

// crearPlantilla crea en una base recién creada las tablas de una plantilla. Habla con la
// red: va dentro de `fondo`.
func (p *Pantalla) crearPlantilla(base string, tablas []tablaDePlantilla) error {
	ids := copiatabla.IDs{}
	for _, x := range tablas {
		if _, err := p.copiarEsquema(base, x.tabla.Name, x.tabla, x.vistas, ids); err != nil {
			return err
		}
	}
	return nil
}
