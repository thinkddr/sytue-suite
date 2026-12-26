// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package codemagicpasos ejecuta en Codemagic los pasos de un job de GitHub
// Actions, tal cual.
//
// Las tiendas de Apple (job `tiendas` de release-desktop.yml) se compilan en
// Codemagic desde el 2026-11-05 (decisión del dueño), con el Mac propio de
// respaldo. Para no copiar sus doscientas sesenta líneas de firma en
// codemagic.yaml —una copia diverge sola, ver AGENTS.md—, Codemagic lee el job
// del workflow y ejecuta sus `run:` en orden, igual que el runner: la lógica vive
// en un sitio y los tests de contrato que ya la vigilan siguen valiendo.
//
// Lo que emula, y nada más:
//   - `if:` con !, &&, ||, paréntesis, always(), success(), failure(),
//     cancelled(), inputs.<x>, steps.<id>.outcome == '<estado>' y comparaciones
//     de cadenas.
//   - `${{ }}` en `env:` con inputs.*, secrets.*, github.event.inputs.*,
//     github.ref_name, github.sha y job.status. Cualquier otra expresión es un
//     error, no una cadena vacía: un paso que se ejecuta con un valor inventado
//     firma o publica otra cosa.
//   - $GITHUB_ENV (también `CLAVE<<DELIM`), $GITHUB_PATH, GITHUB_WORKSPACE,
//     RUNNER_TEMP, GITHUB_RUN_ID y GITHUB_RUN_ATTEMPT (numéricos para el llavero
//     de Apple).
//   - Un paso con `uses:` es un error: aquí no hay acciones de GitHub.
//
// Los secretos salen del entorno del build (grupos e integración de Codemagic)
// con el mismo nombre; `secrets.GITHUB_TOKEN` es SYTUE_GIT_TOKEN, el token de
// LECTURA del grupo git-sytue. La firma es la del Mac propio: si el job que
// encarga manda sus credenciales (SYTUE_MAC_PROPIO_<nombre>, ver firma.go), pisan
// las del grupo `apple-firma` y la integración `Codemagic` en todos los pasos. Los
// pasos de `--saltar` no se ejecutan: los que escriben en GitHub, que Codemagic no
// hace (auditoría CI-03); los hace el job que encargó el build.
//
// Fue .github/actions/apple/codemagic-pasos.py, que leía el YAML con Ruby (o
// Bun); aquí lo lee go.yaml.in/yaml/v3, también con las anclas resueltas.
package codemagicpasos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"

	"go.yaml.in/yaml/v3"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// Leer devuelve el YAML del workflow con las anclas resueltas, como lo dejaba el
// JSON de Ruby: mapas con claves de texto, listas, cadenas, números, booleanos y
// nil. go.yaml.in/yaml/v3 lee `on` como la cadena "on" y no como true (YAML
// 1.2); aquí no se usa.
func Leer(ruta string) (map[string]any, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: el workflow lo nombra quien llama.
	if err != nil {
		return nil, errorf("no se pudo leer ", ruta, ": ", err.Error())
	}
	var crudo any
	if err := yaml.Unmarshal(datos, &crudo); err != nil {
		return nil, errorf("no se pudo leer ", ruta, ": ", err.Error())
	}
	mapa, _ := normalizar(crudo).(map[string]any)
	if mapa == nil {
		mapa = map[string]any{}
	}
	return mapa, nil
}

// normalizar deja las claves de los mapas en texto, como JSON.generate de Ruby
// (to_s de la clave).
func normalizar(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = normalizar(e)
		}
		return x
	case map[any]any:
		res := make(map[string]any, len(x))
		for k, e := range x {
			clave, ok := k.(string)
			if !ok {
				clave = fmt.Sprint(k)
			}
			res[clave] = normalizar(e)
		}
		return res
	case []any:
		for i, e := range x {
			x[i] = normalizar(e)
		}
		return x
	}
	return v
}

// Opciones de una ejecución.
type Opciones struct {
	Workflow string
	Job      string
	// Saltar son los nombres de los pasos que no se ejecutan: los que escriben
	// en GitHub y hace quien encargó el build.
	Saltar []string
	// Seco dice qué pasos correrían, sin ejecutar ninguno.
	Seco bool
	// Entorno del build; nil es el del proceso.
	Entorno map[string]string
	// Dir es el GITHUB_WORKSPACE y donde corren los pasos; vacío es el actual.
	Dir string
	// Salida recibe las líneas «── paso»; nil es la salida estándar.
	Salida io.Writer
	// SalidaPasos y ErroresPasos reciben lo que escriben los pasos; nil es la
	// salida y el error estándar del proceso.
	SalidaPasos, ErroresPasos io.Writer
}

// EntornoDelProceso es el entorno del proceso como mapa.
func EntornoDelProceso() map[string]string {
	res := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			res[k] = v
		}
	}
	return res
}

// buscarEn es shutil.which: el primer ejecutable con ese nombre en el PATH dado.
func buscarEn(nombre, path string) string {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			dir = "."
		}
		ruta := filepath.Join(dir, nombre)
		//nolint:gosec // G703: se busca en el PATH del build, como shutil.which.
		if info, err := os.Stat(ruta); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			return ruta
		}
	}
	return ""
}

func ficheroPrivado(ruta string) error {
	if err := os.WriteFile(ruta, nil, 0o600); err != nil {
		return err
	}
	return os.Chmod(ruta, 0o600)
}

// directorioTemporal crea el directorio de la ejecución, resuelto (en macOS
// /var es /private/var) y privado aunque el umask sea permisivo: el llavero de
// Apple exige RUNNER_TEMP y GITHUB_ENV propios y sin enlaces.
func directorioTemporal() (temporal, githubEnv, githubPath, runnerTemp string, err error) {
	temporal, err = os.MkdirTemp("", "sytue-pasos-")
	if err != nil {
		return "", "", "", "", err
	}
	if resuelto, e := filepath.EvalSymlinks(temporal); e == nil {
		temporal = resuelto
	}
	githubEnv = filepath.Join(temporal, "github_env")
	githubPath = filepath.Join(temporal, "github_path")
	runnerTemp = filepath.Join(temporal, "runner")
	for _, f := range []func() error{
		func() error { return os.Chmod(temporal, 0o700) },
		func() error { return ficheroPrivado(githubEnv) },
		func() error { return ficheroPrivado(githubPath) },
		func() error { return os.MkdirAll(runnerTemp, 0o700) },
		func() error { return os.Chmod(runnerTemp, 0o700) },
	} {
		if err = f(); err != nil {
			_ = os.RemoveAll(temporal)
			return "", "", "", "", err
		}
	}
	return temporal, githubEnv, githubPath, runnerTemp, nil
}

var lineaMultiple = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)<<(.+)$`)

// leerGithubEnv pasa a destino lo que un paso escribió en $GITHUB_ENV, también
// `CLAVE<<DELIM`, y vacía el fichero.
func leerGithubEnv(ruta string, destino map[string]string) error {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero del directorio temporal propio.
	if err != nil {
		return err
	}
	lineas := comopython.Lineas(string(datos))
	for i := 0; i < len(lineas); {
		linea := lineas[i]
		if m := lineaMultiple.FindStringSubmatch(linea); m != nil {
			fin := slices.Index(lineas[i+1:], m[2])
			if fin < 0 {
				// El ValueError de list.index en codemagic-pasos.py.
				return errorf(cadenaPy(m[2]), " is not in list")
			}
			fin += i + 1
			destino[m[1]] = strings.Join(lineas[i+1:fin], "\n")
			i = fin + 1
			continue
		}
		if clave, valor, ok := strings.Cut(linea, "="); ok {
			destino[clave] = valor
		} else if recortar(linea) != "" {
			return errorf("línea de GITHUB_ENV ilegible: ", linea)
		}
		i++
	}
	return os.WriteFile(ruta, nil, 0o600)
}

func leerGithubPath(ruta string) ([]string, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero del directorio temporal propio.
	if err != nil {
		return nil, err
	}
	var caminos []string
	for _, c := range comopython.Lineas(string(datos)) {
		if recortar(c) != "" {
			caminos = append(caminos, c)
		}
	}
	return caminos, os.WriteFile(ruta, nil, 0o600)
}

// interpolarMapa interpola los valores de un `env:` del YAML.
func interpolarMapa(nivel any, contexto *Contexto, destino map[string]string) error {
	mapa, _ := nivel.(map[string]any)
	for clave, valor := range mapa {
		v, err := Interpolar(textoPy(valor), contexto)
		if err != nil {
			return err
		}
		destino[clave] = v
	}
	return nil
}

func listaEntorno(variables map[string]string) []string {
	claves := make([]string, 0, len(variables))
	for k := range variables {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	res := make([]string, 0, len(claves))
	for _, k := range claves {
		res = append(res, k+"="+variables[k])
	}
	return res
}

// codigoDe es el returncode de subprocess: el de salida, o menos la señal que
// mató al proceso.
func codigoDe(err error) (int, error) {
	if err == nil {
		return 0, nil
	}
	var salida *exec.ExitError
	if !errors.As(err, &salida) {
		return 0, err
	}
	if estado, ok := salida.Sys().(syscall.WaitStatus); ok && estado.Signaled() {
		return -int(estado.Signal()), nil
	}
	return salida.ExitCode(), nil
}

func porDefecto(w, otro io.Writer) io.Writer {
	if w == nil {
		return otro
	}
	return w
}

// ejecucion es el estado de un job en marcha.
type ejecucion struct {
	o                     Opciones
	contexto              *Contexto
	shell, temporal       string
	githubEnv, githubPath string
	base, persistente     map[string]string
	caminos               []string
	salida, hijo, hijoErr io.Writer
}

func (x *ejecucion) anunciar(nombre, que string) {
	fmt.Fprintln(x.salida, "── "+nombre+que)
}

// Ejecutar corre los pasos del job y devuelve 1 si alguno falló sin
// `continue-on-error`, 0 si no. Un *Error es lo que codemagic-pasos.py salía con
// 2.
func Ejecutar(o Opciones) (int, error) {
	entorno := map[string]string{}
	if o.Entorno == nil {
		o.Entorno = EntornoDelProceso()
	}
	for k, v := range o.Entorno {
		entorno[k] = v
	}
	// Antes de nada: el contexto y los pasos leen de este entorno.
	delMac, err := firmaDelMac(entorno)
	if err != nil {
		return 0, err
	}
	datos, err := Leer(o.Workflow)
	if err != nil {
		return 0, err
	}
	jobs, _ := datos["jobs"].(map[string]any)
	job, _ := jobs[o.Job].(map[string]any)
	if !verdadPy(jobs[o.Job]) || job == nil {
		return 0, errorf("el workflow no tiene el job ", o.Job)
	}
	if o.Dir == "" {
		if o.Dir, err = os.Getwd(); err != nil {
			return 0, err
		}
	}
	if resuelto, e := filepath.EvalSymlinks(o.Dir); e == nil {
		o.Dir = resuelto
	}
	path, hay := entorno["PATH"]
	if !hay {
		path = os.Getenv("PATH")
	}
	x := &ejecucion{
		o: o, contexto: NuevoContexto(entorno), shell: buscarEn("bash", path),
		persistente: map[string]string{},
		salida:      porDefecto(o.Salida, os.Stdout),
		hijo:        porDefecto(o.SalidaPasos, os.Stdout), hijoErr: porDefecto(o.ErroresPasos, os.Stderr),
	}
	if x.shell == "" {
		x.shell = "/bin/bash"
	}
	if err := x.preparar(entorno); err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(x.temporal) }()
	if delMac {
		fmt.Fprintln(x.salida, "firma: las credenciales del Mac propio (secretos de GitHub), no las de Codemagic")
	}
	for _, nivel := range []any{datos["env"], job["env"]} {
		if err := interpolarMapa(nivel, x.contexto, x.persistente); err != nil {
			return 0, err
		}
	}
	pasos, _ := job["steps"].([]any)
	for _, p := range pasos {
		paso, _ := p.(map[string]any)
		if err := x.paso(paso, entorno); err != nil {
			return 0, err
		}
	}
	if x.contexto.Fallo {
		return 1, nil
	}
	return 0, nil
}

func (x *ejecucion) preparar(entorno map[string]string) error {
	var runnerTemp string
	var err error
	x.temporal, x.githubEnv, x.githubPath, runnerTemp, err = directorioTemporal()
	if err != nil {
		return err
	}
	run, intento := IdentidadJob(entorno)
	repo, hay := entorno["SYTUE_GIT_REPO"]
	if !hay {
		repo = "thinkddr/sytue-one"
	}
	sha, _ := x.contexto.Valor("github.sha")
	x.base = map[string]string{
		"GITHUB_WORKSPACE": x.o.Dir, "RUNNER_TEMP": runnerTemp,
		"GITHUB_ENV": x.githubEnv, "GITHUB_PATH": x.githubPath, "GITHUB_JOB": x.o.Job,
		"GITHUB_RUN_ID": run, "GITHUB_RUN_ATTEMPT": intento,
		"GITHUB_SERVER_URL": "https://github.com",
		"GITHUB_REPOSITORY": repo,
		"GITHUB_SHA":        sha, "GITHUB_REF": "refs/heads/main",
		"GITHUB_REF_NAME": "main", "CI": "true",
	}
	return nil
}

// nombreDe es `paso.get("name") or paso.get("id") or "(sin nombre)"`.
func nombreDe(paso map[string]any) string {
	for _, clave := range []string{"name", "id"} {
		if v := paso[clave]; verdadPy(v) {
			return textoPy(v)
		}
	}
	return "(sin nombre)"
}

func (x *ejecucion) marcar(paso map[string]any, estado string) {
	if id := paso["id"]; verdadPy(id) {
		x.contexto.Pasos[textoPy(id)] = estado
	}
}

func (x *ejecucion) paso(paso map[string]any, entorno map[string]string) error {
	nombre := nombreDe(paso)
	if uses, hay := paso["uses"]; hay {
		return errorf("el paso «", nombre, "» usa una acción (", textoPy(uses), "): aquí no se ejecutan")
	}
	if slices.Contains(x.o.Saltar, nombre) {
		x.anunciar(nombre, ": se salta (lo hace quien encargó el build)")
		x.marcar(paso, "skipped")
		return nil
	}
	var si *string
	if v, hay := paso["if"]; hay && v != nil {
		texto := textoPy(v)
		si = &texto
	}
	corre, err := Condicion(si, x.contexto)
	if err != nil {
		return err
	}
	if !corre {
		x.anunciar(nombre, ": skipped")
		x.marcar(paso, "skipped")
		return nil
	}
	if x.o.Seco {
		x.anunciar(nombre, ": se ejecutaría")
		x.marcar(paso, "success")
		return nil
	}
	variables := map[string]string{}
	for _, nivel := range []map[string]string{entorno, x.base, x.persistente} {
		for k, v := range nivel {
			variables[k] = v
		}
	}
	if err := interpolarMapa(paso["env"], x.contexto, variables); err != nil {
		return err
	}
	if len(x.caminos) > 0 {
		caminos := slices.Clone(x.caminos)
		slices.Reverse(caminos)
		variables["PATH"] = strings.Join(caminos, string(os.PathListSeparator)) + string(os.PathListSeparator) + variables["PATH"]
	}
	run := ""
	if v, hay := paso["run"]; hay {
		run = textoPy(v)
	}
	guion := filepath.Join(x.temporal, "paso.sh")
	if err := os.WriteFile(guion, []byte(run), 0o600); err != nil {
		return err
	}
	x.anunciar(nombre, "")
	//nolint:gosec // G204: el paso es el del workflow.
	orden := exec.CommandContext(context.Background(), x.shell, "--noprofile", "--norc", "-eo", "pipefail", guion)
	orden.Dir, orden.Env = x.o.Dir, listaEntorno(variables)
	orden.Stdin, orden.Stdout, orden.Stderr = os.Stdin, x.hijo, x.hijoErr
	codigo, err := codigoDe(orden.Run())
	if err != nil {
		return err
	}
	if err := leerGithubEnv(x.githubEnv, x.persistente); err != nil {
		return err
	}
	caminos, err := leerGithubPath(x.githubPath)
	if err != nil {
		return err
	}
	x.caminos = append(x.caminos, caminos...)
	resultado := "success"
	if codigo != 0 {
		resultado = "failure"
	}
	x.marcar(paso, resultado)
	if codigo != 0 && !verdadPy(paso["continue-on-error"]) {
		x.anunciar(nombre, fmt.Sprintf(": falló (%d)", codigo))
		x.contexto.Fallo = true
	}
	return nil
}
