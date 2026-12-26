// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !windows

package escritorio

func ponerMiniatura(uintptr, []BotonMiniatura, func(string)) error { return ErrNoDisponible }
