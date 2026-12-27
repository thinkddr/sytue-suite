// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func TestImportarSimularYDeshacer(t *testing.T) {
	ctx := context.Background()
	e, alm := abrir(t, t.TempDir())
	defer func() { _ = alm.Cerrar() }()
	previo, err := e.Crear(ctx, "contacto", map[string]any{"nombre": "Viejo", "tipo": "persona", "externo_id": "x-1"})
	if err != nil {
		t.Fatal(err)
	}
	csv := []byte("Nombre;Tipo;externo_id;Fax\nAna López;Persona;;1\nOtro;marciano;;\nNuevo nombre;organizacion;x-1;\n")

	// La vista previa cuenta lo que pasaría y no escribe nada.
	sim, err := e.ImportarCon(ctx, "contacto", csv, false, api.ERPOpcionesImportacion{Simular: true})
	if err != nil || !sim.Simulacion || sim.ID != "" || sim.Creados != 1 || sim.Actualizados != 1 || len(sim.Fallos) != 1 ||
		sim.Fallos[0].Fila != 3 || len(sim.Ignoradas) != 1 || sim.Ignoradas[0] != "Fax" {
		t.Fatalf("simular: %v %+v", err, sim)
	}
	if pag, _ := e.ListarCon(ctx, "contacto", api.ERPFiltro{}); len(pag.Registros) != 1 {
		t.Fatalf("simular no escribe: %d", len(pag.Registros))
	}

	res, err := e.ImportarCon(ctx, "contacto", csv, false, api.ERPOpcionesImportacion{Fichero: "contactos.csv"})
	if err != nil || res.ID == "" || res.Creados != 1 || res.Actualizados != 1 || res.Filas != 3 {
		t.Fatalf("importar: %v %+v", err, res)
	}
	if r, _ := e.Obtener(ctx, "contacto", previo.ID); r.Etiqueta != "Nuevo nombre" || r.Data["tipo"] != "organizacion" {
		t.Fatalf("actualizar por externo_id: %+v", r)
	}
	// Una relación por su NOMBRE.
	if res, err := e.Importar(ctx, "factura_venta", []byte("cliente,fecha,base\nana lopez,04/03/2026,\"1.234,56\"\n"), false); err != nil || res.Creados != 1 {
		t.Fatalf("relación por nombre: %v %+v", err, res)
	}

	rev, err := e.RevertirImportacion(ctx, res.ID)
	if err != nil || rev.Borrados != 1 || rev.Restaurados != 1 || rev.Intactos != 0 {
		t.Fatalf("revertir: %v %+v", err, rev)
	}
	if r, _ := e.Obtener(ctx, "contacto", previo.ID); r.Etiqueta != "Viejo" || r.Data["tipo"] != "persona" {
		t.Fatalf("deshacer devuelve lo que había: %+v", r)
	}
	if _, err := e.RevertirImportacion(ctx, res.ID); codigo(err) != "ya_revertida" {
		t.Fatalf("revertir dos veces: %v", err)
	}
}

func TestImportarFechaHoraEnZonaYBuscarPorRef(t *testing.T) {
	ctx := context.Background()
	cat, obl, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	alm, err := Abrir(t.TempDir(), cat)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = alm.Cerrar() }()
	s := NuevoServidor(cat, obl, alm)
	e := api.NewERP(Base, nil, s.Cliente(), "es")

	// Importar CSV con fechas con hora sin zona usando ?tz=Europe/Madrid:
	// invierno (+01:00) y verano (+02:00), frente a RFC3339 explícito (Z).
	csv := "nombre,fecha_inicio,fecha_fin\n" +
		"Invierno,2026-01-15 10:00,2026-01-15 12:00\n" +
		"Verano,2026-07-15 10:00,2026-07-15T10:00:00Z\n"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, Base+"/api/v1/evento/importar?tz=Europe/Madrid", strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "text/csv")
	resp, err := s.Cliente().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("importar eventos: %d", resp.StatusCode)
	}
	pag, err := e.ListarCon(ctx, "evento", api.ERPFiltro{})
	if err != nil || len(pag.Registros) != 2 {
		t.Fatalf("eventos = %d, err = %v", len(pag.Registros), err)
	}
	porNombre := map[string]map[string]any{}
	for _, r := range pag.Registros {
		porNombre[r.Etiqueta] = r.Data
	}
	if got := porNombre["Invierno"]["fecha_inicio"]; got != "2026-01-15T09:00:00Z" {
		t.Errorf("Invierno inicio = %v, quiero 2026-01-15T09:00:00Z", got)
	}
	if got := porNombre["Verano"]["fecha_inicio"]; got != "2026-07-15T08:00:00Z" {
		t.Errorf("Verano inicio = %v, quiero 2026-07-15T08:00:00Z", got)
	}
	if got := porNombre["Verano"]["fecha_fin"]; got != "2026-07-15T10:00:00Z" {
		t.Errorf("Verano fin RFC3339 = %v, quiero 2026-07-15T10:00:00Z", got)
	}

	// BuscarPorEtiqueta encuentra por etiqueta (sin tildes), por ref y rechaza vacío.
	cli, err := e.Crear(ctx, "contacto", map[string]any{"nombre": "Ana López", "tipo": "persona"})
	if err != nil {
		t.Fatal(err)
	}
	fac, err := e.Crear(ctx, "factura_venta", map[string]any{"cliente": cli.ID, "fecha": "2026-05-04", "base": 1000})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := alm.BuscarPorEtiqueta(ctx, "contacto", "ana lopez"); err != nil || got != cli.ID {
		t.Errorf("por etiqueta: %q %v", got, err)
	}
	if got, err := alm.BuscarPorEtiqueta(ctx, "factura_venta", strings.ToLower(fac.Ref)); err != nil || got != fac.ID {
		t.Errorf("por ref: %q %v", got, err)
	}
	if _, err := alm.BuscarPorEtiqueta(ctx, "contacto", "   "); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("vacío: %v, quiero ErrNoEncontrado", err)
	}
}
