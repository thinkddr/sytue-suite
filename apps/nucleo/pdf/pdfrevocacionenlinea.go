// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La revocación EN LÍNEA de un certificado de firma: lo que hacen Acrobat y Foxit
// cuando el PDF no trae dentro con qué decidirla (ADR 0093).
//
// CUÁNDO. Solo si lo incrustado no decide (pdfrevocacion.go manda) y solo si quien
// despliega lo activa: el servicio con SYTUE_DOCS_FIRMA_REVOCACION_EN_LINEA y la
// edición local en sus Ajustes. Por defecto no sale ninguna petición. Preguntar le
// dice al prestador QUÉ certificado se está mirando, y desde dónde.
//
// QUÉ SE PREGUNTA. Al respondedor OCSP del AIA del certificado (RFC 6960; por GET si
// la petición cabe en la dirección, como pide RFC 5019, y por POST si no, o si el
// GET no se atiende) y, si no contesta o no sabe, a las CRL de sus puntos de
// distribución. Solo http y https: ldap, file y lo demás no se tocan.
//
// DE QUIÉN SE FÍA. Lo mismo que con lo incrustado (segunOCSP, segunCRL: el emisor o
// un delegado suyo con id-kp-OCSPSigning, del CertID de ese emisor y esa serie; una
// CRL firmada por el emisor y completa), y además que esté VIGENTE ahora: thisUpdate
// no en el futuro y nextUpdate no pasado.
//
// LO QUE NO SE PUEDE COMPROBAR NO INVALIDA. Sin red, con el respondedor caído, con
// una respuesta que no se autentica o sin presupuesto, la firma se queda como sin la
// consulta y el informe dice por qué (FirmaVerificada.RevocacionNoComprobada).
//
// LAS DIRECCIONES LAS PONE EL PDF, así que en el servicio esto es una petición que
// elige un desconocido. El cliente y la barrera SSRF los pone quien lo monta (el
// servicio, platform/pkg/ssrfhttp: IP públicas tras resolver y al conectar; la
// edición local, su portero) y sin los dos no se consulta nada. Aquí se exige además
// esquema http(s), puertos 80 y 443, dos redirecciones como mucho —cada una pasa otra
// vez por la barrera—, 5 s por petición y 15 s por documento, ocho consultas por
// documento y 64 KiB por respuesta OCSP y 10 MiB por CRL. Lo que se sabe se recuerda
// en memoria por (emisor, serie) hasta su nextUpdate, con tope de entradas.
package pdf

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ocsp"
)

const (
	plazoPeticionRevocacion    = 5 * time.Second
	plazoDocumentoRevocacion   = 15 * time.Second
	maxConsultasRevocacion     = 8
	maxRespuestaOCSP           = 64 << 10
	maxRespuestaCRL            = 10 << 20
	maxRedireccionesRevocacion = 2
	maxEntradasRevocacion      = 4096
	// maxDireccionesRevocacion: cuántas direcciones OCSP y cuántas CRL de un mismo
	// certificado se prueban.
	maxDireccionesRevocacion = 2
	// holguraReloj tolera relojes algo desajustados al mirar la vigencia.
	holguraReloj = 5 * time.Minute
	// vidaSinProxima es cuánto vale una respuesta sin nextUpdate (RFC 6960: «hay
	// información nueva en todo momento»).
	vidaSinProxima = 24 * time.Hour
	// maxGETOCSP: RFC 5019 §5, GET si la petición codificada no pasa de 255 bytes.
	maxGETOCSP = 255
)

// Origen y fuente de un dato de revocación (FirmaVerificada.RevocacionOrigen y
// RevocacionFuente).
const (
	origenIncrustada = "incrustada"
	origenEnLinea    = "en_linea"
	fuenteOCSP       = "ocsp"
	fuenteCRL        = "crl"
)

// Por qué la consulta en línea no decidió (FirmaVerificada.RevocacionNoComprobada).
const (
	revocacionSinEmisor    = "sin_emisor"     // el PDF no trae el certificado del emisor
	revocacionSinDireccion = "sin_direccion"  // el certificado no dice dónde preguntar por http(s)
	revocacionSinRespuesta = "sin_respuesta"  // sin red, destino bloqueado, caído, HTTP ≠ 200, demasiado grande
	revocacionNoConcluye   = "no_concluyente" // contestó, pero no se autentica, no está vigente o no lo conoce
	revocacionLimite       = "limite"         // se acabaron las consultas o el tiempo del documento
)

var (
	errLimiteRevocacion    = errors.New("pdf: sin presupuesto para consultar la revocación")
	errNoConcluyente       = errors.New("pdf: la respuesta de revocación no decide")
	errEstadoRevocacion    = errors.New("pdf: el servidor de revocación no contestó 200")
	errRespuestaGrande     = errors.New("pdf: respuesta de revocación demasiado grande")
	errDireccionRevocacion = errors.New("pdf: dirección de revocación no admitida")
)

// OpcionesRevocacionEnLinea monta la consulta. Cliente y ValidarURL son
// obligatorios: sin ellos [NuevaRevocacionEnLinea] devuelve nil y no se pregunta.
type OpcionesRevocacionEnLinea struct {
	// Cliente hace las peticiones. Su transporte es la barrera de la red: en el
	// servicio, el de ssrfhttp (valida la IP al conectar); en la edición local, el
	// del portero. Se usa una copia sin cookies y con sus redirecciones acotadas.
	Cliente *http.Client
	// ValidarURL se llama antes de cada petición y de cada redirección; un error la
	// corta. En el servicio, ssrfhttp.ValidateURL (resuelve y exige IP públicas).
	ValidarURL func(ctx context.Context, direccion string) error
	// Puertos admitidos; vacío = 80 y 443.
	Puertos []int
	// PlazoPeticion y PlazoDocumento; cero = 5 s y 15 s. MaxConsultas por
	// documento; cero = 8.
	PlazoPeticion, PlazoDocumento time.Duration
	MaxConsultas                  int
}

// RevocacionEnLinea pregunta a los emisores y recuerda lo que contestan. Una por
// proceso: es segura para uso concurrente. Cada verificación abre su
// [RevocacionEnLinea.Consulta], que lleva el presupuesto de ese documento.
type RevocacionEnLinea struct {
	cliente        *http.Client
	validar        func(ctx context.Context, direccion string) error
	puertos        []int
	plazoPeticion  time.Duration
	plazoDocumento time.Duration
	maxConsultas   int
	reloj          func() time.Time

	mu        sync.Mutex
	guardados map[claveRevocacion]guardadoRevocacion
	maxGuarda int
}

type claveRevocacion struct {
	emisor [sha256.Size]byte
	serie  string
}

type guardadoRevocacion struct {
	dato   datoRevocacion
	expira time.Time
}

// NuevaRevocacionEnLinea monta la consulta, o devuelve nil (no se pregunta nada) si
// falta el cliente o la barrera.
func NuevaRevocacionEnLinea(o OpcionesRevocacionEnLinea) *RevocacionEnLinea {
	if o.Cliente == nil || o.ValidarURL == nil {
		return nil
	}
	r := &RevocacionEnLinea{
		validar: o.ValidarURL, puertos: slices.Clone(o.Puertos),
		plazoPeticion: o.PlazoPeticion, plazoDocumento: o.PlazoDocumento, maxConsultas: o.MaxConsultas,
		reloj: time.Now, guardados: map[claveRevocacion]guardadoRevocacion{}, maxGuarda: maxEntradasRevocacion,
	}
	if len(r.puertos) == 0 {
		r.puertos = []int{80, 443}
	}
	if r.plazoPeticion <= 0 {
		r.plazoPeticion = plazoPeticionRevocacion
	}
	if r.plazoDocumento <= 0 {
		r.plazoDocumento = plazoDocumentoRevocacion
	}
	if r.maxConsultas <= 0 {
		r.maxConsultas = maxConsultasRevocacion
	}
	cliente := *o.Cliente
	cliente.Jar = nil // lo que deje un respondedor no viaja al siguiente
	previo := cliente.CheckRedirect
	cliente.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedireccionesRevocacion {
			return fmt.Errorf("%w: más de %d redirecciones", errDireccionRevocacion, maxRedireccionesRevocacion)
		}
		if err := r.admitida(req.URL); err != nil {
			return err
		}
		if err := r.validar(req.Context(), req.URL.String()); err != nil {
			return err
		}
		if previo != nil {
			return previo(req, via)
		}
		return nil
	}
	r.cliente = &cliente
	return r
}

// Consulta abre el presupuesto de UN documento: sus consultas y su plazo, que
// también acaba si ctx se cancela. Sobre nil devuelve nil, que no pregunta nada.
func (r *RevocacionEnLinea) Consulta(ctx context.Context) *ConsultaRevocacion {
	if r == nil {
		return nil
	}
	return &ConsultaRevocacion{r: r, ctx: ctx, limite: r.reloj().Add(r.plazoDocumento), restantes: r.maxConsultas}
}

// ConsultaRevocacion es la consulta en línea de un documento
// (OpcionesVerificacion.EnLinea). No es para uso concurrente.
type ConsultaRevocacion struct {
	r         *RevocacionEnLinea
	ctx       context.Context // el de la petición que verifica: cancelarla corta la consulta
	limite    time.Time
	restantes int
}

// completar pregunta en línea por la firma que lo incrustado dejó sin decidir.
// Sin consulta (nil) la devuelve tal cual, sin lo apuntado para preguntar.
func (q *ConsultaRevocacion) completar(f FirmaVerificada) FirmaVerificada {
	p := f.pendiente
	f.pendiente = nil
	if q == nil || p == nil {
		return f
	}
	x, fallo := q.comprobar(p.cert, p.emisor)
	if fallo != "" {
		f.RevocacionNoComprobada = fallo
		return f
	}
	f.anotarRevocacion(x, origenEnLinea, p.hora)
	return f.cerrar()
}

// comprobar pregunta por c a su emisor: primero la caché, luego OCSP y luego las
// CRL. Devuelve el dato que decide o el código de por qué no lo hay.
func (q *ConsultaRevocacion) comprobar(c, emisor *x509.Certificate) (datoRevocacion, string) {
	return q.preguntar(c, emisor, true)
}

// preguntar es comprobar; sin la caché (conCache falso) siempre sale a la red, que
// es lo que hace falta para anexar la respuesta misma (datoRevocacion.der).
func (q *ConsultaRevocacion) preguntar(c, emisor *x509.Certificate, conCache bool) (datoRevocacion, string) {
	if emisor == nil {
		return datoRevocacion{}, revocacionSinEmisor
	}
	clave := claveRevocacion{emisor: sha256.Sum256(emisor.Raw), serie: c.SerialNumber.Text(16)}
	if x, ok := q.r.recordado(clave); ok && conCache {
		return x, ""
	}
	ocsps, crls := q.r.direcciones(c.OCSPServer), q.r.direcciones(c.CRLDistributionPoints)
	if len(ocsps)+len(crls) == 0 {
		return datoRevocacion{}, revocacionSinDireccion
	}
	fallo := revocacionSinRespuesta
	probar := func(u string, preguntar func(string, *x509.Certificate, *x509.Certificate) (datoRevocacion, error)) (datoRevocacion, bool) {
		x, err := preguntar(u, c, emisor)
		switch {
		case err == nil:
			return x, true
		case errors.Is(err, errLimiteRevocacion):
			fallo = revocacionLimite
		case errors.Is(err, errNoConcluyente):
			fallo = revocacionNoConcluye
		}
		return datoRevocacion{}, false
	}
	for _, u := range ocsps {
		if x, ok := probar(u, q.preguntarOCSP); ok {
			q.r.recordar(clave, x)
			return x, ""
		}
	}
	for _, u := range crls {
		if x, ok := probar(u, q.bajarCRL); ok {
			q.r.recordar(clave, x)
			return x, ""
		}
	}
	return datoRevocacion{}, fallo
}

// preguntarOCSP pide el estado de c al respondedor de `direccion`.
func (q *ConsultaRevocacion) preguntarOCSP(direccion string, c, emisor *x509.Certificate) (datoRevocacion, error) {
	pet, err := ocsp.CreateRequest(c, emisor, nil)
	if err != nil {
		return datoRevocacion{}, fmt.Errorf("%w: %w", errNoConcluyente, err)
	}
	var der []byte
	u, _ := url.Parse(direccion)
	codificada := url.QueryEscape(base64.StdEncoding.EncodeToString(pet))
	err = errEstadoRevocacion
	if len(codificada) <= maxGETOCSP && u.RawQuery == "" && u.Fragment == "" {
		der, err = q.pedir(http.MethodGet, strings.TrimSuffix(direccion, "/")+"/"+codificada, nil, maxRespuestaOCSP)
	}
	// Un GET que no se atiende (405, 404…) se repite por POST, que todos aceptan.
	if errors.Is(err, errEstadoRevocacion) {
		der, err = q.pedir(http.MethodPost, direccion, pet, maxRespuestaOCSP)
	}
	if err != nil {
		return datoRevocacion{}, err
	}
	x, err := q.decide(segunOCSP(der, c, emisor), c)
	x.der = der
	return x, err
}

// bajarCRL baja la CRL de `direccion` y mira si nombra a c.
func (q *ConsultaRevocacion) bajarCRL(direccion string, c, emisor *x509.Certificate) (datoRevocacion, error) {
	der, err := q.pedir(http.MethodGet, direccion, nil, maxRespuestaCRL)
	if err != nil {
		return datoRevocacion{}, err
	}
	x, err := q.decide(segunCRL(der, c, emisor), c)
	x.der = der
	return x, err
}

// decide se queda con un dato que se autentica, está vigente ahora y dice algo de
// c. Un «no revocado» de un certificado ya caducado no cuenta: las CRL sacan a los
// caducados y un respondedor puede no saber de ellos.
func (q *ConsultaRevocacion) decide(x datoRevocacion, c *x509.Certificate) (datoRevocacion, error) {
	ahora := q.r.reloj()
	switch {
	case x.fuente == "":
		return x, fmt.Errorf("%w: no la firma su emisor", errNoConcluyente)
	case x.esta.After(ahora.Add(holguraReloj)),
		x.proxima.IsZero() && ahora.Sub(x.esta) > vidaSinProxima,
		!x.proxima.IsZero() && x.proxima.Before(ahora.Add(-holguraReloj)):
		return x, fmt.Errorf("%w: no está vigente", errNoConcluyente)
	case !x.baja.IsZero():
		return x, nil
	case x.vigente.IsZero() || ahora.After(c.NotAfter):
		return x, fmt.Errorf("%w: no dice nada del certificado", errNoConcluyente)
	}
	return x, nil
}

// pedir hace UNA petición con el presupuesto del documento: dirección admitida,
// barrera del que monta, plazo y tamaño.
func (q *ConsultaRevocacion) pedir(metodo, direccion string, cuerpo []byte, maximo int64) ([]byte, error) {
	ahora := q.r.reloj()
	if q.restantes <= 0 || !ahora.Before(q.limite) || q.ctx.Err() != nil {
		return nil, errLimiteRevocacion
	}
	q.restantes--
	u, err := url.Parse(direccion)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errDireccionRevocacion, err)
	}
	if err := q.r.admitida(u); err != nil {
		return nil, err
	}
	fin := ahora.Add(q.r.plazoPeticion)
	if q.limite.Before(fin) {
		fin = q.limite
	}
	ctx, cancelar := context.WithDeadline(q.ctx, fin)
	defer cancelar()
	if err := q.r.validar(ctx, u.String()); err != nil {
		return nil, err
	}
	var cuerpoLector io.Reader
	if cuerpo != nil {
		cuerpoLector = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, u.String(), cuerpoLector)
	if err != nil {
		return nil, err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/ocsp-request")
	}
	res, err := q.r.cliente.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d", errEstadoRevocacion, res.StatusCode)
	}
	if res.ContentLength > maximo {
		return nil, errRespuestaGrande
	}
	datos, err := io.ReadAll(io.LimitReader(res.Body, maximo+1))
	if err != nil {
		return nil, err
	}
	if int64(len(datos)) > maximo {
		return nil, errRespuestaGrande
	}
	return datos, nil
}

// admitida es lo que se exige a toda dirección, también a cada redirección, antes
// de la barrera del que monta: http(s), con host, sin credenciales y a un puerto
// admitido.
func (r *RevocacionEnLinea) admitida(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: esquema %q", errDireccionRevocacion, u.Scheme)
	}
	if u.Hostname() == "" || u.User != nil {
		return fmt.Errorf("%w: %q", errDireccionRevocacion, u.Redacted())
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || !slices.Contains(r.puertos, n) {
			return fmt.Errorf("%w: puerto %s", errDireccionRevocacion, p)
		}
	}
	return nil
}

// direcciones son las primeras admitidas de las que da el certificado.
func (r *RevocacionEnLinea) direcciones(todas []string) []string {
	var out []string
	for _, d := range todas {
		if u, err := url.Parse(d); err == nil && r.admitida(u) == nil {
			out = append(out, d)
			if len(out) == maxDireccionesRevocacion {
				break
			}
		}
	}
	return out
}

// recordado es lo guardado para la clave si sigue valiendo.
func (r *RevocacionEnLinea) recordado(k claveRevocacion) (datoRevocacion, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.guardados[k]
	if !ok || !r.reloj().Before(g.expira) {
		return datoRevocacion{}, false
	}
	return g.dato, true
}

// recordar guarda un dato hasta su nextUpdate (sin él, lo que vale una respuesta
// sin nextUpdate) y como mucho un día. Lleno, se tira lo caducado y, si no basta,
// una entrada cualquiera.
func (r *RevocacionEnLinea) recordar(k claveRevocacion, x datoRevocacion) {
	x.der = nil
	ahora := r.reloj()
	expira := x.proxima
	if expira.IsZero() {
		expira = x.esta.Add(vidaSinProxima)
	}
	if tope := ahora.Add(vidaSinProxima); tope.Before(expira) {
		expira = tope
	}
	if !ahora.Before(expira) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.guardados) >= r.maxGuarda {
		for c, g := range r.guardados {
			if !ahora.Before(g.expira) {
				delete(r.guardados, c)
			}
		}
		for c := range r.guardados {
			if len(r.guardados) < r.maxGuarda {
				break
			}
			delete(r.guardados, c)
		}
	}
	r.guardados[k] = guardadoRevocacion{dato: x, expira: expira}
}
