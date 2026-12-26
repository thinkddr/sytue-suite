// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package llavero es el llavero de Apple de UN job: ninguna escritura al llavero
// por defecto ni a la lista de búsqueda de la persona.
//
// La creación y el borrado nativos solo pueden añadir o retirar nuestra propia
// entrada. No lee contenidos de llaveros personales ni crea recursos en la cuenta
// de Apple. Todo lo que se hace queda en un estado (estado.json) dentro de un
// directorio exclusivo del job, con la identidad (dispositivo e inodo) de cada
// cosa creada: limpiar solo retira lo que sigue siendo exactamente lo que se creó.
//
// Fue apps/fyne/scripts/apple_llavero.py; tools/apple-llavero es la orden. Los
// motivos de error, los JSON de stdout y stderr y los códigos de salida son los
// mismos; un error que no es del llavero sigue saliendo con el nombre del tipo
// de excepción que daba Python (FileNotFoundError, KeyError…), nunca con su
// texto, que podría llevar material sensible.
package llavero

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// ErrorLlavero es un motivo fijo: lo único que se publica de un fallo.
type ErrorLlavero struct{ Motivo string }

func (e *ErrorLlavero) Error() string { return e.Motivo }

// errorPython es un fallo que en apple_llavero.py era una excepción de Python
// que no es ErrorLlavero: solo se publica su tipo.
type errorPython struct{ Tipo string }

func (e *errorPython) Error() string { return e.Tipo }

// HuellasPublicas son los SHA-256 de los DER públicos de Apple espejados en
// .github/actions/apple: lo único que `publicos` añade al llavero.
var HuellasPublicas = map[string]string{
	"AppleRootCA.cer":     "b0b1730ecbc7ff4505142c49f1295e6eda6bcaed7e2c68c5be91b5a11001f024",
	"DeveloperIDCA.cer":   "7afc9d01a62f03a2de9637936d4afe68090d2de18d03f29c88cfb0b1ba63587f",
	"DeveloperIDG2CA.cer": "f16cd3c54c7f83cea4bf1a3e6a0819c8aaa8e4a1528fd144715f350643d2df3a",
	"AppleWWDRCAG3.cer":   "dcf21878c77f4198e4b4614f03d696d89c66c66008d4244e1b99161aac91601f",
}

// exigir corta la operación con ese motivo. Las operaciones paran con pánicos y
// Llavero.Accion los convierte en error: es el `raise` de Python, también dentro
// de los `finally` (defer).
func exigir(condicion bool, motivo string) {
	if !condicion {
		panic(&ErrorLlavero{Motivo: motivo})
	}
}

func debe(err error) {
	if err != nil {
		panic(err)
	}
}

func lanzar(tipo string) { panic(&errorPython{Tipo: tipo}) }

// TipoDeError es el `reason` del JSON de error: el motivo del llavero o el tipo
// de excepción que habría dado Python.
func TipoDeError(err error) string {
	var ll *ErrorLlavero
	var py *errorPython
	var clave *appstore.ErrClave
	var sintaxis *json.SyntaxError
	var tipoJSON *json.UnmarshalTypeError
	switch {
	case errors.As(err, &ll):
		return ll.Motivo
	case errors.As(err, &py):
		return py.Tipo
	case errors.As(err, &clave):
		return "ValueError"
	case errors.As(err, &sintaxis), errors.As(err, &tipoJSON):
		return "JSONDecodeError"
	case errors.Is(err, fs.ErrNotExist):
		return "FileNotFoundError"
	case errors.Is(err, fs.ErrExist):
		return "FileExistsError"
	case errors.Is(err, fs.ErrPermission):
		return "PermissionError"
	case errors.Is(err, syscall.ENOTDIR):
		return "NotADirectoryError"
	case errors.Is(err, syscall.EISDIR):
		return "IsADirectoryError"
	}
	return "OSError"
}

// Identidad es [st_dev, st_ino] de una ruta, en decimal: lo que el estado
// guarda para reconocer después lo que se creó.
type Identidad [2]string

func (i Identidad) json() []any {
	return []any{json.Number(i[0]), json.Number(i[1])}
}

// igual compara la identidad con la que guardó el estado.
func (i Identidad) igual(v any) bool {
	lista, ok := v.([]any)
	if !ok || len(lista) != 2 {
		return false
	}
	for k, e := range lista {
		n, ok := e.(json.Number)
		if !ok || n.String() != i[k] {
			return false
		}
	}
	return true
}

func lstat(ruta string) *syscall.Stat_t {
	var dato syscall.Stat_t
	if err := syscall.Lstat(ruta, &dato); err != nil {
		panic(&os.PathError{Op: "lstat", Path: ruta, Err: err})
	}
	return &dato
}

const (
	tipoMascara = 0o170000
	tipoDir     = 0o040000
	tipoReg     = 0o100000
)

// Propietario exige que la ruta (sin seguir enlaces) sea un directorio o un
// fichero regular de quien corre el job, que nadie más pueda escribir y, con
// privado, 0700 o 0600 exactos; un fichero, además, sin enlaces duros.
func Propietario(ruta string, directorio, privado bool) (id Identidad, err error) {
	defer atrapar(&err)
	return propietario(ruta, directorio, privado), nil
}

func propietario(ruta string, directorio, privado bool) Identidad {
	dato := lstat(ruta)
	modo := uint32(dato.Mode) //nolint:unconvert // uint16 en darwin.
	tipo := uint32(tipoReg)
	if directorio {
		tipo = tipoDir
	}
	exigir(modo&tipoMascara == tipo && int(dato.Uid) == os.Getuid() && modo&0o7777&0o022 == 0, "ruta_propia_invalida")
	if !directorio {
		exigir(uint64(dato.Nlink) == 1, "archivo_con_enlaces") //nolint:unconvert // uint16 en darwin.
	}
	if privado {
		quiere := uint32(0o600)
		if directorio {
			quiere = 0o700
		}
		exigir(modo&0o7777 == quiere, "permisos_privados_invalidos")
	}
	return Identidad{fmt.Sprint(dato.Dev), fmt.Sprint(dato.Ino)}
}

// existe es os.path.lexists.
func existe(ruta string) bool {
	_, err := os.Lstat(ruta)
	return err == nil
}

// rutaPy normaliza una ruta como pathlib.PurePosixPath: sin barras repetidas
// ni componentes «.», pero CON los «..» (pathlib no los resuelve, y comparar
// rutas que los llevan tiene que seguir fallando).
func rutaPy(s string) string {
	absoluta := strings.HasPrefix(s, "/")
	var partes []string
	for _, p := range strings.Split(s, "/") {
		if p != "" && p != "." {
			partes = append(partes, p)
		}
	}
	r := strings.Join(partes, "/")
	if absoluta {
		return "/" + r
	}
	if r == "" {
		return "."
	}
	return r
}

func padre(ruta string) string {
	r := rutaPy(ruta)
	i := strings.LastIndex(r, "/")
	switch {
	case i < 0:
		return "."
	case i == 0:
		return "/"
	}
	return r[:i]
}

func nombre(ruta string) string {
	r := rutaPy(ruta)
	if r == "/" || r == "." {
		return ""
	}
	return r[strings.LastIndex(r, "/")+1:]
}

// Llavero lleva las fronteras de la herramienta. Las pruebas sustituyen
// Security, el entorno del job, el HOME y la verificación de perfiles; los
// valores nulos son los de producción.
type Llavero struct {
	// Herramienta corre un programa nativo con ruta absoluta y devuelve su
	// stdout; nil es herramientaReal sobre Correr.
	Herramienta func(argv []string, vacioNoEncontrado bool) []byte
	// Correr es subprocess.run: código, stdout y stderr, o error si no arrancó
	// o agotó el plazo.
	Correr func(argv, entorno []string, plazo time.Duration) (int, []byte, []byte, error)
	// Entorno da RUNNER_TEMP resuelto, GITHUB_RUN_ID y GITHUB_RUN_ATTEMPT.
	Entorno func() (temporal, run, intento string)
	// Home es el HOME de la persona (Path.home()).
	Home func() string
	// PerfilVerificado autentica el perfil de iOS y devuelve su UUID.
	PerfilVerificado func(fichero, appid string) string
	// Salida recibe los JSON de estado; nil es la salida estándar.
	Salida io.Writer
}

func (l *Llavero) salida() io.Writer {
	if l.Salida == nil {
		return os.Stdout
	}
	return l.Salida
}

func (l *Llavero) imprimir(o pyjson.Objeto) {
	fmt.Fprintln(l.salida(), pyjson.Debe(o, false))
}

// CorrerDeVerdad es subprocess.run con capture_output y timeout. Sin entorno
// hereda el del proceso.
func CorrerDeVerdad(argv, entorno []string, plazo time.Duration) (int, []byte, []byte, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazo)
	defer cancelar()
	orden := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: programas nativos con ruta fija o validada.
	orden.Env = entorno
	orden.WaitDelay = time.Second
	var salida, errores bytes.Buffer
	orden.Stdout, orden.Stderr = &salida, &errores
	err := orden.Run()
	if ctx.Err() != nil {
		return 0, nil, nil, ctx.Err()
	}
	var fin *exec.ExitError
	if errors.As(err, &fin) {
		return fin.ExitCode(), salida.Bytes(), errores.Bytes(), nil
	}
	if err != nil {
		return 0, nil, nil, err
	}
	return 0, salida.Bytes(), errores.Bytes(), nil
}

func (l *Llavero) correr(argv, entorno []string, plazo time.Duration) (int, []byte, []byte, error) {
	if l.Correr != nil {
		return l.Correr(argv, entorno, plazo)
	}
	return CorrerDeVerdad(argv, entorno, plazo)
}

// herramientaReal: solo programas nativos con destino explícito. Nunca se
// muestra su stderr ni su argv: algunas órdenes reciben la contraseña aleatoria
// de NUESTRO llavero.
func (l *Llavero) herramientaReal(argv []string, vacioNoEncontrado bool) []byte {
	codigo, salida, errores, err := l.correr(argv, nil, 30*time.Second)
	if err != nil {
		panic(&ErrorLlavero{Motivo: "herramienta_no_disponible"})
	}
	if vacioNoEncontrado && codigo == 44 && len(salida) == 0 {
		return []byte{}
	}
	if len(argv) >= 2 && argv[0] == "/usr/bin/security" && argv[1] == "import" && codigo != 0 &&
		bytes.Contains(errores, []byte("The specified item already exists in the keychain")) {
		return salida
	}
	exigir(codigo == 0 && len(salida) <= 1048576, "herramienta_del_llavero_fallo")
	return salida
}

func (l *Llavero) herramienta(argv []string, vacioNoEncontrado bool) []byte {
	if l.Herramienta != nil {
		return l.Herramienta(argv, vacioNoEncontrado)
	}
	return l.herramientaReal(argv, vacioNoEncontrado)
}

// metadatos son la lista de búsqueda y los dos llaveros por defecto (el del
// sistema y el del usuario), solo leídos.
type metadatos struct {
	Busqueda []string
	Defaults []string
}

func (m metadatos) json() pyjson.Objeto {
	return pyjson.O("busqueda", aAny(m.Busqueda), "defaults", aAny(m.Defaults))
}

func aAny(xs []string) []any {
	res := make([]any, len(xs))
	for i, x := range xs {
		res[i] = x
	}
	return res
}

func (l *Llavero) metadatos() metadatos {
	busqueda := partirShell(string(l.herramienta([]string{"/usr/bin/security", "list-keychains", "-d", "user"}, false)))
	defaults := make([][]string, 0, 2)
	for _, dominio := range [][]string{{}, {"-d", "user"}} {
		argv := append([]string{"/usr/bin/security", "default-keychain"}, dominio...)
		defaults = append(defaults, partirShell(string(l.herramienta(argv, false))))
	}
	completos := true
	for _, p := range busqueda {
		completos = completos && filepath.IsAbs(p)
	}
	for _, items := range defaults {
		completos = completos && len(items) == 1 && filepath.IsAbs(items[0])
	}
	exigir(completos, "metadatos_incompletos")
	return metadatos{Busqueda: busqueda, Defaults: []string{defaults[0][0], defaults[1][0]}}
}

// archivoNuevo crea el fichero (sin seguir enlaces ni pisar nada), lo escribe
// con fsync y devuelve su identidad.
func archivoNuevo(ruta string, datos []byte) Identidad {
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600) //nolint:gosec // G304: rutas del job validadas.
	debe(err)
	_, err = f.Write(datos)
	if err == nil {
		err = f.Sync()
	}
	if cerrar := f.Close(); err == nil {
		err = cerrar
	}
	debe(err)
	return propietario(ruta, false, true)
}

// jsonBytes es json.dumps(valor, sort_keys=True) + "\n".
func jsonBytes(valor any) []byte {
	texto, err := pyjson.DumpsOrdenado(valor)
	debe(err)
	return []byte(texto + "\n")
}

var digitos = regexp.MustCompile(`^\d+$`)

// EntornoReal es el entorno del job: un Mac, sin privilegios, con identidad
// numérica de ejecución y un RUNNER_TEMP absoluto, propio y sin enlaces.
func EntornoReal() (temporal, run, intento string) {
	exigir(runtime.GOOS == "darwin" && os.Getuid() != 0 && os.Getuid() == os.Geteuid(), "mac_sin_privilegios_requerido")
	run, intento = os.Getenv("GITHUB_RUN_ID"), os.Getenv("GITHUB_RUN_ATTEMPT")
	exigir(digitos.MatchString(run) && digitos.MatchString(intento), "identidad_job_invalida")
	crudo, hay := os.LookupEnv("RUNNER_TEMP")
	if !hay {
		lanzar("KeyError")
	}
	temporal = rutaPy(crudo)
	exigir(filepath.IsAbs(temporal) && !esEnlace(temporal), "temporal_invalido")
	temporal, err := filepath.EvalSymlinks(temporal)
	debe(err)
	propietario(temporal, true, false)
	return temporal, run, intento
}

// ComprobarEntorno es EntornoReal sin pánicos, para quien lo mire desde fuera
// (la prueba del ejecutor de pasos de Codemagic).
func ComprobarEntorno() (temporal, run, intento string, err error) {
	defer atrapar(&err)
	temporal, run, intento = EntornoReal()
	return temporal, run, intento, nil
}

func esEnlace(ruta string) bool {
	info, err := os.Lstat(ruta)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

func (l *Llavero) entorno() (temporal, run, intento string) {
	if l.Entorno != nil {
		return l.Entorno()
	}
	return EntornoReal()
}

func fichaAleatoria(n int) string {
	b := make([]byte, n)
	_, err := rand.Read(b)
	debe(err)
	return hex.EncodeToString(b)
}

func guardarEstado(ruta string, estado map[string]any, identidad Identidad) Identidad {
	exigir(propietario(ruta, false, true) == identidad, "estado_sustituido")
	temporal := filepath.Join(padre(ruta), ".estado-"+fichaAleatoria(12))
	archivoNuevo(temporal, jsonBytes(estado))
	exigir(propietario(ruta, false, true) == identidad, "estado_sustituido")
	debe(os.Rename(temporal, ruta))
	return propietario(ruta, false, true)
}

// contexto es lo que devuelve cargar(): el estado del job y su llavero.
type contexto struct {
	ruta, llavero string
	estado        map[string]any
	identidad     Identidad
}

func leerJSON(datos []byte) any {
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.UseNumber()
	var v any
	debe(dec.Decode(&v))
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		lanzar("JSONDecodeError")
	}
	return v
}

func cadenaDe(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func (l *Llavero) cargar() contexto {
	temporal, run, intento := l.entorno()
	crudo, hay := os.LookupEnv("SYTUE_APPLE_SIGNING_STATE")
	if !hay {
		lanzar("KeyError")
	}
	ruta := rutaPy(crudo)
	dir := padre(ruta)
	patron := regexp.MustCompile("^apple-signing-" + regexp.QuoteMeta(run) + "-" + regexp.QuoteMeta(intento) + `-[a-z0-9_]+$`)
	exigir(nombre(ruta) == "estado.json" && padre(dir) == rutaPy(temporal) && patron.MatchString(nombre(dir)), "estado_fuera_del_job")
	jobDir, hay := os.LookupEnv("SYTUE_APPLE_JOB_DIR")
	exigir(hay && jobDir == dir, "directorio_job_no_corresponde")
	propietario(dir, true, true)
	identidad := propietario(ruta, false, true)
	info, err := os.Stat(ruta)
	debe(err)
	exigir(info.Size() <= 32768, "estado_demasiado_grande")
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: estado del job validado.
	debe(err)
	estado, _ := leerJSON(datos).(map[string]any)
	valido := estado != nil
	if valido {
		version, _ := estado["schemaVersion"].(json.Number)
		runID, _ := cadenaDe(estado["runID"])
		attempt, _ := cadenaDe(estado["attempt"])
		uid, _ := estado["ownerUID"].(json.Number)
		valido = version.String() == "1" && runID == run && attempt == intento &&
			uid.String() == fmt.Sprint(os.Getuid()) &&
			propietario(dir, true, true).igual(estado["rootIdentity"])
		if valido {
			password, hay := estado["password"]
			if !hay {
				password = ""
			}
			texto, esTexto := password.(string)
			if !esTexto {
				lanzar("TypeError")
			}
			valido = regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(texto)
		}
	}
	exigir(valido, "procedencia_estado_invalida")
	return contexto{ruta: ruta, estado: estado, identidad: identidad, llavero: filepath.Join(dir, "firma.keychain-db")}
}

func (c *contexto) password() string {
	p, _ := c.estado["password"].(string)
	return p
}

func (l *Llavero) validarLlavero(estado map[string]any, ruta string) metadatos {
	exigir(propietario(ruta, false, true).igual(estado["keychainIdentity"]), "llavero_sustituido")
	actual := l.metadatos()
	exigir(!slices.Contains(actual.Defaults, ruta), "llavero_propio_es_default_detener")
	return actual
}

// escrituraNativa corre una escritura de Security en NUESTRO llavero y vuelve a
// fijar su identidad: Security puede reemplazar el DB de forma atómica, también
// en una importación que falla a medias.
func (l *Llavero) escrituraNativa(c *contexto, argv []string) {
	l.validarLlavero(c.estado, c.llavero)
	defer func() {
		c.estado["keychainIdentity"] = propietario(c.llavero, false, true).json()
		c.identidad = guardarEstado(c.ruta, c.estado, c.identidad)
		l.validarLlavero(c.estado, c.llavero)
	}()
	l.herramienta(argv, false)
}

// atrapar convierte el pánico de una operación en su error.
func atrapar(err *error) { //nolint:gocritic // ptrToRefParam: escribe el error con nombre de quien hace defer.
	switch r := recover().(type) {
	case nil:
	case error:
		*err = r
	default:
		panic(r)
	}
}
