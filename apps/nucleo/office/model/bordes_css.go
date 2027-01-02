// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
)

// Un navegador junta los bordes de una caja en cuanto se le toca el `style`: `border-top: 1px solid red`
// y sus tres hermanas vuelven como `border-width: 1px medium; border-style: solid none; border-color:
// rgb(220, 38, 38) currentcolor`. Aquí se deshace: el resto del paquete solo conoce un borde por lado,
// con su color en #RRGGBB.

var ladosCSS = [4]string{"top", "right", "bottom", "left"}

// bordeSuelto es el de un lado; vacío, lo que no se ha dicho.
type bordeSuelto struct {
	grosor, trazo, color string
	dicho                bool
}

func (b bordeSuelto) css() string {
	switch b.trazo {
	case "", "none", "hidden", "initial":
		return "none"
	}
	switch b.grosor {
	case "", "medium", "initial":
		b.grosor = "3px"
	case "thin":
		b.grosor = "1px"
	case "thick":
		b.grosor = "5px"
	}
	if b.color != "" {
		b.color = " #" + b.color
	}
	return b.grosor + " " + b.trazo + b.color
}

// partirBorde lee un `border` o un `border-<lado>`, con sus partes en cualquier orden.
func partirBorde(v string) bordeSuelto {
	b := bordeSuelto{dicho: true}
	for _, p := range camposCSS(v) {
		switch p := strings.ToLower(p); p {
		case "none", "hidden", "solid", "dashed", "dotted", "double":
			b.trazo = p
		case "transparent":
			b.trazo = "none"
		case "currentcolor":
		default:
			if hex := normalizeColor(p); hex != "" {
				b.color = hex
			} else {
				b.grosor = p
			}
		}
	}
	return b
}

// propDeBorde parte `border-top-style` en su lado y su parte. Sin lado son los cuatro (-1), y sin parte, el
// borde entero. False, no es de un borde (`border-collapse`).
func propDeBorde(k string) (lado int, parte string, ok bool) {
	que, ok := strings.CutPrefix(k, "border")
	if !ok {
		return 0, "", false
	}
	lado = -1
	for i, l := range ladosCSS {
		if resto, suyo := strings.CutPrefix(que, "-"+l); suyo {
			lado, que = i, resto
		}
	}
	switch que {
	case "", "-width", "-style", "-color":
		return lado, strings.TrimPrefix(que, "-"), true
	}
	return 0, "", false
}

// bordesPorLado deja las declaraciones de borde de un `style` como `border` o `border-<lado>`. Las que
// ya vienen así no se tocan, salvo su color.
func bordesPorLado(ds [][2]string) [][2]string {
	juntas := false
	for k, d := range ds {
		if _, parte, ok := propDeBorde(d[0]); ok && parte != "" {
			juntas = true
		} else if ok && strings.Contains(d[1], "rgb") {
			ds[k][1] = conColorHex(d[1])
		}
	}
	if !juntas {
		return ds
	}
	var lados [4]bordeSuelto
	resto := make([][2]string, 0, len(ds)+4)
	for _, d := range ds {
		lado, parte, ok := propDeBorde(d[0])
		if !ok {
			resto = append(resto, d)
			continue
		}
		suyos := lados[:]
		if lado >= 0 {
			suyos = lados[lado : lado+1]
		}
		ponerBordes(suyos, parte, d[1])
	}
	if lados[0].dicho && lados[0] == lados[1] && lados[0] == lados[2] && lados[0] == lados[3] {
		return append(resto, [2]string{"border", lados[0].css()})
	}
	for k, b := range lados {
		if b.dicho {
			resto = append(resto, [2]string{"border-" + ladosCSS[k], b.css()})
		}
	}
	return resto
}

// ponerBordes da a esos lados una declaración: el borde entero o una de sus partes, con uno, dos, tres o
// cuatro valores repartidos como en CSS.
func ponerBordes(lados []bordeSuelto, parte, v string) {
	if parte == "" {
		for k := range lados {
			lados[k] = partirBorde(v)
		}
		return
	}
	vs := camposCSS(strings.ToLower(v))
	if len(vs) == 0 || len(vs) > len(lados) {
		return
	}
	for k := range lados {
		uno := vs[[4][4]int{{}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(vs)-1][k]]
		b := &lados[k]
		b.dicho = true
		switch parte {
		case "width":
			b.grosor = uno
		case "style":
			b.trazo = uno
		case "color":
			b.color = normalizeColor(uno)
		}
	}
}

// conColorHex cambia el `rgb(…)` de un borde por su #RRGGBB.
func conColorHex(v string) string {
	partes := camposCSS(v)
	for k, p := range partes {
		if hex := normalizeColor(p); hex != "" {
			partes[k] = "#" + hex
		}
	}
	return strings.Join(partes, " ")
}
