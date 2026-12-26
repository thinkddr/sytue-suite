// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !darwin || ios

package escritorio

func puedeCompartir() bool { return false }

func compartir(uintptr, []string, string, Ancla) error { return ErrNoDisponible }
