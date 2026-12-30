// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Conexion es `DataConnection`: un origen ya conectado. La credencial no viene nunca: el
// servidor la guarda cifrada y solo dice si la hay.
type Conexion struct {
	ID     string          `json:"id"`
	Nombre string          `json:"name"`
	Clase  string          `json:"kind"`
	Config json.RawMessage `json:"config"`
	// ConCredencial dice si el servidor guarda una.
	ConCredencial bool `json:"has_credentials"`
	// PuedeEditar es `can_edit`; un servicio que no lo manda la deja editar.
	PuedeEditar *bool `json:"can_edit"`
}

// Editable es `canEditConnection`: la cambia o la borra quien la creó o quien administra la
// organización.
func (c Conexion) Editable() bool { return c.PuedeEditar == nil || *c.PuedeEditar }

// Valida es lo que `parseConnections` exige a cada una de la lista.
func (c Conexion) Valida() bool {
	switch c.Clase {
	case OrigenREST, OrigenPostgres, OrigenMySQL, OrigenSQLServer, OrigenPasarela, OrigenBases:
		return c.ID != "" && c.Nombre != ""
	}
	return false
}

// Direccion es adónde va la conexión, para reconocerla en la lista: la URL de una API, o
// «usuario@servidor/base»; "" en las que no la tienen.
func (c Conexion) Direccion() string {
	o := objetoDe(c.Config)
	txt := func(k string) string { s, _ := textoDe(o[k]); return s }
	switch c.Clase {
	case OrigenREST:
		return txt("base_url")
	case OrigenPostgres, OrigenMySQL, OrigenSQLServer:
		out := txt("user") + "@" + txt("host")
		if b := txt("database"); b != "" {
			out += "/" + b
		}
		return out
	}
	return ""
}

// Guardada es una consulta con nombre, que cuelga de su origen y sirve en cualquier hoja de
// la organización.
type Guardada struct {
	ID     string
	Nombre string
	Spec   Spec
}

// Las formas de acreditarse ante una API, en el orden de la web.
const (
	AuthOAuth   = "oauth2_client_credentials"
	AuthClave   = "api_key"
	AuthToken   = "bearer"
	AuthBasica  = "basic"
	AuthNinguna = "none"
)

// FormConexion es lo que se teclea para conectar un origen nuevo. El secreto vive solo aquí
// y en la petición que lo lleva al servidor: ni en el documento ni en el disco.
type FormConexion struct {
	Clase, Nombre string

	// Una API.
	URL, Auth                                string
	ClaveEn, ClaveNombre                     string // "header" o "query"
	Usuario                                  string // también el de PostgreSQL
	TokenURL, ClienteID, Permisos, Audiencia string

	// PostgreSQL.
	Servidor, Puerto, Base, Cifrado string

	Secreto string
}

// ModosCifrado son los `sslmode` que admite cada base de datos, el recomendado primero.
// MySQL y SQL Server no saben cifrar «si se puede».
func ModosCifrado(clase string) []string {
	if clase == OrigenPostgres {
		return []string{"prefer", "require", "verify-full", "verify-ca", "allow", "disable"}
	}
	return []string{"require", "verify-full", "disable"}
}

// PuertoDe es el puerto de costumbre de cada base de datos.
func PuertoDe(clase string) string {
	return map[string]string{OrigenPostgres: "5432", OrigenMySQL: "3306", OrigenSQLServer: "1433"}[clase]
}

// PideSecreto dice si con lo elegido hay credencial que escribir.
func (f FormConexion) PideSecreto() bool { return f.Clase != OrigenREST || f.Auth != AuthNinguna }

// Completo es `connFormComplete`: lo mínimo para que el servicio la acepte.
func (f FormConexion) Completo() bool {
	hay := func(campos ...string) bool { return !slices.ContainsFunc(campos, blanco) }
	if !hay(f.Nombre) {
		return false
	}
	switch f.Clase {
	case OrigenBases:
		return strings.HasPrefix(strings.TrimSpace(f.Secreto), "sbc_")
	case OrigenPostgres, OrigenMySQL, OrigenSQLServer:
		return hay(f.Servidor, f.Base, f.Usuario)
	}
	switch f.Auth {
	case AuthClave:
		return hay(f.URL, f.ClaveNombre) && f.Secreto != ""
	case AuthOAuth:
		return hay(f.URL, f.TokenURL, f.ClienteID, f.Secreto)
	case AuthToken, AuthBasica:
		return hay(f.URL) && f.Secreto != ""
	}
	return hay(f.URL)
}

// CuerpoConexion es lo que se manda para crear o cambiar una conexión.
type CuerpoConexion struct {
	Nombre string `json:"name"`
	Clase  string `json:"kind"`
	Config any    `json:"config"`
	// Credenciales ausente no toca la que haya.
	Credenciales *Credenciales `json:"credentials,omitempty"`
}

// Credenciales es el secreto, solo de ida.
type Credenciales struct {
	Secreto string `json:"secret"`
}

// Cuerpo es `buildConnectionBody`.
func (f FormConexion) Cuerpo() CuerpoConexion {
	limpio := strings.TrimSpace
	out := CuerpoConexion{Nombre: limpio(f.Nombre), Clase: f.Clase}
	switch f.Clase {
	case OrigenBases:
		out.Config, out.Credenciales = struct{}{}, &Credenciales{Secreto: limpio(f.Secreto)}
		return out
	case OrigenPostgres, OrigenMySQL, OrigenSQLServer:
		c := map[string]any{"host": limpio(f.Servidor), "database": limpio(f.Base), "user": limpio(f.Usuario)}
		if p, err := strconv.Atoi(limpio(f.Puerto)); err == nil && p > 0 {
			c["port"] = p
		}
		if f.Cifrado != "" {
			c["sslmode"] = f.Cifrado
		}
		out.Config = c
	default:
		auth := map[string]any{"type": f.Auth}
		switch f.Auth {
		case AuthClave:
			auth["in"], auth["name"] = f.ClaveEn, limpio(f.ClaveNombre)
		case AuthBasica:
			auth["username"] = limpio(f.Usuario)
		case AuthOAuth:
			auth["token_url"], auth["client_id"] = limpio(f.TokenURL), limpio(f.ClienteID)
			if s := limpio(f.Permisos); s != "" {
				auth["scope"] = s
			}
			if s := limpio(f.Audiencia); s != "" {
				auth["audience"] = s
			}
		}
		out.Config = map[string]any{"base_url": limpio(f.URL), "auth": auth}
	}
	if f.PideSecreto() && f.Secreto != "" {
		out.Credenciales = &Credenciales{Secreto: f.Secreto}
	}
	return out
}

// Parametro es uno de los de la URL de una API.
type Parametro struct{ Clave, Valor string }

// FormConsulta es lo que se escribe para decir qué traer.
type FormConsulta struct {
	Clase string

	Metodo, Ruta, Raiz string // una API
	Parametros         []Parametro

	SQL string // una base de datos

	// Una aplicación conectada: el conjunto de datos y la consulta, con los nombres que
	// aceptan todos los conectores de la pasarela.
	Conjunto, Consulta string
}

// Spec es `buildQuerySpec`; false si aún no dice qué traer. Pedir la dirección de una API
// sin más es una consulta legítima.
func (f FormConsulta) Spec() (Spec, bool) {
	switch f.Clase {
	case OrigenBases:
		return Spec{Bases: &Bases{}}, true
	case OrigenPostgres, OrigenMySQL, OrigenSQLServer:
		sql := strings.TrimSpace(f.SQL)
		var s Spec
		*s.sql(f.Clase) = &Postgres{SQL: sql}
		return s, sql != ""
	case OrigenPasarela:
		o := map[string]string{}
		if s := strings.TrimSpace(f.Conjunto); s != "" {
			o["dataset"] = s
		}
		if s := strings.TrimSpace(f.Consulta); s != "" {
			o["query"] = s
		}
		b, err := json.Marshal(o)
		return Spec{Pasarela: &Pasarela{Spec: b}}, err == nil && len(o) > 0
	}
	r := &Rest{Ruta: strings.TrimSpace(f.Ruta), Raiz: strings.TrimSpace(f.Raiz)}
	if f.Metodo == "POST" {
		r.Metodo = "POST"
	}
	for _, p := range f.Parametros {
		if k := strings.TrimSpace(p.Clave); k != "" {
			if r.Parametros == nil {
				r.Parametros = map[string]string{}
			}
			r.Parametros[k] = p.Valor
		}
	}
	return Spec{Rest: r}, true
}

// FormularioDe es `querySpecToForm`: una consulta guardada, de vuelta al formulario.
func FormularioDe(s Spec, clase string) FormConsulta {
	f := FormConsulta{Clase: clase, Metodo: "GET"}
	switch {
	case EsSQL(clase):
		if q := *s.sql(clase); q != nil {
			f.SQL = q.SQL
		}
	case clase == OrigenPasarela && s.Pasarela != nil:
		o := objetoDe(s.Pasarela.Spec)
		f.Conjunto, _ = textoDe(o["dataset"])
		f.Consulta, _ = textoDe(o["query"])
	case clase == OrigenREST && s.Rest != nil:
		if s.Rest.Metodo == "POST" {
			f.Metodo = "POST"
		}
		f.Ruta, f.Raiz = s.Rest.Ruta, s.Rest.Raiz
		for _, k := range slices.Sorted(maps.Keys(s.Rest.Parametros)) {
			f.Parametros = append(f.Parametros, Parametro{Clave: k, Valor: s.Rest.Parametros[k]})
		}
	}
	return f
}

// ---- errores ----

// Arreglo es a dónde tiene que ir quien consulta para arreglarlo.
type Arreglo string

// Los arreglos posibles (`QueryFix`).
const (
	ArregloCredencial Arreglo = "credential"
	ArregloConsulta   Arreglo = "query"
	ArregloConexion   Arreglo = "connection"
	ArregloReintentar Arreglo = "retry"
	ArregloAdmin      Arreglo = "admin"
	ArregloSesion     Arreglo = "session"
)

// Consejo es `QueryAdvice`: qué ha pasado y qué hacer, en claves del catálogo.
type Consejo struct {
	Titulo, Accion string
	// Dicho es el título cuando lo escribe el servidor.
	Dicho   string
	Arreglo Arreglo
}

// ConsejoDe es `queryErrorAdvice`: el fallo de una consulta traducido a algo que se pueda
// hacer. `codigo` y `mensaje` son los del cuerpo del error.
//
// La web tiene parte de estas frases escritas en español en `dataquery.ts`, sin clave de
// catálogo; donde le pasa, aquí va la clave que dice lo más parecido.
//
//nolint:gocyclo // una rama por código, como en la web
func ConsejoDe(codigo, mensaje string, estado int, clase string) Consejo {
	adv := func(cual string, a Arreglo) Consejo {
		return Consejo{Titulo: "extdata.adv." + cual + ".title", Accion: "extdata.adv." + cual + ".action", Arreglo: a}
	}
	if codigo == "" {
		codigo = strconv.Itoa(estado)
	}
	pasarela := clase == OrigenPasarela
	// Sytue Bases contesta 400 con la conexión revocada o caducada: no hay consulta que
	// corregir, hace falta otro token.
	if clase == OrigenBases && (estado == 400 || codigo == "bad_request") {
		return Consejo{Titulo: "extdata.bases.revoked.title", Accion: "extdata.bases.revoked.action", Arreglo: ArregloCredencial}
	}
	if estado == 401 {
		return adv("session", ArregloSesion)
	}
	switch codigo {
	case "connection_not_allowed":
		return Consejo{Titulo: "extdata.msg.notAllowed", Arreglo: ArregloAdmin}
	case "too_many_requests", "429":
		return adv("rate", ArregloReintentar)
	case "timeout", "504":
		c := adv("timeout", ArregloConsulta)
		if !pasarela {
			c.Titulo = "extdata.msg.timeout"
		}
		return c
	case "not_found", "404":
		if pasarela {
			return adv("gone", ArregloConexion)
		}
		return adv("sourceGone", ArregloConexion)
	case "bad_request", "invalid_request", "400":
		c := Consejo{Titulo: "extdata.msg.badRequest", Dicho: strings.TrimSpace(mensaje), Accion: "extdata.adv.badRequest.action", Arreglo: ArregloConsulta}
		if EsSQL(clase) {
			c.Accion = "extdata.field.sql.hint"
		}
		return c
	}
	if pasarela {
		return adv("appError", ArregloAdmin)
	}
	switch codigo {
	case "upstream_unreachable":
		c := Consejo{Titulo: "extdata.adv.unreachable.title", Accion: "extdata.adv.rate.action", Arreglo: ArregloConexion}
		if EsSQL(clase) {
			c.Accion = "extdata.field.host.hint"
		}
		return c
	case "encryption_unavailable":
		return adv("noVault", ArregloAdmin)
	}
	c := adv("dbError", ArregloCredencial)
	if clase == OrigenREST {
		c = adv("apiError", ArregloCredencial)
	}
	if codigo != "upstream_error" && codigo != "502" {
		c.Titulo = "extdata.msg.generic"
	}
	return c
}

// MensajeDe es `dataQueryErrorMessage`: la clave de lo que se dice cuando falla una
// operación sobre las conexiones, no una consulta.
func MensajeDe(codigo string, estado int) string {
	switch codigo {
	case "connection_not_allowed":
		return "extdata.msg.notAllowed"
	case "connection_owner_only":
		return "extdata.msg.ownerOnly"
	case "encryption_unavailable":
		return "extdata.msg.noEncryption"
	case "upstream_error":
		return "extdata.msg.upstream"
	case "timeout":
		return "extdata.msg.timeout"
	case "upstream_unreachable":
		return "extdata.msg.unreachable"
	}
	switch estado {
	case 400:
		return "extdata.msg.badRequest"
	case 401:
		return "extdata.msg.unauth"
	case 404:
		return "extdata.msg.notFound"
	case 429:
		return "extdata.msg.rate"
	}
	return "extdata.msg.generic"
}
