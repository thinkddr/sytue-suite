// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/x509"
	"os"
	"slices"
	"testing"
)

// Los PDF de testdata/revocado (generar.sh): OpenSSL lleva la autoridad y revoca al
// firmante por clave comprometida; pyHanko firma con sello de tiempo y deja en el
// /DSS la CRL que lo dice. En revocado-antes la baja es del 2026-01-01, antes de
// firmar; en revocado-despues, de dos segundos después del sello.
//
// Con un sello de confianza anterior a la baja la firma vale (ETSI EN 319 102-1,
// validación en el pasado; Acrobat igual): el sello prueba que ya existía cuando
// la clave aún era buena. La validación básica de pyHanko, que juzga a la hora de
// ahora, da las dos por revocadas; la de la primera coincide.
func TestFirmanteRevocadoEnElDSS(t *testing.T) {
	const dir = "testdata/revocado/"
	pool := func(nombre string) *x509.CertPool {
		p := x509.NewCertPool()
		b, err := os.ReadFile(dir + nombre)
		if err != nil {
			t.Fatal(err)
		}
		if !p.AppendCertsFromPEM(b) {
			t.Fatalf("%s no se lee", nombre)
		}
		return p
	}
	// La TSA es de otra autoridad, para poder verificar sin fiarse de ella.
	anclas, anclasSello := pool("autoridad.crt"), pool("autoridad-sellado.crt")
	verificar := func(t *testing.T, caso string, opts OpcionesVerificacion) FirmaVerificada {
		t.Helper()
		datos, err := os.ReadFile(dir + "revocado-" + caso + ".pdf")
		if err != nil {
			t.Fatal(err)
		}
		doc, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		fs := doc.VerificarFirmas(opts)
		if len(fs) != 1 {
			t.Fatalf("%d firmas", len(fs))
		}
		f := fs[0]
		if !f.Integra || f.Revocacion != RevocacionRevocado || f.RevocacionOrigen != origenIncrustada ||
			f.RevocacionFuente != fuenteCRL || f.RevocacionMotivo != "clave_comprometida" {
			t.Fatalf("íntegra %v, revocación %q, origen %q, fuente %q, motivo %q",
				f.Integra, f.Revocacion, f.RevocacionOrigen, f.RevocacionFuente, f.RevocacionMotivo)
		}
		return f
	}
	conSello := OpcionesVerificacion{Anclas: anclas, AnclasSello: anclasSello}

	f := verificar(t, "antes", conSello)
	if f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoRevocado) || f.RevocacionFecha != "2026-01-01T00:00:00Z" {
		t.Fatalf("antes: veredicto %q, motivos %v, fecha %q", f.Veredicto, f.Motivos, f.RevocacionFecha)
	}
	f = verificar(t, "despues", conSello)
	if f.Veredicto != VeredictoValida || f.Sello == nil || f.Sello.Confianza != ConfianzaConfiable {
		t.Fatalf("después, con el sello: veredicto %q, motivos %v, sello %+v", f.Veredicto, f.Motivos, f.Sello)
	}
	// Sin fiarse de la TSA no hay prueba de cuándo se firmó: se juzga a la hora de
	// ahora, y la clave ya estaba revocada.
	f = verificar(t, "despues", OpcionesVerificacion{Anclas: anclas})
	if f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoRevocado) ||
		!slices.Contains(f.Motivos, MotivoSelloNoConfiable) {
		t.Fatalf("después, sin fiarse del sello: veredicto %q, motivos %v", f.Veredicto, f.Motivos)
	}
}
