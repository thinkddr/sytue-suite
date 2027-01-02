// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/apps/certipdf"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// La revocación en línea de la edición local (ADR 0093). Apagada hasta que la persona la
// enciende en Ajustes de CertiPDF: verificar un PDF no sale a la red sin que ella lo pida.
// Encendida, cuando el documento no trae los datos de revocación del firmante el motor
// pregunta al emisor (OCSP, CRL) por el permiso puntual FIRMADO del portero: solo
// direcciones públicas, http o https —lo que llega lo firma la autoridad y el motor lo
// comprueba—, nada con «Sin conexión», y Ajustes → Red lo enseña mientras dura.
// Si no contesta, la firma no se invalida: la pantalla dice que no se pudo comprobar.

// claveRevocacion es el ajuste personal; "1" es encendida.
const claveRevocacion = "certipdf_revocacion"

// revocacionLocal es la consulta de esta instalación. Hay una sola mientras esté
// encendida, para que lo que se sabe de un certificado (hasta su próxima actualización)
// sirva de una verificación a la siguiente.
type revocacionLocal struct {
	personal preferencias
	// red es el portero de la edición. Nil (en las pruebas): no hay consulta.
	red *red.Portero

	mu       sync.Mutex
	consulta *localpdf.RevocacionEnLinea
}

func nuevaRevocacionLocal(a *ajustesFirma) *revocacionLocal {
	return &revocacionLocal{personal: a.personal, red: a.red}
}

func (r *revocacionLocal) encendida() bool { return r.personal.Leer(claveRevocacion) == "1" }

func (r *revocacionLocal) poner(si bool) {
	v := ""
	if si {
		v = "1"
	}
	r.personal.Poner(claveRevocacion, v)
}

// pantalla da a CertiPDF el ajuste (la casilla de Ajustes y la nota del panel «Firmas»).
func (r *revocacionLocal) pantalla(p *certipdf.Pantalla) {
	p.Revocacion = &certipdf.AjusteRevocacion{Leer: r.encendida, Poner: r.poner}
}

// motor es PDFLocal.Revocacion: la consulta si la persona la encendió, o nil (y entonces
// no se sale a la red). Se lee en cada verificación: el ajuste vale en el acto.
func (r *revocacionLocal) motor() *localpdf.RevocacionEnLinea {
	if r.red == nil || !r.encendida() {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.consulta == nil {
		r.consulta = localpdf.NuevaRevocacionEnLinea(localpdf.OpcionesRevocacionEnLinea{
			Cliente:    r.red.PuntualFirmado(red.Revocacion, "CertiPDF"),
			ValidarURL: r.validar,
		})
	}
	return r.consulta
}

// validar es la barrera de cada dirección (también de cada redirección) antes de pedir:
// http o https con host, nunca una IP literal que no sea pública, y nada con «Sin
// conexión». El portero lo vuelve a mirar al marcar —con el nombre ya resuelto—; esto
// corta antes, sin abrir el permiso temporal.
func (r *revocacionLocal) validar(_ context.Context, direccion string) error {
	u, err := url.Parse(direccion)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("%w: %q no es una dirección http(s)", red.ErrDenegado, direccion)
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && !red.Publica(ip) {
		return fmt.Errorf("%w: %s no es una dirección pública", red.ErrDenegado, ip)
	}
	if r.red.SinConexion() {
		return fmt.Errorf("%w: «Sin conexión» está encendido", red.ErrDenegado)
	}
	return nil
}
