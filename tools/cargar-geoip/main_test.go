// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureDBIP es un CSV con todo lo que el lector de Python trata a su manera:
// comillas en medio de un campo, saltos dentro de comillas, CRLF y CR sueltos,
// filas cortas, país vacío, UTF-8 roto y un campo sin cerrar al final. Los SQL
// esperados los escribió deploy/geoip/cargar.py (el guion que esto sustituye)
// con ese mismo fichero: psql tiene que recibir los mismos bytes.
const (
	fixtureDBIP = "\"1.0.0.0\",\"1.0.0.255\",\"OC\",\"AU\",\"Queensland\",\"South Brisbane\",\"-27.4748\",\"153.017\"\n1.0.1.0,1.0.3.255,AS,cn,Fujian,\"Wenzhou, Zhejiang\",26.0614,119.306\r\n2001:db8::,2001:db8::ffff,EU,ES,Madrid,M\xc3\xb3stoles,40.3223,-3.8649\n3.0.0.0,3.0.0.255,EU,es,\"Comunitat \"\"Valenciana\"\"\",Val\xc3\xa8ncia,0,0\n4.0.0.0,4.0.0.255,EU,,X,Y,0,0\n5.0.0.0,5.0.0.255,EU,FR\n\n6.0.0.0,6.0.0.255,NA,US,Texas,\"San\r\nAntonio\",0,0\n7.0.0.0,7.0.0.255,EU,DE,Bayern,M\xfcnchen \xe2\x82,0,0\r8.0.0.0,8.0.0.255,EU,zzz,R, espacio,0,0\n9.0.0.0,9.0.0.255,EU,GB,R,\\.,0,0\n10.0.0.0,10.0.0.255,EU,IT,\"R\",x\"y\"z,0,0\n11.0.0.0,11.0.0.255,EU,AD,R,\"sin cerrar"
	sqlLimite0  = "BEGIN;\nCREATE TEMP TABLE geoip_carga (LIKE geoip_networks INCLUDING ALL) ON COMMIT DROP;\nCOPY geoip_carga (ip_start, ip_end, country_code, country, city) FROM STDIN WITH (FORMAT csv);\n1.0.0.0,1.0.0.255,AU,AU,South Brisbane\r\n1.0.1.0,1.0.3.255,CN,cn,\"Wenzhou, Zhejiang\"\r\n2001:db8::,2001:db8::ffff,ES,Espa\xc3\xb1a,M\xc3\xb3stoles\r\n3.0.0.0,3.0.0.255,ES,Espa\xc3\xb1a,Val\xc3\xa8ncia\r\n6.0.0.0,6.0.0.255,US,Estados Unidos,\"San\nAntonio\"\r\n7.0.0.0,7.0.0.255,DE,Alemania,M\xef\xbf\xbdnchen \xef\xbf\xbd\r\n8.0.0.0,8.0.0.255,ZZ,zzz, espacio\r\n9.0.0.0,9.0.0.255,GB,Reino Unido,\\.\r\n10.0.0.0,10.0.0.255,IT,Italia,\"x\"\"y\"\"z\"\r\n11.0.0.0,11.0.0.255,AD,Andorra,sin cerrar\r\n\\.\nDELETE FROM geoip_networks;\nINSERT INTO geoip_networks SELECT * FROM geoip_carga;\nCOMMIT;\n"
	sqlLimite3  = "BEGIN;\nCREATE TEMP TABLE geoip_carga (LIKE geoip_networks INCLUDING ALL) ON COMMIT DROP;\nCOPY geoip_carga (ip_start, ip_end, country_code, country, city) FROM STDIN WITH (FORMAT csv);\n1.0.0.0,1.0.0.255,AU,AU,South Brisbane\r\n1.0.1.0,1.0.3.255,CN,cn,\"Wenzhou, Zhejiang\"\r\n2001:db8::,2001:db8::ffff,ES,Espa\xc3\xb1a,M\xc3\xb3stoles\r\n\\.\nDELETE FROM geoip_networks;\nINSERT INTO geoip_networks SELECT * FROM geoip_carga;\nCOMMIT;\n"
)

func comprimir(t *testing.T, datos string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := io.WriteString(w, datos); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestSQLIgualQueElGuionDePython(t *testing.T) {
	for _, c := range []struct {
		limite int
		sql    string
		n      int
	}{{0, sqlLimite0, 10}, {3, sqlLimite3, 3}} {
		sql, n, err := componerSQL(comprimir(t, fixtureDBIP), c.limite)
		if err != nil {
			t.Fatal(err)
		}
		if string(sql) != c.sql || n != c.n {
			t.Errorf("--limite %d: %d rangos\n got %q\nquiero %q", c.limite, n, sql, c.sql)
		}
	}
}

// correr lanza la herramienta con psql y la descarga sustituidos.
func correr(t *testing.T, args []string, fallaPsql bool) (codigo int, salida, errores, sql string) {
	t.Helper()
	var so, se bytes.Buffer
	bajar := func(mes string, w io.Writer) ([]byte, error) {
		io.WriteString(w, "  descargando "+mes+"\n")
		return comprimir(t, fixtureDBIP), nil
	}
	cargar := func(dsn string, s []byte) error {
		if dsn != "postgres://id" {
			t.Errorf("dsn %q", dsn)
		}
		sql = string(s)
		if fallaPsql {
			return errors.New("exit status 3")
		}
		return nil
	}
	codigo = ejecutar(args, &so, &se, bajar, cargar)
	return codigo, so.String(), se.String(), sql
}

func TestOpcionesMensajesYCodigos(t *testing.T) {
	fichero := filepath.Join(t.TempDir(), "dbip.csv.gz")
	if err := os.WriteFile(fichero, comprimir(t, fixtureDBIP), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYTUE_ID_DATABASE_DSN", "")

	for _, c := range []struct {
		args              []string
		codigo            int
		salida, errores   string
		fallaPsql, conSQL bool
	}{
		{[]string{"--fichero", fichero}, 1, "", "falta --dsn (o SYTUE_ID_DATABASE_DSN en el entorno)\n", false, false},
		{[]string{"--dsn", "postgres://id"}, 1, "", "indica --fichero o --descargar AAAA-MM\n", false, false},
		{[]string{"--dsn", "postgres://id", "--descargar"}, 1, "", "--descargar necesita el mes, como 2026-08\n", false, false},
		{[]string{"--dsn", "postgres://id", "--descargar", "--limite", "3"}, 1, "", "--descargar necesita el mes, como 2026-08\n", false, false},
		{[]string{"--dsn=postgres://id", "--fichero=" + fichero}, 0, "  10 rangos → base de datos\n  ✓ cargado\n", "", false, true},
		{
			[]string{"--dsn", "postgres://id", "--descargar", "2026-08", "--limite", "3"},
			0,
			"  descargando 2026-08\n  3 rangos → base de datos\n  ✓ cargado\n", "", false, true,
		},
		{
			[]string{"--dsn", "postgres://id", "--fichero", fichero},
			1, "  10 rangos → base de datos\n",
			"la carga falló; la tabla anterior queda intacta\n", true, true,
		},
	} {
		codigo, salida, errores, sql := correr(t, c.args, c.fallaPsql)
		if codigo != c.codigo || salida != c.salida || errores != c.errores || (sql != "") != c.conSQL {
			t.Errorf("%v: código %d\nsalida %q\nerrores %q\n(sql: %v)", c.args, codigo, salida, errores, sql != "")
		}
	}
	// Con el DSN en el entorno no hace falta --dsn.
	t.Setenv("SYTUE_ID_DATABASE_DSN", "postgres://id")
	if codigo, _, errores, _ := correr(t, []string{"--fichero", fichero}, false); codigo != 0 {
		t.Errorf("DSN del entorno: %d %s", codigo, errores)
	}
	// Lo que argparse rechazaba sale con 2.
	for _, args := range [][]string{{"--limite", "tres"}, {"--otra"}, {"--dsn"}} {
		if codigo, _, _, _ := correr(t, args, false); codigo != 2 {
			t.Errorf("%v: código %d, quiero 2", args, codigo)
		}
	}
	if codigo, salida, _, _ := correr(t, []string{"-h"}, false); codigo != 0 || !strings.HasPrefix(salida, "uso: cargar-geoip") {
		t.Errorf("-h: %d %q", codigo, salida)
	}
}

func TestDescargarImprimeURLYTamano(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/free/dbip-city-lite-2026-08.csv.gz" {
			http.NotFound(w, r)
			return
		}
		w.Write(bytes.Repeat([]byte{'x'}, 2_600_000))
	}))
	defer srv.Close()
	antes := urlPlantilla
	urlPlantilla = srv.URL + "/free/dbip-city-lite-%s.csv.gz"
	defer func() { urlPlantilla = antes }()

	var salida bytes.Buffer
	datos, err := descargar("2026-08", &salida)
	if err != nil || len(datos) != 2_600_000 {
		t.Fatalf("descargar: %d bytes, %v", len(datos), err)
	}
	if quiero := "  descargando " + srv.URL + "/free/dbip-city-lite-2026-08.csv.gz\n  3 MB\n"; salida.String() != quiero {
		t.Errorf("salida %q; quiero %q", salida.String(), quiero)
	}
	if _, err := descargar("1999-01", io.Discard); err == nil {
		t.Error("un 404 tiene que fallar")
	}
}
