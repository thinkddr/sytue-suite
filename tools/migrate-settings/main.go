// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command migrate-settings migra la configuración de un repositorio entre
// GitHub y Sytue Git.
//
//	go run ./tools/migrate-settings --repo unplan-es --direction gh2sg
//	go run ./tools/migrate-settings --repo unplan-es --direction sg2gh --apply
//
// Sin --apply solo enseña lo que haría. Tokens: GH_TOKEN (o GITHUB_TOKEN) y
// SYTUEGIT_TOKEN. Forja y organizaciones: SYTUE_GIT_URL (https://git.sytue.eu),
// GITHUB_ORG (sytue-com) y SYTUE_GIT_ORG (sytue).
//
// El importador de repositorios trae código, ramas, incidencias, PR y releases,
// pero **no** la configuración: protección de ramas, entornos, webhooks, equipos y
// secretos. Eso deja un repositorio que parece completo y no lo está, que es la
// peor forma de fallar.
//
// Funciona en los dos sentidos a propósito. Una herramienta que solo sabe traer
// convierte al destino en el nuevo sitio del que no se puede salir: exactamente el
// problema que se quería resolver al dejar el anterior.
//
// Los VALORES de los secretos no viajan, y no es una limitación de esta
// herramienta: ni GitHub ni Sytue Git permiten leerlos por API —solo devuelven
// nombre y fechas—. Se migran los nombres para que la lista sea reproducible y
// quede constancia de cuáles hay que reponer a mano.
//
// Antes era deploy/sytue-git/bin/migrate-settings.py; opciones, salida y
// códigos de salida son los mismos (2 si los argumentos no valen, 1 si falta un
// token o falló algo al aplicar).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// apiGitHub es variable solo para que las pruebas la apunten a un servidor local.
var apiGitHub = "https://api.github.com"

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

func entorno(nombre, defecto string) string {
	if v, ok := os.LookupEnv(nombre); ok {
		return v
	}
	return defecto
}

// cliente hace las peticiones a las dos APIs: JSON, con 30 s de tope y
// siguiendo redirecciones solo donde las seguía urllib.
var cliente = &http.Client{Timeout: 30 * time.Second, CheckRedirect: comoURLLib}

func comoURLLib(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("demasiadas redirecciones")
	}
	codigo, metodo := req.Response.StatusCode, via[len(via)-1].Method
	if metodo == http.MethodGet || metodo == http.MethodHead ||
		metodo == http.MethodPost && codigo != http.StatusTemporaryRedirect && codigo != http.StatusPermanentRedirect {
		return nil
	}
	return http.ErrUseLastResponse
}

// pedir devuelve el código y el JSON de la respuesta (nil si venía vacía); si
// no es 2xx, el código y los 200 primeros caracteres del cuerpo.
func pedir(url, token, esquema, metodo string, cuerpo any) (int, any, error) {
	var datos io.Reader = http.NoBody
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, nil, err
		}
		datos = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), metodo, url, datos)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", esquema+" "+token)
	req.Header.Set("Accept", "application/json")
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	leido, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		detalle := []rune(comopython.DecodificarUTF8(leido))
		return resp.StatusCode, string(detalle[:min(len(detalle), 200)]), nil
	}
	if len(leido) == 0 {
		return resp.StatusCode, nil, nil
	}
	d := json.NewDecoder(bytes.NewReader(leido))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return 0, nil, fmt.Errorf("%s: respuesta que no es JSON: %w", url, err)
	}
	return resp.StatusCode, v, nil
}

// proteccion de una rama, en el formato neutro que lee un lado y escribe el
// otro. Los valores son los de la API, tal cual (JSON genérico).
type proteccion struct {
	rama, revisiones, descartarObsoletas, exigirEstados, estados, bloquearForzado, bloquearBorrado, exigirFirma any
}

type webhook struct {
	url, eventos, activo, tipoContenido any
}

// plataforma es uno de los dos lados: GitHub o Sytue Git.
type plataforma interface {
	nombre() string
	protecciones(repo string) ([]proteccion, error)
	entornos(repo string) ([]any, error)
	webhooks(repo string) ([]webhook, error)
	nombresDeSecretos(repo string) ([]any, error)
	equipos() (int, error)
	aplicarProteccion(repo string, p proteccion) (int, error)
	aplicarEntorno(repo string, nombre any) (int, error)
	aplicarWebhook(repo string, w webhook) (int, error)
}

// Ayudas para leer JSON genérico como lo leía el guion.

// dict es `v or {}` para un objeto: lo que no es objeto cuenta como vacío.
func dict(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// obtener es `m.get(k, defecto)`: una clave presente con null devuelve nil.
func obtener(m map[string]any, k string, defecto any) any {
	if v, ok := m[k]; ok {
		return v
	}
	return defecto
}

// exigir es `m[k]`, que en el guion paraba todo si faltaba la clave.
func exigir(v any, k string) (any, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("la API devolvió %s donde se esperaba un objeto con %q", comopython.Texto(v), k)
	}
	x, ok := m[k]
	if !ok {
		return nil, fmt.Errorf("falta %q en la respuesta de la API", k)
	}
	return x, nil
}

// cada aplica exigir(·, k) a cada elemento de una lista.
func cada(lista []any, k string) ([]any, error) {
	salida := make([]any, 0, len(lista))
	for _, e := range lista {
		v, err := exigir(e, k)
		if err != nil {
			return nil, err
		}
		salida = append(salida, v)
	}
	return salida, nil
}

func lista(v any) []any {
	l, _ := v.([]any)
	return l
}

func esLista(v any) bool { _, ok := v.([]any); return ok }
func esDict(v any) bool  { _, ok := v.(map[string]any); return ok }

// o es `a or b`.
func o(a, b any) any {
	if comopython.Verdadero(a) {
		return a
	}
	return b
}

var (
	cero    = json.Number("0")
	ninguna = []any{}
)

func ejecutar(args []string, salida, errores io.Writer) int {
	op, codigo := leerOpciones(args, errores)
	if op == nil {
		return codigo
	}

	ghToken := os.Getenv("GH_TOKEN")
	if ghToken == "" {
		ghToken = os.Getenv("GITHUB_TOKEN")
	}
	sgToken := os.Getenv("SYTUEGIT_TOKEN")
	if ghToken == "" || sgToken == "" {
		fmt.Fprintln(errores, "faltan GH_TOKEN y SYTUEGIT_TOKEN en el entorno")
		return 1
	}

	gh := &gitHub{token: ghToken, org: entorno("GITHUB_ORG", "sytue-com"), api: apiGitHub}
	sg := &sytueGit{token: sgToken, org: entorno("SYTUE_GIT_ORG", "sytue"), api: entorno("SYTUE_GIT_URL", "https://git.sytue.eu") + "/api/v1"}
	var origen, destino plataforma = gh, sg
	if op.direccion == "sg2gh" {
		origen, destino = sg, gh
	}
	if err := migrar(op, origen, destino, salida); err != nil {
		if errors.Is(err, errHuboFallos) {
			return 1
		}
		fmt.Fprintf(errores, "migrate-settings: %v\n", err)
		return 1
	}
	return 0
}

var errHuboFallos = errors.New("hubo fallos al aplicar")

type opciones struct {
	repo, repoDestino, direccion string
	aplicar                      bool
}

// leerOpciones hace lo que argparse: --repo y --direction obligatorios, la
// dirección entre las dos admitidas, y 2 como código si algo no vale.
func leerOpciones(args []string, errores io.Writer) (*opciones, int) {
	fs := flag.NewFlagSet("migrate-settings", flag.ContinueOnError)
	fs.SetOutput(errores)
	op := &opciones{}
	fs.StringVar(&op.repo, "repo", "", "nombre en el ORIGEN")
	fs.StringVar(&op.repoDestino, "dest-repo", "", "nombre en el DESTINO si difiere del origen (sytueOne en GitHub es one en la forja)")
	fs.StringVar(&op.direccion, "direction", "", "gh2sg: de GitHub a Sytue Git. sg2gh: al revés.")
	fs.BoolVar(&op.aplicar, "apply", false, "aplica; sin esto solo informa")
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
	case !puestas["repo"] || !puestas["direction"]:
		falla = "faltan argumentos obligatorios: --repo y --direction"
	case op.direccion != "gh2sg" && op.direccion != "sg2gh":
		falla = fmt.Sprintf("--direction: %q no vale (gh2sg o sg2gh)", op.direccion)
	case fs.NArg() > 0:
		falla = "argumentos no reconocidos: " + strings.Join(fs.Args(), " ")
	}
	if falla != "" {
		fmt.Fprintf(errores, "migrate-settings: error: %s\n", falla)
		return nil, 2
	}
	if op.repoDestino == "" {
		op.repoDestino = op.repo
	}
	return op, 0
}

func migrar(op *opciones, origen, destino plataforma, salida io.Writer) error {
	simulacion := "   (simulación)"
	if op.aplicar {
		simulacion = ""
	}
	fmt.Fprintf(salida, "%s → %s   %s → %s%s\n\n", origen.nombre(), destino.nombre(), op.repo, op.repoDestino, simulacion)

	protecciones, err := origen.protecciones(op.repo)
	if err != nil {
		return err
	}
	entornos, err := origen.entornos(op.repo)
	if err != nil {
		return err
	}
	webhooks, err := origen.webhooks(op.repo)
	if err != nil {
		return err
	}
	secretos, err := origen.nombresDeSecretos(op.repo)
	if err != nil {
		return err
	}
	equipos, err := origen.equipos()
	if err != nil {
		return err
	}

	fmt.Fprintf(salida, "  protección de ramas  %d\n", len(protecciones))
	fmt.Fprintf(salida, "  entornos             %d\n", len(entornos))
	fmt.Fprintf(salida, "  webhooks             %d\n", len(webhooks))
	fmt.Fprintf(salida, "  equipos              %d\n", equipos)
	fmt.Fprintf(salida, "  secretos             %d  (solo nombres; los valores no son legibles)\n", len(secretos))

	if !op.aplicar {
		for _, p := range protecciones {
			fmt.Fprintf(salida, "    · rama %s: %s revisiones, estados=%s\n",
				comopython.Texto(p.rama), comopython.Texto(p.revisiones), comopython.Texto(p.exigirEstados))
		}
		for _, e := range entornos {
			fmt.Fprintf(salida, "    · entorno %s\n", comopython.Texto(e))
		}
		for _, s := range secretos {
			fmt.Fprintf(salida, "    · secreto %s — reponer a mano\n", comopython.Texto(s))
		}
		fmt.Fprint(salida, "\n  simulación: no se ha cambiado nada. Añade --apply.\n")
		return nil
	}
	return aplicar(op.repoDestino, destino, protecciones, entornos, webhooks, secretos, salida)
}

func aplicar(repo string, destino plataforma, protecciones []proteccion, entornos []any, webhooks []webhook, secretos []any, salida io.Writer) error {
	fallos := 0
	informar := func(codigo int, validos []int, que string) {
		marca := "✓"
		if !slices.Contains(validos, codigo) {
			marca = "✗"
			fallos++
		}
		fmt.Fprintf(salida, "  %s %s (%d)\n", marca, que, codigo)
	}
	for _, p := range protecciones {
		codigo, err := destino.aplicarProteccion(repo, p)
		if err != nil {
			return err
		}
		informar(codigo, []int{200, 201, 204}, "protección "+comopython.Texto(p.rama))
	}
	for _, e := range entornos {
		codigo, err := destino.aplicarEntorno(repo, e)
		if err != nil {
			return err
		}
		informar(codigo, []int{200, 201, 204, 409}, "entorno "+comopython.Texto(e))
	}
	for _, w := range webhooks {
		codigo, err := destino.aplicarWebhook(repo, w)
		if err != nil {
			return err
		}
		informar(codigo, []int{200, 201}, "webhook "+comopython.Texto(w.url))
	}

	if len(secretos) > 0 {
		fmt.Fprint(salida, "\n  Secretos a reponer a mano en el destino (sus valores no son\n")
		fmt.Fprint(salida, "  legibles en el origen, ni por esta herramienta ni por ninguna):\n")
		for _, s := range secretos {
			fmt.Fprintf(salida, "    %s\n", comopython.Texto(s))
		}
	}
	if fallos > 0 {
		return errHuboFallos
	}
	return nil
}
