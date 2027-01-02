// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"log/slog"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// Los recordatorios de las notas los entrega el SISTEMA a su hora (PLAN §5.12): al
// abrir, y cada cuarto de hora con la app abierta, se programan los de cada nota, con las
// repeticiones de los próximos días, con `local.App.Recordar`.

const cadaRecordar = 15 * time.Minute

func recordar(ctx context.Context, l *local.App, repo *privateNotes.Repository) func() {
	programar := func() {
		if ctx.Err() != nil {
			return
		}
		lista, err := avisosDeNotas(ctx, repo)
		if err == nil {
			err = l.Recordar("notes", lista)
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("notes: no se pudieron programar los recordatorios", "error", err)
		}
	}
	despertar := make(chan struct{}, 1)
	go func() {
		programar()
		t := time.NewTicker(cadaRecordar)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-despertar:
				programar()
			case <-t.C:
				programar()
			}
		}
	}()
	return func() {
		select {
		case despertar <- struct{}{}:
		default:
		}
	}
}

func avisosDeNotas(ctx context.Context, repo *privateNotes.Repository) ([]avisos.Aviso, error) {
	rs, err := repo.ListReminders(ctx)
	if err != nil {
		return nil, err
	}
	titulos := map[string]string{}
	vistos := map[string]bool{}
	var out []avisos.Aviso
	for _, r := range rs {
		if !vistos[r.NotebookID] {
			vistos[r.NotebookID] = true
			if notas, err := repo.ListNotes(ctx, r.NotebookID); err == nil {
				for _, n := range notas {
					titulos[n.ID] = n.Title
				}
			}
		}
		// Los mismos que avisa el Hub con la app cerrada.
		out = append(out, avisos.DeNotaRepetida(espacio.Esquema("notes"), r, titulos[r.NoteID], time.Now())...)
	}
	return out, nil
}
