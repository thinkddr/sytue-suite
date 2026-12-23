// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command recuperar-marca-publicacion recupera sólo la marca de un run que ya
// verificó todas sus imágenes.
//
//	go run ./tools/recuperar-marca-publicacion --run <run-id> --tag vX.Y.Z [--perfil piloto|completo]
//	go run ./tools/recuperar-marca-publicacion --run <run-id> --tag vX.Y.Z --publicar
//
// Usa la sesión existente de gh; nunca extrae ni guarda su credencial. Por
// defecto sólo muestra el manifiesto. --publicar crea una etiqueta anotada y su
// referencia, sin reconstruir imágenes ni lanzar los clientes de escritorio. No
// mueve marcas.
//
// Antes era scripts/recuperar-marca-publicacion.py, y el job `marcar` de
// imagenes-produccion.yml lo sigue proponiendo cuando no puede crear la marca:
// opciones, mensajes y códigos de salida son los mismos (1 con «Error: …» si
// algo no cuadra, 2 si los argumentos no valen).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

const (
	repo = "thinkddr/sytue-one"
	// Los nombres de los jobs de .github/workflows/imagenes-produccion.yml.
	cierre     = "Comprobar lo publicado y sus digest"
	marca      = "Firmar y marcar como desplegable"
	escritorio = "Encadenar release de escritorio"
	turno      = "Construir y publicar (turno "
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// errNoSeEncuentra es el 404 de una petición que admite que falte el recurso.
var errNoSeEncuentra = errors.New("no existe")

// api llama a `gh api repos/<repo>/<ruta>`; con datos, por POST con el JSON en
// la entrada estándar. Devuelve la salida tal cual.
func api(ruta string, datos any, puedeFaltar, crudo bool) ([]byte, error) {
	args := []string{"api", "repos/" + repo + "/" + ruta}
	var entrada []byte
	if datos != nil {
		var err error
		if entrada, err = json.Marshal(datos); err != nil {
			return nil, err
		}
		args = append(args, "--method", "POST", "--input", "-")
	}
	salida, errores, err := gh(args, entrada)
	// gh reciente protege las secuencias ANSI de los logs. No se muestran: se
	// analiza únicamente el manifiesto de texto conocido. Versiones anteriores
	// no tienen esta opción, así que sólo se usa cuando gh la solicita.
	if err != nil && crudo && strings.Contains(errores, "pass --allow-escape-sequences") {
		salida, errores, err = gh(append(args, "--allow-escape-sequences"), nil)
	}
	// Sin gh (o sin poder lanzarlo) no hay respuesta de GitHub que interpretar.
	if sale := (*exec.ExitError)(nil); err != nil && !errors.As(err, &sale) {
		return nil, err
	}
	if err != nil {
		if puedeFaltar && strings.Contains(errores, "HTTP 404") {
			return nil, errNoSeEncuentra
		}
		ruta, _, _ = strings.Cut(ruta, "?")
		return nil, fmt.Errorf("GitHub rechazó %s; no se publica la marca", ruta)
	}
	return salida, nil
}

func gh(args []string, entrada []byte) (salida []byte, errores string, err error) {
	cmd := exec.CommandContext(context.Background(), "gh", args...)
	if entrada != nil {
		cmd.Stdin = bytes.NewReader(entrada)
	}
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err = cmd.Run()
	return so.Bytes(), se.String(), err
}

// leer es api() + json.loads().
func leer(ruta string, v any) error {
	salida, err := api(ruta, nil, false, false)
	if err != nil {
		return err
	}
	return json.Unmarshal(salida, v)
}

// leerSiExiste es leer() que admite el 404: false si no existe.
func leerSiExiste(ruta string, v any) (bool, error) {
	salida, err := api(ruta, nil, true, false)
	if errors.Is(err, errNoSeEncuentra) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Un `null` en JSON era None, lo mismo que no existir.
	if strings.TrimSpace(string(salida)) == "null" {
		return false, nil
	}
	return true, json.Unmarshal(salida, v)
}

type objetoGit struct {
	Type string `json:"type"`
	Sha  string `json:"sha"`
}

type referencia struct {
	Object objetoGit `json:"object"`
}

type etiqueta struct {
	Object  objetoGit `json:"object"`
	Message string    `json:"message"`
}

type job struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
}

type ejecucion struct {
	Status         string `json:"status"`
	Conclusion     string `json:"conclusion"`
	Path           string `json:"path"`
	HeadSha        string `json:"head_sha"`
	RunAttempt     int64  `json:"run_attempt"`
	HeadRepository struct {
		FullName string `json:"full_name"`
	} `json:"head_repository"`
}

var marcaDeTiempo = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\S+Z `)

// cuerpo saca del log del cierre verde el manifiesto que va en la marca.
func cuerpo(log, version, perfil, commit, registro string) (string, error) {
	lineas := comopython.Lineas(log)
	for i, l := range lineas {
		lineas[i] = marcaDeTiempo.ReplaceAllString(l, "")
	}
	var inicios []int
	for i, l := range lineas {
		if l == "sytue-desplegable 1" {
			inicios = append(inicios, i)
		}
	}
	if len(inicios) != 1 {
		return "", errors.New("el job no contiene un único manifiesto de publicación")
	}
	inicio := inicios[0]
	cabecera := []string{
		"sytue-desplegable 1", "version: " + version, "perfil: " + perfil,
		"commit: " + commit, "registro: " + registro,
	}
	if !slices.Equal(lineas[inicio:min(inicio+5, len(lineas))], cabecera) {
		return "", errors.New("el manifiesto no corresponde al tag, commit, perfil o registro")
	}
	digest := regexp.MustCompile(`^sha256:[0-9a-f]{64}  [a-z0-9-]+:` + regexp.QuoteMeta(version) + `$`)
	var digests, nombres []string
	for _, l := range lineas[inicio+5:] {
		if !digest.MatchString(l) {
			break
		}
		digests = append(digests, l)
		nombres = append(nombres, strings.Split(l, "  ")[1])
	}
	// El cierre verde ya exigió igualdad con arquitecturas-imagen.sh de ESTE
	// commit. Aquí no se mantiene un segundo catálogo ni se inventan digests.
	arrancan := regexp.MustCompile(`^✓ las (\d+) imágenes de ` + regexp.QuoteMeta(version) + ` arrancan en su destino$`)
	var cuentas []int
	for _, l := range lineas {
		if m := arrancan.FindStringSubmatch(l); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				n = -1
			}
			cuentas = append(cuentas, n)
		}
	}
	if len(cuentas) != 1 || cuentas[0] != len(nombres) || len(nombres) < 20 || !estrictamenteOrdenados(nombres) {
		return "", errors.New("el manifiesto está incompleto, desordenado o duplica imágenes")
	}
	return strings.Join(slices.Concat(cabecera, digests), "\n") + "\n", nil
}

// estrictamenteOrdenados es `nombres == sorted(set(nombres))`.
func estrictamenteOrdenados(nombres []string) bool {
	for i := 1; i < len(nombres); i++ {
		if nombres[i-1] >= nombres[i] {
			return false
		}
	}
	return true
}

func validarJobs(jobs []job) (int64, error) {
	var cierres, marcas, turnos []job
	for _, j := range jobs {
		switch {
		case j.Name == cierre:
			cierres = append(cierres, j)
		case j.Name == marca:
			marcas = append(marcas, j)
		case strings.HasPrefix(j.Name, turno):
			turnos = append(turnos, j)
		}
	}
	turnosVerdes := len(turnos) == 3
	for _, j := range turnos {
		turnosVerdes = turnosVerdes && j.Conclusion == "success"
	}
	if len(cierres) != 1 || cierres[0].Conclusion != "success" ||
		len(marcas) != 1 || marcas[0].Conclusion != "failure" || !turnosVerdes {
		return 0, errors.New("sólo se recupera una marca fallida tras tres turnos y cierre verdes")
	}
	for _, j := range jobs {
		if j.Conclusion != "success" && j.Name != marca && j.Name != escritorio {
			return 0, errors.New("hay otro job fallido o incompleto; no se publica")
		}
	}
	return cierres[0].ID, nil
}

func resolver(ref referencia) (string, error) {
	obj := ref.Object
	for range 5 {
		if obj.Type == "commit" {
			return obj.Sha, nil
		}
		if obj.Type != "tag" {
			break
		}
		var tag etiqueta
		if err := leer("git/tags/"+obj.Sha, &tag); err != nil {
			return "", err
		}
		obj = tag.Object
	}
	return "", errors.New("la referencia no resuelve a un commit")
}

func comprobarMarca(ref referencia, manifiesto, commit string) error {
	if ref.Object.Type != "tag" {
		return errors.New("la marca existente no es anotada; no se mueve")
	}
	var tag etiqueta
	if err := leer("git/tags/"+ref.Object.Sha, &tag); err != nil {
		return err
	}
	if tag.Object.Type != "commit" || tag.Object.Sha != commit {
		return errors.New("la marca existente apunta a otro commit; no se mueve")
	}
	if strings.TrimRight(tag.Message, "\n") != strings.TrimRight(manifiesto, "\n") {
		return errors.New("la marca existente contiene otro manifiesto; no se mueve")
	}
	return nil
}

type opciones struct {
	run                   int64
	tag, perfil, registro string
	publicar              bool
}

// leerOpciones hace lo que argparse: --run y --tag obligatorios, --perfil entre
// los dos admitidos, y 2 como código si algo no vale (0 con -h).
func leerOpciones(args []string, errores io.Writer) (*opciones, int) {
	fs := flag.NewFlagSet("recuperar-marca-publicacion", flag.ContinueOnError)
	fs.SetOutput(errores)
	op := &opciones{}
	fs.Func("run", "id del run de imagenes-produccion (obligatorio)", func(s string) error {
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		op.run = n
		return err
	})
	fs.StringVar(&op.tag, "tag", "", "vX.Y.Z (obligatorio)")
	fs.StringVar(&op.perfil, "perfil", "completo", "piloto o completo")
	fs.StringVar(&op.registro, "registro", "ghcr.io/thinkddr", "registro de las imágenes")
	fs.BoolVar(&op.publicar, "publicar", false, "crea la marca; sin esto sólo la muestra")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, 0
		}
		return nil, 2
	}
	puestas := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { puestas[f.Name] = true })
	var falla string
	switch {
	case !puestas["run"] || !puestas["tag"]:
		falla = "faltan argumentos obligatorios: --run y --tag"
	case op.perfil != "piloto" && op.perfil != "completo":
		falla = fmt.Sprintf("--perfil: %q no vale (piloto o completo)", op.perfil)
	case fs.NArg() > 0:
		falla = "argumentos no reconocidos: " + strings.Join(fs.Args(), " ")
	}
	if falla != "" {
		fmt.Fprintf(errores, "recuperar-marca-publicacion: error: %s\n", falla)
		return nil, 2
	}
	return op, 0
}

var formatoTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

func ejecutar(args []string, salida, errores io.Writer) int {
	op, codigo := leerOpciones(args, errores)
	if op == nil {
		return codigo
	}
	if err := recuperar(op, salida, errores); err != nil {
		fmt.Fprintf(errores, "Error: %v\n", err)
		return 1
	}
	return 0
}

func recuperar(op *opciones, salida, errores io.Writer) error {
	if !formatoTag.MatchString(op.tag) || op.run <= 0 {
		return errors.New("se exige un run positivo y un tag vX.Y.Z")
	}
	if op.registro != "ghcr.io/thinkddr" {
		return errors.New("esta recuperación sólo admite el registro de producción")
	}
	run, err := runDelTag(op)
	if err != nil {
		return err
	}
	commit := run.HeadSha
	manifiesto, err := manifiestoDelCierre(op, run)
	if err != nil {
		return err
	}
	if err := firmaDesactivada(commit); err != nil {
		return err
	}
	nombre := "desplegable/" + op.perfil + "/" + op.tag
	rutaRef := "git/ref/tags/" + nombre
	var existente referencia
	if existe, err := leerSiExiste(rutaRef, &existente); err != nil {
		return err
	} else if existe {
		if err := comprobarMarca(existente, manifiesto, commit); err != nil {
			return err
		}
		fmt.Fprintf(salida, "La marca %s ya contiene el manifiesto verificado; sin cambios.\n", nombre)
		return nil
	}
	if !op.publicar {
		fmt.Fprint(salida, manifiesto)
		fmt.Fprintln(errores, "Validado. Añade --publicar para crear sólo la marca.")
		return nil
	}
	return publicar(nombre, rutaRef, manifiesto, commit, salida)
}

// runDelTag lee el run, exige que sea una publicación fallida de este
// repositorio y que el tag siga apuntando al commit que construyó.
func runDelTag(op *opciones) (ejecucion, error) {
	var run ejecucion
	if err := leer(fmt.Sprintf("actions/runs/%d", op.run), &run); err != nil {
		return run, err
	}
	if run.Status != "completed" || run.Conclusion != "failure" ||
		run.Path != ".github/workflows/imagenes-produccion.yml" || run.HeadRepository.FullName != repo {
		return run, errors.New("el run no es una publicación fallida de este repositorio")
	}
	var tagRef referencia
	if err := leer("git/ref/tags/"+comopython.Citar(op.tag, ""), &tagRef); err != nil {
		return run, err
	}
	if resuelto, err := resolver(tagRef); err != nil {
		return run, err
	} else if resuelto != run.HeadSha {
		return run, errors.New("el tag ya no apunta al commit que construyó el run")
	}
	return run, nil
}

// manifiestoDelCierre valida los jobs del intento y saca el manifiesto del
// log del job de cierre.
func manifiestoDelCierre(op *opciones, run ejecucion) (string, error) {
	var jobs struct {
		TotalCount int   `json:"total_count"`
		Jobs       []job `json:"jobs"`
	}
	if err := leer(fmt.Sprintf("actions/runs/%d/attempts/%d/jobs?per_page=100", op.run, run.RunAttempt), &jobs); err != nil {
		return "", err
	}
	if jobs.TotalCount != len(jobs.Jobs) {
		return "", errors.New("no se recibieron todos los jobs")
	}
	idCierre, err := validarJobs(jobs.Jobs)
	if err != nil {
		return "", err
	}
	log, err := api(fmt.Sprintf("actions/jobs/%d/logs", idCierre), nil, false, true)
	if err != nil {
		return "", err
	}
	return cuerpo(comopython.SaltosUniversales(string(log)), op.tag, op.perfil, run.HeadSha, op.registro)
}

// firmaDesactivada se niega a seguir si la firma está habilitada: entonces se
// recupera por el entorno protegido, nunca se baja silenciosamente a una
// etiqueta sin firma. Se mira también main por si la clave se activó después
// de cortar este tag.
func firmaDesactivada(commit string) error {
	for _, ref := range []string{commit, "main"} {
		var clave any
		if existe, err := leerSiExiste("contents/deploy/firma/publicacion.pub?ref="+ref, &clave); err != nil {
			return err
		} else if existe {
			return errors.New("la firma está activada: requiere recuperación en el entorno publicacion")
		}
	}
	return nil
}

func publicar(nombre, rutaRef, manifiesto, commit string, salida io.Writer) error {
	creada, err := api("git/tags", struct {
		Tag     string `json:"tag"`
		Message string `json:"message"`
		Object  string `json:"object"`
		Type    string `json:"type"`
	}{nombre, manifiesto, commit, "commit"}, false, false)
	if err != nil {
		return err
	}
	var anotada struct {
		Sha string `json:"sha"`
	}
	if err := json.Unmarshal(creada, &anotada); err != nil {
		return err
	}
	if _, err := api("git/refs", struct {
		Ref string `json:"ref"`
		Sha string `json:"sha"`
	}{"refs/tags/" + nombre, anotada.Sha}, false, false); err != nil {
		return err
	}
	var hecha referencia
	if err := leer(rutaRef, &hecha); err != nil {
		return err
	}
	if err := comprobarMarca(hecha, manifiesto, commit); err != nil {
		return err
	}
	fmt.Fprintf(salida, "Publicada y verificada %s: %s, %d imágenes.\n", nombre, commit, len(comopython.Lineas(manifiesto))-5)
	return nil
}
