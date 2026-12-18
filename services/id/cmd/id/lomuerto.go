// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"slices"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	idhttp "git.sytue.eu/sytue/one/services/id/internal/http"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// BORRAR LO MUERTO DE QUIEN NO VUELVE — operación de una vez.
//
//	id purge-departed-dead [--dry]
//
// Desde la segunda parte de D2 (2026-12-13), lo muerto de una baja propia o de una
// supresión RGPD —las capturas de una época ya soltada, que no lee nadie— se borra
// al borrar sus datos personales, al soltar sus fuentes y al anonimizarla. Las
// cuentas que pasaron por ahí antes, o a las que les falló, lo conservan, y ningún
// barrido vuelve a por ellas. Esto las recorre todas, por páginas, con el mismo
// borrado (idhttp.RellenarLoMuerto): la cuenta bloqueada, la regla de
// merge.DecidirPurgaDeLoMuerto y la retención legal de cada base, que lo conserva.
//
// Subcomando y no un paso del barrido por lo mismo que matrix-delete-purged: el
// conjunto se cierra con el despliegue, y un paso permanente recorrería cada diez
// minutos, para siempre, todas las cuentas borradas de la historia.
//
// Con --dry solo cuenta: cuántas fuentes se purgarían y cuántas conserva una
// retención legal, sin escribir nada; las filas solo las sabe la purga. Repetirlo
// es seguro: lo borrado ya no está, y lo retenido sigue retenido. Sale con 1 si
// algo falló, para repetirlo.
//
// Solo necesita SYTUE_ID_DATABASE_DSN: el de cada base de servicio se deriva de
// él, como en la purga de organizaciones.
func runPurgarLoMuerto(args []string) int {
	seco := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "--dry":
		seco = true
	default:
		fmt.Fprintln(os.Stderr, "uso: id purge-departed-dead [--dry]")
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
	res, err := idhttp.RellenarLoMuerto(ctx, store.New(pool), dsn, log, seco)
	escribirResumenLoMuerto(os.Stdout, res)
	if err != nil {
		fmt.Fprintf(os.Stderr, "no se pudieron leer las cuentas: %v\nrepetirlo es seguro: lo ya borrado no se vuelve a borrar\n", err)
		return 1
	}
	if len(res.Fallos) > 0 {
		return 1
	}
	return 0
}

// escribirResumenLoMuerto escribe el resumen del relleno, un producto por línea.
func escribirResumenLoMuerto(w io.Writer, res idhttp.ResumenLoMuerto) {
	if res.Seco {
		fmt.Fprintln(w, "en seco: no se ha borrado nada; las filas solo las sabe la purga")
	}
	fmt.Fprintf(w, "personas que no vuelven: %d\n", res.Personas)
	productos := map[string]bool{}
	for _, m := range []map[string]int{res.Fuentes, res.Filas, res.Retenidas} {
		for p := range maps.Keys(m) {
			productos[p] = true
		}
	}
	for _, p := range slices.Sorted(maps.Keys(productos)) {
		if res.Seco {
			fmt.Fprintf(w, "%s: %d fuentes que purgar, %d con retención legal\n", p, res.Fuentes[p], res.Retenidas[p])
			continue
		}
		fmt.Fprintf(w, "%s: %d filas borradas en %d fuentes, %d con retención legal\n", p, res.Filas[p], res.Fuentes[p], res.Retenidas[p])
	}
	for _, p := range res.SinFuncion {
		fmt.Fprintf(w, "%s: la base aún no sabe borrar lo muerto (falta su migración)\n", p)
	}
	fmt.Fprintf(w, "fallos: %d\n", len(res.Fallos))
	for _, f := range agruparFallos(res.Fallos) {
		if f.veces > 1 {
			fmt.Fprintf(w, "  %s (%d veces)\n", f.texto, f.veces)
			continue
		}
		fmt.Fprintf(w, "  %s\n", f.texto)
	}
	if len(res.Fallos) > 0 {
		fmt.Fprintln(w, "repetirlo es seguro: lo ya borrado no se vuelve a borrar")
	}
}

// falloAgrupado es un fallo del relleno y cuántas veces salió.
type falloAgrupado struct {
	texto string
	veces int
}

// agruparFallos junta los fallos iguales, en el orden en que salieron por primera
// vez. Una base caída falla igual en cada cuenta que no vuelve, y eran miles de
// líneas idénticas que tapaban los demás.
func agruparFallos(fallos []error) []falloAgrupado {
	var out []falloAgrupado
	donde := map[string]int{}
	for _, e := range fallos {
		texto := e.Error()
		if i, ok := donde[texto]; ok {
			out[i].veces++
			continue
		}
		donde[texto] = len(out)
		out = append(out, falloAgrupado{texto: texto, veces: 1})
	}
	return out
}
