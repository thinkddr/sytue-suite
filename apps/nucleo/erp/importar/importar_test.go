// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package importar

import (
	"context"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/erp/catalogo"
)

// Lo que rompe una importación en silencio no es el parser de CSV, es la
// lectura de lo que hay dentro: un «1.234,56» leído como 1.23 es una factura
// cien veces más barata sin ningún error.
func TestDecimalCanonico(t *testing.T) {
	casos := []struct{ entrada, quiero string }{
		{"1.234,56", "1234.56"},
		{"1,234.56", "1234.56"},
		{"1234,56", "1234.56"},
		{"1234.56", "1234.56"},
		{"1.234.567,89", "1234567.89"},
		{"1,234,567.89", "1234567.89"},
		{"1.234.567", "1234567"},
		{"12,5", "12.5"},
		{"12", "12"},
		{"-1.234,5", "-1234.5"},
		{" 99,00 € ", "99.00"},
		{"1,234", "1.234"},
	}
	for _, c := range casos {
		if got := decimalCanonico(c.entrada); got != c.quiero {
			t.Errorf("decimalCanonico(%q) = %q, quiero %q", c.entrada, got, c.quiero)
		}
	}
}

func TestFechaISO(t *testing.T) {
	for entrada, quiero := range map[string]string{
		"2026-04-20": "2026-04-20", "20/04/2026": "2026-04-20", "20-04-2026": "2026-04-20",
		"20.04.2026": "2026-04-20", "2026/04/20": "2026-04-20",
	} {
		if got, err := fechaISO(entrada); err != nil || got != quiero {
			t.Errorf("fechaISO(%q) = %q, %v", entrada, got, err)
		}
	}
	if _, err := fechaISO("ayer"); err == nil {
		t.Error("una fecha ilegible debe fallar")
	}
}

func TestSeparadorDe(t *testing.T) {
	if s := separadorDe([]byte("nombre;correo;telefono\na;b;c\n")); s != ';' {
		t.Errorf("punto y coma: %q", s)
	}
	if s := separadorDe([]byte("nombre,correo\n")); s != ',' {
		t.Errorf("coma: %q", s)
	}
	if s := separadorDe([]byte("nombre\tcorreo\n")); s != '\t' {
		t.Errorf("tabulador: %q", s)
	}
	if s := separadorDe([]byte("nombre\n")); s != ',' {
		t.Errorf("sin separador cae a coma: %q", s)
	}
}

// La cabecera casa por clave O por rótulo traducido, y lo que no casa se
// devuelve por su nombre: es lo que ve quien importa para saber qué se perdió.
func TestCasarColumnas(t *testing.T) {
	cat, err := catalogo.Cargar()
	if err != nil {
		t.Fatal(err)
	}
	m, _ := cat.Modelo("contacto")
	vista := cat.VistaModelo(m, "es")
	cols, ignoradas := casarColumnas([]string{"Nombre", "correo", "Teléfono", "Fax", "externo_id", "Estado", "nombre"}, m, vista)
	claves := []string{}
	for _, c := range cols {
		if c.especial != "" {
			claves = append(claves, "*"+c.especial)
		} else {
			claves = append(claves, c.campo.Clave)
		}
	}
	quiero := []string{"nombre", "correo", "telefono", "*externo_id", "*estado"}
	if len(claves) != len(quiero) {
		t.Fatalf("columnas = %v, quiero %v (ignoradas %v)", claves, quiero, ignoradas)
	}
	for i := range quiero {
		if claves[i] != quiero[i] {
			t.Errorf("columna %d = %q, quiero %q", i, claves[i], quiero[i])
		}
	}
	// «Fax» no existe y el segundo «nombre» está repetido: ambos fuera.
	if len(ignoradas) != 2 || ignoradas[0] != "Fax" || ignoradas[1] != "nombre" {
		t.Errorf("ignoradas = %v", ignoradas)
	}
	// Un modelo sin `externo_id` no puede actualizar por él: la columna se ignora.
	gasto, _ := cat.Modelo("gasto")
	_, ignoradas = casarColumnas([]string{"externo_id", "Descripción"}, gasto, cat.VistaModelo(gasto, "es"))
	if len(ignoradas) != 1 || ignoradas[0] != "externo_id" {
		t.Errorf("externo_id en un modelo que no lo declara: ignoradas = %v", ignoradas)
	}
}

func TestConversorDeValores(t *testing.T) {
	cat, _ := catalogo.Cargar()
	m, _ := cat.Modelo("contacto")
	c := &conversor{vista: cat.VistaModelo(m, "es")}
	ctx := context.Background()
	campo := func(clave string) *catalogo.CampoVista {
		for i := range c.vista.Campos {
			if c.vista.Campos[i].Clave == clave {
				return &c.vista.Campos[i]
			}
		}
		t.Fatalf("sin campo %s", clave)
		return nil
	}
	// Selección por valor o por rótulo, sin distinguir mayúsculas.
	for _, entrada := range []string{"persona", "Persona", "PERSONA"} {
		if v, err := c.valor(ctx, campo("tipo"), entrada); err != nil || v != "persona" {
			t.Errorf("tipo %q = %v, %v", entrada, v, err)
		}
	}
	if _, err := c.valor(ctx, campo("tipo"), "marciano"); err == nil {
		t.Error("una opción inexistente debe fallar")
	}
	if v, err := c.valor(ctx, campo("nombre"), "  ACME  "); err != nil || v != "  ACME  " {
		t.Errorf("texto se pasa tal cual (lo recorta Validar): %v %v", v, err)
	}
	if v, err := c.valor(ctx, campo("empresa"), "5f2b3f2e-6a7c-4a1d-9d3e-1c2b3a4d5e6f"); err != nil || v != "5f2b3f2e-6a7c-4a1d-9d3e-1c2b3a4d5e6f" {
		t.Errorf("un UUID de relación pasa sin consultar: %v %v", v, err)
	}
}

func TestFechaHoraConZonaYHorarioDeVerano(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	canarias, err := time.LoadLocation("Atlantic/Canary")
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre  string
		entrada string
		zona    *time.Location
		quiero  string
	}{
		// Invierno en Madrid (CET, UTC+1) y verano en Madrid (CEST, UTC+2).
		{"Madrid invierno espacio", "2026-01-15 10:30", madrid, "2026-01-15T09:30:00Z"},
		{"Madrid invierno T", "2026-01-15T10:30", madrid, "2026-01-15T09:30:00Z"},
		{"Madrid invierno dd/mm/aaaa", "15/01/2026 10:30", madrid, "2026-01-15T09:30:00Z"},
		{"Madrid invierno segundos", "2026-01-15 10:30:45", madrid, "2026-01-15T09:30:45Z"},
		{"Madrid verano DST", "2026-07-15 10:30", madrid, "2026-07-15T08:30:00Z"},
		{"Madrid verano dd/mm/aaaa segundos", "15/07/2026 10:30:15", madrid, "2026-07-15T08:30:15Z"},
		// Canarias: invierno WET (UTC+0), verano WEST (UTC+1).
		{"Canarias invierno", "2026-01-15 10:30", canarias, "2026-01-15T10:30:00Z"},
		{"Canarias verano", "2026-07-15 10:30", canarias, "2026-07-15T09:30:00Z"},
		// Nueva York: invierno EST (UTC-5), verano EDT (UTC-4).
		{"Nueva York invierno", "2026-01-15 10:30", ny, "2026-01-15T15:30:00Z"},
		{"Nueva York verano", "2026-07-15 10:30", ny, "2026-07-15T14:30:00Z"},
		// Sin zona pasada (nil): cae a Europe/Madrid, no a UTC.
		{"nil usa defecto Madrid verano", "2026-07-15 10:30", nil, "2026-07-15T08:30:00Z"},
		// RFC3339 explícito conserva su propio desfase aunque la zona sea otra.
		{"RFC3339 Z no se desplaza", "2026-07-15T10:30:00Z", madrid, "2026-07-15T10:30:00Z"},
		{"RFC3339 +02:00", "2026-07-15T10:30:00+02:00", ny, "2026-07-15T08:30:00Z"},
		{"RFC3339 -05:00", "2026-01-15T10:30:00-05:00", madrid, "2026-01-15T15:30:00Z"},
		{"RFC3339 con milisegundos", "2026-07-15T08:30:00.000Z", madrid, "2026-07-15T08:30:00Z"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := fechaHoraISO(c.entrada, c.zona)
			if err != nil || got != c.quiero {
				t.Errorf("fechaHoraISO(%q, %v) = %q, %v; quiero %q", c.entrada, c.zona, got, err, c.quiero)
			}
		})
	}
	if _, err := fechaHoraISO("mañana a las 10", madrid); err == nil {
		t.Error("una fecha y hora ilegible debe fallar")
	}
}

func TestLeerEnZonaCSV(t *testing.T) {
	cat, err := catalogo.Cargar()
	if err != nil {
		t.Fatal(err)
	}
	m, ok := cat.Modelo("evento")
	if !ok {
		t.Fatal("modelo evento ausente")
	}
	madrid, _ := time.LoadLocation("Europe/Madrid")
	csv := []byte("nombre,fecha_inicio,fecha_fin\n" +
		"Invierno,2026-01-15 10:00,15/01/2026 12:00\n" +
		"Verano,2026-07-15 10:00,2026-07-15T10:00:00Z\n")
	res, err := LeerEn(context.Background(), csv, m, cat.VistaModelo(m, "es"), 100, madrid, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fallos) != 0 || len(res.Filas) != 2 {
		t.Fatalf("filas=%d fallos=%+v", len(res.Filas), res.Fallos)
	}
	if got := res.Filas[0].Data["fecha_inicio"]; got != "2026-01-15T09:00:00Z" {
		t.Errorf("invierno inicio = %v, quiero 2026-01-15T09:00:00Z", got)
	}
	if got := res.Filas[0].Data["fecha_fin"]; got != "2026-01-15T11:00:00Z" {
		t.Errorf("invierno fin = %v, quiero 2026-01-15T11:00:00Z", got)
	}
	if got := res.Filas[1].Data["fecha_inicio"]; got != "2026-07-15T08:00:00Z" {
		t.Errorf("verano inicio = %v, quiero 2026-07-15T08:00:00Z", got)
	}
	if got := res.Filas[1].Data["fecha_fin"]; got != "2026-07-15T10:00:00Z" {
		t.Errorf("verano fin RFC3339 = %v, quiero 2026-07-15T10:00:00Z", got)
	}
}

func TestZonaDeYPais(t *testing.T) {
	if got := ZonaDePais("ES", "28013").String(); got != "Europe/Madrid" {
		t.Errorf("ES 28013 = %q", got)
	}
	if got := ZonaDePais("ES", "35001").String(); got != "Atlantic/Canary" {
		t.Errorf("ES 35001 = %q", got)
	}
	if got := ZonaDePais("ES", "38001").String(); got != "Atlantic/Canary" {
		t.Errorf("ES 38001 = %q", got)
	}
	if got := ZonaDePais("PT", "1100-001").String(); got != "Europe/Lisbon" {
		t.Errorf("PT = %q", got)
	}
	if got := ZonaDe("Local", time.UTC); got != time.UTC {
		t.Errorf("ZonaDe(Local, UTC) = %v, quiero respaldo UTC", got)
	}
	if got := ZonaDe("Zona/Inventada", nil).String(); got != "Europe/Madrid" {
		t.Errorf("ZonaDe inválida sin respaldo = %q", got)
	}
}
