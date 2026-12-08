// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package listaprueba fabrica listas de confianza de la UE de mentira, FIRMADAS de
// verdad con claves que se generan en la prueba, y las sirve por HTTPS desde el propio
// proceso: la LOTL, las listas nacionales y los pivotes, con la misma forma que las de
// la Comisión (ETSI TS 119 612, firma XML envolvente con exc-c14n y, en ECDSA, el
// r‖s de XML-DSig). Así se prueba la lista sin salir a la red.
//
// Solo lo importan pruebas.
package listaprueba

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"
)

// Los valores de la norma que usan las listas de prueba.
const (
	TipoCAQC  = "http://uri.etsi.org/TrstSvc/Svctype/CA/QC"
	TipoQTST  = "http://uri.etsi.org/TrstSvc/Svctype/TSA/QTST"
	Concedido = "http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/granted"
	Retirado  = "http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/withdrawn"

	TipoLOTL     = "http://uri.etsi.org/TrstSvc/TrustedList/TSLType/EUlistofthelists"
	TipoNacional = "http://uri.etsi.org/TrstSvc/TrustedList/TSLType/EUgeneric"

	Calificador   = "http://uri.etsi.org/TrstSvc/TrustedList/SvcInfoExt/"
	QCStatement   = Calificador + "QCStatement"
	NotQualified  = Calificador + "NotQualified"
	QCWithQSCD    = Calificador + "QCWithQSCD"
	QCNoQSCD      = Calificador + "QCNoQSCD"
	QCForESig     = Calificador + "QCForESig"
	DiarioOficial = "https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=uriserv:OJ.C_.2019.276.01.0001.01.ENG"
)

// Desde y Hasta son la vida de los certificados de prueba.
var (
	Desde = time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	Hasta = time.Date(2045, 1, 1, 0, 0, 0, 0, time.UTC)
)

// Clave es una clave con su certificado de CA autofirmado.
type Clave struct {
	Priv crypto.Signer
	Cert *x509.Certificate
}

var serie = struct {
	sync.Mutex
	n int64
}{n: 1000}

func siguienteSerie() *big.Int {
	serie.Lock()
	defer serie.Unlock()
	serie.n++
	return big.NewInt(serie.n)
}

// NuevaClave es una clave ECDSA P-256 con un certificado de CA autofirmado.
func NuevaClave(t testing.TB, nombre string) *Clave {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return autofirmar(t, nombre, priv)
}

// NuevaClaveRSA es lo mismo con RSA de 2048 bits.
func NuevaClaveRSA(t testing.TB, nombre string) *Clave {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return autofirmar(t, nombre, priv)
}

func autofirmar(t testing.TB, nombre string, priv crypto.Signer) *Clave {
	t.Helper()
	p := &x509.Certificate{
		SerialNumber: siguienteSerie(), Subject: pkix.Name{CommonName: nombre, Organization: []string{nombre}},
		NotBefore: Desde, NotAfter: Hasta, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, p, p, priv.Public(), priv)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &Clave{Priv: priv, Cert: c}
}

// Emitir firma con la CA un certificado hecho de la plantilla (la serie, la clave y,
// si faltan, las fechas las pone ella) y devuelve el certificado y su clave.
func (k *Clave) Emitir(t testing.TB, p *x509.Certificate) (*x509.Certificate, crypto.Signer) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p.SerialNumber = siguienteSerie()
	if p.NotBefore.IsZero() {
		p.NotBefore = Desde
	}
	if p.NotAfter.IsZero() {
		p.NotAfter = Hasta
	}
	der, err := x509.CreateCertificate(rand.Reader, p, k.Cert, priv.Public(), k.Priv)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c, priv
}

// Tramo es un estado de un servicio desde una fecha: el primero es el de ahora
// (ServiceInformation) y los demás, su historia.
type Tramo struct {
	Tipo, Estado   string
	Desde          time.Time
	Calificaciones []Calificacion
}

// Calificacion son unos calificadores con su CriteriaList, en XML tal cual (sin el
// elemento CriteriaList: solo su contenido) y su `assert`.
type Calificacion struct {
	Calificadores []string
	Afirma        string
	Criterios     string
}

// Servicio de un prestador.
type Servicio struct {
	Prestador, Nombre string
	Certs             []*x509.Certificate
	Tramos            []Tramo
}

// Puntero de una lista a otra.
type Puntero struct {
	Pais, URL string
	Certs     []*x509.Certificate
	// LOTL marca el puntero de la LOTL a sí misma; PDF, el de la copia en PDF.
	LOTL, PDF bool
}

// Lista es una lista de confianza sin firmar.
type Lista struct {
	Tipo, Pais         string
	Emitida, Siguiente time.Time
	URIs               []string
	Punteros           []Puntero
	Servicios          []Servicio
}

// XML es la lista sin firmar.
func (l Lista) XML() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<TrustServiceStatusList xmlns="http://uri.etsi.org/02231/v2#" xmlns:ns2="http://uri.etsi.org/02231/v2/additionaltypes#" xmlns:ns3="http://uri.etsi.org/TrstSvc/SvcInfoExt/eSigDir-1999-93-EC-TrustedList/#" Id="lista-de-prueba" TSLTag="http://uri.etsi.org/19612/TSLTag">`)
	b.WriteString(`<SchemeInformation><TSLVersionIdentifier>6</TSLVersionIdentifier><TSLSequenceNumber>1</TSLSequenceNumber>`)
	fmt.Fprintf(&b, `<TSLType>%s</TSLType><SchemeTerritory>%s</SchemeTerritory>`, esc(l.Tipo), esc(l.Pais))
	if len(l.URIs) > 0 {
		b.WriteString(`<SchemeInformationURI>`)
		for _, u := range l.URIs {
			fmt.Fprintf(&b, `<URI xml:lang="en">%s</URI>`, esc(u))
		}
		b.WriteString(`</SchemeInformationURI>`)
	}
	if len(l.Punteros) > 0 {
		b.WriteString(`<PointersToOtherTSL>`)
		for _, p := range l.Punteros {
			p.escribir(&b)
		}
		b.WriteString(`</PointersToOtherTSL>`)
	}
	fmt.Fprintf(&b, `<ListIssueDateTime>%s</ListIssueDateTime>`, l.Emitida.UTC().Format(time.RFC3339))
	if !l.Siguiente.IsZero() {
		fmt.Fprintf(&b, `<NextUpdate><dateTime>%s</dateTime></NextUpdate>`, l.Siguiente.UTC().Format(time.RFC3339))
	}
	b.WriteString(`</SchemeInformation>`)
	if len(l.Servicios) > 0 {
		b.WriteString(`<TrustServiceProviderList>`)
		for _, s := range l.Servicios {
			s.escribir(&b)
		}
		b.WriteString(`</TrustServiceProviderList>`)
	}
	b.WriteString(`</TrustServiceStatusList>`)
	return b.String()
}

func (p Puntero) escribir(b *strings.Builder) {
	b.WriteString(`<OtherTSLPointer><ServiceDigitalIdentities>`)
	for _, c := range p.Certs {
		fmt.Fprintf(b, `<ServiceDigitalIdentity><DigitalId><X509Certificate>%s</X509Certificate></DigitalId></ServiceDigitalIdentity>`, b64(c))
	}
	fmt.Fprintf(b, `</ServiceDigitalIdentities><TSLLocation>%s</TSLLocation><AdditionalInformation>`, esc(p.URL))
	tipo, mime := TipoNacional, "application/vnd.etsi.tsl+xml"
	if p.LOTL {
		tipo = TipoLOTL
	}
	if p.PDF {
		mime = "application/pdf"
	}
	fmt.Fprintf(b, `<OtherInformation><TSLType>%s</TSLType></OtherInformation>`, tipo)
	fmt.Fprintf(b, `<OtherInformation><SchemeTerritory>%s</SchemeTerritory></OtherInformation>`, esc(p.Pais))
	fmt.Fprintf(b, `<OtherInformation><ns2:MimeType>%s</ns2:MimeType></OtherInformation>`, mime)
	b.WriteString(`</AdditionalInformation></OtherTSLPointer>`)
}

// escribir pone el servicio con su prestador: el primer tramo es ServiceInformation y
// los demás, ServiceHistory.
func (s Servicio) escribir(b *strings.Builder) {
	fmt.Fprintf(b, `<TrustServiceProvider><TSPInformation><TSPName><Name xml:lang="en">%s</Name></TSPName></TSPInformation><TSPServices><TSPService>`, esc(s.Prestador))
	for n, tr := range s.Tramos {
		etiqueta := "ServiceHistoryInstance"
		switch n {
		case 0:
			etiqueta = "ServiceInformation"
		case 1:
			b.WriteString(`<ServiceHistory>`)
		}
		b.WriteString("<" + etiqueta + ">")
		s.escribirTramo(b, tr)
		b.WriteString("</" + etiqueta + ">")
	}
	if len(s.Tramos) > 1 {
		b.WriteString(`</ServiceHistory>`)
	}
	b.WriteString(`</TSPService></TSPServices></TrustServiceProvider>`)
}

func (s Servicio) escribirTramo(b *strings.Builder, tr Tramo) {
	fmt.Fprintf(b, `<ServiceTypeIdentifier>%s</ServiceTypeIdentifier><ServiceName><Name xml:lang="en">%s</Name></ServiceName><ServiceDigitalIdentity>`, esc(tr.Tipo), esc(s.Nombre))
	for _, c := range s.Certs {
		fmt.Fprintf(b, `<DigitalId><X509Certificate>%s</X509Certificate></DigitalId>`, b64(c))
	}
	fmt.Fprintf(b, `</ServiceDigitalIdentity><ServiceStatus>%s</ServiceStatus><StatusStartingTime>%s</StatusStartingTime>`, esc(tr.Estado), tr.Desde.UTC().Format(time.RFC3339))
	if len(tr.Calificaciones) == 0 {
		return
	}
	b.WriteString(`<ServiceInformationExtensions><Extension Critical="true"><ns3:Qualifications>`)
	for _, q := range tr.Calificaciones {
		b.WriteString(`<ns3:QualificationElement><ns3:Qualifiers>`)
		for _, k := range q.Calificadores {
			fmt.Fprintf(b, `<ns3:Qualifier uri="%s"/>`, esc(k))
		}
		afirma := q.Afirma
		if afirma == "" {
			afirma = "all"
		}
		fmt.Fprintf(b, `</ns3:Qualifiers><ns3:CriteriaList assert="%s">%s</ns3:CriteriaList></ns3:QualificationElement>`, afirma, q.Criterios)
	}
	b.WriteString(`</ns3:Qualifications></Extension></ServiceInformationExtensions>`)
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func b64(c *x509.Certificate) string { return base64.StdEncoding.EncodeToString(c.Raw) }

// Firmar firma la lista como la Comisión: firma envolvente sobre la raíz (por su Id),
// exc-c14n, SHA-256, el certificado en KeyInfo y, con ECDSA, el valor en r‖s.
func Firmar(t testing.TB, l Lista, k *Clave) []byte {
	t.Helper()
	return FirmarXML(t, l.XML(), k)
}

// FirmarXML es [Firmar] para un XML ya escrito.
func FirmarXML(t testing.TB, texto string, k *Clave) []byte {
	t.Helper()
	doc := etree.NewDocument()
	if err := doc.ReadFromString(texto); err != nil {
		t.Fatal(err)
	}
	ctx, err := dsig.NewSigningContext(k.Priv, [][]byte{k.Cert.Raw})
	if err != nil {
		t.Fatal(err)
	}
	ctx.IdAttribute = "Id"
	ctx.Canonicalizer = dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("")
	firmada, err := ctx.SignEnveloped(doc.Root())
	if err != nil {
		t.Fatal(err)
	}
	if pub, ok := k.Priv.Public().(*ecdsa.PublicKey); ok {
		aCrudo(t, firmada, (pub.Curve.Params().BitSize+7)/8)
	}
	doc.SetRoot(firmada)
	b, err := doc.WriteToBytes()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// aCrudo pasa el SignatureValue ECDSA de DER (lo que da Go) a r‖s (lo que manda XML-DSig).
func aCrudo(t testing.TB, raiz *etree.Element, n int) {
	t.Helper()
	for _, f := range raiz.ChildElements() {
		if f.Tag != "Signature" {
			continue
		}
		for _, v := range f.ChildElements() {
			if v.Tag != "SignatureValue" {
				continue
			}
			der, err := base64.StdEncoding.DecodeString(v.Text())
			if err != nil {
				t.Fatal(err)
			}
			var rs struct{ R, S *big.Int }
			if _, err := asn1.Unmarshal(der, &rs); err != nil {
				t.Fatal(err)
			}
			crudo := make([]byte, 2*n)
			rs.R.FillBytes(crudo[:n])
			rs.S.FillBytes(crudo[n:])
			v.SetText(base64.StdEncoding.EncodeToString(crudo))
		}
	}
}

// Servidor sirve por HTTPS lo que se le ponga en cada ruta.
type Servidor struct {
	*httptest.Server
	mu     sync.Mutex
	rutas  map[string][]byte
	piden  map[string]int
	apagao bool
}

// NuevoServidor arranca un servidor TLS que se cierra al acabar la prueba.
func NuevoServidor(t testing.TB) *Servidor {
	t.Helper()
	s := &Servidor{rutas: map[string][]byte{}, piden: map[string]int{}}
	s.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		b, ok := s.rutas[r.URL.Path]
		s.piden[r.URL.Path]++
		apagado := s.apagao
		s.mu.Unlock()
		switch {
		case apagado:
			http.Error(w, "fuera de servicio", http.StatusServiceUnavailable)
		case !ok:
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Type", "application/vnd.etsi.tsl+xml")
			_, _ = w.Write(b)
		}
	}))
	// Los clientes que cuelgan a mitad (los topes de tamaño) no son un fallo del servidor.
	s.Config.ErrorLog = slog.NewLogLogger(slog.NewTextHandler(io.Discard, nil), slog.LevelError)
	s.StartTLS()
	t.Cleanup(s.Close)
	return s
}

// Poner sirve b en la ruta.
func (s *Servidor) Poner(ruta string, b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rutas[ruta] = b
}

// Apagar hace que todo conteste 503 (como un servidor caído) o lo vuelve a encender.
func (s *Servidor) Apagar(si bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apagao = si
}

// Pedidas es cuántas veces se ha pedido la ruta.
func (s *Servidor) Pedidas(ruta string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.piden[ruta]
}

// Dir es la URL completa de una ruta.
func (s *Servidor) Dir(ruta string) string { return s.URL + ruta }

// Pais es la lista nacional de un país para [Publicar].
type Pais struct {
	Codigo    string
	Clave     *Clave
	Servicios []Servicio
	Emitida   time.Time
	Siguiente time.Time
	// FirmarCon, si no es nil, firma la lista con otra clave que la que da la LOTL:
	// una lista mal firmada.
	FirmarCon *Clave
}

// Ruta de la LOTL en el servidor de [Publicar].
const RutaLOTL = "/lotl.xml"

// Publicar pone en el servidor la LOTL, firmada con `lotl`, y la lista de cada país,
// firmada con su clave; devuelve la URL de la LOTL.
func Publicar(t testing.TB, s *Servidor, lotl *Clave, emitida time.Time, paises ...Pais) string {
	t.Helper()
	l := Lista{
		Tipo: TipoLOTL, Pais: "EU", Emitida: emitida, Siguiente: emitida.AddDate(0, 6, 0),
		URIs:     []string{DiarioOficial},
		Punteros: []Puntero{{Pais: "EU", URL: s.Dir(RutaLOTL), Certs: []*x509.Certificate{lotl.Cert}, LOTL: true}},
	}
	for _, p := range paises {
		ruta := "/" + strings.ToLower(p.Codigo) + ".xml"
		l.Punteros = append(l.Punteros,
			Puntero{Pais: p.Codigo, URL: s.Dir(ruta), Certs: []*x509.Certificate{p.Clave.Cert}},
			Puntero{Pais: p.Codigo, URL: s.Dir("/" + strings.ToLower(p.Codigo) + ".pdf"), Certs: []*x509.Certificate{p.Clave.Cert}, PDF: true},
		)
		em := p.Emitida
		if em.IsZero() {
			em = emitida
		}
		sig := p.Siguiente
		if sig.IsZero() {
			sig = em.AddDate(0, 6, 0)
		}
		firma := p.Clave
		if p.FirmarCon != nil {
			firma = p.FirmarCon
		}
		s.Poner(ruta, Firmar(t, Lista{Tipo: TipoNacional, Pais: p.Codigo, Emitida: em, Siguiente: sig, Servicios: p.Servicios}, firma))
	}
	s.Poner(RutaLOTL, Firmar(t, l, lotl))
	return s.Dir(RutaLOTL)
}

// CA es un servicio de firma (CA/QC) concedido desde `desde`, con QCStatement y
// QCWithQSCD para todo lo que emita con no repudio.
func CA(prestador string, cert *x509.Certificate, desde time.Time) Servicio {
	return Servicio{
		Prestador: prestador, Nombre: prestador + " CA", Certs: []*x509.Certificate{cert},
		Tramos: []Tramo{{
			Tipo: TipoCAQC, Estado: Concedido, Desde: desde,
			Calificaciones: []Calificacion{{
				Calificadores: []string{QCStatement, QCWithQSCD},
				Criterios:     `<ns3:KeyUsage><ns3:KeyUsageBit name="nonRepudiation">true</ns3:KeyUsageBit></ns3:KeyUsage>`,
			}},
		}},
	}
}

// TSA es un servicio de sellado de tiempo cualificado concedido desde `desde`.
func TSA(prestador string, cert *x509.Certificate, desde time.Time) Servicio {
	return Servicio{
		Prestador: prestador, Nombre: prestador + " TSA", Certs: []*x509.Certificate{cert},
		Tramos: []Tramo{{Tipo: TipoQTST, Estado: Concedido, Desde: desde}},
	}
}
