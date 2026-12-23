// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// maxTituloNota es lo que se lleva al título de una nota nueva desde un texto (MAX_TITULO_NOTA).
const maxTituloNota = 80

// repartirEnNota reparte un texto en una nota nueva: su primera línea es el título —su
// principio, si no cabe, y entonces el texto se queda entero— y el resto, el cuerpo con su
// formato. Espejo de client/diario.ts.
func repartirEnNota(html string) (titulo, contenido string) {
	linea, resto := primeraLinea(html)
	if r := []rune(linea); len(r) > maxTituloNota {
		return string(r[:maxTituloNota-1]) + "…", html
	}
	return linea, resto
}

// llevarANotaNueva crea al lado de la nota `de` una con ese texto y da su enlace, sin salir de
// la que se está escribiendo. Los adjuntos que el texto nombra se van con él: su `src` solo dice
// cuál es, y en la nota nueva no habría de dónde pintarlo.
func (p *Pantalla) llevarANotaNueva(de, html string, listo func(url, rotulo string)) {
	n, ok := p.nota(de)
	if !ok {
		return
	}
	titulo, contenido := repartirEnNota(html)
	in := api.NoteInput{Kind: "text", Title: titulo, Content: contenido, GroupID: n.Crudo.GroupID}
	if suyos := slices.DeleteFunc(slices.Clone(n.Adjuntos), func(a Adjunto) bool {
		return !strings.Contains(contenido, EsquemaAdjunto+a.ID)
	}); len(suyos) > 0 {
		datos, err := conAdjuntos(nil, suyos)
		if err != nil {
			p.fallo("note.saveFailed", err)
			return
		}
		in.Data = datos
	}
	cuaderno := p.activo.ID
	p.lanzar(func() error {
		return p.crearNota(in, cuaderno, "", nil, func(nueva Nota) {
			listo(p.urlDeNota(cuaderno, nueva.ID, ""), cmp.Or(titulo, p.tr.T("note.untitled", nil)))
		})
	})
}
