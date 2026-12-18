// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	idhttp "git.sytue.eu/sytue/one/services/id/internal/http"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// BORRAR LA ENTRADA PRIVADA QUE LAS PURGAS NO VEÍAN — operación de una vez.
//
//	id purge-departed-ingress [--dry]
//
// Hasta la 0021 del Hub y la 0034 de Calendar, la purga de una organización no veía
// la entrada privada de esas bases y la daba por terminada con ella dentro, y la
// supresión de una persona no la borraba. Lo que dejaron las purgas y las
// supresiones de antes no lo vuelve a mirar ningún barrido. Esto lo recorre una vez
// con los mismos caminos (idhttp.RellenarEntradaPrivada): la purga del tenant con
// sus contratos, la retención legal y la admisión de ámbito; la supresión con la
// cuenta bloqueada. Se salta la organización que ya no tiene el slug que se purgó:
// ese slug podría ser hoy de otra.
//
// Se lanza DESPUÉS de desplegar la 0021 del Hub y la 0034 de Calendar; sin ellas se
// niega antes de tocar nada. Con --dry solo cuenta lo que recorrería. Repetirlo es
// seguro: lo borrado ya no está, y lo retenido sigue retenido. Sale con 1 si algo
// falló, para repetirlo; lo que conserva una retención legal no es un fallo.
//
// Solo necesita SYTUE_ID_DATABASE_DSN: el de cada base de servicio se deriva de él,
// como en la purga de organizaciones.
func runPurgarEntradaPrivada(args []string) int {
	seco := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "--dry":
		seco = true
	default:
		fmt.Fprintln(os.Stderr, "uso: id purge-departed-ingress [--dry]")
		return 2
	}
	dsn := os.Getenv("SYTUE_ID_DATABASE_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "falta SYTUE_ID_DATABASE_DSN")
		return 2
	}
	ctx := context.Background()
	pool, err := pg.Connect(ctx, pg.Config{DSN: dsn, MaxConns: 2})
	if err != nil {
		fmt.Fprintf(os.Stderr, "conexión: %v\n", err)
		return 1
	}
	defer pool.Close()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	res, err := idhttp.RellenarEntradaPrivada(ctx, store.New(pool), dsn, log, seco)
	escribirResumenEntradaPrivada(os.Stdout, res)
	if err != nil {
		fmt.Fprintf(os.Stderr, "el relleno no terminó: %v\nrepetirlo es seguro: lo ya borrado no se vuelve a borrar\n", err)
		return 1
	}
	if len(res.Fallos) > 0 {
		return 1
	}
	return 0
}

// escribirResumenEntradaPrivada escribe el resumen del relleno de la entrada privada.
func escribirResumenEntradaPrivada(w io.Writer, res idhttp.ResumenEntradaPrivada) {
	if res.Seco {
		fmt.Fprintln(w, "en seco: no se ha borrado nada")
	}
	fmt.Fprintf(w, "organizaciones purgadas: %d\n", res.Organizaciones)
	if len(res.Saltadas) > 0 {
		fmt.Fprintf(w, "saltadas, porque su organización ya no tiene ese slug y podría ser de otra: %s\n", strings.Join(res.Saltadas, ", "))
	}
	for _, p := range slices.Sorted(maps.Keys(res.Filas)) {
		fmt.Fprintf(w, "%s: %d filas borradas\n", p, res.Filas[p])
	}
	fmt.Fprintf(w, "personas suprimidas: %d\n", res.Personas)
	fmt.Fprintf(w, "retenidas: %d\n", len(res.Retenidas))
	for _, r := range res.Retenidas {
		fmt.Fprintf(w, "  %s\n", r)
	}
	fmt.Fprintf(w, "fallos: %d\n", len(res.Fallos))
	for _, f := range agruparFallos(res.Fallos) {
		if f.veces > 1 {
			fmt.Fprintf(w, "  %s (%d veces)\n", f.texto, f.veces)
			continue
		}
		fmt.Fprintf(w, "  %s\n", f.texto)
	}
	if len(res.Fallos)+len(res.Retenidas) > 0 {
		fmt.Fprintln(w, "repetirlo es seguro: lo ya borrado no se vuelve a borrar, y lo retenido se vuelve a intentar")
	}
}
