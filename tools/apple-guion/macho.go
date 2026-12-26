// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

var (
	// La línea de una orden de despliegue: `cmd LC_BUILD_VERSION` o la antigua.
	lineaOrdenMinimo = regexp.MustCompile(`^[ \t]*cmd[ \t]+(LC_BUILD_VERSION|LC_VERSION_MIN_IPHONEOS)[ \t]*$`)
	// Donde acaba un bloque: la línea de la orden siguiente.
	lineaOrdenSiguiente = regexp.MustCompile(`^[ \t]*Load command `)
	// El mínimo de cada orden: `minos` en LC_BUILD_VERSION y `version` en la antigua.
	lineaMinimo = map[string]*regexp.Regexp{
		"LC_BUILD_VERSION":        regexp.MustCompile(`^[ \t]*minos[ \t]+([0-9.]+)[ \t]*$`),
		"LC_VERSION_MIN_IPHONEOS": regexp.MustCompile(`^[ \t]*version[ \t]+([0-9.]+)[ \t]*$`),
	}
)

// minimoIOS es lo que verificar_minimo_ios mira de `vtool -show-build` y `otool -hv`:
// el mínimo de iOS de cada LC_BUILD_VERSION (`minos`) o LC_VERSION_MIN_IPHONEOS
// (`version`) y que el Mach-O sea un ejecutable. Con `exacto` el mínimo tiene que
// ser el canónico; con `hasta`, entre 13.0 y él (el binario de `fyne package`).
func minimoIOS(_ *entorno, args []string) error {
	minimo, cabecera, tipo := args[0], args[1], args[2]
	modo := "exacto"
	if len(args) > 3 {
		modo = args[3]
	}
	vistos, err := minimosDeIOS(cabecera)
	if err != nil {
		return err
	}
	if modo == "hasta" {
		fuera, err := algunoFuera(vistos, func(v []int) (bool, error) {
			tope, err := versionPy(minimo)
			if err != nil {
				return false, err
			}
			return slices.Compare(v, tope) > 0 || slices.Compare(v, []int{13, 0, 0}) < 0, nil
		})
		if err != nil {
			return err
		}
		if len(vistos) == 0 || fuera {
			return salir("::error::el Mach-O de iOS declara un mínimo fuera de 13.0.." + minimo + ": " + strings.Join(vistos, ", "))
		}
	} else {
		distinto, err := algunoFuera(vistos, func(v []int) (bool, error) {
			canonico, err := versionPy(minimo)
			return err == nil && slices.Compare(v, canonico) != 0, err
		})
		if err != nil {
			return err
		}
		if len(vistos) == 0 || distinto {
			return salir("::error::el Mach-O de iOS no declara el mínimo canónico " + minimo)
		}
	}
	if tipos := tiposMachO(tipo); len(tipos) == 0 || slices.ContainsFunc(tipos, func(t string) bool { return t != "EXECUTE" }) {
		return salir("::error::el Mach-O de iOS no es un ejecutable MH_EXECUTE")
	}
	return nil
}

// minimosDeIOS es el re.findall del original: cada línea `cmd LC_…` seguida de su
// salto abre un bloque que llega hasta la línea `Load command ` siguiente o el
// final, y en él manda la primera línea `minos X` (o `version X`).
func minimosDeIOS(cabecera string) ([]string, error) {
	lineas := strings.SplitAfter(cabecera, "\n")
	var vistos []string
	for i := 0; i < len(lineas); i++ {
		// Sin su \n la orden no abre bloque: el patrón lo pide.
		if !strings.HasSuffix(lineas[i], "\n") {
			continue
		}
		m := lineaOrdenMinimo.FindStringSubmatch(strings.TrimSuffix(lineas[i], "\n"))
		if m == nil {
			continue
		}
		patron := lineaMinimo[m[1]]
		dato := ""
		j := i + 1
		for ; j < len(lineas) && !lineaOrdenSiguiente.MatchString(lineas[j]); j++ {
			if d := patron.FindStringSubmatch(strings.TrimSuffix(lineas[j], "\n")); d != nil && dato == "" {
				dato = d[1]
			}
		}
		if dato == "" {
			return nil, salir("::error::no se pudo leer el mínimo del Mach-O de iOS")
		}
		vistos = append(vistos, dato)
		i = j - 1 // el bloque se consume entero: la búsqueda sigue en la orden siguiente
	}
	return vistos, nil
}

// algunoFuera es `any(…)` sobre las versiones vistas, en orden y parando en la primera.
func algunoFuera(vistos []string, fuera func([]int) (bool, error)) (bool, error) {
	for _, s := range vistos {
		v, err := versionPy(s)
		if err != nil {
			return false, err
		}
		si, err := fuera(v)
		if err != nil || si {
			return si, err
		}
	}
	return false, nil
}

// versionPy es `tuple((list(map(int, v.split('.'))) + [0, 0])[:3])`.
func versionPy(v string) ([]int, error) {
	partes := strings.Split(v, ".")
	numeros := make([]int, 0, len(partes)+2)
	for _, p := range partes {
		n, err := strconv.Atoi(strings.TrimFunc(p, espacioPy))
		if err != nil {
			return nil, fmt.Errorf("invalid literal for int() with base 10: %q", p)
		}
		numeros = append(numeros, n)
	}
	return append(numeros, 0, 0)[:3], nil
}

// tiposMachO son las columnas `filetype` de `otool -hv`: el valor de debajo de cada
// cabecera que la tenga (la línea siguiente), o vacío si no llega a esa columna.
func tiposMachO(salida string) []string {
	lineas := comopython.Lineas(salida)
	var tipos []string
	for i := 0; i+1 < len(lineas); i++ {
		campos := camposPy(lineas[i])
		indice := slices.Index(campos, "filetype")
		if indice < 0 {
			continue
		}
		datos := camposPy(lineas[i+1])
		tipo := ""
		if len(datos) > indice {
			tipo = datos[indice]
		}
		tipos = append(tipos, tipo)
	}
	return tipos
}
