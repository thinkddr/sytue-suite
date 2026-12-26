// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
)

// # Lo que este dispositivo recuerda de Bases (`lib/recuerdos.ts`)
//
// La última tabla y vista de cada base, las bases favoritas y su orden, el ancho y el
// cálculo de cada columna, el color de las filas y lo plegado. Es de quien mira y de este
// equipo: lo que comparte todo el mundo (columnas de una vista, filtros, agrupación) va en
// la vista, y el servicio descarta las claves de `ConfigVista` que no conoce. La forma es
// la de la web, y las dos leen los casos de `testdata/mejoras.json`.

// Almacen guarda preferencias pequeñas de quien ha entrado; lo cumple `sesion.PorPersona`.
// Nil: valen para esta ventana.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// El orden de «Mis bases»: lo último cambiado primero (como llega) o por nombre.
const (
	ordenFecha  = "fecha"
	ordenNombre = "nombre"
)

type recuerdosGenerales struct {
	Favoritas []string `json:"favoritas"`
	Orden     string   `json:"orden"`
	// Pie es si los totales de la vista están a la vista.
	Pie bool `json:"pie"`
}

type recuerdosBase struct {
	// Tabla es la última abierta y Vistas, la última vista de cada tabla (sin ella, todos
	// los registros).
	Tabla  string            `json:"tabla"`
	Vistas map[string]string `json:"vistas"`
}

type recuerdosTabla struct {
	// Anchos, en px, de las columnas que alguien ha ajustado; Pie, lo que se calcula al pie
	// de cada una. Los dos, por campo.
	Anchos map[string]int    `json:"anchos"`
	Pie    map[string]string `json:"pie"`
	// Color es el campo de selección que da color a las filas; vacío, ninguno.
	Color string `json:"color"`
	// Suma es el campo numérico que suma cada columna del tablero, y Plegadas los valores
	// plegados (columnas del tablero, grupos de la rejilla). Los dos, por vista.
	Suma     map[string]string   `json:"suma"`
	Plegadas map[string][]string `json:"plegadas"`
}

// Los topes del ancho de una columna: que se lea algo y que quepa otra al lado.
const (
	anchoMin = 80
	anchoMax = 640
)

func acotarAncho(px float64) int {
	return int(math.Round(min(anchoMax, max(anchoMin, px))))
}

// objetoGuardado es lo guardado como objeto; vacío, roto o de otra forma, sin nada dentro.
func objetoGuardado(crudo string) map[string]any {
	var m map[string]any
	if json.Unmarshal([]byte(crudo), &m) != nil {
		return nil
	}
	return m
}

// textosGuardados son las cadenas de una lista guardada; lo que no lo es se salta.
func textosGuardados(x any) []string {
	lista, _ := x.([]any)
	out := []string{}
	for _, y := range lista {
		if s, ok := y.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// mapaGuardado es un mapa guardado, sin las entradas que `leer` no reconoce.
func mapaGuardado[V any](x any, leer func(any) (V, bool)) map[string]V {
	m, _ := x.(map[string]any)
	out := map[string]V{}
	for k, v := range m {
		if leido, ok := leer(v); ok {
			out[k] = leido
		}
	}
	return out
}

func textoNoVacio(x any) (string, bool) {
	s, _ := x.(string)
	return s, s != ""
}

func generalesDe(crudo string) recuerdosGenerales {
	x := objetoGuardado(crudo)
	r := recuerdosGenerales{Favoritas: textosGuardados(x["favoritas"]), Orden: ordenFecha, Pie: x["pie"] == true}
	if x["orden"] == ordenNombre {
		r.Orden = ordenNombre
	}
	return r
}

func baseDe(crudo string) recuerdosBase {
	x := objetoGuardado(crudo)
	tabla, _ := x["tabla"].(string)
	return recuerdosBase{Tabla: tabla, Vistas: mapaGuardado(x["vistas"], textoNoVacio)}
}

func tablaDe(crudo string) recuerdosTabla {
	x := objetoGuardado(crudo)
	color, _ := x["color"].(string)
	return recuerdosTabla{
		Anchos: mapaGuardado(x["anchos"], func(v any) (int, bool) {
			n, _ := v.(float64)
			return acotarAncho(n), n > 0
		}),
		Pie: mapaGuardado(x["pie"], func(v any) (string, bool) {
			s, _ := v.(string)
			return s, slices.Contains(calculos, s)
		}),
		Color: color,
		Suma:  mapaGuardado(x["suma"], textoNoVacio),
		Plegadas: mapaGuardado(x["plegadas"], func(v any) ([]string, bool) {
			l := textosGuardados(v)
			return l, len(l) > 0
		}),
	}
}

// Las claves del almacén. La persona la pone él.
const (
	claveGeneral = "sytue-bases-general"
	claveBase    = "sytue-bases-base-"
	claveTabla   = "sytue-bases-tabla-"
)

func (p *Pantalla) recordado(clave string) string {
	if p.Almacen == nil {
		return ""
	}
	return p.Almacen.Leer(clave)
}

func (p *Pantalla) recordar(clave string, x any) {
	if p.Almacen == nil {
		return
	}
	b, _ := json.Marshal(x) // mapas de cadenas y números: no falla
	p.Almacen.Poner(clave, string(b))
}

// recuerdosGenerales son los de «Mis bases» y el pie, leídos la primera vez.
func (p *Pantalla) recuerdosGenerales() *recuerdosGenerales {
	if p.general == nil {
		g := generalesDe(p.recordado(claveGeneral))
		p.general = &g
	}
	return p.general
}

func (p *Pantalla) guardarGenerales() { p.recordar(claveGeneral, p.recuerdosGenerales()) }

// guardarTabla apunta lo recordado de la tabla abierta y lo enseña.
func (p *Pantalla) guardarTabla() {
	b := p.abierta
	p.recordar(claveTabla+b.Activa, b.tablaRec)
	p.ponerRejilla()
	p.Repintar()
}

// recordarSitio apunta la tabla y la vista en las que se está, para volver a ellas.
func (p *Pantalla) recordarSitio() {
	b := p.abierta
	if b.Activa == "" {
		return
	}
	b.baseRec.Tabla = b.Activa
	b.baseRec.Vistas = conEntrada(b.baseRec.Vistas, b.Activa, b.VistaID, b.VistaID != "")
	p.recordar(claveBase+b.ID, b.baseRec)
}

// alternarEn pone `valor` en `lista` si no estaba y lo quita si estaba.
func alternarEn(lista []string, valor string) []string {
	if i := slices.Index(lista, valor); i >= 0 {
		return slices.Delete(slices.Clone(lista), i, i+1)
	}
	return append(slices.Clone(lista), valor)
}

// conEntrada es `m` con `k` a `v`, o sin `k` si no queda: así no se acumulan vacíos.
func conEntrada[V any](m map[string]V, k string, v V, queda bool) map[string]V {
	out := maps.Clone(m)
	if out == nil {
		out = map[string]V{}
	}
	delete(out, k)
	if queda {
		out[k] = v
	}
	return out
}
