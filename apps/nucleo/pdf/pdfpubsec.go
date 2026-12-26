// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cifrado con CERTIFICADO (/Filter /Adobe.PubSec, ISO 32000-1 §7.6.5 y 32000-2
// §7.6.5), el «Proteger con certificado» de Acrobat y Foxit. No hay contraseña:
// la clave del documento sale de una semilla de 20 bytes que va, para cada
// destinatario, en un sobre CMS que solo abre su clave privada.
//
// LA FICHA. Abrir exige el certificado y su clave una sola vez. De ahí sale una
// ficha («certificado:» + la semilla, los permisos de ese destinatario y una
// huella de los sobres de ESTE documento) que viaja después por el mismo camino
// que la contraseña de un PDF protegido con contraseña: el campo `clave` de cada
// petición, el de la sesión del dispositivo, el de la edición local. Así ni el
// `.p12` ni su contraseña acompañan cada página que se pinta, y la ficha abre
// este documento y ningún otro: no sirve para descifrar nada más dirigido al
// mismo certificado.
package pdf

import (
	"bytes"
	"crypto"
	"crypto/sha1" //nolint:gosec // G505: la clave de PubSec hasta V4 se deriva con SHA-1 por norma
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

// prefijoFichaCertificado distingue una ficha de una contraseña. En un documento
// cifrado con contraseña no se mira: allí todo lo que llega es una contraseña.
const prefijoFichaCertificado = "certificado:"

const (
	tamSemillaPubSec = 20
	tamHuellaPubSec  = 8
	// maxDestinatariosPubSec acota los sobres que se recorren y se resumen.
	maxDestinatariosPubSec = 256
)

var (
	// ErrPDFCertificadoNecesario: el documento está cifrado para unos
	// certificados y no ha llegado la ficha del suyo. La interfaz pide entonces
	// el certificado (`pdf_certificate_required`), no una contraseña.
	ErrPDFCertificadoNecesario = errors.New("pdf: el documento está cifrado para un certificado")
	// ErrPDFCertificadoAjeno: el certificado dado no está entre los destinatarios.
	ErrPDFCertificadoAjeno = errors.New("pdf: el documento no está cifrado para este certificado")
	// ErrPDFSinCertificado: se pidió abrir con certificado un documento que no
	// está cifrado así.
	ErrPDFSinCertificado = errors.New("pdf: el documento no está cifrado con certificado")
)

// pubSec es lo que el /Encrypt de un documento cifrado con certificado dice.
type pubSec struct {
	version       int
	destinatarios [][]byte
	metadatos     bool
	bits          int
}

// leerPubSec lee el /Encrypt: los sobres van en el propio diccionario (V1-V3,
// adbe.pkcs7.s3/s4) o en el filtro de /CF que nombra /StmF (V4-V5, s5).
func (d *PDFDoc) leerPubSec(enc pdfDict) (pubSec, error) {
	p := pubSec{version: 1, metadatos: true, bits: 40}
	if v, ok := comoEntero(d.resolver(enc["V"])); ok {
		p.version = int(v)
	}
	if v, ok := d.resolver(enc["EncryptMetadata"]).(bool); ok {
		p.metadatos = v
	}
	if v, ok := comoEntero(d.resolver(enc["Length"])); ok && v >= 40 && v <= 128 {
		p.bits = int(v)
	}
	fuente := enc
	if p.version >= 4 {
		p.bits = 128
		cf, _ := d.resolver(enc["CF"]).(pdfDict)
		for _, cual := range []pdfName{"StmF", "StrF", "EFF"} {
			nombre, _ := d.resolver(enc[cual]).(pdfName)
			if filtro, _ := d.resolver(cf[nombre]).(pdfDict); filtro != nil && nombre != "Identity" {
				fuente = filtro
				break
			}
		}
		if v, ok := d.resolver(fuente["EncryptMetadata"]).(bool); ok {
			p.metadatos = v
		}
		if n, ok := longitudDeFiltro(d, enc); ok && n >= 40 {
			p.bits = n
		}
	}
	if p.version >= 5 {
		p.bits = 256
	}
	switch r := d.resolver(fuente["Recipients"]).(type) {
	case pdfString:
		p.destinatarios = [][]byte{[]byte(r)}
	case pdfArray:
		for i, x := range r {
			if i >= maxDestinatariosPubSec {
				break
			}
			if s, ok := d.resolver(x).(pdfString); ok {
				p.destinatarios = append(p.destinatarios, []byte(s))
			}
		}
	}
	if len(p.destinatarios) == 0 {
		return p, fmt.Errorf("%w: el cifrado con certificado no trae destinatarios", ErrPDFCifrado)
	}
	return p, nil
}

// clave es la clave del fichero: SHA-1 (SHA-256 en V5) de la semilla, todos los
// sobres en su orden y, si los metadatos van en claro, cuatro 0xFF.
func (p pubSec) clave(semilla []byte) []byte {
	var h hash.Hash
	if p.version >= 5 {
		h = sha256.New()
	} else {
		h = sha1.New() //nolint:gosec // G401: lo fija el formato
	}
	h.Write(semilla)
	for _, r := range p.destinatarios {
		h.Write(r)
	}
	if p.version >= 4 && !p.metadatos {
		h.Write([]byte{0xFF, 0xFF, 0xFF, 0xFF})
	}
	k := h.Sum(nil)
	n := min(max(p.bits/8, 5), len(k))
	return k[:n]
}

// huella ata la ficha a los sobres de este documento.
func (p pubSec) huella() []byte {
	h := sha256.New()
	var n [4]byte
	for _, r := range p.destinatarios {
		binary.BigEndian.PutUint32(n[:], uint32(len(r))) //nolint:gosec // G115: acotado por MaxPDFBytes
		h.Write(n[:])
		h.Write(r)
	}
	return h.Sum(nil)[:tamHuellaPubSec]
}

func (p pubSec) ficha(semilla, permisos []byte) string {
	b := append(append(append([]byte{}, semilla...), permisos...), p.huella()...)
	return prefijoFichaCertificado + base64.RawURLEncoding.EncodeToString(b)
}

// leerFicha devuelve la semilla y los permisos de una ficha de este documento.
func (p pubSec) leerFicha(clave string) (semilla []byte, permisos int32, ok bool) {
	resto, esFicha := strings.CutPrefix(clave, prefijoFichaCertificado)
	if !esFicha {
		return nil, 0, false
	}
	b, err := base64.RawURLEncoding.DecodeString(resto)
	if err != nil || len(b) != tamSemillaPubSec+4+tamHuellaPubSec {
		return nil, 0, false
	}
	if !bytes.Equal(b[tamSemillaPubSec+4:], p.huella()) {
		return nil, 0, false
	}
	return b[:tamSemillaPubSec], int32(binary.BigEndian.Uint32(b[tamSemillaPubSec:])), true //nolint:gosec // G115: los bits de /P
}

// prepararCriptoPubSec monta el descifrado de un documento cifrado con
// certificado a partir de su ficha.
func (d *PDFDoc) prepararCriptoPubSec(enc pdfDict, clave string) error {
	p, err := d.leerPubSec(enc)
	if err != nil {
		return err
	}
	semilla, permisos, ok := p.leerFicha(clave)
	if !ok {
		return ErrPDFCertificadoNecesario
	}
	c := &criptoPDF{clave: p.clave(semilla), version: p.version, metadatos: p.metadatos, contrasena: clave}
	c.encrypt, _ = d.copiaDirecta(enc, 0).(pdfDict)
	c.id0 = d.primerID()
	c.flujos, c.cadenas = modoRC4, modoRC4
	if c.version >= 4 {
		c.flujos = d.modoDeFiltro(enc, "StmF")
		c.cadenas = d.modoDeFiltro(enc, "StrF")
	}
	d.filtrosConNombre(c, enc)
	c.permisos = permisosDeP(permisos)
	// Un destinatario sin ninguna restricción es como quien tiene la contraseña
	// de dueño; con alguna, los permisos aplican, como con la de usuario.
	todos := PermisosTodos()
	c.conDueno = c.permisos == todos
	c.permisos.SoloConClaveDeDueno = !c.conDueno
	d.cripto = c
	return nil
}

// CertificadoApertura es el certificado con que se abre un documento cifrado
// para él: un `.p12` con su contraseña, o el certificado y la clave en PEM.
type CertificadoApertura struct {
	PKCS12         []byte
	ClaveDelPKCS12 string
	CertificadoPEM []byte
	ClavePEM       []byte
}

// FichaDeCertificadoPDF abre con el certificado el sobre que le corresponde y
// devuelve la ficha con que se abre el documento (LeerPDFConClave) desde ese
// momento. Comprueba que la ficha abre el documento antes de darla.
func FichaDeCertificadoPDF(datos []byte, id CertificadoApertura) (string, error) {
	d, _, err := leerEstructura(datos)
	if err != nil {
		return "", err
	}
	enc, _ := d.resolver(d.trailer["Encrypt"]).(pdfDict)
	if filtro, _ := d.resolver(enc["Filter"]).(pdfName); filtro != "Adobe.PubSec" {
		return "", ErrPDFSinCertificado
	}
	p, err := d.leerPubSec(enc)
	if err != nil {
		return "", err
	}
	cadena, clave, err := cargarIdentidadDe(OpcionesFirma{
		PKCS12: id.PKCS12, ClaveDelPKCS12: id.ClaveDelPKCS12, CertificadoPEM: id.CertificadoPEM, ClavePEM: id.ClavePEM,
	})
	if err != nil {
		return "", err
	}
	// RSA descifra su sobre, y una clave de curva elíptica acuerda el suyo (ECDH):
	// cms lo decide por el sobre, y dice si la clave no es de las que lo abren.
	contenido, err := abrirSobrePubSec(p.destinatarios, propios(cadena, clave), clave)
	if err != nil {
		return "", err
	}
	permisos := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	if len(contenido) >= tamSemillaPubSec+4 {
		permisos = contenido[tamSemillaPubSec : tamSemillaPubSec+4]
	}
	ficha := p.ficha(contenido[:tamSemillaPubSec], permisos)
	if _, err := LeerPDFConClave(datos, ficha); err != nil {
		return "", err
	}
	return ficha, nil
}

// propios son los certificados de la cadena cuya clave pública es la de la
// clave privada: el del titular y, si se renovó con la misma clave, los demás.
func propios(cadena []*x509.Certificate, clave crypto.Signer) []*x509.Certificate {
	pub, ok := clave.Public().(interface{ Equal(crypto.PublicKey) bool })
	if !ok {
		return nil
	}
	var out []*x509.Certificate
	for _, c := range cadena {
		if pub.Equal(c.PublicKey) {
			out = append(out, c)
		}
	}
	return out
}

// abrirSobrePubSec busca el sobre dirigido a alguno de los certificados y lo
// abre. El contenido es la semilla y, desde adbe.pkcs7.s4, los permisos.
//
// Los certificados son los de la clave (propios), así que un sobre dirigido a uno
// que no se abre es cosa del documento —un algoritmo que no se conoce, un sobre
// roto— y no del certificado: se dice ErrPDFCifrado, no ErrCertificadoNoUsable,
// que la pantalla cuenta como «no sirve para firmar».
func abrirSobrePubSec(sobres [][]byte, certs []*x509.Certificate, clave crypto.PrivateKey) ([]byte, error) {
	var fallo error
	for _, sobre := range sobres {
		for _, c := range certs {
			contenido, err := cms.DescifrarSobre(sobre, c, clave)
			switch {
			case errors.Is(err, cms.ErrNoEsDestinatario):
				continue
			case err != nil:
				fallo = fmt.Errorf("%w: %w", ErrPDFCifrado, err)
				continue
			case len(contenido) < tamSemillaPubSec:
				fallo = fmt.Errorf("%w: el sobre no trae la semilla", ErrPDFCifrado)
				continue
			}
			return contenido, nil
		}
	}
	if fallo != nil {
		return nil, fallo
	}
	return nil, ErrPDFCertificadoAjeno
}
