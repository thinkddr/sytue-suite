// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-mysql-org/go-mysql/client"
	"github.com/go-mysql-org/go-mysql/mysql"

	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
)

// errBastantesFilas corta la lectura al llegar al tope: no es un fallo.
var errBastantesFilas = errors.New("connectors: tope de filas")

// executeMySQL ejecuta un ÚNICO SELECT contra un MySQL o MariaDB externo. Las defensas de
// PostgreSQL, una a una: guarda de sentencia única (guardSoloLectura), parámetros `?` por
// sentencia preparada, transacción READ ONLY, tope de filas y de tiempo y barrera SSRF en
// la resolución y en el marcado. El driver no anuncia CLIENT_LOCAL_FILES, así que un
// servidor hostil no puede pedir ficheros de esta máquina, ni CLIENT_MULTI_STATEMENTS.
func executeMySQL(ctx context.Context, cfg PostgresConfig, password string, q PostgresQuery, lim Limits) (*Result, error) {
	if err := guardSoloLectura(q.SQL, dialectoMySQL); err != nil {
		return nil, err
	}
	if err := ssrfhttp.ValidateHost(ctx, cfg.Host); err != nil {
		return nil, err
	}
	conn, err := client.ConnectWithDialer(ctx, "tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		cfg.User, password, cfg.Database, ssrfhttp.SafeDialContext, func(c *client.Conn) error {
			c.ReadTimeout, c.WriteTimeout = lim.Timeout, lim.Timeout
			if cfg.SSLMode != "disable" {
				c.SetTLSConfig(tlsDe(cfg))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("%w: conexión MySQL: %w", ErrUpstream, err)
	}
	// El driver no mira el contexto al leer: cancelarlo cierra la conexión y la lectura acaba.
	parar := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer func() { parar(); _ = conn.Close() }()

	// Tope también en el servidor, cada motor con su variable; la del otro da error y no importa.
	_, _ = conn.Execute("SET SESSION max_execution_time = " + strconv.FormatInt(lim.Timeout.Milliseconds(), 10))
	_, _ = conn.Execute("SET SESSION max_statement_time = " + strconv.FormatInt(int64(lim.Timeout.Seconds()), 10))
	if err := conn.BeginTx(true, ""); err != nil {
		return nil, falloSQL(ctx, "MySQL", err)
	}
	st, err := conn.Prepare(q.SQL)
	if err != nil {
		return nil, falloSQL(ctx, "MySQL", err)
	}
	out := &Result{Columns: []Column{}, Rows: [][]any{}}
	var res mysql.Result
	var campos []*mysql.Field
	err = st.ExecuteSelectStreaming(&res, func(row []mysql.FieldValue) error {
		if len(out.Rows) >= lim.MaxRows {
			return errBastantesFilas
		}
		fila := make([]any, len(row))
		for i := range row {
			fila[i] = valorMySQL(campos[i], row[i].Value())
		}
		out.Rows = append(out.Rows, fila)
		return nil
	}, func(r *mysql.Result) error {
		campos = r.Fields
		if len(campos) > maxColumns {
			return invalid("demasiadas columnas (máx. %d)", maxColumns)
		}
		for _, f := range campos {
			out.Columns = append(out.Columns, Column{Name: string(f.Name), Type: tipoMySQL(f)})
		}
		return nil
	}, q.Params...)
	if err != nil && !errors.Is(err, errBastantesFilas) {
		return nil, falloSQL(ctx, "MySQL", err)
	}
	return out, nil
}

// tlsDe traduce el modo TLS: `verify-full` comprueba el certificado; `require` cifra sin
// comprobarlo, como en libpq. Hace falta: MySQL 8 se genera un certificado propio al
// instalarse, y sin este modo la alternativa sería mandar la contraseña sin cifrar.
func tlsDe(cfg PostgresConfig) *tls.Config {
	return &tls.Config{
		ServerName:         cfg.Host,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: cfg.SSLMode == "require", //nolint:gosec // G402: lo elige quien crea la conexión (ver arriba).
	}
}

// falloSQL es el error de un origen SQL: si se acabó el tiempo, eso; si no, un fallo del
// origen con su motivo (que se queda en el registro del servidor).
func falloSQL(ctx context.Context, motor string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, ErrInvalid) {
		return err
	}
	return fmt.Errorf("%w: %s: %w", ErrUpstream, motor, err)
}

func tipoMySQL(f *mysql.Field) string {
	switch f.Type {
	case mysql.MYSQL_TYPE_TINY, mysql.MYSQL_TYPE_SHORT, mysql.MYSQL_TYPE_LONG, mysql.MYSQL_TYPE_LONGLONG, mysql.MYSQL_TYPE_INT24,
		mysql.MYSQL_TYPE_FLOAT, mysql.MYSQL_TYPE_DOUBLE, mysql.MYSQL_TYPE_DECIMAL, mysql.MYSQL_TYPE_NEWDECIMAL, mysql.MYSQL_TYPE_YEAR:
		return "number"
	case mysql.MYSQL_TYPE_BIT:
		if f.ColumnLength == 1 {
			return "boolean"
		}
		return "bytes"
	case mysql.MYSQL_TYPE_DATE, mysql.MYSQL_TYPE_NEWDATE:
		return "date"
	case mysql.MYSQL_TYPE_DATETIME, mysql.MYSQL_TYPE_TIMESTAMP, mysql.MYSQL_TYPE_DATETIME2, mysql.MYSQL_TYPE_TIMESTAMP2:
		return "timestamp"
	case mysql.MYSQL_TYPE_TIME, mysql.MYSQL_TYPE_TIME2:
		return "time"
	case mysql.MYSQL_TYPE_JSON:
		return "json"
	}
	return "text"
}

// valorMySQL deja un valor del driver en algo que se serializa a JSON. Los bytes se COPIAN:
// el driver reutiliza su memoria entre filas.
func valorMySQL(f *mysql.Field, v any) any {
	b, ok := v.([]byte)
	if !ok {
		return v
	}
	switch tipoMySQL(f) {
	case "number":
		return numeroDeTexto(string(b))
	case "boolean":
		return len(b) > 0 && b[len(b)-1] != 0
	case "date", "timestamp":
		return fechaDeTexto(string(b))
	case "json":
		if json.Valid(b) {
			return json.RawMessage(append([]byte(nil), b...))
		}
	}
	return textoOBase64(b)
}

// numeroDeTexto deja un decimal que el driver da como texto en un número JSON exacto.
func numeroDeTexto(s string) any {
	if s = strings.TrimSpace(s); json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

// fechaDeTexto pasa «2026-01-02 10:00:00» a la forma ISO. La fecha cero de MySQL no es
// ninguna fecha: es un vacío.
func fechaDeTexto(s string) any {
	if strings.HasPrefix(s, "0000-00-00") {
		return nil
	}
	return strings.Replace(s, " ", "T", 1)
}

func textoOBase64(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// tiempoISO da una fecha sin hora cuando el origen la declara así.
func tiempoISO(t time.Time, tipo string) string {
	if tipo == "date" {
		return t.Format(time.DateOnly)
	}
	return t.Format(time.RFC3339Nano)
}
