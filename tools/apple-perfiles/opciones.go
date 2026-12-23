// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/perfiles"
)

const uso = "uso: apple-perfiles --plataforma {ios,macappstore,developerid} " +
	"[--destinos {hosts,widgets,archivos,nativos,todos}] [--preparar] [--solo-existentes] " +
	"[--salida SALIDA] [--certificado-sha1 SHA1] [--comprobar-recibo RECIBO] [--seco] [app ...]"

const ayuda = `Consulta o prepara perfiles Apple para los hosts y extensiones nativas de la suite.

Por defecto solo consulta la API. --preparar reutiliza una identidad válida del
llavero efímero y crea perfiles, nunca certificados, App IDs ni capacidades.
Con --solo-existentes solo reutiliza y guarda perfiles válidos ya emitidos;
la ausencia de uno compatible es un error y el cliente solo admite GET.
Antes de prepararlos hay que asociar el App Group real en Developer Portal;
ningún perfil se guarda si no autoriza todos los derechos que se van a firmar.

  --solo-existentes   reutilizar perfiles válidos sin crear ni modificar recursos Apple
  --comprobar-recibo  validar los recibos de todos los destinos del catálogo sin API ni llavero
  --seco              mostrar el plan sin API ni llavero`

// opciones son los argumentos de la línea de órdenes, los del argparse del guion.
type opciones struct {
	plataforma     string
	destinos       string
	preparar       bool
	soloExistentes bool
	salida         *string
	certificado    string
	recibo         *string
	seco           bool
	apps           []string
	ayuda          bool
}

// errorDeUso es un argumento que no vale: el parser.error de argparse (salida 2).
type errorDeUso string

func (e errorDeUso) Error() string { return string(e) }

var (
	plataformas    = []string{"ios", "macappstore", "developerid"}
	conDestinos    = []string{"hosts", "widgets", "archivos", "nativos", "todos"}
	opcionesLargas = []string{
		"--help", "--plataforma", "--destinos", "--preparar", "--solo-existentes", "--salida",
		"--certificado-sha1", "--comprobar-recibo", "--seco",
	}
	conValor = []string{"--plataforma", "--destinos", "--salida", "--certificado-sha1", "--comprobar-recibo"}
	// Lo que argparse toma por un número negativo y no por una opción.
	numeroNegativo = regexp.MustCompile(`^-\d+$|^-\d*\.\d+$`)
)

// opcion es lo que argparse ve en un argumento que empieza por «-»: el nombre
// completo de la opción (las abreviaturas inequívocas valen), su valor tras «=»
// y si lo era. Un nombre vacío es un argumento posicional.
func opcion(a string) (string, string, bool, error) {
	if len(a) < 2 || a[0] != '-' {
		return "", "", false, nil
	}
	if a == "-h" || slices.Contains(opcionesLargas, a) {
		return a, "", false, nil
	}
	nombre, valor, conIgual := strings.Cut(a, "=")
	if slices.Contains(opcionesLargas, nombre) {
		return nombre, valor, conIgual, nil
	}
	var posibles []string
	if strings.HasPrefix(nombre, "--") {
		for _, o := range opcionesLargas {
			if strings.HasPrefix(o, nombre) {
				posibles = append(posibles, o)
			}
		}
	}
	switch {
	case len(posibles) > 1:
		return "", "", false, errorDeUso("ambiguous option: " + nombre + " could match " + strings.Join(posibles, ", "))
	case len(posibles) == 1:
		return posibles[0], valor, conIgual, nil
	case numeroNegativo.MatchString(a) || strings.Contains(a, " "):
		return "", "", false, nil
	}
	return a, "", false, nil // desconocida
}

// analizar lee los argumentos como el argparse del guion: mismas opciones,
// mismos mensajes y el mismo orden de errores.
//
//nolint:gocognit,gocyclo // el recorrido de argparse: abreviaturas, valores y posicionales en su orden.
func analizar(args []string) (opciones, error) {
	o := opciones{destinos: "hosts"}
	tipos := make([]string, len(args)) // argparse: «O» opción, «A» posicional, «-» el primer «--»
	nombres := make([]string, len(args))
	valores := make([]string, len(args))
	iguales := make([]bool, len(args))
	tras := false
	for i, a := range args {
		switch {
		case tras:
			tipos[i] = "A"
		case a == "--":
			tipos[i], tras = "-", true
		default:
			nombre, valor, conIgual, err := opcion(a)
			if err != nil {
				return o, err
			}
			tipos[i], nombres[i], valores[i], iguales[i] = "A", nombre, valor, conIgual
			if nombre != "" {
				tipos[i] = "O"
			}
		}
	}
	var sobrantes []string
	appsVistas := false
	for i := 0; i < len(args); i++ {
		if tipos[i] != "O" {
			// Un tramo de posicionales: el primero son las apps; los demás sobran.
			j := i
			var tramo []string
			for ; j < len(args) && tipos[j] != "O"; j++ {
				if tipos[j] == "A" {
					tramo = append(tramo, args[j])
				}
			}
			if appsVistas {
				sobrantes = append(sobrantes, tramo...)
			} else if len(tramo) > 0 {
				o.apps, appsVistas = tramo, true
			}
			i = j - 1
			continue
		}
		nombre := nombres[i]
		if !slices.Contains(opcionesLargas, nombre) && nombre != "-h" {
			sobrantes = append(sobrantes, args[i])
			continue
		}
		valor := valores[i]
		if slices.Contains(conValor, nombre) && !iguales[i] {
			if i+1 >= len(args) || tipos[i+1] != "A" {
				return o, errorDeUso("argument " + nombre + ": expected one argument")
			}
			i++
			valor = args[i]
		} else if !slices.Contains(conValor, nombre) && iguales[i] {
			return o, errorDeUso("argument " + nombre + ": ignored explicit argument " + comopython.Repr(valor))
		}
		switch nombre {
		case "-h", "--help":
			o.ayuda = true
			return o, nil
		case "--plataforma":
			if !slices.Contains(plataformas, valor) {
				return o, eleccion(nombre, valor, plataformas)
			}
			o.plataforma = valor
		case "--destinos":
			if !slices.Contains(conDestinos, valor) {
				return o, eleccion(nombre, valor, conDestinos)
			}
			o.destinos = valor
		case "--preparar":
			o.preparar = true
		case "--solo-existentes":
			o.soloExistentes = true
		case "--salida":
			s := perfiles.RutaPathlib(valor)
			o.salida = &s
		case "--certificado-sha1":
			o.certificado = valor
		case "--comprobar-recibo":
			s := perfiles.RutaPathlib(valor)
			o.recibo = &s
		case "--seco":
			o.seco = true
		}
	}
	switch {
	case o.plataforma == "":
		return o, errorDeUso("the following arguments are required: --plataforma")
	case len(sobrantes) > 0:
		return o, errorDeUso("unrecognized arguments: " + strings.Join(sobrantes, " "))
	case o.recibo != nil && (o.preparar || o.salida != nil || o.seco || o.certificado != "" || len(o.apps) > 0 || o.destinos != "hosts"):
		return o, errorDeUso("--comprobar-recibo sólo admite --plataforma")
	case o.preparar != (o.salida != nil) || (o.seco && o.preparar) || (o.certificado != "" && !o.preparar):
		return o, errorDeUso("--preparar requiere --salida; --seco no prepara; la huella sólo selecciona una identidad al preparar")
	}
	return o, nil
}

func eleccion(nombre, valor string, admitidos []string) error {
	citados := make([]string, 0, len(admitidos))
	for _, a := range admitidos {
		citados = append(citados, comopython.Repr(a))
	}
	return errorDeUso("argument " + nombre + ": invalid choice: " + comopython.Repr(valor) +
		" (choose from " + strings.Join(citados, ", ") + ")")
}
