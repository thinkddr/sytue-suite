// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Al renombrar «Ventas», las fórmulas de las demás hojas que la citan pasan a decir el
// nombre nuevo (`renombrarHoja` de nombres.ts y Renombrar en Calcus de Fyne). Si «Resumen»
// está protegida, esas celdas suelen estar bloqueadas; pero seguir a la hoja por su nombre
// no es editarlas: señalan la misma celda que antes. Dejarlas con el nombre viejo era
// dejarlas rotas.
//
// En vez de una regla más, las de siempre se aplican contra el libro de antes CON la hoja ya
// renombrada: una celda bloqueada tiene que llegar exactamente como la deja el cambio de
// nombre, y cualquier otra cosa se rechaza igual que siempre.

// trasRenombrar es el libro `l` con los cambios de nombre de hoja que trae `nuevo`. Solo los
// de hojas SIN proteger —las protegidas van por su nombre y no se renombran sin quitar la
// protección— y sin ambigüedad: la misma hoja (su id, uno en cada libro), un nombre que nadie
// más tenía y el viejo libre. Lo que no cumpla queda como estaba, y entonces se rechaza de
// más, nunca de menos.
func (l *libro) trasRenombrar(nuevo *libro) *libro {
	if l == nil || nuevo == nil {
		return l
	}
	out := l
	for i, viejo := range l.nombres {
		j, unica := nuevo.conID(l.id(i))
		if _, sola := l.conID(l.id(i)); !unica || !sola || nuevo.nombres[j] == viejo || protegido(l.hojas[i]["protect"]) {
			continue
		}
		nombre := nuevo.nombres[j]
		ocupado := false
		for k, n := range l.nombres {
			ocupado = ocupado || k != i && strings.EqualFold(n, nombre)
		}
		for k, n := range nuevo.nombres {
			ocupado = ocupado || k != j && strings.EqualFold(n, viejo)
		}
		if !ocupado {
			out = out.renombrada(i, viejo, nombre)
		}
	}
	return out
}

// id es el de la hoja i, o el que deducen los clientes si no lo lleva (`conIdsDeHoja`).
func (l *libro) id(i int) string {
	var id string
	if _ = json.Unmarshal(l.hojas[i]["id"], &id); id == "" {
		return "h:" + l.nombres[i]
	}
	return id
}

// conID es la hoja de ese id, y si es la única.
func (l *libro) conID(id string) (int, bool) {
	hoja, n := 0, 0
	for i := range l.hojas {
		if l.id(i) == id {
			hoja, n = i, n+1
		}
	}
	return hoja, n == 1
}

// renombrada es una copia del libro con la hoja i renombrada y las fórmulas, las reglas, los
// orígenes de tabla dinámica y los gráficos que la citaban, siguiéndola. Un campo que no se lee queda igual.
func (l *libro) renombrada(i int, viejo, nombre string) *libro {
	out := &libro{raw: l.raw, nombres: append([]string(nil), l.nombres...)}
	out.nombres[i] = nombre
	for j, h := range l.hojas {
		m := make(map[string]json.RawMessage, len(h))
		for k, v := range h {
			m[k] = v
		}
		if j == i {
			m["name"] = crudo(nombre, m["name"])
		}
		if cel, ok := celdas(h); ok && len(cel) > 0 {
			for ref, v := range cel {
				cel[ref] = formula.RenombrarHojaEnCelda(v, viejo, nombre)
			}
			m["cells"] = crudo(cel, m["cells"])
		}
		seguir(m, "condFormats", "formula", func(f string) string { return formula.RenombrarHoja(f, viejo, nombre) })
		seguir(m, "validations", "formula", func(f string) string { return formula.RenombrarHoja(f, viejo, nombre) })
		deHoja := func(s string) string {
			if s == viejo {
				return nombre
			}
			return s
		}
		seguir(m, "pivots", "sourceSheet", deHoja)
		seguir(m, "charts", "sheet", deHoja)
		out.hojas = append(out.hojas, m)
	}
	return out
}

// seguir cambia con `f` el campo de texto `campo` de cada objeto de la lista `lista`.
func seguir(h map[string]json.RawMessage, lista, campo string, f func(string) string) {
	var objs []map[string]json.RawMessage
	if isNullJSON(h[lista]) || json.Unmarshal(h[lista], &objs) != nil {
		return
	}
	for _, o := range objs {
		if s, hay, ok := campoTexto(o, campo); hay && ok {
			o[campo] = crudo(f(s), o[campo])
		}
	}
	h[lista] = crudo(objs, h[lista])
}

// crudo es v en JSON, o `si` si no se puede escribir.
func crudo(v any, si json.RawMessage) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return si
	}
	return b
}
