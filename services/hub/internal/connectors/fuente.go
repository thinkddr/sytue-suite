// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"context"
	"errors"
	"net/http"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
)

// # La actividad reciente de un producto que ya no vive en el servidor
//
// Notes, Bases, el ERP y «Mi unidad» de Drive guardan en su servicio mientras la fuente
// de la cuenta siga `legacy` (ADR 0086). Desde que un dispositivo pasa sus datos al repositorio privado,
// esa fuente queda congelada: el servicio sigue contestando a la búsqueda, pero con lo
// de antes de pasar, y nunca con lo nuevo. La actividad reciente del Hub la leen la
// portada de la web, la de One y su widget, y con la cuenta ya en el repositorio
// privado enseñaba como «reciente» lo último que hubo en el servidor, para siempre.
//
// Así que antes de pedirle los recientes, el conector pregunta al servicio el modo de
// la fuente de quien pregunta, por la misma ruta con la que una app elige entre la API
// y su repositorio (`/private-storage/migration`), y solo los pide si sigue `legacy`:
// la misma regla que el widget aplica en el dispositivo (apps/nucleo/widgets/fuentes,
// `conModo`). Si no se puede saber, el origen falla: se dice que no respondió antes que
// enseñar lo congelado.
//
// La búsqueda con término no pasa por aquí: lo congelado sigue siendo lo que había, y
// buscarlo encuentra lo que la persona tenía hasta el día en que pasó sus datos.

// fuenteLegacy es el modo de la fuente que sigue siendo la del servidor
// (cifrado.FuenteLegacy en las apps).
const fuenteLegacy = "legacy"

// rutaEstadoFuente es la del estado de la fuente en Notes, Bases, el ERP y Drive; la sirven
// bajo la misma raíz que su búsqueda y sus recientes.
const rutaEstadoFuente = "/api/v1/private-storage/migration"

// ErrFuentePrivada es lo que devuelve el Recent de un conector cuya fuente ya no es la
// del servidor: no es un fallo (el fan-out lo da como SourceResult.Private), sino la
// señal de que la actividad de ese producto la tiene que leer el dispositivo de su
// repositorio privado. Antes se devolvía vacío, y el vacío no se distinguía de «no hay
// nada»: ni One ni la web podían decir que faltaba.
var ErrFuentePrivada = errors.New("conector: la fuente de este producto está en el repositorio privado")

var (
	errSinIdentidad = errors.New("conector: sin identidad para preguntar el modo de la fuente")
	errEstadoFuente = errors.New("conector: estado de la fuente inválido")
	errAmbitoFuente = errors.New("conector: ámbito de la fuente inválido")
)

// fuenteEnServidor dice si la fuente de `producto` de quien pregunta (los claims de
// `ctx`, que son los del token) sigue en el servidor. false con ErrFuentePrivada: sus
// datos viven ya en el repositorio privado y lo del servicio está congelado.
func (c *httpClient) fuenteEnServidor(ctx context.Context, token, producto string) (bool, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return false, errSinIdentidad
	}
	scope := storage.Scope{Tenant: claims.Tenant, Subject: claims.Subject, Product: producto}
	cabecera, err := storage.EncodeScopeHeader(scope)
	if err != nil {
		return false, errAmbitoFuente
	}
	// Lo común de las dos formas en que contestan: Drive da el estado de antes
	// (storage.LegacyMigrationState) y los demás lo dan con su versión y lo compartido
	// (storage.AppMigrationState, que lo lleva dentro). Lo que aquí importa, el modo y que
	// sea de quien pregunta, está en las dos.
	var estado storage.LegacyMigrationState
	if err := c.getJSONCon(ctx, token, rutaEstadoFuente, nil, http.Header{storage.ScopeHeader: {cabecera}}, &estado); err != nil {
		return false, err
	}
	if estado.Validate(scope) != nil {
		return false, errEstadoFuente
	}
	if estado.Mode != fuenteLegacy {
		return false, ErrFuentePrivada
	}
	return true, nil
}
