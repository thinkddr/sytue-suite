// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// tiendas-escritorio valida y genera los manifiestos de publicación de las siete
// apps de escritorio nativas en Windows (Microsoft Store Win32 + WinGet) y Linux
// (Flathub + Snap Store).
//
//	tiendas-escritorio validar
//	tiendas-escritorio winget  --version X.Y.Z --base-url URL --sumas FICHERO --salida DIR
//	tiendas-escritorio msstore --version X.Y.Z --base-url URL --sumas FICHERO --salida DIR
//	tiendas-escritorio flathub --version X.Y.Z --fecha YYYY-MM-DD --base-url URL --sumas FICHERO --salida DIR
//	tiendas-escritorio snap    --version X.Y.Z --base-url URL --sumas FICHERO --salida DIR
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type programa struct {
	raiz    string
	salida  io.Writer
	errores io.Writer
}

func main() {
	raiz, err := raizDelRepo()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p := &programa{raiz: raiz, salida: os.Stdout, errores: os.Stderr}
	os.Exit(p.correr(os.Args[1:]))
}

func raizDelRepo() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "apps", "fyne", "scripts", "empaquetar.sh")); err == nil && info.Mode().IsRegular() {
			return dir, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", errors.New("tiendas-escritorio: no encuentro apps/fyne/scripts/empaquetar.sh")
		}
		dir = padre
	}
}

func (p *programa) correr(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(p.errores, "uso: tiendas-escritorio {validar|winget|msstore|flathub|snap} [opciones]")
		return 2
	}
	var err error
	switch args[0] {
	case "validar":
		err = p.validarTodo()
	case "winget":
		err = p.cmdGenerar("winget", args[1:])
	case "msstore":
		err = p.cmdGenerar("msstore", args[1:])
	case "flathub":
		err = p.cmdGenerar("flathub", args[1:])
	case "snap":
		err = p.cmdGenerar("snap", args[1:])
	default:
		fmt.Fprintf(p.errores, "tiendas-escritorio: orden desconocida %q\n", args[0])
		return 2
	}
	if err != nil {
		fmt.Fprintf(p.errores, "tiendas-escritorio: %v\n", err)
		return 1
	}
	return 0
}

type opcionesGenerar struct {
	version string
	fecha   string
	baseURL string
	sumas   string
	salida  string
}

var (
	reSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	reFecha  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reSHA256 = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

func (p *programa) cmdGenerar(modo string, args []string) error {
	fs := flag.NewFlagSet(modo, flag.ContinueOnError)
	fs.SetOutput(p.errores)
	var o opcionesGenerar
	fs.StringVar(&o.version, "version", "", "versión semántica X.Y.Z (sin prefijo v)")
	fs.StringVar(&o.fecha, "fecha", "", "fecha YYYY-MM-DD (obligatoria en flathub)")
	fs.StringVar(&o.baseURL, "base-url", "", "URL base HTTPS donde se publican los artefactos de la release")
	fs.StringVar(&o.sumas, "sumas", "", "fichero SHA256SUMS con los artefactos de la release")
	fs.StringVar(&o.salida, "salida", "", "directorio de salida")
	if err := fs.Parse(args); err != nil {
		return err
	}
	o.version = strings.TrimPrefix(strings.TrimSpace(o.version), "v")
	if !reSemver.MatchString(o.version) {
		return fmt.Errorf("--version debe tener formato X.Y.Z (recibido %q)", o.version)
	}
	if strings.TrimSpace(o.baseURL) == "" {
		o.baseURL = "https://github.com/thinkddr/sytue-suite/releases/download/v" + o.version
	}
	if !strings.HasPrefix(o.baseURL, "https://") {
		return fmt.Errorf("--base-url debe ser una URL https (recibido %q)", o.baseURL)
	}
	o.baseURL = strings.TrimRight(o.baseURL, "/")
	if o.sumas == "" || o.salida == "" {
		return errors.New("--sumas y --salida son obligatorios")
	}
	if modo == "flathub" && !reFecha.MatchString(o.fecha) {
		return fmt.Errorf("--fecha debe tener formato YYYY-MM-DD (recibido %q)", o.fecha)
	}
	sumas, err := leerSumas(o.sumas)
	if err != nil {
		return err
	}
	switch modo {
	case "winget":
		return p.generarWinGet(o, sumas)
	case "msstore":
		return p.generarMSStore(o, sumas)
	case "flathub":
		return p.generarFlathub(o, sumas)
	case "snap":
		return p.generarSnap(o, sumas)
	default:
		return fmt.Errorf("modo no soportado %q", modo)
	}
}

func leerSumas(ruta string) (map[string]string, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero SHA256SUMS indicado por el operador o el CI.
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for linea := range strings.SplitSeq(string(datos), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		campos := strings.Fields(linea)
		if len(campos) < 2 {
			continue
		}
		h := strings.ToLower(campos[0])
		if !reSHA256.MatchString(h) {
			continue
		}
		nombre := filepath.Base(strings.TrimPrefix(campos[1], "*"))
		out[nombre] = h
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no contiene ninguna suma SHA-256 válida", ruta)
	}
	return out, nil
}

var (
	reID       = regexp.MustCompile(`(?m)^\s*ID\s*=\s*"([^"]+)"`)
	reNombre   = regexp.MustCompile(`(?m)^\s*Name\s*=\s*"([^"]+)"`)
	reEsquema  = regexp.MustCompile(`(?m)^\s*esquema\s*=\s*"([^"]+)"`)
	reConjunto = regexp.MustCompile(`(?m)^\s*conjunto_apple\s*=\s*"([^"]*)"`)
)

type metaApp struct {
	clave    string
	id       string
	nombre   string
	conjunto bool
}

func leerMetaApp(ruta, app string) (metaApp, []string, error) {
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: ruta controlada del repositorio.
	if err != nil {
		return metaApp{}, nil, err
	}
	txt := string(raw)
	m := metaApp{clave: app}
	if x := reID.FindStringSubmatch(txt); len(x) > 1 {
		m.id = x[1]
	}
	if x := reNombre.FindStringSubmatch(txt); len(x) > 1 {
		m.nombre = x[1]
	}
	var contenidas []string
	if x := reConjunto.FindStringSubmatch(txt); len(x) > 1 && strings.TrimSpace(x[1]) != "" {
		m.conjunto = true
		for n := range strings.SplitSeq(x[1], ",") {
			if n = strings.TrimSpace(n); n != "" {
				contenidas = append(contenidas, n)
			}
		}
		if esq := reEsquema.FindStringSubmatch(txt); len(esq) > 1 {
			if suf := strings.TrimPrefix(esq[1], "sytue-"); suf != "" {
				m.nombre = "Sytue " + strings.ToUpper(suf[:1]) + suf[1:]
			}
		}
	}
	return m, contenidas, nil
}

// appsTienda devuelve las siete apps publicables en las tiendas de escritorio
// (las de cmd/ menos demo y las contenidas en conjunto_apple).
func (p *programa) appsTienda() ([]metaApp, error) {
	cmdDir := filepath.Join(p.raiz, "apps", "fyne", "cmd")
	entradas, err := os.ReadDir(cmdDir)
	if err != nil {
		return nil, err
	}
	var todas []string
	for _, e := range entradas {
		if !e.IsDir() || e.Name() == "demo" {
			continue
		}
		if info, err := os.Stat(filepath.Join(cmdDir, e.Name(), "FyneApp.toml")); err == nil && info.Mode().IsRegular() {
			todas = append(todas, e.Name())
		}
	}
	slices.Sort(todas)
	dentro := map[string]bool{}
	metas := make(map[string]metaApp, len(todas))
	for _, app := range todas {
		m, contenidas, err := leerMetaApp(filepath.Join(cmdDir, app, "FyneApp.toml"), app)
		if err != nil {
			return nil, err
		}
		for _, c := range contenidas {
			dentro[c] = true
		}
		metas[app] = m
	}
	r := make([]metaApp, 0, len(todas))
	for _, app := range todas {
		if !dentro[app] {
			r = append(r, metas[app])
		}
	}
	return r, nil
}
