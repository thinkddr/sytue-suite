// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js

package cast

import (
	"bytes"
	"os"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// grabacionesDePaso son las de una app sin almacén: se puede grabar igual, pero la clave solo
// está en memoria y al cerrar se pierden.
func grabacionesDePaso() (*Grabaciones, error) {
	carpeta, err := os.MkdirTemp("", "sytue-cast-")
	if err != nil {
		return nil, err
	}
	s, err := offline.OpenWithSecrets(carpeta, clavesEnMemoria{})
	if err != nil {
		_ = os.RemoveAll(carpeta)
		return nil, err
	}
	return &Grabaciones{s: s, dueno: "-", dePaso: carpeta}, nil
}

type clavesEnMemoria map[string][]byte

func (c clavesEnMemoria) Read(k string) ([]byte, error) { return bytes.Clone(c[k]), nil }

func (c clavesEnMemoria) Write(k string, v []byte) error {
	c[k] = bytes.Clone(v)
	return nil
}
