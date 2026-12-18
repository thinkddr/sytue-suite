// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"encoding/base64"
	"encoding/pem"
	"os"
	"testing"
)

// TestCertificadosEnCurvaBrainpool: la lista alemana trae autoridades cualificadas
// con la clave en una curva Brainpool, y x509 las saltaba: lo firmado bajo ellas no
// encontraba respaldo en la lista.
func TestCertificadosEnCurvaBrainpool(t *testing.T) {
	enPEM, err := os.ReadFile("../brainpool/testdata/autoridad-p384.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(enPEM)
	cs := certificados([]string{base64.StdEncoding.EncodeToString(bloque.Bytes)})
	if len(cs) != 1 || cs[0].Subject.CommonName != "Autoridad brainpool de prueba" {
		t.Fatalf("de la lista: %d certificados", len(cs))
	}
	anclas, err := AnclasPEM(enPEM)
	if err != nil || len(anclas) != 1 {
		t.Fatalf("como ancla: %v", err)
	}
}
