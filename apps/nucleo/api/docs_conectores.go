// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// Los datos externos de Sytue Calcus (`/connectors` del servicio de documentos): los
// orígenes conectados de la organización, sus consultas guardadas y ejecutar una. Lo mismo
// que los BFF `api/connections.ts`, `api/connection-queries.ts` y `api/dataquery.ts`.
//
// La credencial de un origen solo viaja de ida, al crearlo o al renovarla: el servicio la
// guarda cifrada y no la devuelve.

// ErrNoEsTabla es que el origen ha contestado algo que no son filas y columnas.
var ErrNoEsTabla = errors.New("la respuesta no es una tabla")

// HayConectores dice si con este servicio se pueden traer datos de fuera: los de una
// organización, sí; los documentos que viven solo en el dispositivo o en un almacén
// privado no tienen quién guarde la credencial.
func (d *Docs) HayConectores() bool {
	return d != nil && d.private == nil && !d.privateMode && d.c != nil
}

func rutaConexion(id string) string { return "/connectors/" + url.PathEscape(id) }

// Conexiones son los orígenes ya conectados de la organización.
func (d *Docs) Conexiones(ctx context.Context) ([]consulta.Conexion, error) {
	if !d.HayConectores() {
		return nil, ErrPrivateDataOnly
	}
	r, err := JSON[struct {
		Connections []consulta.Conexion `json:"connections"`
	}](ctx, d.c, Request{Path: "/connectors/"})
	var out []consulta.Conexion
	for _, c := range r.Connections {
		if c.Valida() {
			out = append(out, c)
		}
	}
	return out, err
}

// CrearConexion conecta un origen nuevo.
func (d *Docs) CrearConexion(ctx context.Context, c consulta.CuerpoConexion) (consulta.Conexion, error) {
	if !d.HayConectores() {
		return consulta.Conexion{}, ErrPrivateDataOnly
	}
	r, err := PostJSON[struct {
		Connection consulta.Conexion `json:"connection"`
	}](ctx, d.c, "/connectors/", c)
	return r.Connection, err
}

// RenovarCredencial cambia solo la credencial de una conexión: el nombre y la
// configuración van como estaban, porque cambiar a dónde apunta la invalidaría.
func (d *Docs) RenovarCredencial(ctx context.Context, c consulta.Conexion, secreto string) error {
	if !d.HayConectores() {
		return ErrPrivateDataOnly
	}
	return d.sinCuerpo(ctx, http.MethodPatch, rutaConexion(c.ID)+"/", consulta.CuerpoConexion{
		Nombre: c.Nombre, Clase: c.Clase, Config: c.Config, Credenciales: &consulta.Credenciales{Secreto: secreto},
	})
}

// BorrarConexion quita un origen. Las tablas que lo usan conservan sus datos y dejan de
// poder actualizarse.
func (d *Docs) BorrarConexion(ctx context.Context, id string) error {
	if !d.HayConectores() {
		return ErrPrivateDataOnly
	}
	return d.sinCuerpo(ctx, http.MethodDelete, rutaConexion(id)+"/", nil)
}

// ConsultasDe son las consultas guardadas de un origen.
func (d *Docs) ConsultasDe(ctx context.Context, conexion string) ([]consulta.Guardada, error) {
	if !d.HayConectores() {
		return nil, ErrPrivateDataOnly
	}
	r, err := JSON[struct {
		Queries []struct {
			ID   string          `json:"id"`
			Name string          `json:"name"`
			Spec json.RawMessage `json:"spec"`
		} `json:"queries"`
	}](ctx, d.c, Request{Path: rutaConexion(conexion) + "/queries"})
	var out []consulta.Guardada
	for _, q := range r.Queries {
		if s, ok := consulta.SanearSpec(q.Spec); ok && q.ID != "" && q.Name != "" {
			out = append(out, consulta.Guardada{ID: q.ID, Nombre: q.Name, Spec: s})
		}
	}
	return out, err
}

// GuardarConsulta guarda una consulta con nombre en su origen: una nueva si no trae id, y
// si lo trae, esa misma.
func (d *Docs) GuardarConsulta(ctx context.Context, conexion string, q consulta.Guardada) error {
	if !d.HayConectores() {
		return ErrPrivateDataOnly
	}
	metodo, ruta := http.MethodPost, rutaConexion(conexion)+"/queries"
	if q.ID != "" {
		metodo, ruta = http.MethodPatch, ruta+"/"+url.PathEscape(q.ID)
	}
	return d.sinCuerpo(ctx, metodo, ruta, struct {
		Name string        `json:"name"`
		Spec consulta.Spec `json:"spec"`
	}{q.Nombre, q.Spec})
}

// BorrarConsulta quita una consulta guardada.
func (d *Docs) BorrarConsulta(ctx context.Context, conexion, id string) error {
	if !d.HayConectores() {
		return ErrPrivateDataOnly
	}
	return d.sinCuerpo(ctx, http.MethodDelete, rutaConexion(conexion)+"/queries/"+url.PathEscape(id), nil)
}

// EjecutarConsulta pide los datos al origen. No escribe nada en ningún sitio.
func (d *Docs) EjecutarConsulta(ctx context.Context, conexion string, s consulta.Spec) (consulta.Resultado, error) {
	if !d.HayConectores() {
		return consulta.Resultado{}, ErrPrivateDataOnly
	}
	crudo, err := PostJSONLectura[json.RawMessage](ctx, d.c, "/connectors/execute", struct {
		ConnectionID string        `json:"connection_id"`
		Query        consulta.Spec `json:"query"`
	}{conexion, s})
	if err != nil {
		return consulta.Resultado{}, err
	}
	r, ok := consulta.LeerResultado(crudo)
	if !ok {
		return consulta.Resultado{}, ErrNoEsTabla
	}
	return r, nil
}
