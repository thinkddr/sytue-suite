// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !windows && (!darwin || ios) && (!linux || android)

package escritorio

func enlacesDeCorreo(string) (bool, error) { return false, ErrNoDisponible }

func pedirEnlacesDeCorreo(string, string) error { return ErrNoDisponible }
