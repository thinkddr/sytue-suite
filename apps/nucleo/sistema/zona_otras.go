// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !windows

package sistema

import "os"

func zonaDelSO() string {
	if destino, err := os.Readlink("/etc/localtime"); err == nil {
		if n := zonaDeEnlace(destino); valida(n) {
			return n
		}
	}
	return ""
}
