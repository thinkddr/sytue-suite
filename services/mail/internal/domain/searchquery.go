// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import "git.sytue.eu/sytue/one/apps/nucleo/mail/model"

// SearchQuery es la consulta ya desmontada en criterios. El analizador es el de
// apps/nucleo/mail/model, el mismo que usa la búsqueda sobre la bóveda.
type SearchQuery = model.SearchQuery

// ParseSearchQuery desmonta una consulta en criterios (ver model.ParseSearchQuery).
func ParseSearchQuery(q string) SearchQuery { return model.ParseSearchQuery(q) }
