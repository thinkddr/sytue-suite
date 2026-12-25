// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"
)

// TopeALaVista son las direcciones que se dejan en Para y CC sin preguntar.
const TopeALaVista = 10

// fichasDe son las direcciones de un campo, también la que quedó sin cerrar.
func fichasDe(campo string) []string {
	fichas, _ := PartirDirecciones(campo + ",")
	return fichas
}

func correoDe(ficha string) string {
	_, correo := leerFicha(ficha)
	return mismaDireccion(correo)
}

// ConCopiaParaMi pone la dirección propia en CC o CCO, según el modo, si no está ya en
// ninguno de los tres campos.
//
// Casos con la web en testdata/copia-para-mi.json.
func ConCopiaParaMi(para, cc, cco, propia, modo string) (nuevaCC, nuevaCCO string) {
	yo := mismaDireccion(propia)
	esYo := func(f string) bool { return correoDe(f) == yo }
	if yo == "" || normalizarCopiaParaMi(modo) == SinCopiaParaMi ||
		slices.ContainsFunc(slices.Concat(fichasDe(para), fichasDe(cc), fichasDe(cco)), esYo) {
		return cc, cco
	}
	con := func(campo string) string {
		return strings.Join(append(fichasDe(campo), strings.TrimSpace(propia)), ", ")
	}
	if modo == CopiaEnCC {
		return con(cc), cco
	}
	return cc, con(cco)
}

// PasarACco esconde a los destinatarios unos de otros: todos a CCO, detrás de los que ya
// estuvieran, sin repetir, y en Para solo la dirección propia.
//
// Casos con la web en testdata/pasar-a-cco.json.
func PasarACco(para, cc, cco, propia string) (nuevaPara, nuevaCC, nuevaCCO string) {
	vistas := map[string]bool{mismaDireccion(propia): true}
	var fuera []string
	for _, f := range slices.Concat(fichasDe(cco), fichasDe(para), fichasDe(cc)) {
		if c := correoDe(f); !vistas[c] {
			vistas[c] = true
			fuera = append(fuera, f)
		}
	}
	return strings.TrimSpace(propia), "", strings.Join(fuera, ", ")
}

// aLaVista son las direcciones distintas que verá quien reciba el mensaje.
func aLaVista(para, cc string) int {
	vistas := map[string]bool{}
	for _, f := range slices.Concat(fichasDe(para), fichasDe(cc)) {
		vistas[correoDe(f)] = true
	}
	return len(vistas)
}
