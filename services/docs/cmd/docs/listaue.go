// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"log/slog"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
	"git.sytue.eu/sytue/one/services/docs/internal/config"
)

// arrancarListaUE pone en marcha la lista de confianza de la UE si el despliegue la
// enciende (ADR 0094): nil si no. No bloquea el arranque: carga la última copia del
// disco y la renueva en segundo plano; mientras no haya ninguna, la verificación se
// comporta como si la lista no estuviera encendida, y el informe lo dice. Una carpeta
// de copias que no se puede usar no para nada: la lista sigue, solo en memoria.
func arrancarListaUE(ctx context.Context, cfg config.Config, logger *slog.Logger) *listaconfianza.Almacen {
	if cfg.RaicesSistema {
		logger.Info("verificar firmas: se confía también en las raíces del sistema, marcadas como tales")
	}
	if !cfg.ListaUE {
		return nil
	}
	o := listaconfianza.Opciones{URL: cfg.ListaUEURL, Anclas: cfg.ListaUEAnclas, Carpeta: cfg.ListaUECarpeta}
	a, err := listaconfianza.Nuevo(o)
	if err != nil && o.Carpeta != "" {
		logger.Warn("lista de confianza de la UE: sin carpeta de copias, solo en memoria", "carpeta", o.Carpeta, "error", err)
		o.Carpeta = ""
		a, err = listaconfianza.Nuevo(o)
	}
	if err != nil {
		// No pasa: la configuración no arranca con la lista encendida y sin anclas.
		logger.Error("lista de confianza de la UE: no se puede usar", "error", err)
		return nil
	}
	go a.Mantener(ctx, func(i *listaconfianza.Instantanea, err error) {
		if err != nil {
			attrs := []any{"error", err}
			if i != nil {
				attrs = append(attrs, "copia_en_uso", i.Obtenida)
			}
			logger.Warn("lista de confianza de la UE: no se pudo renovar", attrs...)
			return
		}
		var fuera []string
		for _, p := range i.Paises {
			if p.Error != "" {
				fuera = append(fuera, p.Codigo+": "+p.Error)
			}
		}
		logger.Info("lista de confianza de la UE renovada",
			"paises", len(i.Paises)-len(fuera), "servicios", i.Servicios(), "de_cache", i.DeCache,
			"emitida", i.Emitida, "fuera", fuera)
	})
	return a
}
