// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package drive es Sytue Drive como sección (`apps/fyne/conjunto`): lo que era
// `cmd/drive/main.go` menos lo que es del proceso. `cmd/drive` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, con `s`, `a`, `w` y
// `tr` sacados del Contexto. Lo que solo tiene la app suelta:
//
//   - el modo residente de Windows (la bandeja y CFAPI con la ventana cerrada) es su
//     Montada.Bucle ([ejecutarDrive]), que solo corre en conjunto.Solo;
//   - la extensión File Provider del Finder y de Archivos ([conectarArchivos]) solo
//     existe en el paquete de Sytue Drive: en Sytue One no está, conectarArchivos
//     devuelve nil y la sección funciona sin ella, como en Linux o Android.
package drive

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"

	"git.sytue.eu/sytue/one/apps/fyne/apps/drive"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/drive"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/documentos"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	privateStorage "git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

func init() { catalogos.Registrar("drive", catalogos.Drive) }

// Seccion es Sytue Drive.
var Seccion = conjunto.Seccion{
	Producto:  "drive",
	Marca:     iconos.Drive,
	Traductor: traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente (la raíz y la cuota), SIN la caché de
		// trabajar sin conexión, del Drive privado que monte la vista (WidgetDesdeDrivePrivado)
		// y se vuelve a publicar tras cada escritura en él. Sin la vista montada (en segundo
		// plano, sin la clave), se conserva lo publicado.
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// traductor carga el catálogo de Drive en el idioma de la suite.
func traductor(l i18n.Locale) (*i18n.Translator, error) {
	return i18n.New(l, i18n.Common(), catalogos.Drive())
}

// montar es el `main` de Sytue Drive entre la ventana y la barra.
//
//nolint:gocognit,gocyclo // Es el cuerpo de cmd/drive/main.go, que el lint exime (cmd/.*/main.go): su complejidad es de enumeración —cada pieza del Drive privado y cada enlace—, y partirlo repartiría el orden de arranque.
func montar(cx *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := cx.Suite, cx.App, cx.Ventana, cx.Traductor

	red, cliente := s.Conexion("drive", drive.SinGuardarSinConexion...)
	slot := container.NewStack()
	cryptoT := func(key string) string { return tr.T(key, nil) }
	abrirSistema := s.AbrirDriveEnSistema
	// Solo el paquete de Sytue Drive para Apple lleva la extensión File Provider; en los
	// demás, Sytue One incluido, nil (conectarArchivos).
	archivos := conectarArchivos(s)
	if archivos != nil {
		abrirSistema = func() error { return archivos.abrir(s.AbrirDriveEnSistema) }
	}
	pideVolverAEntrarSistema := func() bool {
		return s.DriveEnSistemaPideVolverAEntrar() || archivos.pideVolverAEntrar()
	}
	var control *drivePrivado
	enseñar := func(o fyne.CanvasObject) {
		slot.Objects = []fyne.CanvasObject{o}
		slot.Refresh()
		ui.RecolocarBarraSuite(slot)
	}
	// pintarFallo enseña el fallo y devuelve su aviso; nil si ya hay pantalla, que lo
	// enseña ella.
	pintarFallo := func(err error) *ui.Desbloqueo {
		// Keep provider details and private source names out of notices/logs: solo
		// el código corto de la comprobación que falló, que también va al registro
		// (cifrado.PantallaDeFallo).
		view := cifrado.PantallaDeFallo(cryptoT, "drive", "el Drive de la bóveda", err)
		if control == nil {
			return nil
		}
		if control.pantalla != nil {
			control.pantalla.AvisarCifrado(cryptoT("matrix.failed"))
			return nil
		}
		view.Con(ui.NuevoBoton(tr.T("action.retry", nil), func() {
			if c := control.ciclo; c != nil {
				control.preparar(c.ctx)
			} else if control.mostrar != nil {
				control.mostrar()
			}
		}).Con(ui.Primario, ui.TallaLG))
		enseñar(view)
		return view
	}
	notify := func(err error) { pintarFallo(err) }
	control = &drivePrivado{
		avisar:    notify,
		identidad: func() (auth.IdentitySnapshot, bool) { return s.Sesion.SnapshotIdentity(), s.Estado().Dentro() },
		bloqueado: func(dentro bool) {
			ui.AlAtras(w.Canvas(), nil)
			if dentro {
				view := ui.NuevoDesbloqueo(ui.DesbloqueoCerrado, cryptoT("matrix.title"), cryptoT("matrix.subtitle"))
				slot.Objects = []fyne.CanvasObject{view.Con(ui.NuevoBoton(cryptoT("matrix.connect"), func() {
					if control.mostrar != nil {
						control.mostrar()
					}
				}).Con(ui.Primario, ui.TallaLG))}
			} else {
				view := ui.NuevoVacio(tr.T("account.signedOutTitle", nil), tr.T("account.signedOutDescription", nil))
				view.Accion = ui.NuevoBoton(tr.T("account.signIn", nil), func() { go func() { _ = s.Entrar(context.Background()) }() })
				view.AccionSecundaria = ui.BotonSinCuenta(ui.TallaMD)
				slot.Objects = []fyne.CanvasObject{view}
			}
			slot.Refresh()
			ui.RecolocarBarraSuite(slot)
		},
		montar: func(ctx context.Context, repo repositorioPrivado) (*drive.Pantalla, error) {
			bound, err := cifrado.SessionHTTP(ctx)
			if err != nil {
				return nil, err
			}
			screen, data, account, err := pantallaPrivada(ctx, s, tr, w, red, cliente, bound, repo)
			if err != nil {
				return nil, err
			}
			s.WidgetDesdeDrivePrivado(ctx, data, account)
			integraciones := api.NewIntegraciones(s.URL("integrations"), bound, nil)
			// Connections use consent; legacy server-side file import stays inactive.
			screen.AutorizarApp = func(ctx context.Context, template, instance string) (string, error) {
				return s.AutorizarApp(ctx, integraciones, template, instance, "native-storage")
			}
			screen.AutorizarAppNueva = func(ctx context.Context, template string) (string, error) {
				return s.AutorizarAppNueva(ctx, integraciones, template, "native-storage")
			}
			screen.AutorizarNube = func(ctx context.Context, provider string) (string, error) {
				return s.AutorizarNube(ctx, integraciones, provider)
			}
			screen.Apex = s.Apex()
			screen.Org = func() string { return repo.PrivateStorageScope().Tenant }
			screen.Entrar = func() error { return s.Entrar(ctx) }
			screen.ConfigurarSistema = func() { configurarSistema(s, tr, w, abrirSistema, pideVolverAEntrarSistema) } //nolint:contextcheck // The OS configuration dialog owns a separate interactive lifetime.
			montarSelector(w, screen)
			slot.Objects = []fyne.CanvasObject{screen.Objeto()} //nolint:contextcheck // UI callbacks use screen.Vida, already bound to ctx.
			slot.Refresh()
			ui.RecolocarBarraSuite(slot)
			go func() {
				if runtime.GOOS == "ios" && sistema.ArchivosDisponible() {
					return
				}
				err := documentos.Servir(ctx, data, documentos.Textos{Titulo: cx.Nombre, SinApp: tr.T("shell.documentsProvider.openApp", nil), Subcarpeta: subcarpetaDocumentos})
				if err != nil && !errors.Is(err, documentos.ErrNoDisponible) && ctx.Err() == nil {
					slog.Warn("drive: private document provider unavailable")
				}
			}()
			screen.Arrancar(true) //nolint:contextcheck // Requests use screen.Vida; Arrancar is a UI lifecycle operation.
			// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
			//nolint:contextcheck // la oferta vive lo que la cuenta (Vida): no se corta con este montaje.
			subida.Ofrecer(subida.Oferta{
				App: a, Ventana: w, Idioma: tr.Locale(), Producto: "drive", Vida: ctx, Alcance: repo.PrivateStorageScope(),
				AlFrente: cx.Activa,
				Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
					return subir.Ficheros(ctx, local.CarpetaDrive(a, e.Rutas.Datos), "", data)
				},
				AlCopiar: screen.Recargar,
			})
			return screen, nil
		},
	}
	// La bóveda directa (ADR 0086, ADR 0095): la misma que usa la web, compartida entre
	// todas las secciones del proceso en Sytue One (`cifrado.TomarDriveCompartido` /
	// `cifrado.AbrirDriveCompartido`). Si otra sección (CertiPDF, Photos, Mail, la
	// ofimática) ya la abrió, Drive la reutiliza al instante sin volver a pasar por la
	// puerta ni descifrar el espejo.
	var iniciarBoveda func(context.Context, func(context.Context, repositorioPrivado, func(context.Context) error)) error
	iniciarBoveda = func(ctx context.Context, ready func(context.Context, repositorioPrivado, func(context.Context) error)) error {
		fabrica, err := cifrado.NuevaFabricaBoveda(s, "drive")
		if err != nil {
			return err
		}
		owner := s.Sesion.SnapshotIdentity()
		driveURL := s.URL("drive")
		scope := privateStorage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: "drive"}
		failed := func(err error) {
			if ctx.Err() == nil {
				notify(err)
			}
		}
		//nolint:contextcheck // Callback del botón «Vaciar» en la interfaz: reabre en su propio ciclo.
		vaciar := func() {
			cifrado.InvalidarDriveCompartido(s.Sesion, s.Sesion.SnapshotIdentity(), s.URL("drive"))
			control.vaciarBoveda()
		}
		// Con la bóveda ya entregada, que su Drive no cargue porque lo guardado no cuadra
		// (la importación no cuadra, la fuente volvió a `legacy` con la bóveda llena…)
		// no lo arregla reintentar: además se ofrece vaciar, con su confirmación, como en
		// Photos y PDF (cifrado.AplicacionDrive). Solo entonces: ante un fallo pasajero
		// (sin red, un 503) o de los recursos se queda «Reintentar», porque vaciar suelta
		// la fuente descartando lo escrito desde la migración y estrena la bóveda del
		// Drive entero (lo decide cifrado.ConVaciarTrasFallo). Vaciar vuelve a abrir la
		// puerta de esta cuenta vaciando: suelta la fuente (AntesDeVaciar), estrena la
		// bóveda e importa el Drive del servidor.
		avisarAbierta := func(err error) {
			if ctx.Err() != nil {
				return
			}
			if vacio := pintarFallo(err); vacio != nil {
				cifrado.ConVaciarTrasFallo(vacio, err, cryptoT, enseñar, cifrado.SalidasTrasFallo{Vaciar: vaciar, Reintentar: control.reabrir})
			}
		}
		control.avisarAbierta = avisarAbierta
		// Tras confirmar «Vaciar», se invalida antes la sesión compartida del proceso y la
		// puerta de ESA cuenta arranca vaciando; la de otra, nunca (tomarVaciado mira el
		// ámbito de la cuenta).
		vaciando := control.tomarVaciado(scope)
		montarPrestamo := func(prestamo *cifrado.PrestamoDriveCompartido) { //nolint:contextcheck // El repositorio compartido vive lo que la cuenta en el pool.
			control.reintentar = control.reabrir
			control.mostrar = control.reabrir
			control.notificarClave = nil
			control.cerrarPaneles = func(drain func()) {
				go func() {
					if drain != nil {
						drain()
					}
					prestamo.Close()
				}()
			}
			ready(prestamo.Context(), prestamo, prestamo.Check)
		}
		if vaciando {
			cifrado.InvalidarDriveCompartido(s.Sesion, owner, driveURL)
		} else if ctx.Err() == nil {
			if prestamo, ok := cifrado.TomarDriveCompartido(s, owner, driveURL); ok { //nolint:contextcheck // Comprueba la vida compartida del pool.
				montarPrestamo(prestamo)
				return nil
			}
			if cifrado.EnCursoDriveCompartido(s, owner, driveURL) {
				enseñar(cifrado.PantallaAbriendo(cryptoT, "drive"))
				control.reintentar = control.reabrir
				control.mostrar = control.reabrir
				control.notificarClave = nil
				control.cerrarPaneles = func(drain func()) {
					if drain != nil {
						go drain()
					}
				}
				go func() {
					prestamo, ok := cifrado.EsperarDriveCompartido(ctx, s, owner, driveURL)
					fyne.Do(func() {
						if ctx.Err() != nil {
							if prestamo != nil {
								go prestamo.Close()
							}
							return
						}
						if ok && prestamo != nil {
							montarPrestamo(prestamo)
							return
						}
						if err := iniciarBoveda(ctx, ready); err != nil {
							failed(err)
						}
					})
				}()
				return nil
			}
		}
		// abierta y fallida solo se tocan en el hilo de la interfaz. fallida: la
		// puerta ya entregó su bóveda y abrir los recursos falló; reintentar
		// empieza con una puerta nueva.
		var abierta *cifrado.PrestamoDriveCompartido
		fallida := false
		//nolint:contextcheck // La puerta vive lo que la cuenta (Iniciar(ctx)); sus botones no reciben contexto.
		puerta, err := cifrado.PuertaDriveDeSesion(s, cryptoT, func(entrega context.Context, vault *pqvault.Vault) {
			if ctx.Err() != nil || abierta != nil {
				vault.Close()
				return
			}
			// Mientras se abre el diario local y arranca el repositorio, enseña el
			// cargando en vez de la vista vacía de la puerta ya entregada.
			enseñar(cifrado.PantallaAbriendo(cryptoT, "drive"))
			go func() {
				prestamo, err := cifrado.AbrirDriveCompartido(entrega, s, owner, driveURL, fabrica, vault)
				fyne.Do(func() {
					if err != nil {
						fallida = true
						avisarAbierta(err)
						return
					}
					if ctx.Err() != nil || abierta != nil {
						go prestamo.Close()
						return
					}
					abierta = prestamo
					ready(prestamo.Context(), prestamo, prestamo.Check) //nolint:contextcheck // El repositorio compartido vive lo que la cuenta en el pool.
				})
			}()
		})
		if err != nil {
			return err
		}
		enseñarPuerta := func() {
			if control.pantalla == nil {
				slot.Objects = []fyne.CanvasObject{puerta.Objeto()}
				slot.Refresh()
				ui.RecolocarBarraSuite(slot)
			}
		}
		control.reintentar = func() { //nolint:contextcheck // Reintentar usa la vida de la puerta, atada a ctx en Iniciar.
			switch {
			case abierta != nil:
			case fallida:
				puerta.Cerrar()
				if err := iniciarBoveda(ctx, ready); err != nil {
					failed(err)
				}
			default:
				enseñarPuerta()
				puerta.Reintentar() //nolint:contextcheck // Reintentar usa la vida de la puerta, atada a ctx en Iniciar.
			}
		}
		control.mostrar = enseñarPuerta
		control.notificarClave = func() {
			if ctx.Err() != nil || abierta != nil || fallida {
				return
			}
			if prestamo, ok := cifrado.TomarDriveCompartido(s, owner, driveURL); ok { //nolint:contextcheck // Comprueba la vida compartida del pool.
				puerta.Cerrar()
				abierta = prestamo
				ready(prestamo.Context(), prestamo, prestamo.Check) //nolint:contextcheck // El repositorio compartido vive lo que la cuenta en el pool.
				return
			}
			puerta.NotificarClave() //nolint:contextcheck // NotificarClave usa la vida de la puerta, atada a ctx en Iniciar.
		}
		control.cerrarPaneles = func(drain func()) {
			puerta.Cerrar()
			prestamo := abierta
			go func() {
				if drain != nil {
					drain()
				}
				prestamo.Close()
			}()
		}
		enseñarPuerta()
		if vaciando && puerta.Scope() == scope {
			puerta.IniciarVaciando(ctx)
		} else {
			puerta.Iniciar(ctx)
		}
		return nil
	}
	// Por cuenta: Drive nativo va siempre sobre la bóveda directa (ADR 0086).
	control.iniciar = func(ctx context.Context, ready func(context.Context, repositorioPrivado, func(context.Context) error)) error {
		// La salida de vaciar es de la bóveda ya entregada: la pone iniciarBoveda.
		control.avisarAbierta = nil
		decidiendo := false
		var decidir func()
		decidir = func() {
			if decidiendo || ctx.Err() != nil {
				return
			}
			decidiendo = true
			control.reintentar, control.mostrar = decidir, decidir
			go func() {
				_, owner, err := cifrado.ElegirDriveDeSesion(ctx, s)
				fyne.Do(func() {
					decidiendo = false
					if ctx.Err() != nil || s.Sesion.SnapshotIdentity() != owner {
						return
					}
					if err == nil {
						err = iniciarBoveda(ctx, ready)
					}
					if err != nil {
						control.reintentar, control.mostrar = decidir, decidir
						notify(err)
					}
				})
			}()
		}
		decidir()
		return nil
	}
	conEscena := false
	s.AlCambiar(func(e sesion.Estado) {
		if !conEscena {
			return
		}
		// Observe intermediate logout/account events even when credentials moved again
		// before this UI callback runs (A -> B -> A).
		if control.dentro && (!e.Dentro() || e.Sujeto != control.cuenta.Subject) {
			control.cerrar()
			control.dentro = false
		}
		control.cambiar()
	})
	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		control.cuandoLista(func(p *drive.Pantalla) { p.Subir(rutasLocales(uris)) })
	})
	// «Suelta para subir aquí» mientras se arrastran por encima. Es solo el aviso: donde
	// el sistema no avisa (Wayland) la subida al soltar funciona igual.
	soltar.AlArrastrar(w, func(activa bool) {
		control.cuandoLista(func(p *drive.Pantalla) { p.Arrastrando(activa) })
	})
	// Los atajos de la web (`lib/atajos.ts`): el lienzo solo los recibe si no hay nada
	// enfocado —o sea, fuera de un campo—; y con un diálogo o un menú encima, no.
	drive.EngancharAtajos(w.Canvas(), control.cuandoLista, control.siLista)
	s.RutaPropiaDe(cx.Producto, func(u *url.URL) bool {
		if u == nil {
			return false
		}
		if u.Scheme == "file" || u.Scheme == "content" || (u.Scheme == "" && filepath.IsAbs(u.Path)) {
			return true
		}
		if u.Query().Get("open-system") == "1" && strings.Trim(u.Path, "/") == "" && u.Host == "" {
			return true
		}
		if u.Query().Get("connect-storage") == "1" && strings.Trim(u.Path, "/") == "" && u.Host == "" {
			return true
		}
		if api.LeerAccion("drive", u) == "upload" {
			return true
		}
		if _, _, ok := drive.DestinoDeEnlace(u); ok {
			return true
		}
		if _, ok := api.LeerPeticionDrive(u); ok {
			return true
		}
		if _, ok := api.LeerCompartido(u); ok {
			return true
		}
		if _, ok := drive.SeccionDeEnlace(u); ok {
			return true
		}
		return false
	})
	// «Abrir en la aplicación» del explorador web: la carpeta y el fichero, por ruta.
	s.AlAbrirURLDe(cx.Producto, func(u *url.URL) {
		if u == nil {
			return
		}
		control.cuandoLista(func(p *drive.Pantalla) {
			if u.Query().Get("open-system") == "1" && strings.Trim(u.Path, "/") == "" && u.Host == "" {
				go func() {
					if err := abrirSistema(); err != nil {
						slog.Warn("drive: no se pudo abrir en el sistema", "error", err)
					}
				}()
				return
			}
			if u.Query().Get("connect-storage") == "1" && strings.Trim(u.Path, "/") == "" && u.Host == "" {
				fyne.Do(p.AbrirAlmacenamiento)
			} else if api.LeerAccion("drive", u) == "upload" {
				fyne.Do(p.SubirDesdeEnlace) // «Subir archivos» del icono de la app
			} else if carpeta, fichero, ok := drive.DestinoDeEnlace(u); ok {
				fyne.Do(func() { p.IrAEnlace(carpeta, fichero, func() { s.NoEncontrado() }) })
			} else if id, ok := api.LeerPeticionDrive(u); ok {
				fyne.Do(func() { p.AtenderPeticion(id) }) // el aviso de una petición de edición
			} else if id, ok := api.LeerCompartido(u); ok {
				fyne.Do(func() { p.AbrirCompartido(id) }) // el aviso de «compartido contigo»
			} else if sec, ok := drive.SeccionDeEnlace(u); ok {
				fyne.Do(func() { p.IrASeccion(sec) })
			} else if u.Scheme == "file" || u.Scheme == "content" || (u.Scheme == "" && filepath.IsAbs(u.Path)) {
				go func() {
					var (
						uri fyne.URI
						err error
					)
					if u.Scheme == "" {
						uri = storage.NewFileURI(u.Path)
					} else {
						uri, err = storage.ParseURI(u.String())
						if err != nil {
							return
						}
					}
					r, err := storage.Reader(uri)
					if err != nil {
						return
					}
					nombre := uri.Name()
					var tam int64 = -1
					if uri.Scheme() == "file" && uri.Path() != "" {
						cleanPath := filepath.Clean(uri.Path())
						//nolint:gosec // G703: Intencionalmente inspecciona el tamaño del fichero elegido por el usuario.
						if fi, err := os.Stat(cleanPath); err == nil {
							tam = fi.Size()
							if nombre == "" {
								nombre = fi.Name()
							}
						}
					}
					if nombre == "" {
						nombre = "archivo"
					}
					entrada := drive.Fluido(nombre, tam, r)
					fyne.Do(func() {
						if p.Vida != nil && p.Vida.Err() != nil {
							_ = r.Close()
							return
						}
						p.SubirEntradas([]drive.Entrada{entrada})
					})
				}()
			} else if strings.Trim(u.Path, "/") != "" || strings.Trim(u.Opaque, "/") != "" {
				s.NoEncontrado() // con un receptor apuntado, la sesión ya no sabe qué no es de nadie
			}
		})
	})
	return &conjunto.Montada{
		Objeto: slot,
		// Con interfaz: lanzada por iOS solo para el widget, ni importador ni explorador,
		// ni se da de alta el proveedor de Archivos.
		Arrancar: func() {
			if archivos != nil {
				go func() { _ = archivos.seguir(s.Estado().Dentro()) }()
			}
			conEscena = true
			control.bloqueado(false)
			control.cambiar()
		},
		Cerrar: control.cerrar,
		AlServicio: func(_, _ string, rutas []string) { // solo declara `subir`
			control.cuandoLista(func(p *drive.Pantalla) { p.SubirDeFuera(rutas) })
		},
		// Solo en la app suelta: en Windows, residente en la bandeja mientras Drive esté
		// en el sistema; en los demás, ShowAndRun.
		Bucle: func() { ejecutarDrive(a, w, s, tr) },
	}, nil
}

// elegir abre el selector de ficheros DEL SISTEMA —el mismo que abre el navegador con
// `<input type="file" multiple>`, que es lo que hay que igualar— y le pasa a `listo`
// lo elegido en la rutina de la interfaz. El selector bloquea, así que va aparte.
//
// ponytail: sin selector del sistema (un Linux sin zenity ni kdialog) no se abre nada y
// queda soltar los ficheros en la ventana. El móvil tiene el suyo (`selector_movil.go`).
func elegir(listo func([]string)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			if !errors.Is(err, ficheros.ErrNoDisponible) {
				slog.Warn("drive: el selector de ficheros ha fallado", "error", err)
			}
			return
		}
		if len(rutas) > 0 {
			fyne.Do(func() { listo(rutas) })
		}
	}()
}

// rutasLocales se queda con lo que es del disco —un fichero o una CARPETA, que se sube
// con su árbol—. Lo demás —un `content://` de Android, un enlace soltado desde el
// navegador— no se puede abrir con `os.Open`: el `content://` del selector de Android
// entra por `selector_movil.go`, como flujo.
func rutasLocales(uris []fyne.URI) []string {
	var rutas []string
	for _, u := range uris {
		if u == nil || u.Scheme() != "file" {
			continue
		}
		if _, err := os.Stat(u.Path()); err == nil {
			rutas = append(rutas, u.Path())
		}
	}
	return rutas
}

// pantallaPrivada monta la pantalla de una cuenta sobre su bóveda, con los servicios que usa.
// Aparte de montar para que una prueba vea si falta alguno: Sytue AI faltó dos meses.
//
// D7 fase 2: `account` es el cliente original sin envolver (para «Lo que sigue en el
// servidor», ServerItems/Revoke/Peticiones/Delete/Purge); `data`, la fachada privada de la
// bóveda (`WithPrivateData`) con aviso al widget.
func pantallaPrivada(ctx context.Context, s *sesion.Suite, tr *i18n.Translator, w fyne.Window, red *offline.Monitor, cliente *http.Client, bound api.Session, repo repositorioPrivado) (screen *drive.Pantalla, data, account *api.Drive, err error) {
	data, account, err = clientesDrivePrivado(s.URL("drive"), bound, repo, s.AvisarEscritura)
	if err != nil {
		return nil, nil, nil, err
	}
	// UI handlers acquire their request context from screen.Vida below.
	screen = drive.NuevaPantalla(tr, data, red, w) //nolint:contextcheck // The presenter retains ctx as Vida; UI callbacks do not accept contexts.
	screen.Cuenta = account
	screen.Vida = ctx
	screen.Almacen = s.PorPersona() // las carpetas fijadas en el menú, por persona
	screen.Directorio = api.NewDirectorio(s.URL("id"), bound, cliente)
	screen.Grupos = s.Sesion.Grupos
	// «Resumir»: el texto sale de la bóveda solo cuando la persona lo pide, con su aviso (ADR 0098).
	screen.IA = api.NewIA(s.URL("ai"), bound, nil)
	// «Combinar PDF» con la misma fachada privada que la pantalla: los PDF se leen del
	// repositorio cifrado y se unen en el dispositivo, como en CertiPDF.
	if pdf, err := api.NewPDF(s.URL("docs"), s.URL("drive"), bound, nil).WithPrivateDrive(repo); err == nil {
		screen.ConPDF(pdf.ConAviso(s.AvisarEscritura))
	}
	return screen, data, account, nil
}

// clientesDrivePrivado construye los dos clientes de Drive de una pantalla montada sobre
// la bóveda (ADR 0091, D7 fase 2): `account` es el cliente original de la cuenta (sin
// envolver, para «Lo que sigue en el servidor»: ServerItems, Revoke, Peticiones, Delete
// y Purge), y `data` es la fachada privada de la bóveda (`WithPrivateData`) con aviso de
// escritura al widget.
func clientesDrivePrivado(driveURL string, bound api.Session, repo repositorioPrivado, onWrite func()) (data, account *api.Drive, err error) {
	account = api.NewDrive(driveURL, bound, nil)
	data, err = account.WithPrivateData(repo)
	if err != nil {
		return nil, nil, err
	}
	if onWrite != nil {
		data = data.ConAviso(onWrite)
	}
	return data, account, nil
}
