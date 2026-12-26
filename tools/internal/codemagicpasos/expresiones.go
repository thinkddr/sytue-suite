// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codemagicpasos

import (
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Error es un fallo del ejecutor: una expresión que no sabe evaluar, un paso con
// `uses:`, un workflow ilegible. La orden lo imprime como `::error::` y sale 2.
type Error struct {
	Mensaje string
}

func (e *Error) Error() string { return e.Mensaje }

func errorf(partes ...string) *Error {
	return &Error{Mensaje: strings.Join(partes, "")}
}

// entradas son las del despacho, sacadas del entorno del build (las pone
// codemagic-lanzar.sh). Un mapa y no un switch: «entrada desconocida» sale de no
// estar aquí.
var entradas = map[string]func(map[string]string) string{
	"ref":                            func(e map[string]string) string { return e["TAG"] },
	"solo_ios":                       func(e map[string]string) string { return booleano(e["SYTUE_MODO"] == "ios") },
	"solo_mas":                       func(e map[string]string) string { return booleano(e["SYTUE_MODO"] == "mas") },
	"solo_escritorio":                func(map[string]string) string { return "false" },
	"preparar_perfiles_widgets_solo": func(map[string]string) string { return "false" },
	"crear_perfiles":                 func(e map[string]string) string { return booleano(e["SYTUE_CREAR_PERFILES"] == "true") },
	"apps_ios":                       func(e map[string]string) string { return e["SYTUE_APPS_IOS"] },
	"apps_mas":                       func(e map[string]string) string { return e["SYTUE_APPS_MAS"] },
}

// aliasSecretos dice dónde se busca cada secreto en el entorno del build, por
// orden. Los forks privados de Fyne se leen con el mismo token de lectura si el
// grupo no trae uno propio.
var aliasSecretos = map[string][]string{
	"GITHUB_TOKEN":          {"SYTUE_GIT_TOKEN"},
	"SYTUE_GIT_FORKS_TOKEN": {"SYTUE_GIT_FORKS_TOKEN", "SYTUE_GIT_TOKEN"},
}

func booleano(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

var (
	soloDigitos = regexp.MustCompile(`^\d+$`)
	soloHex     = regexp.MustCompile(`^[0-9a-fA-F]+$`)
)

// IdentidadJob da la identidad numérica de ejecución (GITHUB_RUN_ID y
// GITHUB_RUN_ATTEMPT) para las herramientas aisladas por job, como el llavero de
// Apple. En Codemagic no existen: se conservan si ya llegan numéricas (por
// ejemplo desde codemagic-lanzar.sh) o se derivan del build de Codemagic
// (CM_BUILD_ID o FCI_BUILD_ID en hexadecimal pasado a decimal, BUILD_NUMBER o el
// PID). El intento, si no es numérico, es "1".
func IdentidadJob(entorno map[string]string) (run, intento string) {
	run = entorno["GITHUB_RUN_ID"]
	if !soloDigitos.MatchString(run) {
		cm := entorno["CM_BUILD_ID"]
		if cm == "" {
			cm = entorno["FCI_BUILD_ID"]
		}
		switch {
		case soloHex.MatchString(cm):
			n, _ := new(big.Int).SetString(cm, 16)
			run = n.String()
		case soloDigitos.MatchString(entorno["BUILD_NUMBER"]):
			run = entorno["BUILD_NUMBER"]
		default:
			run = strconv.Itoa(os.Getpid())
		}
	}
	intento = entorno["GITHUB_RUN_ATTEMPT"]
	if !soloDigitos.MatchString(intento) {
		intento = "1"
	}
	return run, intento
}

// Contexto es lo que ven las expresiones: el entorno del build, las entradas del
// despacho, el resultado de cada paso con `id` y si el job ya ha fallado.
type Contexto struct {
	Entorno  map[string]string
	Entradas map[string]string
	Pasos    map[string]string
	Fallo    bool
}

// NuevoContexto prepara el contexto de un job con ese entorno.
func NuevoContexto(entorno map[string]string) *Contexto {
	c := &Contexto{Entorno: entorno, Entradas: map[string]string{}, Pasos: map[string]string{}}
	for clave, f := range entradas {
		c.Entradas[clave] = f(entorno)
	}
	return c
}

var nombrePaso = regexp.MustCompile(`^steps\.([A-Za-z0-9_-]+)\.(outcome|conclusion)$`)

// Valor resuelve un nombre del contexto de Actions. Lo que no conoce es un
// error, no una cadena vacía: un paso que corre con un valor inventado firma o
// publica otra cosa.
func (c *Contexto) Valor(nombre string) (string, error) {
	if clave, ok := strings.CutPrefix(nombre, "inputs."); ok {
		v, hay := c.Entradas[clave]
		if !hay {
			return "", errorf("entrada desconocida: ", nombre)
		}
		return v, nil
	}
	if clave, ok := strings.CutPrefix(nombre, "github.event.inputs."); ok {
		return c.Valor("inputs." + clave)
	}
	if clave, ok := strings.CutPrefix(nombre, "secrets."); ok {
		nombres, hay := aliasSecretos[clave]
		if !hay {
			nombres = []string{clave}
		}
		for _, n := range nombres {
			if v := c.Entorno[n]; v != "" {
				return v, nil
			}
		}
		return "", nil
	}
	switch nombre {
	case "github.ref_name":
		return "main", nil
	case "github.sha":
		return c.Entorno["SYTUE_PLOMERIA"], nil
	case "job.status":
		if c.Fallo {
			return "failure", nil
		}
		return "success", nil
	}
	if m := nombrePaso.FindStringSubmatch(nombre); m != nil {
		return c.Pasos[m[1]], nil
	}
	return "", errorf("expresión no admitida: ", nombre)
}

// esEspacio es el `\s` de Python sobre str: el espacio de Unicode más los
// separadores de fichero, grupo y registro (U+001C a U+001F).
func esEspacio(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

func recortar(s string) string { return strings.TrimFunc(s, esEspacio) }

type clase int

const (
	fin clase = iota
	operador
	cadena
	nombre
)

type token struct {
	clase   clase
	texto   string
	llamada bool
}

func esNombreInicial(b byte) bool {
	return b == '_' || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func esNombre(b byte) bool {
	return esNombreInicial(b) || (b >= '0' && b <= '9') || b == '.' || b == '-'
}

// tokens trocea la expresión como TOKEN en codemagic-pasos.py:
// `\s*(?:(\(|\)|!=|==|!|&&|\|\|)|'([^']*)'|([A-Za-z_][A-Za-z0-9_.-]*)(\(\))?)`.
func tokens(texto string) ([]token, bool) {
	var res []token
	i := 0
	for i < len(texto) {
		for i < len(texto) {
			r, n := utf8.DecodeRuneInString(texto[i:])
			if !esEspacio(r) {
				break
			}
			i += n
		}
		if i >= len(texto) {
			return nil, false
		}
		resto := texto[i:]
		switch {
		case strings.HasPrefix(resto, "!=") || strings.HasPrefix(resto, "==") ||
			strings.HasPrefix(resto, "&&") || strings.HasPrefix(resto, "||"):
			res = append(res, token{clase: operador, texto: resto[:2]})
			i += 2
		case resto[0] == '(' || resto[0] == ')' || resto[0] == '!':
			res = append(res, token{clase: operador, texto: resto[:1]})
			i++
		case resto[0] == '\'':
			cierre := strings.IndexByte(resto[1:], '\'')
			if cierre < 0 {
				return nil, false
			}
			res = append(res, token{clase: cadena, texto: resto[1 : 1+cierre]})
			i += cierre + 2
		case esNombreInicial(resto[0]):
			j := 1
			for j < len(resto) && esNombre(resto[j]) {
				j++
			}
			t := token{clase: nombre, texto: resto[:j]}
			if strings.HasPrefix(resto[j:], "()") {
				t.llamada = true
				j += 2
			}
			res = append(res, t)
			i += j
		default:
			return nil, false
		}
	}
	return res, true
}

// Verdad es la de Actions sobre lo que devuelve Evaluar: un booleano es él
// mismo; una cadena es verdad si no es "", "false" ni "0".
func Verdad(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	s, _ := v.(string)
	return s != "" && s != "false" && s != "0"
}

// comoTexto es el valor de una expresión dentro de una cadena: los booleanos en
// minúscula, como en Actions.
func comoTexto(v any) string {
	if b, ok := v.(bool); ok {
		return booleano(b)
	}
	s, _ := v.(string)
	return s
}

type evaluador struct {
	expresion string
	tokens    []token
	pos       int
	contexto  *Contexto
}

func (e *evaluador) ver() token {
	if e.pos < len(e.tokens) {
		return e.tokens[e.pos]
	}
	return token{clase: fin}
}

func (e *evaluador) tomar() token {
	t := e.ver()
	e.pos++
	return t
}

func (e *evaluador) primario() (any, error) {
	t := e.tomar()
	switch {
	case t.clase == operador && t.texto == "!":
		v, err := e.primario()
		if err != nil {
			return nil, err
		}
		return !Verdad(v), nil
	case t.clase == operador && t.texto == "(":
		v, err := e.o()
		if err != nil {
			return nil, err
		}
		if c := e.tomar(); c.clase != operador || c.texto != ")" {
			return nil, errorf("falta «)» en ", e.expresion)
		}
		return v, nil
	case t.clase == cadena:
		return t.texto, nil
	case t.clase == nombre && t.llamada:
		switch t.texto {
		case "always":
			return true, nil
		case "cancelled":
			return false, nil
		case "success":
			return !e.contexto.Fallo, nil
		case "failure":
			return e.contexto.Fallo, nil
		}
		return nil, errorf("función no admitida: ", t.texto)
	case t.clase == nombre && (t.texto == "true" || t.texto == "false"):
		return t.texto == "true", nil
	case t.clase == nombre:
		return e.contexto.Valor(t.texto)
	}
	return nil, errorf("expresión no admitida: ", e.expresion)
}

func (e *evaluador) comparacion() (any, error) {
	v, err := e.primario()
	if err != nil {
		return nil, err
	}
	for t := e.ver(); t.clase == operador && (t.texto == "==" || t.texto == "!="); t = e.ver() {
		e.tomar()
		w, err := e.primario()
		if err != nil {
			return nil, err
		}
		igual := comoTexto(v) == comoTexto(w)
		v = igual == (t.texto == "==")
	}
	return v, nil
}

// && y || evalúan los dos lados siempre, como codemagic-pasos.py: un nombre que no
// sabe resolver es un error aunque el otro lado ya decida.
func (e *evaluador) y() (any, error) {
	v, err := e.comparacion()
	if err != nil {
		return nil, err
	}
	for t := e.ver(); t.clase == operador && t.texto == "&&"; t = e.ver() {
		e.tomar()
		w, err := e.comparacion()
		if err != nil {
			return nil, err
		}
		if Verdad(v) {
			v = w
		}
	}
	return v, nil
}

func (e *evaluador) o() (any, error) {
	v, err := e.y()
	if err != nil {
		return nil, err
	}
	for t := e.ver(); t.clase == operador && t.texto == "||"; t = e.ver() {
		e.tomar()
		w, err := e.y()
		if err != nil {
			return nil, err
		}
		if !Verdad(v) {
			v = w
		}
	}
	return v, nil
}

// Evalua una expresión de Actions del subconjunto que usa el job: !, &&, ||,
// paréntesis, == y != entre cadenas, always(), success(), failure(),
// cancelled() y los nombres de Contexto.Valor. Devuelve una cadena o un
// booleano, como Actions.
func Evaluar(expresion string, contexto *Contexto) (any, error) {
	lista, ok := tokens(recortar(expresion))
	if !ok {
		return nil, errorf("expresión no admitida: ", expresion)
	}
	e := &evaluador{expresion: expresion, tokens: lista, contexto: contexto}
	v, err := e.o()
	if err != nil {
		return nil, err
	}
	if e.pos != len(e.tokens) {
		return nil, errorf("expresión no admitida: ", expresion)
	}
	return v, nil
}

var plantilla = regexp.MustCompile(`\$\{\{(.*?)\}\}`)

// Interpolar sustituye cada `${{ }}` del texto por su valor.
func Interpolar(texto string, contexto *Contexto) (string, error) {
	var fallo error
	res := plantilla.ReplaceAllStringFunc(texto, func(m string) string {
		if fallo != nil {
			return m
		}
		v, err := Evaluar(m[3:len(m)-2], contexto)
		if err != nil {
			fallo = err
			return m
		}
		return comoTexto(v)
	})
	if fallo != nil {
		return "", fallo
	}
	return res, nil
}

var funcionDeEstado = regexp.MustCompile(`\b(always|cancelled|failure|success)\(\)`)

// Condicion decide si corre un paso con ese `if:` (vacío si no tiene). Un `if:`
// sin función de estado lleva un success() implícito, como en Actions.
func Condicion(si *string, contexto *Contexto) (bool, error) {
	if si == nil {
		return !contexto.Fallo, nil
	}
	expresion := recortar(*si)
	if strings.HasPrefix(expresion, "${{") && strings.HasSuffix(expresion, "}}") {
		expresion = expresion[3 : len(expresion)-2]
	}
	if !funcionDeEstado.MatchString(expresion) {
		expresion = "success() && (" + expresion + ")"
	}
	v, err := Evaluar(expresion, contexto)
	if err != nil {
		return false, err
	}
	return Verdad(v), nil
}
