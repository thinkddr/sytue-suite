// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

// descargador baja las fuentes de AOSP. Lo de fuera (la red, el reloj y las esperas) va
// en funciones para que las pruebas lo sustituyan sin red ni esperas.
type descargador struct {
	pedir  func(url string) (*http.Response, error)
	dormir func(time.Duration)
	ahora  func() time.Time
}

func nuevoDescargador() *descargador {
	// Los mismos plazos que urlopen(timeout=30): para conectar, para el TLS y para que
	// empiece la respuesta. Con el proxy del entorno, como urllib.
	cliente := &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: tiempoDeEspera}).DialContext,
		TLSHandshakeTimeout:   tiempoDeEspera,
		ResponseHeaderTimeout: tiempoDeEspera,
	}, Timeout: 4 * tiempoDeEspera}
	return &descargador{
		pedir: func(url string) (*http.Response, error) {
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, http.NoBody)
			if err != nil {
				return nil, err
			}
			return cliente.Do(req)
		},
		dormir: time.Sleep,
		ahora:  time.Now,
	}
}

// errorHTTP es una respuesta que no es 2xx, como el HTTPError de urllib.
type errorHTTP struct {
	codigo     int
	cabeceras  http.Header
	url, texto string
}

func (e *errorHTTP) Error() string {
	return fmt.Sprintf("HTTP Error %d: %s (%s)", e.codigo, e.texto, e.url)
}

// transitorios son los códigos que se reintentan.
var transitorios = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}

// esperaTras es lo que se espera antes del siguiente intento: lo que diga Retry-After
// (segundos o una fecha), o 1, 2, 4… s, y nunca más de maxEspera.
func esperaTras(cabeceras http.Header, intento int, ahora time.Time) time.Duration {
	valor := ""
	if cabeceras != nil {
		valor = trimEspacios(cabeceras.Get("Retry-After"))
	}
	if soloCifras.MatchString(valor) && len(valor) <= 10 {
		s, _ := strconv.ParseInt(valor, 10, 64) // diez cifras caben siempre en un int64
		if s >= int64(maxEspera/time.Second) {
			return maxEspera // y así no se desborda al pasarlo a nanosegundos
		}
		return time.Duration(s) * time.Second
	}
	if valor != "" {
		if cuando, err := fechaHTTP(valor); err == nil {
			return min(maxEspera, max(0, cuando.Sub(ahora)))
		}
	}
	return min(maxEspera, time.Duration(1<<intento)*time.Second)
}

var soloCifras = regexp.MustCompile(`^\d+$`) // \d en RE2 es solo ASCII, como isascii() and isdigit()

// trimEspacios es el str.strip() de Python sobre una cabecera.
func trimEspacios(s string) string {
	inicio, fin := 0, len(s)
	for inicio < fin && esBlanco(s[inicio]) {
		inicio++
	}
	for fin > inicio && esBlanco(s[fin-1]) {
		fin--
	}
	return s[inicio:fin]
}

func esBlanco(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// fechaHTTP lee una fecha de Retry-After como parsedate_to_datetime: la de HTTP y, si
// no, cualquiera de correo (RFC 5322). Sin zona cuenta como UTC.
func fechaHTTP(valor string) (time.Time, error) {
	if t, err := http.ParseTime(valor); err == nil {
		return t, nil
	}
	return mail.ParseDate(valor)
}

// descargar baja una fuente: el texto en base64 de gitiles, decodificado.
func (d *descargador) descargar(ruta string) ([]byte, error) {
	url := origen + ruta + "?format=TEXT"
	for intento := 0; ; intento++ {
		datos, err := d.intento(url)
		if err == nil {
			return datos, nil
		}
		var espera time.Duration
		var h *errorHTTP
		switch {
		case errors.As(err, &h):
			if !transitorios[h.codigo] || intento == maxIntentos-1 {
				return nil, err
			}
			espera = esperaTras(h.cabeceras, intento, d.ahora())
		case esRedTransitoria(err):
			if intento == maxIntentos-1 {
				return nil, err
			}
			espera = esperaTras(nil, intento, d.ahora())
		default:
			// Lo demás (un base64 roto, un nombre que no existe…) no mejora repitiendo.
			return nil, err
		}
		d.dormir(espera)
	}
}

func (d *descargador) intento(url string) ([]byte, error) {
	resp, err := d.pedir(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &errorHTTP{resp.StatusCode, resp.Header, url, http.StatusText(resp.StatusCode)}
	}
	crudo, err := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta))
	if err != nil {
		return nil, err
	}
	return base64Estricto(crudo)
}

// base64Estricto es b64decode(validate=True): solo el alfabeto, el relleno bien puesto y
// nada de saltos de línea (que base64 de Go se saltaría).
func base64Estricto(crudo []byte) ([]byte, error) {
	if !alfabeto.Match(crudo) {
		return nil, errors.New("binascii.Error: Non-base64 digit found")
	}
	return base64.StdEncoding.DecodeString(string(crudo))
}

var alfabeto = regexp.MustCompile(`^[A-Za-z0-9+/]*={0,2}$`)

// esRedTransitoria son los fallos de red que urllib dejaba reintentar: las esperas
// agotadas, las conexiones rechazadas o cortadas, la red inalcanzable y el DNS que
// todavía no contesta. Un nombre que no existe o cualquier otra cosa, no.
func esRedTransitoria(err error) bool {
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return dns.IsTimeout || dns.IsTemporary
	}
	for _, e := range []error{
		syscall.ECONNRESET, syscall.ECONNREFUSED, syscall.ECONNABORTED, syscall.EPIPE,
		syscall.ETIMEDOUT, syscall.ENETUNREACH, syscall.EAGAIN, os.ErrDeadlineExceeded, context.DeadlineExceeded,
	} {
		if errors.Is(err, e) {
			return true
		}
	}
	var red net.Error
	return errors.As(err, &red) && red.Timeout()
}

// leerFuente es la fuente con su huella comprobada: de la caché si está (y nunca se
// vuelve a bajar), o bajada y guardada en ella de forma atómica.
func (d *descargador) leerFuente(f fuente, cache string) ([]byte, error) {
	var enCache string
	acierto := false
	if cache != "" {
		enCache = filepath.Join(cache, f.huella+".java")
		info, err := os.Stat(enCache)
		acierto = err == nil && info.Mode().IsRegular()
	}
	var datos []byte
	var err error
	if acierto {
		datos, err = leerHasta(enCache, maxCache)
	} else {
		datos, err = d.descargar(f.ruta)
	}
	if err != nil {
		return nil, err
	}
	suma := sha256.Sum256(datos)
	if hex.EncodeToString(suma[:]) != f.huella {
		return nil, fmt.Errorf("AOSP source hash mismatch: %s", f.nombre)
	}
	if enCache != "" && !acierto {
		// Los trabajos del CI que comparten la caché ven la fuente entera y comprobada,
		// o ninguna.
		if err := guardar(cache, enCache, datos); err != nil {
			return nil, err
		}
	}
	return datos, nil
}

func leerHasta(ruta string, n int64) ([]byte, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: un fichero de la caché que nombra su huella.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, n))
}

func guardar(cache, destino string, datos []byte) error {
	tmp, err := os.CreateTemp(cache, "tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), destino)
}
