// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Verificar lo RECIBIDO no es lo mismo que decidir qué se emite. La suite no firma
// ni acepta SHA-1 en nada suyo (hashFromOID), pero un contrato de 2012 o un boletín
// oficial de 2009 están firmados con SHA-1 y quien los abre quiere saber dos cosas
// que siguen siendo ciertas: quién lo firmó y si los bytes son los mismos. Contestar
// «no se sabe comprobar» a millones de documentos legítimos empuja a la gente a otro
// lector; contestar «válida» sin más sería callar que SHA-1 ya no resiste a quien
// quiera fabricar dos documentos con el mismo resumen.
//
// Por eso este camino va APARTE y marca lo que encuentra (Signature.ResumenDebil):
// quien llama lo enseña y no da la firma por plenamente válida. MD5 y MD2 siguen
// fuera: ahí la falsificación es trivial y no hay nada que contar.
package cms

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // G505: solo para VERIFICAR firmas antiguas recibidas, marcadas como débiles
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
)

var (
	oidSHA1 = asn1.ObjectIdentifier{1, 3, 14, 3, 2, 26}
	// oidRevocacionArchivada es adbe-revocationInfoArchival, el atributo firmado
	// donde Acrobat guarda las CRL y respuestas OCSP con las que comprobó al firmar.
	oidRevocacionArchivada = asn1.ObjectIdentifier{1, 2, 840, 113583, 1, 1, 8}
	// oidOCSPEnCRLs es id-ri-ocsp-response (RFC 5940): una respuesta OCSP dentro
	// del campo crls del SignedData.
	oidOCSPEnCRLs = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 16, 2}
)

// maxDatosRevocacion acota cuántas CRL y respuestas OCSP se sacan de una firma.
const maxDatosRevocacion = 64

// InspectRecibida es [Inspect] para una firma que llega de fuera: además de lo que
// admite aquel, verifica las que resumen con SHA-1 y lo dice en ResumenDebil.
func InspectRecibida(der, content []byte) (*Signature, error) {
	if len(content) == 0 {
		return nil, errors.New("cms: no hay contenido contra el que verificar")
	}
	sd, err := signedDataDe(der)
	if err != nil {
		return nil, err
	}
	if len(sd.EncapContentInfo.Content.FullBytes) != 0 {
		return nil, errors.New("cms: la firma lleva el contenido dentro y aquí solo se admiten firmas desprendidas")
	}
	return integridad(sd, content, oidData, true)
}

// InspectEncapsulatedRecibida es [InspectEncapsulated] con la misma tolerancia que
// [InspectRecibida].
func InspectEncapsulatedRecibida(der []byte, tipo asn1.ObjectIdentifier) (*Signature, []byte, error) {
	sd, err := signedDataDe(der)
	if err != nil {
		return nil, nil, err
	}
	if !sd.EncapContentInfo.ContentType.Equal(tipo) {
		return nil, nil, fmt.Errorf("cms: el contenido es %v y se esperaba %v", sd.EncapContentInfo.ContentType, tipo)
	}
	return encapsulado(sd, tipo, true)
}

// resumenDe es hashFromOID, y con `legado` también SHA-1.
func resumenDe(oid asn1.ObjectIdentifier, legado bool) (crypto.Hash, error) {
	if legado && oid.Equal(oidSHA1) {
		return crypto.SHA1, nil
	}
	return hashFromOID(oid)
}

// comprobarSHA1 verifica una firma sobre el SHA-1 de `datos`. No pasa por
// x509.CheckSignature, que rechaza SHA-1 sin distinguir emitir de leer.
func comprobarSHA1(signer *x509.Certificate, sigAlg algorithmIdentifier, datos, firma []byte) error {
	if sigAlg.Algorithm.Equal(oidRSAPSS) {
		return errors.New("cms: RSASSA-PSS con SHA-1 no se admite")
	}
	resumen := sha1.Sum(datos) //nolint:gosec // G401: ver la cabecera del fichero
	var err error
	switch pub := signer.PublicKey.(type) {
	case *rsa.PublicKey:
		err = rsa.VerifyPKCS1v15(pub, crypto.SHA1, resumen[:], firma)
	case *ecdsa.PublicKey:
		if !ecdsa.VerifyASN1(pub, resumen[:], firma) {
			err = errors.New("la firma ECDSA no cuadra")
		}
	default:
		return fmt.Errorf("cms: tipo de clave no admitido al verificar: %T", signer.PublicKey)
	}
	if err != nil {
		return fmt.Errorf("%w: la firma no cuadra: %w", ErrNoCorresponde, err)
	}
	return nil
}

// revocacionDeSignedData saca las CRL y las respuestas OCSP del campo crls
// (RevocationInfoChoices, RFC 5652 §10.2.1). Lo ilegible se salta: no lo cubre la
// firma y no puede invalidarla.
func revocacionDeSignedData(raw asn1.RawValue) (crls, ocsps [][]byte) {
	resto := raw.Bytes
	for len(resto) > 0 && len(crls)+len(ocsps) < maxDatosRevocacion {
		var v asn1.RawValue
		var err error
		if resto, err = asn1.Unmarshal(resto, &v); err != nil {
			break
		}
		switch {
		case v.Class == asn1.ClassUniversal && v.Tag == asn1.TagSequence:
			crls = append(crls, v.FullBytes)
		case v.Class == asn1.ClassContextSpecific && v.Tag == 1:
			// OtherRevocationInfoFormat ::= SEQUENCE { format OID, info ANY }, con la
			// etiqueta implícita en lugar del SEQUENCE.
			var formato asn1.ObjectIdentifier
			info, err := asn1.Unmarshal(v.Bytes, &formato)
			if err == nil && formato.Equal(oidOCSPEnCRLs) && len(info) > 0 {
				ocsps = append(ocsps, info)
			}
		}
	}
	return crls, ocsps
}

// revocacionArchivada lee adbe-revocationInfoArchival:
//
//	RevocationInfoArchival ::= SEQUENCE {
//	  crl  [0] EXPLICIT SEQUENCE OF CertificateList OPTIONAL,
//	  ocsp [1] EXPLICIT SEQUENCE OF OCSPResponse   OPTIONAL, … }
func revocacionArchivada(attrs []attribute) (crls, ocsps [][]byte) {
	v, ok := attrValue(attrs, oidRevocacionArchivada)
	if !ok {
		return nil, nil
	}
	var archivo struct {
		CRL  []asn1.RawValue `asn1:"explicit,optional,tag:0"`
		OCSP []asn1.RawValue `asn1:"explicit,optional,tag:1"`
		Otro asn1.RawValue   `asn1:"explicit,optional,tag:2"`
	}
	if _, err := asn1.Unmarshal(v, &archivo); err != nil {
		return nil, nil
	}
	for _, c := range archivo.CRL {
		if len(crls) < maxDatosRevocacion {
			crls = append(crls, c.FullBytes)
		}
	}
	for _, o := range archivo.OCSP {
		if len(ocsps) < maxDatosRevocacion {
			ocsps = append(ocsps, o.FullBytes)
		}
	}
	return crls, ocsps
}
