// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !conjunto

package main

import "git.sytue.eu/sytue/one/apps/fyne/conjunto"

// secciones, sin la etiqueta `conjunto`, no hay ninguna: el Hub es solo el Hub, y cada
// producto, su propia app (conjunto.go).
var secciones []conjunto.Seccion
