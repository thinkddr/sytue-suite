// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !darwin && !linux && !windows

package escritorio

func accionesDeAviso() (botones, texto bool) { return false, false }
