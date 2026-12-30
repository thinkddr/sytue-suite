// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Leer correos con adjuntos grandes no los guarda todos hasta cerrar la app, y volver a uno que se soltó
// lo lee otra vez, entero.
//
// VISTO EN ROJO sin soltarLeidos en Abrir (240 MB), sin mirar `juntando` y soltando también el que se abre.
func TestLeerCorreosGrandesNoLlenaLaMemoria(t *testing.T) {
	const n, megas = 30, 8
	s := servicioDeEjemplo()
	s.paginas, s.siguiente, s.crudo = map[string][]api.MailMessage{}, nil, map[string]string{}
	grande := strings.Repeat(strings.Repeat("A", 76)+"\r\n", megas<<20/57) // en base64
	for i := range n {
		id := fmt.Sprintf("g%d", i)
		s.paginas[""] = append(s.paginas[""], sobre(id, "h"+id, "in", id, true, 0))
		s.crudo[id] = "Subject: " + id + "\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=x\r\n\r\n" +
			"--x\r\nContent-Type: text/plain\r\n\r\nHola " + id + "\r\n--x\r\nContent-Type: application/zip; name=a.zip\r\n" +
			"Content-Disposition: attachment; filename=a.zip\r\nContent-Transfer-Encoding: base64\r\n\r\n" + grande + "\r\n--x--\r\n"
	}
	b, _ := buzonDePrueba(t, s)
	b.Arrancar(t.Context())
	cs := slices.Clone(b.P.Bandeja.Conversaciones)
	if len(cs) != n {
		t.Fatalf("la bandeja tiene %d conversaciones de %d", len(cs), n)
	}
	leer := func(c Conversacion) Cuerpo {
		t.Helper()
		b.Abrir(c)
		x, ok := b.cuerpos[c.Ultimo.ID]
		if !ok || len(x.Adjuntos) != 1 || len(x.Adjuntos[0].Datos)>>20 != megas-1 && len(x.Adjuntos[0].Datos)>>20 != megas {
			t.Fatalf("%s no se lee entero", c.Ultimo.ID)
		}
		return x
	}
	for _, c := range cs {
		leer(c)
	}
	if pesan := b.pesanLeidos(); pesan > memoriaLeidos+megas<<20 {
		t.Errorf("tras leer %d correos de %d MB se guardan %d MB", n, megas, pesan>>20)
	}
	leer(cs[0])

	// Copiando o imprimiendo una conversación no se suelta nada, aunque se pase a otra.
	b.juntando++
	for _, c := range cs[1:] {
		leer(c)
	}
	if _, sigue := b.cuerpos[cs[0].Ultimo.ID]; !sigue {
		t.Error("se ha soltado un mensaje mientras se leían varios")
	}
	b.juntando--
	// Y el que se abre se queda, aunque los demás no quepan: no se pide otra vez.
	antes := len(s.llamadas)
	b.Abrir(cs[5])
	if slices.ContainsFunc(s.llamadas[antes:], func(l string) bool { return strings.HasPrefix(l, "Raw") }) || len(b.cuerpos) != 1 {
		t.Errorf("quedan %d mensajes; se ha pedido %v", len(b.cuerpos), s.llamadas[antes:])
	}
}
