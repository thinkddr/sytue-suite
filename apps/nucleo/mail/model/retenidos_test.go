// SPDX-License-Identifier: Apache-2.0
package model

import (
	"errors"
	"testing"
)

// Lo terminado son los tres estados finales de la cola de salida; lo demás, también un
// estado que esta versión no conozca, no lo está: el servidor lo lista y el núcleo lo
// enseña.
//
// VISTO EN ROJO (2026-12-13), con 'deferred' como terminado: «"deferred" terminado =
// true».
func TestEnvioTerminadoSoloConLosEstadosFinales(t *testing.T) {
	for state, terminado := range map[string]bool{
		"sent": true, "bounced": true, "cancelled": true,
		"queued": false, "deferred": false, "sending": false, "": false, "canceled": false, "Sent": false,
	} {
		if EnvioTerminado(state) != terminado {
			t.Errorf("%q terminado = %v", state, !terminado)
		}
	}
}

// La respuesta de services/mail solo se usa si es de la época que se pidió y se sostiene
// sola. Una que lista dos veces la misma fila, fuera de orden o más filas de las que
// dice tener no es de una captura.
//
// VISTO EN ROJO (2026-12-13), sin comprobar el orden: «desordenada: se aceptó»; y sin
// comparar con el total: «más que el total: se aceptó».
func TestEnviosSinTerminarSoloSiCuadran(t *testing.T) {
	const epoch = "12345678-1234-1234-1234-123456789abc"
	buena := EnviosSinTerminar{Epoch: epoch, Total: 5, IDs: []string{"a", "b", "c"}}
	if err := buena.Validate(epoch); err != nil {
		t.Fatal(err)
	}
	if err := (EnviosSinTerminar{Epoch: epoch, IDs: []string{}}).Validate(epoch); err != nil {
		t.Fatal("una captura sin envíos:", err)
	}
	for nombre, mala := range map[string]EnviosSinTerminar{
		"otra época":       {Epoch: "87654321-1234-1234-1234-123456789abc", Total: 5, IDs: buena.IDs},
		"sin época":        {Total: 5, IDs: buena.IDs},
		"desordenada":      {Epoch: epoch, Total: 5, IDs: []string{"b", "a"}},
		"repetida":         {Epoch: epoch, Total: 5, IDs: []string{"a", "a"}},
		"más que el total": {Epoch: epoch, Total: 1, IDs: []string{"a", "b"}},
		"total negativo":   {Epoch: epoch, Total: -1},
		"id vacío":         {Epoch: epoch, Total: 5, IDs: []string{""}},
		"id con salto":     {Epoch: epoch, Total: 5, IDs: []string{"a\nb"}},
	} {
		if err := mala.Validate(epoch); !errors.Is(err, ErrEnviosSinTerminar) {
			t.Errorf("%s: se aceptó (%v)", nombre, err)
		}
	}
	if err := buena.Validate("no-es-una-época"); err == nil {
		t.Error("se aceptó con una época que no vale")
	}
}
