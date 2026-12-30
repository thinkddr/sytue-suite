// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package copiatabla son las reglas para copiar una tabla de Bases en otra nueva: en qué orden se
// crean sus campos, cómo se ponen los ids nuevos en las fórmulas y las vistas, y qué se
// escribe de cada registro. Lo usan «Duplicar tabla» y las plantillas de Bases, y subir a la
// cuenta las bases de este equipo (`local/subir`).
package copiatabla

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// IDs va de los ids viejos (tablas, campos, registros) a los nuevos.
type IDs map[string]string

// Nuevo es el id nuevo de id; el mismo si no se ha copiado.
func (m IDs) Nuevo(id string) string {
	if n, ok := m[id]; ok {
		return n
	}
	return id
}

// Nuevos son los ids nuevos de esa lista.
func (m IDs) Nuevos(ids []string) []string {
	if len(ids) == 0 {
		return nil // «todos» viaja como una lista que falta
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = m.Nuevo(id)
	}
	return out
}

// Sustituir cambia cada `{…}` que esté FUERA de un texto entre comillas; `ok` falso si
// alguna no se resuelve.
func Sustituir(expr string, ref func(dentro string) (string, bool)) (string, bool) {
	var out strings.Builder
	enTexto := false
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if c == '"' {
			enTexto = !enTexto
		}
		if c != '{' || enTexto {
			out.WriteByte(c)
			continue
		}
		fin := strings.IndexByte(expr[i:], '}')
		if fin < 0 {
			return "", false
		}
		r, ok := ref(expr[i+1 : i+fin])
		if !ok {
			return "", false
		}
		out.WriteString("{" + r + "}")
		i += fin
	}
	return out.String(), true
}

// Citas son los ids que cita una fórmula, sin mirar lo que va entre comillas.
func Citas(formula string) []string {
	var out []string
	_, _ = Sustituir(formula, func(dentro string) (string, bool) {
		out = append(out, strings.Split(dentro, ".")...)
		return dentro, true
	})
	return out
}

// Formula es una fórmula con los ids nuevos. Lo que no está en el mapa (el campo
// de otra tabla) se queda.
func Formula(formula string, ids IDs) string {
	out, ok := Sustituir(formula, func(dentro string) (string, bool) {
		return strings.Join(ids.Nuevos(strings.Split(dentro, ".")), "."), true
	})
	if !ok {
		return formula // una llave sin cerrar: el servicio dirá
	}
	return out
}

// Config es la configuración de una vista con los ids nuevos.
func Config(cfg api.BasesViewConfig, ids IDs) api.BasesViewConfig {
	cfg.Filters, cfg.Sort = slices.Clone(cfg.Filters), slices.Clone(cfg.Sort)
	for i := range cfg.Filters {
		cfg.Filters[i].Field = ids.Nuevo(cfg.Filters[i].Field)
	}
	for i := range cfg.Sort {
		cfg.Sort[i].Field = ids.Nuevo(cfg.Sort[i].Field)
	}
	cfg.GroupBy = ids.Nuevo(cfg.GroupBy)
	cfg.Fields, cfg.Required = ids.Nuevos(cfg.Fields), ids.Nuevos(cfg.Required)
	return cfg
}

// Orden es en qué orden se crean los campos: primero los que se escriben y
// después cada fórmula tras las que cita, porque el servicio no admite una que nombre un
// campo que aún no existe.
func Orden(campos []api.BasesField) []api.BasesField {
	var out, quedan []api.BasesField
	for _, c := range campos {
		if c.Kind == api.BasesKindFormula {
			quedan = append(quedan, c)
		} else {
			out = append(out, c)
		}
	}
	for len(quedan) > 0 {
		var listas, esperan []api.BasesField
		for _, c := range quedan {
			if slices.ContainsFunc(Citas(c.Formula), func(id string) bool {
				return slices.ContainsFunc(quedan, func(x api.BasesField) bool { return x.ID == id })
			}) {
				esperan = append(esperan, c)
			} else {
				listas = append(listas, c)
			}
		}
		if len(listas) == 0 {
			// Un ciclo no lo admite el servicio; si llegara, se crean como están y él dirá.
			listas, esperan = esperan, nil
		}
		out, quedan = append(out, listas...), esperan
	}
	return out
}

// Registro es lo que se escribe para copiar un registro (DeRegistro).
type Registro struct {
	Datos            map[string]any
	Enlaces, Propios map[string][]string
	Retirados        int
}

// DeRegistro: las fórmulas se calculan solas y los adjuntos no se copian. Un valor que
// ya no es opción de su campo no lo admite el servicio en un alta: se deja fuera y se
// cuenta, en vez de perder el registro entero. Los enlaces a la propia tabla van aparte
// (Propios): su destino puede no estar copiado todavía.
func DeRegistro(campos []api.BasesField, r api.BasesRecord, ids IDs) Registro {
	out := Registro{Datos: map[string]any{}, Enlaces: map[string][]string{}, Propios: map[string][]string{}}
	for _, c := range campos {
		id, hay := ids[c.ID]
		if !hay || c.Kind == api.BasesKindFormula || c.Kind == api.BasesKindAttachment {
			continue
		}
		if c.Kind == api.BasesKindLink {
			switch destinos := r.Links[c.ID]; {
			case len(destinos) == 0:
			case c.LinkTableID == c.TableID:
				out.Propios[id] = destinos
			default:
				out.Enlaces[id] = destinos
			}
			continue
		}
		v := r.Data[c.ID]
		switch c.Kind {
		case api.BasesKindMultiselect:
			tiene := Cadenas(v)
			validos := slices.DeleteFunc(slices.Clone(tiene), func(x string) bool { return !slices.Contains(c.Choices, x) })
			out.Retirados += len(tiene) - len(validos)
			if v = nil; len(validos) > 0 {
				v = validos
			}
		case api.BasesKindSelect:
			if s, _ := v.(string); s != "" && !slices.Contains(c.Choices, s) {
				out.Retirados++
				v = nil
			}
		}
		// Vacío en un campo con valor por defecto viaja como `null`: sin él, el servicio
		// pondría el defecto y la copia tendría un valor que el original no tiene.
		if v != nil || c.Default != nil {
			out.Datos[id] = v
		}
	}
	return out
}

// Cadenas son los valores de una celda de selección múltiple, o nada.
func Cadenas(valor any) []string {
	if ya, ok := valor.([]string); ok { // armado aquí y no llegado en JSON
		return ya
	}
	lista, _ := valor.([]any)
	out := make([]string, 0, len(lista))
	for _, x := range lista {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
