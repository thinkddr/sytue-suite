// SPDX-License-Identifier: Apache-2.0
package eml

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// cuerpoVigilado es el cuerpo de un mensaje que no se debe leer: cuenta los bytes
// que alguien le pide.
type cuerpoVigilado struct{ leidos int }

func (c *cuerpoVigilado) Read(p []byte) (int, error) {
	c.leidos += len(p)
	return 0, errors.New("se leyó el cuerpo")
}

// LeerCabecera da el asunto (decodificado) y el remitente sin tocar el cuerpo: es lo
// que lista los envíos retenidos, y antes se bajaba y recorría el MIME entero,
// adjuntos incluidos, para sacar una línea. Una cabecera rota es un error.
//
// VISTO EN ROJO (2026-12-07), con LeerCabecera leyendo el mensaje entero
// (LeerConLimite): «leyó el cuerpo para sacar el asunto: se leyó el cuerpo»; sin
// cortar al llegar al tope, «una cabecera sin fin no se corta: <nil>».
func TestLeerCabeceraNoLeeElCuerpo(t *testing.T) {
	cuerpo := &cuerpoVigilado{}
	cabecera := "From: Ada <ada@example.org>\r\nSubject: =?utf-8?q?Factura_de_marzo_=E2=82=AC?=\r\nMessage-ID: <uno@example.org>\r\n\r\n"
	m, err := LeerCabecera(t.Context(), io.MultiReader(strings.NewReader(cabecera), cuerpo))
	if err != nil || cuerpo.leidos != 0 {
		t.Fatal("leyó el cuerpo para sacar el asunto:", err)
	}
	if m.Asunto != "Factura de marzo €" || m.De != "ada@example.org" || m.ID != "uno@example.org" {
		t.Fatalf("no es la cabecera: %+v", m)
	}
	if _, err := LeerCabecera(t.Context(), strings.NewReader("esto no es una cabecera\r\n\r\n")); err == nil {
		t.Error("una cabecera rota no es un error")
	}
	if _, err := LeerCabecera(t.Context(), strings.NewReader("X-Larga: "+strings.Repeat("a", maxCabecera+1)+"\r\n\r\n")); !errors.Is(err, ErrLimiteMensaje) {
		t.Errorf("una cabecera sin fin no se corta: %v", err)
	}
}
