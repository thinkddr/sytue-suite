// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// El código de integridad de un documento cifrado (ISO/TS 32004).
//
// El cifrado de un PDF no protege su integridad: AES-CBC sin autenticar deja
// cambiar bytes a ciegas, y sobre todo deja AÑADIR una revisión en claro que el
// lector mezcla con el resto. ISO/TS 32004 lo cierra con un MAC: un /KDFSalt en el
// /Encrypt dice que el documento lo lleva, y cada revisión trae en su tráiler un
// /AuthCode con un código HMAC-SHA256 de todo el fichero (salvo el propio código),
// calculado con una clave que solo sale de la clave del fichero.
//
// Lo escribe pyHanko al cifrar con AES-256 (es como están los de
// testdata/cifrado-firmado). Al guardar uno así hay que renovarlo: un anexo sin su
// /AuthCode, o con el de la revisión anterior, es exactamente el ataque que el MAC
// detecta, y pyHanko lo da por manipulado. Se escribe:
//
//   - en el tráiler, «/MACLocation /Standalone», con su /ByteRange y su /MAC
//     (el token en hexadecimal, del tamaño justo), cuando lo nuevo no es una firma;
//   - dentro de la firma, «/MACLocation /AttachedToSig», como atributo no firmado
//     de su SignerInfo, cuando lo nuevo es una firma: la firma cubre el tráiler y el
//     MAC cubre la firma, y ninguno de los dos podría contener al otro.
//
// El token es un AuthenticatedData de CMS (RFC 5652 §9): la clave del HMAC es
// aleatoria y va envuelta (AES-256 key wrap, RFC 3394) con la que se deriva de la
// clave del fichero y la sal (HKDF-SHA256, «PDFMAC»); lo autenticado es el resumen
// del documento y, si va en una firma, el de su valor.
package pdf

import (
	"bytes"
	"crypto/aes"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

var (
	oidIntegridadMAC     = asn1.ObjectIdentifier{1, 0, 32004, 1, 0}
	oidDerivacionMAC     = asn1.ObjectIdentifier{1, 0, 32004, 1, 1}
	oidMACEnFirma        = asn1.ObjectIdentifier{1, 0, 32004, 1, 2}
	oidEnvolturaAES256   = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 45}
	oidHMACSHA256        = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 9}
	oidProteccionDeAlgos = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 52}
	oidDatosAutenticados = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 16, 1, 2}
)

// kekMAC es la clave que envuelve la del HMAC, o nil si el documento no lleva
// código de integridad: solo AES-256 (V5) lo admite, y lo dice su /KDFSalt.
func (c *criptoPDF) kekMAC() []byte {
	if c == nil || c.version < 5 || c.sinClave || len(c.clave) == 0 {
		return nil
	}
	sal, ok := c.encrypt["KDFSalt"].(pdfString)
	if !ok || len(sal) == 0 {
		return nil
	}
	kek, err := hkdf.Key(sha256.New, c.clave, sal, "PDFMAC", 32)
	if err != nil {
		return nil
	}
	return kek
}

// tokenMAC construye el token: el AuthenticatedData con el resumen del documento
// y, si se da, el del valor de la firma. `claveMAC` nil la genera; el tamaño no
// depende de ella.
func tokenMAC(kek, resumenDoc, resumenFirma, claveMAC []byte) ([]byte, error) {
	if claveMAC == nil {
		claveMAC = make([]byte, 32)
		if _, err := rand.Read(claveMAC); err != nil {
			return nil, err
		}
	}
	envuelta, err := envolverClaveRFC3394(kek, claveMAC)
	if err != nil {
		return nil, err
	}

	// PdfMacIntegrityInfo ::= SEQUENCE { version, dataDigest, [0] IMPLICIT signatureDigest OPTIONAL }
	info := derSecuencia(derVersionCero, derOcteto(resumenDoc))
	if resumenFirma != nil {
		info = derSecuencia(derVersionCero, derOcteto(resumenDoc), cms.TLV(0x80, resumenFirma))
	}
	resumenInfo := sha256.Sum256(info)

	algSHA256 := derSecuencia(derOID(oidSHA256), []byte{0x05, 0x00})
	algHMAC := derSecuencia(derOID(oidHMACSHA256))
	atributos := derConjunto(
		derSecuencia(derOID(oidTipoContenido), derConjunto(derOID(oidIntegridadMAC))),
		derSecuencia(derOID(oidResumen), derConjunto(derOcteto(resumenInfo[:]))),
		// CMSAlgorithmProtection: el resumen y el MAC que se usan, para que no se
		// puedan cambiar por otros sin que el MAC lo note (RFC 6211).
		derSecuencia(derOID(oidProteccionDeAlgos), derConjunto(derSecuencia(algSHA256, cms.TLV(0xA2, contenidoDER(algHMAC))))),
	)
	m := hmac.New(sha256.New, claveMAC)
	m.Write(atributos)

	pwri := cms.TLV(0xA3, bytes.Join([][]byte{
		derVersionCero,
		cms.TLV(0xA0, derOID(oidDerivacionMAC)),
		derSecuencia(derOID(oidEnvolturaAES256)),
		derOcteto(envuelta),
	}, nil))
	datos := derSecuencia(
		derVersionCero,
		derConjunto(pwri),
		algHMAC,
		cms.TLV(0xA1, contenidoDER(algSHA256)),
		derSecuencia(derOID(oidIntegridadMAC), cms.TLV(0xA0, derOcteto(info))),
		cms.TLV(0xA2, contenidoDER(atributos)),
		derOcteto(m.Sum(nil)),
	)
	return derSecuencia(derOID(oidDatosAutenticados), cms.TLV(0xA0, datos)), nil
}

// tamanoTokenMAC es lo que ocupa el token, que es fijo: el /MAC del tráiler se
// reserva con ese tamaño exacto, porque la norma no admite relleno detrás.
func tamanoTokenMAC(conFirma bool) int {
	ceros := make([]byte, 32)
	var firma []byte
	if conFirma {
		firma = ceros
	}
	t, err := tokenMAC(ceros, ceros, firma, ceros)
	if err != nil {
		return 0
	}
	return len(t)
}

// authCodeProvisional es el /AuthCode del tráiler con sus dos huecos: el
// /ByteRange con el relleno de las firmas y el /MAC del tamaño del token.
func authCodeProvisional() pdfDict {
	return pdfDict{
		"MACLocation": pdfName("Standalone"),
		"ByteRange":   pdfArray{int64(0), int64(marcaByteRange), int64(marcaByteRange), int64(marcaByteRange)},
		"MAC":         pdfString(make([]byte, tamanoTokenMAC(false))),
	}
}

// sellarMAC rellena el /AuthCode del último tráiler de `datos`: escribe su
// /ByteRange, resume todo menos el /MAC y pone el token en su sitio. Mismo largo:
// ningún desplazamiento se mueve.
func sellarMAC(datos, kek []byte) error {
	if kek == nil {
		return nil
	}
	marca := bytes.LastIndex(datos, []byte("/AuthCode"))
	if marca < 0 {
		return errors.New("pdf: no se encontró el /AuthCode")
	}
	rel := bytes.Index(datos[marca:], []byte("/MAC <"))
	if rel < 0 {
		return errors.New("pdf: el /AuthCode no tiene /MAC")
	}
	inicio := marca + rel + len("/MAC ")
	cierre := bytes.IndexByte(datos[inicio:], '>')
	if cierre < 0 {
		return errors.New("pdf: el /MAC no se cierra")
	}
	fin := inicio + cierre + 1
	if err := escribirByteRange(datos[marca:inicio], [4]int{0, inicio, fin, len(datos) - fin}); err != nil {
		return err
	}
	s := sha256.New()
	s.Write(datos[:inicio])
	s.Write(datos[fin:])
	token, err := tokenMAC(kek, s.Sum(nil), nil, nil)
	if err != nil {
		return err
	}
	if len(token)*2 != fin-inicio-2 {
		return fmt.Errorf("pdf: el código de integridad no cabe en su hueco")
	}
	escribirHex(datos[inicio+1:fin-1], token)
	return nil
}

// authCodeEnFirma es el /AuthCode del tráiler cuando el MAC va en la firma num.
func authCodeEnFirma(num int) pdfDict {
	return pdfDict{"MACLocation": pdfName("AttachedToSig"), "SigObjRef": pdfRef{Num: num}}
}

// cmsDeUnFirmante es un SignedData de un solo firmante desmontado hasta su
// SignerInfo, con la posición del valor de la firma: el OCTET STRING que va
// detrás del algoritmo de firma. Lo que lo sigue, si algo, son los atributos no
// firmados [1].
type cmsDeUnFirmante struct {
	tipo   asn1.ObjectIdentifier
	campos []asn1.RawValue // los del SignedData; el último, los SignerInfos
	si     []asn1.RawValue // los del SignerInfo
	firma  int
}

func desmontarCMS(der []byte) (cmsDeUnFirmante, error) {
	var ci struct {
		Tipo      asn1.ObjectIdentifier
		Contenido asn1.RawValue // [0] EXPLICIT, con el SignedData dentro
	}
	var c cmsDeUnFirmante
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		return c, fmt.Errorf("el CMS no se lee: %w", err)
	}
	c.tipo = ci.Tipo
	sd, err := elementosDER(ci.Contenido.Bytes)
	if err != nil || len(sd) != 1 || sd[0].Tag != asn1.TagSequence {
		return c, errors.New("el CMS no es un SignedData")
	}
	if c.campos, err = elementosDER(sd[0].Bytes); err != nil || len(c.campos) < 4 {
		return c, errors.New("el SignedData no se lee")
	}
	sis, err := elementosDER(c.campos[len(c.campos)-1].Bytes)
	if err != nil || len(sis) != 1 {
		return c, errors.New("el CMS no tiene un único firmante")
	}
	if c.si, err = elementosDER(sis[0].Bytes); err != nil {
		return c, err
	}
	c.firma = -1
	for i, e := range c.si {
		if e.Class == asn1.ClassUniversal && e.Tag == asn1.TagOctetString {
			c.firma = i
		}
	}
	if c.firma < 0 {
		return c, errors.New("el firmante no tiene firma")
	}
	return c, nil
}

// noFirmados son los atributos no firmados del firmante, si los lleva.
func (c cmsDeUnFirmante) noFirmados() ([]asn1.RawValue, error) {
	if c.firma+1 >= len(c.si) {
		return nil, nil
	}
	if e := c.si[c.firma+1]; e.Class != asn1.ClassContextSpecific || e.Tag != 1 {
		return nil, errors.New("lo que sigue a la firma no son atributos no firmados")
	}
	return elementosDER(c.si[c.firma+1].Bytes)
}

// conMACEnFirma añade el token al CMS de una firma como atributo no firmado
// (pdfMacData): resume el documento firmado y el valor de la firma. Sirve para
// cualquier CMS, el propio o el de una autoridad de sellado.
func conMACEnFirma(firmaCMS, kek, resumenDoc []byte) ([]byte, error) {
	c, err := desmontarCMS(firmaCMS)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	resumenFirma := sha256.Sum256(c.si[c.firma].Bytes)
	token, err := tokenMAC(kek, resumenDoc, resumenFirma[:], nil)
	if err != nil {
		return nil, err
	}
	previos, err := c.noFirmados()
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	noFirmados := make([][]byte, 0, len(previos))
	for _, p := range previos {
		noFirmados = append(noFirmados, p.FullBytes)
	}
	noFirmados = append(noFirmados, derSecuencia(derOID(oidMACEnFirma), derConjunto(token)))
	nuevoSI := make([][]byte, 0, c.firma+2)
	for _, e := range c.si[:c.firma+1] {
		nuevoSI = append(nuevoSI, e.FullBytes)
	}
	nuevoSI = append(nuevoSI, cms.TLV(0xA1, contenidoDER(derConjunto(noFirmados...))))
	c.campos[len(c.campos)-1] = asn1.RawValue{FullBytes: derConjunto(derSecuencia(nuevoSI...))}
	partes := make([][]byte, len(c.campos))
	for i, e := range c.campos {
		partes[i] = e.FullBytes
	}
	return derSecuencia(derOID(c.tipo), cms.TLV(0xA0, derSecuencia(partes...))), nil
}

// valorInicialRFC3394 es el valor inicial por defecto de RFC 3394 §2.2.3.1.
var valorInicialRFC3394 = []byte{0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6}

// envolverClaveRFC3394 es el AES key wrap sin relleno (RFC 3394 §2.2.1).
func envolverClaveRFC3394(kek, clave []byte) ([]byte, error) {
	if len(clave)%8 != 0 || len(clave) < 16 {
		return nil, errors.New("pdf: clave que envolver de longitud inválida")
	}
	bloque, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	n := len(clave) / 8
	a := make([]byte, 8, 8+len(clave))
	copy(a, valorInicialRFC3394)
	r := bytes.Clone(clave)
	b := make([]byte, 16)
	for j := range 6 {
		for i := range n {
			copy(b, a)
			copy(b[8:], r[i*8:i*8+8])
			bloque.Encrypt(b, b)
			t := uint64(n*j + i + 1) //nolint:gosec // G115: n es la longitud de una clave
			binary.BigEndian.PutUint64(a, binary.BigEndian.Uint64(b[:8])^t)
			copy(r[i*8:], b[8:])
		}
	}
	return append(a, r...), nil
}

// --- DER a mano ---------------------------------------------------------------
//
// Las etiquetas implícitas del AuthenticatedData no las expresa bien
// encoding/asn1 con estructuras; se escriben los TLV directamente.

func derSecuencia(partes ...[]byte) []byte { return cms.TLV(0x30, bytes.Join(partes, nil)) }

// derConjunto es un SET OF en DER: los elementos ordenados por su codificación.
func derConjunto(partes ...[]byte) []byte {
	orden := make([][]byte, len(partes))
	copy(orden, partes)
	sort.Slice(orden, func(i, j int) bool { return bytes.Compare(orden[i], orden[j]) < 0 })
	return cms.TLV(0x31, bytes.Join(orden, nil))
}

func derOcteto(b []byte) []byte { return cms.TLV(0x04, b) }

// derVersionCero es el INTEGER 0 de las versiones.
var derVersionCero = []byte{0x02, 0x01, 0x00}

func derOID(o asn1.ObjectIdentifier) []byte {
	b, _ := asn1.Marshal(o)
	return b
}

// contenidoDER quita la etiqueta y el largo: lo que se re-etiqueta implícito.
func contenidoDER(tlv []byte) []byte {
	var v asn1.RawValue
	if _, err := asn1.Unmarshal(tlv, &v); err != nil {
		return nil
	}
	return v.Bytes
}

// elementosDER parte el contenido de una SEQUENCE o un SET en sus elementos.
func elementosDER(b []byte) ([]asn1.RawValue, error) {
	var out []asn1.RawValue
	for len(b) > 0 {
		var v asn1.RawValue
		resto, err := asn1.Unmarshal(b, &v)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		b = resto
	}
	return out, nil
}

// errMACNoCuadra: el documento declara código de integridad y el de su última
// revisión falta, no cubre el fichero entero o no es el de estos bytes.
var errMACNoCuadra = errors.New("pdf: el código de integridad del documento cifrado no cuadra")

// comprobarMAC dice si el código de integridad de la última revisión es el de
// estos bytes. nil también si el documento no lo lleva. Hace lo que pyHanko al
// abrir uno: el /AuthCode del tráiler, en él o en la firma que nombra.
func (d *PDFDoc) comprobarMAC() error {
	kek := d.cripto.kekMAC()
	if kek == nil {
		return nil
	}
	ac, _ := d.trailer["AuthCode"].(pdfDict)
	if ac == nil {
		return fmt.Errorf("%w: falta el /AuthCode", errMACNoCuadra)
	}
	var donde pdfDict
	enFirma := false
	switch loc, _ := ac["MACLocation"].(pdfName); loc {
	case "Standalone":
		donde = ac
	case "AttachedToSig":
		enFirma = true
		ref, ok := ac["SigObjRef"].(pdfRef)
		if !ok {
			return fmt.Errorf("%w: /SigObjRef no es una referencia", errMACNoCuadra)
		}
		donde, _ = d.resolver(ref).(pdfDict)
	}
	arr, _ := d.resolver(donde["ByteRange"]).(pdfArray)
	var br [4]int
	for i := 0; i < len(arr) && i < 4; i++ {
		n, _ := comoEntero(d.resolver(arr[i]))
		br[i] = int(n)
	}
	if len(arr) != 4 || br[0] != 0 || br[1] < 1 || br[2] < br[1]+2 || br[2]+br[3] != len(d.buf) {
		return fmt.Errorf("%w: no cubre el fichero entero", errMACNoCuadra)
	}
	crudo, ok := huecoHexadecimal(d.buf, br[1], br[2])
	if !ok {
		return fmt.Errorf("%w: el hueco no es una cadena hexadecimal", errMACNoCuadra)
	}
	s := sha256.New()
	s.Write(d.buf[:br[1]])
	s.Write(d.buf[br[2]:])
	resumenDoc := s.Sum(nil)

	token, resumenFirma := crudo, []byte(nil)
	if enFirma {
		var err error
		if token, resumenFirma, err = macDeLaFirma(crudo); err != nil {
			return err
		}
	}
	return comprobarTokenMAC(kek, token, resumenDoc, resumenFirma)
}

// macDeLaFirma saca del CMS de una firma su atributo pdfMacData y el resumen del
// valor de la firma, que es lo que el token autentica además del documento.
func macDeLaFirma(crudo []byte) (token, resumenFirma []byte, err error) {
	c, err := desmontarCMS(crudo)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errMACNoCuadra, err)
	}
	attrs, err := c.noFirmados()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errMACNoCuadra, err)
	}
	for _, a := range attrs {
		oid, valores := atributoDER(a)
		if !oid.Equal(oidMACEnFirma) {
			continue
		}
		if len(valores) != 1 || token != nil {
			return nil, nil, fmt.Errorf("%w: pdfMacData tiene que llevar un solo token", errMACNoCuadra)
		}
		token = valores[0].FullBytes
	}
	if token == nil {
		return nil, nil, fmt.Errorf("%w: la firma no lleva el código", errMACNoCuadra)
	}
	r := sha256.Sum256(c.si[c.firma].Bytes)
	return token, r[:], nil
}

// atributoDER parte un Attribute de CMS en su tipo y sus valores; el tipo es
// nil si no se lee.
func atributoDER(a asn1.RawValue) (asn1.ObjectIdentifier, []asn1.RawValue) {
	partes, err := elementosDER(a.Bytes)
	if err != nil || len(partes) != 2 {
		return nil, nil
	}
	var oid asn1.ObjectIdentifier
	if _, err := asn1.Unmarshal(partes[0].FullBytes, &oid); err != nil {
		return nil, nil
	}
	valores, err := elementosDER(partes[1].Bytes)
	if err != nil {
		return nil, nil
	}
	return oid, valores
}

// comprobarTokenMAC abre el token con la clave del documento y comprueba que
// autentica estos resúmenes.
func comprobarTokenMAC(kek, token, resumenDoc, resumenFirma []byte) error {
	campos, err := camposDelToken(token)
	if err != nil {
		return err
	}
	claveMAC, err := claveDelToken(kek, campos[1])
	if err != nil {
		return err
	}
	atributos := cms.TLV(0x31, campos[5].Bytes)
	m := hmac.New(sha256.New, claveMAC)
	m.Write(atributos)
	if !hmac.Equal(m.Sum(nil), campos[6].Bytes) {
		return fmt.Errorf("%w: el HMAC no es el de sus atributos", errMACNoCuadra)
	}
	encap, err := elementosDER(campos[4].Bytes)
	if err != nil || len(encap) != 2 {
		return fmt.Errorf("%w: el contenido no se lee", errMACNoCuadra)
	}
	interior, err := elementosDER(encap[1].Bytes)
	if err != nil || len(interior) != 1 {
		return fmt.Errorf("%w: el contenido no se lee", errMACNoCuadra)
	}
	info := interior[0].Bytes
	resumenInfo := sha256.Sum256(info)
	if !bytes.Contains(atributos, derOcteto(resumenInfo[:])) {
		return fmt.Errorf("%w: el messageDigest no es el de su contenido", errMACNoCuadra)
	}
	esperado := derSecuencia(derVersionCero, derOcteto(resumenDoc))
	if resumenFirma != nil {
		esperado = derSecuencia(derVersionCero, derOcteto(resumenDoc), cms.TLV(0x80, resumenFirma))
	}
	if !bytes.Equal(info, esperado) {
		return fmt.Errorf("%w: no es el código de estos bytes", errMACNoCuadra)
	}
	return nil
}

// camposDelToken son los del AuthenticatedData: version, recipientInfos,
// macAlgorithm, [1] digestAlgorithm, encap, [2] authAttrs y mac, que es la forma
// que fija ISO/TS 32004.
func camposDelToken(token []byte) ([]asn1.RawValue, error) {
	var ci struct {
		Tipo      asn1.ObjectIdentifier
		Contenido asn1.RawValue
	}
	resto, err := asn1.Unmarshal(token, &ci)
	if err != nil || len(resto) != 0 || !ci.Tipo.Equal(oidDatosAutenticados) {
		return nil, fmt.Errorf("%w: el token no es un AuthenticatedData", errMACNoCuadra)
	}
	ad, err := elementosDER(ci.Contenido.Bytes)
	if err != nil || len(ad) != 1 {
		return nil, fmt.Errorf("%w: el token no se lee", errMACNoCuadra)
	}
	campos, err := elementosDER(ad[0].Bytes)
	if err != nil || len(campos) != 7 {
		return nil, fmt.Errorf("%w: el token no tiene la forma de ISO/TS 32004", errMACNoCuadra)
	}
	return campos, nil
}

// claveDelToken desenvuelve la clave del HMAC de su único PasswordRecipientInfo.
func claveDelToken(kek []byte, destinatarios asn1.RawValue) ([]byte, error) {
	ris, err := elementosDER(destinatarios.Bytes)
	if err != nil || len(ris) != 1 || ris[0].Tag != 3 {
		return nil, fmt.Errorf("%w: hace falta un único PasswordRecipientInfo", errMACNoCuadra)
	}
	pwri, err := elementosDER(ris[0].Bytes)
	if err != nil || len(pwri) != 4 {
		return nil, fmt.Errorf("%w: el PasswordRecipientInfo no se lee", errMACNoCuadra)
	}
	clave, err := desenvolverClaveRFC3394(kek, pwri[3].Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: la clave del código no se abre", errMACNoCuadra)
	}
	return clave, nil
}

// desenvolverClaveRFC3394 es lo contrario de envolverClaveRFC3394, con la
// comprobación del valor inicial.
func desenvolverClaveRFC3394(kek, envuelta []byte) ([]byte, error) {
	if len(envuelta)%8 != 0 || len(envuelta) < 24 {
		return nil, errors.New("pdf: clave envuelta de longitud inválida")
	}
	bloque, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	n := len(envuelta)/8 - 1
	a := bytes.Clone(envuelta[:8])
	r := bytes.Clone(envuelta[8:])
	b := make([]byte, 16)
	for j := 5; j >= 0; j-- {
		for i := n - 1; i >= 0; i-- {
			t := uint64(n*j + i + 1) //nolint:gosec // G115: n es la longitud de una clave
			binary.BigEndian.PutUint64(b, binary.BigEndian.Uint64(a)^t)
			copy(b[8:], r[i*8:i*8+8])
			bloque.Decrypt(b, b)
			copy(a, b[:8])
			copy(r[i*8:], b[8:])
		}
	}
	if !bytes.Equal(a, valorInicialRFC3394) {
		return nil, errors.New("pdf: la clave no se desenvuelve")
	}
	return r, nil
}
