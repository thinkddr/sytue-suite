// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strings"
	"testing"
)

func deCurvas(curvas ...Curva) Receta {
	p := Paso{Tipo: PasoTrazado, Params: map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.4}, Curvas: curvas}
	return Receta{Version: 1, Pasos: []Paso{{Tipo: PasoGrupo, Pasos: []Paso{p}}}}
}

func deNudos(n int) Curva { return Curva{Nudos: make([]float64, n*NumerosPorNudoDeCurva)} }

// Los nudos se cuentan en toda la receta, también los de dentro de un grupo.
func TestTopeDeNudos(t *testing.T) {
	justa := deCurvas(deNudos(MaxNudosDeCurva-2), deNudos(2))
	if err := justa.Valida(); err != nil || justa.NudosDeCurva() != MaxNudosDeCurva {
		t.Errorf("justo el máximo: %v, con %d nudos", err, justa.NudosDeCurva())
	}
	justa.Pasos = append(justa.Pasos, deCurvas(deNudos(2)).Pasos...)
	if justa.Valida() == nil {
		t.Error("el tope es de la receta entera, y se ha pasado")
	}
	if deCurvas(slices.Repeat([]Curva{deNudos(2)}, MaxCurvas)...).Valida() != nil {
		t.Error("no caben tantas curvas como dice")
	}
	if deCurvas(slices.Repeat([]Curva{deNudos(2)}, MaxCurvas+1)...).Valida() == nil {
		t.Error("caben más curvas de las que dice")
	}
}

func TestTextoDeUnQR(t *testing.T) {
	con := func(n int) error {
		return Paso{Tipo: PasoTrazado, Figura: FiguraQR, Params: map[string]float64{"x": 0, "y": 0, "ancho": 1}, Texto: strings.Repeat("a", n)}.Valida()
	}
	if err := con(MaxTextoQR); err != nil {
		t.Error("justo el máximo:", err)
	}
	if con(MaxTextoQR+1) == nil {
		t.Error("cabe más de lo que dice")
	}
}

// Una copia no comparte nada con la primera: cambiarla no cambia lo que se guarda para deshacer.
func TestClonarUnTrazado(t *testing.T) {
	p := deCurvas(deNudos(2)).Pasos[0].Pasos[0]
	p.ParadasLinea = []float64{0, 1, 1, 1, 1, 1, 0, 0, 0, 1}
	antes := p.Canonica()
	c := p.Clonar()
	c.Curvas[0].Nudos[1], c.Curvas[0].Cerrada, c.ParadasLinea[1] = 0.5, true, 0
	if p.Canonica() != antes {
		t.Error("al cambiar la copia ha cambiado la primera")
	}
}

func TestLasFigurasTienenSusLimites(t *testing.T) {
	if n := len(Figuras()); n != 23 || slices.Contains(Figuras(), "") {
		t.Errorf("son %d figuras: %v", n, Figuras())
	}
	if l := LimiteDeTrazado(FiguraEstrella, "lados"); l != [2]float64{3, MaxLados} {
		t.Error("los lados de una estrella van en", l)
	}
	if LimiteDeTrazado(FiguraElipse, "lados") != [2]float64{} || LimiteDeTrazado("", "grosor") != [2]float64{0, 4} || LimiteDeTrazado("", "ancho")[1] != 100 {
		t.Error("un límite no es el de su parámetro")
	}
}
