// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import "git.sytue.eu/sytue/one/apps/fyne/portapapeles"

// copiar deja lo seleccionado en el portapapeles con su formato y, al lado, como texto: un
// párrafo con negritas o una tabla se pegan iguales en Word, en Gmail o en otro documento de
// Docus, y un campo de texto coge el texto.
func (f *Folio) copiar() {
	poner := f.PonerHTML
	if poner == nil {
		poner = portapapeles.CopiarConFormato
	}
	a, b := f.orden()
	texto := f.textoSeleccionado()
	aMedias = ""
	if a.b != b.b && (a.p > 0 || b.p < f.largo(b.b)) {
		aMedias = texto
	}
	_ = poner(f.doc.Fragmento(f.bloques, a.b, a.p, b.b, b.p), texto)
}

// aMedias es el texto de lo último copiado aquí si eran varios párrafos y alguno no entero.
// En Docus eso se pega como texto, que continúa la frase donde cae: con formato, los bloques
// entran enteros, y cortar y volver a pegar en el sitio dejaría cuatro párrafos de dos. Solo
// en el hilo de la interfaz.
var aMedias string
