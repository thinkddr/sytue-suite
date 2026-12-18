// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	privateERP "git.sytue.eu/sytue/one/apps/nucleo/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// # La actividad reciente de los productos que viven en el repositorio privado
//
// Con la fuente de Notes, Bases o el ERP fuera del servidor, el Hub no da su actividad
// (ADR 0078, enmienda del 2026-12-06): dice que es privada y no manda nada. One abre el
// repositorio de cada uno como abre el calendario para la agenda (calendarioDeLaCuenta):
// por la API si sigue `legacy`, y entonces no hay nada que leer aquí, porque la da el Hub;
// o con el plan de Matrix que comparte con la app del producto (cifrado.New*ApplicationPlan,
// sin aviso de escritura). Montado, su lector se pone en `actividad`
// (api.HubConPrivados), que lo mezcla con lo del servidor.
//
// Solo se lee: los lectores reciben la interfaz de datos del repositorio, no una fachada
// que escriba. Y no se ve: si el repositorio pide configurar el dispositivo, eso se hace
// en la app del producto; aquí su actividad falta y la portada lo dice (Reciente.SinLeer).
//
// «Mi unidad» de Drive no se abre desde aquí: su bóveda solo se abre con su puerta
// (cifrado.PuertaDriveDeSesion), que la crea si no existe e importa la fuente del
// servidor al abrirla por primera vez, y eso es escribir. Hasta que haya una apertura de
// solo lectura de una bóveda que ya existe, su actividad falta y la portada lo dice
// (ADR 0078, enmienda del 2026-12-06).

// lectoresDeLaCuenta prepara los repositorios de Notes, Bases y el ERP de la cuenta para
// la actividad de One. Lo que no se pueda preparar se queda fuera, y la actividad de ese
// producto falta; el resto sigue.
func lectoresDeLaCuenta(s *sesion.Suite, a fyne.App, w fyne.Window, t *i18n.Translator, actividad *api.HubConPrivados) []interface{ Start() } {
	traducir := func(key string) string { return t.T(key, nil) }
	idioma := string(s.Idioma()) // el de los rótulos del ERP, como en su app
	var out []interface{ Start() }
	if notas, err := lectorDe(s, a, w, traducir, actividad, "notes", cifrado.ModoNotes(s),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateNotes.Repository], error) {
			return cifrado.NewNotesApplicationPlan(ctx, resources, s, nil, privateNotes.New)
		},
		func(repository *privateNotes.Repository) api.LectorReciente {
			return api.RecientesDeNotes(repository, s.Apex())
		}); err == nil {
		out = append(out, notas)
	}
	if bases, err := lectorDe(s, a, w, traducir, actividad, "bases", cifrado.ModoBases(s),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateBases.Repository], error) {
			return cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)
		},
		func(repository *privateBases.Repository) api.LectorReciente {
			return api.RecientesDeBases(repository, s.Apex())
		}); err == nil {
		out = append(out, bases)
	}
	if erp, err := lectorDe(s, a, w, traducir, actividad, "erp", cifrado.ModoERP(s, idioma),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateERP.Repository], error) {
			return cifrado.NewERPApplicationPlan(ctx, resources, s, idioma, nil)
		},
		func(repository *privateERP.Repository) api.LectorReciente {
			return api.RecientesDeERP(repository, s.Apex())
		}); err == nil {
		out = append(out, erp)
	}
	return out
}

// lectorDe es la aplicación de registros de `producto` que no se ve: al montar su
// repositorio pone su lector en la actividad, y al desmontarlo (otra cuenta, salir, el
// bloqueo) lo quita. Sin Soltar: devolver la fuente al servidor es una decisión de la app
// del producto, no algo que se ofrezca de paso desde One.
func lectorDe[R cifrado.RecordApplicationRepository](
	s *sesion.Suite, a fyne.App, w fyne.Window, traducir func(string) string, actividad *api.HubConPrivados,
	producto string, modo cifrado.ModoFuente,
	plan func(context.Context, *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[R], error),
	lector func(R) api.LectorReciente,
) (*cifrado.AplicacionRegistros[R], error) {
	app, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[R]{
		Matrix: cifrado.PrivateApplicationConfig[R]{
			Suite: s, Application: a, Window: w, Product: producto, Translate: traducir,
			Build: plan,
			Mount: func(_ context.Context, _ *cifrado.Resources[*mx.Client], repository R) (cifrado.ApplicationView, error) {
				quitar := actividad.Poner(producto, lector(repository))
				return cifrado.ApplicationView{Object: container.NewStack(), Detach: quitar}, nil
			},
		},
		Modo: modo,
		// Por la API la actividad la da el Hub: aquí no hay nada que leer.
		API: func(cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return cifrado.ApplicationView{Object: container.NewStack()}, nil
		},
	})
	if err != nil {
		slog.Warn("hub: sin el repositorio de la cuenta; su actividad reciente no estará disponible", "producto", producto, "error", err)
		return nil, err
	}
	return app, nil
}
