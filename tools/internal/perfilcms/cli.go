// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfilcms

import (
	"fmt"
	"io"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// Lector lee y autentica el perfil de un fichero: DesdeArchivo en producción;
// el doble de pruebas (tools/apple-perfil/doble) lo cambia por LeerPlist.
type Lector func(ruta, plataforma string) (any, error)

// Principal es la CLI de apple_perfil.py, con sus códigos de salida:
//
//	decodificar <fichero> <plataforma>
//	    escribe en stdout el plist autenticado (plistlib.dumps).
//	verificar <fichero> <appid> <plataforma> <grupo> [protección [llavero [derechos]]]
//	    imprime «perfil válido: <appid> (<plataforma>)».
//
// Cualquier fallo es una sola línea ::error:: en stderr y el código 1. El motivo
// es siempre un texto fijo de este paquete, nunca datos del perfil: decir QUÉ
// derecho falta no publica nada de terceros, y sin él un «no autoriza» de 31
// perfiles no dice qué hay que cambiar en Apple (2026-11-05). Un error de
// OpenSSL, del fichero o de la configuración nunca publica certificados,
// payload, rutas ni detalles no controlados.
func Principal(argumentos []string, salida, errores io.Writer, leer Lector) int {
	err := principal(argumentos, salida, leer)
	if err == nil {
		return 0
	}
	mensaje := "perfil CMS o derechos no válidos"
	if invalido, ok := err.(*Invalido); ok { //nolint:errorlint // solo el motivo propio, nunca uno envuelto en otro error.
		mensaje += ": " + invalido.Motivo
		if invalido.Motivo == "openssl3_required" {
			mensaje = "se requiere OpenSSL 3 existente"
		}
	}
	_, _ = fmt.Fprintln(errores, "::error::"+mensaje)
	return 1
}

func principal(argumentos []string, salida io.Writer, leer Lector) error {
	if len(argumentos) == 0 {
		return &Invalido{"profile_command_required"}
	}
	switch argumentos[0] {
	case "decodificar":
		if len(argumentos) != 3 {
			return &Invalido{"profile_decode_arguments_invalid"}
		}
		perfil, err := leer(argumentos[1], argumentos[2])
		if err != nil {
			return err
		}
		datos, err := plist.Escribir(perfil)
		if err != nil {
			return err
		}
		_, _ = salida.Write(datos)
		return nil
	case "verificar":
		if len(argumentos) < 5 || len(argumentos) > 8 {
			return &Invalido{"profile_verify_arguments_invalid"}
		}
		ruta, appid, plataforma, grupo := argumentos[1], argumentos[2], argumentos[3], argumentos[4]
		opcionales := append(append([]string{}, argumentos[5:]...), make([]string, 8-len(argumentos))...)
		perfil, err := leer(ruta, plataforma)
		if err != nil {
			return err
		}
		fyne, err := DirFyne()
		if err != nil {
			return err
		}
		if err := ValidarDerechos(perfil, appid, plataforma, grupo, opcionales[0], opcionales[1], opcionales[2], fyne); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(salida, "perfil válido: "+appid+" ("+plataforma+")")
		return nil
	}
	return &Invalido{"profile_command_invalid"}
}
