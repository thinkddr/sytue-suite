// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"encoding/json"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Las vistas guardadas de una lista y las columnas que cada cual quiere ver: el espejo de
// `lib/vistas.ts`, con la misma forma guardada y los mismos casos
// (`testdata/recuerdos.json`). Son de la persona, de su organización y de este dispositivo.
//
// El catálogo cambia con cada versión: un campo o un estado que ya no existe se deja fuera
// al USAR lo guardado, sin borrarlo ni romper la lista.

// FiltroCampo acota la lista por UN campo, por igualdad. Texto es cómo se lee (el nombre
// del contacto y no su id). El cero es «sin filtro».
type FiltroCampo struct {
	Campo string `json:"campo"`
	Valor string `json:"valor"`
	Texto string `json:"texto"`
}

// VistaGuardada es una lista con nombre.
type VistaGuardada struct {
	Nombre string      `json:"nombre"`
	Q      string      `json:"q"`
	Estado string      `json:"estado"`
	Orden  string      `json:"orden"`
	Asc    bool        `json:"asc"`
	Filtro FiltroCampo `json:"filtro"`
}

// MaxVistas es `MAX_VISTAS`.
const MaxVistas = 20

// Recuerdos es donde se guardan; lo cumple `sesion.PorPersona`. nil, no se guarda nada.
type Recuerdos interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// Las claves llevan guiones: con puntos, el guardián de los catálogos las toma por textos.
func claveRecuerdo(que, modelo string) string { return "erp-" + que + "-" + modelo }

// VistasDe lee lo guardado sin fiarse: lo que no sea una vista con nombre se ignora.
func VistasDe(crudo string) []VistaGuardada {
	var datos []json.RawMessage
	if json.Unmarshal([]byte(crudo), &datos) != nil {
		return nil
	}
	var out []VistaGuardada
	for _, d := range datos {
		var v map[string]any
		if json.Unmarshal(d, &v) != nil {
			continue
		}
		cadena := func(m map[string]any, k string) string { s, _ := m[k].(string); return s }
		nombre := strings.TrimSpace(cadena(v, "nombre"))
		if nombre == "" || slices.ContainsFunc(out, func(o VistaGuardada) bool { return o.Nombre == nombre }) {
			continue
		}
		f, _ := v["filtro"].(map[string]any)
		asc, _ := v["asc"].(bool)
		out = append(out, VistaGuardada{
			Nombre: nombre, Q: cadena(v, "q"), Estado: cadena(v, "estado"), Orden: cadena(v, "orden"), Asc: asc,
			Filtro: FiltroCampo{Campo: cadena(f, "campo"), Valor: cadena(f, "valor"), Texto: cadena(f, "texto")},
		})
	}
	return out[:min(len(out), MaxVistas)]
}

// ConVista guarda `v` con su nombre: si ya había una que se llama así, la sustituye.
func ConVista(vistas []VistaGuardada, v VistaGuardada) []VistaGuardada {
	out := slices.Clone(vistas)
	if i := slices.IndexFunc(out, func(o VistaGuardada) bool { return o.Nombre == v.Nombre }); i >= 0 {
		out[i] = v
		return out
	}
	out = append(out, v)
	return out[max(len(out)-MaxVistas, 0):]
}

// VistaAplicable es la vista con lo que hoy existe en el catálogo.
func VistaAplicable(v VistaGuardada, m Modelo) VistaGuardada {
	if !slices.ContainsFunc(m.Estados, func(e api.ERPOpcion) bool { return e.Valor == v.Estado }) {
		v.Estado = ""
	}
	if !slices.Contains([]string{"ref", "estado", "etiqueta", "creado"}, v.Orden) && !tieneCampo(m, v.Orden) {
		v.Orden, v.Asc = "", false
	}
	if !tieneCampo(m, v.Filtro.Campo) {
		v.Filtro = FiltroCampo{}
	}
	return v
}

// camposFiltrables son los campos por los que se puede acotar. La comparación es de
// igualdad, así que quedan fuera los textos largos y las horas exactas.
func camposFiltrables(m Modelo) []Campo {
	var out []Campo
	for _, c := range m.Campos {
		if c.Tipo != api.ERPTextoLargo && c.Tipo != api.ERPFechaHora &&
			!slices.Contains([]string{"tpv_huella", "tpv_operacion", "externo_id"}, c.Clave) {
			out = append(out, c)
		}
	}
	return out
}

// ColumnasPosibles son las que se pueden enseñar: las de siempre, delante, y los demás.
func ColumnasPosibles(m Modelo) []string {
	out := slices.Clone(m.Lista)
	for _, c := range m.Campos {
		if c.Tipo != api.ERPTextoLargo && !slices.Contains(m.Lista, c.Clave) {
			out = append(out, c.Clave)
		}
	}
	return out
}

// ColumnasGuardadas lee las elegidas; vacío es «las de siempre».
func ColumnasGuardadas(crudo string) []string {
	var datos []any
	if json.Unmarshal([]byte(crudo), &datos) != nil {
		return nil
	}
	var out []string
	for _, d := range datos {
		if s, ok := d.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// ColumnasVisibles son las de la tabla, en el orden del catálogo. Sin nada elegido —o si de
// lo elegido ya no existe ninguna—, las de siempre.
func ColumnasVisibles(m Modelo, elegidas []string) []string {
	var out []string
	for _, c := range ColumnasPosibles(m) {
		if slices.Contains(elegidas, c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return m.Lista
	}
	return out
}
