// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// DE DÓNDE SALE LA CONFIANZA en un firmante o en una autoridad de sellado (ADR 0094).
// Hay tres fuentes y las tres las tiene que encender quien despliega; sin ninguna, la
// confianza sale «sin_anclas», como siempre:
//
//  1. LA LISTA DE CONFIANZA DE LA UE ([listaconfianza]), si el despliegue la activa y
//     hay una copia verificada. Es la que más dice —país, prestador, servicio, y si la
//     firma es cualificada—, así que manda aunque las anclas también confíen.
//  2. LAS ANCLAS DEL DESPLIEGUE (FIRMA_ANCLAS, SELLO_ANCLAS): las de siempre.
//  3. LAS RAÍCES DEL SISTEMA, solo si se activan aparte: salen marcadas «raíz del
//     sistema», nunca como lista de la UE. Son las de los navegadores, pensadas para
//     servidores web y no para firmas, y por eso van las últimas y apagadas.
//
// Con alguna fuente encendida y ninguna que respalde la cadena, la confianza es
// «no_confiable»: alguien dijo en qué confiar y este firmante no está.
package pdf

import (
	"crypto/x509"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
)

// Fuentes de confianza.
const (
	FuenteAnclas  = "anclas"
	FuenteListaUE = "lista_ue"
	FuenteSistema = "sistema"
)

// NivelCualificada es el de una firma que la lista de la UE respalda como
// cualificada: el servicio que emitió el certificado era cualificado al emitirlo y a
// la hora de referencia, el certificado es cualificado y su clave estaba en un
// dispositivo cualificado (lo que el certificado declara, o lo que dice la lista).
const NivelCualificada = "cualificada"

// FuenteConfianza dice quién respalda la cadena.
type FuenteConfianza struct {
	Tipo string `json:"tipo"`
	// Pais, Prestador y Servicio, si es la lista de la UE.
	Pais      string `json:"pais,omitempty"`
	Prestador string `json:"prestador,omitempty"`
	Servicio  string `json:"servicio,omitempty"`
	// Copia es de cuándo es la copia de la lista nacional que lo dice;
	// CopiaCaducada, que esa lista ya debía haberse renovado.
	Copia         string `json:"copia,omitempty"`
	CopiaCaducada bool   `json:"copia_caducada,omitempty"`
}

// EstadoListaUE es lo que el informe dice de la lista de confianza de la UE cuando
// el despliegue la tiene activada.
type EstadoListaUE struct {
	// Disponible: hay una copia verificada. Sin ella, la lista no cuenta y la
	// confianza se juzga como si no estuviera activada.
	Disponible bool `json:"disponible"`
	// Copia es cuándo se bajó la LOTL en uso; DeCache, que esta vez no se pudo y es
	// la última buena; Caducada, que ya debía haberse renovado.
	Copia    string `json:"copia,omitempty"`
	DeCache  bool   `json:"de_cache,omitempty"`
	Caducada bool   `json:"caducada,omitempty"`
	// Paises es cuántos se cargaron; Fuera, los que no (mal firmados, sin red…).
	Paises int      `json:"paises,omitempty"`
	Fuera  []string `json:"fuera,omitempty"`
}

// EstadoDeListaUE resume una copia de la lista para el informe; nil = no hay copia.
func EstadoDeListaUE(i *listaconfianza.Instantanea, ahora time.Time) *EstadoListaUE {
	if i == nil {
		return &EstadoListaUE{}
	}
	e := &EstadoListaUE{
		Disponible: true, Copia: i.Obtenida.UTC().Format(time.RFC3339),
		DeCache: i.DeCache, Caducada: i.Caducada(ahora),
	}
	for _, p := range i.Paises {
		if p.Error != "" {
			e.Fuera = append(e.Fuera, p.Codigo)
		} else {
			e.Paises++
		}
	}
	return e
}

// raicesDelSistema es el almacén del sistema operativo; las pruebas lo cambian.
var raicesDelSistema = x509.SystemCertPool

// fuentes son las fuentes de confianza encendidas para un uso.
type fuentes struct {
	anclas  []*x509.CertPool
	lista   *listaconfianza.Instantanea
	uso     listaconfianza.Uso
	sistema bool
	ahora   time.Time
}

func fuentesDeFirma(opts OpcionesVerificacion) fuentes {
	return fuentes{anclas: anclasDe(opts.Anclas), lista: opts.ListaUE, uso: listaconfianza.Firma, sistema: opts.RaicesSistema, ahora: opts.Ahora}
}

func fuentesDeSello(opts OpcionesVerificacion) fuentes {
	return fuentes{anclas: anclasDe(opts.AnclasSello, opts.Anclas), lista: opts.ListaUE, uso: listaconfianza.Sello, sistema: opts.RaicesSistema, ahora: opts.Ahora}
}

func (fs fuentes) hay() bool { return len(fs.anclas) > 0 || fs.lista != nil || fs.sistema }

// juzgar busca quién respalda la cadena de `c` a la hora de referencia, en el orden
// de la cabecera. Devuelve la confianza, la cadena que enseñar, la fuente y, si es la
// lista de la UE, lo que ella dice.
func (fs fuentes) juzgar(c *x509.Certificate, embebidos []*x509.Certificate, hora time.Time,
	usos []x509.ExtKeyUsage,
) (string, []*x509.Certificate, *FuenteConfianza, *listaconfianza.Respaldo) {
	if !fs.hay() {
		return ConfianzaSinAnclas, encadenar(c, embebidos), nil, nil
	}
	if r, cadena := fs.lista.Respaldar(listaconfianza.Consulta{
		Hoja: c, Intermedios: embebidos, Uso: fs.uso, HoraCadena: dentroDeSuVida(c, hora), Hora: hora,
		Usos: usos, Ahora: fs.ahora,
	}); r != nil {
		f := &FuenteConfianza{
			Tipo: FuenteListaUE, Pais: r.Pais, Prestador: r.Prestador, Servicio: r.Servicio,
			CopiaCaducada: r.Caducada,
		}
		if !r.Obtenida.IsZero() {
			f.Copia = r.Obtenida.UTC().Format(time.RFC3339)
		}
		return ConfianzaConfiable, cadena, f, r
	}
	if len(fs.anclas) > 0 {
		if conf, cadena := confianzaDe(c, embebidos, fs.anclas, hora, usos); conf == ConfianzaConfiable {
			return conf, cadena, &FuenteConfianza{Tipo: FuenteAnclas}, nil
		}
	}
	if fs.sistema {
		if raices, err := raicesDelSistema(); err == nil && raices != nil {
			if conf, cadena := confianzaDe(c, embebidos, []*x509.CertPool{raices}, hora, usos); conf == ConfianzaConfiable {
				return conf, cadena, &FuenteConfianza{Tipo: FuenteSistema}, nil
			}
		}
	}
	return ConfianzaNoConfiable, encadenar(c, embebidos), nil, nil
}

// dentroDeSuVida lleva la hora a la vida del certificado, como confianzaDe: la
// vigencia se juzga aparte.
func dentroDeSuVida(c *x509.Certificate, hora time.Time) time.Time {
	switch {
	case hora.Before(c.NotBefore):
		return c.NotBefore
	case hora.After(c.NotAfter):
		return c.NotAfter
	}
	return hora
}

// nivelDe es [NivelCualificada] si la lista respalda el certificado como cualificado.
// Sin respaldo de la lista no hay nivel: lo que el certificado declara de sí mismo ya
// va en la ficha (CertificadoLeido.Cualificado) y no basta.
func nivelDe(r *listaconfianza.Respaldo, c *x509.Certificate) string {
	if r == nil || !r.EnEmision {
		return ""
	}
	qc, qscd := NivelDelCertificado(c)
	if r.Cualificado.Sobre(qc) && r.Dispositivo.Sobre(qscd) {
		return NivelCualificada
	}
	return ""
}
