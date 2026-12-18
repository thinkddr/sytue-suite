// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"slices"
	"testing"
	"time"

	"golang.org/x/crypto/ocsp"
)

// firmadoEnLinea firma un PDF con un certificado de la CA de prueba cuyas
// direcciones de revocación son las dadas, con la CA dentro de la firma.
func (e *enLinea) firmadoEnLinea(t *testing.T, ocsps, crls []string) ([]byte, *x509.Certificate) {
	t.Helper()
	cert, clave := e.firmante(t, ocsps, crls)
	return e.firmarCon(t, cert, clave), cert
}

func (e *enLinea) firmarCon(t *testing.T, cert *x509.Certificate, clave *rsa.PrivateKey) []byte {
	t.Helper()
	return pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "", nil, func(contenido []byte) []byte {
		return cmsAMano(t, cert, e.ca.ca, clave, crypto.SHA256, contenido, nil)
	})
}

// «Añadir LTV»: lo preguntado en línea queda DENTRO, de modo que verificar sin red
// ya decide la revocación con lo incrustado.
func TestValidacionLargoPlazoPreguntaLoQueFalta(t *testing.T) {
	e := nuevoEnLinea(t)
	pdf, cert := e.firmadoEnLinea(t, []string{e.srv.URL + "/ocsp"}, nil)
	respuesta := respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
	e.contestarOCSP(func(*ocsp.Request) []byte { return respuesta })

	// Antes, sin red, la revocación no se sabe.
	antes := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{Anclas: e.ca.anclas(), Ahora: time.Now()}))
	if antes.Revocacion != "" {
		t.Fatalf("la firma de prueba ya traía revocación: %q", antes.Revocacion)
	}

	out, inf, err := ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{
		EnLinea: e.consultor(t).Consulta(context.Background()),
	})
	if err != nil {
		t.Fatal(err)
	}
	if inf.Firmas != 1 || inf.Preguntados != 1 || len(inf.SinRevocacion) != 0 || inf.Sellado {
		t.Errorf("informe %+v", inf)
	}
	d := reabrir(t, out)
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	dss, _ := d.resolver(raiz["DSS"]).(pdfDict)
	if ocsps := arrayDeFlujos(t, d, dss["OCSPs"]); !slices.ContainsFunc(ocsps, func(b []byte) bool { return bytes.Equal(b, respuesta) }) {
		t.Errorf("la respuesta preguntada no está en el /DSS: %d respuestas", len(ocsps))
	}
	despues := unaFirma(t, verificar(t, out, OpcionesVerificacion{Anclas: e.ca.anclas(), Ahora: time.Now()}))
	if despues.Revocacion != RevocacionVigente || despues.RevocacionOrigen != origenIncrustada {
		t.Errorf("tras LTV, sin red: revocación %q de %q", despues.Revocacion, despues.RevocacionOrigen)
	}
	if despues.Veredicto != VeredictoValida {
		t.Errorf("veredicto %q, motivos %v", despues.Veredicto, despues.Motivos)
	}
}

// Una CRL cubre a todos los certificados de su emisor: se pregunta una vez.
func TestValidacionLargoPlazoConCRL(t *testing.T) {
	e := nuevoEnLinea(t)
	pdf, _ := e.firmadoEnLinea(t, nil, []string{e.srv.URL + "/crl"})
	lista := crlDe(t, e.ca, time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour), nil)
	e.contestarCRL(lista)

	out, inf, err := ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{
		EnLinea: e.consultor(t).Consulta(context.Background()),
	})
	if err != nil {
		t.Fatal(err)
	}
	if inf.Preguntados != 1 || len(inf.SinRevocacion) != 0 {
		t.Errorf("informe %+v", inf)
	}
	d := reabrir(t, out)
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	dss, _ := d.resolver(raiz["DSS"]).(pdfDict)
	if crls := arrayDeFlujos(t, d, dss["CRLs"]); len(crls) != 1 || !bytes.Equal(crls[0], lista) {
		t.Errorf("la CRL preguntada no está en el /DSS: %d", len(crls))
	}
	if n := len(e.vistas()); n != 1 {
		t.Errorf("%d peticiones; con una CRL basta", n)
	}
}

// Sin consulta en línea (apagada) no se sale a la red: se anexa lo de dentro y el
// informe nombra el certificado que se queda sin revocación. Y lo que el
// documento ya trae no se vuelve a preguntar.
func TestValidacionLargoPlazoSinRed(t *testing.T) {
	e := nuevoEnLinea(t)
	pdf, _ := e.firmadoEnLinea(t, []string{e.srv.URL + "/ocsp"}, nil)
	_, inf, err := ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{})
	if err != nil {
		t.Fatal(err)
	}
	if inf.Preguntados != 0 || !slices.Equal(inf.SinRevocacion, []string{"Firmante en línea"}) {
		t.Errorf("informe %+v", inf)
	}
	if n := len(e.vistas()); n != 0 {
		t.Errorf("sin consulta se hicieron %d peticiones", n)
	}

	// Un respondedor que no contesta tampoco hace fallar nada: se dice.
	_, inf, err = ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{
		EnLinea: e.consultor(t).Consulta(context.Background()),
	})
	if err != nil || len(inf.SinRevocacion) != 1 {
		t.Errorf("sin respuesta: %+v, %v", inf, err)
	}

	// Con la respuesta ya dentro, una segunda pasada no pregunta.
	e.contestarOCSP(func(pet *ocsp.Request) []byte {
		return respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, pet.SerialNumber), false)
	})
	primera, _, err := ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{
		EnLinea: e.consultor(t).Consulta(context.Background()),
	})
	if err != nil {
		t.Fatal(err)
	}
	antes := len(e.vistas())
	_, inf, err = ValidacionLargoPlazoPDF(reabrir(t, primera), OpcionesLTV{
		EnLinea: e.consultor(t).Consulta(context.Background()),
	})
	if err != nil || inf.Preguntados != 0 || len(inf.SinRevocacion) != 0 {
		t.Errorf("segunda pasada: %+v, %v", inf, err)
	}
	if n := len(e.vistas()); n != antes {
		t.Errorf("la segunda pasada preguntó %d veces lo que ya estaba dentro", n-antes)
	}
}

// Con sello, el documento sube a B-LTA: el sello de documento va detrás del /DSS.
func TestValidacionLargoPlazoConSello(t *testing.T) {
	e := nuevoEnLinea(t)
	pdf, _ := e.firmadoEnLinea(t, nil, nil)
	sellos := nuevoEscenario(t)
	out, inf, err := ValidacionLargoPlazoPDF(reabrir(t, pdf), OpcionesLTV{Sello: sellos.sello(t, time.Now())})
	if err != nil {
		t.Fatal(err)
	}
	if !inf.Sellado {
		t.Error("el informe no dice que se selló")
	}
	d := reabrir(t, out)
	campos := d.camposDeFirma()
	if len(campos) != 2 || tipoDeFirma(campos[1].sig) != "sello_documento" {
		t.Fatalf("esperaba la firma y un sello de documento: %d campos", len(campos))
	}
	if bytes.Index(out, []byte("/DSS")) > bytes.LastIndex(out, []byte("/ETSI.RFC3161")) {
		t.Error("el sello de documento no cubre el /DSS")
	}
}

func TestCabecerasDeLTV(t *testing.T) {
	h := LTVOperationHeaders(InformeLTV{Firmas: 2, Preguntados: 3, SinRevocacion: []string{"a"}, Sellado: true, EnLinea: true})
	quiero := map[string]string{
		"X-Sytue-Ltv-Firmas": "2", "X-Sytue-Ltv-Preguntados": "3", "X-Sytue-Ltv-Sin-Revocacion": "1",
		"X-Sytue-Ltv-Sellado": "true", "X-Sytue-Ltv-En-Linea": "true",
	}
	for k, v := range quiero {
		if h[k] != v {
			t.Errorf("%s = %q, quería %q", k, h[k], v)
		}
	}
	if f := DescribeOperationError(ErrSinFirmas); f.Code != "pdf_no_signatures" || f.Status != 422 {
		t.Errorf("sin firmas: %+v", f)
	}
}
