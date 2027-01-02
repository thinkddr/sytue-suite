// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DocActividad es una línea de la auditoría de un documento (domain.EntradaAuditoria):
// un grupo de operaciones de una persona, del mismo tipo y clave, en el mismo minuto.
// Nunca trae el contenido de lo escrito.
type DocActividad struct {
	SeqDesde  int64     `json:"seq_desde"`
	SeqHasta  int64     `json:"seq_hasta"`
	AuthorSub string    `json:"author_sub"`
	Kind      string    `json:"kind"`
	Key       string    `json:"key"`
	Count     int       `json:"count"`
	At        time.Time `json:"at"`
	// Paths es dónde tocaron los parches del grupo (hoja/celda, diapositiva/caja).
	Paths []string `json:"paths"`
}

// PaginaActividad es una página de la auditoría (`office/model.PaginaAuditoria`).
type PaginaActividad struct {
	Entradas []DocActividad `json:"entries"`
	// Siguiente es el `before_seq` de la página de detrás; 0, no hay más.
	Siguiente int64 `json:"next_before_seq"` //nolint:tagliatelle // el cable del servicio
	// Nombres son los de los autores que el directorio conoce, por su `sub`: el servicio
	// guarda el `sub`, que no se puede leer. Los pone [Directorio.Nombres], como el BFF
	// `api/audit.ts` de la web.
	Nombres map[string]string `json:"-"`
}

// OpsPorPaginaActividad son las operaciones que resume cada página: las de la web
// (`PAGINA` de ActividadPanel.tsx).
const OpsPorPaginaActividad = 100

// Actividad es GET …/audit: quién cambió qué y cuándo, SOLO para el propietario (403 al
// resto). Trae las operaciones más recientes, o las anteriores a `antesDe` si no es 0.
func (d *Docs) Actividad(ctx context.Context, id string, antesDe int64) (PaginaActividad, error) {
	q := url.Values{"limit": {strconv.Itoa(OpsPorPaginaActividad)}}
	if antesDe > 0 {
		q.Set("before_seq", strconv.FormatInt(antesDe, 10))
	}
	return JSON[PaginaActividad](ctx, d.c, Request{Path: "/documents/" + url.PathEscape(id) + "/audit", Query: q})
}

// Autores son las personas distintas de esas entradas, por orden de aparición
// (`personasDeActividad` de la web).
func Autores(es []DocActividad) []string {
	var out []string
	for _, e := range es {
		if !slices.Contains(out, e.AuthorSub) {
			out = append(out, e.AuthorSub)
		}
	}
	return out
}

// maxRutasActividad: cuántas rutas se nombran en la línea; el resto, «…».
const maxRutasActividad = 3

// RutaCorta es una ruta de parche en pocas palabras: la celda (`B2`), la caja
// (`boxes·html`) o la propiedad de la hoja o la diapositiva (`freeze`), sin el id de la
// hoja, que es un UUID. Es `rutaCorta` de editor/state/actividad.ts.
func RutaCorta(ruta string) string {
	partes := strings.Split(ruta, "/")
	if partes[0] != "sheets" && partes[0] != "slides" {
		return ruta
	}
	var resto []string
	if len(partes) > 2 {
		resto = partes[2:]
	}
	switch {
	case len(resto) > 1 && resto[0] == "cells":
		return resto[1]
	case len(resto) > 0 && resto[0] == "boxes":
		cola := []string{"boxes"}
		if len(resto) > 2 {
			cola = append(cola, resto[2:]...)
		}
		return strings.Join(cola, "·")
	case len(resto) > 0:
		return strings.Join(resto, "/")
	}
	return partes[0]
}

// QueToco es qué tocó el grupo: las celdas o cajas de sus parches, o la clave (o el tipo).
func (a DocActividad) QueToco() string {
	var cortas []string
	vistas := map[string]bool{}
	for _, p := range a.Paths {
		if c := RutaCorta(p); !vistas[c] {
			vistas[c] = true
			cortas = append(cortas, c)
		}
	}
	if len(cortas) == 0 {
		if a.Key != "" {
			return a.Key
		}
		return a.Kind
	}
	out := strings.Join(cortas[:min(len(cortas), maxRutasActividad)], ", ")
	if len(cortas) > maxRutasActividad {
		out += ", …"
	}
	return out
}

// AutorActividad es el nombre de quien hizo el cambio o, sin él, un resumen de su `sub`
// (`autorDeActividad` de la web).
func AutorActividad(sub string, nombres map[string]string) string {
	if n := nombres[sub]; n != "" {
		return n
	}
	return sub[:min(len(sub), 8)]
}
