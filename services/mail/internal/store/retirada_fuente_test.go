// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// La decisión entera, sin base: cada condición por separado impide avanzar, y del
// contacto con la importación al borrado hay siempre dos rondas y dos esperas.
//
// VISTO EN ROJO (2026-12-22), quitando de siguiente() una condición cada vez: sin mirar la
// retención al marcar, «cumplido el margen, retenida: marcada»; sin comparar la bóveda,
// «marcada, con otra bóveda: empezada»; sin entreFases, «recién marcada: empezada»; sin
// mirar las condiciones con el borrado en marcha, «borrando, retenida: borrada».
func TestSiguientePasoDeLaRetirada(t *testing.T) {
	const gracia = 7 * 24 * time.Hour
	ahora := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	hace := func(d time.Duration) *time.Time { v := ahora.Add(-d); return &v }
	bien := condiciones{boveda: "v1", importada: true}
	otra := condiciones{boveda: "v2", importada: true}
	sinImportar := condiciones{boveda: "v1"}
	retenida := condiciones{boveda: "v1", importada: true, retenida: true}

	confirmada := filaDeRetirada{boveda: "v1", confirmada: hace(gracia)}
	marcada := filaDeRetirada{boveda: "v1", confirmada: hace(gracia + time.Hour), marcada: hace(entreFases)}
	empezada := filaDeRetirada{boveda: "v1", confirmada: marcada.confirmada, marcada: marcada.marcada, empezada: hace(0)}
	borrando := empezada
	borrando.borrandose = hace(0)
	terminada := borrando
	terminada.terminada = hace(0)
	con := func(f filaDeRetirada, cambia func(*filaDeRetirada)) filaDeRetirada { cambia(&f); return f }

	for _, tc := range []struct {
		nombre string
		fila   filaDeRetirada
		c      condiciones
		gracia time.Duration
		quiero PasoDeRetirada
	}{
		{"sin importar", filaDeRetirada{}, sinImportar, gracia, RetiradaEspera},
		{"importada por primera vez", filaDeRetirada{}, bien, gracia, RetiradaConfirmada},
		{"importada y retenida", filaDeRetirada{}, retenida, gracia, RetiradaConfirmada},
		{"dentro del margen", con(confirmada, func(f *filaDeRetirada) { f.confirmada = hace(gracia - time.Second) }), bien, gracia, RetiradaEspera},
		{"cumplido el margen", confirmada, bien, gracia, RetiradaMarcada},
		{"cumplido el margen, retenida", confirmada, retenida, gracia, RetiradaEspera},
		{"cumplido el margen, sin importar", confirmada, sinImportar, gracia, RetiradaOlvidada},
		{"cumplido el margen, con otra bóveda", confirmada, otra, gracia, RetiradaOlvidada},
		{"recién marcada", con(marcada, func(f *filaDeRetirada) { f.marcada = hace(entreFases - time.Second) }), bien, gracia, RetiradaEspera},
		{"marcada", marcada, bien, gracia, RetiradaEmpezada},
		{"marcada, retenida", marcada, retenida, gracia, RetiradaOlvidada},
		{"marcada, sin importar", marcada, sinImportar, gracia, RetiradaOlvidada},
		{"marcada, con otra bóveda", marcada, otra, gracia, RetiradaOlvidada},
		{"empezada", empezada, bien, gracia, RetiradaBorrada},
		{"empezada, vaciada justo antes", empezada, otra, gracia, RetiradaOlvidada},
		{"empezada, retenida", empezada, retenida, gracia, RetiradaOlvidada},
		{"borrando", borrando, bien, gracia, RetiradaBorrada},
		{"borrando, retenida", borrando, retenida, gracia, RetiradaEspera},
		{"borrando, vaciada y sin importar", borrando, condiciones{boveda: "v2"}, gracia, RetiradaEspera},
		{"borrando, vaciada y vuelta a importar", borrando, otra, gracia, RetiradaBorrada},
		{"terminada", terminada, bien, gracia, RetiradaTerminada},
		{"apagada", marcada, bien, 0, RetiradaEspera},
		{"apagada a mitad", borrando, bien, 0, RetiradaEspera},
	} {
		if paso := tc.fila.siguiente(tc.c, ahora, tc.gracia); paso != tc.quiero {
			t.Errorf("%s: %s; quiero %s", tc.nombre, paso, tc.quiero)
		}
	}
}

// Los envíos que se borran son los que el núcleo da por terminados, y ninguno más: uno que
// «Del servidor, sin enviar» enseña no puede desaparecer.
func TestLosEnviosQueSeRetiranSonLosTerminados(t *testing.T) {
	for _, estado := range []string{"queued", "sending", "deferred", "held", "scheduled", "failed", "sent", "bounced", "cancelled", "uno nuevo", ""} {
		if slices.Contains(enviosTerminados, estado) != model.EnvioTerminado(estado) {
			t.Errorf("%q: el servidor y el núcleo no están de acuerdo en si está terminado", estado)
		}
	}
	for _, estado := range enviosTerminados {
		if !model.EnvioTerminado(estado) {
			t.Errorf("%q se borraría sin estar terminado", estado)
		}
	}
}
