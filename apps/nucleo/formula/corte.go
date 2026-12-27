// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Corte es cortar y pegar: qué rango de qué hoja va a cuál, y cuánto se corre
// (`mover-rango.ts`). Cortar es MOVER, como en Excel: lo cortado se lleva sus fórmulas tal
// cual y todo lo que lo citaba lo sigue. Copiar es lo otro (ShiftRefs).
type Corte struct {
	Hoja   string
	Rect   Rect
	AHoja  string
	DC, DF int
}

// Dentro dice si q cabe entero en r.
func (r Rect) Dentro(q Rect) bool {
	return q.C1 >= r.C1 && q.C2 <= r.C2 && q.R1 >= r.R1 && q.R2 <= r.R2
}

var reExtremos = expresion.Perezosa(`(\$?)([A-Za-z]*)(\$?)(\d*)`)

// Correr es «$A$1:B2» corrida, con sus «$»: el dato se ha movido, no la fórmula.
func (k Corte) Correr(a1 string) string {
	partes := strings.Split(a1, ":")
	for i, p := range partes {
		m := reExtremos.FindStringSubmatch(p)
		if m[2] != "" {
			m[2] = NumToCol(ColToNum(m[2]) + k.DC)
		}
		if m[4] != "" {
			m[4] = strconv.Itoa(filaDe(m[4]) + k.DF + 1)
		}
		partes[i] = m[1] + m[2] + m[3] + m[4]
	}
	return strings.Join(partes, ":")
}

// Lleva dice si un rango va entero en lo cortado.
func (k Corte) Lleva(ref string) bool {
	q, ok := ParseRangeRef(ref)
	return ok && k.Rect.Dentro(q)
}

// Corrido es Correr si Lleva; si no, el mismo.
func (k Corte) Corrido(ref string) string {
	if k.Lleva(ref) {
		return k.Correr(ref)
	}
	return ref
}

// Seguir es la fórmula de una celda de la hoja `base` tras el corte; `viva` es la hoja en la
// que queda (otra, si la celda es de las cortadas). Lo que cita lo cortado lo sigue; lo demás
// sigue citando lo mismo, con el nombre de su hoja delante si la fórmula ha cambiado de hoja.
func (k Corte) Seguir(texto, base, viva string) string {
	out := texto
	for _, r := range slices.Backward(ExtractRefs(texto)) {
		de := r.Hoja
		if de == "" {
			de = base
		}
		va := strings.EqualFold(de, k.Hoja) && k.Rect.Dentro(r.Rect)
		if !va && (r.Hoja != "" || strings.EqualFold(base, viva)) {
			continue
		}
		corte := strings.LastIndexByte(r.Texto, '!') + 1
		a1, hoja := r.Texto[corte:], de
		if va {
			a1, hoja = k.Correr(a1), k.AHoja
		}
		var prefijo string
		switch {
		case va && r.Hoja != "" && strings.EqualFold(de, hoja):
			prefijo = r.Texto[:corte]
		case r.Hoja != "" || !strings.EqualFold(hoja, viva):
			prefijo = PrefijoHoja(hoja)
		}
		out = out[:r.Inicio] + prefijo + a1 + out[r.Fin:]
	}
	return out
}

// SeguirEnCelda es Seguir en el HTML de una celda.
func (k Corte) SeguirEnCelda(html, base, viva string) string {
	return ReescribirCelda(html, func(f string) string { return k.Seguir(f, base, viva) })
}
