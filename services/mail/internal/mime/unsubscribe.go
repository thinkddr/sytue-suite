// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mime

import "git.sytue.eu/sytue/one/apps/nucleo/eml"

// Unsubscribe son los métodos de baja que anuncia un mensaje. El analizador es el de
// apps/nucleo/eml, el mismo con el que un dispositivo los lee de la bóveda.
type Unsubscribe = eml.Unsubscribe

// ParseUnsubscribe extrae los métodos de baja de un mensaje crudo (ver eml).
func ParseUnsubscribe(raw []byte) Unsubscribe { return eml.ParseUnsubscribe(raw) }
