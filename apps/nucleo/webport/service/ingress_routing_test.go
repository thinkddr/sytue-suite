// SPDX-License-Identifier: Apache-2.0
package service

import (
	"errors"
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webport"
)

// La lista de operaciones de entrada del correo en la web es exactamente la que el
// receptor compartido (ingress.Worker) necesita para recibir: inscribirse, firmar,
// listar, INSPECCIONAR, revalidar y leer el cuerpo. «inspect» faltó aquí, en el
// puerto de servicio del navegador y en el BFF a la vez, y el receptor la pide
// antes de reclamar cada entrega: la web la rechazaba y no entraba ningún correo,
// sin un solo error a la vista. El traspaso entre dispositivos sigue fuera.
func TestElCorreoPuedeInspeccionarUnaEntregaYNadaMasAllaDeLaLista(t *testing.T) {
	clasificar := func(metodo, subruta string) (serviceRequest, error) {
		req, err := http.NewRequest(metodo, "https://mail.invalid/api/v1/private-storage/"+subruta, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		return classifyMailIngressOrSubmission(req, subruta, "application/json", serviceRequest{})
	}
	for _, nombre := range []string{"challenge", "apply", "pending", "revalidate", "body", "enrollment", "inspect"} {
		out, err := clasificar(http.MethodPost, "ingress/"+nombre)
		if err != nil || out.Operation != "mail.ingress."+nombre || len(out.Arguments) != 0 {
			t.Fatalf("ingress/%s: operación %q, error %v", nombre, out.Operation, err)
		}
	}
	for _, caso := range []struct{ metodo, subruta string }{
		{http.MethodGet, "ingress/inspect"},
		{http.MethodPost, "ingress/inspect/otra"},
		{http.MethodPost, "ingress/handoff/body"},
		{http.MethodPost, "ingress/handoff"},
		{http.MethodPost, "ingress/claim"},
		{http.MethodPost, "ingress/"},
	} {
		if out, err := clasificar(caso.metodo, caso.subruta); !errors.Is(err, webport.ErrRejected) {
			t.Fatalf("%s %s: debía rechazarse; operación %q, error %v", caso.metodo, caso.subruta, out.Operation, err)
		}
	}
}
