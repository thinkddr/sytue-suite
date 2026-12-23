// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/erp/catalogo"
)

// ValorDeFiltro es el `valor` de una lista acotada por un campo (`?campo=&valor=`) con la
// MISMA forma con la que se guarda ese campo: un entero para el dinero y los enteros, un
// booleano, y texto para lo demás. Sin esto, acotar por un importe o por un sí o no se
// comparaba con un texto y no encontraba nunca nada.
//
// La comparación es de IGUALDAD: el NIF y el correo se guardan tal como se escriben
// (`ValorDeCampo` solo recorta y sanea), así que aquí tampoco se les cambia nada.
//
// ok es falso si el texto no puede ser un valor de ese campo («doce» en un entero): no
// hay ningún registro que lo tenga, y quien llama lo dice como lista vacía o como error.
func ValorDeFiltro(f catalogo.Campo, texto string) (valor any, ok bool) {
	texto = strings.TrimSpace(texto)
	crudo := json.RawMessage(texto)
	switch f.Tipo {
	case catalogo.TipoEntero, catalogo.TipoDinero, catalogo.TipoBooleano:
	case catalogo.TipoDecimal:
		// Con o sin comillas da lo mismo: `valorDecimal` devuelve siempre el texto canónico.
		crudo, _ = json.Marshal(texto)
	default:
		// Sin las reglas de longitud o de formato: aquí se busca, no se guarda.
		return texto, true
	}
	v, err := ValorDeCampo(f, crudo)
	return v, err == nil
}
