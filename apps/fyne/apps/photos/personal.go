// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// # Lo que cada persona deja dicho en este dispositivo
//
// El orden de cada álbum, los grupos de repetidas descartados, sus filtros, sus búsquedas
// y los álbumes fijados. Va al almacén por persona con el mismo JSON que la web guarda en
// `localStorage` (`lib/personal.ts`), con los mismos casos (`testdata/personal.json`), y
// nada sale de aquí. Lo que no se entiende se lee como vacío.

// Las claves del almacén.
const (
	claveOrdenFotos     = "sytue-fotos-orden-fotos"
	claveDescartadas    = "sytue-fotos-repetidas-descartadas"
	claveFiltros        = "sytue-fotos-filtros"
	claveBusquedas      = "sytue-fotos-busquedas"
	claveAlbumesFijados = "sytue-fotos-albumes-fijados"
	claveNotaCifradas   = "sytue-fotos-nota-cifradas"
)

// Los topes de cada lista.
const (
	topeDescartadas = 300
	topeFiltros     = 12
	topeBusquedas   = 8
	// letrasFiltro es lo más largo que puede ser el nombre de un filtro propio.
	letrasFiltro = 30
)

// coincide dice si cada palabra de lo escrito está en alguno de los campos, sin mirar
// mayúsculas ni acentos. Sin nada escrito, todo coincide.
func coincide(texto string, campos ...string) bool {
	donde := buscar.Plegar(strings.Join(campos, "\n"))
	for _, palabra := range strings.Fields(buscar.Plegar(texto)) {
		if !strings.Contains(donde, palabra) {
			return false
		}
	}
	return true
}

// anotarBusqueda pone delante la última búsqueda, sin repetirla. Una letra suelta no es
// una búsqueda que nadie quiera volver a hacer.
func anotarBusqueda(antes []string, texto string) []string {
	texto = strings.TrimSpace(texto)
	if utf8.RuneCountInString(texto) < 2 {
		return antes
	}
	plegado := buscar.Plegar(texto)
	quedan := slices.DeleteFunc(slices.Clone(antes), func(b string) bool { return buscar.Plegar(b) == plegado })
	quedan = append([]string{texto}, quedan...)
	return quedan[:min(len(quedan), topeBusquedas)]
}

// claveDeGrupo es cómo se recuerda un grupo de repetidas: sus ids, en orden. Con una foto
// más o menos es otro grupo, y se vuelve a proponer.
func claveDeGrupo(ids []string) string {
	return strings.Join(slices.Sorted(slices.Values(ids)), ",")
}

// conFijados pone delante los fijados, en el orden que ya traían. Un id que no está se
// ignora.
func conFijados[T any](ordenados []T, fijados []string, id func(T) string) []T {
	delante, detras := make([]T, 0, len(ordenados)), make([]T, 0, len(ordenados))
	for _, x := range ordenados {
		if slices.Contains(fijados, id(x)) {
			delante = append(delante, x)
		} else {
			detras = append(detras, x)
		}
	}
	return append(delante, detras...)
}

// filtroGuardado es un filtro propio, con la forma en que se guarda.
type filtroGuardado struct {
	Nombre      string  `json:"nombre"`
	Exposicion  float64 `json:"exposicion"`
	Contraste   float64 `json:"contraste"`
	Saturacion  float64 `json:"saturacion"`
	Temperatura float64 `json:"temperatura"`
}

// filtro es el de los mandos: sus cuatro valores en el orden de [Deslizadores].
func (g filtroGuardado) filtro() Filtro {
	return Filtro{ID: g.Nombre, Valores: [len(Deslizadores)]float64{g.Exposicion, g.Contraste, g.Saturacion, g.Temperatura}}
}

// leerFiltros sanea los guardados: fuera los que no tienen nombre o no hacen nada, y cada
// valor dentro de lo que admite la receta.
func leerFiltros(guardado string) []filtroGuardado {
	var lista []filtroGuardado
	if json.Unmarshal([]byte(guardado), &lista) != nil {
		return nil
	}
	buenos := make([]filtroGuardado, 0, len(lista))
	for _, g := range lista {
		g.Nombre = strings.TrimSpace(g.Nombre)
		g.Exposicion = min(max(g.Exposicion, -5), 5)
		for _, v := range []*float64{&g.Contraste, &g.Saturacion, &g.Temperatura} {
			*v = min(max(*v, -1), 1)
		}
		if g.Nombre != "" && g.filtro().Valores != ([len(Deslizadores)]float64{}) {
			buenos = append(buenos, g)
		}
	}
	return buenos[:min(len(buenos), topeFiltros)]
}

// ---- El almacén ----

// leerPersonal es lo guardado con esa clave; sin almacén, lo de esta sesión.
func (a *App) leerPersonal(clave string) string {
	if a.Almacen == nil {
		return a.personal[clave]
	}
	return a.Almacen.Leer(clave)
}

// ponerPersonal lo guarda.
func (a *App) ponerPersonal(clave, valor string) {
	if a.Almacen != nil {
		a.Almacen.Poner(clave, valor)
		return
	}
	if a.personal == nil {
		a.personal = map[string]string{}
	}
	a.personal[clave] = valor
}

// listaPersonal es una lista de textos guardada; lo que no lo es, vacía.
func (a *App) listaPersonal(clave string) []string {
	var lista []string
	if json.Unmarshal([]byte(a.leerPersonal(clave)), &lista) != nil {
		return nil
	}
	return lista
}

// ponerJSON guarda ese valor en JSON. Una lista sin nada se guarda como `[]`, no `null`.
func (a *App) ponerJSON(clave string, valor any) {
	if l, ok := valor.([]string); ok && l == nil {
		valor = []string{}
	}
	b, _ := json.Marshal(valor) // textos y números no fallan
	a.ponerPersonal(clave, string(b))
}
