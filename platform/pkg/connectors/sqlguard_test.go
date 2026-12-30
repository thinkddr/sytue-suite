// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/microsoft/go-mssqldb/msdsn"
)

func TestGuardSoloLecturaAcepta(t *testing.T) {
	casos := []struct {
		d   dialectoSQL
		sql string
	}{
		{dialectoMySQL, "SELECT * FROM pedidos;"},
		{dialectoMySQL, "select `into`, \"INTO\" from t where a = 'INTO; DROP' # INTO\n and b = 1 -- INTO"},
		{dialectoMySQL, "WITH x AS (SELECT 1) SELECT * FROM x WHERE n = 3--1"},
		{dialectoMySQL, "/* resumen; INTO */ SELECT 1"},
		{dialectoSQLServer, "SELECT TOP 10 [update], CASE WHEN a = 1 THEN 'x' ELSE 'y' END FROM dbo.t"},
		{dialectoSQLServer, "SELECT a FROM t WHERE b = 'DROP TABLE; x' ORDER BY a OFFSET 0 ROWS FETCH NEXT 5 ROWS ONLY"},
		{dialectoSQLServer, "SELECT @p1 AS v, 'it''s' /* a /* DROP */ b */"},
		{dialectoSQLServer, "SELECT 1, 1.5, .5, 1., 1e3, 1E-3, 2.5e+10, 0x, 0xFF, t1.c2, $5 FROM t1 -- DROP\r\nWHERE a=1"},
		{dialectoMySQL, "SELECT 0b101, 0x4D, 10-1e2*3, (4)FROM t2"},
	}
	for _, c := range casos {
		if err := guardSoloLectura(c.sql, c.d); err != nil {
			t.Errorf("%q: %v", c.sql, err)
		}
	}
}

func TestGuardSoloLecturaRechaza(t *testing.T) {
	casos := []struct {
		nombre string
		d      dialectoSQL
		sql    string
	}{
		{"no es SELECT", dialectoMySQL, "DELETE FROM t"},
		{"vacío", dialectoMySQL, " ; "},
		{"dos sentencias", dialectoMySQL, "SELECT 1; SELECT 2"},
		{"fichero en el servidor", dialectoMySQL, "SELECT 1 INTO OUTFILE '/tmp/x'"},
		{"comentario ejecutable", dialectoMySQL, "SELECT 1 /*! INTO OUTFILE '/tmp/x' */"},
		{"comentario ejecutable de MariaDB", dialectoMySQL, "SELECT 1 /*M! INTO OUTFILE '/tmp/x' */"},
		// «--1» no es comentario en MySQL: lo que sigue se ejecuta.
		{"guiones sin espacio", dialectoMySQL, "SELECT 1 --1 INTO OUTFILE '/tmp/x'"},
		// Con \' escapado, el literal no acaba donde parece.
		{"barra invertida", dialectoMySQL, `SELECT '\'' INTO OUTFILE '/tmp/x'`},
		// Los bloques no se anidan en MySQL: el primer */ cierra.
		{"bloque sin anidar", dialectoMySQL, "SELECT 1 /* /* */ INTO OUTFILE 'x' /* */"},
		{"literal sin cerrar", dialectoMySQL, "SELECT 'a"},
		{"T-SQL encadena sin ;", dialectoSQLServer, "SELECT 1 COMMIT DROP TABLE t"},
		{"tabla nueva", dialectoSQLServer, "SELECT * INTO copia FROM t"},
		{"procedimiento", dialectoSQLServer, "SELECT 1 EXEC xp_cmdshell 'dir'"},
		{"CTE que borra", dialectoSQLServer, "WITH x AS (SELECT * FROM t) DELETE FROM x"},
		{"servidor remoto", dialectoSQLServer, "SELECT * FROM OPENQUERY(otro, 'DELETE FROM t')"},
		{"pegado a un corchete", dialectoSQLServer, "SELECT 1 [a]DROP TABLE t"},
		// El motor no pide espacio tras un número. Comprobado: borraba la tabla y escribía el fichero.
		{"pegado a un exponente", dialectoSQLServer, "SELECT 1e1COMMIT SELECT 1e1DROP TABLE t"},
		{"pegado a un exponente vacío", dialectoSQLServer, "SELECT 1eCOMMIT SELECT 1.eDROP TABLE t"},
		{"pegado a un decimal sin entero", dialectoSQLServer, "SELECT .5e1DROP TABLE t"},
		{"pegado a un hexadecimal", dialectoSQLServer, "SELECT 0xINSERT t VALUES (1)"},
		{"fichero pegado a un exponente", dialectoMySQL, "SELECT 1e1INTO OUTFILE '/tmp/x'"},
		{"fichero pegado a un decimal", dialectoMySQL, "SELECT 1.e1INTO OUTFILE '/tmp/x'"},
		// SQL Server acaba el comentario en un \r suelto; MySQL, no.
		{"retorno de carro en un comentario", dialectoSQLServer, "SELECT 1 a --\rDROP TABLE t"},
		{"retorno de carro que descuadra las comillas", dialectoMySQL, "SELECT 1 -- \r'\nINTO OUTFILE '/tmp/x' -- '"},
	}
	for _, c := range casos {
		if err := guardSoloLectura(c.sql, c.d); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %q pasó la guarda (err = %v)", c.nombre, c.sql, err)
		}
	}
}

// Cada motor trae su puerto y su modo TLS, y solo los suyos.
func TestSanitizeConfigDeCadaMotor(t *testing.T) {
	for _, c := range []struct {
		kind   Kind
		puerto int
		modo   string
	}{{KindPostgres, 5432, "prefer"}, {KindMySQL, 3306, "require"}, {KindSQLServer, 1433, "require"}} {
		out, err := SanitizeConfig(c.kind, json.RawMessage(`{"host":"db.example.com","database":"app","user":"lector"}`))
		if err != nil {
			t.Fatalf("%s: %v", c.kind, err)
		}
		var cfg PostgresConfig
		_ = json.Unmarshal(out, &cfg)
		if cfg.Port != c.puerto || cfg.SSLMode != c.modo {
			t.Errorf("%s: por defecto %+v", c.kind, cfg)
		}
	}
	if _, err := SanitizeConfig(KindMySQL, json.RawMessage(`{"host":"h","database":"a","user":"u","sslmode":"prefer"}`)); !errors.Is(err, ErrInvalid) {
		t.Errorf("MySQL no sabe cifrar «si se puede»: %v", err)
	}
}

// La spec guarda SOLO la parte del tipo de la conexión.
func TestSanitizeSpecSoloLaSuya(t *testing.T) {
	out, err := SanitizeSpec(KindMySQL, json.RawMessage(`{"mysql":{"sql":"SELECT 1"},"postgres":{"sql":"SELECT 2"},"rest":{"path":"/x"}}`))
	if err != nil || string(out) != `{"mysql":{"sql":"SELECT 1"}}` {
		t.Fatalf("spec = %s, %v", out, err)
	}
	if _, err := SanitizeSpec(KindSQLServer, json.RawMessage(`{"sqlserver":{"sql":"SELECT 1 DROP TABLE t"}}`)); !errors.Is(err, ErrInvalid) {
		t.Errorf("se guardó una consulta que escribe: %v", err)
	}
}

func TestProgramable(t *testing.T) {
	if KindGateway.Programable() {
		t.Error("la pasarela viaja con la sesión de la persona: no se programa")
	}
	if !KindMySQL.Programable() || !KindREST.Programable() || Kind("otro").Programable() {
		t.Error("programable mal decidido")
	}
}

func TestDSNSQLServer(t *testing.T) {
	cfg := PostgresConfig{Host: "db.example.com", Port: 1433, Database: "ventas", User: "a:b@c", SSLMode: "require"}
	p, err := msdsn.Parse(dsnSQLServer(cfg, "p@:/?ss"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Host != cfg.Host || p.Port != 1433 || p.User != cfg.User || p.Password != "p@:/?ss" || p.Database != "ventas" {
		t.Errorf("el DSN no conserva los datos: host=%s puerto=%d usuario=%s base=%s", p.Host, p.Port, p.User, p.Database)
	}
	if p.Encryption != msdsn.EncryptionRequired || !p.TrustServerCertificate || !p.ReadOnlyIntent {
		t.Errorf("cifrado o intención mal puestos: %v %v %v", p.Encryption, p.TrustServerCertificate, p.ReadOnlyIntent)
	}
	cfg.SSLMode = "verify-full"
	if p, _ = msdsn.Parse(dsnSQLServer(cfg, "x")); p.TrustServerCertificate {
		t.Error("verify-full tiene que comprobar el certificado")
	}
}

func TestValoresDeLosMotores(t *testing.T) {
	f := func(tipo byte) *mysql.Field { return &mysql.Field{Type: tipo, ColumnLength: 10} }
	for _, c := range []struct {
		got  any
		want string
	}{
		{valorMySQL(f(mysql.MYSQL_TYPE_NEWDECIMAL), []byte("12.30")), `12.30`},
		{valorMySQL(f(mysql.MYSQL_TYPE_DATE), []byte("2026-01-02")), `"2026-01-02"`},
		{valorMySQL(f(mysql.MYSQL_TYPE_DATETIME), []byte("2026-01-02 10:00:00")), `"2026-01-02T10:00:00"`},
		{valorMySQL(f(mysql.MYSQL_TYPE_DATE), []byte("0000-00-00")), `null`},
		{valorMySQL(&mysql.Field{Type: mysql.MYSQL_TYPE_BIT, ColumnLength: 1}, []byte{1}), `true`},
		{valorMySQL(f(mysql.MYSQL_TYPE_VAR_STRING), []byte("año")), `"año"`},
		{valorSQLServer("number", []byte("99.5")), `99.5`},
		{valorSQLServer("text", nil), `null`},
	} {
		if b, err := json.Marshal(c.got); err != nil || string(b) != c.want {
			t.Errorf("valor = %s, esperaba %s (%v)", b, c.want, err)
		}
	}
}
