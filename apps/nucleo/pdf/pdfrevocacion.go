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
// LO INCRUSTADO MANDA. Aquí no se sale a la red: si el fichero no trae un dato que
// nombre al certificado, la revocación queda sin decidir (FirmaVerificada.Revocacion
// vacío) y la firma queda apuntada para la consulta EN LÍNEA, que solo ocurre si
// quien despliega la activa (pdfrevocacionenlinea.go, ADR 0093).
//
// DE QUIÉN SE FÍA. Un dato de revocación solo cuenta si lo firma la MISMA clave que
// firmó el certificado del firmante, o un respondedor OCSP delegado por ella: con
// id-kp-OCSPSigning, emitido por ella y vigente cuando firmó (RFC 6960 §4.2.2.2). Y
// una respuesta OCSP tiene que hablar de ESE emisor, no solo de ese número de serie.
// El emisor se busca entre los certificados que trae la firma y se exige que su clave
// verifique el certificado: así un tercero no puede colar un «emisor» con el mismo
// nombre y una CRL fabricada, ni para dar por buena una firma ni para tumbarla.
package pdf

import (
	"bytes"
	"crypto"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"slices"
	"time"

	"golang.org/x/crypto/ocsp"

	"git.sytue.eu/sytue/one/apps/nucleo/brainpool"
	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

const (
	// maxDatosRevocacion acota cuántas CRL y cuántas respuestas OCSP se miran.
	maxDatosRevocacion = 64
	// maxBytesCRL acota cada una: la CRL de una autoridad grande pasa de un mega,
	// pero no de esto.
	maxBytesCRL = 16 << 20
)

// datoRevocacion es lo que dice de un certificado una CRL o una respuesta OCSP.
type datoRevocacion struct {
	// vigente es desde cuándo lo da por no revocado; baja, cuándo lo dio de baja.
	// Las dos a cero: no decide (OCSP «unknown», CRL parcial) o no vale (sin fuente).
	vigente, baja time.Time
	// motivo es el de la baja (RFC 5280 §5.3.1); fuente, «ocsp» o «crl».
	motivo int
	fuente string
	// esta y proxima son su thisUpdate y su nextUpdate.
	esta, proxima time.Time
	// der es la respuesta tal cual llegó, para anexarla al /DSS (pdfltv.go). Solo
	// en lo recién preguntado: la caché no la guarda, que una CRL pesa megas.
	der []byte
}

// pendienteRevocacion es lo que hace falta para preguntar en línea por un firmante
// cuya revocación no decidió lo incrustado. emisor nil: no venía en el PDF.
type pendienteRevocacion struct {
	cert, emisor *x509.Certificate
	hora         time.Time
}

// juzgarRevocacion rellena f.Revocacion con lo que digan los datos incrustados
// sobre el firmante, y añade MotivoRevocado si estaba revocado a la hora de
// referencia. Con un sello de tiempo de confianza ANTERIOR a la revocación la
// firma sigue valiendo: se hizo cuando el certificado era bueno. Si no deciden,
// deja la firma apuntada para la consulta en línea (f.pendiente).
func (d *PDFDoc) juzgarRevocacion(f *FirmaVerificada, sig *cms.Signature, cadena []*x509.Certificate, hora time.Time) {
	emisor := emisorDe(sig.Signer, append(append([]*x509.Certificate{}, cadena...), sig.Certificates...))
	if emisor == nil {
		f.pendiente = &pendienteRevocacion{cert: sig.Signer, hora: hora}
		return
	}
	crls, ocsps := d.revocacionDelDSS()
	crls = append(append([][]byte{}, sig.CRLs...), crls...)
	ocsps = append(append([][]byte{}, sig.OCSPs...), ocsps...)

	// bueno es el dato más reciente que lo da por no revocado; revocado, el que lo
	// da de baja en la fecha más antigua.
	var bueno, revocado datoRevocacion
	apuntar := func(x datoRevocacion) {
		if x.vigente.After(bueno.vigente) {
			bueno = x
		}
		if !x.baja.IsZero() && (revocado.baja.IsZero() || x.baja.Before(revocado.baja)) {
			revocado = x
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
	case !revocado.baja.IsZero():
		f.anotarRevocacion(revocado, origenIncrustada, hora)
	case !bueno.vigente.IsZero():
		f.anotarRevocacion(bueno, origenIncrustada, hora)
	default:
		f.pendiente = &pendienteRevocacion{cert: sig.Signer, emisor: emisor, hora: hora}
	}
}

// anotarRevocacion pasa al informe un dato que decide: de baja (con MotivoRevocado
// si lo fue antes de la hora de referencia) o vigente.
func (f *FirmaVerificada) anotarRevocacion(x datoRevocacion, origen string, hora time.Time) {
	f.RevocacionOrigen, f.RevocacionFuente = origen, x.fuente
	if !x.baja.IsZero() {
		f.Revocacion, f.RevocacionFecha = RevocacionRevocado, x.baja.UTC().Format(time.RFC3339)
		f.RevocacionMotivo = motivosDeBaja[x.motivo]
		if !x.baja.After(hora) {
			f.motivo(MotivoRevocado)
		}
		return
	}
	f.Revocacion, f.RevocacionFecha = RevocacionVigente, x.vigente.UTC().Format(time.RFC3339)
}

// motivosDeBaja son los de RFC 5280 §5.3.1, con el código estable que traduce la
// pantalla. El 0 (sin especificar) no se dice y el 8 (removeFromCRL) no es una baja.
var motivosDeBaja = map[int]string{
	1: "clave_comprometida", 2: "autoridad_comprometida", 3: "afiliacion_cambiada",
	4: "sustituido", 5: "cese_de_actividad", 6: "suspendido", 9: "privilegio_retirado",
	10: "autoridad_atributos_comprometida",
}

// segunOCSP lee una respuesta OCSP sobre `c` firmada por su emisor (o por un
// respondedor delegado). Sin fuente si la respuesta no vale o no habla de él.
func segunOCSP(der []byte, c, emisor *x509.Certificate) datoRevocacion {
	r, err := ocspDelEmisor(der, c, emisor)
	if err != nil {
		return datoRevocacion{}
	}
	x := datoRevocacion{fuente: fuenteOCSP, esta: r.ThisUpdate, proxima: r.NextUpdate}
	switch r.Status {
	case ocsp.Revoked:
		x.baja, x.motivo = r.RevokedAt, r.RevocationReason
	case ocsp.Good:
		x.vigente = r.ThisUpdate
	}
	return x
}

var errOCSPAjena = errors.New("pdf: la respuesta OCSP no es del emisor del certificado")

// ocspDelEmisor lee la respuesta OCSP sobre `c` y exige que sea de su emisor: que
// la firme él o un respondedor DELEGADO por él (que lleve id-kp-OCSPSigning), y que
// su CertID hable de él, porque `ocsp.ParseResponseForCert` busca solo por número
// de serie. La firma se comprueba aquí, con el respondedor que lee
// [ocspSinCertificados].
func ocspDelEmisor(der []byte, c, emisor *x509.Certificate) (*ocsp.Response, error) {
	sin, certs := ocspSinCertificados(der)
	r, err := ocsp.ParseResponseForCert(sin, c, nil)
	if err != nil {
		return nil, err
	}
	if r.Certificate == nil && len(certs) > 0 {
		// Como el paquete ocsp, solo cuenta el primero (golang/go#21527).
		r.Certificate = certs[0]
	}
	if r.Certificate == nil || r.Certificate.Equal(emisor) {
		if err := r.CheckSignatureFrom(emisor); err != nil {
			return nil, err
		}
	} else {
		// Delegado: firmó la respuesta, lo emitió el emisor, para firmar OCSP, y
		// estaba vigente cuando la firmó.
		del := r.Certificate
		if err := r.CheckSignatureFrom(del); err != nil {
			return nil, err
		}
		if !bytes.Equal(del.RawIssuer, emisor.RawSubject) || del.CheckSignatureFrom(emisor) != nil ||
			!slices.Contains(del.ExtKeyUsage, x509.ExtKeyUsageOCSPSigning) ||
			r.ProducedAt.Before(del.NotBefore) || r.ProducedAt.After(del.NotAfter) {
			return nil, errOCSPAjena
		}
	}
	if !certIDDelEmisor(der, c, emisor) {
		return nil, errOCSPAjena
	}
	return r, nil
}

// ocspSinCertificados quita de una respuesta OCSP los certificados que trae —el
// respondedor y a veces su cadena— y los devuelve leídos con
// [brainpool.ParseCertificate]. El paquete ocsp los lee con x509, que rechaza la
// respuesta ENTERA si el respondedor tiene la clave en una curva Brainpool. Lo
// firmado es solo tbsResponseData (RFC 6960 §4.2.1): quitarlos no lo cambia. Si
// algo no se puede separar o leer, la respuesta vuelve como estaba y el paquete
// ocsp dice lo que tenga que decir.
func ocspSinCertificados(der []byte) ([]byte, []*x509.Certificate) {
	var resp ocspCruda
	if resto, err := asn1.Unmarshal(der, &resp); err != nil || len(resto) > 0 || len(resp.Bytes.Datos) == 0 {
		return der, nil
	}
	var basica struct {
		Datos, Algoritmo, Firma asn1.RawValue
		Certificados            []asn1.RawValue `asn1:"explicit,tag:0,optional"`
	}
	if resto, err := asn1.Unmarshal(resp.Bytes.Datos, &basica); err != nil || len(resto) > 0 || len(basica.Certificados) == 0 {
		return der, nil
	}
	certs := make([]*x509.Certificate, 0, len(basica.Certificados))
	for _, crudo := range basica.Certificados {
		c, err := brainpool.ParseCertificate(crudo.FullBytes)
		if err != nil {
			return der, nil
		}
		certs = append(certs, c)
	}
	sin, err := asn1.Marshal(struct{ Datos, Algoritmo, Firma asn1.RawValue }{basica.Datos, basica.Algoritmo, basica.Firma})
	if err != nil {
		return der, nil
	}
	resp.Bytes.Datos = sin
	nueva, err := asn1.Marshal(resp)
	if err != nil {
		return der, nil
	}
	return nueva, certs
}

// Lo justo de una respuesta OCSP para leer sus CertID, que el paquete ocsp no
// expone. Lo que sigue a cada campo leído se ignora (encoding/asn1 lo admite).
type (
	ocspCruda struct {
		Estado asn1.Enumerated
		Bytes  struct {
			Tipo  asn1.ObjectIdentifier
			Datos []byte
		} `asn1:"explicit,tag:0,optional"`
	}
	ocspBasicaCruda struct {
		Datos struct {
			Version     int `asn1:"optional,explicit,default:0,tag:0"`
			Respondedor asn1.RawValue
			Producida   asn1.RawValue
			Respuestas  []struct{ CertID ocspCertID }
		}
	}
	ocspCertID struct {
		Algoritmo    pkix.AlgorithmIdentifier
		HuellaNombre []byte
		HuellaClave  []byte
		Serie        *big.Int
	}
)

// certIDDelEmisor dice si la respuesta que leyó ParseResponseForCert —la primera
// con el número de serie de `c`— nombra al emisor: la huella de su nombre y la de
// su clave pública (RFC 6960 §4.1.1).
func certIDDelEmisor(der []byte, c, emisor *x509.Certificate) bool {
	var resp ocspCruda
	var basica ocspBasicaCruda
	var clave struct {
		Algoritmo pkix.AlgorithmIdentifier
		Clave     asn1.BitString
	}
	if _, err := asn1.Unmarshal(der, &resp); err != nil {
		return false
	}
	if _, err := asn1.Unmarshal(resp.Bytes.Datos, &basica); err != nil {
		return false
	}
	if _, err := asn1.Unmarshal(emisor.RawSubjectPublicKeyInfo, &clave); err != nil {
		return false
	}
	for _, u := range basica.Datos.Respuestas {
		if u.CertID.Serie == nil || u.CertID.Serie.Cmp(c.SerialNumber) != 0 {
			continue
		}
		h := resumenDeOID(u.CertID.Algoritmo.Algorithm)
		if h == 0 || !h.Available() {
			return false
		}
		nombre, pub := h.New(), h.New()
		nombre.Write(emisor.RawSubject)
		pub.Write(clave.Clave.RightAlign())
		return bytes.Equal(u.CertID.HuellaNombre, nombre.Sum(nil)) && bytes.Equal(u.CertID.HuellaClave, pub.Sum(nil))
	}
	return false
}

// resumenDeOID es el resumen de un CertID; 0 si no es uno de los cuatro de la norma.
func resumenDeOID(oid asn1.ObjectIdentifier) crypto.Hash {
	switch {
	case oid.Equal(oidSHA1Sello): // el OID de SHA-1, que es el que usa casi todo CertID
		return crypto.SHA1
	case oid.Equal(oidSHA256):
		return crypto.SHA256
	case oid.Equal(oidSHA384):
		return crypto.SHA384
	case oid.Equal(oidSHA512):
		return crypto.SHA512
	}
	return 0
}

// segunCRL es lo mismo con una CRL, que solo cuenta si la firma el emisor. Una que
// no lo nombra solo lo da por vigente si es COMPLETA (alcanceCompleto): una CRL
// delta o partida no dice nada de quien no aparece en ella.
func segunCRL(der []byte, c, emisor *x509.Certificate) datoRevocacion {
	lista, err := x509.ParseRevocationList(der)
	if err != nil || !bytes.Equal(lista.RawIssuer, emisor.RawSubject) || lista.CheckSignatureFrom(emisor) != nil {
		return datoRevocacion{}
	}
	x := datoRevocacion{fuente: fuenteCRL, esta: lista.ThisUpdate, proxima: lista.NextUpdate}
	for _, e := range lista.RevokedCertificateEntries {
		// El motivo 8 (removeFromCRL) es de las CRL delta: quita una suspensión.
		if e.SerialNumber.Cmp(c.SerialNumber) == 0 && e.ReasonCode != 8 {
			if x.baja.IsZero() || e.RevocationTime.Before(x.baja) {
				x.baja, x.motivo = e.RevocationTime, e.ReasonCode
			}
		}
	}
	if x.baja.IsZero() && alcanceCompleto(lista, c) {
		x.vigente = lista.ThisUpdate
	}
	return x
}

// oidPuntoDistribucionEmisor es issuingDistributionPoint (RFC 5280 §5.2.5).
var oidPuntoDistribucionEmisor = asn1.ObjectIdentifier{2, 5, 29, 28}

// alcanceCompleto dice si la CRL habla de TODOS los certificados como `c` de su
// emisor: sin extensiones críticas que no se entiendan (deltaCRLIndicator lo es,
// y certificateIssuer en las entradas de una CRL indirecta) y sin un
// issuingDistributionPoint que la limite por motivos o por tipo de certificado.
func alcanceCompleto(l *x509.RevocationList, c *x509.Certificate) bool {
	for _, e := range l.Extensions {
		switch {
		case e.Id.Equal(oidPuntoDistribucionEmisor):
			if !puntoCompleto(e.Value, c.IsCA) {
				return false
			}
		case e.Critical:
			return false
		}
	}
	for _, e := range l.RevokedCertificateEntries {
		for _, x := range e.Extensions {
			if x.Critical {
				return false
			}
		}
	}
	return true
}

// puntoCompleto lee un issuingDistributionPoint: [0] distributionPoint no limita;
// [1] onlyContainsUserCerts deja fuera a las CA y [2] onlyContainsCACerts a quien no
// lo es; [3] onlySomeReasons, [4] indirectCRL y [5] onlyContainsAttributeCerts la
// hacen parcial.
func puntoCompleto(der []byte, ca bool) bool {
	var idp asn1.RawValue
	if resto, err := asn1.Unmarshal(der, &idp); err != nil || len(resto) > 0 || idp.Tag != asn1.TagSequence {
		return false
	}
	for resto := idp.Bytes; len(resto) > 0; {
		var e asn1.RawValue
		var err error
		if resto, err = asn1.Unmarshal(resto, &e); err != nil || e.Class != asn1.ClassContextSpecific {
			return false
		}
		cierto := len(e.Bytes) == 1 && e.Bytes[0] != 0
		switch e.Tag {
		case 0:
		case 1:
			if cierto && ca {
				return false
			}
		case 2:
			if cierto && !ca {
				return false
			}
		case 3:
			return false
		default:
			if cierto {
				return false
			}
		}
	}
	return true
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
