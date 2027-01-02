// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"

	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
)

// marcadorMSSQL es la barrera SSRF como marcador del driver. Declararse HostDialer hace que
// el driver le pase el NOMBRE y no una IP que él haya resuelto: así la IP que se valida es
// la IP a la que se conecta.
type marcadorMSSQL struct{ host string }

func (m marcadorMSSQL) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	return ssrfhttp.SafeDialContext(ctx, network, addr)
}

func (m marcadorMSSQL) HostName() string { return m.host }

// executeSQLServer ejecuta un ÚNICO SELECT contra un SQL Server o Azure SQL externo. T-SQL
// no tiene transacciones de solo lectura: lo impide guardSoloLectura (que veta las palabras
// que escriben, no solo el «;»), y detrás la transacción se DESHACE siempre. Parámetros
// @p1…@pn por el protocolo, topes y barrera SSRF como en los demás.
func executeSQLServer(ctx context.Context, cfg PostgresConfig, password string, q PostgresQuery, lim Limits) (*Result, error) {
	if err := guardSoloLectura(q.SQL, dialectoSQLServer); err != nil {
		return nil, err
	}
	if err := ssrfhttp.ValidateHost(ctx, cfg.Host); err != nil {
		return nil, err
	}
	dsn, err := msdsn.Parse(dsnSQLServer(cfg, password))
	if err != nil {
		return nil, invalid("la conexión de SQL Server no es válida")
	}
	con := mssql.NewConnectorConfig(dsn)
	con.Dialer = marcadorMSSQL{host: cfg.Host}
	db := sql.OpenDB(con)
	db.SetMaxOpenConns(1)
	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, falloSQL(ctx, "SQL Server", err)
	}
	defer func() { _ = tx.Rollback() }() // nunca se confirma nada
	rows, err := tx.QueryContext(ctx, q.SQL, q.Params...)
	if err != nil {
		return nil, falloSQL(ctx, "SQL Server", err)
	}
	defer func() { _ = rows.Close() }()
	tipos, err := rows.ColumnTypes()
	if err != nil {
		return nil, falloSQL(ctx, "SQL Server", err)
	}
	if len(tipos) > maxColumns {
		return nil, invalid("demasiadas columnas (máx. %d)", maxColumns)
	}
	out := &Result{Columns: make([]Column, len(tipos)), Rows: [][]any{}}
	for i, t := range tipos {
		out.Columns[i] = Column{Name: t.Name(), Type: tipoSQLServer(t.DatabaseTypeName())}
	}
	for rows.Next() && len(out.Rows) < lim.MaxRows {
		fila := make([]any, len(tipos))
		dst := make([]any, len(tipos))
		for i := range fila {
			dst[i] = &fila[i]
		}
		if err := rows.Scan(dst...); err != nil {
			return nil, falloSQL(ctx, "SQL Server", err)
		}
		for i := range fila {
			fila[i] = valorSQLServer(out.Columns[i].Type, fila[i])
		}
		out.Rows = append(out.Rows, fila)
	}
	if err := rows.Err(); err != nil {
		return nil, falloSQL(ctx, "SQL Server", err)
	}
	return out, nil
}

// dsnSQLServer arma la URL del driver con net/url (usuario y contraseña escapados). El
// puerto va siempre: sin él el driver preguntaría por UDP al «SQL Browser» del host.
func dsnSQLServer(cfg PostgresConfig, password string) string {
	v := url.Values{}
	v.Set("database", cfg.Database)
	v.Set("app name", "sytue-connector")
	v.Set("ApplicationIntent", "ReadOnly")
	switch cfg.SSLMode {
	case "disable":
		v.Set("encrypt", "disable")
	case "require": // cifra sin comprobar el certificado: SQL Server trae uno propio de serie
		v.Set("encrypt", "true")
		v.Set("TrustServerCertificate", "true")
	default:
		v.Set("encrypt", "true")
		v.Set("TrustServerCertificate", "false")
	}
	u := url.URL{
		Scheme: "sqlserver", User: url.UserPassword(cfg.User, password),
		Host: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), RawQuery: v.Encode(),
	}
	return u.String()
}

func tipoSQLServer(t string) string {
	switch t {
	case "TINYINT", "SMALLINT", "INT", "BIGINT", "REAL", "FLOAT", "DECIMAL", "NUMERIC", "MONEY", "SMALLMONEY":
		return "number"
	case "BIT":
		return "boolean"
	case "DATE":
		return "date"
	case "DATETIME", "DATETIME2", "SMALLDATETIME", "DATETIMEOFFSET":
		return "timestamp"
	case "TIME":
		return "time"
	case "UNIQUEIDENTIFIER":
		return "uuid"
	case "BINARY", "VARBINARY", "IMAGE", "TIMESTAMP":
		return "bytes"
	}
	return "text"
}

func valorSQLServer(tipo string, v any) any {
	switch x := v.(type) {
	case time.Time:
		if tipo == "time" {
			return x.Format("15:04:05.999999999")
		}
		return tiempoISO(x, tipo)
	case []byte:
		switch tipo {
		case "number":
			return numeroDeTexto(string(x))
		case "uuid":
			var u mssql.UniqueIdentifier
			if u.Scan(x) == nil {
				return u.String()
			}
		}
		return textoOBase64(x)
	case nil, bool, string, int64, float64:
		return x
	default:
		return fmt.Sprint(x)
	}
}
