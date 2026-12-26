// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// «Añadir validación a largo plazo», como el botón de Acrobat y de Foxit: reunir lo
// que hace falta para comprobar cada firma sin red dentro de unos años y anexarlo
// (pdfltv.go). Lo que las firmas traen dentro va siempre; la revocación que falta
// se pregunta EN LÍNEA solo si quien monta el motor lo ha encendido (ADR 0093), con
// la misma consulta, barrera y presupuesto que al verificar.
//
// No se pregunta por las raíces (nadie revoca su propio certificado) ni por los que
// llevan id-pkix-ocsp-nocheck (los respondedores OCSP, RFC 6960 §4.2.2.2.1). Un
// certificado cuya revocación no se consigue no hace fallar nada: el informe lo
// nombra, y el /DSS lleva lo demás.
package pdf

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"strconv"
)

// oidOCSPNoCheck es id-pkix-ocsp-nocheck (RFC 6960 §4.2.2.2.1).
var oidOCSPNoCheck = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 48, 1, 5}

// maxSinRevocacionLTV acota cuántos certificados nombra el informe.
const maxSinRevocacionLTV = 32

// InformeLTV dice lo que se ha podido reunir para la validación a largo plazo.
type InformeLTV struct {
	// Firmas es cuántas firmas del documento quedan con su /VRI.
	Firmas int `json:"firmas"`
	// Preguntados es cuántas respuestas OCSP o CRL se han preguntado en línea.
	Preguntados int `json:"preguntados"`
	// SinRevocacion son los certificados que siguen sin un dato de revocación que
	// valga, ni dentro del documento ni en línea: su nombre común, o su sujeto.
	SinRevocacion []string `json:"sin_revocacion,omitempty"`
	// Sellado dice si se ha añadido un sello de tiempo de documento (B-LTA).
	Sellado bool `json:"sellado"`
	// EnLinea dice si la revocación que faltaba se podía preguntar: con ella
	// apagada, SinRevocacion es lo que habría que preguntar.
	EnLinea bool `json:"en_linea"`
}

// LTVOperationHeaders son las cabeceras con que el servicio y la edición local
// cuentan lo reunido, para que la pantalla lo diga sin volver a leer el PDF.
func LTVOperationHeaders(inf InformeLTV) map[string]string {
	return map[string]string{
		"X-Sytue-Ltv-Firmas":         strconv.Itoa(inf.Firmas),
		"X-Sytue-Ltv-Preguntados":    strconv.Itoa(inf.Preguntados),
		"X-Sytue-Ltv-Sin-Revocacion": strconv.Itoa(len(inf.SinRevocacion)),
		"X-Sytue-Ltv-Sellado":        strconv.FormatBool(inf.Sellado),
		"X-Sytue-Ltv-En-Linea":       strconv.FormatBool(inf.EnLinea),
	}
}

// OpcionesLTV dicen de dónde sale lo que el documento no trae.
type OpcionesLTV struct {
	// EnLinea pregunta la revocación que falta ([RevocacionEnLinea.Consulta]);
	// nil, no se sale a la red y se anexa solo lo de dentro.
	EnLinea *ConsultaRevocacion
	// Sello, si no es nil, sella el documento después (SellarDocumentoPDF).
	Sello func(resumen []byte) ([]byte, error)
}

// ValidacionLargoPlazoPDF anexa al documento firmado lo que hace falta para
// comprobar sus firmas sin red: lo que ya traen dentro más la revocación
// preguntada en línea, en un /DSS con un /VRI por firma (B-LT), y, con sello, un
// sello de documento que lo cubre todo (B-LTA). Lo firmado no se toca.
func ValidacionLargoPlazoPDF(doc *PDFDoc, o OpcionesLTV) ([]byte, InformeLTV, error) {
	extra, inf := doc.materialEnLinea(o.EnLinea)
	inf.EnLinea = o.EnLinea != nil
	out, err := AnadirValidacionPDF(doc, extra)
	if err != nil || o.Sello == nil {
		return out, inf, err
	}
	conDSS, err := doc.releer(out)
	if err != nil {
		return nil, inf, err
	}
	sellado, err := SellarDocumentoPDF(conDSS, o.Sello)
	if err != nil {
		return nil, inf, err
	}
	inf.Sellado = true
	return sellado, inf, nil
}

// materialEnLinea pregunta la revocación de cada certificado de las firmas (y de
// sus sellos de tiempo) que lo que el documento trae no cubre. Sin consulta, solo
// cuenta lo que falta.
func (d *PDFDoc) materialEnLinea(q *ConsultaRevocacion) (MaterialValidacion, InformeLTV) {
	firmas := d.firmasParaLTV()
	inf := InformeLTV{Firmas: len(firmas)}
	var todos []*x509.Certificate
	crls, ocsps := d.revocacionDelDSS()
	for _, f := range firmas {
		todos = append(todos, f.cadena...)
		crls = append(crls, f.material.CRLs...)
		ocsps = append(ocsps, f.material.OCSPs...)
	}
	var nuevo MaterialValidacion
	vistos := map[[32]byte]bool{}
	for _, c := range todos {
		h := sha256.Sum256(c.Raw)
		if vistos[h] || esRaiz(c) || sinRevocacionPorNorma(c) {
			continue
		}
		vistos[h] = true
		emisor := emisorDe(c, todos)
		if emisor != nil && revocacionCubierta(c, emisor, crls, ocsps) {
			continue
		}
		var x datoRevocacion
		fallo := revocacionSinEmisor
		if q != nil && emisor != nil {
			x, fallo = q.preguntar(c, emisor, false)
		}
		if fallo != "" || len(x.der) == 0 {
			if len(inf.SinRevocacion) < maxSinRevocacionLTV {
				inf.SinRevocacion = append(inf.SinRevocacion, nombreDeCertificado(c))
			}
			continue
		}
		// Lo preguntado cuenta ya para los siguientes: una CRL cubre a todos los
		// certificados de su emisor, y se pregunta una vez.
		if x.fuente == fuenteCRL {
			nuevo.CRLs = append(nuevo.CRLs, x.der)
			crls = append(crls, x.der)
		} else {
			nuevo.OCSPs = append(nuevo.OCSPs, x.der)
			ocsps = append(ocsps, x.der)
		}
		inf.Preguntados++
	}
	return nuevo, inf
}

// esRaiz: un certificado autofirmado. Nadie publica la revocación del suyo.
func esRaiz(c *x509.Certificate) bool {
	return bytes.Equal(c.RawSubject, c.RawIssuer) && c.CheckSignatureFrom(c) == nil
}

// sinRevocacionPorNorma: el certificado dice que no se le pregunta la revocación
// (id-pkix-ocsp-nocheck, el de un respondedor OCSP).
func sinRevocacionPorNorma(c *x509.Certificate) bool {
	for _, e := range c.Extensions {
		if e.Id.Equal(oidOCSPNoCheck) {
			return true
		}
	}
	return false
}

// revocacionCubierta dice si alguna CRL o respuesta OCSP de las que hay, firmada
// por el emisor, decide sobre c. Vale aunque ya no esté vigente: es la de su
// momento, que es lo que un validador futuro necesita.
func revocacionCubierta(c, emisor *x509.Certificate, crls, ocsps [][]byte) bool {
	decide := func(x datoRevocacion) bool { return !x.vigente.IsZero() || !x.baja.IsZero() }
	for i, der := range ocsps {
		if i < maxDatosRevocacion && decide(segunOCSP(der, c, emisor)) {
			return true
		}
	}
	for i, der := range crls {
		if i < maxDatosRevocacion && decide(segunCRL(der, c, emisor)) {
			return true
		}
	}
	return false
}

// nombreDeCertificado es lo que el informe enseña de un certificado.
func nombreDeCertificado(c *x509.Certificate) string {
	if c.Subject.CommonName != "" {
		return c.Subject.CommonName
	}
	return c.Subject.String()
}
