// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package bases es Sytue Bases —las tablas relacionales colaborativas del ADR 0068—
// como sección (`apps/fyne/conjunto`): lo que era `cmd/bases/main.go` menos lo que es
// del proceso. `cmd/bases` la ejecuta sola (`conjunto.Solo`); Sytue One, en las tiendas
// de Apple, la lleva dentro.
//
// Habla con services/bases en directo (`bases.<dominio>/api/v1`, publicado para esto el
// 2026-10-05) y con el token de la sesión transversal, sin pasar por el BFF de la web.
// Con la cuenta ya migrada a Matrix (ADR 0086), con su repositorio privado.
//
// Es el ejemplo que copian las demás secciones: el cuerpo de Montar es el del `main`
// de antes, línea por línea, con `s`, `a`, `w` y `t` sacados del Contexto. Lo que el
// `main` hacía con la ventana y la barra antes y después lo hace conjunto.Solo.
package bases

import (
	"context"
	"io"
	"net/url"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/bases"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/bases"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

func init() { catalogos.Registrar("bases", catalogos.Bases) }

// Seccion es Sytue Bases.
var Seccion = conjunto.Seccion{
	Producto:  "bases",
	Marca:     iconos.Bases,
	Traductor: bases.Traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// montar es el `main` de Sytue Bases entre la ventana y la barra.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, t := c.Suite, c.App, c.Ventana, c.Traductor

	var current *bases.Pantalla
	var pending func(*bases.Pantalla) // el enlace que llegó antes que la vista

	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	mount := func(resources cifrado.Cuenta, facade *api.Bases) cifrado.ApplicationView {
		p := bases.NuevaPantalla(t, facade, w)
		organization := resources.PrivateStorageScope().Tenant
		p.Org = func() string { return organization }
		// Quien mira, para contar «Tú» en la actividad de la base.
		subject := resources.PrivateStorageScope().Subject
		p.Yo = func() string { return subject }
		p.URLPublica = func(ruta string) string { return api.AppURL(s.Apex(), "bases", "", ruta) }
		p.Guardar = func(nombre string, r io.Reader) (string, error) {
			carpeta, err := ficheros.Carpeta()
			if err != nil {
				return "", err
			}
			return ficheros.Guardar(carpeta, nombre, r)
		}
		p.Elegir = editor.ElegirDelSistema
		p.Almacen = s.PorPersona() // favoritas, orden, última tabla y vista, anchos… por persona
		current = p
		p.Arrancar()
		if pending != nil {
			pending(p)
			pending = nil
		}
		// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
		subida.Ofrecer(subida.Oferta{
			App: a, Ventana: w, Idioma: t.Locale(), Producto: "bases", Vida: resources.Context(), Alcance: resources.PrivateStorageScope(),
			AlFrente: c.Activa,
			Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
				return subir.Bases(ctx, e, facade)
			},
			AlCopiar: p.Recargar,
		})
		return cifrado.ApplicationView{
			Object: p.Objeto(),
			Detach: func() {
				p.Cerrar()
				if current == p {
					current = nil
				}
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateBases.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateBases.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "bases",
			Translate:   func(key string) string { return t.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateBases.Repository], error) {
				return cifrado.NewBasesApplicationPlan(ctx, resources, s, s.AvisarEscritura)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateBases.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewBases(s.URL("bases"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				// El widget lee este repositorio mientras esté montado: el servidor de esta
				// cuenta está congelado desde que pasó a Matrix (ADR 0078). Vive lo que la cuenta
				// montada, no esta petición de montaje.
				//nolint:contextcheck // la vida es la de la cuenta (resources.Context).
				s.WidgetDesdeRegistrosPrivados(resources.Context(), resources.HTTP(), facade)
				return mount(resources, facade), nil //nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("bases")),
		Modo:   cifrado.ModoBases(s),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewBases(s.URL("bases"), cuenta.HTTP(), s.ClienteConAviso(nil))), nil
		},
	})
	if err != nil {
		return nil, err
	}

	// Adjuntos e importar un CSV: el selector del sistema (en el móvil, el que pone la
	// sesión) o soltar los ficheros sobre la ventana. El texto soltado (un bloque copiado
	// de una hoja de cálculo) se pega en la celda sobre la que cae.
	w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if current != nil {
			current.Soltado(pos, uris)
		}
	})
	soltar.AlArrastrar(w, func(activa bool) {
		if current != nil {
			current.Arrastrando(activa)
		}
	})
	soltar.AlSoltar(w, func(x soltar.Soltado) {
		if current != nil {
			current.SoltarTexto(x.Texto, x.Posicion)
		}
	})

	// Un enlace a una base llega como `sytue-bases:/bases/base/<id>` (o su dirección
	// web): se abre aquí. Lo que la app no sabe enseñar es «no encontrado». Es el
	// enlace de ESTE producto: dentro de un conjunto los de las demás secciones no
	// llegan aquí.
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		base, ok := bases.DestinoDeEnlace(u)
		switch {
		case !ok:
			s.NoEncontrado()
		case base != "":
			tabla, registro, ficha := bases.RegistroDeEnlace(u)
			abrir := func(p *bases.Pantalla) {
				if ficha {
					p.AbrirFicha(base, tabla, registro)
				} else {
					p.AbrirEnlace(base, tabla, registro)
				}
			}
			fyne.Do(func() {
				if current != nil {
					abrir(current)
				} else {
					pending = abrir
				}
			})
		}
	})

	return &conjunto.Montada{
		Objeto: private.Objeto(),
		// Con interfaz: lanzada por iOS solo para el widget no se pide la lista.
		Arrancar: private.Start,
		Cerrar:   private.Close,
	}, nil
}
