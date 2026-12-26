// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que la interfaz hace con las vistas guardadas: armar la configuración de una vista
// nueva y volver a abrir una guardada para editarla. Espejo de `lib/vistas.ts`. El servicio valida y ejecuta los filtros y el orden
// (no se evalúa nada aquí); esto solo decide cómo se PINTA.

// operadores son los de cada tipo de campo, espejo de `domain.operadores` del servicio.
var operadores = map[string][]string{
	api.BasesKindText:        {"contains", "eq", "neq", "empty", "notempty"},
	api.BasesKindNumber:      {"eq", "neq", "gt", "gte", "lt", "lte", "empty", "notempty"},
	api.BasesKindDate:        {"eq", "neq", "gt", "gte", "lt", "lte", "empty", "notempty", "today", "past_days", "next_days", "this_month"},
	api.BasesKindCheckbox:    {"eq"},
	api.BasesKindSelect:      {"eq", "neq", "empty", "notempty"},
	api.BasesKindMultiselect: {"contains", "empty", "notempty"},
	api.BasesKindLink:        {"empty", "notempty"},
}

// opsSinValor son los operadores que no llevan valor (`OPS_SIN_VALOR` de la web): vacío o
// no, y los relativos a un día que pone la lectura («hoy», «este mes»).
var opsSinValor = []string{"empty", "notempty", "today", "this_month"}

// opsConDias son los relativos que llevan un número de días, hoy incluido.
var opsConDias = []string{"past_days", "next_days"}

// maxDias es el tope de días de un filtro relativo (`domain.MaxDiasRelativos`).
const maxDias = 3650

// operadoresDe son los operadores de un campo; una fórmula se filtra como su resultado y
// los adjuntos no se filtran.
func operadoresDe(c api.BasesField) []string { return operadores[efectivo(c).Kind] }

// camposDeFormulario son los que admite un formulario público: todos menos enlaces,
// fórmulas y adjuntos.
func camposDeFormulario(campos []api.BasesField) []api.BasesField {
	var out []api.BasesField
	for _, c := range campos {
		if c.Kind != api.BasesKindLink && c.Kind != api.BasesKindFormula && c.Kind != api.BasesKindAttachment {
			out = append(out, c)
		}
	}
	return out
}

// Los topes del servicio (`domain.MaxFiltros` y `domain.MaxOrden`).
const (
	maxFiltros = 10
	maxOrden   = 3
)

// filtroBorrador es una condición como se lleva escrita en el diálogo; sin campo, aún no
// filtra. ordenBorrador es un criterio de orden (`asc` o `desc`); sin campo, aún no ordena.
type (
	filtroBorrador struct{ campo, op, valor string }
	ordenBorrador  struct{ campo, dir string }
)

// borradorVista es lo que se lleva escrito en el diálogo de «Añadir vista».
type borradorVista struct {
	nombre, tipo string
	// agrupar es el campo de selección por el que se agrupa: obligatorio en un tablero,
	// opcional en el resto.
	agrupar string
	// campos son los que enseña la vista, en orden. En un formulario, los que se piden; en
	// las demás, vacío quiere decir «todos, en el orden de la tabla», también los que se
	// añadan. obligatorios, los del formulario que hay que rellenar para enviarlo.
	campos, obligatorios []string
	// filtros: un registro sale si los cumple TODOS. orden: el primero manda.
	filtros []filtroBorrador
	orden   []ordenBorrador
}

func existeCampo(campos []api.BasesField, id string) bool { return indiceDe(campos, id) >= 0 }

// textoDeFiltro es el valor guardado de una condición, como se escribe en el diálogo.
func textoDeFiltro(valor any) string {
	switch x := valor.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

// borradorDeVista es el borrador de una vista guardada, para abrirla en el diálogo y
// editarla. Lo de un campo borrado no se abre ni se reenvía: el servicio rechazaría la
// vista entera.
func borradorDeVista(v api.BasesView, campos []api.BasesField) borradorVista {
	b := borradorVista{nombre: v.Name, tipo: v.Kind, obligatorios: slices.Clone(v.Config.Required)}
	if existeCampo(campos, v.Config.GroupBy) {
		b.agrupar = v.Config.GroupBy
	} else if v.Kind == api.BasesKanban {
		// Solo el tablero necesita uno: proponerlo en una rejilla la agruparía al guardarla.
		if i := slices.IndexFunc(campos, func(c api.BasesField) bool { return efectivo(c).Kind == api.BasesKindSelect }); i >= 0 {
			b.agrupar = campos[i].ID
		}
	}
	// Un formulario sin lista pide todos los que admite: se abre con todos marcados, que
	// es lo mismo que guardarlo así.
	if v.Kind == api.BasesForm && len(v.Config.Fields) == 0 {
		for _, c := range camposDeFormulario(campos) {
			b.campos = append(b.campos, c.ID)
		}
	}
	for _, id := range v.Config.Fields {
		if existeCampo(campos, id) {
			b.campos = append(b.campos, id)
		}
	}
	for _, f := range v.Config.Filters {
		if existeCampo(campos, f.Field) {
			b.filtros = append(b.filtros, filtroBorrador{f.Field, f.Op, textoDeFiltro(f.Value)})
		}
	}
	for _, o := range v.Config.Sort {
		if existeCampo(campos, o.Field) {
			b.orden = append(b.orden, ordenBorrador{o.Field, o.Dir})
		}
	}
	return b
}

// camposVisibles son los campos que enseña una vista, en su orden. Sin lista (o con una en
// la que ya no queda ninguno), todos los de la tabla. El servicio devuelve siempre el
// registro entero: ocultar una columna es cosa de la interfaz, no un permiso.
func camposVisibles(campos []api.BasesField, ids []string) []api.BasesField {
	var out []api.BasesField
	for _, id := range ids {
		if i := indiceDe(campos, id); i >= 0 {
			out = append(out, campos[i])
		}
	}
	if len(out) == 0 {
		return campos
	}
	return out
}

func idsDe(campos []api.BasesField) []string {
	out := make([]string, len(campos))
	for i, c := range campos {
		out[i] = c.ID
	}
	return out
}

// comoLista: «todos y en el orden de la tabla» se guarda vacío, y un campo nuevo saldrá solo.
func comoLista(campos []api.BasesField, ids []string) []string {
	if slices.Equal(ids, idsDe(campos)) {
		return nil
	}
	return ids
}

// alternarVisible enseña u oculta un campo de la vista. El que vuelve se pone tras el que
// le precede en la tabla, así que ocultar y enseñar deja la vista como estaba. El último no
// se oculta: una vista sin columnas no enseña nada.
func alternarVisible(campos []api.BasesField, ids []string, id string) []string {
	vistos := idsDe(camposVisibles(campos, ids))
	if i := slices.Index(vistos, id); i >= 0 {
		if len(vistos) == 1 {
			return ids
		}
		return comoLista(campos, slices.Delete(vistos, i, i+1))
	}
	donde := indiceDe(campos, id)
	if donde < 0 {
		return ids
	}
	tras := 0
	for i, x := range vistos {
		if indiceDe(campos, x) < donde {
			tras = i + 1
		}
	}
	return comoLista(campos, slices.Insert(vistos, tras, id))
}

// moverVisible mueve un campo visible un puesto (-1 antes, 1 después); en el borde se queda.
func moverVisible(campos []api.BasesField, ids []string, id string, paso int) []string {
	vistos := idsDe(camposVisibles(campos, ids))
	de := slices.Index(vistos, id)
	a := de + paso
	if de < 0 || a < 0 || a >= len(vistos) {
		return ids
	}
	return comoLista(campos, slices.Insert(slices.Delete(vistos, de, de+1), a, id))
}

// valorDeFiltro es con qué compara un filtro: un número de días en los relativos, nada en
// los que no llevan valor y, en el resto, lo escrito en el tipo del campo. `ok` falso si
// lo escrito no vale.
func valorDeFiltro(f api.BasesField, op, texto string) (valor any, ok bool) {
	switch {
	case slices.Contains(opsConDias, op):
		n, err := strconv.Atoi(strings.TrimSpace(texto))
		return n, err == nil && n >= 1 && n <= maxDias
	case slices.Contains(opsSinValor, op):
		return nil, true
	}
	switch f.Kind {
	case api.BasesKindNumber:
		n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(texto), ",", ".", 1), 64)
		return n, err == nil
	case api.BasesKindCheckbox:
		return texto == "true", true
	}
	return texto, strings.TrimSpace(texto) != ""
}

// configDeBorrador es la configuración que se envía al servicio; `ok` falso si el
// borrador no vale todavía. Lo que la vista lleva y su tipo admite viaja SIEMPRE: el
// servicio guarda la configuración entera, así que lo que aquí se calle se pierde (pasaba
// con `fields` y `group_by` de una rejilla, que se iban al editarle el filtro).
func configDeBorrador(b borradorVista, campos []api.BasesField) (cfg api.BasesViewConfig, ok bool) {
	if b.tipo == api.BasesForm {
		cfg.Fields = b.campos
		// Obligatorio solo lo que el formulario enseña, en su orden: el servicio rechaza
		// la vista entera por un obligatorio que no sale.
		for _, id := range b.campos {
			if slices.Contains(b.obligatorios, id) {
				cfg.Required = append(cfg.Required, id)
			}
		}
		return cfg, len(b.campos) > 0
	}
	if i := indiceDe(campos, b.agrupar); i >= 0 && campos[i].Kind == api.BasesKindSelect {
		cfg.GroupBy = b.agrupar
	} else if b.tipo == api.BasesKanban {
		return cfg, false
	}
	for _, id := range b.campos {
		if existeCampo(campos, id) {
			cfg.Fields = append(cfg.Fields, id)
		}
	}
	for _, x := range b.filtros {
		i := indiceDe(campos, x.campo)
		if i < 0 {
			continue
		}
		f := efectivo(campos[i])
		if !slices.Contains(operadoresDe(f), x.op) {
			return cfg, false
		}
		valor, vale := valorDeFiltro(f, x.op, x.valor)
		if !vale {
			return cfg, false
		}
		if len(cfg.Filters) < maxFiltros {
			cfg.Filters = append(cfg.Filters, api.BasesFilter{Field: f.ID, Op: x.op, Value: valor})
		}
	}
	for _, o := range b.orden {
		// Ordenar dos veces por el mismo campo no dice nada: manda la primera.
		repetido := slices.ContainsFunc(cfg.Sort, func(x api.BasesSort) bool { return x.Field == o.campo })
		if existeCampo(campos, o.campo) && !repetido && len(cfg.Sort) < maxOrden {
			cfg.Sort = append(cfg.Sort, api.BasesSort{Field: o.campo, Dir: o.dir})
		}
	}
	return cfg, true
}

// celda es una posición de la rejilla.
type celda struct{ fila, col int }

// saltoPagina es lo que mueven RePág y AvPág.
const saltoPagina = 10

// moverFoco dice dónde cae el foco tras pulsar `tecla` (patrón «grid» de WAI-ARIA, espejo
// de `lib/rejilla.ts`); `ok` falso si esa tecla no mueve.
func moverFoco(pos celda, tecla string, ctrl bool, filas, cols int) (celda, bool) {
	if filas <= 0 || cols <= 0 {
		return pos, false
	}
	f, c := min(max(pos.fila, 0), filas-1), min(max(pos.col, 0), cols-1)
	switch tecla {
	case "Up":
		return celda{max(f-1, 0), c}, true
	case "Down":
		return celda{min(f+1, filas-1), c}, true
	case "Left":
		return celda{f, max(c-1, 0)}, true
	case "Right":
		return celda{f, min(c+1, cols-1)}, true
	case "Home":
		if ctrl {
			return celda{0, 0}, true
		}
		return celda{f, 0}, true
	case "End":
		if ctrl {
			return celda{filas - 1, cols - 1}, true
		}
		return celda{f, cols - 1}, true
	case "Prior":
		return celda{max(f-saltoPagina, 0), c}, true
	case "Next":
		return celda{min(f+saltoPagina, filas-1), c}, true
	}
	return pos, false
}

// columna es una columna del tablero: el valor de la opción ("" = sin valor) y sus registros.
type columna struct {
	valor     string
	registros []api.BasesRecord
}

// columnasDeTablero reparte los registros en columnas, una por opción del campo de
// selección y, al final, la de «sin valor». Un valor que ya no es una opción (se borró la
// opción) cae en «sin valor» y no desaparece: un registro nunca se pierde de la vista.
func columnasDeTablero(campo api.BasesField, registros []api.BasesRecord) []columna {
	cols := make([]columna, len(campo.Choices)+1)
	for i, o := range campo.Choices {
		cols[i].valor = o
	}
	for _, r := range registros {
		v, _ := r.Data[campo.ID].(string)
		i := slices.Index(campo.Choices, v)
		if i < 0 || v == "" {
			i = len(campo.Choices)
		}
		cols[i].registros = append(cols[i].registros, r)
	}
	return cols
}
