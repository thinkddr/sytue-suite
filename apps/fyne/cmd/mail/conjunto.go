// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build conjunto

package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/contacts"
)

// secciones son los productos que Sytue Mail lleva DENTRO en las tiendas de Apple (iOS
// y Mac App Store), con la etiqueta `conjunto` (`apps/fyne/conjunto`), además de Mail,
// que es la principal. Solo ahí: en Android, en el .dmg, en Linux y en Windows cada uno
// es su propia app, y este binario es el Mail de siempre (conjunto_no.go).
var secciones = []conjunto.Seccion{contacts.Seccion}
