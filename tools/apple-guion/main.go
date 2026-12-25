// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// apple-guion es lo que los guiones de Apple hacían con un `python3 -` en línea:
// leer y reescribir plists, mirar permisos y cabeceras Mach-O, elegir un perfil,
// acotar la subida a App Store Connect… Cada orden es uno de aquellos trozos, con
// los mismos argumentos, la misma salida, los mismos mensajes y el mismo código de
// salida (1 donde Python moría con una traza).
//
//	apple-guion derechos-base <perfil.plist> <derechos.plist> <App ID>      # empaquetar.sh firmar_ipa
//	apple-guion fusionar-derechos <derechos.plist> <adicionales.plist>      # empaquetar.sh firmar_ipa
//	apple-guion dominios-asociados <perfil.plist> <derechos.plist> <App ID> <host>
//	apple-guion permisos <.app>                                             # verificar_permisos_apple
//	apple-guion cifrado <Info.plist canónico> <Info.plist del artefacto>    # copiar_cifrado_apple
//	apple-guion minimo-ios <mínimo> <vtool -show-build> <otool -hv> [exacto|hasta]
//	apple-guion valor <plist> <clave>                                       # verificar_ios_paquete
//	apple-guion cadenas-info <locales> <Info.plist> <recursos> <clave_plist=clave>...
//	apple-guion cadenas-servicios <locales> <recursos> <clave>...
//	apple-guion perfil-candidato <App ID> <ruta> <""|mac|developerid> < perfil.plist  # apple-firma.sh perfil
//	apple-guion publicar-acotado <segundos> <orden>...                      # apple-firma.sh publicar_acotado
//	apple-guion notaria-estado <UUID> < notarytool-info.json                # apple-firma.sh sondear-notaria
//	apple-guion info-sonda <FyneApp.toml> <Info.plist>                      # apple-keychain-test.sh
//	apple-guion cifrado-xcode <raíz del repositorio>                        # ci_post_clone.sh
//
// Solo la biblioteca estándar y tools/internal: lo compilan empaquetar.sh
// (herramienta_go, también sobre el árbol de un tag) y herramientas-go.sh sin red.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// entorno es lo que una orden toma de fuera: las tres salidas, la hora y dónde está
// PlistBuddy, para que las pruebas los cambien.
type entorno struct {
	entrada         io.Reader
	salida, errores io.Writer
	ahora           func() time.Time
	variable        func(string) string
	plistBuddy      string
}

// fin es cómo acaba una orden: el código de salida y lo que se escribe en stderr
// (nada si va vacío), como el `sys.exit(…)` del original.
type fin struct {
	codigo  int
	mensaje string
}

func (f *fin) Error() string { return f.mensaje }

// salir es `sys.exit(mensaje)`: el mensaje a stderr y código 1.
func salir(mensaje string) error { return &fin{codigo: 1, mensaje: mensaje} }

type orden struct {
	args  string // uso, para el mensaje
	min   int
	max   int // -1: sin límite
	hacer func(e *entorno, args []string) error
}

var ordenes = map[string]orden{
	"derechos-base":      {"<perfil.plist> <derechos.plist> <App ID>", 3, 3, derechosBase},
	"fusionar-derechos":  {"<derechos.plist> <adicionales.plist>", 2, 2, fusionarDerechos},
	"dominios-asociados": {"<perfil.plist> <derechos.plist> <App ID> <host>", 4, 4, dominiosAsociados},
	"permisos":           {"<.app>", 1, 1, permisos},
	"cifrado":            {"<Info.plist canónico> <Info.plist del artefacto>", 2, 2, cifrado},
	"minimo-ios":         {"<mínimo> <vtool -show-build> <otool -hv> [exacto|hasta]", 3, 4, minimoIOS},
	"valor":              {"<plist> <clave>", 2, 2, valor},
	"cadenas-info":       {"<locales> <Info.plist> <recursos> <clave_plist=clave>...", 3, -1, cadenasInfo},
	"cadenas-servicios":  {"<locales> <recursos> <clave>...", 3, -1, cadenasServicios},
	"perfil-candidato":   {"<App ID> <ruta> <\"\"|mac|developerid>", 3, 3, perfilCandidato},
	"publicar-acotado":   {"<segundos> <orden>...", 2, -1, publicarAcotado},
	"notaria-estado":     {"<UUID>", 1, 1, notariaEstado},
	"info-sonda":         {"<FyneApp.toml> <Info.plist>", 2, 2, infoSonda},
	"cifrado-xcode":      {"<raíz del repositorio>", 1, 1, cifradoXcode},
}

func main() {
	e := &entorno{
		entrada: os.Stdin, salida: os.Stdout, errores: os.Stderr,
		ahora: time.Now, variable: os.Getenv, plistBuddy: "/usr/libexec/PlistBuddy",
	}
	os.Exit(correr(e, os.Args[1:]))
}

func correr(e *entorno, args []string) int {
	if len(args) == 0 {
		return uso(e, "")
	}
	o, ok := ordenes[args[0]]
	resto := args[1:]
	if !ok || len(resto) < o.min || (o.max >= 0 && len(resto) > o.max) {
		return uso(e, args[0])
	}
	err := o.hacer(e, resto)
	if err == nil {
		return 0
	}
	var f *fin
	if errors.As(err, &f) {
		if f.mensaje != "" {
			fmt.Fprintln(e.errores, f.mensaje)
		}
		return f.codigo
	}
	// Lo que en Python era una excepción sin capturar: traza en stderr y código 1.
	fmt.Fprintf(e.errores, "apple-guion %s: %v\n", args[0], err)
	return 1
}

func uso(e *entorno, nombre string) int {
	if o, ok := ordenes[nombre]; ok {
		fmt.Fprintf(e.errores, "uso: apple-guion %s %s\n", nombre, o.args)
		return 2
	}
	fmt.Fprintln(e.errores, "uso: apple-guion <orden> <argumentos…>; órdenes:")
	for _, n := range []string{
		"derechos-base", "fusionar-derechos", "dominios-asociados", "permisos", "cifrado", "minimo-ios", "valor",
		"cadenas-info", "cadenas-servicios", "perfil-candidato", "publicar-acotado", "notaria-estado", "info-sonda", "cifrado-xcode",
	} {
		fmt.Fprintf(e.errores, "  %s %s\n", n, ordenes[n].args)
	}
	return 2
}
