// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// errorHTTP es el `urllib.error.HTTPError` del guion: el servidor contestó con un
// código que no es 2xx.
type errorHTTP struct {
	codigo int
	razon  string
}

func (e *errorHTTP) Error() string { return fmt.Sprintf("HTTP Error %d: %s", e.codigo, e.razon) }

// codigoHTTP es el código de un errorHTTP, o 0 si el error es otro.
func codigoHTTP(err error) int {
	var e *errorHTTP
	if errors.As(err, &e) {
		return e.codigo
	}
	return 0
}

// red son las fronteras con la red y el reloj, sustituibles en las pruebas.
type red struct {
	cliente *http.Client
	dormir  func(time.Duration)
}

// traer escribe en w el cuerpo de url. Como el `timeout=` de urlopen, la espera es por
// operación: si en `espera` no llega la cabecera ni un byte más del cuerpo, se corta.
func (r red) traer(url string, espera time.Duration, w io.Writer) error {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	reloj := time.AfterFunc(espera, cancelar)
	defer reloj.Stop()
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}
	respuesta, err := r.cliente.Do(pedido)
	if err != nil {
		return fmt.Errorf("<urlopen error %w>", err)
	}
	defer func() { _ = respuesta.Body.Close() }()
	if respuesta.StatusCode < 200 || respuesta.StatusCode > 299 {
		razon := strings.TrimSpace(strings.TrimPrefix(respuesta.Status, fmt.Sprint(respuesta.StatusCode)))
		return &errorHTTP{respuesta.StatusCode, razon}
	}
	buf := make([]byte, 64<<10)
	for {
		reloj.Reset(espera)
		n, err := respuesta.Body.Read(buf)
		if n > 0 {
			if _, e := w.Write(buf[:n]); e != nil {
				return e
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// bajarBytes es `_bajar_bytes`: GET con reintentos, porque Maven Central contesta 429
// si se le piden muchos POM seguidos. Seis intentos, con 1, 2, 4, 8 y 16 s entre ellos,
// solo ante un 429 o un 5xx de pasarela; cualquier otro error vuelve enseguida.
func (r red) bajarBytes(url string) ([]byte, error) {
	const intentos = 6
	for i := range intentos {
		var b strings.Builder
		err := r.traer(url, 60*time.Second, &b)
		if err == nil {
			return []byte(b.String()), nil
		}
		switch codigoHTTP(err) {
		case 429, 500, 502, 503, 504:
			if i == intentos-1 {
				return nil, err
			}
			r.dormir(time.Duration(1<<i) * time.Second)
		default:
			return nil, err
		}
	}
	return nil, errors.New("inalcanzable")
}
