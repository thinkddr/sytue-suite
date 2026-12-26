// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"os"
	"slices"
	"testing"
)

// ../cms/testdata/exponente-pss.pdf lo firmó pyHanko (PAdES, RSASSA-PSS con SHA-256)
// con una clave de exponente 0x875D8FA3, el de un certificado cualificado alemán de
// las pruebas de DSS. crypto/rsa no admite un exponente mayor de 2³¹ − 1 y el
// documento salía inválido por «integridad»; es válido y no es débil.
func TestFirmaConExponenteGrande(t *testing.T) {
	anclas := x509.NewCertPool()
	b, err := os.ReadFile("../cms/testdata/exponente-autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	if !anclas.AppendCertsFromPEM(b) {
		t.Fatal("la autoridad no se lee")
	}
	datos, err := os.ReadFile("../cms/testdata/exponente-pss.pdf")
	if err != nil {
		t.Fatal(err)
	}
	f := unaFirma(t, verificar(t, datos, OpcionesVerificacion{Anclas: anclas}))
	if f.Tipo != "pades" || !f.Integra || f.Veredicto != VeredictoValida || len(f.Motivos) != 0 ||
		f.Firmante == nil || f.Firmante.Sujeto != "Firmante exponente grande" {
		t.Fatalf("tipo %q, íntegra %v, veredicto %q, motivos %v, firmante %+v", f.Tipo, f.Integra, f.Veredicto, f.Motivos, f.Firmante)
	}
	alterado := bytes.Replace(datos, []byte("/MediaBox[0 0 200 200]"), []byte("/MediaBox[0 0 200 201]"), 1)
	if bytes.Equal(alterado, datos) {
		t.Fatal("la página no está donde se esperaba")
	}
	if f := unaFirma(t, verificar(t, alterado, OpcionesVerificacion{Anclas: anclas})); f.Integra ||
		f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoIntegridad) {
		t.Fatalf("alterado: íntegra %v, veredicto %q, motivos %v", f.Integra, f.Veredicto, f.Motivos)
	}
}
