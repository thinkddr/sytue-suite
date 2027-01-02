// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Lo que un libro no guarda
//
// Tres avisos de la web: lo que traía el fichero importado y aquí no se conserva, las macros de un
// .xlsm —que se conservan en él, pero no se ejecutan—, y el cambio
// que haría el libro tan grande que no se podría guardar, que no se hace.

// sanearPerdidas es `perdidasDe` de SheetCanvas.tsx: solo las que se saben decir, en su orden.
func sanearPerdidas(v any) (out []string) {
	xs, _ := v.([]any)
	for _, x := range []string{"macros", "images", "print"} {
		if slices.Contains(xs, any(x)) {
			out = append(out, x)
		}
	}
	return out
}

// decirPerdidas avisa una vez al abrir, no cada vez que el libro se vuelve a cargar.
func (c *Lienzo) decirPerdidas() {
	if len(c.Libro.perdidas) == 0 && !c.Libro.macros || c.perdidasDichas || c.AlAviso == nil {
		return
	}
	c.perdidasDichas = true
	if len(c.Libro.perdidas) == 0 {
		c.AlAviso(ui.AvisoInfo, c.t("sheet.macros.title", nil), c.t("sheet.macros.detail", nil))
		return
	}
	var que []string
	for _, x := range c.Libro.perdidas {
		que = append(que, c.t("sheet.lost."+x, nil))
	}
	c.AlAviso(ui.AvisoAdvertencia, c.t("sheet.lost.title", nil),
		c.t("sheet.lost.detail", i18n.Vars{"what": i18n.FormatList(i18n.Locale(region.Idioma), que)}))
}

// Los topes de `cabeAlCrecer` (state/coedicion.ts).
const (
	maxRegistroBytes = 1_000_000
	creceComoParche  = 15_000
)

// siNoCabe deshace el cambio que haría el libro más grande de lo que el servicio acepta de una
// vez —pegar una tabla enorme—: se quedaría para siempre sin guardar.
func (c *Lienzo) siNoCabe() {
	antes, ahora := c.tam, c.Libro.tamaño()
	c.tam = ahora
	if ahora-antes < creceComoParche || ahora*3 < maxRegistroBytes || !c.Libro.PuedeDeshacer() {
		return
	}
	if b, err := json.Marshal(c.Serializar()); err != nil || len(b) <= maxRegistroBytes {
		return
	}
	c.Libro.Deshacer()
	c.Libro.futuro = nil
	c.tam = c.Libro.tamaño()
	c.Rejilla.Refresh()
	c.Barra.Sincronizar()
	c.advertir("sheet.msg.noRoom", "sheet.msg.bookTooBig")
}

// tamaño es lo que ocupa el libro escrito, a ojo y sin escribirlo: se mira en cada cambio.
func (l *Libro) tamaño() (n int) {
	for i := range l.f.hojas {
		h := &l.f.hojas[i]
		for _, html := range h.celdas {
			n += len(html) + 12 // «"AB1234":"…",»
		}
		n += 40 * (len(h.formatos) + len(h.estilos))
		for _, f := range h.figuras {
			n += len(f.Src) + len(f.Text) + 200
		}
	}
	return n
}
