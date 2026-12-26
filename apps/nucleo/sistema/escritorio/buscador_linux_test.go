// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

// Lo que preguntan GNOME Shell y KRunner, con sus firmas, de punta a punta por un bus.
func TestLaBusquedaPorElBus(t *testing.T) {
	const id, enlace = "eu.sytue.office.hub", "sytueoffice-notes:/abrir?clase=nota&id=1"
	abiertas := make(chan string, 4)
	conn := busPropio(t)
	err := exportarBusqueda(conn, id, nuevoBuscador(Busqueda{
		Buscar: func(q string) []Hallazgo {
			if q != "lista compra" {
				return nil
			}
			return []Hallazgo{{Titulo: "Lista de la compra", Detalle: "Casa", URL: enlace}}
		},
		Abrir: func(u string) { abiertas <- "abrir " + u },
		Ver:   func(q string) { abiertas <- "ver " + q },
	}))
	if err != nil {
		t.Fatal(err)
	}
	// La firma se lee de la cabecera, que es lo que ve quien pregunta: en el cuerpo ya
	// descodificado godbus deja cada estructura en un []any, y la suya sale siempre «av».
	var firma atomic.Value
	quien, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"), dbus.WithIncomingInterceptor(func(m *dbus.Message) {
		if m.Type == dbus.TypeMethodReply {
			f, _ := m.Headers[dbus.FieldSignature].Value().(dbus.Signature)
			firma.Store(f.String())
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = quien.Close() })
	o := quien.Object(conn.Names()[0], rutaDeBusqueda(id))
	pide := func(metodo string, args ...any) *dbus.Call {
		t.Helper()
		c := o.Call(metodo, 0, args...)
		if c.Err != nil {
			t.Fatalf("%s: %v", metodo, c.Err)
		}
		return c
	}
	var ids []string
	if err := pide(gnomeBusqueda+".GetInitialResultSet", []string{"lista", "compra"}).Store(&ids); err != nil || len(ids) != 1 {
		t.Fatalf("GNOME: %q %v", ids, err)
	}
	var metas []map[string]dbus.Variant
	if err := pide(gnomeBusqueda+".GetResultMetas", ids).Store(&metas); err != nil || len(metas) != 1 || metas[0]["name"].Value() != "Lista de la compra" {
		t.Fatalf("GNOME: %v %v", metas, err)
	}
	pide(gnomeBusqueda+".ActivateResult", ids[0], []string{"lista"}, uint32(0))
	if got := <-abiertas; got != "abrir "+enlace {
		t.Errorf("GNOME abre %q", got)
	}
	pide(gnomeBusqueda+".LaunchSearch", []string{"lista", "compra"}, uint32(0))
	if got := <-abiertas; got != "ver lista compra" {
		t.Errorf("GNOME enseña %q", got)
	}
	c := pide(kdeBusqueda+".Match", "lista compra")
	if f := firma.Load(); f != "a(sssida{sv})" {
		t.Errorf("KRunner espera a(sssida{sv}) y sale %s", f)
	}
	var rs []resultadoKDE
	if err := c.Store(&rs); err != nil || len(rs) != 1 || rs[0].Texto != "Lista de la compra" || rs[0].Propiedades["subtext"].Value() != "Casa" {
		t.Fatalf("KRunner: %+v %v", rs, err)
	}
	pide(kdeBusqueda+".Run", rs[0].ID, "")
	if got := <-abiertas; got != "abrir "+enlace {
		t.Errorf("KRunner abre %q", got)
	}
	var una []resultadoKDE
	if err := pide(kdeBusqueda+".Match", "l").Store(&una); err != nil || len(una) != 0 {
		t.Errorf("con una letra salen %d: %v", len(una), err)
	}
	pide(kdeBusqueda + ".Actions")
	if f := firma.Load(); f != "a(sss)" {
		t.Errorf("las acciones son %s", f)
	}
}
