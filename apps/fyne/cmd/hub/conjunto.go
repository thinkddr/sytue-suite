// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build conjunto

package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/bases"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/calcus"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/certipdf"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/diapos"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/docus"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/drive"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/erp"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/notes"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/photos"
)

// secciones son los productos que Sytue One lleva DENTRO en las tiendas de Apple (iOS y
// Mac App Store), con la etiqueta `conjunto` (`apps/fyne/conjunto`). Solo ahí: en
// Android, en el .dmg, en Linux y en Windows cada uno es su propia app, y este binario
// es el Hub de siempre (conjunto_no.go).
//
// Con alguna, el `main` ejecuta `conjunto.Ejecutar` con el Hub (`secciones/hub`) como
// principal, y su Inicio solo tiene tesela para estas; vacía, sigue siendo el Hub suelto.
// Van en el orden del carril: primero la oficina (documentos, hojas, presentaciones y
// PDF), luego lo personal (notas, Drive y fotos) y al final lo de empresa.
var secciones = []conjunto.Seccion{
	docus.Seccion, calcus.Seccion, diapos.Seccion, certipdf.Seccion,
	notes.Seccion, drive.Seccion, photos.Seccion,
	bases.Seccion, erp.Seccion,
}
