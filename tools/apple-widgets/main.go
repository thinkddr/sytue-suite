// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command apple-widgets consulta o registra en App Store Connect los App ID y las
// capacidades de las extensiones WidgetKit (tools/internal/capacidades):
//
//	go run ./tools/apple-widgets [app…]               # sólo GET
//	go run ./tools/apple-widgets --registrar [app…]   # acción explícita de operador
//	go run ./tools/apple-widgets --seco [app…]        # el plan, sin llamar a Apple
//
// La consulta imprime una línea de JSON por app y sale con 1 si falta el registro
// o alguna capacidad; eso no acredita la asociación al grupo: hay que comprobar el
// perfil resultante. Con el despertar del widget en iOS (SYTUE_DESPERTAR_APPLE)
// también hace falta Push Notifications en el App ID de cada host con widget.
//
// `--seco` imprime una sola línea con los App ID de las extensiones
// (`eu.sytue.<app>.widgets`, en el orden del catálogo o en el de las apps pedidas),
// el App Group de la suite y si los hosts piden Push Notifications.
//
// Las apps tienen que tener widget y no repetirse (salida 2). Era
// apps/fyne/scripts/apple-widgets.py, con la misma salida byte a byte. Lee las
// credenciales de APP_STORE_CONNECT_ISSUER_ID, APP_STORE_CONNECT_KEY_IDENTIFIER y
// APP_STORE_CONNECT_PRIVATE_KEY; APPSTORE_API cambia la API sólo en las pruebas.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

const uso = "uso: apple-widgets [--seco | --registrar] [app ...]"

func main() {
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(ejecutar(raiz, os.Args[1:], os.LookupEnv, conectar, os.Stdout, os.Stderr))
}

// conector abre la API de App Store Connect con las credenciales del entorno.
type conector func(entorno appstore.Entorno) (capacidades.API, error)

func conectar(entorno appstore.Entorno) (capacidades.API, error) {
	cred, err := appstore.CredencialesDelEntorno(entorno)
	if err != nil {
		return nil, err
	}
	c := appstore.Nuevo(cred)
	if base, _ := entorno("APPSTORE_API"); base != "" {
		c.Base = base
	}
	return appstore.Ordenada{Ordenado: c}, nil
}

// ejecutar es el programa entero; devuelve el código de salida.
func ejecutar(raiz string, args []string, entorno appstore.Entorno, abrir conector, salida, errores io.Writer) int {
	malUso := func(mensaje string) int {
		fmt.Fprintln(errores, uso)
		fmt.Fprintln(errores, "apple-widgets: error: "+mensaje)
		return 2
	}
	seco, registrar := false, false
	var apps []string
	soloApps := false
	for _, a := range args {
		switch {
		case soloApps || !strings.HasPrefix(a, "-") || a == "-":
			apps = append(apps, a)
		case a == "--":
			soloApps = true
		case a == "--seco":
			seco = true
		case a == "--registrar":
			registrar = true
		case a == "-h" || a == "--help":
			fmt.Fprintln(salida, uso)
			return 0
		default:
			return malUso("argumento desconocido: " + a)
		}
	}
	if seco && registrar {
		return malUso("--seco y --registrar son incompatibles")
	}
	seleccion, err := seleccionar(raiz, apps)
	if err != nil {
		var deUso errorDeUso
		if errors.As(err, &deUso) {
			return malUso(err.Error())
		}
		fmt.Fprintln(errores, err)
		return 1
	}
	grupo, err := catalogo.GrupoWidgets(raiz)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	push, err := catalogo.DespertarApple(raiz)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	if seco {
		widgets := make([]string, 0, len(seleccion))
		for _, a := range seleccion {
			widgets = append(widgets, a.ID+".widgets")
		}
		fmt.Fprintln(salida, pyjson.Debe(pyjson.O("widgets", widgets, "group", grupo, "hostPush", push), false))
		return 0
	}
	return consultar(seleccion, registrar, grupo, push, entorno, abrir, salida, errores)
}

// consultar es la consulta (o, con registrar, el registro) de cada app, con las
// salidas del guion: una línea de JSON por app; un RuntimeError o KeyError de
// una app se anota y sigue con la siguiente; cualquier otro error corta.
func consultar(seleccion []*catalogo.App, registrar bool, grupo string, push bool,
	entorno appstore.Entorno, abrir conector, salida, errores io.Writer,
) int {
	cortar := func(mensaje string) int {
		fmt.Fprintln(errores, "::error::Apple Widgets: "+mensaje)
		return 1
	}
	// os.environ[...] de la clase Apple de Python: sin la variable, KeyError.
	for _, v := range []string{appstore.VarEmisor, appstore.VarClave, appstore.VarPEM} {
		if _, hay := entorno(v); !hay {
			return cortar("'" + v + "'")
		}
	}
	api, err := abrir(entorno)
	if err != nil {
		return cortar(err.Error())
	}
	var fallos, incompletas []string
	for _, app := range seleccion {
		var resultado pyjson.Objeto
		err := capacidades.Atrapar(func() {
			resultado = capacidades.Registrar(api, capacidades.App{Clave: app.Clave, ID: app.ID, Nombre: app.Nombre},
				registrar, grupo, push)
		})
		switch {
		case err == nil:
			fmt.Fprintln(salida, pyjson.Debe(resultado, false))
			if listo, _ := resultado.Valor("registrationReady"); listo != true {
				incompletas = append(incompletas, app.Clave)
			}
		case errors.Is(err, appstore.ErrClaveES256):
			// Python salía con sys.exit desde la firma del token. No se vuelca el
			// detalle: una credencial mal formada tampoco debe acabar en el log.
			fmt.Fprintln(errores, "::error::APP_STORE_CONNECT_PRIVATE_KEY no contiene una clave privada EC P-256 legible: "+
				"revisa el .p8 completo del secreto de GitHub Actions APP_STORE_CONNECT_PRIVATE_KEY")
			return 1
		case seSigue(err):
			fmt.Fprintln(errores, "::error::"+err.Error())
			fallos = append(fallos, app.Clave)
		default:
			return cortar(err.Error())
		}
	}
	if len(fallos) > 0 {
		return cortar("sin terminar: " + strings.Join(fallos, " "))
	}
	if len(incompletas) > 0 {
		return 1
	}
	return 0
}

// seSigue dice si el error de una app es de los que el guion atrapaba por app
// (RuntimeError, KeyError): los suyos y los de HTTP o red de la API.
func seSigue(err error) bool {
	var http *appstore.ErrorHTTP
	var red *appstore.ErrorRed
	return capacidades.EsExcepcion(err, capacidades.ErrRuntime, capacidades.ErrClave) ||
		errors.As(err, &http) || errors.As(err, &red)
}

// errorDeUso es una selección de apps que no vale: salida 2, como un error de argparse.
type errorDeUso string

func (e errorDeUso) Error() string { return string(e) }

// seleccionar son las apps pedidas (todas las que tienen widget si no se pide
// ninguna), en ese orden.
func seleccionar(raiz string, pedidas []string) ([]*catalogo.App, error) {
	cat, err := catalogo.Cargar(raiz)
	if err != nil {
		return nil, err
	}
	conWidget := map[string]*catalogo.App{}
	var todas []string
	for _, a := range cat.Apps {
		if a.ConWidget() {
			conWidget[a.Clave] = a
			todas = append(todas, a.Clave)
		}
	}
	if len(pedidas) == 0 {
		pedidas = todas
	}
	seleccion := make([]*catalogo.App, 0, len(pedidas))
	for i, a := range pedidas {
		if conWidget[a] == nil || slices.Contains(pedidas[:i], a) {
			return nil, errorDeUso("las apps deben pertenecer al catálogo WidgetKit y no repetirse")
		}
		seleccion = append(seleccion, conWidget[a])
	}
	return seleccion, nil
}
