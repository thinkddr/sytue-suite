// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"regexp"
	"strings"
	"unicode"
)

// Guarda de los orígenes SQL que NO tienen la red de PostgreSQL. Allí la transacción
// READ ONLY rechaza en el servidor lo que se cuele; aquí:
//
//   - SQL Server no tiene transacciones de solo lectura, y T-SQL encadena sentencias SIN
//     «;»: `SELECT 1 COMMIT DROP TABLE t` son tres. Contar puntos y coma no basta.
//   - MySQL sí las tiene, pero `SELECT … INTO OUTFILE` escribe un fichero en el servidor,
//     y sus comentarios `/*! … */` se ejecutan.
//
// Por eso, además de exigir que empiece por SELECT o WITH, se miran las PALABRAS que quedan
// fuera de literales, identificadores entrecomillados y comentarios. Una columna que se
// llame como una palabra vetada se escribe entrecomillada ([update], `into`), que es lo que
// ya exige el propio motor: todas son reservadas.
//
// Los motores no exigen un espacio detrás de un número: `1e1DROP` es «1e1» y «DROP». Por eso
// lo que empieza por cifra tiene que ser un número ENTERO y nada más; si no, se rechaza. Leerlo
// como una palabra (E1DROP) dejó borrar tablas en SQL Server y escribir ficheros en MariaDB.

// numeroSQL es un número completo: decimal con o sin exponente, hexadecimal o binario.
var numeroSQL = regexp.MustCompile(`(?i)^(0x[\da-f]*|0b[01]+|\d*\.?\d*(e\d*)?)$`)

// dialectoSQL es lo que cambia entre motores a la hora de saber qué es literal y qué no.
type dialectoSQL struct {
	corchetes         bool // [identificador]
	acentoGrave       bool // `identificador`
	almohadilla       bool // # comentario de línea
	guionesConEspacio bool // «--» solo es comentario si le sigue un espacio
	anidados          bool // /* /* */ */ se anidan
	vetadas           map[string]bool
}

func conjunto(s string) map[string]bool {
	m := map[string]bool{}
	for p := range strings.FieldsSeq(s) {
		m[p] = true
	}
	return m
}

var (
	dialectoMySQL     = dialectoSQL{acentoGrave: true, almohadilla: true, guionesConEspacio: true, vetadas: conjunto("INTO")}
	dialectoSQLServer = dialectoSQL{corchetes: true, anidados: true, vetadas: conjunto(`
		ALTER BACKUP BEGIN BREAK BULK CHECKPOINT CLOSE COMMIT CONTINUE CREATE DBCC DEALLOCATE DECLARE DELETE DENY DROP
		DUMP EXEC EXECUTE GOTO GRANT IF INSERT INTO KILL LOAD MERGE OPEN OPENDATASOURCE OPENQUERY OPENROWSET PRINT
		RAISERROR READTEXT RECONFIGURE RESTORE RETURN REVERT REVOKE ROLLBACK SAVE SET SETUSER SHUTDOWN TRAN TRANSACTION
		TRUNCATE UPDATE UPDATETEXT USE WAITFOR WHILE WRITETEXT`)}
)

// guardSoloLectura exige un ÚNICO SELECT (o WITH … SELECT) en el dialecto dado.
func guardSoloLectura(sql string, d dialectoSQL) error {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(sql), ";"))
	if s == "" {
		return invalid("SQL vacío")
	}
	if d.acentoGrave && strings.Contains(s, `\`) {
		// La barra invertida escapa o no según el sql_mode del servidor: no se puede saber
		// dónde acaba un literal. El valor va como parámetro (?).
		return invalid("la consulta no puede llevar «\\»: pasa ese valor como parámetro")
	}
	palabras, err := palabrasFueraDeLiterales(s, d)
	if err != nil {
		return err
	}
	if len(palabras) == 0 || (palabras[0] != "SELECT" && palabras[0] != "WITH") {
		return invalid("solo se permiten consultas SELECT de solo lectura")
	}
	for _, p := range palabras {
		if d.vetadas[p] {
			return invalid("solo se permiten consultas SELECT de solo lectura (sobra %s)", p)
		}
	}
	return nil
}

// palabrasFueraDeLiterales recorre el SQL y devuelve, en mayúsculas, las palabras que el
// motor leería como tales. Un «;» o un literal sin cerrar es un error: con cualquiera de
// los dos no se sabe qué se ejecuta.
//
//nolint:gocognit,gocyclo // UNA pasada con su estado; trocearla lo repartiría.
func palabrasFueraDeLiterales(sql string, d dialectoSQL) ([]string, error) {
	rs := []rune(sql)
	var out []string
	var w strings.Builder
	cerrar := func() {
		if w.Len() > 0 {
			out = append(out, strings.ToUpper(w.String()))
			w.Reset()
		}
	}
	// hasta salta un literal que termina en `fin` (doblado = escapado).
	hasta := func(i int, fin rune) (int, error) {
		for i++; i < len(rs); i++ {
			if rs[i] != fin {
				continue
			}
			if i+1 < len(rs) && rs[i+1] == fin {
				i++
				continue
			}
			return i, nil
		}
		return 0, invalid("hay un literal sin cerrar")
	}
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		var sig rune
		if i+1 < len(rs) {
			sig = rs[i+1]
		}
		var err error
		switch {
		case c == '\'' || c == '"' || (c == '`' && d.acentoGrave):
			cerrar()
			i, err = hasta(i, c)
		case c == '[' && d.corchetes:
			cerrar()
			i, err = hasta(i, ']')
		case c == ';':
			return nil, invalid("solo se permite una sentencia (sin ';')")
		case c == '#' && d.almohadilla,
			c == '-' && sig == '-' && (!d.guionesConEspacio || i+2 >= len(rs) || unicode.IsSpace(rs[i+2])):
			cerrar()
			for ; i < len(rs) && rs[i] != '\n'; i++ {
				// Un «\r» suelto acaba el comentario en SQL Server y no en MySQL.
				if rs[i] == '\r' && (i+1 >= len(rs) || rs[i+1] != '\n') {
					return nil, invalid("hay un salto de línea «\\r» suelto en un comentario")
				}
			}
		case c == '/' && sig == '*':
			cerrar()
			if d.acentoGrave && i+2 < len(rs) && (rs[i+2] == '!' || rs[i+2] == 'M') {
				return nil, invalid("los comentarios ejecutables no se permiten")
			}
			i, err = finDeBloque(rs, i, d.anidados)
		case w.Len() == 0 && (unicode.IsDigit(c) || (c == '.' && unicode.IsDigit(sig))):
			i, err = finDeNumero(rs, i)
		case unicode.IsLetter(c) || c == '_' || (w.Len() > 0 && (unicode.IsDigit(c) || c == '$' || c == '@' || c == '#')):
			w.WriteRune(c)
		case c == '@' || c == '#':
			// @variable y #temporal no son palabras del lenguaje.
			cerrar()
			w.WriteRune(c)
		default:
			cerrar()
		}
		if err != nil {
			return nil, err
		}
	}
	cerrar()
	return out, nil
}

// finDeNumero devuelve la posición de la última cifra del número que empieza en i. Coge todo lo
// que va pegado: si no es solo un número, el motor vería ahí otra palabra.
func finDeNumero(rs []rune, i int) (int, error) {
	j := i
	for j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || strings.ContainsRune("._$@#", rs[j])) {
		j++
	}
	if s := string(rs[i:j]); !numeroSQL.MatchString(s) {
		return 0, invalid("«%s» no es un número: sepáralo con un espacio, o entrecomíllalo si es un nombre", s)
	}
	return j - 1, nil
}

// finDeBloque devuelve la posición del «/» que cierra el comentario que empieza en i.
func finDeBloque(rs []rune, i int, anidados bool) (int, error) {
	prof := 0
	for ; i+1 < len(rs); i++ {
		switch {
		case rs[i] == '/' && rs[i+1] == '*' && (prof == 0 || anidados):
			prof++
			i++
		case rs[i] == '*' && rs[i+1] == '/':
			prof--
			i++
			if prof == 0 {
				return i, nil
			}
		}
	}
	return 0, invalid("hay un comentario sin cerrar")
}
