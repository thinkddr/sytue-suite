// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build js

package cast

import "git.sytue.eu/sytue/one/apps/nucleo/offline"

// grabacionesDePaso: en wasm, que solo comprueba tipos, no hay almacén en disco.
func grabacionesDePaso() (*Grabaciones, error) { return nil, offline.ErrEncryptedStore }
