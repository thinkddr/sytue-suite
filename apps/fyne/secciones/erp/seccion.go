// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package erp es Sytue ERP como sección (`apps/fyne/conjunto`): lo que era
// `cmd/erp/main.go` menos lo que es del proceso. `cmd/erp` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
//
// Con la cuenta en la API del servicio, como la web; con la cuenta ya migrada a Matrix
// (ADR 0086), con su repositorio privado.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, como en
// `secciones/bases`. Lo único que cambia es la paleta de la suite (⌘K): el `main` creaba
// la barra antes de montar y se la daba a la pantalla; aquí la barra no es de la sección,
// y la pantalla recibe solo su paleta (ver montar).
package erp

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/erp"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/erp"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateERP "git.sytue.eu/sytue/one/apps/nucleo/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

func init() { catalogos.Registrar("erp", catalogos.ERP) }

// Seccion es Sytue ERP.
var Seccion = conjunto.Seccion{
	Producto:  "erp",
	Marca:     iconos.ERP,
	Traductor: erp.Traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// montar es el `main` de Sytue ERP entre la ventana y la barra.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, t := c.Suite, c.App, c.Ventana, c.Traductor

	// El idioma lo decide el SISTEMA, igual que en la web lo decide el middleware:
	// nunca se detecta dentro de una vista. Uno que la suite no sirva cae al inglés.
	l := s.Idioma()

	// La ventana del ERP abre más baja que la de las demás apps: 1280×744, la medida con
	// la que se pintan sus guardianes (`apps/erp`). conjunto.Solo la acaba de abrir a
	// 1280×800 y aún no se ve, así que suelta esto es lo mismo que hacía el `main`.
	// Dentro de un conjunto el apoderado no pasa Resize a la ventana de verdad: allí
	// manda el anfitrión. Y donde la persona la haya dejado, manda ella.
	ventana.PorDefecto(w, fyne.NewSize(1280, 744))

	var current *erp.Pantalla
	var pendingURL *url.URL
	// La paleta de la suite (⌘K) es la de la barra que la sección tiene delante. El `main`
	// le daba la barra entera a la pantalla; aquí la barra no es de la sección: cada vez
	// que pasa al frente, Montada.Barra (que corre antes de la escena y solo apunta) deja
	// dicho de qué barra leerla, y se lee al montar la pantalla y al volver al frente
	// (AlActivar). Con otra sección al frente de un conjunto no se da: el ERP no pone sus
	// capas en la paleta de otra.
	var paletaDeLaBarra func() *ui.PaletaDeLaSuite
	paleta := func() *ui.PaletaDeLaSuite {
		if paletaDeLaBarra == nil || !c.Activa() {
			return nil
		}
		return paletaDeLaBarra()
	}

	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	mount := func(resources cifrado.Cuenta, facade *api.ERP) cifrado.ApplicationView {
		p := erp.NuevaPantalla(t, facade, nil)
		switch runtime.GOOS {
		case "js":
		default:
			p.ElegirFicheros = elegirFicheros
		}
		organization := resources.PrivateStorageScope().Tenant
		// Quien ha entrado: la cola de aprobaciones no le ofrece aprobar lo suyo.
		subject := resources.PrivateStorageScope().Subject
		p.Yo = func() string { return subject }
		cobrosTPV(s, p, subject, organization)
		p.Recuerdos = s.PorPersona() // vistas guardadas, columnas elegidas… por persona
		p.AbrirApp = func(producto, ruta string) { _ = api.AbrirEn(a, s.Apex(), producto, organization, ruta) }
		p.PoliticaURL = ui.PoliticaDePrivacidad(s.Apex(), l)
		p.Atajos(w.Canvas(), paleta())
		current = p
		p.Arrancar()
		ponerNombreDeCuenta(s, resources, p, func() bool { return current == p })
		if u := pendingURL; u != nil {
			pendingURL = nil
			atenderURL(s, p, u)
		}
		return cifrado.ApplicationView{
			Object: p.Objeto(),
			Detach: func() {
				if current == p {
					current = nil
				}
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateERP.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateERP.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "erp",
			Translate:   func(key string) string { return t.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateERP.Repository], error) {
				return cifrado.NewERPApplicationPlan(ctx, resources, s, string(l), s.AvisarEscritura)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateERP.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewERP(s.URL("erp"), resources.HTTP(), nil, string(l)).WithPrivateData(repository)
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
		Soltar: cifrado.SoltarEn(s.URL("erp")),
		Modo:   cifrado.ModoERP(s, string(l)),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewERP(s.URL("erp"), cuenta.HTTP(), s.ClienteConAviso(nil), string(l))), nil
		},
	})
	if err != nil {
		return nil, err
	}

	// El aviso de una tarea asignada abre la vista de tareas (`?vista=tareas`), y el de
	// una aprobación pedida, la cola (`?vista=aprobaciones`), como la web.
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		fyne.Do(func() {
			if current != nil {
				atenderURL(s, current, u)
			} else {
				pendingURL = u
			}
		})
	})

	return &conjunto.Montada{
		Objeto: private.Objeto(),
		Barra:  func(b *ui.BarraSuite) { paletaDeLaBarra = b.Paleta },
		// Con interfaz: lanzada por iOS solo para el widget no se pide nada.
		Arrancar: private.Start,
		// Dentro de un conjunto la paleta de la suite es de todas las secciones: el ERP
		// le pone sus capas al pasar al frente y se las quita al irse. Suelta, AlActivar
		// llega una vez, recién arrancada: sin pantalla todavía (se engancha al montarse)
		// o con ella ya en esa misma paleta, y no cambia nada.
		AlActivar: func() {
			if current != nil {
				current.UsarPaleta(paleta())
			}
		},
		AlDesactivar: func() {
			if current != nil {
				current.SoltarPaleta()
			}
		},
		AntesDeCerrar: func() bool {
			if current == nil {
				return true
			}
			return current.AntesDeCerrar(c.Cerrar)
		},
		Cerrar: private.Close,
	}, nil
}

// atenderURL lleva a `p` lo que pide un enlace del ERP: una petición (`api.LeerPeticionERP`),
// un modelo/registro (`?m=…&r=…`) o una vista de las que tienen aviso. Lo demás que no sea
// la raíz no existe aquí.
func atenderURL(s *sesion.Suite, p *erp.Pantalla, u *url.URL) {
	if m, ok := api.LeerPeticionERP(u); ok {
		p.AtenderPeticion(m)
	} else if modelo := u.Query().Get("m"); modelo != "" && p.AbrirEnlaceModelo(modelo, u.Query().Get("r")) {
		return
	} else if v, ok := api.LeerVista(u); ok {
		if slices.Contains([]string{erp.VistaTareas, erp.VistaAprobaciones, erp.VistaLibro, erp.VistaBalance, erp.VistaResultados, erp.VistaObligaciones, erp.VistaBanco}, v) {
			p.IrA(v)
		}
	} else if strings.Trim(strings.TrimPrefix(u.Path, "/erp"), "/") != "" || strings.Trim(u.Opaque, "/") != "" {
		s.NoEncontrado()
	}
}

// ponerNombreDeCuenta trae de Sytue ID el nombre (o, sin él, el correo) de quien ha
// entrado y se lo pone a `p` si, cuando llega, sigue siendo la pantalla montada.
func ponerNombreDeCuenta(s *sesion.Suite, resources cifrado.Cuenta, p *erp.Pantalla, vigente func() bool) {
	go func() {
		ctx, cancelar := context.WithTimeout(resources.Context(), 15*time.Second)
		defer cancelar()
		if yo, err := api.NewAccount(s.URL("id"), resources.HTTP(), nil).Me(ctx); err == nil {
			nombreCuenta := yo.Name
			if nombreCuenta == "" {
				nombreCuenta = yo.Email
			}
			fyne.Do(func() {
				if vigente() {
					p.PonerNombre(nombreCuenta)
				}
			})
		}
	}()
}

// cobrosTPV guarda el cobro del punto de venta enviado y sin confirmar en el almacén sin
// conexión de la suite, a nombre de esta cuenta: cerrar la app con un cobro incierto ya
// no lo pierde (ERP-09). Sin almacén, vive lo que la pantalla, como antes. Las ventas
// aparcadas van al mismo almacén, en su propio espacio.
func cobrosTPV(s *sesion.Suite, p *erp.Pantalla, subject, organization string) {
	if almacen, err := sesion.Almacen(); err == nil {
		cuenta := sesion.IdentidadDeCuenta(s.URL("id"), subject, organization)
		p.CobrosTPV = erp.AlmacenCobroTPVDe(almacen, func() string { return cuenta })
		p.AparcadasTPV = erp.NuevasAparcadasTPV(almacen, func() string { return cuenta })
	} else {
		slog.Warn("erp: sin almacén para el cobro pendiente del punto de venta", "error", err)
	}
}

// elegirFicheros abre el selector del sistema —bloquea, así que va aparte— y le pasa a
// `listo` lo elegido en el hilo de la interfaz. Cancelar no hace nada.
func elegirFicheros(listo func([]string)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			if !errors.Is(err, ficheros.ErrNoDisponible) {
				slog.Warn("erp: el selector de ficheros ha fallado", "error", err)
			}
			return
		}
		if len(rutas) > 0 {
			fyne.Do(func() { listo(rutas) })
		}
	}()
}
