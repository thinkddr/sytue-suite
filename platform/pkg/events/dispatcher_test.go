// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package events

import (
	"testing"
	"time"
)

// Un evento que falla siempre no puede volver a la cabeza de la cola en el
// ciclo siguiente. El reclamo va por created_at con LIMIT BatchSize, así que con
// BatchSize eventos así delante (en Sytue ID, activaciones de Matrix que Rooms
// rechaza siempre: una cuenta sin organizaciones, un Rooms sin Matrix) los
// nuevos no se entregaban nunca, y una cuenta reactivada se quedaba sin acceso a
// Rooms ni al correo que aún va por Matrix. Apartado un tiempo que crece con
// cada intento, el reclamo pasa a los siguientes. Con tope: con MaxAttempts
// negativo, tras una caída larga la entrega tiene que llegar poco después de
// que el destino vuelva, no días más tarde.
//
// VISTO EN ROJO (2026-12-06): «intento 1: apartado 0s; quiero al menos un
// segundo, o vuelve a la cabeza de la cola en el ciclo siguiente».
func TestUnEventoQueFallaQuedaApartadoUnTiempoAcotado(t *testing.T) {
	anterior := time.Duration(0)
	for intento := 1; intento <= 200; intento++ {
		espera := esperaTrasFallo(intento)
		if espera < time.Second {
			t.Fatalf("intento %d: apartado %v; quiero al menos un segundo, o vuelve a la cabeza de la cola en el ciclo siguiente", intento, espera)
		}
		if espera < anterior {
			t.Fatalf("intento %d: apartado %v, menos que el anterior (%v)", intento, espera, anterior)
		}
		if espera > esperaMaximaTrasFallo {
			t.Fatalf("intento %d: apartado %v, más que el tope (%v)", intento, espera, esperaMaximaTrasFallo)
		}
		anterior = espera
	}
	if anterior != esperaMaximaTrasFallo {
		t.Fatalf("tras 200 intentos el evento queda apartado %v; quiero el tope (%v)", anterior, esperaMaximaTrasFallo)
	}
}
