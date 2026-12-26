// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/erp/exportar"
	"git.sytue.eu/sytue/one/apps/nucleo/validation"
)

// El diario, el mayor y el sumas y saldos como CSV: el espejo de `lib/libro-csv.ts`, con el
// formato de la exportación de las listas y los casos de `testdata/libro_csv.json`. Los
// textos pasan por `validation.CSVSafe`, que neutraliza las fórmulas; los importes los
// escribe el programa y van tal cual, para que un negativo se pueda sumar.

func escribirCSV(cabecera []string, filas [][]string) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write(cabecera) // un bytes.Buffer no falla
	_ = w.WriteAll(filas)
	return b.Bytes()
}

// diaDelLibro es el AAAA-MM-DD de una fecha que llega como día o como instante.
func diaDelLibro(f string) string { return f[:min(len(f), len("2006-01-02"))] }

// CSVDelDiario es una fila por apunte.
func CSVDelDiario(cabecera []string, asientos []api.ERPAsiento) []byte {
	var filas [][]string
	for _, a := range asientos {
		for _, p := range a.Apuntes {
			concepto := p.Concepto
			if concepto == "" {
				concepto = a.Concepto
			}
			filas = append(filas, []string{
				diaDelLibro(a.Fecha), validation.CSVSafe(a.Diario), validation.CSVSafe(a.Ref), validation.CSVSafe(concepto),
				validation.CSVSafe(a.Estado), validation.CSVSafe(p.Cuenta), exportar.Importe(p.Debe), exportar.Importe(p.Haber),
			})
		}
	}
	return escribirCSV(cabecera, filas)
}

// CSVDelBalance es una fila por cuenta.
func CSVDelBalance(cabecera []string, b api.ERPBalance) []byte {
	filas := make([][]string, 0, len(b.Cuentas))
	for _, c := range b.Cuentas {
		filas = append(filas, []string{validation.CSVSafe(c.Cuenta), exportar.Importe(c.Debe), exportar.Importe(c.Haber), exportar.Importe(c.Saldo)})
	}
	return escribirCSV(cabecera, filas)
}

// CSVDelMayor es una fila por apunte de la cuenta.
func CSVDelMayor(cabecera []string, m api.ERPMayor) []byte {
	filas := make([][]string, 0, len(m.Apuntes))
	for _, a := range m.Apuntes {
		filas = append(filas, []string{
			diaDelLibro(a.Fecha), validation.CSVSafe(a.Ref), validation.CSVSafe(a.Concepto),
			exportar.Importe(a.Debe), exportar.Importe(a.Haber), exportar.Importe(a.Saldo),
		})
	}
	return escribirCSV(cabecera, filas)
}

// topePaginasLibro es lo más que se baja: 500 páginas de 200 asientos.
const topePaginasLibro = 500

var errDiarioRoto = errors.New("erp: el diario repite asientos o no se acaba")

// DiarioEntero baja el diario de un período de 200 en 200: cada página sigue al último
// asiento de la anterior. Si uno se repite o las páginas no se acaban, falla: un libro con
// un hueco es peor que no tenerlo.
func DiarioEntero(ctx context.Context, svc *api.ERP, desde, hasta string) ([]api.ERPAsiento, error) {
	vistos := map[string]bool{}
	var out []api.ERPAsiento
	tras := ""
	for range topePaginasLibro {
		pagina, err := svc.LibroTras(ctx, 200, desde, hasta, tras)
		if err != nil {
			return nil, err
		}
		if len(pagina) == 0 {
			return out, nil
		}
		for _, a := range pagina {
			if vistos[a.ID] {
				return nil, errDiarioRoto
			}
			vistos[a.ID] = true
			out = append(out, a)
		}
		tras = pagina[len(pagina)-1].ID
	}
	return nil, errDiarioRoto
}
