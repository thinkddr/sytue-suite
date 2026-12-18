// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"context"
	"sync/atomic"
)

// CierreEnSynapse anota si una retirada del ciclo de vida de Matrix cerró en
// Synapse la cuenta de Rooms de una persona (la humana, @sytue_<sub>) que estaba
// abierta. Lo apunta el cliente de Synapse justo antes del PUT que la bloquea, y
// lo lee el almacén si después deshace la marca de esa retirada: solo vuelve a
// abrir lo que esa misma orden cerró.
//
// Va en el contexto de la llamada porque la llamada la hace una función que el
// almacén recibe del servicio, y así ni el almacén conoce el cliente ni el
// cliente el almacén. Las cuentas de almacenamiento (las de cada producto en cada
// organización) no se anotan: no se reabren nunca al activar, sino al volver a
// usarlas, bajo la puerta del espejo (Client.EnsureStorageUser).
type CierreEnSynapse struct{ cerro atomic.Bool }

type cierreEnSynapseKey struct{}

// ConCierreEnSynapse devuelve un contexto en el que el cliente de Synapse anota
// en c si cierra la cuenta humana.
func ConCierreEnSynapse(ctx context.Context, c *CierreEnSynapse) context.Context {
	return context.WithValue(ctx, cierreEnSynapseKey{}, c)
}

// AnotarCierreEnSynapse apunta que la orden en curso va a cerrar una cuenta
// humana que estaba abierta. Se llama ANTES del PUT: si la respuesta no llega,
// Synapse pudo aplicarlo igual. Sin anotador en el contexto no hace nada.
func AnotarCierreEnSynapse(ctx context.Context) {
	if c, ok := ctx.Value(cierreEnSynapseKey{}).(*CierreEnSynapse); ok && c != nil {
		c.cerro.Store(true)
	}
}

// Cerro dice si la orden llegó a cerrar (o a intentar cerrar) la cuenta humana.
func (c *CierreEnSynapse) Cerro() bool { return c != nil && c.cerro.Load() }
