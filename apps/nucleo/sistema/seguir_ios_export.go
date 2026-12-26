// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build ios && cgo

package sistema

// Aparte de seguir_ios.go porque cgo no admite definiciones de C en el preámbulo de un
// fichero que exporta.

import "C"

import "git.sytue.eu/sytue/one/apps/nucleo/ajustes"

//export sytueCerrojosFondo
func sytueCerrojosFondo() { ajustes.AppEnFondo() }

//export sytueCerrojosPrimerPlano
func sytueCerrojosPrimerPlano() { ajustes.AppEnPrimerPlano() }

//export sytueCerrojosAgotado
func sytueCerrojosAgotado() { ajustes.FondoAgotado() }
