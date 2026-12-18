// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): en Enviados, Borradores y Salida la fila dice a quién
// va. Quien manda lo que hay ahí es siempre quien mira, y la lista era una columna
// entera con su propio nombre y su propio avatar: no se distinguía un correo de otro
// sin abrirlo. Ahora dice «Para: …» con todos los destinatarios (Para, CC y CCO) y
// lleva el avatar del primero; sin destinatarios (un borrador a medias), el remitente.
//
// Vigila la regla (`QuienDeLaFila`), que la bandeja la enciende al entrar en Enviados
// y la apaga al volver a Recibidos o al buscar, y la fila pintada. Web:
// `fila-saliente.test.tsx`.

func TestQuienDeLaFilaEsLaDeLaWeb(t *testing.T) {
	tr := traductor(t)
	yo := []Direccion{{Nombre: "Ada Lovelace", Correo: "ada@ejemplo.eu"}}
	ana := Direccion{Nombre: "Ana Martín", Correo: "ana@obra.eu"}
	luis := Direccion{Correo: "luis@proveedor.es"}
	for _, c := range []struct {
		motivo                string
		m                     Mensaje
		saliente              bool
		texto, avatar, correo string
	}{
		{
			"lo que sale",
			Mensaje{De: yo, Para: []Direccion{ana}, CC: []Direccion{luis}},
			true,
			"Para: Ana Martín, luis@proveedor.es", "Ana Martín", "ana@obra.eu",
		},
		{
			"solo con copia oculta",
			Mensaje{De: yo, CCO: []Direccion{luis}},
			true,
			"Para: luis@proveedor.es", "luis@proveedor.es", "luis@proveedor.es",
		},
		{
			"un borrador sin destinatarios",
			Mensaje{De: yo},
			true,
			"Ada Lovelace", "Ada Lovelace", "ada@ejemplo.eu",
		},
		{
			"lo que entra",
			Mensaje{De: []Direccion{ana}, Para: yo},
			false,
			"Ana Martín", "Ana Martín", "ana@obra.eu",
		},
	} {
		texto, avatar, correo := QuienDeLaFila(tr, c.m, c.saliente)
		if texto != c.texto || avatar != c.avatar || correo != c.correo {
			t.Errorf("%s: %q · %q · %q", c.motivo, texto, avatar, correo)
		}
	}
}

func TestEnLoQueSaleLaFilaDiceAQuienVa(t *testing.T) {
	s := servicioConTodas()
	s.carpetas = append(s.carpetas, api.Mailbox{ID: "se", Name: "Sent", Role: "sent"})
	enviado := sobre("s1", "hs1", "se", "Presupuesto", true, time.Hour)
	enviado.From, enviado.FromName = "ada@example.org", "Ada Lovelace"
	enviado.To, enviado.Cc = []string{"ana@obra.eu"}, []string{"luis@proveedor.es"}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))

	if rolSaliente(b.P.Bandeja.Rol) {
		t.Fatal("Recibidos se pinta como lo que sale")
	}
	s.paginas = map[string][]api.MailMessage{"": {enviado}}
	s.siguiente = nil
	b.ElegirCarpeta(Carpeta{ID: "se", Nombre: "Sent", Rol: "sent"})
	if !rolSaliente(b.P.Bandeja.Rol) {
		t.Fatal("Enviados no dice a quién va cada correo")
	}
	f := NuevaFilaConversacion()
	b.P.Bandeja.rellenar(f, 0, b.P.Bandeja.Conversaciones[0])
	if f.Remitente != "Para: ana@obra.eu, luis@proveedor.es" {
		t.Errorf("la fila de Enviados dice %q", f.Remitente)
	}
	test.NewTempWindow(t, f).Resize(fyne.NewSize(320, 90))
	if r := test.WidgetRenderer(f).(*filaRenderer); r.avatar.Nombre != "ana@obra.eu" {
		t.Errorf("el avatar es el de %q y no el del primer destinatario", r.avatar.Nombre)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-enviados-para")

	b.buscarYa("presupuesto")
	if rolSaliente(b.P.Bandeja.Rol) {
		t.Error("una búsqueda desde Enviados se pinta como lo que sale")
	}
}
