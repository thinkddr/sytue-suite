// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los tipos de origen (`ConnKind`).
const (
	OrigenREST      = "rest"
	OrigenPostgres  = "postgres"
	OrigenMySQL     = "mysql"
	OrigenSQLServer = "sqlserver"
	OrigenPasarela  = "gateway"
	OrigenBases     = "bases"
)

// OrigenesSQL son las bases de datos a las que se les manda un SELECT (`SQL_KINDS`):
// comparten formulario y consulta, y la clave de la consulta es la del tipo.
var OrigenesSQL = []string{OrigenPostgres, OrigenMySQL, OrigenSQLServer}

// EsSQL dice si ese origen es una de ellas.
func EsSQL(clase string) bool { return slices.Contains(OrigenesSQL, clase) }

// TablaExterna es `ExternalTable`: une una tabla con formato de la hoja con la conexión y
// la consulta que la llenaron. Los datos siguen en las celdas, y la credencial la guarda el
// servidor: aquí solo hay lo que hace falta para volver a pedirlos.
type TablaExterna struct {
	// Tabla es el nombre de la tabla con formato.
	Tabla    string `json:"table"`
	Conexion string `json:"connectionId"` //nolint:tagliatelle // el nombre lo fija la web
	// Ancla es la celda A1 de su esquina superior izquierda.
	Ancla string `json:"anchor"`
	Spec  Spec   `json:"spec"`
	// Pasos se aplican a lo que contesta el origen antes de escribirlo.
	Pasos []Paso `json:"transform,omitempty"`
	// Actualizada es la hora ISO del último refresco que salió bien.
	Actualizada string       `json:"refreshedAt,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Procedencia *Procedencia `json:"provenance,omitempty"`
}

// Spec es `ExtQuerySpec`: qué se pide al origen. Solo uno de ellos.
type Spec struct {
	Rest      *Rest     `json:"rest,omitempty"`
	Postgres  *Postgres `json:"postgres,omitempty"`
	MySQL     *Postgres `json:"mysql,omitempty"`
	SQLServer *Postgres `json:"sqlserver,omitempty"`
	Pasarela  *Pasarela `json:"gateway,omitempty"`
	Bases     *Bases    `json:"bases,omitempty"`
}

// sql es la parte de la consulta que le toca a una base de datos; nil si no lo es.
func (s *Spec) sql(clase string) **Postgres {
	switch clase {
	case OrigenPostgres:
		return &s.Postgres
	case OrigenMySQL:
		return &s.MySQL
	case OrigenSQLServer:
		return &s.SQLServer
	}
	return nil
}

// Rest es una petición a una API.
type Rest struct {
	Metodo     string            `json:"method,omitempty"` // solo «POST»; sin él es GET
	Ruta       string            `json:"path,omitempty"`
	Parametros map[string]string `json:"query,omitempty"`
	Cabeceras  map[string]string `json:"headers,omitempty"`
	Cuerpo     json.RawMessage   `json:"body,omitempty"`
	// Raiz es dónde está la lista dentro de la respuesta («data.items»).
	Raiz string `json:"root_path,omitempty"`
}

// Postgres es una sentencia SELECT, para cualquiera de las bases de datos.
type Postgres struct {
	SQL        string `json:"sql"`
	Parametros []any  `json:"params,omitempty"`
}

// Pasarela es la consulta a una aplicación conectada. Su forma la define el conector de
// esa aplicación, así que se guarda y se manda tal cual.
type Pasarela struct {
	Spec json.RawMessage `json:"spec"`
}

// Bases va vacío: qué tabla o qué vista se lee lo dice el token de la conexión.
type Bases struct{}

// Clase es `kindOfSpec`: el tipo de origen de una consulta guardada en el documento.
func (s Spec) Clase() string {
	switch {
	case s.Bases != nil:
		return OrigenBases
	case s.Pasarela != nil:
		return OrigenPasarela
	}
	for _, c := range OrigenesSQL {
		if *s.sql(c) != nil {
			return c
		}
	}
	return OrigenREST
}

// Procedencia es `ExtProvenance`: de qué base y qué tabla vienen los datos y quién lo
// concedió. Solo la declara Sytue Bases.
type Procedencia struct {
	Fuente  string  `json:"source"`
	Base    string  `json:"baseName"`           //nolint:tagliatelle // el nombre lo fija la web
	Tabla   string  `json:"tableName"`          //nolint:tagliatelle // el nombre lo fija la web
	Vista   string  `json:"viewName,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Cuando  string  `json:"grantedAt"`          //nolint:tagliatelle // el nombre lo fija la web
	Quien   string  `json:"grantedBy"`          //nolint:tagliatelle // el nombre lo fija la web
	Version float64 `json:"version"`
}

var reAncla = expresion.Perezosa(`^[A-Z]+[1-9][0-9]*$`)

// SanearExternas son las `externalTables` de una hoja leída; lo que no vale, fuera, como en
// `sanitizeSheet`.
func SanearExternas(crudo json.RawMessage) []TablaExterna {
	lista, _ := listaDe(crudo)
	var out []TablaExterna
	for _, c := range lista {
		if t, ok := sanearExterna(objetoDe(c)); ok {
			out = append(out, t)
		}
	}
	return out
}

// sanearExterna es `sanitizeExternalTable`: exige lo mínimo para poder refrescar.
func sanearExterna(o map[string]json.RawMessage) (TablaExterna, bool) {
	tabla, _ := textoDe(o["table"])
	conexion, _ := textoDe(o["connectionId"])
	ancla, _ := textoDe(o["anchor"])
	spec, ok := SanearSpec(o["spec"])
	if !ok || blanco(tabla) || blanco(conexion) || !reAncla.MatchString(ancla) {
		return TablaExterna{}, false
	}
	cuando, _ := textoDe(o["refreshedAt"])
	return TablaExterna{
		Tabla: strings.TrimSpace(tabla), Conexion: strings.TrimSpace(conexion), Ancla: ancla, Spec: spec,
		Pasos: SanearPasos(o["transform"]), Actualizada: cuando, Procedencia: SanearProcedencia(o["provenance"]),
	}, true
}

// SanearSpec es `sanitizeQuerySpec`.
func SanearSpec(crudo json.RawMessage) (Spec, bool) {
	o := objetoDe(crudo)
	switch {
	case esObjeto(o["bases"]):
		return Spec{Bases: &Bases{}}, true
	case esObjeto(o["gateway"]):
		g := objetoDe(o["gateway"])["spec"]
		if !esObjeto(g) {
			return Spec{}, false
		}
		return Spec{Pasarela: &Pasarela{Spec: g}}, true
	}
	for _, clase := range OrigenesSQL {
		if !esObjeto(o[clase]) {
			continue
		}
		p := objetoDe(o[clase])
		sql, _ := textoDe(p["sql"])
		if blanco(sql) {
			return Spec{}, false
		}
		q := &Postgres{SQL: sql}
		lista, _ := listaDe(p["params"])
		for _, c := range lista {
			var v any
			if !esObjeto(c) && json.Unmarshal(c, &v) == nil { // solo escalares
				q.Parametros = append(q.Parametros, v)
			}
		}
		var out Spec
		*out.sql(clase) = q
		return out, true
	}
	if esObjeto(o["rest"]) {
		r := objetoDe(o["rest"])
		out := &Rest{Parametros: textosDe(r["query"]), Cabeceras: textosDe(r["headers"]), Cuerpo: r["body"]}
		if m, _ := textoDe(r["method"]); m == "POST" {
			out.Metodo = m
		}
		out.Ruta, _ = textoDe(r["path"])
		out.Raiz, _ = textoDe(r["root_path"])
		return Spec{Rest: out}, true
	}
	return Spec{}, false
}

// textosDe es `sanitizeStrMap`: los pares de texto con clave; nil si no queda ninguno.
func textosDe(crudo json.RawMessage) map[string]string {
	var out map[string]string
	for k, c := range objetoDe(crudo) {
		s, ok := textoDe(c)
		if k == "" || !ok {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[k] = s
	}
	return out
}

// SanearProcedencia es `sanitizeProvenance`: la que declara el servicio (snake_case) o la ya
// guardada en el documento (camelCase); nil si no vale.
func SanearProcedencia(crudo json.RawMessage) *Procedencia {
	o := objetoDe(crudo)
	if f, _ := textoDe(o["source"]); f != "sytue-bases" {
		return nil
	}
	txt := func(claves ...string) string {
		for _, k := range claves {
			if s, _ := textoDe(o[k]); s != "" {
				if r := []rune(s); len(r) > topeProcedencia {
					s = string(r[:topeProcedencia])
				}
				return s
			}
		}
		return ""
	}
	p := &Procedencia{
		Fuente: "sytue-bases", Base: txt("base_name", "baseName"), Tabla: txt("table_name", "tableName"), Vista: txt("view_name", "viewName"),
		Quien: txt("granted_by", "grantedBy"), Cuando: txt("granted_at", "grantedAt"), Version: 1,
	}
	if p.Base == "" || p.Tabla == "" {
		return nil
	}
	var v *float64
	if len(o["version"]) > 0 && json.Unmarshal(o["version"], &v) == nil && v != nil && !math.IsInf(*v, 0) {
		p.Version = *v
	}
	return p
}

// topeProcedencia es lo que se guarda como mucho de cada texto de la procedencia.
const topeProcedencia = 200
