// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
	"golang.org/x/net/idna"
)

// # Comprobar la web y el correo de un contacto
//
// Como el NIF-IVA en VIES (vies.go), para la web y los correos que propone Sytue AI o
// escribe la persona: ¿esa web existe y contesta?, ¿el dominio de ese correo recibe
// correo? NADA es automático: sale solo cuando la persona pulsa «Comprobar la web y el
// correo», y lo contestado se enseña al lado sin cambiar ningún campo.
//
//   - La web: una petición GET por https, siguiendo las redirecciones, que lee lo justo
//     para sacar el título de la página. Es entrar en la web de un tercero, que ve la
//     dirección del equipo igual que si la abriera el navegador: por eso solo al pulsar.
//     El cliente lo pone la app (en Sytue Office, el permiso puntual del portero, que no
//     deja ir por http ni a la red de casa).
//   - El correo: los registros MX de su dominio en el DNS. Sin MX vale la dirección del
//     propio dominio (RFC 5321 §5.1) y un MX nulo dice que no recibe (RFC 7505). No se
//     habla con su servidor de correo: preguntar por un buzón concreto (VRFY, un RCPT sin
//     enviar) es lo que hace quien manda spam, y los servidores mienten o bloquean. Lo que
//     se sabe es si el DOMINIO recibe correo, no si existe ese buzón.

// Los fallos de una comprobación que la pantalla dice con su texto. Lo demás (el portero
// que no deja salir, la red que no llega, el plazo) llega tal cual y lo traduce la app.
var (
	// ErrNoEsWeb: no tiene forma de dirección web (otro esquema, sin dominio, espacios).
	ErrNoEsWeb = errors.New("erp: no es una dirección web")
	// ErrNoEsCorreo: no tiene forma de dirección de correo.
	ErrNoEsCorreo = errors.New("erp: no es una dirección de correo")
	// ErrNoExiste: el dominio no está en el DNS.
	ErrNoExiste = errors.New("erp: el dominio no existe")
	// ErrCertificado: la web contesta, pero su certificado no vale para ella (caducado,
	// de otro nombre, de nadie conocido): el navegador tampoco la abriría.
	ErrCertificado = errors.New("erp: la web no tiene un certificado válido")
	// ErrNoRecibe: el dominio declara que no recibe correo (MX nulo, RFC 7505).
	ErrNoRecibe = errors.New("erp: el dominio no recibe correo")
)

// maxPagina es lo que se lee de la página para buscar su título: el <title> va en la
// cabecera, y no hace falta bajarse la web entera.
const maxPagina = 256 << 10

// ComprobacionWeb es lo que contesta una web.
type ComprobacionWeb struct {
	// Pedida es la dirección que se comprobó, con https:// delante si no lo llevaba;
	// Final, a la que llevaron las redirecciones (la misma si no hubo).
	Pedida, Final string
	// Estado es el código HTTP de la última respuesta.
	Estado int
	// Titulo es el de la página, en una línea; vacío si no lo tiene o no es HTML.
	Titulo string
}

// ComprobacionCorreo es lo que dice el DNS del dominio de un correo que recibe.
type ComprobacionCorreo struct {
	Correo, Dominio string
	// Servidores son los de sus registros MX, por preferencia; vacío si no tiene MX y
	// recibe en la dirección del propio dominio.
	Servidores []string
}

// DNS son las consultas de la comprobación del correo: las cumplen `net.Resolver` y el
// resolvedor del portero (`red.Resolvedor`).
type DNS interface {
	LookupMX(ctx context.Context, nombre string) ([]*net.MX, error)
	LookupHost(ctx context.Context, host string) ([]string, error)
}

// WebCorreo comprueba la web y los correos de un contacto. Sin HTTP no se comprueba la
// web, y sin DNS, el correo: no hay cliente por defecto (la red es del portero).
type WebCorreo struct {
	HTTP *http.Client
	DNS  DNS
}

// NormalizarWeb es la dirección que se comprueba: con https:// delante si no lleva
// esquema, y http:// pasa a https:// (por http no se va; casi todas las webs redirigen
// igual). Sin usuario ni contraseña en la dirección, y con un dominio de verdad.
func NormalizarWeb(web string) (string, error) {
	s := strings.TrimSpace(web)
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return "", fmt.Errorf("%w: %q", ErrNoEsWeb, web)
	}
	minus := strings.ToLower(s)
	switch {
	case strings.HasPrefix(minus, "https://"), strings.HasPrefix(minus, "http://"):
		// El esquema se pone https al final.
	case strings.Contains(s, "://"):
		return "", fmt.Errorf("%w: %q", ErrNoEsWeb, web)
	default:
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("%w: %q", ErrNoEsWeb, web)
	}
	host, err := idna.Lookup.ToASCII(strings.TrimSuffix(u.Hostname(), "."))
	if err != nil || !strings.Contains(host, ".") || net.ParseIP(host) != nil {
		return "", fmt.Errorf("%w: %q", ErrNoEsWeb, web)
	}
	if p := u.Port(); p != "" {
		host = net.JoinHostPort(host, p)
	}
	u.Scheme, u.Host = "https", host
	return u.String(), nil
}

// ComprobarWeb pide la web y dice cómo contesta. Un 404 o un 500 también es contestar: es
// la pantalla quien dice qué significa.
func (w WebCorreo) ComprobarWeb(ctx context.Context, web string) (ComprobacionWeb, error) {
	pedida, err := NormalizarWeb(web)
	if err != nil {
		return ComprobacionWeb{}, err
	}
	if w.HTTP == nil {
		return ComprobacionWeb{}, errors.New("erp: comprobar la web sin cliente de red")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pedida, http.NoBody)
	if err != nil {
		return ComprobacionWeb{}, fmt.Errorf("%w: %q", ErrNoEsWeb, web)
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.5")
	resp, err := w.HTTP.Do(req)
	if err != nil {
		return ComprobacionWeb{}, falloWeb(err)
	}
	defer resp.Body.Close()
	c := ComprobacionWeb{Pedida: pedida, Final: resp.Request.URL.String(), Estado: resp.StatusCode}
	if tipo, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); tipo == "text/html" || tipo == "application/xhtml+xml" {
		c.Titulo = tituloDe(io.LimitReader(resp.Body, maxPagina), resp.Header.Get("Content-Type"))
	}
	return c, nil
}

// falloWeb distingue lo que la pantalla dice con su texto: el dominio que no existe y el
// certificado que no vale.
func falloWeb(err error) error {
	var dns *net.DNSError
	var verificacion *tls.CertificateVerificationError
	var autoridad x509.UnknownAuthorityError
	var nombre x509.HostnameError
	var invalido x509.CertificateInvalidError
	switch {
	case errors.As(err, &dns) && dns.IsNotFound:
		return fmt.Errorf("%w: %w", ErrNoExiste, err)
	case errors.As(err, &verificacion), errors.As(err, &autoridad), errors.As(err, &nombre), errors.As(err, &invalido):
		return fmt.Errorf("%w: %w", ErrCertificado, err)
	}
	return fmt.Errorf("erp: comprobar la web: %w", err)
}

// tituloDe es el texto del primer <title> de la página, en una línea, leída con el juego
// de caracteres que dice (muchas webs siguen en ISO-8859-1).
func tituloDe(r io.Reader, tipo string) string {
	lector, err := charset.NewReader(r, tipo)
	if err != nil {
		lector = r
	}
	z := html.NewTokenizer(lector)
	for {
		switch z.Next() {
		case html.ErrorToken:
			return ""
		case html.StartTagToken:
			if nombre, _ := z.TagName(); string(nombre) != "title" {
				continue
			}
			var b strings.Builder
			for z.Next() == html.TextToken {
				b.Write(z.Text())
			}
			return strings.Join(strings.Fields(b.String()), " ")
		case html.TextToken, html.EndTagToken, html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
		}
	}
}

// DominioDeCorreo es el dominio de una dirección de correo («Ana <ana@ejemplo.es>» da
// «ejemplo.es»), en ASCII (los internacionalizados, en punycode).
func DominioDeCorreo(correo string) (direccion, dominio string, err error) {
	a, err := mail.ParseAddress(strings.TrimSpace(correo))
	if err != nil {
		return "", "", fmt.Errorf("%w: %q", ErrNoEsCorreo, correo)
	}
	at := strings.LastIndexByte(a.Address, '@')
	if at <= 0 {
		return "", "", fmt.Errorf("%w: %q", ErrNoEsCorreo, correo)
	}
	dominio, err = idna.Lookup.ToASCII(strings.TrimSuffix(a.Address[at+1:], "."))
	if err != nil || !strings.Contains(dominio, ".") || strings.HasPrefix(dominio, "[") {
		return "", "", fmt.Errorf("%w: %q", ErrNoEsCorreo, correo)
	}
	return a.Address, dominio, nil
}

// ComprobarCorreo dice si el dominio del correo recibe correo, y en qué servidores.
func (w WebCorreo) ComprobarCorreo(ctx context.Context, correo string) (ComprobacionCorreo, error) {
	direccion, dominio, err := DominioDeCorreo(correo)
	if err != nil {
		return ComprobacionCorreo{}, err
	}
	if w.DNS == nil {
		return ComprobacionCorreo{}, errors.New("erp: comprobar el correo sin DNS")
	}
	c := ComprobacionCorreo{Correo: direccion, Dominio: dominio}
	mx, err := w.DNS.LookupMX(ctx, dominio)
	if err == nil && len(mx) > 0 {
		if len(mx) == 1 && strings.TrimSuffix(mx[0].Host, ".") == "" {
			return ComprobacionCorreo{}, fmt.Errorf("%w: %s (MX nulo)", ErrNoRecibe, dominio)
		}
		for _, m := range mx {
			if h := strings.TrimSuffix(m.Host, "."); h != "" {
				c.Servidores = append(c.Servidores, h)
			}
		}
		return c, nil
	}
	var dns *net.DNSError
	if err != nil && (!errors.As(err, &dns) || !dns.IsNotFound) {
		return ComprobacionCorreo{}, fmt.Errorf("erp: comprobar el correo: %w", err)
	}
	// Sin MX: recibe en la dirección del dominio, si la tiene (RFC 5321 §5.1).
	if _, err := w.DNS.LookupHost(ctx, dominio); err != nil {
		if errors.As(err, &dns) && dns.IsNotFound {
			return ComprobacionCorreo{}, fmt.Errorf("%w: %s", ErrNoExiste, dominio)
		}
		return ComprobacionCorreo{}, fmt.Errorf("erp: comprobar el correo: %w", cmp.Or(err, errors.New("sin respuesta")))
	}
	return c, nil
}
