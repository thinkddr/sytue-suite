// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import (
	"errors"
	"strings"
)

// El módulo csv de Python con su dialecto por defecto («excel»: coma, comillas
// dobles que se doblan, entrecomillado mínimo, CRLF al final de cada fila, y
// lectura NO estricta). `encoding/csv` no sirve: entrecomilla `\.` y lo que
// empieza por espacio, y al leer es más estricto o más laxo según el caso.

// LimiteCampoCSV es `csv.field_size_limit()` por defecto.
const LimiteCampoCSV = 131072

// ErrCampoCSVGrande es el error del lector de Python con un campo de más.
var ErrCampoCSVGrande = errors.New("field larger than field limit (131072)")

// FilaCSV es lo que `csv.writer(f).writerow(campos)` escribe en f.
func FilaCSV(campos []string) string {
	var b strings.Builder
	for i, c := range campos {
		if i > 0 {
			b.WriteByte(',')
		}
		if strings.ContainsAny(c, ",\"\r\n") {
			b.WriteByte('"')
			b.WriteString(strings.ReplaceAll(c, `"`, `""`))
			b.WriteByte('"')
		} else {
			b.WriteString(c)
		}
	}
	// Una fila que se quedaría en blanco (un único campo vacío) sale como "".
	if b.Len() == 0 && len(campos) > 0 {
		b.WriteString(`""`)
	}
	b.WriteString("\r\n")
	return b.String()
}

// SaltosUniversales es lo que un fichero de texto abierto sin `newline=` hace
// con los finales de línea al leer: \r\n y \r pasan a ser \n.
func SaltosUniversales(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// RecorrerCSV es `for fila in csv.reader(lineas)`, con las líneas del texto
// (cada una con su \n) como las daría un fichero abierto en modo texto. Llama a
// cada con cada fila, también con las vacías ([] por cada línea en blanco), y
// para en cuanto cada devuelve false: como un generador, lo que queda detrás no
// se llega a leer.
func RecorrerCSV(texto string, cada func([]string) bool) error {
	l := &lectorCSV{}
	resto := texto
	for {
		l.reiniciar()
		for {
			if resto == "" {
				// Fin de la entrada: solo queda fila si había un campo a medias.
				if l.largo != 0 || l.estado == enCampoCitado {
					l.guardar()
					cada(l.campos)
				}
				return nil
			}
			linea := resto
			if i := strings.IndexByte(resto, '\n'); i >= 0 {
				linea = resto[:i+1]
			}
			resto = resto[len(linea):]
			for _, c := range linea {
				if err := l.procesar(c); err != nil {
					return err
				}
			}
			if err := l.procesar(finDeLinea); err != nil {
				return err
			}
			if l.estado == inicioRegistro {
				break
			}
		}
		if !cada(l.campos) {
			return nil
		}
	}
}

// Los estados de parse_process_char en Modules/_csv.c, sin los de escape: el
// dialecto excel no tiene carácter de escape.
type estadoCSV int

const (
	inicioRegistro estadoCSV = iota
	inicioCampo
	enCampo
	enCampoCitado
	comillaEnCampoCitado
	comerSalto
)

// finDeLinea es el EOL de CPython: la marca de que se acabó una línea, que no
// es ningún carácter.
const finDeLinea rune = -1

type lectorCSV struct {
	estado estadoCSV
	campo  strings.Builder
	largo  int // caracteres del campo en curso (field_len)
	campos []string
}

func (l *lectorCSV) reiniciar() {
	l.estado = inicioRegistro
	l.campo.Reset()
	l.largo = 0
	l.campos = []string{}
}

func (l *lectorCSV) guardar() {
	l.campos = append(l.campos, l.campo.String())
	l.campo.Reset()
	l.largo = 0
}

func (l *lectorCSV) anadir(c rune) error {
	if l.largo >= LimiteCampoCSV {
		return ErrCampoCSVGrande
	}
	l.campo.WriteRune(c)
	l.largo++
	return nil
}

// cierre es el estado tras acabar una fila con c: un \r o \n todavía tiene
// que llegar al final de la línea.
func cierre(c rune) estadoCSV {
	if c == finDeLinea {
		return inicioRegistro
	}
	return comerSalto
}

// procesar es parse_process_char: un carácter (o el fin de línea) en el estado
// actual.
func (l *lectorCSV) procesar(c rune) error {
	switch l.estado {
	case inicioRegistro:
		switch c {
		case finDeLinea: // línea vacía: fila []
			return nil
		case '\n', '\r':
			l.estado = comerSalto
			return nil
		}
		l.estado = inicioCampo
		return l.procesar(c)
	case inicioCampo:
		return l.enInicioCampo(c)
	case enCampo:
		return l.enCampoSinComillas(c)
	case enCampoCitado:
		switch c {
		case finDeLinea: // el salto ya entró en el campo: sigue en la línea siguiente
		case '"':
			l.estado = comillaEnCampoCitado
		default:
			return l.anadir(c)
		}
	case comillaEnCampoCitado:
		return l.trasComilla(c)
	case comerSalto:
		switch c {
		case '\n', '\r':
		case finDeLinea:
			l.estado = inicioRegistro
		default:
			return errors.New("new-line character seen in unquoted field - do you need to open the file with newline=''?")
		}
	}
	return nil
}

func (l *lectorCSV) enInicioCampo(c rune) error {
	switch c {
	case '\n', '\r', finDeLinea:
		l.guardar()
		l.estado = cierre(c)
	case '"':
		l.estado = enCampoCitado
	case ',':
		l.guardar()
	default:
		l.estado = enCampo
		return l.anadir(c)
	}
	return nil
}

func (l *lectorCSV) enCampoSinComillas(c rune) error {
	switch c {
	case '\n', '\r', finDeLinea:
		l.guardar()
		l.estado = cierre(c)
	case ',':
		l.guardar()
		l.estado = inicioCampo
	default:
		return l.anadir(c)
	}
	return nil
}

// trasComilla es lo que sigue a una comilla dentro de un campo entrecomillado.
func (l *lectorCSV) trasComilla(c rune) error {
	switch c {
	case '"': // "" dentro de comillas es una comilla
		l.estado = enCampoCitado
		return l.anadir(c)
	case ',':
		l.guardar()
		l.estado = inicioCampo
	case '\n', '\r', finDeLinea:
		l.guardar()
		l.estado = cierre(c)
	default: // no estricto: lo que sigue a la comilla de cierre se pega al campo
		l.estado = enCampo
		return l.anadir(c)
	}
	return nil
}
