// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Pegar un bloque en la rejilla: lo que se copia de una hoja de cálculo (columnas
// separadas por tabuladores, filas por saltos de línea) entra a partir de la celda con
// el foco, cada valor en su campo. Las filas que no caben en los registros que hay se
// AÑADEN como registros nuevos: así se llena una tabla de golpe desde otra hoja. Lo
// mismo pasa al soltar ese texto sobre la rejilla.
//
// Cada valor se lee como en la celda (valorEscrito); uno que no encaja en su campo, o
// que va a un campo que no se escribe así (enlace, fórmula, adjuntos), se deja sin
// tocar y se avisa.

// bloque parte un texto copiado de una hoja de cálculo en filas y columnas.
func bloque(texto string) [][]string {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	texto = strings.ReplaceAll(strings.TrimPrefix(texto, "\uFEFF"), "\r", "\n")
	texto = strings.TrimSuffix(texto, "\n")
	if texto == "" {
		return nil
	}
	if filas := leerFilasDelimitadas(texto, '\t'); filas != nil {
		return filas
	}
	lineas := strings.Split(texto, "\n")
	out := make([][]string, len(lineas))
	for i, l := range lineas {
		out[i] = strings.Split(l, "\t")
	}
	return out
}

// valorPegado es un texto pegado → el valor de ese campo. `ok` falso: no encaja o el
// campo no se escribe pegando.
func valorPegado(campo api.BasesField, texto string) (any, bool) {
	t := strings.TrimSpace(texto)
	switch campo.Kind {
	case api.BasesKindLink, api.BasesKindFormula, api.BasesKindAttachment:
		return nil, false
	case api.BasesKindCheckbox:
		switch strings.ToLower(t) {
		case "", "0", "no", "false", "falso", "✗", "off", "☐", "faux", "nein", "não", "falsch", "non", "nee":
			return nil, true
		}
		return true, true
	case api.BasesKindMultiselect:
		var elegidos []any
		for parte := range strings.SplitSeq(t, ",") {
			parte = strings.TrimSpace(parte)
			if parte == "" {
				continue
			}
			if !slices.Contains(campo.Choices, parte) {
				return nil, false
			}
			if !slices.Contains(elegidos, any(parte)) {
				elegidos = append(elegidos, parte)
			}
		}
		if len(elegidos) == 0 {
			return nil, true
		}
		return elegidos, true
	case api.BasesKindDate:
		// De una hoja llega tanto 05/10/2026 como 2026-10-05.
		if v, ok := valorDeTexto(campo, t); ok {
			return v, true
		}
	}
	return valorEscrito(campo, t)
}

// valoresPegados son los de una fila del bloque, por id de campo, y cuántos no encajan en
// el suyo. Lo que se sale por la derecha de la rejilla no tiene dónde ir.
func valoresPegados(campos []api.BasesField, linea []string) (datos map[string]any, saltados int) {
	datos = map[string]any{}
	for j, t := range linea[:min(len(linea), len(campos))] {
		if v, ok := valorPegado(campos[j], t); ok {
			datos[campos[j].ID] = v
		} else if strings.TrimSpace(t) != "" {
			saltados++
		}
	}
	return datos, saltados
}

// pegar escribe un bloque a partir de la celda `desde` de la rejilla.
func (p *Pantalla) pegar(desde celda, texto string) {
	b := p.abierta
	if b == nil || b.rejilla == nil || !puedeEscribir(b.rol()) {
		return
	}
	g := b.rejilla
	filas := bloque(texto)
	if len(filas) == 0 || desde.col < 0 || desde.col >= len(g.Campos) {
		return
	}
	saltados := 0
	var nuevos []map[string]any
	var cambios []cambioDeFila
	for i, linea := range filas {
		datos, mal := valoresPegados(g.Campos[desde.col:], linea)
		saltados += mal
		fila := desde.fila + i
		if fila >= len(g.Registros) {
			for _, v := range datos {
				if v != nil {
					nuevos = append(nuevos, datos)
					break
				}
			}
			continue
		}
		r := g.Registros[fila]
		for id, v := range datos {
			if textoDeValor(r.Data[id]) == textoDeValor(v) {
				delete(datos, id)
			}
		}
		if len(datos) > 0 {
			cambios = append(cambios, cambioDeFila{r, datos})
		}
	}
	// Lo que no encaja se cuenta al final, con lo que no haya salido: son dos trabajos
	// seguidos (escribir en lo que hay y añadir lo que sobra) y cada uno empieza de cero.
	fuera := ""
	if saltados > 0 {
		fuera = p.t("grid.pasteSkipped", i18n.Vars{"n": saltados})
	}
	anadir := func() {
		antes := b.Aviso
		p.crearVarios(nuevos, func(r resultadoLote) { b.Aviso = juntar(antes, p.balance(r), fuera) })
	}
	switch {
	case len(cambios) > 0:
		p.cambiarVariosY(cambios, func() {
			if len(nuevos) > 0 {
				anadir()
			} else {
				b.Aviso = juntar(b.Aviso, fuera)
			}
		})
	case len(nuevos) > 0:
		anadir()
	default:
		b.Aviso = fuera
		p.Repintar()
	}
}

// SoltarTexto recibe el texto soltado sobre la ventana (el `soltar` de la suite): si cae
// sobre una celda de la rejilla, se pega desde ella.
func (p *Pantalla) SoltarTexto(texto string, pos fyne.Position) {
	b := p.abierta
	if b == nil || b.rejilla == nil || p.ficha != nil || !puedeEscribir(b.rol()) {
		return
	}
	g := b.rejilla
	if g.r == nil || !g.Visible() {
		return
	}
	local := pos.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(g))
	c, ok := g.r.celdaEn(local)
	if !ok {
		return
	}
	g.enfocar(c)
	p.pegar(c, texto)
}
