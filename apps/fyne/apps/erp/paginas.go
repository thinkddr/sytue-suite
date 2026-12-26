// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"maps"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Todas las filas de una lista, página a página: el espejo de `lib/paginas.ts`. El servicio
// da 200 como mucho por petición; quien reparte facturas por tramos o pinta un mes las
// necesita todas, y si no llegan todas tiene que DECIRLO: un total de lo que se pudo leer
// no es el total.

// TopePaginas es lo más que se lee de una vez: 25 páginas de 200.
const TopePaginas = 25

// Todas es lo leído. Completo: el servicio no dejó cursor.
type Todas struct {
	Registros []Registro
	Etiquetas map[string]string
	Completo  bool
}

// TraerTodas lee la lista entera de `f`, hasta TopePaginas.
func TraerTodas(ctx context.Context, svc *api.ERP, modelo string, f api.ERPFiltro) (Todas, error) {
	out := Todas{Etiquetas: map[string]string{}}
	// Por id: si alguien cambia una fila entre dos páginas, puede venir en las dos.
	donde := map[string]int{}
	f.Limite = 200
	for range TopePaginas {
		p, err := svc.ListarCon(ctx, modelo, f)
		if err != nil {
			return Todas{}, err
		}
		for _, r := range p.Registros {
			if i, ya := donde[r.ID]; ya {
				out.Registros[i] = r
				continue
			}
			donde[r.ID] = len(out.Registros)
			out.Registros = append(out.Registros, r)
		}
		maps.Copy(out.Etiquetas, p.Etiquetas)
		if f.Cursor = p.Siguiente; f.Cursor == "" {
			out.Completo = true
			break
		}
	}
	return out, nil
}

// TraerAbiertas son las facturas emitidas y sin cobrar (o pagar), en los estados que lo son
// y que el modelo tiene: pedir uno que no existe es un 400.
func TraerAbiertas(ctx context.Context, svc *api.ERP, m Modelo) (Todas, error) {
	out := Todas{Etiquetas: map[string]string{}, Completo: true}
	for _, estado := range estadosAbiertos {
		if !slices.ContainsFunc(m.Estados, func(e api.ERPOpcion) bool { return e.Valor == estado }) {
			continue
		}
		t, err := TraerTodas(ctx, svc, m.Clave, api.ERPFiltro{Estado: estado, Orden: "vencimiento", Asc: true})
		if err != nil {
			return Todas{}, err
		}
		out.Registros = append(out.Registros, t.Registros...)
		maps.Copy(out.Etiquetas, t.Etiquetas)
		out.Completo = out.Completo && t.Completo
	}
	return out, nil
}
