// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/xmlpy"
)

// --- Sytue Office (SYTUE_ARBOL=cmd-local) ----------------------------------------------
// La edición local no lleva widgets ni el broker de sesión (PLAN-EDICION-LOCAL §7.2): de lo
// de la conectada solo le sirven los iconos. Lo que sí puede llevar es ML Kit GenAI (la IA
// del sistema, Gemini Nano): sus componentes y sus recursos, que `tools/android-mlkit
// preparar` deja en una carpeta, se enlazan aquí con los iconos, y de la tabla resultante
// salen las clases R de cada biblioteca (Gradle las genera igual: con los identificadores
// finales).

// soloConectada son los componentes que Sytue Office no declara.
var soloConectada = []string{
	"eu.sytue.nativo.Widgets", "eu.sytue.nativo.RefrescoWidgets", "eu.sytue.nativo.RelevoWidgets",
	"eu.sytue.nativo.SesionProveedor", "eu.sytue.nativo.SesionDesbloqueo",
}

var reOffice = regexp.MustCompile(`^eu\.sytue\.office\.[a-z]+$`)

// cabeceraR es la primera línea de cada R.java. Sigue nombrando a android-widgets.py a
// propósito: es la de siempre, y las R salen igual que antes de pasar a Go.
const cabeceraR = "// Generado por android-widgets.py --edicion local: no se edita."

// rJava es la clase R de paquete con los símbolos de su R.txt (biblioteca) y los
// valores de la tabla final (el R.txt de aapt2 link).
func rJava(final, biblioteca, paquete string) (string, error) {
	type valor struct{ tipo, v string }
	valores := map[[2]string]valor{}
	for _, linea := range comopython.Lineas(final) {
		if p := strings.SplitN(linea, " ", 4); len(p) == 4 {
			valores[[2]string{p[1], p[2]}] = valor{p[0], p[3]}
		}
	}
	tipos := map[string][]string{}
	for _, linea := range comopython.Lineas(biblioteca) {
		p := strings.SplitN(linea, " ", 4)
		if len(p) != 4 {
			continue
		}
		clase, tipoR, n := p[0], p[1], p[2]
		f, ok := valores[[2]string{tipoR, n}]
		if !ok {
			return "", fmt.Errorf("%s.R.%s.%s no está en la tabla enlazada", paquete, tipoR, n)
		}
		if f.tipo != clase {
			return "", fmt.Errorf("%s.R.%s.%s cambia de tipo al enlazar", paquete, tipoR, n)
		}
		tipoJava := "int"
		if clase == "int[]" {
			tipoJava = "int[]"
		}
		tipos[tipoR] = append(tipos[tipoR], fmt.Sprintf("        public static final %s %s = %s;", tipoJava, n, f.v))
	}
	salida := []string{cabeceraR, "package " + paquete + ";", "", "public final class R {", "    private R() {}"}
	claves := make([]string, 0, len(tipos))
	for t := range tipos {
		claves = append(claves, t)
	}
	sort.Strings(claves)
	for _, t := range claves {
		salida = append(salida, "", "    public static final class "+t+" {", "        private "+t+"() {}")
		salida = append(salida, tipos[t]...)
		salida = append(salida, "    }")
	}
	salida = append(salida, "}")
	return strings.Join(salida, "\n") + "\n", nil
}

// prepararOffice enlaza los iconos de Sytue Office y, con --mlkit, lo de ML Kit.
func prepararOffice(o opciones) error {
	raiz, err := xmlpy.Leer(o.manifiesto)
	if err != nil {
		return err
	}
	app := raiz.Primero("application")
	paquete, _ := raiz.Valor("package")
	if !reOffice.MatchString(paquete) || app == nil {
		return errors.New("el manifiesto no es de Sytue Office")
	}
	for _, n := range soloConectada {
		if raiz.DescendienteConAtributo(nombre, n) != nil {
			return errors.New("Sytue Office no declara " + n + " (PLAN-EDICION-LOCAL §7.2)") //nolint:staticcheck // ST1005: «Sytue Office» es un nombre propio.
		}
	}
	temporal, err := os.MkdirTemp("", "sytue-android-office-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(temporal) }()
	res := filepath.Join(temporal, "res")
	if err := os.Mkdir(res, 0o750); err != nil {
		return err
	}
	atributos, err := iconos(filepath.Join(o.apkRoot, "res"), res)
	if err != nil {
		return err
	}
	app.PonerVarios(atributos)
	var superposiciones []string
	if o.conMLKit {
		if superposiciones, err = o.juntarMLKit(raiz, app, paquete, temporal); err != nil {
			return err
		}
	}
	manifiesto := filepath.Join(temporal, "AndroidManifest.xml")
	if err := escribirXML(manifiesto, raiz); err != nil {
		return err
	}
	compilado, enlazado, simbolos := filepath.Join(temporal, "app.zip"), filepath.Join(temporal, "resources.apk"), filepath.Join(temporal, "R.txt")
	if err := o.aapt("compile", "--dir", res, "-o", compilado); err != nil {
		return err
	}
	orden := []string{
		"link", "-o", enlazado, "--manifest", manifiesto, "-I", o.androidJar,
		"--min-sdk-version", strconv.Itoa(o.minSDK), "--target-sdk-version", strconv.Itoa(o.targetSDK),
		"--auto-add-overlay", "--output-text-symbols", simbolos,
	}
	for _, plano := range append(superposiciones, compilado) {
		orden = append(orden, "-R", plano)
	}
	if err := o.aapt(orden...); err != nil {
		return err
	}
	if err := sustituirRecursos(o.apkRoot, enlazado); err != nil {
		return err
	}
	if o.conMLKit && o.conRJava {
		return o.escribirR(simbolos)
	}
	return nil
}

// juntarMLKit mete en el manifiesto lo que pide ML Kit (manifiesto.xml de
// `android-mlkit preparar`) y compila los recursos de cada biblioteca, que se enlazan
// como superposiciones, en el orden del fichero fijado y con la app al final.
func (o opciones) juntarMLKit(raiz, app *xmlpy.Elemento, paquete, temporal string) ([]string, error) {
	fragmento, err := xmlpy.Leer(filepath.Join(o.mlkit, "manifiesto.xml"))
	if err != nil {
		return nil, err
	}
	for _, hijo := range fragmento.Hijos {
		if hijo.Etiqueta != "application" {
			raiz.Insertar(raiz.Indice(app), hijo)
			continue
		}
		for _, item := range hijo.Hijos {
			for _, a := range item.Atributos {
				item.Poner(a.Nombre, strings.ReplaceAll(a.Valor, "${applicationId}", paquete))
			}
			app.Anadir(item)
		}
	}
	carpetas, err := os.ReadDir(filepath.Join(o.mlkit, "res"))
	if err != nil {
		return nil, err
	}
	superposiciones := make([]string, 0, len(carpetas))
	for n, carpeta := range carpetas {
		plano := filepath.Join(temporal, fmt.Sprintf("lib-%02d.zip", n))
		if err := o.aapt("compile", "--dir", filepath.Join(o.mlkit, "res", carpeta.Name()), "-o", plano); err != nil {
			return nil, err
		}
		superposiciones = append(superposiciones, plano)
	}
	return superposiciones, nil
}

// escribirR deja en --r-java la R de cada biblioteca de ML Kit con R.txt.
func (o opciones) escribirR(simbolos string) error {
	final, err := os.ReadFile(simbolos) //nolint:gosec // G304: el R.txt que acaba de escribir aapt2.
	if err != nil {
		return err
	}
	rtxt := filepath.Join(o.mlkit, "rtxt")
	bibliotecas, err := ficherosCon(rtxt, ".txt")
	if err != nil {
		return err
	}
	for _, b := range bibliotecas {
		texto, err := os.ReadFile(filepath.Join(rtxt, b)) //nolint:gosec // G304: los R.txt de android-mlkit preparar.
		if err != nil {
			return err
		}
		paquete := strings.TrimSuffix(b, ".txt")
		java, err := rJava(string(final), string(texto), paquete)
		if err != nil {
			return err
		}
		destino := filepath.Join(o.rJava, filepath.FromSlash(strings.ReplaceAll(paquete, ".", "/")), "R.java")
		if err := comopython.CrearCarpetas(filepath.Dir(destino)); err != nil {
			return err
		}
		if err := comopython.Escribir(destino, []byte(java)); err != nil {
			return err
		}
	}
	return nil
}
