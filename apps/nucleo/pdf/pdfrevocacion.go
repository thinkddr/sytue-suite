// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La REVOCACIÓN de un certificado de firma, con lo que el PDF trae DENTRO.
//
// Un PDF «LTV» (PAdES B-LT y B-LTA, y lo que Acrobat llama «firma con validación a
// largo plazo») lleva incrustadas las CRL y las respuestas OCSP con las que se
// comprobó al firmante: en el /DSS del catálogo, en el campo crls del CMS o en el
// atributo firmado adbe-revocationInfoArchival. Es lo que permite saber, años
// después y sin red, si el certificado estaba revocado.
//
// NO SE SALE A LA RED: no se descarga ninguna CRL ni se pregunta a ningún OCSP. Si
// el fichero no trae un dato que nombre al certificado, la revocación queda sin
// decidir (FirmaVerificada.Revocacion vacío), que es lo que dice la pantalla.
//
// DE QUIÉN SE FÍA. Un dato de revocación solo cuenta si lo firma la MISMA clave que
// firmó el certificado del firmante (o un respondedor OCSP delegado por ella). El
// emisor se busca entre los certificados que trae la firma y se exige que su clave
// verifique el certificado: así un tercero no puede colar un «emisor» con el mismo
// nombre y una CRL fabricada, ni para dar por buena una firma ni para tumbarla.
package pdf

import (
	"bytes"
	"crypto/x509"
	"time"

	"golang.org/x/crypto/ocsp"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

const (
	// maxDatosRevocacion acota cuántas CRL y cuántas respuestas OCSP se miran.
	maxDatosRevocacion = 64
	// maxBytesCRL acota cada una: la CRL de una autoridad grande pasa de un mega,
	// pero no de esto.
	maxBytesCRL = 16 << 20
)

// juzgarRevocacion rellena f.Revocacion con lo que digan los datos incrustados
// sobre el firmante, y añade MotivoRevocado si estaba revocado a la hora de
// referencia. Con un sello de tiempo de confianza ANTERIOR a la revocación la
// firma sigue valiendo: se hizo cuando el certificado era bueno.
func (d *PDFDoc) juzgarRevocacion(f *FirmaVerificada, sig *cms.Signature, cadena []*x509.Certificate, hora time.Time) {
	emisor := emisorDe(sig.Signer, append(append([]*x509.Certificate{}, cadena...), sig.Certificates...))
	if emisor == nil {
		return
	}
	crls, ocsps := d.revocacionDelDSS()
	crls = append(append([][]byte{}, sig.CRLs...), crls...)
	ocsps = append(append([][]byte{}, sig.OCSPs...), ocsps...)

	// bueno es el dato más reciente que lo da por no revocado; revocado, la fecha
	// más antigua en que alguno lo da por revocado.
	var bueno, revocado time.Time
	apuntar := func(vigente, baja time.Time) {
		if vigente.After(bueno) {
			bueno = vigente
		}
		if !baja.IsZero() && (revocado.IsZero() || baja.Before(revocado)) {
			revocado = baja
		}
	}
	for i, der := range ocsps {
		if i < maxDatosRevocacion {
			apuntar(segunOCSP(der, sig.Signer, emisor))
		}
	}
	for i, der := range crls {
		if i < maxDatosRevocacion {
			apuntar(segunCRL(der, sig.Signer, emisor))
		}
	}

	switch {
	case !revocado.IsZero():
		f.Revocacion, f.RevocacionFecha = RevocacionRevocado, revocado.UTC().Format(time.RFC3339)
		if !revocado.After(hora) {
			f.motivo(MotivoRevocado)
		}
	case !bueno.IsZero():
		f.Revocacion, f.RevocacionFecha = RevocacionVigente, bueno.UTC().Format(time.RFC3339)
	}
}

// segunOCSP lee una respuesta OCSP sobre `c` firmada por su emisor (o por un
// respondedor delegado). Devuelve desde cuándo lo da por vigente o cuándo lo dio
// de baja; las dos fechas a cero si la respuesta no vale o no habla de él.
func segunOCSP(der []byte, c, emisor *x509.Certificate) (vigente, baja time.Time) {
	r, err := ocsp.ParseResponseForCert(der, c, emisor)
	if err != nil {
		return vigente, baja
	}
	switch r.Status {
	case ocsp.Revoked:
		baja = r.RevokedAt
	case ocsp.Good:
		vigente = r.ThisUpdate
	}
	return vigente, baja
}

// segunCRL es lo mismo con una CRL, que solo cuenta si la firma el emisor.
func segunCRL(der []byte, c, emisor *x509.Certificate) (vigente, baja time.Time) {
	lista, err := x509.ParseRevocationList(der)
	if err != nil || !bytes.Equal(lista.RawIssuer, emisor.RawSubject) || lista.CheckSignatureFrom(emisor) != nil {
		return vigente, baja
	}
	for _, e := range lista.RevokedCertificateEntries {
		// El motivo 8 (removeFromCRL) es de las CRL delta: quita una suspensión.
		if e.SerialNumber.Cmp(c.SerialNumber) == 0 && e.ReasonCode != 8 {
			if baja.IsZero() || e.RevocationTime.Before(baja) {
				baja = e.RevocationTime
			}
		}
	}
	if baja.IsZero() {
		vigente = lista.ThisUpdate
	}
	return vigente, baja
}

// emisorDe busca entre los candidatos el certificado cuya clave firmó a `c`.
func emisorDe(c *x509.Certificate, candidatos []*x509.Certificate) *x509.Certificate {
	for _, e := range candidatos {
		if e != nil && bytes.Equal(e.RawSubject, c.RawIssuer) && c.CheckSignatureFrom(e) == nil {
			return e
		}
	}
	return nil
}

// revocacionDelDSS saca las CRL y las respuestas OCSP del /DSS del catálogo
// (ETSI EN 319 142-1 §5.4.2), las del propio diccionario y las de cada /VRI.
func (d *PDFDoc) revocacionDelDSS() (crls, ocsps [][]byte) {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	dss, _ := d.resolver(raiz["DSS"]).(pdfDict)
	if dss == nil {
		return nil, nil
	}
	vistos := map[int]bool{}
	leer := func(o pdfObj, destino *[][]byte) {
		arr, _ := d.resolver(o).(pdfArray)
		for _, x := range arr {
			if len(*destino) >= maxDatosRevocacion {
				return
			}
			if ref, ok := x.(pdfRef); ok {
				if vistos[ref.Num] {
					continue
				}
				vistos[ref.Num] = true
			}
			st, ok := d.resolver(x).(*pdfStream)
			if !ok {
				continue
			}
			if datos, err := d.datosDeFlujo(st); err == nil && len(datos) > 0 && len(datos) <= maxBytesCRL {
				*destino = append(*destino, datos)
			}
		}
	}
	leer(dss["CRLs"], &crls)
	leer(dss["OCSPs"], &ocsps)
	vri, _ := d.resolver(dss["VRI"]).(pdfDict)
	for i, k := range clavesOrdenadas(vri) {
		if i >= maxFirmasVerificadas {
			break
		}
		uno, _ := d.resolver(vri[k]).(pdfDict)
		leer(uno["CRL"], &crls)
		leer(uno["OCSP"], &ocsps)
	}
	return crls, ocsps
}
