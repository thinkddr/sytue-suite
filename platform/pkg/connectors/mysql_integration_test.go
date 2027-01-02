// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-mysql-org/go-mysql/client"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestMySQLDeVerdad ejecuta el origen contra un MariaDB real: tipos, parámetros, tope de
// filas, TLS con el certificado que el servidor se genera solo y que no se puede escribir.
func TestMySQLDeVerdad(t *testing.T) {
	allowLoopbackSSRF(t)
	ctx, fin := context.WithTimeout(context.Background(), 3*time.Minute)
	defer fin()
	host, puerto := mariadbDePrueba(ctx, t)
	sembrarMySQL(ctx, t, net.JoinHostPort(host, strconv.Itoa(puerto)))
	cfg := mustJSONRaw(t, PostgresConfig{Host: host, Port: puerto, Database: "tienda", User: "lector"})
	pedir := func(l Limits, sql string, params ...any) (*Result, error) {
		return NewExecutor(l, "").Execute(ctx, KindMySQL, cfg, Credentials{Secret: "cl@ve"},
			QuerySpec{MySQL: &PostgresQuery{SQL: sql, Params: params}})
	}

	res, err := pedir(Limits{}, "SELECT * FROM pedidos ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(res)
	want := `{"columns":[{"name":"id","type":"number"},{"name":"cliente","type":"text"},{"name":"importe","type":"number"},` +
		`{"name":"dia","type":"date"},{"name":"creado","type":"timestamp"},{"name":"pagado","type":"boolean"}],` +
		`"rows":[[1,"Ana",10.50,"2026-01-02","2026-01-02T09:30:00",true],[2,"Begoña",20.00,"2026-01-03",null,false],[3,null,null,null,null,null]]}`
	if string(got) != want {
		t.Errorf("tabla:\n got %s\nwant %s", got, want)
	}
	if res, err = pedir(Limits{}, "SELECT cliente FROM pedidos WHERE id = ?", 2); err != nil || len(res.Rows) != 1 || res.Rows[0][0] != "Begoña" {
		t.Errorf("parámetros: %+v %v", res, err)
	}
	if res, err = pedir(Limits{MaxRows: 2}, "SELECT id FROM pedidos"); err != nil || len(res.Rows) != 2 {
		t.Errorf("el tope de filas no corta: %+v %v", res, err)
	}
	if _, err = pedir(Limits{Timeout: 2 * time.Second}, "SELECT SLEEP(30)"); err == nil {
		t.Error("una consulta eterna no se corta")
	}
	if _, err = pedir(Limits{}, "SELECT * FROM no_existe"); !errors.Is(err, ErrUpstream) {
		t.Errorf("tabla inexistente: %v", err)
	}
}

// mariadbDePrueba da la dirección de un MariaDB con la base `tienda` y la cuenta `lector`.
//
// En el CI es el servicio del job (MYSQLTEST_ADDR), como PostgreSQL con PGTEST_DSN: los jobs
// no arrancan contenedores, que el proxy de su Docker lo niega con un 403. Sin la variable,
// levanta uno.
func mariadbDePrueba(ctx context.Context, t *testing.T) (string, int) {
	t.Helper()
	if addr := os.Getenv("MYSQLTEST_ADDR"); addr != "" {
		host, p, err := net.SplitHostPort(addr)
		if err != nil {
			t.Fatalf("MYSQLTEST_ADDR: %v", err)
		}
		puerto, err := strconv.Atoi(p)
		if err != nil {
			t.Fatalf("MYSQLTEST_ADDR: %v", err)
		}
		return host, puerto
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mariadb:11.8",
			ExposedPorts: []string{"3306/tcp"},
			Env:          map[string]string{"MARIADB_ROOT_PASSWORD": "raiz", "MARIADB_DATABASE": "tienda", "MARIADB_USER": "lector", "MARIADB_PASSWORD": "cl@ve"},
			WaitingFor:   wait.ForLog("port: 3306").WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatal(err)
	}
	host, err := c.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	puerto, err := c.MappedPort(ctx, "3306/tcp")
	if err != nil {
		t.Fatal(err)
	}
	return host, int(puerto.Num())
}

// sembrarMySQL deja la tabla que lee la prueba, igual venga de donde venga el servidor.
func sembrarMySQL(ctx context.Context, t *testing.T, addr string) {
	t.Helper()
	conn, err := client.ConnectWithContext(ctx, addr, "lector", "cl@ve", "tienda", 10*time.Second, func(c *client.Conn) error {
		c.SetTLSConfig(tlsDe(PostgresConfig{SSLMode: "require"}))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	for _, sql := range []string{
		"DROP TABLE IF EXISTS pedidos",
		"CREATE TABLE pedidos (id INT PRIMARY KEY, cliente VARCHAR(40), importe DECIMAL(10,2), dia DATE, creado DATETIME, pagado BIT(1)) CHARACTER SET utf8mb4",
		"INSERT INTO pedidos VALUES (1,'Ana',10.50,'2026-01-02','2026-01-02 09:30:00',b'1'),(2,'Begoña',20.00,'2026-01-03',NULL,b'0'),(3,NULL,NULL,NULL,NULL,NULL)",
	} {
		if _, err := conn.Execute(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
}
