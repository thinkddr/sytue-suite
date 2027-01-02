// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !darwin || !cgo

package ajpeg

const disponible = false

func convertir(string) (string, func(), error) { return "", func() {}, ErrNoDisponible }
