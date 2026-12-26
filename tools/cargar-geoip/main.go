// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command cargar-geoip carga la base de rangos IP → país/ciudad que usa
// «Accesos recientes» de Sytue ID.
//
//	go run ./tools/cargar-geoip --dsn "$SYTUE_ID_DATABASE_DSN" --fichero dbip-city-lite.csv.gz
//	go run ./tools/cargar-geoip --dsn ... --descargar 2026-08   # baja ese mes de DB-IP
//
// La tabla `geoip_networks` nace VACÍA en la migración 0037 y esto la rellena.
// Sin ella la interfaz sigue funcionando: simplemente no enseña la ubicación de
// cada acceso. Necesita `psql` en el PATH. Más en deploy/geoip/README.md.
//
// FUENTE Y LICENCIA. Por defecto usa **DB-IP City Lite**, publicada por
// db-ip.com bajo **CC BY 4.0**: se puede usar en un producto comercial siempre
// que se atribuya. La atribución exigida está en deploy/geoip/README.md y hay
// que mantenerla visible donde corresponda. NO se usa GeoLite2 de MaxMind:
// desde 2019 exige cuenta, aceptar su EULA y una clave de licencia para
// descargarla, lo que la hace inservible para un despliegue que un cliente deba
// poder reproducir por su cuenta. Los datos NO se versionan en el repositorio:
// son ~100 MB que cambian cada mes y que tienen su propia licencia.
//
// PRECISIÓN. El país acierta casi siempre; la ciudad, bastante menos. Una VPN,
// un móvil o el proxy de una operadora desplazan la ubicación cientos de
// kilómetros. Por eso la interfaz la presenta como pista para reconocer un
// acceso y nunca como prueba de dónde estuvo alguien.
//
// Antes era deploy/geoip/cargar.py. Opciones, mensajes, códigos de salida y el
// SQL que recibe psql son los mismos, byte a byte: el CSV se lee y se escribe
// como lo hacía el módulo csv de Python (tools/internal/comopython).
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// urlPlantilla es la ruta en la que DB-IP publica cada mes una base nueva
// (variable solo para que las pruebas la apunten a un servidor local).
var urlPlantilla = "https://download.db-ip.com/free/dbip-city-lite-%s.csv.gz"

// plazo es el tope por operación de red (conectar, esperar, leer), no el de la
// descarga entera: 100 MB por una línea lenta pueden tardar más.
const plazo = 300 * time.Second

const ayuda = `uso: cargar-geoip [--dsn CONEXIÓN] [--fichero FICHERO] [--descargar [AAAA-MM]] [--limite N]

Carga la base de rangos IP → país/ciudad que usa «Accesos recientes».

  --dsn CONEXIÓN       DSN de la base de datos de Sytue ID (por defecto, SYTUE_ID_DATABASE_DSN)
  --fichero FICHERO    CSV .gz ya descargado
  --descargar AAAA-MM  descargar la base de ese mes
  --limite N           cargar solo las N primeras filas (para probar)
`

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr, descargar, cargarConPsql))
}

type opciones struct {
	dsn, fichero, mes string
	descargar         bool // --descargar presente, con o sin mes
	limite            int
}

// leerOpciones es el argparse de antes: --descargar admite ir sin valor (y
// entonces se pide el mes), y un argumento que no vale sale con 2.
func leerOpciones(args []string) (op opciones, ok bool, err error) {
	op.dsn = os.Getenv("SYTUE_ID_DATABASE_DSN")
	for i := 0; i < len(args); i++ {
		nombre, valor, conIgual := strings.Cut(args[i], "=")
		siguiente := func() (string, error) {
			if conIgual {
				return valor, nil
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return "", fmt.Errorf("%s necesita un valor", nombre)
			}
			i++
			return args[i], nil
		}
		switch nombre {
		case "-h", "--help":
			return op, false, nil
		case "--dsn":
			op.dsn, err = siguiente()
		case "--fichero":
			op.fichero, err = siguiente()
		case "--descargar":
			op.descargar = true
			if conIgual {
				op.mes = valor
			} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				op.mes = args[i]
			}
		case "--limite":
			var v string
			if v, err = siguiente(); err == nil {
				if op.limite, err = strconv.Atoi(strings.TrimSpace(v)); err != nil {
					err = fmt.Errorf("--limite: %q no es un número entero", v)
				}
			}
		default:
			err = fmt.Errorf("argumento no reconocido: %s", args[i])
		}
		if err != nil {
			return op, false, err
		}
	}
	return op, true, nil
}

// descargador y cargador se cambian en las pruebas.
type (
	descargador func(mes string, salida io.Writer) ([]byte, error)
	cargador    func(dsn string, sql []byte) error
)

func ejecutar(args []string, salida, errores io.Writer, bajar descargador, cargar cargador) int {
	op, seguir, err := leerOpciones(args)
	switch {
	case err != nil:
		fmt.Fprint(errores, ayuda)
		fmt.Fprintf(errores, "cargar-geoip: error: %v\n", err)
		return 2
	case !seguir:
		fmt.Fprint(salida, ayuda)
		return 0
	}

	if op.dsn == "" {
		fmt.Fprintln(errores, "falta --dsn (o SYTUE_ID_DATABASE_DSN en el entorno)")
		return 1
	}
	if op.fichero == "" && !op.descargar {
		fmt.Fprintln(errores, "indica --fichero o --descargar AAAA-MM")
		return 1
	}

	var bruto []byte
	switch {
	case op.fichero != "":
		bruto, err = os.ReadFile(op.fichero)
	case op.mes == "":
		fmt.Fprintln(errores, "--descargar necesita el mes, como 2026-08")
		return 1
	default:
		bruto, err = bajar(op.mes, salida)
	}
	if err != nil {
		fmt.Fprintf(errores, "cargar-geoip: %v\n", err)
		return 1
	}

	sql, n, err := componerSQL(bruto, op.limite)
	if err != nil {
		fmt.Fprintf(errores, "cargar-geoip: %v\n", err)
		return 1
	}
	fmt.Fprintf(salida, "  %d rangos → base de datos\n", n)
	if err := cargar(op.dsn, sql); err != nil {
		fmt.Fprintln(errores, "la carga falló; la tabla anterior queda intacta")
		return 1
	}
	fmt.Fprintln(salida, "  ✓ cargado")
	return 0
}

// Nombres de país en español para los europeos más frecuentes; el resto se queda
// con el código ISO, que es mejor que una traducción inventada. La tabla completa
// vendría de un catálogo de países, que es otra base de datos y otro problema.
var nombres = map[string]string{
	"ES": "España", "FR": "Francia", "DE": "Alemania", "IT": "Italia",
	"PT": "Portugal", "GB": "Reino Unido", "IE": "Irlanda", "NL": "Países Bajos",
	"BE": "Bélgica", "LU": "Luxemburgo", "CH": "Suiza", "AT": "Austria",
	"PL": "Polonia", "SE": "Suecia", "NO": "Noruega", "DK": "Dinamarca",
	"FI": "Finlandia", "GR": "Grecia", "CZ": "Chequia", "RO": "Rumanía",
	"US": "Estados Unidos", "CA": "Canadá", "MX": "México", "BR": "Brasil",
	"AR": "Argentina", "MA": "Marruecos", "AD": "Andorra",
}

// componerSQL convierte el CSV de DB-IP en el guion que recibe psql y cuenta
// los rangos.
//
// El formato es sin cabecera: inicio, fin, continente, país, región, ciudad,
// latitud, longitud. Se descarta todo lo que no se muestra —coordenadas y
// región— para no guardar datos de ubicación que nadie va a enseñar.
//
// Se carga en una tabla temporal y se cambia al final: mientras dura la carga
// —millones de filas, varios minutos— la tabla en uso sigue respondiendo. Con
// un TRUNCATE + INSERT, la interfaz se quedaría sin ubicaciones justo durante
// ese rato, y un fallo a mitad dejaría la base a medias.
func componerSQL(bruto []byte, limite int) ([]byte, int, error) {
	gz, err := gzip.NewReader(bytes.NewReader(bruto))
	if err != nil {
		return nil, 0, err
	}
	csv, err := io.ReadAll(gz)
	if err != nil {
		return nil, 0, err
	}
	texto := comopython.SaltosUniversales(comopython.DecodificarUTF8(csv))

	var sql strings.Builder
	sql.WriteString("BEGIN;\n")
	sql.WriteString("CREATE TEMP TABLE geoip_carga (LIKE geoip_networks INCLUDING ALL) ON COMMIT DROP;\n")
	sql.WriteString("COPY geoip_carga (ip_start, ip_end, country_code, country, city) FROM STDIN WITH (FORMAT csv);\n")
	n := 0
	err = comopython.RecorrerCSV(texto, func(f []string) bool {
		if len(f) < 6 {
			return true
		}
		inicio, fin, pais, ciudad := f[0], f[1], f[3], f[5]
		if inicio == "" || fin == "" || pais == "" {
			return true
		}
		codigo := strings.ToUpper(pais)
		nombre, ok := nombres[codigo]
		if !ok {
			nombre = pais
		}
		sql.WriteString(comopython.FilaCSV([]string{inicio, fin, primeros(codigo, 2), nombre, ciudad}))
		n++
		return limite == 0 || n < limite
	})
	if err != nil {
		return nil, 0, err
	}
	sql.WriteString("\\.\n")
	// El intercambio va dentro de la MISMA transacción que la carga: si algo falla,
	// la tabla anterior sigue intacta.
	sql.WriteString("DELETE FROM geoip_networks;\n")
	sql.WriteString("INSERT INTO geoip_networks SELECT * FROM geoip_carga;\n")
	sql.WriteString("COMMIT;\n")
	return []byte(sql.String()), n, nil
}

// primeros son los n primeros caracteres, como s[:n] en Python.
func primeros(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func cargarConPsql(dsn string, sql []byte) error {
	cmd := exec.CommandContext(context.Background(), "psql", dsn, "-v", "ON_ERROR_STOP=1", "-q")
	cmd.Stdin = bytes.NewReader(sql)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func descargar(mes string, salida io.Writer) ([]byte, error) {
	url := fmt.Sprintf(urlPlantilla, mes)
	fmt.Fprintf(salida, "  descargando %s\n", url)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	cliente := &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: plazo}).DialContext,
		TLSHandshakeTimeout:   plazo,
		ResponseHeaderTimeout: plazo,
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("%s: HTTP Error %s", url, resp.Status)
	}
	vigia := time.AfterFunc(plazo, cancelar)
	defer vigia.Stop()
	datos, err := io.ReadAll(&lectorConPlazo{r: resp.Body, vigia: vigia})
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(salida, "  %.0f MB\n", float64(len(datos))/1e6)
	return datos, nil
}

// lectorConPlazo corta la descarga si pasa un plazo entero sin recibir nada.
type lectorConPlazo struct {
	r     io.Reader
	vigia *time.Timer
}

func (l *lectorConPlazo) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	l.vigia.Reset(plazo)
	if errors.Is(err, context.Canceled) {
		err = fmt.Errorf("sin datos durante %s: %w", plazo, err)
	}
	return n, err
}
