// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !(darwin && !ios) && !(linux && !android) && !windows

package escritorio

func apuntarReciente(string, string) error { return ErrNoDisponible }

func recientes() []string { return nil }

func olvidarRecientes() error { return ErrNoDisponible }
