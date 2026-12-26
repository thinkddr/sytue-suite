// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Lo que el guion de Python heredaba de la biblioteca estándar y de lo que
// dependen sus salidas: el texto de sus excepciones de proceso y de sistema,
// el espacio en blanco de str, las rutas de pathlib y datetime.fromisoformat.

// ErrorProceso es subprocess.CalledProcessError: la orden salió con código ≠ 0
// (o murió por una señal: código negativo).
type ErrorProceso struct {
	Argv   []string
	Codigo int
}

func (e *ErrorProceso) Error() string {
	citadas := make([]string, 0, len(e.Argv))
	for _, a := range e.Argv {
		citadas = append(citadas, comopython.Repr(a))
	}
	orden := "[" + strings.Join(citadas, ", ") + "]"
	if e.Codigo < 0 {
		if nombre, ok := senales[syscall.Signal(-e.Codigo)]; ok {
			return fmt.Sprintf("Command '%s' died with <Signals.%s: %d>.", orden, nombre, -e.Codigo)
		}
		return fmt.Sprintf("Command '%s' died with unknown signal %d.", orden, -e.Codigo)
	}
	return fmt.Sprintf("Command '%s' returned non-zero exit status %d.", orden, e.Codigo)
}

var senales = map[syscall.Signal]string{
	syscall.SIGHUP: "SIGHUP", syscall.SIGINT: "SIGINT", syscall.SIGQUIT: "SIGQUIT", syscall.SIGILL: "SIGILL",
	syscall.SIGTRAP: "SIGTRAP", syscall.SIGABRT: "SIGABRT", syscall.SIGBUS: "SIGBUS", syscall.SIGFPE: "SIGFPE",
	syscall.SIGKILL: "SIGKILL", syscall.SIGUSR1: "SIGUSR1", syscall.SIGSEGV: "SIGSEGV", syscall.SIGUSR2: "SIGUSR2",
	syscall.SIGPIPE: "SIGPIPE", syscall.SIGALRM: "SIGALRM", syscall.SIGTERM: "SIGTERM",
}

// errorTexto es el UnicodeDecodeError (un ValueError) de leer como texto UTF-8
// lo que no lo es, con el mensaje de Python.
type errorTexto struct{ mensaje string }

func (e *errorTexto) Error() string { return e.mensaje }

// errorUTF8 es el UnicodeDecodeError de decodificar b de una vez, o nil.
func errorUTF8(b []byte) error {
	if inicio, fin, motivo, hay := comopython.ErrorUTF8(b); hay {
		return &errorTexto{comopython.TextoErrorUTF8(b, inicio, fin, 0, motivo)}
	}
	return nil
}

// saltosUniversales son los de text=True: \r\n y \r pasan a \n.
func saltosUniversales(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// SalirCon es el sys.exit(mensaje) de Python: el mensaje a stderr y el código 1,
// sin pasar por los except del guion.
type SalirCon struct{ Mensaje string }

func (e *SalirCon) Error() string { return e.Mensaje }

// Ordenar ejecuta argv sin shell, con las variables de más que lleve entorno, y
// devuelve su salida estándar como texto: subprocess.check_output(argv,
// text=True, stderr=PIPE), con los saltos universales de text=True. La salida
// de errores se descarta.
func Ordenar(argv, entorno []string) (string, error) {
	orden := exec.Command(argv[0], argv[1:]...) //nolint:gosec,noctx // G204: las órdenes fijas del guion (bash, security), sin shell.
	orden.Env = append(os.Environ(), entorno...)
	var salida bytes.Buffer
	orden.Stdin, orden.Stdout, orden.Stderr = os.Stdin, &salida, &bytes.Buffer{}
	if err := orden.Run(); err != nil {
		var fin *exec.ExitError
		switch {
		case errors.As(err, &fin):
			codigo := fin.ExitCode()
			if estado, ok := fin.Sys().(syscall.WaitStatus); ok && estado.Signaled() {
				codigo = -int(estado.Signal())
			}
			return "", &ErrorProceso{argv, codigo}
		case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
			return "", &fs.PathError{Op: "exec", Path: argv[0], Err: syscall.ENOENT}
		case errors.Is(err, fs.ErrPermission):
			return "", &fs.PathError{Op: "exec", Path: argv[0], Err: syscall.EACCES}
		}
		return "", err
	}
	if err := errorUTF8(salida.Bytes()); err != nil {
		return "", err
	}
	return saltosUniversales(salida.String()), nil
}

// TextoError es str(err) como lo daba Python: los errores de sistema como
// OSError («[Errno 2] No such file or directory: 'ruta'»), el resto tal cual.
func TextoError(err error) string {
	var errno syscall.Errno
	switch e := err.(type) { //nolint:errorlint // solo el error de sistema tal cual, no uno envuelto en otro (el de red de la API).
	case *os.LinkError:
		if errors.As(e.Err, &errno) {
			return fmt.Sprintf("[Errno %d] %s: %s -> %s", int(errno), strerror(errno), comopython.Repr(e.Old), comopython.Repr(e.New))
		}
	case *fs.PathError:
		if errors.As(e.Err, &errno) {
			return fmt.Sprintf("[Errno %d] %s: %s", int(errno), strerror(errno), comopython.Repr(e.Path))
		}
	case *os.SyscallError:
		if errors.As(e.Err, &errno) {
			return fmt.Sprintf("[Errno %d] %s", int(errno), strerror(errno))
		}
	case syscall.Errno:
		return fmt.Sprintf("[Errno %d] %s", int(e), strerror(e))
	}
	return err.Error()
}

// strerror es el de la libc: el de Go con la primera letra en mayúscula.
func strerror(e syscall.Errno) string {
	s := e.Error()
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// esErrorSistema dice si err es un OSError de Python: un error de sistema tal
// cual, no uno envuelto en otro (como el de red de la API, que es otra cosa).
func esErrorSistema(err error) bool {
	switch err.(type) { //nolint:errorlint // ver arriba.
	case *fs.PathError, *os.LinkError, *os.SyscallError, syscall.Errno:
		return true
	}
	return false
}

// espacio es str.isspace (y \s de re): el de Go más \x1c-\x1f.
func espacio(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// claseEspacio es \s de re en una clase de RE2, que solo conoce el ASCII.
const claseEspacio = `\t\n\v\f\r \x{1c}-\x{1f}\x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`

// recortar es str.strip().
func recortar(s string) string { return strings.TrimFunc(s, espacio) }

// primeros son los n primeros caracteres de s: s[:n].
func primeros(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

// RutaPathlib es str(pathlib.Path(s)): sin componentes vacíos ni «.», con «..»
// intacto, y «.» si no queda nada.
func RutaPathlib(s string) string {
	raiz := ""
	switch {
	case strings.HasPrefix(s, "//") && !strings.HasPrefix(s, "///"):
		raiz = "//"
	case strings.HasPrefix(s, "/"):
		raiz = "/"
	}
	var partes []string
	for p := range strings.SplitSeq(s, "/") {
		if p != "" && p != "." {
			partes = append(partes, p)
		}
	}
	if raiz == "" && len(partes) == 0 {
		return "."
	}
	return raiz + strings.Join(partes, "/")
}

// unirPathlib es str(pathlib.Path(base) / nombre), con nombre sin barras.
func unirPathlib(base, nombre string) string {
	base = RutaPathlib(base)
	switch {
	case base == ".":
		return nombre
	case strings.HasSuffix(base, "/"):
		return base + nombre
	}
	return base + "/" + nombre
}

// padrePathlib es str(pathlib.Path(s).parent).
func padrePathlib(s string) string {
	s = RutaPathlib(s)
	i := strings.LastIndexByte(s, '/')
	switch {
	case s == "/" || s == "//":
		return s
	case i < 0:
		return "."
	case strings.TrimRight(s[:i+1], "/") == "":
		return s[:i+1]
	}
	return s[:i]
}

// crearDirectorio es pathlib.Path(dir).mkdir(parents=True, exist_ok=True,
// mode=modo): los padres con el modo por defecto y el último con modo.
func crearDirectorio(dir string, modo fs.FileMode) error {
	if padre := padrePathlib(dir); padre != dir {
		if info, err := os.Stat(padre); err != nil || !info.IsDir() { //nolint:gosec // G703: la salida que se pide (--salida, el job).
			if err := crearDirectorio(padre, 0o777); err != nil {
				return err
			}
		}
	}
	if err := os.Mkdir(dir, modo); err != nil { //nolint:gosec // G703: la salida que se pide (--salida, el job).
		if info, errStat := os.Stat(dir); errStat == nil && info.IsDir() { //nolint:gosec // G703: ídem.
			return nil
		}
		return err
	}
	return nil
}

// texto es str(v) de un valor de una plist o de JSON.
func texto(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return pyjson.Float(x)
	}
	return capacidades.Texto(v)
}

// concatenar es la cadena de `"…" + v`: con otro tipo, el TypeError de Python.
func concatenar(v any) string {
	s, ok := v.(string)
	if !ok {
		capacidades.Lanzar(capacidades.ErrTipo, "can only concatenate str (not \"%s\") to str", capacidades.NombreTipo(v))
	}
	return s
}

// hashable exige lo que puede ir en un set o ser clave de un dict.
func hashable(v any) any {
	switch v.(type) {
	case pyjson.Objeto, []any, map[string]any:
		capacidades.Lanzar(capacidades.ErrTipo, "unhashable type: '%s'", capacidades.NombreTipo(v))
	}
	return v
}

// contiene es `clave in v`: las claves de un dict, los elementos de una lista o
// el texto de una cadena.
func contiene(v any, clave string) bool {
	switch x := v.(type) {
	case pyjson.Objeto:
		_, hay := x.Valor(clave)
		return hay
	case []any:
		for _, e := range x {
			if capacidades.Igual(e, clave) {
				return true
			}
		}
		return false
	case string:
		return strings.Contains(x, clave)
	}
	capacidades.Lanzar(capacidades.ErrTipo, "argument of type '%s' is not iterable", capacidades.NombreTipo(v))
	return false
}

// vigente dice si fecha es una fecha ISO 8601 con zona posterior a ahora, como
// datetime.fromisoformat(fecha.replace("Z", "+00:00")) > now(UTC). Lo que no es
// una cadena, no se lee o no lleva zona no está vigente.
func vigente(fecha any, ahora time.Time) bool {
	s, ok := fecha.(string)
	if !ok {
		return false
	}
	t, ok := fechaISO(strings.ReplaceAll(s, "Z", "+00:00"))
	return ok && t.After(ahora)
}

// fechaISO es datetime.fromisoformat de CPython 3.13 (el de
// Modules/_datetimemodule.c, no el de _pydatetime, que difiere), traducido paso
// a paso: lee bytes UTF-8 hasta un NUL, igual que el C, con sus mismas
// tolerancias (cualquier carácter entre fecha y hora, fracciones de hora, una
// letra suelta antes de la zona…). Devuelve el instante y si llevaba zona.
//
//nolint:gocyclo // una comprobación tras otra, en el orden de _datetimemodule.c.
func fechaISO(s string) (time.Time, bool) {
	if utf8.RuneCountInString(s) < 7 || strings.IndexByte(s, 0) >= 0 {
		return time.Time{}, false
	}
	b := append([]byte(s), make([]byte, 16)...) // el NUL final (y lo que el C lee de más)
	n := len(s)
	corte := separadorISO(b, n)
	if corte < 0 {
		return time.Time{}, false
	}
	anio, mes, dia, ok := diaISO(b, corte)
	if !ok || n <= corte {
		return time.Time{}, false // sin hora no hay zona: ingenua
	}
	p := corte
	switch {
	case b[p]&0x80 == 0:
		p++
	case b[p]&0xf0 == 0xe0:
		p += 3
	case b[p]&0xf0 == 0xf0:
		p += 4
	default:
		p += 2
	}
	// parse_isoformat_time
	zona := p
	for b[zona] != 'Z' && b[zona] != '+' && b[zona] != '-' {
		zona++
		if zona >= n {
			break
		}
	}
	hora, rv := horaISO(b, p, zona)
	if rv < 0 || zona >= n {
		return time.Time{}, false // sin zona: ingenua (o ilegible)
	}
	var desfase time.Duration
	if b[zona] == 'Z' {
		if b[zona+1] != 0 {
			return time.Time{}, false
		}
	} else {
		z, rv := horaISO(b, zona+1, n)
		if rv != 0 {
			return time.Time{}, false
		}
		desfase = time.Duration(z[0])*time.Hour + time.Duration(z[1])*time.Minute +
			time.Duration(z[2])*time.Second + time.Duration(z[3])*time.Microsecond
		if b[zona] == '-' {
			desfase = -desfase
		}
		if desfase <= -24*time.Hour || desfase >= 24*time.Hour {
			return time.Time{}, false // timezone() exige menos de 24 h
		}
	}
	if anio < 1 || anio > 9999 || mes < 1 || mes > 12 || dia < 1 || hora[0] > 23 || hora[1] > 59 || hora[2] > 59 {
		return time.Time{}, false
	}
	t := time.Date(anio, time.Month(mes), dia, hora[0], hora[1], hora[2], hora[3]*1000, time.UTC)
	if t.Day() != dia {
		return time.Time{}, false
	}
	return t.Add(-desfase), true
}

// cifras es parse_digits: n dígitos ASCII desde p, su valor y dónde acaban.
func cifras(b []byte, p, n int) (int, int, bool) {
	v := 0
	for i := range n {
		c := b[p+i]
		if c < '0' || c > '9' {
			return 0, p, false
		}
		v = v*10 + int(c-'0')
	}
	return v, p + n, true
}

// separadorISO es _find_isoformat_datetime_separator: dónde acaba la fecha.
func separadorISO(b []byte, n int) int {
	esCifra := func(c byte) bool { return c >= '0' && c <= '9' }
	switch {
	case n == 7:
		return 7
	case b[4] == '-' && b[5] == 'W':
		switch {
		case n > 8 && b[8] == '-' && n == 9:
			return -1
		case n > 8 && b[8] == '-' && n > 10 && esCifra(b[10]):
			return 8
		case n > 8 && b[8] == '-':
			return 10
		}
		return 8
	case b[4] == '-':
		return 10
	case b[4] == 'W':
		i := 7
		for i < n && esCifra(b[i]) {
			i++
		}
		switch {
		case i < 9:
			return i
		case i%2 == 0:
			return 7
		}
		return 8
	}
	return 8
}

// diaISO es parse_isoformat_date sobre los corte primeros bytes: año, mes y día.
func diaISO(b []byte, corte int) (int, int, int, bool) {
	anio, p, ok := cifras(b, 0, 4)
	if !ok {
		return 0, 0, 0, false
	}
	guion := b[p] == '-'
	if guion {
		p++
	}
	if b[p] == 'W' {
		semana, q, ok := cifras(b, p+1, 2)
		if !ok {
			return 0, 0, 0, false
		}
		p, dia := q, 1
		if p < corte {
			if guion {
				if b[p] != '-' {
					return 0, 0, 0, false
				}
				p++
			}
			if dia, _, ok = cifras(b, p, 1); !ok {
				return 0, 0, 0, false
			}
		}
		return diaDeSemanaISO(anio, semana, dia)
	}
	mes, p, ok := cifras(b, p, 2)
	if !ok {
		return 0, 0, 0, false
	}
	if guion {
		if b[p] != '-' {
			return 0, 0, 0, false
		}
		p++
	}
	dia, _, ok := cifras(b, p, 2)
	return anio, mes, dia, ok
}

// diaDeSemanaISO es iso_to_ymd: el día de la semana y el día ISO.
func diaDeSemanaISO(anio, semana, dia int) (int, int, int, bool) {
	if anio < 1 || anio > 9999 || dia < 1 || dia > 7 {
		return 0, 0, 0, false
	}
	primero := time.Date(anio, 1, 1, 0, 0, 0, 0, time.UTC)
	diaSemana := (int(primero.Weekday()) + 6) % 7 // lunes 0
	bisiesto := anio%4 == 0 && (anio%100 != 0 || anio%400 == 0)
	if semana < 1 || semana > 53 || (semana == 53 && diaSemana != 3 && (diaSemana != 2 || !bisiesto)) {
		return 0, 0, 0, false
	}
	lunes := primero.AddDate(0, 0, -diaSemana)
	if diaSemana > 3 {
		lunes = lunes.AddDate(0, 0, 7)
	}
	t := lunes.AddDate(0, 0, (semana-1)*7+dia-1)
	return t.Year(), int(t.Month()), t.Day(), true
}

// horaISO es parse_hh_mm_ss_ff entre p y fin: hora, minuto, segundo y
// microsegundo, y 0 si acabó bien, 1 si sobra algo o < 0 si no se lee.
func horaISO(b []byte, p, fin int) ([4]int, int) {
	var v [4]int
	conSeparador := true
	for i := range 3 {
		n, q, ok := cifras(b, p, 2)
		if !ok {
			return v, -3
		}
		v[i], p = n, q
		c := b[p]
		p++
		if i == 0 {
			conSeparador = c == ':'
		}
		switch {
		case c == '.' || c == ',':
			if p >= fin {
				return v, -3
			}
		case p >= fin:
			if c != 0 {
				return v, 1
			}
			return v, 0
		case conSeparador && c == ':':
			continue
		case !conSeparador:
			p--
			continue
		default:
			return v, -4
		}
		break
	}
	leer := min(fin-p, 6)
	n, q, ok := cifras(b, p, leer)
	if !ok {
		return v, -3
	}
	for range 6 - leer {
		n *= 10
	}
	v[3], p = n, q
	for b[p] >= '0' && b[p] <= '9' {
		p++
	}
	if b[p] != 0 {
		return v, 1
	}
	return v, 0
}
