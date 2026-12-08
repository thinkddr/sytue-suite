// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package listaconfianza lee la LISTA DE CONFIANZA DE LA UE (eIDAS): la lista de las
// listas que publica la Comisión (LOTL) y, desde ella, la lista nacional de cada país
// (TSL, ETSI TS 119 612), para contestar una sola pregunta: «este certificado de
// emisor ¿era un servicio cualificado vigente en la fecha T?».
//
// Es lo que hacen Acrobat y Foxit para decir que una firma es de alguien de fuera de la
// casa sin que nadie haya configurado sus raíces a mano (ADR 0094).
//
// # De quién se fía
//
// De NADIE que no se haya fijado antes. La LOTL se acepta solo si su firma XML la hizo
// uno de los certificados que el despliegue fija ([Opciones.Anclas]: los que publica el
// Diario Oficial de la UE), directamente o a través de las LOTL «pivote» que la propia
// lista enlaza cuando la Comisión cambia de certificados (Decisión de Ejecución (UE)
// 2015/1505, art. 4). Cada lista nacional se acepta solo si la firma uno de los
// certificados que la LOTL, YA VERIFICADA, declara para ese país. Una lista nacional
// mal firmada deja fuera a ese país y a nadie más; una LOTL mal firmada no deja entrar
// nada. Y lo que se lee después es SOLO lo firmado (lo que devuelve la verificación),
// nunca el documento recibido: así una firma buena pegada a un contenido añadido no
// cuela nada.
//
// # Lo que NO hace
//
//   - No sale a la red cuando se le pregunta: [Instantanea] es una copia ya verificada
//     en memoria, y [Almacen] la renueva aparte. Sin copia, quien pregunta recibe nil y
//     se comporta como si la lista no existiera.
//   - No sigue más servicios que los de firma (CA/QC) y los de sellado de tiempo
//     (TSA/QTST). Una identidad de servicio que solo da su clave (X509SKI) o su nombre,
//     sin certificado, no sirve para construir una cadena y se ignora.
//   - Las firmas XML que se saben comprobar son RSA PKCS#1 v1.5 y ECDSA (P-256, P-384,
//     P-521) con SHA-256 o superior. Una lista nacional firmada con RSASSA-PSS o con una
//     curva Brainpool se queda fuera, con su motivo en [Pais.Error].
package listaconfianza

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/brainpool"
)

// URLDeLaUE es donde publica la Comisión la lista de las listas: la misma dirección
// desde el principio de eIDAS (Decisión de Ejecución (UE) 2015/1505, art. 4).
const URLDeLaUE = "https://ec.europa.eu/tools/lotl/eu-lotl.xml"

// Uso es para qué se busca un servicio de la lista.
type Uso int

const (
	// Firma son los servicios que emiten certificados cualificados (CA/QC): los de las
	// firmas y los sellos electrónicos.
	Firma Uso = iota
	// Sello son los de sellado de tiempo cualificado (TSA/QTST).
	Sello
)

// Tipos de servicio (ETSI TS 119 612, 5.5.1) que se guardan.
const (
	tipoCAQC = "http://uri.etsi.org/TrstSvc/Svctype/CA/QC"
	tipoQTST = "http://uri.etsi.org/TrstSvc/Svctype/TSA/QTST"
)

func tipoDe(u Uso) string {
	if u == Sello {
		return tipoQTST
	}
	return tipoCAQC
}

// estadosVigentes son los estados en los que un servicio es cualificado. «granted» es
// el de eIDAS; los otros tres, los de la Directiva 1999/93/CE para lo anterior al 1 de
// julio de 2016, que la guía de validación (ETSI TS 119 615) trata como equivalentes.
// Todo lo demás —withdrawn, deprecated, supervisionrevoked…— no lo es.
var estadosVigentes = map[string]bool{
	"http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/granted":                true,
	"http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/undersupervision":       true,
	"http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/supervisionincessation": true,
	"http://uri.etsi.org/TrstSvc/TrustedList/Svcstatus/accredited":             true,
}

// Pais es lo que pasó con la lista nacional de un país en esta copia.
type Pais struct {
	Codigo string `json:"codigo"`
	URL    string `json:"url"`
	// Obtenida es cuándo se bajó la copia que se usa; DeCache, que no fue ahora (no se
	// llegó a la red, o lo que llegó no pasó la verificación y vale la última buena).
	Obtenida time.Time `json:"obtenida,omitzero"`
	DeCache  bool      `json:"de_cache,omitempty"`
	// Emitida y Siguiente son las de la propia lista (ListIssueDateTime, NextUpdate).
	Emitida   time.Time `json:"emitida,omitzero"`
	Siguiente time.Time `json:"siguiente,omitzero"`
	// Servicios es cuántos servicios de firma y de sellado trae.
	Servicios int `json:"servicios"`
	// Error dice por qué el país se quedó fuera; vacío = cargado.
	Error string `json:"error,omitempty"`
}

// Instantanea es una copia ya verificada de la lista: inmutable, se puede leer desde
// varias peticiones a la vez.
type Instantanea struct {
	// Obtenida es cuándo se bajó la LOTL de esta copia; con DeCache, la de la última
	// vez que se pudo, porque esta vez no se llegó a la red.
	Obtenida time.Time
	DeCache  bool
	// Emitida y Siguiente son las de la LOTL.
	Emitida, Siguiente time.Time
	// Paises, en el orden de la LOTL.
	Paises []Pais

	servicios []*Servicio
	raices    [2]*x509.CertPool
	porCert   map[string][]*Servicio
}

// Caducada dice si la LOTL de esta copia ya debía haberse renovado a la hora dada.
func (i *Instantanea) Caducada(ahora time.Time) bool {
	return i != nil && !i.Siguiente.IsZero() && ahora.After(i.Siguiente)
}

// Servicios es cuántos servicios de firma y de sellado reúne la copia.
func (i *Instantanea) Servicios() int {
	if i == nil {
		return 0
	}
	return len(i.servicios)
}

// Servicio es un servicio de un prestador en la lista de su país, con su historia.
type Servicio struct {
	Pais, Prestador, Nombre string

	certs     []*x509.Certificate
	historial []instancia // ordenado por desde, de antes a después
	lista     *Pais
}

// instancia es un tramo de la historia de un servicio: qué era y en qué estado estaba
// desde una fecha (ServiceInformation y cada ServiceHistoryInstance).
type instancia struct {
	tipo, estado   string
	desde          time.Time
	calificaciones []calificacion
}

// en es el tramo vigente a la hora t, o nil si t es anterior a toda su historia.
func (s *Servicio) en(t time.Time) *instancia {
	var out *instancia
	for i := range s.historial {
		if s.historial[i].desde.After(t) {
			break
		}
		out = &s.historial[i]
	}
	return out
}

// vigenteEn es el tramo de la historia a la hora t si entonces el servicio era del
// tipo pedido y cualificado; nil si no.
func (s *Servicio) vigenteEn(t time.Time, tipo string) *instancia {
	if in := s.en(t); in != nil && in.tipo == tipo && estadosVigentes[in.estado] {
		return in
	}
	return nil
}

func (s *Servicio) tieneTipo(tipo string) bool {
	return slices.ContainsFunc(s.historial, func(in instancia) bool { return in.tipo == tipo })
}

// Segun es lo que la lista dice de una propiedad del certificado: nada —vale lo que
// el certificado declare de sí mismo—, que sí o que no.
type Segun int8

// Lo que puede decir la lista.
const (
	SegunCertificado Segun = iota
	SegunSi
	SegunNo
)

// Sobre aplica lo que dice la lista a lo que declara el certificado.
func (s Segun) Sobre(declarado bool) bool {
	switch s {
	case SegunSi:
		return true
	case SegunNo:
		return false
	case SegunCertificado:
	}
	return declarado
}

// Respaldo es el servicio de la lista que respalda una cadena.
type Respaldo struct {
	Pais, Prestador, Servicio string
	// Obtenida es de cuándo es la copia de la lista nacional que lo dice; Caducada, que
	// esa lista ya debía haberse renovado a la hora de preguntar.
	Obtenida time.Time
	Caducada bool
	// Cualificado y Dispositivo son lo que los calificadores del servicio dicen del
	// certificado (QCStatement/NotQualified y QCWithQSCD/QCNoQSCD…). Quien pregunta los
	// combina con lo que declara el propio certificado ([Segun.Sobre]). Solo los da un
	// servicio de firma: en un sello de tiempo no significan nada.
	Cualificado, Dispositivo Segun
	// EnEmision: el servicio también era cualificado cuando se emitió el certificado.
	// Una firma cualificada lo necesita: un certificado emitido antes de que la
	// autoridad fuera cualificada no lo es aunque después ella lo sea.
	EnEmision bool
}

// Consulta es lo que se pregunta a la lista.
type Consulta struct {
	Hoja        *x509.Certificate
	Intermedios []*x509.Certificate
	Uso         Uso
	// HoraCadena es a la que se construye la cadena: dentro de la vida de la hoja, para
	// no confundir «no es de confianza» con «estaba caducado», que se juzga aparte.
	HoraCadena time.Time
	// Hora es la de referencia: la del sello de tiempo de confianza, o la de ahora. El
	// servicio tenía que estar vigente ENTONCES.
	Hora time.Time
	// Usos son los usos extendidos que se exigen a la cadena; vacío, cualquiera.
	Usos []x509.ExtKeyUsage
	// Ahora es para decir si la copia está caducada.
	Ahora time.Time
}

// Respaldar busca una cadena desde la hoja hasta el certificado de un servicio de la
// lista del uso pedido que estuviera vigente a la hora de referencia. Devuelve el
// servicio y la cadena, o nil si no hay ninguno.
//
// Vale cualquier certificado de la cadena: lo normal es que la lista dé la raíz o la
// CA emisora de un prestador; un sello de tiempo cualificado suele dar el certificado
// de la propia unidad de sellado, que entonces es la hoja.
func (i *Instantanea) Respaldar(q Consulta) (*Respaldo, []*x509.Certificate) {
	if i == nil || q.Hoja == nil || (q.Uso != Firma && q.Uso != Sello) || i.raices[q.Uso] == nil {
		return nil, nil
	}
	intermedios := x509.NewCertPool()
	for _, c := range q.Intermedios {
		if c != nil && !c.Equal(q.Hoja) {
			intermedios.AddCert(c)
		}
	}
	usos := q.Usos
	if len(usos) == 0 {
		usos = []x509.ExtKeyUsage{x509.ExtKeyUsageAny}
	}
	cadenas, err := q.Hoja.Verify(x509.VerifyOptions{
		Roots: i.raices[q.Uso], Intermediates: intermedios, CurrentTime: q.HoraCadena, KeyUsages: usos,
	})
	if err != nil {
		return nil, nil
	}
	var mejor *Respaldo
	var cadenaMejor []*x509.Certificate
	puntos := -1
	for _, cadena := range cadenas {
		for _, c := range cadena {
			for _, s := range i.porCert[claveDe(c)] {
				r := s.respalda(q)
				if r == nil {
					continue
				}
				if p := r.puntos(); p > puntos {
					mejor, cadenaMejor, puntos = r, cadena, p
				}
			}
		}
	}
	return mejor, cadenaMejor
}

// respalda es lo que el servicio dice de la consulta, o nil si a la hora de referencia
// no era un servicio cualificado del uso pedido.
func (s *Servicio) respalda(q Consulta) *Respaldo {
	tipo := tipoDe(q.Uso)
	in := s.vigenteEn(q.Hora, tipo)
	if in == nil {
		return nil
	}
	r := &Respaldo{
		Pais: s.Pais, Prestador: s.Prestador, Servicio: s.Nombre,
		EnEmision: s.vigenteEn(q.Hoja.NotBefore, tipo) != nil,
	}
	if q.Uso == Firma {
		r.Cualificado, r.Dispositivo = in.ajustes(q.Hoja)
	}
	if s.lista != nil {
		r.Obtenida = s.lista.Obtenida
		r.Caducada = !s.lista.Siguiente.IsZero() && q.Ahora.After(s.lista.Siguiente)
	}
	return r
}

// puntos ordena los respaldos cuando hay varios: el que más dice —cualificado en la
// emisión, y que no niegue ser cualificado ni el dispositivo— antes que lo que solo
// es de confianza.
func (r *Respaldo) puntos() int {
	p := 0
	if r.EnEmision {
		p++
	}
	if r.Cualificado != SegunNo && r.Dispositivo != SegunNo {
		p += 2
	}
	return p
}

// AnclasPEM lee de un PEM los certificados con los que la Comisión firma la LOTL (los
// que publica el Diario Oficial). Un bloque que no sea un certificado, o ninguno, es
// un error: una configuración a medias no puede dejar la lista sin comprobar.
func AnclasPEM(b []byte) ([]*x509.Certificate, error) {
	var out []*x509.Certificate
	for {
		var bloque *pem.Block
		bloque, b = pem.Decode(b)
		if bloque == nil {
			break
		}
		if bloque.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("listaconfianza: un bloque PEM %q donde se esperaba un certificado", bloque.Type)
		}
		c, err := brainpool.ParseCertificate(bloque.Bytes)
		if err != nil {
			return nil, fmt.Errorf("listaconfianza: un ancla ilegible: %w", err)
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, errors.New("listaconfianza: el PEM no trae ningún certificado")
	}
	return out, nil
}

// claveDe identifica un certificado de servicio por su nombre y su clave: una CA que
// se vuelve a emitir con la misma clave es el mismo servicio.
func claveDe(c *x509.Certificate) string {
	return string(c.RawSubject) + "\x00" + string(c.RawSubjectPublicKeyInfo)
}

// nuevaInstantanea indexa los servicios de los países cargados.
func nuevaInstantanea(servicios []*Servicio) *Instantanea {
	i := &Instantanea{servicios: servicios, porCert: map[string][]*Servicio{}}
	vistos := [2]map[string]bool{{}, {}}
	for _, s := range servicios {
		slices.SortStableFunc(s.historial, func(a, b instancia) int { return a.desde.Compare(b.desde) })
		for _, c := range s.certs {
			k := claveDe(c)
			i.porCert[k] = append(i.porCert[k], s)
			for _, u := range []Uso{Firma, Sello} {
				if !s.tieneTipo(tipoDe(u)) || vistos[u][string(c.Raw)] {
					continue
				}
				if i.raices[u] == nil {
					i.raices[u] = x509.NewCertPool()
				}
				i.raices[u].AddCert(c)
				vistos[u][string(c.Raw)] = true
			}
		}
	}
	return i
}
