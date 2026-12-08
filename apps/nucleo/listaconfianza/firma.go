// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"
)

// Los fallos de una lista que quien llama puede distinguir.
var (
	// ErrFirma es una lista cuya firma no se pudo comprobar con ninguno de los
	// certificados que valían para ella.
	ErrFirma = errors.New("listaconfianza: la firma de la lista no es de ningún certificado fijado")
	// ErrDTD es un XML con declaración de tipo o de entidades: una lista de verdad no
	// lleva ninguna, y es la puerta de XXE y de la «billion laughs».
	ErrDTD = errors.New("listaconfianza: la lista declara un DTD o entidades")
	// ErrAlgoritmo es una firma con un algoritmo que no se sabe comprobar.
	ErrAlgoritmo = errors.New("listaconfianza: algoritmo de firma no admitido")
)

// metodosAdmitidos son los SignatureMethod que se comprueban. SHA-1 no: ni la Comisión
// ni ningún país firma ya con él, y la biblioteca estándar lo rechaza.
var metodosAdmitidos = map[string]bool{
	dsig.RSASHA256SignatureMethod:   true,
	dsig.RSASHA384SignatureMethod:   true,
	dsig.RSASHA512SignatureMethod:   true,
	dsig.ECDSASHA256SignatureMethod: true,
	dsig.ECDSASHA384SignatureMethod: true,
	dsig.ECDSASHA512SignatureMethod: true,
}

// sinDTD rechaza cualquier `<!…>` que no sea un comentario ni una sección CDATA. El
// lector de Go no expande entidades externas ni las que declare un DTD, pero no
// hace falta llegar a él: una lista nacional no trae nada de eso.
func sinDTD(b []byte) error {
	for {
		i := bytes.Index(b, []byte("<!"))
		if i < 0 {
			return nil
		}
		b = b[i+2:]
		fin := []byte("-->")
		switch {
		case bytes.HasPrefix(b, []byte("--")):
		case bytes.HasPrefix(b, []byte("[CDATA[")):
			fin = []byte("]]>")
		default:
			return ErrDTD
		}
		// Lo de dentro de un comentario o de un CDATA es texto, no marcado.
		j := bytes.Index(b, fin)
		if j < 0 {
			return nil // sin cerrar: el lector lo rechazará
		}
		b = b[j+len(fin):]
	}
}

// firmada es lo que queda de una lista tras comprobar su firma.
type firmada struct {
	// xml es SOLO lo firmado, ya sin la firma: lo único que se lee después.
	xml []byte
	// cert es el certificado con el que cuadró.
	cert *x509.Certificate
	// hora es a la que se juzgó la vigencia del certificado: la de emisión que dice la
	// lista.
	hora time.Time
}

// verificarFirma comprueba la firma XML (envolvente, ETSI TS 119 612 §5.7) de una lista
// con alguno de los certificados dados, a la hora de emisión que dice la propia lista
// (los certificados de firma de una lista caducan antes que las listas que firmaron), y
// devuelve lo firmado. Una lista emitida después de `limite` no se acepta.
func verificarFirma(datos []byte, certs []*x509.Certificate, limite time.Time) (*firmada, error) {
	if err := sinDTD(datos); err != nil {
		return nil, err
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(datos); err != nil {
		return nil, fmt.Errorf("listaconfianza: XML ilegible: %w", err)
	}
	raiz := doc.Root()
	if raiz == nil || raiz.Tag != "TrustServiceStatusList" || raiz.NamespaceURI() != nsTSL {
		return nil, errors.New("listaconfianza: no es una lista de confianza (TS 119 612)")
	}
	firma, err := unicaFirma(raiz)
	if err != nil {
		return nil, err
	}
	if m := metodoDe(firma); !metodosAdmitidos[m] {
		return nil, fmt.Errorf("%w: %q", ErrAlgoritmo, m)
	}
	hora, err := emisionDeclarada(raiz)
	if err != nil {
		return nil, err
	}
	if hora.After(limite) {
		return nil, fmt.Errorf("listaconfianza: la lista dice emitirse el %s, en el futuro", hora.Format(time.DateOnly))
	}
	var ultimo error
	for _, c := range certs {
		copia := raiz.Copy()
		if err := prepararFirma(copia, c); err != nil {
			ultimo = err
			continue
		}
		ctx := dsig.NewDefaultValidationContext(&dsig.MemoryX509CertificateStore{Roots: []*x509.Certificate{c}})
		ctx.IdAttribute = "Id"
		ctx.Clock = dsig.NewFakeClockAt(hora)
		hecho, err := ctx.Validate(copia)
		if err != nil {
			ultimo = err
			continue
		}
		salida := etree.NewDocument()
		salida.SetRoot(hecho)
		b, err := salida.WriteToBytes()
		if err != nil {
			return nil, err
		}
		return &firmada{xml: b, cert: c, hora: hora}, nil
	}
	if ultimo == nil {
		ultimo = errors.New("no hay certificados con los que comprobarla")
	}
	return nil, fmt.Errorf("%w: %w", ErrFirma, ultimo)
}

// unicaFirma es la ds:Signature de la lista: tiene que haber exactamente una en todo
// el documento, y como hija de la raíz. Así no hay dudas de cuál se comprueba.
func unicaFirma(raiz *etree.Element) (*etree.Element, error) {
	var firma *etree.Element
	n := 0
	pila := []*etree.Element{raiz}
	for len(pila) > 0 {
		e := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		for _, h := range e.ChildElements() {
			if h.Tag == dsig.SignatureTag && h.NamespaceURI() == dsig.Namespace {
				n++
				if e == raiz {
					firma = h
				}
				continue
			}
			pila = append(pila, h)
		}
	}
	if n != 1 || firma == nil {
		return nil, fmt.Errorf("listaconfianza: la lista lleva %d firmas y tiene que llevar una, en la raíz", n)
	}
	return firma, nil
}

func metodoDe(firma *etree.Element) string {
	for _, si := range firma.ChildElements() {
		if si.Tag != dsig.SignedInfoTag {
			continue
		}
		for _, m := range si.ChildElements() {
			if m.Tag == dsig.SignatureMethodTag {
				return m.SelectAttrValue(dsig.AlgorithmAttr, "")
			}
		}
	}
	return ""
}

// emisionDeclarada es la ListIssueDateTime de la lista SIN verificar: solo decide a qué
// hora se mira la vigencia del certificado; quien llama comprueba después que lo
// firmado dice lo mismo.
func emisionDeclarada(raiz *etree.Element) (time.Time, error) {
	for _, e := range raiz.ChildElements() {
		if e.Tag != "SchemeInformation" {
			continue
		}
		for _, h := range e.ChildElements() {
			if h.Tag == "ListIssueDateTime" {
				return fecha(h.Text())
			}
		}
	}
	return time.Time{}, errors.New("listaconfianza: la lista no dice cuándo se emitió")
}

// prepararFirma deja la firma de `raiz` lista para comprobarla con `c`:
//
//   - quita su KeyInfo: el certificado lo pone quien comprueba, no el documento, y así
//     solo cuenta la clave de un certificado fijado (un KeyInfo con otro certificado,
//     o con solo el nombre, no estorba);
//   - pasa una firma ECDSA de r‖s (lo que manda XML-DSig) al DER que espera la
//     biblioteca estándar. SignatureValue no lo cubre ningún resumen, así que
//     cambiarle la forma no toca nada de lo firmado.
func prepararFirma(raiz *etree.Element, c *x509.Certificate) error {
	var firma *etree.Element
	for _, h := range raiz.ChildElements() {
		if h.Tag == dsig.SignatureTag && h.NamespaceURI() == dsig.Namespace {
			firma = h
		}
	}
	if firma == nil {
		return errors.New("listaconfianza: la lista no está firmada")
	}
	for _, h := range firma.ChildElements() {
		if h.Tag == dsig.KeyInfoTag {
			firma.RemoveChild(h)
		}
	}
	pub, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil
	}
	for _, h := range firma.ChildElements() {
		if h.Tag != dsig.SignatureValueTag {
			continue
		}
		crudo, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(h.Text()), ""))
		if err != nil {
			return errors.New("listaconfianza: SignatureValue ilegible")
		}
		n := (pub.Curve.Params().BitSize + 7) / 8
		if len(crudo) != 2*n {
			return nil // ya viene en DER
		}
		der, err := asn1.Marshal(struct{ R, S *big.Int }{
			new(big.Int).SetBytes(crudo[:n]), new(big.Int).SetBytes(crudo[n:]),
		})
		if err != nil {
			return err
		}
		h.SetText(base64.StdEncoding.EncodeToString(der))
	}
	return nil
}

// fecha lee un xsd:dateTime. Las listas lo dan en UTC con «Z»; algunas, sin zona.
func fecha(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, f := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(f, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("listaconfianza: fecha ilegible %q", s)
}
