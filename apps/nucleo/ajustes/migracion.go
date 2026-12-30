// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// migrarPreferencias sólo importa preferencias antiguas cuando el contenedor común
// todavía no tiene las suyas. No copia tokens, marcas de sesión ni cerrojos. La
// publicación sin reemplazo conserva cualquier elección simultánea de otra app.
//
// De la marca de sesión sí se queda con que la hubo: sin ella, quien usaba la suite con su
// cuenta la encontraría sin cuenta al actualizar ([SinCuenta]).
func migrarPreferencias(base string, anteriores ...string) error {
	dir := filepath.Join(base, "sytue")
	destino := filepath.Join(dir, ficheroAjustes)
	if _, err := os.Stat(destino); err == nil {
		return nil
	}
	for _, anterior := range anteriores {
		origen := filepath.Join(anterior, "sytue", ficheroAjustes)
		if origen == destino {
			continue
		}
		_, sinSesion := os.Stat(filepath.Join(anterior, "sytue", ficheroSesion))
		preferencias := Ajustes{Tema: "claro"}
		datos, err := os.ReadFile(origen)
		if err == nil {
			preferencias = Ajustes{}
			err = json.Unmarshal(datos, &preferencias)
		}
		if err != nil {
			if sinSesion != nil {
				continue
			}
			preferencias = Ajustes{Tema: "claro"}
		}
		if sinSesion == nil {
			preferencias.Modo = ModoCuenta
		}
		// Sólo preferencias conocidas: un campo histórico desconocido no debe
		// terminar en el contenedor compartido con extensiones.
		datos, err = json.Marshal(preferencias)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dir, permisoCarpeta); err != nil {
			return err
		}
		return escribirEntero(destino, datos, true)
	}
	return nil
}
