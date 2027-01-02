//go:build linux || darwin

// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"os"
	"syscall"
)

// enFichero son `n` bytes a cero en un fichero temporal. Se borra nada más abrirlo: el sitio
// vuelve al soltarlo, y también si el proceso muere antes.
func enFichero(n int) (datos []byte, soltar func(), err error) {
	if n == 0 {
		return nil, func() {}, nil
	}
	f, err := os.CreateTemp("", "sytue-lienzo-*")
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	if err := os.Remove(f.Name()); err != nil {
		return nil, nil, err
	}
	// Se escribe entero, en vez de estirarlo: con el disco lleno, esto da un error y tocar
	// después una página sin sitio mata el proceso.
	ceros := make([]byte, 1<<20)
	for queda := n; queda > 0; {
		m, err := f.Write(ceros[:min(queda, len(ceros))])
		if err != nil {
			return nil, nil, err
		}
		queda -= m
	}
	datos, err = syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED) //nolint:gosec // un descriptor cabe en un int
	if err != nil {
		return nil, nil, err
	}
	return datos, func() { _ = syscall.Munmap(datos) }, nil
}
