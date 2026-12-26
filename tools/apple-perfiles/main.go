// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command apple-perfiles consulta o prepara los perfiles de aprovisionamiento de
// Apple para los hosts y las extensiones nativas de la suite (antes
// apps/fyne/scripts/apple-perfiles.py, con las mismas opciones, salidas y
// códigos).
//
// Por defecto solo consulta la API. --preparar reutiliza una identidad válida
// del llavero efímero y crea perfiles, nunca certificados, App IDs ni
// capacidades. Con --solo-existentes solo reutiliza y guarda perfiles válidos
// ya emitidos; la ausencia de uno compatible es un error y el cliente solo admite
// GET. Antes de prepararlos hay que asociar el App Group real en Developer
// Portal; ningún perfil se guarda si no autoriza todos los derechos que se van a
// firmar. --comprobar-recibo valida el JSONL del preparador contra todos los
// destinos del catálogo sin API ni llavero; --seco muestra el plan.
//
// Se ejecuta desde el checkout (busca su raíz subiendo desde el directorio
// actual). Cada App ID imprime una línea de JSON; sale con 1 si alguno no tiene
// perfil y con 2 ante un argumento que no vale.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/perfiles"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// API es lo que se usa de App Store Connect (perfiles.API).
type API = perfiles.API

// programa es la CLI del guion: el Programa de perfiles con sus salidas y la
// conexión a la API, que las pruebas sustituyen.
type programa struct {
	*perfiles.Programa
	salida   io.Writer
	errores  io.Writer
	conectar func(entorno appstore.Entorno, soloExistentes bool) (API, error)
}

func main() {
	base, err := perfiles.DesdeCheckout()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p := &programa{Programa: base, salida: os.Stdout, errores: os.Stderr, conectar: conectar}
	os.Exit(p.principal(os.Args[1:]))
}

// conectar abre App Store Connect con las credenciales del entorno; con
// soloExistentes, un cliente que solo admite GET sin cuerpo.
func conectar(entorno appstore.Entorno, soloExistentes bool) (API, error) {
	// os.environ[...] de la clase Apple de Python: sin la variable, KeyError.
	for _, v := range []string{appstore.VarEmisor, appstore.VarClave, appstore.VarPEM} {
		if _, hay := entorno(v); !hay {
			return nil, &capacidades.Excepcion{Tipo: capacidades.ErrClave, Mensaje: "'" + v + "'"}
		}
	}
	cred, err := appstore.CredencialesDelEntorno(entorno)
	if err != nil {
		return nil, err
	}
	c := appstore.Nuevo(cred)
	if base, _ := entorno("APPSTORE_API"); base != "" {
		c.Base = base
	}
	var o appstore.Ordenado = c
	if soloExistentes {
		o = soloLectura{c}
	}
	return appstore.Ordenada{Ordenado: o}, nil
}

// soloLectura es el cliente de --solo-existentes: rechaza toda escritura antes
// de autenticarse siquiera.
type soloLectura struct{ appstore.Ordenado }

func (s soloLectura) PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	if metodo != http.MethodGet || cuerpo != nil {
		return nil, &capacidades.Excepcion{Tipo: capacidades.ErrRuntime, Mensaje: "--solo-existentes sólo admite consultas GET sin cuerpo"}
	}
	return s.Ordenado.PedirOrdenado(metodo, ruta, nil)
}

// principal es el programa entero; devuelve el código de salida.
func (p *programa) principal(args []string) int {
	op, err := analizar(args)
	if err == nil && op.ayuda {
		fmt.Fprintln(p.salida, uso)
		fmt.Fprintln(p.salida)
		fmt.Fprintln(p.salida, ayuda)
		return 0
	}
	if err != nil {
		return p.malUso(err.Error())
	}
	cat, err := catalogo.Cargar(p.Raiz)
	if err != nil {
		fmt.Fprintln(p.errores, err)
		return 1
	}
	var seleccion []*catalogo.App
	if op.recibo == nil {
		if seleccion = p.seleccionar(cat, op.apps); seleccion == nil {
			return p.malUso("selecciona apps del catálogo sin repetirlas")
		}
	}
	codigo := 0
	err = capacidades.Atrapar(func() { codigo = p.ejecutarOpciones(op, cat, seleccion) })
	var salir *perfiles.SalirCon
	switch {
	case err == nil:
		return codigo
	case errors.Is(err, appstore.ErrClaveES256):
		// Python salía con sys.exit desde la firma del token. No se vuelca el
		// detalle: una credencial mal formada tampoco debe acabar en el log.
		fmt.Fprintln(p.errores, "::error::APP_STORE_CONNECT_PRIVATE_KEY no contiene una clave privada EC P-256 legible: "+
			"revisa el .p8 completo del secreto de GitHub Actions APP_STORE_CONNECT_PRIVATE_KEY")
	case errors.As(err, &salir):
		fmt.Fprintln(p.errores, salir.Mensaje)
	case perfiles.Atrapable(err):
		fmt.Fprintln(p.errores, "::error::perfiles Apple: "+perfiles.TextoError(err))
	default:
		// Lo que el guion no atrapaba acababa en una traza: su última línea.
		var e *capacidades.Excepcion
		if errors.As(err, &e) {
			fmt.Fprintln(p.errores, e.Tipo+": "+e.Mensaje)
		} else {
			fmt.Fprintln(p.errores, err)
		}
	}
	return 1
}

func (p *programa) malUso(mensaje string) int {
	fmt.Fprintln(p.errores, uso)
	fmt.Fprintln(p.errores, "apple-perfiles: error: "+mensaje)
	return 2
}

// seleccionar son las apps pedidas (todas si no se pide ninguna), en ese orden;
// nil si alguna no está en el catálogo o se repite.
func (p *programa) seleccionar(cat *catalogo.Catalogo, pedidas []string) []*catalogo.App {
	if len(pedidas) == 0 {
		return slices.Clone(cat.Apps)
	}
	seleccion := make([]*catalogo.App, 0, len(pedidas))
	for i, clave := range pedidas {
		app := cat.App(clave)
		if app == nil || slices.Contains(pedidas[:i], clave) {
			return nil
		}
		seleccion = append(seleccion, app)
	}
	return seleccion
}

// ejecutarOpciones es el main del guion tras leer los argumentos y el catálogo.
func (p *programa) ejecutarOpciones(op opciones, cat *catalogo.Catalogo, seleccion []*catalogo.App) int {
	if op.recibo != nil {
		perfiles.ComprobarRecibo(*op.recibo, cat, op.plataforma, op.soloExistentes, p.salida)
		return 0
	}
	var pendientes []perfiles.Requisito
	for _, app := range seleccion {
		for _, d := range perfiles.Destinos(app) {
			if d.Elegido(op.destinos) {
				pendientes = append(pendientes, p.Requisitos(app, op.plataforma, d))
			}
		}
	}
	if op.seco {
		for _, r := range pendientes {
			fmt.Fprintln(p.salida, capacidades.Debe(pyjson.Codificar(r.Plan(op.plataforma), pyjson.Opciones{Unicode: true})))
		}
		return 0
	}
	api := capacidades.Debe(p.conectar(p.Entorno, op.soloExistentes))
	certificado := ""
	if op.preparar {
		identidad := p.Identidad(op.plataforma, op.certificado)
		certificado = p.CertificadoDeIdentidad(api, op.plataforma, identidad)
	}
	fallos := 0
	for _, r := range pendientes {
		var resultado pyjson.Objeto
		err := capacidades.Atrapar(func() {
			resultado = p.Preparar(api, r, op.plataforma, certificado, op.salida, op.soloExistentes)
		})
		switch {
		case err == nil:
			if listo, _ := resultado.Valor("profile_ready"); listo != true {
				fallos++
			}
			fmt.Fprintln(p.salida, pyjson.DebeCon(resultado, pyjson.Opciones{Unicode: true}))
		case perfiles.Atrapable(err) && !errors.Is(err, appstore.ErrClaveES256):
			fmt.Fprintln(p.salida, pyjson.DebeCon(pyjson.O("app_id", r.ID(), "profile_ready", false, "error", perfiles.TextoError(err)),
				pyjson.Opciones{Unicode: true}))
			fallos++
		default:
			capacidades.Debe(0, err) // no lo atrapaba el guion: corta
		}
	}
	if fallos > 0 {
		return 1
	}
	return 0
}
