// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !(linux || darwin || windows) || android || ios

package escritorio

func programarTareaEnFondo(string, string, string, bool) error { return ErrNoDisponible }

func tareaEnFondoProgramada(string) bool { return false }

func tareaEnFondoDisponible() bool { return false }

func tareaEnFondoUsaBandeja(string) bool { return false }
