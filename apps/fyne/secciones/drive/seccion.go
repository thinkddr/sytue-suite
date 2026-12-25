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
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/documentos"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	privateStorage "git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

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
	Montar: montar,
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
	store, storeErr := ajustes.Carpeta()
	nuevoPanel := func() *cifrado.Panel {
		panel := &cifrado.Panel{
			Base:   mx.Config{SytueApex: s.Apex(), StoreDir: filepath.Join(store, "drive-matrix"), DeviceName: "Sytue Drive · " + runtime.GOOS},
			Lienzo: w.Canvas, Traducir: cryptoT,
			Copiar: func(text string) { a.Clipboard().SetContent(text) },
			Abrir:  func(target string) error { return api.AbrirFuera(a, target) },
		}
		if storeErr != nil {
			panel.Base.StoreDir = ""
		}
		return panel
	}
	abrirSistema := s.AbrirDriveEnSistema
	// Solo el paquete de Sytue Drive para Apple lleva la extensión File Provider; en los
	// demás, Sytue One incluido, nil (conectarArchivos).
	archivos := conectarArchivos(s)
	if archivos != nil {
		abrirSistema = func() error { return archivos.abrir(s.AbrirDriveEnSistema) }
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
			account := api.NewDrive(s.URL("drive"), bound, nil)
			data, err := account.WithPrivateData(repo)
			if err != nil {
				return nil, err
			}
			// Lo que se sube, renombra, mueve o borra va al Drive privado, que no pasa por
			// HTTP: avisa al widget como ClienteConAviso. Y el widget lee ESTE Drive mientras
			// esté abierto: el del servidor de la cuenta está congelado.
			data = data.ConAviso(s.AvisarEscritura)
			s.WidgetDesdeDrivePrivado(ctx, data, account)
			// UI handlers acquire their request context from screen.Vida below.
			screen := drive.NuevaPantalla(tr, data, red, w) //nolint:contextcheck // The presenter retains ctx as Vida; UI callbacks do not accept contexts.
			screen.Cuenta = account
			screen.Vida = ctx
			screen.Almacen = s.PorPersona() // las carpetas fijadas en el menú, por persona
			screen.Directorio = api.NewDirectorio(s.URL("id"), bound, cliente)
			screen.Grupos = s.Sesion.Grupos
			// «Combinar PDF» con la misma fachada privada que la pantalla: los PDF se
			// leen del repositorio cifrado y se unen en el dispositivo, como en CertiPDF.
			if pdf, err := api.NewPDF(s.URL("docs"), s.URL("drive"), bound, nil).WithPrivateDrive(repo); err == nil {
				screen.ConPDF(pdf.ConAviso(s.AvisarEscritura))
			}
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
			screen.ConfigurarSistema = func() { configurarSistema(s, tr, w, abrirSistema) } //nolint:contextcheck // The OS configuration dialog owns a separate interactive lifetime.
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
			return screen, nil
		},
	}
	// ofrecerBoveda: con el Drive de esta cuenta abierto en Matrix, ofrece pasarlo
	// a la bóveda directa, la misma de la web (ADR 0086). Con confirmación; Matrix
	// no se toca, y al terminar la app vuelve a elegir y abre la bóveda.
	ofrecerBoveda := func(ctx context.Context, resources *cifrado.Resources[*mx.Client], repository *cifrado.PreparedDriveRepository) {
		pasar := func() {
			paso := cifrado.NuevoPasoBoveda(ctx, cryptoT)
			dialogo := ui.NuevoDialogo(cryptoT("vault.moveTitle"), paso.Objeto())
			dialogo.RotuloCerrar = tr.T("ui.close", nil)
			paso.Cancelar = dialogo.Cerrar
			paso.Migrar = func(ctx context.Context) error {
				fabrica, err := cifrado.NuevaFabricaBoveda(s, "drive")
				if err != nil {
					return err
				}
				consulta := cifrado.ConsultaDriveDeSesion(s, s.Sesion.SnapshotIdentity())
				return cifrado.MigrarDriveABoveda(s.Sesion.WithAuthorizationIntent(ctx), cifrado.MigracionDrive{
					Matrix: repository.Repository, Copiar: cifrado.CopiarDesdeMatrix(resources.Devices.Isolated),
					AbrirBoveda: func(ctx context.Context, vaciar *api.PQVaultExpect) (*pqvault.Vault, error) {
						return cifrado.AbrirBovedaDeSesion(ctx, s, "drive", vaciar)
					},
					Fabrica: fabrica, DriveURL: s.URL("drive"), Arrendamiento: resources.WorkLease(),
					PendientesMatrix: consulta.PendientesMatrix,
				})
			}
			//nolint:contextcheck // Volver a elegir abre una vida nueva para la cuenta; la de este Drive de Matrix se cierra.
			paso.Hecho = func() {
				dialogo.Cerrar()
				control.reabrir()
			}
			dialogo.Mostrar(w.Canvas())
		}
		control.cuandoLista(func(p *drive.Pantalla) {
			p.OfrecerCifrado(cryptoT("vault.moveTitle"), cryptoT("vault.moveOffer"), cryptoT("vault.moveAction"), pasar)
		})
	}
	var cierreAnterior <-chan struct{}
	iniciarMatrix := func(ctx context.Context, ready func(context.Context, repositorioPrivado, func(context.Context) error)) error {
		legacy, isolated := nuevoPanel(), nuevoPanel()
		control.panel = isolated
		control.instalar() //nolint:contextcheck // UI events retain the original presenter's c.ctx; installing callbacks starts no request.
		failed := func(err error) {
			if ctx.Err() == nil {
				notify(err)
			}
		}
		legacy.Avisar = func(string) { failed(api.ErrPrivateDriveOperation) }
		isolated.Avisar = legacy.Avisar
		login := func(ctx context.Context, cfg mx.Config) (*mx.Client, error) {
			bound, err := cifrado.SessionHTTP(ctx)
			if err != nil {
				return nil, err
			}
			broker := api.NewRooms(s.URL("rooms"), bound, nil)
			if runtime.GOOS == "ios" || runtime.GOOS == "android" {
				return mx.LoginNative(ctx, cfg, broker, s.MatrixBrowserReturn)
			}
			return mx.Login(ctx, cfg, func(target string) error {
				opened := make(chan error, 1)
				fyne.Do(func() { opened <- api.AbrirFuera(a, target) })
				select {
				case err := <-opened:
					return err
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		}
		legacy.Login, isolated.Login = login, login
		// Quien no puede abrir Matrix vuelve a la copia que guardó el servidor al
		// congelar, importada en la bóveda como lo haría la web (ADR 0086). Matrix
		// no se borra: lo escrito después sigue allí, sin leer.
		isolated.SoltarFuente = func(ctx context.Context) error {
			if err := cifrado.AdoptarCopiaDrive(ctx, s); err != nil {
				return err
			}
			fyne.Do(control.reabrir)
			return nil
		}
		isolated.SoltarSinIdentificar = true
		factory, err := cifrado.NewNativeFactory(s, "drive")
		if err != nil {
			return err
		}
		var repository repositorioPrivado
		consent := cifrado.NewIngressConsent(s.URL("rooms"))
		panels, err := cifrado.NewStoragePanels(cifrado.StoragePanelsConfig{
			Legacy: legacy, Isolated: isolated, Factory: factory,
			State: func(ctx context.Context, scope privateStorage.Scope) (privateStorage.IdentityCutoverState, error) {
				bound, err := cifrado.SessionHTTP(ctx)
				if err != nil {
					return privateStorage.IdentityCutoverState{}, err
				}
				return api.NewRooms(s.URL("rooms"), bound, nil).MatrixStorageMigration(ctx, scope)
			},
			Bootstrap: func(ctx context.Context, version privateStorage.IdentityVersion) (mx.Bootstrap, error) {
				bound, err := cifrado.SessionHTTP(ctx)
				if err != nil {
					return mx.Bootstrap{}, err
				}
				return api.NewRooms(s.URL("rooms"), bound, nil).MatrixStorageBootstrapForIdentity(ctx, "drive", version)
			},
			Ready: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) {
				if repository != nil {
					ready(ctx, repository, resources.Check)
					return
				}
				control.autorizarAlmacen(ctx, func(ctx context.Context) error { return consent.BeforeOpenPanel(ctx, resources, isolated) }, func() {
					prepared, err := cifrado.NewDriveRepository(ctx, resources, s.URL("drive"), s.URL("rooms"))
					if err != nil {
						failed(err)
						return
					}
					repository = prepared
					ready(ctx, repository, resources.Check)
					ofrecerBoveda(ctx, resources, prepared)
				})
			},
			Failed: failed,
		})
		if err != nil {
			return err
		}
		previous := cierreAnterior
		started := false
		start := func(startContext context.Context) {
			if ctx.Err() != nil {
				return
			}
			if previous != nil {
				select {
				case <-previous:
				default:
					return
				}
			}
			if err := panels.Start(startContext); err != nil {
				failed(err)
				return
			}
			started = true
		}
		control.reintentar = func() {
			if started {
				panels.Retry()
			} else {
				start(s.Sesion.WithAuthorizationIntent(ctx))
			}
		}
		control.mostrar = func() {
			if started {
				panels.Show()
			} else {
				control.reintentar()
			}
		}
		control.notificarClave = panels.NotifyKey
		control.cerrarPaneles = func(drain func()) { //nolint:contextcheck // UI teardown cancels both device lifetimes; the joined cleanup deliberately outlives that cancellation.
			panels.Invalidate()
			legacy.AlCerrar = func() func() { return drain }
			isolated.AlCerrar = legacy.AlCerrar
			legacy.Cerrar()
			isolated.Cerrar()
			closed := make(chan struct{})
			cierreAnterior = closed
			go func() { //nolint:contextcheck // Teardown joins both SDKs after the view was cancelled; native keys and journals remain persisted.
				if previous != nil {
					<-previous
				}
				_ = legacy.Retire(context.Background())
				_ = isolated.Retire(context.Background())
				close(closed)
			}()
		}
		intent := s.Sesion.WithAuthorizationIntent(ctx)
		if previous != nil {
			go func() {
				select {
				case <-previous:
					fyne.Do(func() { start(intent) })
				case <-ctx.Done():
				}
			}()
		} else {
			start(intent)
		}
		return nil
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
		if vaciando {
			cifrado.InvalidarDriveCompartido(s.Sesion, owner, driveURL)
		} else if ctx.Err() == nil {
			if prestamo, ok := cifrado.TomarDriveCompartido(s, owner, driveURL); ok { //nolint:contextcheck // Comprueba la vida compartida del pool.
				control.panel = nil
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
				ready(prestamo.Context(), prestamo, prestamo.Check) //nolint:contextcheck // El repositorio compartido vive lo que la cuenta en el pool.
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
		control.panel = nil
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
	// Por cuenta: la bóveda si la web ya llevó ahí su Drive y no quedan subidas de
	// Matrix por terminar; si no, Matrix como hasta ahora (cifrado.ElegirAlmacenDrive).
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
				almacen, owner, err := cifrado.ElegirDriveDeSesion(ctx, s)
				fyne.Do(func() {
					decidiendo = false
					if ctx.Err() != nil || s.Sesion.SnapshotIdentity() != owner {
						return
					}
					if err == nil {
						if almacen == cifrado.DriveEnBoveda {
							err = iniciarBoveda(ctx, ready)
						} else {
							err = iniciarMatrix(ctx, ready)
						}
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
					uriStr := u.String()
					if u.Scheme == "" {
						uriStr = "file://" + u.Path
					}
					uri, err := storage.ParseURI(uriStr)
					if err != nil {
						return
					}
					r, err := storage.Reader(uri)
					if err != nil {
						return
					}
					nombre := uri.Name()
					var tam int64 = -1
					if u.Scheme == "file" || (u.Scheme == "" && u.Path != "") {
						cleanPath := filepath.Clean(u.Path)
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
