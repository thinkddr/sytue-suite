// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
)

// Las pruebas no preguntan al equipo de quien las corre si está ahorrando energía.
func init() { ahorroDeEnergia = func() bool { return false } }

// Con el equipo en ahorro de energía la copia de seguridad espera y lo dice, y no se toma
// por un fallo; importar de una carpeta, que lo pide la persona, sigue.
//
// VISTO EN ROJO (24-12-2026) sin mirar el ahorro en `espera`: subía igual con la batería
// en las últimas.
func TestLaCopiaEsperaAlAhorroDeEnergia(t *testing.T) {
	g, d := nuevaGaleria(t), nuevoDestino()
	g.poner("1", "IMG_1.jpg", "uno", tomaCopia)
	c := NuevaCopia(g, "")
	ahorrando := true
	c.ahorro = func() bool { return ahorrando }
	p, err := c.Ronda(context.Background(), "ana", d, nil)
	if !errors.Is(err, ErrCopiaEsperaEnergia) || len(d.ficheros) != 0 {
		t.Fatalf("ahorrando energía: %v, y ha subido %v", err, d.ficheros)
	}
	if r := resultadoDeCopia(p, err); r != sesion.Aplazado {
		t.Errorf("en segundo plano cuenta como %v y es aplazarlo", r)
	}
	ahorrando = false
	if p, err := c.Ronda(context.Background(), "ana", d, nil); err != nil || p.Subidas != 1 {
		t.Errorf("acabado el ahorro: %+v %v", p, err)
	}
	if NuevaCopia(g, "").ahorro != nil {
		t.Error("importar de una carpeta también espera al ahorro de energía")
	}
}
