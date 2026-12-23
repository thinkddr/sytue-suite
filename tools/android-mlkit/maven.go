// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/xmlpy"
)

// raizMaven es la biblioteca de la que sale el árbol.
var raizMaven = coordenada{"com.google.mlkit", "genai-prompt", "1.0.0-beta5"}

// repositoriosMaven son los repositorios, en el orden en que se listan.
var repositoriosMaven = []string{"google", "central"}

// urlsMaven son sus direcciones.
var urlsMaven = map[string]string{
	"google":  "https://dl.google.com/dl/android/maven2",
	"central": "https://repo1.maven.org/maven2",
}

type coordenada struct{ grupo, artefacto, version string }

type ga struct{ grupo, artefacto string }

func (c coordenada) ga() ga { return ga{c.grupo, c.artefacto} }

// mlkit es la orden, con la red y sus repositorios sustituibles en las pruebas.
type mlkit struct {
	fyne   string
	salida io.Writer
	red    red
	urls   map[string]string
}

func nuevoMLKit(fyne string, salida io.Writer) *mlkit {
	return &mlkit{fyne: fyne, salida: salida, red: red{cliente: http.DefaultClient, dormir: time.Sleep}, urls: urlsMaven}
}

// repositoriosDe pone primero el de Google para lo suyo y Maven Central para lo demás.
func repositoriosDe(grupo string) []string {
	propio := false
	for _, p := range []string{"com.google.android", "com.google.mlkit", "com.google.firebase", "androidx."} {
		propio = propio || strings.HasPrefix(grupo, p)
	}
	if propio {
		return repositoriosMaven
	}
	return []string{"central", "google"}
}

func rutaMaven(c coordenada, ext string) string {
	return fmt.Sprintf("%s/%s/%s/%s-%s.%s", strings.ReplaceAll(c.grupo, ".", "/"), c.artefacto, c.version, c.artefacto, c.version, ext)
}

// pom es un POM leído: de qué repositorio, su raíz y su espacio de nombres (el
// `xmlns` de la raíz entre llaves, como lo deja ElementTree en la etiqueta, o vacío).
type pom struct {
	repo string
	raiz *xmlpy.Elemento
	ns   string
}

func (p *pom) texto(nodo *xmlpy.Elemento, nombre string) string {
	return textoDe(nodo.Primero(p.ns + nombre))
}

// textoDe es `e.text.strip() if e is not None and e.text else ""`.
func textoDe(e *xmlpy.Elemento) string {
	if e == nil {
		return ""
	}
	return comopython.Recortar(e.Texto)
}

// resolutor lee los POM y los `.module`, cada uno una vez.
type resolutor struct {
	m       *mlkit
	poms    map[coordenada]*pom
	modulos map[coordenada]map[string]any
}

func (r *resolutor) pom(c coordenada) (*pom, error) {
	if p, ok := r.poms[c]; ok {
		return p, nil
	}
	var ultimo error
	for _, repo := range repositoriosDe(c.grupo) {
		datos, err := r.m.red.bajarBytes(r.m.urls[repo] + "/" + rutaMaven(c, "pom"))
		if err != nil {
			ultimo = err // se prueba el siguiente repositorio
			continue
		}
		raiz, err := xmlpy.Analizar(datos)
		if err != nil {
			return nil, fmt.Errorf("el POM de %s:%s:%s: %w", c.grupo, c.artefacto, c.version, err)
		}
		ns := ""
		if strings.HasPrefix(raiz.Etiqueta, "{") {
			ns = raiz.Etiqueta[:strings.Index(raiz.Etiqueta, "}")+1]
		}
		r.poms[c] = &pom{repo: repo, raiz: raiz, ns: ns}
		return r.poms[c], nil
	}
	return nil, salir("no encuentro el POM de %s:%s:%s (%v)", c.grupo, c.artefacto, c.version, ultimo)
}

// padre es el POM padre de p, si declara uno.
func (r *resolutor) padre(p *pom) (*pom, coordenada, error) {
	e := p.raiz.Primero(p.ns + "parent")
	if e == nil {
		return nil, coordenada{}, nil
	}
	c := coordenada{p.texto(e, "groupId"), p.texto(e, "artifactId"), p.texto(e, "version")}
	padre, err := r.pom(c)
	return padre, c, err
}

// propiedades son las de `${…}`: las del proyecto, las del padre (que pisan las del
// proyecto, como en el guion) y las de <properties>.
func (r *resolutor) propiedades(p *pom, grupo, version string) (map[string]string, error) {
	props := map[string]string{"project.version": version, "project.groupId": grupo, "pom.version": version}
	padre, c, err := r.padre(p)
	if err != nil {
		return nil, err
	}
	if padre != nil {
		heredadas, err := r.propiedades(padre, c.grupo, c.version)
		if err != nil {
			return nil, err
		}
		for k, v := range heredadas {
			props[k] = v
		}
		props["project.parent.version"] = c.version
	}
	if e := p.raiz.Primero(p.ns + "properties"); e != nil {
		for _, h := range e.Hijos {
			clave := h.Etiqueta
			if p.ns != "" {
				clave = strings.ReplaceAll(clave, p.ns, "")
			}
			props[clave] = comopython.Recortar(h.Texto)
		}
	}
	return props, nil
}

var reVariable = regexp.MustCompile(`\$\{([^}]+)\}`)

func sustituir(v string, props map[string]string) string {
	return reVariable.ReplaceAllStringFunc(v, func(m string) string {
		if s, ok := props[m[2:len(m)-1]]; ok {
			return s
		}
		return m
	})
}

// gestionadas son las versiones de <dependencyManagement> del POM y de sus padres
// (Guava las pone ahí).
func (r *resolutor) gestionadas(p *pom, props map[string]string) (map[ga]string, error) {
	salida := map[ga]string{}
	padre, c, err := r.padre(p)
	if err != nil {
		return nil, err
	}
	if padre != nil {
		propsPadre, err := r.propiedades(padre, c.grupo, c.version)
		if err != nil {
			return nil, err
		}
		heredadas, err := r.gestionadas(padre, propsPadre)
		if err != nil {
			return nil, err
		}
		for k, v := range heredadas {
			salida[k] = v
		}
	}
	for _, d := range p.raiz.Ruta(p.ns+"dependencyManagement", p.ns+"dependencies", p.ns+"dependency") {
		salida[ga{p.texto(d, "groupId"), p.texto(d, "artifactId")}] = sustituir(p.texto(d, "version"), props)
	}
	return salida, nil
}

// modulo son los metadatos de Gradle (`.module`) de una versión, o nil si no se
// publicaron (o están vacíos, que para el guion era lo mismo).
func (r *resolutor) modulo(c coordenada) (map[string]any, error) {
	if m, ok := r.modulos[c]; ok {
		return m, nil
	}
	p, err := r.pom(c)
	if err != nil {
		return nil, err
	}
	datos, err := r.m.red.bajarBytes(r.m.urls[p.repo] + "/" + rutaMaven(c, "module"))
	var m map[string]any
	switch {
	case codigoHTTP(err) == 404:
	case err != nil:
		return nil, err
	default:
		var v any
		if err := json.Unmarshal(datos, &v); err != nil {
			return nil, fmt.Errorf("el .module de %s:%s:%s: %w", c.grupo, c.artefacto, c.version, err)
		}
		if v != nil {
			if m, _ = v.(map[string]any); m == nil {
				return nil, fmt.Errorf("el .module de %s:%s:%s no es un objeto", c.grupo, c.artefacto, c.version)
			}
		}
	}
	if len(m) == 0 {
		m = nil
	}
	r.modulos[c] = m
	return m, nil
}

func obj(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func lista(v any) []any {
	l, _ := v.([]any)
	return l
}

// versionGradle es `v.get("strictly") or v.get("requires") or v.get("prefers")`.
func versionGradle(v map[string]any) string {
	for _, k := range []string{"strictly", "requires", "prefers"} {
		if s, _ := v[k].(string); s != "" {
			return s
		}
	}
	return ""
}

// restricciones son las `dependencyConstraints` de las variantes de ejecución en la JVM
// o Android de un `.module`, y las de las plataformas (BOM) de las que depende.
func (r *resolutor) restricciones(c coordenada) ([]coordenada, error) {
	datos, err := r.modulo(c)
	if err != nil || datos == nil {
		return nil, err
	}
	var salida []coordenada
	for _, variante := range lista(datos["variants"]) {
		v := obj(variante)
		at := obj(v["attributes"])
		plataforma, hay := at["org.jetbrains.kotlin.platform.type"]
		if !hay {
			plataforma = "jvm"
		}
		_, enOtroSitio := v["available-at"]
		if at["org.gradle.usage"] != "java-runtime" || enOtroSitio || at["org.gradle.category"] == "documentation" ||
			(plataforma != "jvm" && plataforma != "androidJvm") {
			continue
		}
		for _, x := range lista(v["dependencyConstraints"]) {
			d := obj(x)
			if version := versionGradle(obj(d["version"])); version != "" {
				salida = append(salida, coordenada{cadenaDe(d["group"]), cadenaDe(d["module"]), version})
			}
		}
		for _, x := range lista(v["dependencies"]) {
			d := obj(x)
			categoria := obj(d["attributes"])["org.gradle.category"]
			if categoria != "platform" && categoria != "enforced-platform" {
				continue
			}
			bom := coordenada{cadenaDe(d["group"]), cadenaDe(d["module"]), versionGradle(obj(d["version"]))}
			if bom.version != "" && bom != c {
				fijadas, err := r.plataforma(bom)
				if err != nil {
					return nil, err
				}
				salida = append(salida, fijadas...)
			}
		}
	}
	return salida, nil
}

func cadenaDe(v any) string {
	s, _ := v.(string)
	return s
}

// plataforma son las versiones que fija un BOM: las de su `.module` o, si no lo
// publica (el de kotlinx-coroutines), las de <dependencyManagement> de su POM.
func (r *resolutor) plataforma(c coordenada) ([]coordenada, error) {
	m, err := r.modulo(c)
	if err != nil {
		return nil, err
	}
	if m != nil {
		return r.restricciones(c)
	}
	p, err := r.pom(c)
	if err != nil {
		return nil, err
	}
	props, err := r.propiedades(p, c.grupo, c.version)
	if err != nil {
		return nil, err
	}
	gestionadas, err := r.gestionadas(p, props)
	if err != nil {
		return nil, err
	}
	var salida []coordenada
	for k, v := range gestionadas {
		if v != "" && !strings.Contains(v, "$") {
			salida = append(salida, coordenada{k.grupo, k.artefacto, v})
		}
	}
	sort.Slice(salida, func(i, j int) bool { return menorCoordenada(salida[i], salida[j]) })
	return salida, nil
}

func menorCoordenada(a, b coordenada) bool {
	if a.grupo != b.grupo {
		return a.grupo < b.grupo
	}
	if a.artefacto != b.artefacto {
		return a.artefacto < b.artefacto
	}
	return a.version < b.version
}

// licencias son las del POM o, si no declara ninguna, las de su padre (Guava las pone
// en guava-parent).
func (r *resolutor) licencias(p *pom) ([]string, error) {
	licencias := p.raiz.Ruta(p.ns+"licenses", p.ns+"license")
	propias := make([]string, 0, len(licencias))
	for _, l := range licencias {
		propias = append(propias, p.texto(l, "name"))
	}
	if len(propias) > 0 {
		return propias, nil
	}
	padre, _, err := r.padre(p)
	if err != nil || padre == nil {
		return propias, err
	}
	return r.licencias(padre)
}

// dependencia es una de las que declara un POM.
type dependencia struct {
	coordenada
	tipo string
}

// infoPOM es lo que el árbol necesita de un POM.
type infoPOM struct {
	repo, empaquetado, licencia string
	deps                        []dependencia
}

var (
	reExacta    = regexp.MustCompile(`^\[[^,\]]+\]$`)
	reIntervalo = regexp.MustCompile(`[\[\]\(\),]`)
)

func (r *resolutor) dependencias(c coordenada) (*infoPOM, error) {
	p, err := r.pom(c)
	if err != nil {
		return nil, err
	}
	props, err := r.propiedades(p, c.grupo, c.version)
	if err != nil {
		return nil, err
	}
	gestionadas, err := r.gestionadas(p, props)
	if err != nil {
		return nil, err
	}
	info := &infoPOM{repo: p.repo, empaquetado: p.texto(p.raiz, "packaging")}
	if info.empaquetado == "" {
		info.empaquetado = "jar"
	}
	licencias, err := r.licencias(p)
	if err != nil {
		return nil, err
	}
	var con []string
	for _, l := range licencias {
		if l != "" {
			con = append(con, l)
		}
	}
	info.licencia = strings.Join(con, " / ")
	if info.licencia == "" {
		info.licencia = "-"
	}
	for _, d := range p.raiz.Ruta(p.ns+"dependencies", p.ns+"dependency") {
		alcance := p.texto(d, "scope")
		if alcance == "" {
			alcance = "compile"
		}
		if (alcance != "compile" && alcance != "runtime") || p.texto(d, "optional") == "true" {
			continue
		}
		dep := coordenada{sustituir(p.texto(d, "groupId"), props), sustituir(p.texto(d, "artifactId"), props), sustituir(p.texto(d, "version"), props)}
		if dep.version == "" {
			dep.version = gestionadas[dep.ga()]
		}
		// Los POM viejos de Play Services fijan con «[16.0.1]»: es una versión exacta.
		if reExacta.MatchString(dep.version) {
			dep.version = dep.version[1 : len(dep.version)-1]
		}
		if dep.version == "" || strings.Contains(dep.version, "$") || reIntervalo.MatchString(dep.version) {
			return nil, salir("%s:%s:%s pide %s:%s con versión «%s», que no sé resolver", c.grupo, c.artefacto, c.version, dep.grupo, dep.artefacto, dep.version)
		}
		info.deps = append(info.deps, dependencia{dep, p.texto(d, "type")})
	}
	return info, nil
}

// grafo son las versiones elegidas (la más alta, sin bajar de las restricciones) y lo
// alcanzable con ellas.
func (r *resolutor) grafo(forzadas map[ga]string) (map[ga]string, map[ga]bool, error) {
	elegida, visto := map[ga]string{}, map[coordenada]bool{}
	pendientes := []coordenada{raizMaven}
	// Punto fijo: cada vez que sube la versión de una biblioteca se recorren SUS dependencias.
	for len(pendientes) > 0 {
		c := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if f, ok := forzadas[c.ga()]; ok {
			c.version = mayor(c.version, f)
		}
		if visto[c] {
			continue
		}
		visto[c] = true
		if anterior, ok := elegida[c.ga()]; ok && mayor(anterior, c.version) == anterior {
			continue
		}
		elegida[c.ga()] = c.version
		info, err := r.dependencias(c)
		if err != nil {
			return nil, nil, err
		}
		for _, d := range info.deps {
			pendientes = append(pendientes, d.coordenada)
		}
	}
	// Lo alcanzable con las versiones elegidas (una versión vieja descartada no aporta hijos).
	alcanzable := map[ga]bool{}
	cola := []ga{raizMaven.ga()}
	for len(cola) > 0 {
		x := cola[len(cola)-1]
		cola = cola[:len(cola)-1]
		if alcanzable[x] {
			continue
		}
		alcanzable[x] = true
		info, err := r.dependencias(coordenada{x.grupo, x.artefacto, elegida[x]})
		if err != nil {
			return nil, nil, err
		}
		for _, d := range info.deps {
			cola = append(cola, d.ga())
		}
	}
	return elegida, alcanzable, nil
}

func ordenadas(conjunto map[ga]bool) []ga {
	salida := make([]ga, 0, len(conjunto))
	for x := range conjunto {
		salida = append(salida, x)
	}
	sort.Slice(salida, func(i, j int) bool {
		if salida[i].grupo != salida[j].grupo {
			return salida[i].grupo < salida[j].grupo
		}
		return salida[i].artefacto < salida[j].artefacto
	})
	return salida
}

// cabeceraFijado encabeza dependencias.tsv.
const cabeceraFijado = "# Árbol de com.google.mlkit:genai-prompt para la APK de Sytue Office, sin Gradle.\n" +
	"# Lo escribe `go run ./tools/android-mlkit resolver` (la más alta si hay dos versiones,\n" +
	"# como Gradle) y lo lee `tools/android-mlkit bajar`, que comprueba cada suma. Se revisa a\n" +
	"# mano: las licencias son las que declara cada POM (ver «ML Kit GenAI» en docs/operations.md).\n" +
	"# grupo:artefacto:versión\ttipo\trepositorio\tsha256\tlicencia\n"

func (m *mlkit) resolver(salida string) error {
	r := &resolutor{m: m, poms: map[coordenada]*pom{}, modulos: map[coordenada]map[string]any{}}
	// Las restricciones de los metadatos de Gradle (`.module`) también suben versiones: así
	// kotlin-stdlib 2.x lleva a stdlib-jdk7/jdk8 a las vacías de la 1.8 (si no, sus clases
	// estarían dos veces) y el BOM de kotlinx-coroutines alinea los módulos de coroutines.
	forzadas := map[ga]string{}
	for {
		elegida, alcanzable, err := r.grafo(forzadas)
		if err != nil {
			return err
		}
		nuevas, err := r.forzadas(forzadas, elegida, alcanzable)
		if err != nil {
			return err
		}
		if igualesMapas(nuevas, forzadas) {
			return m.escribirFijado(r, elegida, alcanzable, salida)
		}
		forzadas = nuevas
	}
}

// forzadas son las versiones mínimas de antes más las que piden las restricciones de
// lo alcanzable.
func (r *resolutor) forzadas(antes, elegida map[ga]string, alcanzable map[ga]bool) (map[ga]string, error) {
	nuevas := map[ga]string{}
	for k, v := range antes {
		nuevas[k] = v
	}
	for _, x := range ordenadas(alcanzable) {
		fijadas, err := r.restricciones(coordenada{x.grupo, x.artefacto, elegida[x]})
		if err != nil {
			return nil, err
		}
		for _, f := range fijadas {
			anterior, ok := nuevas[f.ga()]
			if !ok {
				anterior = f.version
			}
			nuevas[f.ga()] = mayor(f.version, anterior)
		}
	}
	return nuevas, nil
}

// escribirFijado escribe dependencias.tsv: cada biblioteca alcanzable, con la suma de su
// fichero (que baja para eso).
func (m *mlkit) escribirFijado(r *resolutor, elegida map[ga]string, alcanzable map[ga]bool, salida string) error {
	var b strings.Builder
	b.WriteString(cabeceraFijado)
	filas := 0
	for _, x := range ordenadas(alcanzable) {
		c := coordenada{x.grupo, x.artefacto, elegida[x]}
		info, err := r.dependencias(c)
		if err != nil {
			return err
		}
		tipo, suma := "pom", "-"
		if info.empaquetado != "pom" {
			tipo = "jar"
			if info.empaquetado == "aar" {
				tipo = "aar"
			}
			datos, err := m.red.bajarBytes(m.urls[info.repo] + "/" + rutaMaven(c, tipo))
			if err != nil {
				return err
			}
			h := sha256.Sum256(datos)
			suma = hex.EncodeToString(h[:])
		}
		fmt.Fprintf(&b, "%s:%s:%s\t%s\t%s\t%s\t%s\n", c.grupo, c.artefacto, c.version, tipo, info.repo, suma, info.licencia)
		filas++
	}
	if err := comopython.Escribir(salida, []byte(b.String())); err != nil {
		return err
	}
	fmt.Fprintf(m.salida, "%d bibliotecas en %s\n", filas, salida)
	return nil
}

func igualesMapas(a, b map[ga]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}
