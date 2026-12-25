// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !darwin || ios

package escritorio

func hayMenu() bool { return false }

func ponerMenu(Menu) error { return ErrNoDisponible }
