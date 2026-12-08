// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/brainpool"
)

// Espacios de nombres y valores fijos de ETSI TS 119 612.
const (
	nsTSL = "http://uri.etsi.org/02231/v2#"
	// tipoLOTL y reglasLOTL marcan, en la LOTL, el puntero a sí misma: el que trae los
	// certificados con los que se firma la propia lista.
	tipoLOTL   = "http://uri.etsi.org/TrstSvc/TrustedList/TSLType/EUlistofthelists"
	reglasLOTL = "http://uri.etsi.org/TrstSvc/TrustedList/schemerules/EUlistofthelists"
	// mimeTSL es el de una lista en XML; la LOTL apunta también al PDF de cada país.
	mimeTSL = "application/vnd.etsi.tsl+xml"
)

// Los campos se buscan por su nombre local: la norma fija el espacio de nombres de cada
// uno, pero el de las extensiones ha cambiado entre versiones y lo que se lee ya está
// firmado por quien debe.
type tslXML struct {
	XMLName     xml.Name       `xml:"TrustServiceStatusList"`
	Esquema     esquemaXML     `xml:"SchemeInformation"`
	Prestadores []prestadorXML `xml:"TrustServiceProviderList>TrustServiceProvider"`
}

type esquemaXML struct {
	Tipo       string       `xml:"TSLType"`
	Territorio string       `xml:"SchemeTerritory"`
	URIs       []string     `xml:"SchemeInformationURI>URI"`
	Punteros   []punteroXML `xml:"PointersToOtherTSL>OtherTSLPointer"`
	Emitida    string       `xml:"ListIssueDateTime"`
	Siguiente  string       `xml:"NextUpdate>dateTime"`
}

type punteroXML struct {
	Certs     []string      `xml:"ServiceDigitalIdentities>ServiceDigitalIdentity>DigitalId>X509Certificate"`
	Ubicacion string        `xml:"TSLLocation"`
	Info      []otraInfoXML `xml:"AdditionalInformation>OtherInformation"`
}

type otraInfoXML struct {
	Tipo       string   `xml:"TSLType"`
	Territorio string   `xml:"SchemeTerritory"`
	Mime       string   `xml:"MimeType"`
	Reglas     []string `xml:"SchemeTypeCommunityRules>URI"`
}

type textoXML struct {
	Lang  string `xml:"lang,attr"`
	Texto string `xml:",chardata"`
}

type prestadorXML struct {
	Nombres   []textoXML    `xml:"TSPInformation>TSPName>Name"`
	Servicios []servicioXML `xml:"TSPServices>TSPService"`
}

type servicioXML struct {
	Info     infoServicioXML   `xml:"ServiceInformation"`
	Historia []infoServicioXML `xml:"ServiceHistory>ServiceHistoryInstance"`
}

type infoServicioXML struct {
	Tipo        string         `xml:"ServiceTypeIdentifier"`
	Nombres     []textoXML     `xml:"ServiceName>Name"`
	Certs       []string       `xml:"ServiceDigitalIdentity>DigitalId>X509Certificate"`
	Estado      string         `xml:"ServiceStatus"`
	Desde       string         `xml:"StatusStartingTime"`
	Extensiones []extensionXML `xml:"ServiceInformationExtensions>Extension"`
}

type extensionXML struct {
	Calificaciones []calificacionXML `xml:"Qualifications>QualificationElement"`
}

type calificacionXML struct {
	Calificadores []struct {
		URI string `xml:"uri,attr"`
	} `xml:"Qualifiers>Qualifier"`
	Criterios criteriosXML `xml:"CriteriaList"`
}

type criteriosXML struct {
	Afirma    string         `xml:"assert,attr"`
	UsosClave []usoClaveXML  `xml:"KeyUsage"`
	Politicas []politicaXML  `xml:"PolicySet"`
	Anidados  []criteriosXML `xml:"CriteriaList"`
	Otros     []struct {
		Interno string `xml:",innerxml"`
	} `xml:"otherCriteriaList"`
}

type usoClaveXML struct {
	Bits []struct {
		Nombre string `xml:"name,attr"`
		Valor  string `xml:",chardata"`
	} `xml:"KeyUsageBit"`
}

type politicaXML struct {
	IDs []string `xml:"PolicyIdentifier>Identifier"`
}

// lista es una lista ya firmada y leída.
type lista struct {
	tipo, territorio   string
	emitida, siguiente time.Time
	uris               []string
	punteros           []puntero
	prestadores        []prestadorXML
}

// puntero es a dónde manda la LOTL para la lista de un territorio, y con qué
// certificados tiene que estar firmada.
type puntero struct {
	territorio, url, tipo, mime string
	reglas                      []string
	certs                       []*x509.Certificate
}

// leerLista lee lo firmado de una lista.
func leerLista(b []byte) (*lista, error) {
	var t tslXML
	if err := xml.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("listaconfianza: lista ilegible: %w", err)
	}
	if t.XMLName.Space != nsTSL {
		return nil, errors.New("listaconfianza: no es una lista de confianza (TS 119 612)")
	}
	l := &lista{
		tipo:        strings.TrimSpace(t.Esquema.Tipo),
		territorio:  strings.ToUpper(strings.TrimSpace(t.Esquema.Territorio)),
		prestadores: t.Prestadores,
	}
	var err error
	if l.emitida, err = fecha(t.Esquema.Emitida); err != nil {
		return nil, err
	}
	if s := strings.TrimSpace(t.Esquema.Siguiente); s != "" {
		if l.siguiente, err = fecha(s); err != nil {
			return nil, err
		}
	}
	for _, u := range t.Esquema.URIs {
		l.uris = append(l.uris, strings.TrimSpace(u))
	}
	for _, p := range t.Esquema.Punteros {
		pt := puntero{url: strings.TrimSpace(p.Ubicacion), certs: certificados(p.Certs)}
		for _, o := range p.Info {
			pt.tipo = primero(pt.tipo, strings.TrimSpace(o.Tipo))
			pt.territorio = primero(pt.territorio, strings.ToUpper(strings.TrimSpace(o.Territorio)))
			pt.mime = primero(pt.mime, strings.TrimSpace(o.Mime))
			for _, r := range o.Reglas {
				pt.reglas = append(pt.reglas, strings.TrimSpace(r))
			}
		}
		l.punteros = append(l.punteros, pt)
	}
	return l, nil
}

func primero(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// esLOTL dice si el puntero es el de la propia lista de las listas.
func (p puntero) esLOTL() bool {
	if p.tipo == tipoLOTL {
		return true
	}
	for _, r := range p.reglas {
		if r == reglasLOTL {
			return true
		}
	}
	return false
}

// esXML dice si el puntero lleva a la lista en XML (y no a su copia en PDF).
func (p puntero) esXML() bool {
	if p.mime != "" {
		return p.mime == mimeTSL
	}
	return !strings.HasSuffix(strings.ToLower(p.url), ".pdf")
}

// certificados lee los X509Certificate en base64 de una identidad. Lo que no se
// sabe leer se salta: un certificado que la biblioteca estándar no entiende tampoco
// valdría para construir una cadena.
func certificados(b64 []string) []*x509.Certificate {
	var out []*x509.Certificate
	for _, s := range b64 {
		der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
		if err != nil {
			continue
		}
		if c, err := brainpool.ParseCertificate(der); err == nil {
			out = append(out, c)
		}
	}
	return out
}

// nombre elige el nombre en inglés, que es el que todas las listas traen, o el primero.
func nombre(ts []textoXML) string {
	for _, t := range ts {
		if strings.EqualFold(t.Lang, "en") {
			return strings.TrimSpace(t.Texto)
		}
	}
	if len(ts) > 0 {
		return strings.TrimSpace(ts[0].Texto)
	}
	return ""
}

// servicios saca de una lista nacional los servicios de firma y de sellado que tienen
// certificado, con su historia.
func (l *lista) servicios(pais *Pais) []*Servicio {
	var out []*Servicio
	for _, p := range l.prestadores {
		prestador := nombre(p.Nombres)
		for _, sx := range p.Servicios {
			if !interesa(sx) {
				continue
			}
			certs := certificados(sx.Info.Certs)
			if len(certs) == 0 {
				continue
			}
			s := &Servicio{
				Pais: l.territorio, Prestador: prestador, Nombre: nombre(sx.Info.Nombres),
				certs: certs, lista: pais,
			}
			for _, ix := range append([]infoServicioXML{sx.Info}, sx.Historia...) {
				desde, err := fecha(ix.Desde)
				if err != nil {
					continue
				}
				s.historial = append(s.historial, instancia{
					tipo: strings.TrimSpace(ix.Tipo), estado: strings.TrimSpace(ix.Estado),
					desde: desde, calificaciones: calificacionesDe(ix.Extensiones),
				})
			}
			if len(s.historial) > 0 {
				out = append(out, s)
			}
		}
	}
	return out
}

// interesa dice si el servicio es, o fue, de firma o de sellado cualificados.
func interesa(sx servicioXML) bool {
	for _, ix := range append([]infoServicioXML{sx.Info}, sx.Historia...) {
		if t := strings.TrimSpace(ix.Tipo); t == tipoCAQC || t == tipoQTST {
			return true
		}
	}
	return false
}
