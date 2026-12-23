// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"fmt"
	"maps"
	"strings"
)

// DatosRectificativa son los del BORRADOR que rectifica por entero la factura `id`: el
// mismo cliente, tipo y régimen de IVA, y sus importes en negativo. No copia lo que es de
// la otra —su vencimiento, su cobro, su pedido, sus notas—: quien lo revisa lo pone.
//
// Solo se rectifica una factura emitida: un borrador se corrige y una anulada ya no vale.
func DatosRectificativa(estado string, orig map[string]any, id, fecha string) (map[string]any, error) {
	if estado == "" || estado == "borrador" || estado == "anulado" {
		return nil, fmt.Errorf("solo se rectifica una factura emitida: %w", ErrDatos)
	}
	data := map[string]any{"fecha": fecha, "rectifica": id}
	for _, k := range []string{"cliente", "tipo_factura", "regimen_iva"} {
		if v, ok := orig[k]; ok {
			data[k] = v
		}
	}
	for _, k := range []string{"base", "iva", "total"} {
		if orig[k] == nil {
			continue
		}
		c, err := Centimos(orig, k)
		if err != nil {
			return nil, err
		}
		data[k] = -c
	}
	return data, nil
}

// LineaRectificativa es la línea que resta `linea` en la factura nueva: la misma, con la
// cantidad en negativo. El precio se queda como se vendió.
func LineaRectificativa(linea map[string]any, factura string) (map[string]any, error) {
	data := maps.Clone(linea)
	cantidad := textoDe(linea["cantidad"])
	switch sin, negativa := strings.CutPrefix(cantidad, "-"); {
	case cantidad == "":
		return nil, fmt.Errorf("la línea «%s» no tiene cantidad: %w", textoDe(linea["descripcion"]), ErrDatos)
	case negativa:
		data["cantidad"] = sin
	case strings.Trim(cantidad, "0.") != "": // el cero no tiene signo
		data["cantidad"] = "-" + cantidad
	}
	data["factura"] = factura
	return data, nil
}
