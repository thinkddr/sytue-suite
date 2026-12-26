// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package llaverotest tiene los dobles del llavero de Apple para las pruebas:
// un Security sintético en proceso (ninguna llamada llega a /usr/bin/security)
// y un job de mentira con su RUNNER_TEMP y su GITHUB_ENV. Lo usan las pruebas
// de tools/internal/llavero y las de contrato de tools/pruebasfyne.
package llaverotest

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/llavero"
)

// Security sustituye a /usr/bin/security: lleva la lista de búsqueda, los dos
// defaults y los certificados añadidos, y apunta cada llamada.
type Security struct {
	T        testing.TB
	Defaults []string
	Paths    []string
	Llamadas [][]string
	// CambiarDefaultAlCrear hace que create-keychain ponga el nuevo como default.
	CambiarDefaultAlCrear bool
	// ReemplazarAlDesbloquear y ReemplazarAlImportar sustituyen el DB de forma
	// atómica, como hace Security de verdad en algunas escrituras.
	ReemplazarAlDesbloquear, ReemplazarAlImportar bool
	Certificados                                  [][]byte
}

// NuevoSecurity es el Security de un Mac con el login como default y otro
// llavero (con espacios en la ruta) en la lista de búsqueda.
func NuevoSecurity(t testing.TB) *Security {
	return &Security{
		T:        t,
		Defaults: []string{"/fixture/login.keychain-db", "/fixture/login.keychain-db"},
		Paths:    []string{"/fixture/login.keychain-db", "/fixture/otra carpeta/own.keychain-db"},
	}
}

func citar(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func (s *Security) reemplazar(ruta string) {
	sustituto := filepath.Join(filepath.Dir(ruta), "security-write.tmp")
	f, err := os.OpenFile(sustituto, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: directorio de la prueba.
	if err != nil {
		s.T.Fatal(err)
	}
	_ = f.Close()
	if err := os.Rename(sustituto, ruta); err != nil {
		s.T.Fatal(err)
	}
}

// Herramienta es el doble de Llavero.Herramienta.
func (s *Security) Herramienta(argv []string, _ bool) []byte { //nolint:gocyclo // un caso por orden de Security.
	if argv[0] != "/usr/bin/security" {
		s.T.Fatalf("no se permiten programas alternativos: %q", argv)
	}
	s.Llamadas = append(s.Llamadas, slices.Clone(argv))
	accion := argv[1]
	switch accion {
	case "default-keychain", "list-keychains":
		if slices.Contains(argv, "-s") {
			s.T.Fatalf("el contrato prohíbe escribir default/search-list: %q", argv)
		}
		if accion == "default-keychain" {
			i := 0
			if slices.Contains(argv, "-d") {
				i = 1
			}
			return []byte(citar(s.Defaults[i]) + "\n")
		}
		var lineas []string
		for _, p := range s.Paths {
			lineas = append(lineas, citar(p))
		}
		return []byte(strings.Join(lineas, "\n") + "\n")
	case "find-certificate":
		var b bytes.Buffer
		for _, c := range s.Certificados {
			_ = pem.Encode(&b, &pem.Block{Type: "CERTIFICATE", Bytes: c})
		}
		return b.Bytes()
	}
	ruta := argv[len(argv)-1]
	if accion == "import" || accion == "add-certificates" {
		ruta = argv[slices.Index(argv, "-k")+1]
	}
	switch accion {
	case "create-keychain":
		f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: directorio de la prueba.
		if err != nil {
			s.T.Fatal(err)
		}
		_ = f.Close()
		s.Paths = append(s.Paths, ruta)
		if s.CambiarDefaultAlCrear {
			s.Defaults = []string{ruta, ruta}
		}
	case "delete-keychain":
		if err := os.Remove(ruta); err != nil {
			s.T.Fatal(err)
		}
		s.Paths = slices.DeleteFunc(s.Paths, func(p string) bool { return p == ruta })
	case "add-certificates":
		datos, err := os.ReadFile(argv[len(argv)-1])
		if err != nil {
			s.T.Fatal(err)
		}
		s.Certificados = append(s.Certificados, datos)
	case "set-keychain-settings", "unlock-keychain", "import", "set-key-partition-list":
		if (accion == "unlock-keychain" && s.ReemplazarAlDesbloquear) || (accion == "import" && s.ReemplazarAlImportar) {
			s.reemplazar(ruta)
		}
	default:
		s.T.Fatalf("operación sintética no declarada: %q", argv)
	}
	return []byte{}
}

// BorroLlavero dice si alguna llamada fue delete-keychain.
func (s *Security) BorroLlavero() bool {
	for _, l := range s.Llamadas {
		if l[1] == "delete-keychain" {
			return true
		}
	}
	return false
}

// Job es un job de mentira: RUNNER_TEMP (Raiz), GITHUB_ENV, run 12345 intento 1
// y el Security sintético.
type Job struct {
	T        testing.TB
	Raiz     string
	Env      string
	Security *Security
	Salida   *bytes.Buffer
	Llavero  *llavero.Llavero
}

// NuevoJob prepara el job y pone GITHUB_ENV en el entorno del proceso.
func NuevoJob(t testing.TB, raiz string) *Job {
	t.Helper()
	env := filepath.Join(raiz, "github-env")
	if err := os.WriteFile(env, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_ENV", env)
	j := &Job{T: t, Raiz: raiz, Env: env, Security: NuevoSecurity(t), Salida: &bytes.Buffer{}}
	j.Llavero = &llavero.Llavero{
		Herramienta: j.Security.Herramienta,
		Entorno:     func() (string, string, string) { return raiz, "12345", "1" },
		Salida:      j.Salida,
	}
	return j
}

// Exportados es lo que el llavero dejó en GITHUB_ENV.
func (j *Job) Exportados() map[string]string {
	datos, err := os.ReadFile(j.Env)
	if err != nil {
		j.T.Fatal(err)
	}
	res := map[string]string{}
	for _, l := range strings.Split(strings.TrimRight(string(datos), "\n"), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			res[k] = v
		}
	}
	return res
}

// Adoptar pone en el entorno del proceso lo que exportó `crear`, como haría el
// runner en los pasos siguientes, y devuelve la ruta del estado.
func (j *Job) Adoptar() string {
	j.T.Helper()
	v := j.Exportados()
	j.T.Setenv("SYTUE_APPLE_SIGNING_STATE", v["SYTUE_APPLE_SIGNING_STATE"])
	j.T.Setenv("SYTUE_APPLE_JOB_DIR", v["SYTUE_APPLE_JOB_DIR"])
	return v["SYTUE_APPLE_SIGNING_STATE"]
}

// Crear corre `crear` (tiene que salir bien) y adopta su estado.
func (j *Job) Crear() string {
	j.T.Helper()
	if err := j.Llavero.Accion("crear", nil); err != nil {
		j.T.Fatalf("crear: %v", err)
	}
	return j.Adoptar()
}

// UUIDSintetico es el que devuelve el verificador de perfiles de mentira.
const UUIDSintetico = "11111111-2222-3333-4444-555555555555"

// PerfilSintetico crea el llavero, un perfil en perfiles-apple, un HOME con
// Library y un verificador que da UUIDSintetico. Devuelve el estado, el perfil
// y la caché de Xcode de ese HOME.
func (j *Job) PerfilSintetico() (estado, fuente, cache string) {
	j.T.Helper()
	estado = j.Crear()
	carpeta := filepath.Join(filepath.Dir(estado), "perfiles-apple")
	fuente = filepath.Join(carpeta, "profile.mobileprovision")
	home := filepath.Join(j.Raiz, "synthetic-home")
	for _, d := range []string{carpeta, home, filepath.Join(home, "Library")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			j.T.Fatal(err)
		}
	}
	if err := os.WriteFile(fuente, []byte("synthetic public profile; crypto boundary covered by real CMS tests"), 0o600); err != nil {
		j.T.Fatal(err)
	}
	j.Llavero.Home = func() string { return home }
	j.Llavero.PerfilVerificado = func(string, string) string { return UUIDSintetico }
	return estado, fuente, filepath.Join(home, "Library", "Developer", "Xcode", "UserData", "Provisioning Profiles")
}
