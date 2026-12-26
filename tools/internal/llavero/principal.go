// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import (
	"fmt"
	"io"
	"syscall"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Acciones son las órdenes de apple-llavero, como las `choices` de
// apple_llavero.py, más `verificar-publicos`, que solo comprueba las huellas.
var Acciones = []string{"crear", "ruta", "cli", "importar", "publicos", "instalar-perfil", "limpiar", "verificar-publicos"}

// Accion ejecuta una orden y devuelve su error (un *ErrorLlavero con el
// motivo, o el fallo que en Python era otra excepción).
func (l *Llavero) Accion(accion string, argumentos []string) (err error) {
	defer atrapar(&err)
	switch accion {
	case "crear":
		l.crear()
	case "limpiar":
		l.limpiar()
	case "ruta":
		c := l.cargar()
		l.validarLlavero(c.estado, c.llavero)
		fmt.Fprintln(l.salida(), c.llavero)
	case "cli":
		l.ejecutarCLI(argumentos)
	case "publicos":
		l.publicos(argumentos)
	case "verificar-publicos":
		verificarPublicos(argumentos)
	case "instalar-perfil":
		exigir(len(argumentos) == 2, "faltan_perfil_o_appid")
		l.instalarPerfil(argumentos[0], argumentos[1])
	case "importar":
		exigir(len(argumentos) >= 2, "faltan_certificados_o_herramientas")
		l.importar(argumentos[0], argumentos[1:])
	default:
		return fmt.Errorf("acción desconocida: %s", accion)
	}
	return nil
}

const uso = "uso: apple-llavero {crear,ruta,cli,importar,publicos,instalar-perfil,limpiar,verificar-publicos} ..."

// Principal es la orden entera: umask 077, la acción y, si falla, el JSON de
// parada en stderr (nunca material sensible) y 1. Sin acción válida, 2.
func Principal(l *Llavero, args []string, errores io.Writer) int {
	syscall.Umask(0o077)
	valida := false
	if len(args) > 0 {
		for _, a := range Acciones {
			valida = valida || a == args[0]
		}
	}
	if !valida {
		fmt.Fprintln(errores, uso)
		return 2
	}
	if err := l.Accion(args[0], args[1:]); err != nil {
		fmt.Fprintln(errores, pyjson.Debe(pyjson.O("status", "owned_keychain_operation_stopped", "reason", TipoDeError(err)), false))
		return 1
	}
	return 0
}
