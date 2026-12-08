// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/rand"
	"crypto/x509"
	"encoding/binary"
	"fmt"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

// PROTEGER CON CERTIFICADO, la otra mitad de pdfpubsec.go: el «Proteger con
// certificado» de Acrobat y Foxit. En vez de una contraseña, el documento lleva un
// sobre CMS con la semilla de su clave para los certificados de quienes podrán
// abrirlo, y solo sus claves privadas lo abren.
//
// Se escribe lo que todos abren desde Acrobat 9: V5 (adbe.pkcs7.s5), AES-256
// (AESV3) con la clave derivada con SHA-256, y los sobres en el filtro por defecto.
// Para un certificado RSA, el sobre cifra la clave de sesión con su clave pública;
// para uno de curva elíptica, la envuelve con un acuerdo ECDH, como pyHanko.

// maxDestinatariosAlProteger acota los certificados de un documento: cada uno es un
// cifrado RSA o un acuerdo ECDH, y unos cientos de bytes en el /Encrypt.
const maxDestinatariosAlProteger = 64

// ErrDestinatarioNoUsable: uno de los certificados no sirve para cifrarle el
// documento (su clave no es RSA ni de una curva de NIST, o su uso de clave no lo
// permite).
var ErrDestinatarioNoUsable = cms.ErrDestinatarioNoUsable

// OpcionesCertificado es proteger con certificado.
type OpcionesCertificado struct {
	// Destinatarios son quienes podrán abrirlo, cada uno con su clave privada. Quien
	// protege y quiere volver a abrirlo se incluye a sí mismo.
	Destinatarios []*x509.Certificate
	// Permitir son los permisos de todos ellos. Con todo permitido, el documento se
	// abre como con la contraseña de dueño.
	Permitir Permisos
}

// ProtegerConCertificadoPDF escribe una copia del documento que solo abren los
// destinatarios.
func ProtegerConCertificadoPDF(doc *PDFDoc, opts OpcionesCertificado) ([]byte, error) {
	cif, err := nuevoCifradorPubSec(opts)
	if err != nil {
		return nil, err
	}
	return protegerCon(doc, cif)
}

func nuevoCifradorPubSec(opts OpcionesCertificado) (*cifradorPDF, error) {
	if len(opts.Destinatarios) == 0 {
		return nil, fmt.Errorf("%w: no hay destinatarios", ErrDestinatarioNoUsable)
	}
	if len(opts.Destinatarios) > maxDestinatariosAlProteger {
		return nil, fmt.Errorf("%w: más de %d destinatarios", ErrDestinatarioNoUsable, maxDestinatariosAlProteger)
	}
	c := &cifradorPDF{p: pDePermisos(opts.Permitir), sinCifrar: map[int]bool{}, id: make([]byte, 16)}
	semilla := make([]byte, tamSemillaPubSec)
	defer clear(semilla)
	for _, b := range [][]byte{semilla, c.id} {
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("pdf: no hay entropía para cifrar: %w", err)
		}
	}
	// El sobre lleva la semilla y los permisos de sus destinatarios (big-endian).
	contenido := binary.BigEndian.AppendUint32(append([]byte{}, semilla...), uint32(c.p)) //nolint:gosec // G115: los bits de /P, tal cual
	defer clear(contenido)
	sobre, err := cms.CifrarSobre(contenido, opts.Destinatarios)
	if err != nil {
		return nil, err
	}
	p := pubSec{version: 5, destinatarios: [][]byte{sobre}, metadatos: true, bits: 256}
	c.clave, c.sobres = p.clave(semilla), p.destinatarios
	return c, nil
}

// diccionarioPubSec es el /Encrypt de un documento protegido con certificado. No
// lleva /P: los permisos van dentro de cada sobre.
func (c *cifradorPDF) diccionarioPubSec() pdfDict {
	sobres := make(pdfArray, 0, len(c.sobres))
	for _, s := range c.sobres {
		sobres = append(sobres, pdfString(s))
	}
	return pdfDict{
		"Filter":    pdfName("Adobe.PubSec"),
		"SubFilter": pdfName("adbe.pkcs7.s5"),
		"V":         int64(5),
		"Length":    int64(256),
		"CF": pdfDict{"DefaultCryptFilter": pdfDict{
			"CFM":             pdfName("AESV3"),
			"Length":          int64(256),
			"Recipients":      sobres,
			"EncryptMetadata": true,
		}},
		"StmF": pdfName("DefaultCryptFilter"),
		"StrF": pdfName("DefaultCryptFilter"),
	}
}
