// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// # Lo que se puede hacer desde el widget (ADR 0096)
//
// Cada producto que ofrece una acción en su widget da aquí cómo hacerla con su cliente. El
// widget solo la apunta; la hace el Publicador de la app con su sesión
// (widgets.OpcionesPublicador.Ejecutor). Hoy, completar una tarea: Notes y ERP.
//
// Se escribe donde se lee: con el repositorio privado abierto, en él (EjecutorPrivado); sin
// él, en el servidor solo si la fuente de la cuenta sigue `legacy`, y si no, la acción
// vuelve a la cola con ErrSinDatosPrivados hasta que la app abra su repositorio.

// ejecutores son los de los productos cuyo widget ofrece acciones, con sus clientes del
// servidor. Van SIN aviso de escritura: el Publicador ya vuelve a leer tras hacer algo.
var ejecutores = map[string]func(c Comunes, url func(servicio string) string, ses api.Session) widgets.Ejecutor{
	"erp": func(c Comunes, url func(string) string, s api.Session) widgets.Ejecutor {
		return CompletarActividad(api.NewERP(url("erp"), s, nil, string(c.idioma())))
	},
	"notes": func(_ Comunes, url func(string) string, s api.Session) widgets.Ejecutor {
		return CompletarNota(api.NewNotes(url("notes"), s, nil))
	},
}

// EjecutorDe es el de `producto` contra el servidor, si su widget ofrece acciones; si no,
// nil.
func EjecutorDe(producto string, c Comunes, url func(servicio string) string, ses api.Session) widgets.Ejecutor {
	fabrica, ok := ejecutores[producto]
	if !ok {
		return nil
	}
	hacer, comprobar := fabrica(c, url, ses), soloLegacy(producto, c, url, ses)
	return func(ctx context.Context, a widgets.Accion) error {
		if err := comprobar(ctx); err != nil {
			return err
		}
		return hacer(ctx, a)
	}
}

// EjecutorPrivado es el de `producto` sobre la fachada de su repositorio privado, la misma
// con la que Privados construye su Fuente; nil si no ofrece acciones ahí. Las tareas del
// ERP son del servicio: sin ellas en el repositorio, el widget no enseña ninguna.
func EjecutorPrivado(producto string, datos any) widgets.Ejecutor {
	if n, ok := datos.(*api.Notes); ok && producto == "notes" {
		return CompletarNota(n)
	}
	return nil
}

// CompletarNota marca la tarea como hecha. La busca donde la enseña la Fuente, en el
// cuaderno inicial, y la reenvía entera (un PUT sin sus enlaces los borraría) con la
// versión sobre la que se edita: si ya no está abierta, o la cambiaron entre medias, no
// hay nada que hacer. Peticiones: 3.
func CompletarNota(n *api.Notes) widgets.Ejecutor {
	return func(ctx context.Context, a widgets.Accion) error {
		if a.Action != widgets.AccionCompletar {
			return widgets.ErrAccionNoDisponible
		}
		cuadernos, err := n.ListNotebooks(ctx)
		if err != nil {
			return err
		}
		c, ok := cuadernoInicial(cuadernos)
		if !ok {
			return widgets.ErrAccionNoDisponible
		}
		notas, err := n.ListNotes(ctx, c.ID)
		if err != nil {
			return err
		}
		for _, nota := range notas {
			if nota.ID != a.Ref {
				continue
			}
			if !seCompleta(c, nota) {
				break
			}
			nota.Checked = true
			_, err := n.UpdateNote(ctx, nota.ID, c.ID, nota.Input())
			return err
		}
		return widgets.ErrAccionNoDisponible
	}
}

// CompletarActividad da por hecha una tarea del ERP, como el botón de su ficha.
// Peticiones: 1.
func CompletarActividad(e *api.ERP) widgets.Ejecutor {
	return func(ctx context.Context, a widgets.Accion) error {
		if a.Action != widgets.AccionCompletar {
			return widgets.ErrAccionNoDisponible
		}
		return e.CerrarActividad(ctx, a.Ref, "hecha")
	}
}
