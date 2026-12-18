// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"crypto/x509"
	"encoding/asn1"
	"slices"
	"strconv"
	"strings"
)

// Calificadores (ETSI TS 119 612, 5.5.9.2) que cambian lo que se dice de un
// certificado. Los demás (para persona jurídica, para firma o para sello…) no cambian
// si es cualificado ni su dispositivo.
const (
	baseCalificador  = "http://uri.etsi.org/TrstSvc/TrustedList/SvcInfoExt/"
	calQCStatement   = baseCalificador + "QCStatement"
	calNotQualified  = baseCalificador + "NotQualified"
	calQCWithSSCD    = baseCalificador + "QCWithSSCD"
	calQCNoSSCD      = baseCalificador + "QCNoSSCD"
	calQCWithQSCD    = baseCalificador + "QCWithQSCD"
	calQCNoQSCD      = baseCalificador + "QCNoQSCD"
	calQSCDPorCuenta = baseCalificador + "QCQSCDManagedOnBehalf"
	calQCForWSA      = baseCalificador + "QCForWSA"
)

// maxProfundidad es hasta dónde se siguen los CriteriaList anidados. Más hondo no hay
// ninguna lista real; lo que pase de aquí se da por desconocido.
const maxProfundidad = 8

// calificacion es un QualificationElement: unos calificadores que valen para los
// certificados que cumplan unos criterios.
type calificacion struct {
	calificadores []string
	criterios     criterios
}

// criterios es un CriteriaList: cada uso de clave y cada conjunto de políticas es un
// criterio, igual que cada lista anidada; `afirma` dice cuántos tienen que cumplirse.
type criterios struct {
	afirma    string
	usos      []map[string]bool
	politicas [][]asn1.ObjectIdentifier
	anidados  []criterios
	// otros: trae criterios que no se saben evaluar (otherCriteriaList, o una
	// política ilegible); el resultado puede ser «no se sabe».
	otros bool
}

func calificacionesDe(ext []extensionXML) []calificacion {
	var out []calificacion
	for _, e := range ext {
		for _, q := range e.Calificaciones {
			c := calificacion{criterios: criteriosDe(q.Criterios, 0)}
			for _, k := range q.Calificadores {
				c.calificadores = append(c.calificadores, strings.TrimSpace(k.URI))
			}
			out = append(out, c)
		}
	}
	return out
}

func criteriosDe(x criteriosXML, prof int) criterios {
	c := criterios{afirma: strings.TrimSpace(x.Afirma), otros: len(x.Otros) > 0}
	if prof >= maxProfundidad {
		c.otros = true
		return c
	}
	for _, u := range x.UsosClave {
		bits := map[string]bool{}
		for _, b := range u.Bits {
			bits[strings.TrimSpace(b.Nombre)] = strings.TrimSpace(b.Valor) == "true"
		}
		c.usos = append(c.usos, bits)
	}
	for _, p := range x.Politicas {
		var oids []asn1.ObjectIdentifier
		for _, id := range p.IDs {
			oid, ok := oidDe(id)
			if !ok {
				c.otros = true
				continue
			}
			oids = append(oids, oid)
		}
		if len(oids) > 0 {
			c.politicas = append(c.politicas, oids)
		}
	}
	for _, a := range x.Anidados {
		c.anidados = append(c.anidados, criteriosDe(a, prof+1))
	}
	return c
}

// oidDe lee un identificador de política: «urn:oid:1.2.3» o «1.2.3».
func oidDe(s string) (asn1.ObjectIdentifier, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "urn:oid:")
	partes := strings.Split(s, ".")
	if len(partes) < 2 {
		return nil, false
	}
	oid := make(asn1.ObjectIdentifier, 0, len(partes))
	for _, p := range partes {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		oid = append(oid, n)
	}
	return oid, true
}

// tri es la lógica de tres valores de los criterios.
type tri int8

const (
	triNo tri = iota
	triSi
	triNoSe
)

// cumple evalúa los criterios contra el certificado.
func (c criterios) cumple(cert *x509.Certificate) tri {
	var res []tri
	for _, u := range c.usos {
		res = append(res, deBool(cumpleUsos(cert, u)))
	}
	for _, p := range c.politicas {
		res = append(res, deBool(tienePoliticas(cert, p)))
	}
	for _, a := range c.anidados {
		res = append(res, a.cumple(cert))
	}
	if c.otros {
		res = append(res, triNoSe)
	}
	si, no, nose := 0, 0, 0
	for _, r := range res {
		switch r {
		case triSi:
			si++
		case triNo:
			no++
		case triNoSe:
			nose++
		}
	}
	switch c.afirma {
	case "atLeastOne":
		switch {
		case si > 0:
			return triSi
		case nose > 0:
			return triNoSe
		}
		return triNo
	case "none":
		switch {
		case si > 0:
			return triNo
		case nose > 0:
			return triNoSe
		}
		return triSi
	case "all":
		switch {
		case no > 0:
			return triNo
		case nose > 0 || len(res) == 0:
			// Una lista vacía no dice nada de ningún certificado.
			return triNoSe
		}
		return triSi
	}
	return triNoSe
}

func deBool(b bool) tri {
	if b {
		return triSi
	}
	return triNo
}

// bitsDeUso son los nombres de KeyUsageBit (TS 119 612, 5.5.9.2.2.2).
var bitsDeUso = map[string]x509.KeyUsage{
	"digitalSignature": x509.KeyUsageDigitalSignature,
	"nonRepudiation":   x509.KeyUsageContentCommitment,
	"keyEncipherment":  x509.KeyUsageKeyEncipherment,
	"dataEncipherment": x509.KeyUsageDataEncipherment,
	"keyAgreement":     x509.KeyUsageKeyAgreement,
	"keyCertSign":      x509.KeyUsageCertSign,
	"crlSign":          x509.KeyUsageCRLSign,
	"encipherOnly":     x509.KeyUsageEncipherOnly,
	"decipherOnly":     x509.KeyUsageDecipherOnly,
}

func cumpleUsos(cert *x509.Certificate, bits map[string]bool) bool {
	for nombre, quiere := range bits {
		ku, ok := bitsDeUso[nombre]
		if !ok {
			return false
		}
		if (cert.KeyUsage&ku != 0) != quiere {
			return false
		}
	}
	return true
}

func tienePoliticas(cert *x509.Certificate, oids []asn1.ObjectIdentifier) bool {
	for _, quiere := range oids {
		if !slices.ContainsFunc(cert.Policies, func(p x509.OID) bool { return p.EqualASN1OID(quiere) }) {
			return false
		}
	}
	return true
}

// ajustes es lo que los calificadores de este tramo dicen de la hoja: si es
// cualificado y si su clave está en un dispositivo cualificado. Lo que rebaja (no es
// cualificado, sin dispositivo) gana a lo que sube, y vale también cuando no se sabe
// si los criterios se cumplen: ante la duda, no se sube nada.
func (in *instancia) ajustes(hoja *x509.Certificate) (cualificado, dispositivo Segun) {
	for _, q := range in.calificaciones {
		r := q.criterios.cumple(hoja)
		if r == triNo {
			continue
		}
		for _, k := range q.calificadores {
			switch k {
			case calNotQualified, calQCForWSA:
				cualificado = SegunNo
			case calQCNoSSCD, calQCNoQSCD:
				dispositivo = SegunNo
			case calQCStatement:
				if r == triSi && cualificado != SegunNo {
					cualificado = SegunSi
				}
			case calQCWithSSCD, calQCWithQSCD, calQSCDPorCuenta:
				if r == triSi && dispositivo != SegunNo {
					dispositivo = SegunSi
				}
			}
		}
	}
	return cualificado, dispositivo
}
