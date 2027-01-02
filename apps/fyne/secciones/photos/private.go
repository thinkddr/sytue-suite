// SPDX-License-Identifier: Apache-2.0
package photos

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	photoView "git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	privatePhotos "git.sytue.eu/sytue/one/apps/nucleo/photos"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type (
	// photosDrive es el Drive donde viven los originales: en Matrix o en la
	// bóveda directa, según la cuenta (cifrado.AplicacionDrive). La galería sube y
	// lee por él, sea cual sea.
	photosDrive struct {
		repository *privateDrive.Repository
		resources  cifrado.Cuenta
	}
	// photosPresenter es la galería montada para una cuenta. Sin repositorio va por
	// la API del servidor (fuente `legacy`, como la web); con él, por Matrix.
	photosPresenter struct {
		app        *photoView.App
		client     *api.Photos
		repository *privatePhotos.Repository
		resources  cifrado.Cuenta
	}
	photosStorage struct {
		suite           *sesion.Suite
		slot            *fyne.Container
		photos          *cifrado.AplicacionRegistros[*privatePhotos.Repository]
		drive           *cifrado.AplicacionDrive
		driveRepository atomic.Pointer[photosDrive]
		presenter       atomic.Pointer[photosPresenter]
		montadoMu       sync.Mutex
		montadoCh       chan struct{}
		cerradoCh       chan struct{}
		// pendiente es el enlace que llegó sin galería montada (la app arrancando por
		// una fila o la acción del widget): se atiende al montarla.
		pendiente    atomic.Pointer[url.URL]
		needed       bool
		neededBy     auth.IdentitySnapshot
		driveFailure error
		// alFrente dice si Photos es la sección que se ve; nil, siempre.
		alFrente func() bool
		// alCambiarCopia avisa al modo residente cuando cambia el estado de la copia.
		alCambiarCopia atomic.Pointer[func(photoView.AjustesCopia)]
	}
)

func newPhotosStorage(suite *sesion.Suite, application fyne.App, window fyne.Window, translate *i18n.Translator) (*photosStorage, error) {
	host := &photosStorage{
		suite:     suite,
		montadoCh: make(chan struct{}),
		cerradoCh: make(chan struct{}),
	}
	text := func(key string) string { return translate.T(key, nil) }
	var err error
	// Los originales van siempre a la bóveda directa (ADR 0086).
	host.drive, host.driveFailure = cifrado.NuevaAplicacionDrive(cifrado.AplicacionDriveConfig{
		Suite:     suite,
		Translate: text,
		CanStart:  func() bool { return host.needed && host.neededBy == suite.Sesion.SnapshotIdentity() },
		State: func(state cifrado.ApplicationState, _ error) {
			if state == cifrado.ApplicationReady && host.photos != nil {
				host.photos.Retry()
			}
		},
		MontarBoveda: func(_ context.Context, resources cifrado.Cuenta, repository *privateDrive.Repository) (cifrado.ApplicationView, error) {
			return host.montarDrive(text, resources, repository), nil
		},
		Franja: true, // render la pone encima de la galería
	})
	montar := func(almacen almacenPhotos) (cifrado.ApplicationView, error) {
		return host.montarPresentador(application, window, suite, translate, almacen)
	}
	// Los registros propios de Photos (álbumes, favoritas, ediciones) siguen la
	// regla de las apps de registros (ADR 0086): con la fuente del servidor en
	// `legacy`, la galería va por la API, como la web, sin Matrix y sin congelar
	// nada. Fuera de `legacy`, la fuente retenida, que la suelta en el servicio de
	// Photos (ADR 0091): las apps ya no abren Matrix.
	host.photos, err = cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privatePhotos.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privatePhotos.Repository]{
			Suite: suite, Application: application, Window: window, Product: "photos", Translate: text,
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privatePhotos.Repository], error) {
				pins, err := privatePhotos.NewDriveOriginalPinsProvider(func(ctx context.Context) (*privateDrive.Repository, error) {
					return host.originalRepository(ctx, resources, text)
				})
				if err != nil {
					return cifrado.ApplicationPlan[*privatePhotos.Repository]{}, err
				}
				return photosPlan(ctx, resources, suite, pins)
			},
			//nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privatePhotos.Repository) (cifrado.ApplicationView, error) {
				return montar(almacenPhotos{cuenta: resources, identity: resources.Identity, repository: repository, resolveDrive: func(ctx context.Context) (*privateDrive.Repository, error) {
					// El mismo resolve del proveedor de pins: la galería sube por el
					// Drive oculto de esta app, no por el cliente legible.
					return host.originalRepository(ctx, resources, text)
				}}) //nolint:contextcheck // The presenter owns its retained resource lifetime, not this short mount callback.
			},
			State: func(state cifrado.ApplicationState, _ error) {
				if state == cifrado.ApplicationReady {
					host.needed = false
				}
				host.render(text)
			},
		},
		Modo: func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
			state, err := api.NewPhotos(suite.URL("photos"), session, nil).PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		// suite.URL, al soltar y no al montar: esto corre también con la app lanzada
		// solo para el widget, antes de la escena.
		Soltar: func(ctx context.Context, session api.Session, scope storage.Scope) error {
			return cifrado.SoltarEn(suite.URL("photos"))(ctx, session, scope)
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			if err := cuenta.Check(cuenta.Context()); err != nil {
				return cifrado.ApplicationView{}, err
			}
			// Sin Drive oculto: por la API los originales van al Drive del servidor,
			// que es donde el servicio de Photos los lee para indexarlos. Salvo si ese
			// Drive ya está en almacenamiento privado: entonces van, cifrados, al Drive
			// privado de la cuenta (driveDeSubida).
			identity := suite.Sesion.SnapshotIdentity()
			return montar(almacenPhotos{cuenta: cuenta, identity: identity, driveDeSubida: host.driveDeSubida(cuenta, identity, suite.URL("drive"), text), galeriaCifrada: host.galeriaCifrada(cuenta, identity, suite.URL("drive"), text)}) //nolint:contextcheck // La galería vive lo que la cuenta.
		},
		// D5: con la fuente retenida, los enlaces públicos (/p/<token>) abren el álbum
		// público sin sesión ni datos privados de la cuenta.
		Local: func() (cifrado.ApplicationView, error) {
			presenter := newPublicPhotosPresenter(application, window, suite, translate)
			host.presenter.Store(presenter)
			if u := host.pendiente.Load(); u != nil {
				if token := photoView.TokenDeEnlace(u); token != "" {
					host.pendiente.CompareAndSwap(u, nil)
					presenter.app.AbrirPublico(token)
				}
			}
			return cifrado.ApplicationView{
				Object: presenter.app.Objeto(),
				Detach: func() {
					presenter.app.Cerrar()
					host.presenter.CompareAndSwap(presenter, nil)
				},
			}, nil
		},
	})
	if err != nil {
		if host.drive != nil {
			host.drive.Close()
		}
		return nil, err
	}
	host.slot = container.NewStack(host.photos.Objeto())
	return host, nil
}

func (h *photosStorage) montarDrive(text func(string) string, resources cifrado.Cuenta, repository *privateDrive.Repository) cifrado.ApplicationView {
	access := &photosDrive{repository: repository, resources: resources}
	h.driveRepository.Store(access)
	// Por la API (la galería sin repositorio) el Drive privado solo hacía falta
	// para subir: ya abierto, su panel sobra encima de la galería.
	if current := h.presenter.Load(); current != nil && current.repository == nil && h.needed {
		h.needed = false
		h.render(text)
	}
	// Lo que esperaba por el Drive cifrado sigue ya: la galería cifrada que se
	// estaba abriendo, «Añadir fotos» y la copia (ADR 0086).
	if current := h.presenter.Load(); current != nil {
		fyne.Do(current.app.DriveCifradoAbierto)
	}
	return cifrado.ApplicationView{Object: ui.NuevoVacio(text("matrix.title"), ""), Detach: func() { h.driveRepository.CompareAndSwap(access, nil) }}
}

func (h *photosStorage) montarPresentador(application fyne.App, window fyne.Window, suite *sesion.Suite, translate *i18n.Translator, almacen almacenPhotos) (cifrado.ApplicationView, error) {
	almacen.alFrente = h.alFrente
	almacen.alCambiarCopia = func(aj photoView.AjustesCopia) {
		if fn := h.alCambiarCopia.Load(); fn != nil && *fn != nil {
			(*fn)(aj)
		}
	}
	presenter, err := newPhotosPresenter(application, window, suite, translate, almacen)
	if err != nil {
		return cifrado.ApplicationView{}, err
	}
	h.presenter.Store(presenter)
	h.montadoMu.Lock()
	select {
	case <-h.montadoCh:
	default:
		close(h.montadoCh)
	}
	h.montadoMu.Unlock()
	if u := h.pendiente.Swap(nil); u != nil {
		fyne.Do(func() { h.atender(u) })
	}
	return cifrado.ApplicationView{
		Object: presenter.app.Objeto(),
		Detach: func() {
			presenter.app.Cerrar()
			if h.presenter.CompareAndSwap(presenter, nil) {
				h.montadoMu.Lock()
				h.montadoCh = make(chan struct{})
				h.montadoMu.Unlock()
			}
		},
	}, nil
}

func (h *photosStorage) render(text func(string) string) {
	if h.photos == nil {
		return
	}
	h.slot.Objects = []fyne.CanvasObject{h.photos.Objeto()}
	if h.needed {
		fallo := cifrado.PantallaDeFallo(text, "drive", "el Drive de Photos", h.driveFailure)
		fallo.Franja = true
		var status fyne.CanvasObject = fallo
		if h.drive != nil {
			status = h.drive.Objeto()
		}
		h.slot.Objects = []fyne.CanvasObject{container.New(ui.Pila{Elastico: 1}, status, h.photos.Objeto())}
	}
	h.slot.Refresh()
	ui.RecolocarBarraSuite(h.slot)
}

func (h *photosStorage) Close() {
	h.montadoMu.Lock()
	if h.cerradoCh != nil {
		select {
		case <-h.cerradoCh:
		default:
			close(h.cerradoCh)
		}
	}
	h.montadoMu.Unlock()
	h.photos.Close()
	if h.drive != nil {
		h.drive.Close()
	}
}

func photosPlan(ctx context.Context, resources *cifrado.Resources[*mx.Client], suite *sesion.Suite, pins privatePhotos.OriginalPinAuthority) (cifrado.ApplicationPlan[*privatePhotos.Repository], error) {
	var empty cifrado.ApplicationPlan[*privatePhotos.Repository]
	gateway := api.NewDrive(suite.URL("drive"), resources.HTTP(), nil)
	plans, err := privatePhotos.NewSourcePlanStore(privatePhotos.SourcePlanConfig{Context: ctx, Scope: resources.PrivateStorageScope(), Crypto: resources.Devices.Isolated, Gateway: gateway, Journal: resources.Journal, WorkLease: resources.WorkLease(), Originals: pins})
	if err != nil {
		return empty, err
	}
	source, err := privatePhotos.NewPlannedHTTPSource(resources.PrivateStorageScope(), api.NewPhotos(suite.URL("photos"), resources.HTTP(), nil), plans)
	if err != nil {
		plans.Close() //nolint:contextcheck // Constructor failure has started no source work.
		return empty, err
	}
	plan, err := cifrado.NewRecordApplicationPlan(ctx, resources, cifrado.RecordApplicationConfig[*privatePhotos.Repository]{Gateway: gateway, Source: source, Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: privatePhotos.New, Historical: privatePhotos.NewHistoricalSource, OnWrite: suite.AvisarEscritura})
	if err != nil {
		plans.Close() //nolint:contextcheck // Constructor failure has started no source work.
		return empty, err
	}
	if resources.Devices.RequireLegacy {
		plan.Validate = func(ctx context.Context, repository *privatePhotos.Repository) error {
			_, err := repository.AuditBinaries(ctx)
			return err
		}
	}
	return plan, nil
}

func (h *photosStorage) originalRepository(ctx context.Context, resources *cifrado.Resources[*mx.Client], text func(string) string) (*privateDrive.Repository, error) {
	return h.drivePrivado(ctx, resources, resources.Identity, text)
}

// drivePrivado es el Drive privado de la cuenta (la bóveda o Matrix, lo que elija
// cifrado.AplicacionDrive). Si aún no está montado, lo pide —la galería enseña
// arriba su panel para desbloquearlo— y devuelve ErrNotReady al momento. Cada
// petición es un Retry, que reinicia una puerta a medio abrir: quien espera a que
// abra no lo vuelve a pedir, espera a mountDrive (photos.App.DriveCifradoAbierto).
func (h *photosStorage) drivePrivado(ctx context.Context, cuenta cifrado.Cuenta, identity auth.IdentitySnapshot, text func(string) string) (*privateDrive.Repository, error) {
	if err := cuenta.Check(ctx); err != nil {
		return nil, err
	}
	if access := h.driveRepository.Load(); access != nil {
		if err := access.resources.Check(ctx); err == nil {
			return access.repository, nil
		}
		// Si el testigo del Drive compartido caducó tras una reidentificación de la misma
		// cuenta, se suelta el puntero viejo para reabrirlo automáticamente abajo.
		h.driveRepository.CompareAndSwap(access, nil)
	}
	//nolint:contextcheck // Device setup/retry retains its own witnessed resource lifetime, not the failed pin request.
	fyne.Do(func() {
		if cuenta.Check(cuenta.Context()) == nil {
			h.needed = true
			h.neededBy = identity
			h.render(text)
			if h.drive != nil {
				h.drive.Retry()
			}
		}
	})
	if h.driveFailure != nil {
		return nil, h.driveFailure
	}
	return nil, privatePhotos.ErrNotReady
}

// driveDeSubida es App.DriveDeSubida de la galería por la API (ADR 0086): el Drive
// del servidor mientras su fuente siga en `legacy`, como la web; si no —la persona ya
// tiene su Drive en la bóveda—, el Drive privado de la cuenta (vaultfiles.Store en
// la bóveda, por cifrado.AplicacionDrive), al que se sube cifrado y que la galería del
// servidor no indexa. Sin él abierto todavía, pide abrirlo y devuelve
// photoView.ErrDriveCifradoCerrado al momento: la galería espera a que abra antes de
// subir, y solo si no abre a tiempo dice que se desbloquee arriba.
func (h *photosStorage) driveDeSubida(cuenta cifrado.Cuenta, identity auth.IdentitySnapshot, driveURL string, text func(string) string) func(context.Context) (*api.Drive, error) {
	drive := h.driveCifrado(cuenta, identity, driveURL, text)
	return func(ctx context.Context) (*api.Drive, error) { return drive(ctx, true) }
}

// galeriaCifrada es App.GaleriaCifrada (ADR 0086): el Drive privado de la cuenta si su
// Drive está en la bóveda, para leer y escribir el índice de la galería cifrada;
// (nil, nil) si sigue en el servidor. Sin `abrir`, no pide desbloquearlo; con él
// (la galería al entrar, si la clave está en el dispositivo), como driveDeSubida.
func (h *photosStorage) galeriaCifrada(cuenta cifrado.Cuenta, identity auth.IdentitySnapshot, driveURL string, text func(string) string) func(context.Context, bool) (*api.Drive, error) {
	drive := h.driveCifrado(cuenta, identity, driveURL, text)
	return func(ctx context.Context, abrir bool) (*api.Drive, error) {
		d, err := drive(ctx, abrir)
		if err != nil || !d.Privado() {
			return nil, err
		}
		return d, nil
	}
}

func (h *photosStorage) driveCifrado(cuenta cifrado.Cuenta, identity auth.IdentitySnapshot, driveURL string, text func(string) string) func(context.Context, bool) (*api.Drive, error) {
	return func(ctx context.Context, abrir bool) (*api.Drive, error) {
		if err := cuenta.Check(ctx); err != nil {
			return nil, err
		}
		scope := cuenta.PrivateStorageScope()
		scope.Product = "drive"
		servidor := api.NewDrive(driveURL, cuenta.HTTP(), nil)
		// Si el repositorio cifrado de Drive ya está abierto para esta cuenta, evitamos
		// repetir GET /private-storage/state en cada comprobación de la galería.
		if h.driveRepository.Load() != nil {
			return servidor.WithPrivateData(galeriaDriveData{
				resolve: func(ctx context.Context) (*privateDrive.Repository, error) {
					return h.drivePrivado(ctx, cuenta, identity, text)
				},
				scope: scope,
			})
		}
		state, err := servidor.PrivateStorageState(ctx, scope)
		if err != nil {
			return nil, err
		}
		if state.Validate(scope) != nil {
			return nil, privateDrive.ErrSource
		}
		if state.Mode == "legacy" {
			return servidor, nil
		}
		if !abrir && h.driveRepository.Load() == nil {
			// Sin pedir desbloquearlo: la galería lo pide sola al entrar si la clave
			// está en el dispositivo, y si no lo ofrece («Mostrar»).
			if h.driveFailure != nil {
				return nil, photoView.ErrDriveCifradoNoDisponible
			}
			return nil, photoView.ErrDriveCifradoCerrado
		}
		if _, err := h.drivePrivado(ctx, cuenta, identity, text); err != nil {
			switch {
			case h.driveFailure != nil:
				// Sin Drive privado en este dispositivo: no hay nada que desbloquear.
				return nil, errors.Join(photoView.ErrDriveCifradoNoDisponible, err)
			case errors.Is(err, privatePhotos.ErrNotReady):
				return nil, photoView.ErrDriveCifradoCerrado
			default:
				return nil, err
			}
		}
		return servidor.WithPrivateData(galeriaDriveData{
			resolve: func(ctx context.Context) (*privateDrive.Repository, error) {
				return h.drivePrivado(ctx, cuenta, identity, text)
			},
			scope: scope,
		})
	}
}

// esEnlaceDePhotos: lo que atender sabe abrir (el álbum público, uno compartido, uno
// propio o la acción «Añadir fotos» del widget).
func esEnlaceDePhotos(u *url.URL) bool {
	return photoView.TokenDeEnlace(u) != "" || photoView.AlbumDeEnlace(u) != "" ||
		photoView.AlbumPropioDeEnlace(u) != "" || api.LeerAccion("photos", u) == "upload"
}

// atender abre lo que pide un enlace en la galería montada; sin ella, lo guarda para
// cuando se monte. Con un enlace público (/p/<token>, D5) entra en modo local aunque
// la fuente de Photos de la cuenta esté retenida. En el hilo de la interfaz.
func (h *photosStorage) atender(u *url.URL) {
	token := photoView.TokenDeEnlace(u)
	current := h.presenter.Load()
	if current == nil {
		if esEnlaceDePhotos(u) {
			h.pendiente.Store(u)
		}
		if token != "" && h.photos != nil {
			h.photos.AbrirLocal()
		}
		return
	}
	if token != "" {
		current.app.AbrirPublico(token)
		return
	}
	// En modo local público (resources == nil) solo se atienden enlaces públicos; los
	// propios/compartidos esperan a la cuenta real.
	if current.resources == nil {
		if esEnlaceDePhotos(u) {
			h.pendiente.Store(u)
		}
		return
	}
	if album := photoView.AlbumDeEnlace(u); album != "" {
		current.app.AbrirCompartido(album)
	}
	if album := photoView.AlbumPropioDeEnlace(u); album != "" {
		current.app.AbrirAlbum(album)
	}
	if api.LeerAccion("photos", u) == "upload" {
		current.app.AnyadirFotos()
	}
}
