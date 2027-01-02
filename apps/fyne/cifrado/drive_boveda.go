// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// Drive nativo sobre la bóveda directa (ADR 0086, «Drive nativo sobre la
// bóveda»). La web guarda Drive en la bóveda (`private-drive.ts`); Drive, Photos, PDF
// y los adjuntos de la ofimática nativos leen y escriben en esa misma bóveda. Desde
// el 2026-12-06 (decisión del dueño) ya no hay otro sitio: las apps dejan Matrix, y el
// Drive de una cuenta siempre va por la bóveda (ElegirAlmacenDrive).
//
// Tres reglas que no se rompen:
//
//   - Nunca se mezclan los diarios: la bóveda tiene su diario de dispositivo
//     aparte (sesion.DiarioBoveda), que el cierre de sesión cuenta y borra. Lo que
//     quedó en el diario de Matrix de Drive no se enviará nunca: no cuenta ni
//     bloquea nada (sesion.ProductoConMatrix).
//   - Se desbloquea con la clave de Sytue ID del dispositivo (PuertaBoveda): ni
//     una contraseña nueva ni un bucle de inicio de sesión.
//   - Si la fuente del servidor está retenida —la copia a Matrix de una app nativa
//     la congeló y la bóveda no tiene de dónde importarla—, la puerta lo dice y su
//     salida es soltarla (PuertaDriveDeSesion). No se migra nada desde Matrix: lo
//     escrito allí se pierde.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
)

// AlmacenDrive es dónde vive el Drive cifrado de una cuenta en este dispositivo.
type AlmacenDrive uint8

// DriveEnBoveda: la bóveda directa, la misma que usa la web. Es el único que queda
// (ElegirAlmacenDrive).
const DriveEnBoveda AlmacenDrive = 1

// ElegirAlmacenDrive es siempre la bóveda. Hasta el 2026-12-06 mandaba a Matrix una
// cuenta con trabajo pendiente en el diario de Matrix, con una copia de Matrix a la
// bóveda a medias, con la marca de esa copia en el servidor o con la fuente
// congelada y la bóveda vacía. Las apps ya no usan Matrix: la primera y la segunda no
// se terminarán nunca (sesion.ProductoConMatrix las deja de contar), y la tercera y la
// cuarta son la fuente retenida, que la puerta de la bóveda enseña con su salida
// (PuertaDriveDeSesion). Lo escrito en Matrix se pierde: no se migra nada desde allí.
func ElegirAlmacenDrive() AlmacenDrive { return DriveEnBoveda }

// ElegirDriveDeSesion elige para la cuenta actual de la sesión: sin sesión o sin
// cuenta, un error (la sección enseña «Reintentar»); con ella, la bóveda.
func ElegirDriveDeSesion(_ context.Context, suite *sesion.Suite) (AlmacenDrive, auth.IdentitySnapshot, error) {
	if suite.SinSesion() {
		return 0, auth.IdentitySnapshot{}, ErrPrivateResources
	}
	owner := suite.Sesion.SnapshotIdentity()
	if owner.Subject == "" || owner.Organization == "" {
		return 0, owner, auth.ErrAuthorizationChanged
	}
	return ElegirAlmacenDrive(), owner, nil
}

// RecursosBoveda son los de una app sobre la bóveda: la sesión de la app (testigo
// de trabajo, arrendamiento y HTTP atados a una cuenta, los mismos que Matrix),
// la bóveda abierta con su capa de ficheros y el diario propio de la bóveda.
// Cumple ResourceGuard y Cuenta. La bóveda es suya: Close la cierra.
type RecursosBoveda struct {
	session *ApplicationSession
	life    context.Context
	Vault   *pqvault.Vault
	Store   *vaultfiles.Store
	Journal *offline.Store
	once    sync.Once
}

var (
	_ ResourceGuard = (*RecursosBoveda)(nil)
	_ Cuenta        = (*RecursosBoveda)(nil)
)

// FabricaBoveda abre los recursos de la bóveda de una app.
type FabricaBoveda struct {
	// Capturar ata la app a la sesión actual (Factory.Capture).
	Capturar func(context.Context) (*ApplicationSession, error)
	// Diario abre el diario de la bóveda con el testigo de esa sesión.
	Diario func(context.Context, auth.TestigoTrabajo) (*offline.Store, error)
}

// NuevaFabricaBoveda es la de una app instalada de la suite para `product`.
func NuevaFabricaBoveda(suite *sesion.Suite, product string) (FabricaBoveda, error) {
	factory, err := NewNativeFactory(suite, product)
	if err != nil {
		return FabricaBoveda{}, err
	}
	return FabricaBoveda{
		Capturar: factory.Capture,
		Diario: func(ctx context.Context, witness auth.TestigoTrabajo) (*offline.Store, error) {
			return suite.DiarioBoveda(ctx, product, witness)
		},
	}, nil
}

// Abrir toma posesión de `vault` (recién entregada por la puerta, con la
// intención de autorización de la cuenta en ctx). Si falla, la cierra.
func (f FabricaBoveda) Abrir(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, error) {
	if vault == nil {
		return nil, ErrPrivateResources
	}
	recursos, err := f.atar(ctx, vault)
	if err != nil {
		vault.Close()
		return nil, err
	}
	return recursos, nil
}

// atar es Abrir sin tomar posesión de `vault`: si falla, la deja como estaba. Lo que
// devuelve sí la cierra con Close; quien solo quiere preguntar (driveRetenido) no lo
// llama.
func (f FabricaBoveda) atar(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, error) {
	if f.Capturar == nil || f.Diario == nil {
		return nil, ErrPrivateResources
	}
	session, err := f.Capturar(ctx)
	if err != nil {
		return nil, err
	}
	// Desde aquí, la vida es la de la app (testigo persistente), no la intención
	// corta de la entrega: lo mismo que Factory.Open.
	return f.atarCon(session.Context(), session, vault) //nolint:contextcheck // ver arriba.
}

func (f FabricaBoveda) atarCon(life context.Context, session *ApplicationSession, vault *pqvault.Vault) (*RecursosBoveda, error) {
	if session.PrivateStorageScope() != vault.Scope() {
		return nil, ErrPrivateResources
	}
	store, err := vaultfiles.New(vault)
	if err != nil {
		return nil, err
	}
	release, err := session.WorkLease()(life)
	if err != nil {
		return nil, err
	}
	journal, err := f.Diario(life, session.witness)
	release()
	if err != nil {
		return nil, err
	}
	if journal == nil || !journal.Encrypted() {
		return nil, offline.ErrEncryptedStore
	}
	r := &RecursosBoveda{session: session, life: life, Vault: vault, Store: store, Journal: journal}
	if err := r.Revalidate(life); err != nil {
		return nil, err
	}
	return r, nil
}

// driveRetenido dice si el Drive de `vault` se pararía en la fuente retenida
// (drive.Repository.RetainedElsewhere, la misma decisión que Initialize) sin tomar
// posesión de la bóveda ni escribir nada: con un repositorio de un solo uso sobre el
// diario de la bóveda de esta app, que es donde está lo que este dispositivo empezó.
func (f FabricaBoveda) driveRetenido(ctx context.Context, vault *pqvault.Vault, driveURL string) (bool, error) {
	return f.driveRetenidoConEstado(ctx, vault, driveURL, nil)
}

func (f FabricaBoveda) driveRetenidoConEstado(ctx context.Context, vault *pqvault.Vault, driveURL string, inicial *storage.LegacyMigrationState) (bool, error) {
	recursos, err := f.atar(ctx, vault)
	if err != nil {
		return false, err
	}
	repository, err := privateDrive.New(configDriveBovedaConEstado(recursos, driveURL, inicial)) //nolint:contextcheck // Vive lo que la pregunta; Close lo retira.
	if err != nil {
		return false, err
	}
	defer repository.Close()                                //nolint:contextcheck // Retirar el repositorio no depende de la pregunta.
	return repository.RetainedElsewhere(recursos.Context()) //nolint:contextcheck // La vida de la app, como Initialize.
}

func (r *RecursosBoveda) Context() context.Context           { return r.life }
func (r *RecursosBoveda) PrivateStorageScope() storage.Scope { return r.session.PrivateStorageScope() }
func (r *RecursosBoveda) HTTP() api.Session                  { return r.session.HTTP() }
func (r *RecursosBoveda) WorkLease() offline.WorkLease       { return r.session.WorkLease() }
func (r *RecursosBoveda) Register(ctx context.Context, work offline.PrivateWork) (func(), error) {
	return r.session.Register(ctx, work)
}

// Check falla en cuanto la sesión deja de ser la de la app o la bóveda se cierra.
func (r *RecursosBoveda) Check(ctx context.Context) error {
	if err := r.session.Check(ctx); err != nil {
		return err
	}
	if r.Vault.Closed() {
		return pqvault.ErrClosed
	}
	return nil
}

// Revalidate comprueba, con el arrendamiento compartido, que la bóveda sigue
// siendo la de esta cuenta.
func (r *RecursosBoveda) Revalidate(ctx context.Context) error {
	release, err := r.WorkLease()(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := r.Check(ctx); err != nil {
		return err
	}
	binding, err := r.Vault.StorageBindings(ctx)
	if err != nil {
		return err
	}
	if binding.Scope != r.PrivateStorageScope() {
		return ErrPrivateResources
	}
	return r.Check(ctx)
}

// Close cierra la bóveda (borra sus claves de memoria). El diario sigue en disco:
// lo pendiente se reanuda en la siguiente apertura o se descarta al salir.
func (r *RecursosBoveda) Close() {
	if r == nil {
		return
	}
	r.once.Do(r.Vault.Close)
}

// estadosInicialesDrive recuerda, de un solo uso, el LegacyMigrationState recién
// leído por PuertaDriveDeSesion.Retenida para que AbrirDriveBoveda -> Initialize no
// repita GET /api/v1/private-storage/migration sobre la misma bóveda.
var estadosInicialesDrive = struct {
	mu    sync.Mutex
	datos map[*pqvault.Vault]storage.LegacyMigrationState
}{datos: map[*pqvault.Vault]storage.LegacyMigrationState{}}

func recordarEstadoInicialDrive(vault *pqvault.Vault, state storage.LegacyMigrationState) {
	if vault == nil {
		return
	}
	estadosInicialesDrive.mu.Lock()
	defer estadosInicialesDrive.mu.Unlock()
	for v := range estadosInicialesDrive.datos {
		if v.Closed() {
			delete(estadosInicialesDrive.datos, v)
		}
	}
	if len(estadosInicialesDrive.datos) >= 32 {
		clear(estadosInicialesDrive.datos)
	}
	estadosInicialesDrive.datos[vault] = state
}

func tomarEstadoInicialDrive(vault *pqvault.Vault) *storage.LegacyMigrationState {
	if vault == nil {
		return nil
	}
	estadosInicialesDrive.mu.Lock()
	defer estadosInicialesDrive.mu.Unlock()
	state, ok := estadosInicialesDrive.datos[vault]
	if ok {
		delete(estadosInicialesDrive.datos, vault)
		return &state
	}
	return nil
}

// NuevoRepositorioDriveBoveda es el repositorio de Drive de siempre
// (`apps/nucleo/drive`) sobre la bóveda y su diario: el mismo contrato que el de
// Matrix para la pantalla, Photos y PDF. Abre con el recibo de migración de la
// época del servidor (el que deja la web, la importación nativa o la copia desde
// Matrix). Con la fuente en `legacy`, la importa como la web (DirectImport); una
// época que congeló otro solo la reanuda si la empezó este dispositivo o la
// persona eligió volver a la copia del servidor, y si no, ErrNotReady.
func NuevoRepositorioDriveBoveda(recursos *RecursosBoveda, driveURL string) (*PreparedDriveRepository, error) {
	return nuevoRepositorioDriveBovedaConEstado(recursos, driveURL, nil)
}

func nuevoRepositorioDriveBovedaConEstado(recursos *RecursosBoveda, driveURL string, inicial *storage.LegacyMigrationState) (*PreparedDriveRepository, error) {
	if recursos == nil || recursos.PrivateStorageScope().Product != "drive" {
		return nil, ErrPrivateResources
	}
	repository, err := privateDrive.New(configDriveBovedaConEstado(recursos, driveURL, inicial))
	if err != nil {
		return nil, err
	}
	cycle, err := NewRepositoryCycle(recursos, RepositoryConfig[*privateDrive.Repository]{
		Create: func(context.Context) (*privateDrive.Repository, error) { return repository, nil },
	})
	if err != nil {
		repository.Close()
		return nil, err
	}
	return &PreparedDriveRepository{Repository: repository, ciclo: cycle, retireSource: func(context.Context) error {
		recursos.Close()
		return nil
	}}, nil
}

func configDriveBovedaConEstado(recursos *RecursosBoveda, driveURL string, inicial *storage.LegacyMigrationState) privateDrive.Config {
	gateway := api.NewDrive(driveURL, recursos.HTTP(), nil)
	var source privateDrive.Source = gateway
	if inicial != nil {
		copia := *inicial
		source = &fuenteDriveConEstadoInicial{base: gateway, inicial: &copia}
	}
	return privateDrive.Config{
		Context: recursos.Context(), Scope: recursos.PrivateStorageScope(), Crypto: recursos.Store,
		Gateway: gateway, Source: source, Journal: recursos.Journal, WorkLease: recursos.WorkLease(),
		DirectImport: true,
	}
}

// AbrirDriveBoveda junta FabricaBoveda.Abrir y NuevoRepositorioDriveBoveda: lo
// que una app hace con la bóveda que le entrega la puerta. No inicializa: eso
// es Initialize, fuera del hilo de la interfaz.
func AbrirDriveBoveda(ctx context.Context, fabrica FabricaBoveda, driveURL string, vault *pqvault.Vault) (*RecursosBoveda, *PreparedDriveRepository, error) {
	inicial := tomarEstadoInicialDrive(vault)
	recursos, err := fabrica.Abrir(ctx, vault)
	if err != nil {
		return nil, nil, err
	}
	repository, err := nuevoRepositorioDriveBovedaConEstado(recursos, driveURL, inicial) //nolint:contextcheck // El repositorio vive lo que la cuenta (recursos.Context), no esta petición.
	if err != nil {
		recursos.Close()
		return nil, nil, err
	}
	return recursos, repository, nil
}

// PuertaDriveDeSesion es la puerta de la bóveda de Drive de la cuenta actual, con el
// paso de la fuente retenida:
//
//   - Antes de entregar la bóveda mira si la fuente está retenida
//     (fuenteDriveRetenida): la fuente ya no está en `legacy`, la bóveda no tiene el
//     recibo de su época y esa época no es de este dispositivo; o sigue en `legacy`
//     y la bóveda lleva la marca de una copia de Matrix. Entonces enseña la fuente
//     retenida, y su botón
//     la suelta (soltarDriveRetenido): en el servidor, luego lo de Matrix de este
//     dispositivo, y la puerta abre otra vez —vaciando si quedan restos de la copia—
//     para importar desde `legacy`, como la web. Suelta solo la época que enseñó, y el
//     servidor la compara en el mismo paso que suelta (api.SoltarFuentePrivada): si otro
//     dispositivo la cambió entretanto, no suelta nada y vuelve a mirar.
//   - Al vaciar suelta la fuente, como la web: la bóveda nueva importa el Drive del
//     servidor y, con la fuente ya `private` (o una congelación que no cuadra), no
//     tendría de dónde. Suelta la época que había al confirmar EN EL MISMO PASO que
//     vacía lo que se vio de la bóveda (vaciarSoltando, ADR 0091 D17): el servidor
//     compara las dos cosas en una transacción, y o suelta y vacía, o nada.
func PuertaDriveDeSesion(suite *sesion.Suite, translate func(string) string, lista func(context.Context, *pqvault.Vault)) (*PuertaBoveda, error) {
	puerta, err := NuevaPuertaBovedaDeSesion(suite, "drive", translate, lista)
	if err != nil {
		return nil, err
	}
	fabrica, err := NuevaFabricaBoveda(suite, "drive")
	if err != nil {
		return nil, err
	}
	owner := suite.Sesion.SnapshotIdentity()
	session := sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}
	scope := puerta.cfg.Scope
	driveURL := suite.URL("drive")
	servidor := api.NewDrive(driveURL, session, nil)
	misma := func() bool { return suite.Sesion.SnapshotIdentity() == owner }
	soltarEpoca := func(ctx context.Context, epoca string) error {
		return api.SoltarFuentePrivada(ctx, driveURL, session, scope, epoca)
	}
	puerta.cfg.AlVaciar = func(ctx context.Context, _ api.PQVaultExpect, vaciar func(context.Context) error) error {
		InvalidarDriveCompartido(suite.Sesion, owner, driveURL)
		return vaciarSoltando(ctx, servidor, scope, vaciar, suite.Reidentificar, misma)
	}
	// La época que enseñó la fuente retenida: Soltar suelta esa y no otra. Retenida y
	// Soltar corren en goroutines distintas de la puerta.
	var vista struct {
		sync.Mutex
		epoca string
	}
	puerta.cfg.Retenida = func(ctx context.Context, vault *pqvault.Vault) (string, error) {
		modo, epoca, state, err := fuenteDriveRetenidaCon(ctx, servidor, scope, true, vault.InitialCopy(), func(ctx context.Context, st storage.LegacyMigrationState) (bool, error) {
			return fabrica.driveRetenidoConEstado(ctx, vault, driveURL, &st)
		})
		vista.Lock()
		vista.epoca = epoca
		vista.Unlock()
		if err == nil && modo == "" {
			recordarEstadoInicialDrive(vault, state)
		}
		return modo, err
	}
	soltarVista := func(ctx context.Context) error {
		vista.Lock()
		epoca := vista.epoca
		vista.Unlock()
		return soltarFuenteAntesDeVaciar(ctx, func(ctx context.Context) error {
			return soltarEpoca(ctx, epoca)
		}, suite.Reidentificar, misma)
	}
	puerta.cfg.Soltar = func(ctx context.Context) (bool, error) {
		InvalidarDriveCompartido(suite.Sesion, owner, driveURL)
		return soltarDriveRetenido(ctx, soltarVista, func(ctx context.Context) error {
			return olvidarMatrixDeDrive(ctx, func(ctx context.Context) error {
				return suite.DescartarDiarioMatrix(ctx, owner, "drive")
			}, func(ctx context.Context) (int, error) {
				return suite.PendientesPrivadosEn(ctx, owner, "drive", true, privateDrive.VaultMigrationNamespace)
			}, func(ctx context.Context) error {
				return suite.DescartarCopiaMatrixEnBoveda(ctx, owner, "drive", privateDrive.VaultMigrationNamespace)
			})
		}, func(ctx context.Context) (bool, error) {
			return restosEnBoveda(ctx, servidor, scope)
		})
	}
	return puerta, nil
}

// olvidarMatrixDeDrive es el `olvidar` de soltarDriveRetenido: el diario de Matrix de
// Drive, que ya no se enviará, y la copia de Matrix a la bóveda a medias con sus
// subidas (descartarCopia), solo si este dispositivo tiene su plan en algún diario de
// la bóveda (planesDeCopia). Las subidas pendientes de la bóveda comparten espacio de
// nombres (storage.PendingUploadsNamespace) con las de Photos, PDF o un adjunto, y
// descartar la copia las borra todas: sin plan, ninguna es de la copia, y borrarlas
// perdía ficheros que la persona subió y que no son de Matrix. Si no se sabe si hay
// plan, no se borra nada.
func olvidarMatrixDeDrive(ctx context.Context, descartarDiario func(context.Context) error, planesDeCopia func(context.Context) (int, error), descartarCopia func(context.Context) error) error {
	if err := descartarDiario(ctx); err != nil {
		return err
	}
	planes, err := planesDeCopia(ctx)
	if err != nil || planes == 0 {
		return err
	}
	return descartarCopia(ctx)
}

// estadoDrive es lo que fuenteDriveRetenida, vaciarSoltando y restosEnBoveda
// preguntan al servidor, sin clave (api.Drive).
type estadoDrive interface {
	PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error)
	PQVaultKeys(context.Context, storage.Scope) (api.PQVaultState, error)
}

// fuenteDriveRetenida devuelve el modo de la fuente de Drive si está retenida, con la
// época que enseña ("" en `legacy`), o "":
//
//   - con la fuente congelada o privada, lo que diga `retenidaEnBoveda`
//     (driveRetenido): la misma decisión que Initialize, que se pararía en
//     «foreign_epoch». Una marca de copia de Matrix ya cuenta ahí (con ella no se
//     adopta una importación a medias), pero no gana a un recibo: si la bóveda tiene
//     el de la época, su Drive está completo —la copia llegó al recibo y se cortó
//     antes de quitar la marca— y es el que vale. Soltar lo vaciaría, y lo escrito
//     en él después, también desde la web, se perdería.
//   - con la fuente en `legacy`, solo con la marca de una copia de Matrix: lo que
//     haya en la bóveda es de esa copia, que ya no terminará nadie (las apps no usan
//     Matrix), y soltar la vacía antes de importar. Sin marca, la bóveda la importa
//     como la web.
//
// `building` no llega aquí: el servidor nunca lo confirma y Validate lo rechaza, así
// que es un fallo más de la puerta, con «Reintentar».
func fuenteDriveRetenida(ctx context.Context, servidor estadoDrive, scope storage.Scope, retenidaEnBoveda func(context.Context) (bool, error)) (modo, epoca string, err error) {
	modo, epoca, _, err = fuenteDriveRetenidaCon(ctx, servidor, scope, false, nil, func(ctx context.Context, _ storage.LegacyMigrationState) (bool, error) {
		return retenidaEnBoveda(ctx)
	})
	return modo, epoca, err
}

func fuenteDriveRetenidaCon(
	ctx context.Context,
	servidor estadoDrive,
	scope storage.Scope,
	usarCopiaInicial bool,
	copiaInicial *api.PQVaultCopy,
	retenidaEnBoveda func(context.Context, storage.LegacyMigrationState) (bool, error),
) (modo, epoca string, state storage.LegacyMigrationState, err error) {
	state, err = servidor.PrivateStorageState(ctx, scope)
	if err != nil {
		return "", "", storage.LegacyMigrationState{}, err
	}
	if state.Validate(scope) != nil {
		return "", "", storage.LegacyMigrationState{}, privateDrive.ErrSource
	}
	if state.Mode != FuenteLegacy {
		retenida, err := retenidaEnBoveda(ctx, state)
		if err != nil || !retenida {
			return "", "", state, err
		}
		return state.Mode, state.Epoch, state, nil
	}
	var copyMarker *api.PQVaultCopy
	if usarCopiaInicial {
		copyMarker = copiaInicial
	} else {
		llaves, err := servidor.PQVaultKeys(ctx, scope)
		if err != nil {
			return "", "", storage.LegacyMigrationState{}, err
		}
		copyMarker = llaves.Copy
	}
	if copyMarker != nil && copyMarker.Kind == api.PQVaultCopyKind {
		return state.Mode, "", state, nil
	}
	return "", "", state, nil
}

// soltarDriveRetenido es la salida de la fuente retenida de Drive, en este orden:
//
//  1. soltar la fuente en el servidor (`soltar`, que reidentifica si hace falta);
//  2. solo si salió, `olvidar` lo de Matrix de este dispositivo: el diario de Matrix
//     de Drive y la copia de Matrix a la bóveda a medias, que ya no se terminarán;
//  3. decir si la bóveda guarda `restos` (una copia a medias o su marca) que hay que
//     vaciar antes de importar.
//
// Si soltar falla, no se descarta nada. Si la app se cierra entre medias, al volver
// la fuente ya está en `legacy`: lo de Matrix que quede ni cuenta ni bloquea
// (sesion.ProductoConMatrix) y se borra al salir, y los restos de la bóveda vuelven a
// enseñar la fuente retenida si llevan marca, o hacen que la importación no cuadre y
// quien monta la puerta ofrezca vaciar.
func soltarDriveRetenido(ctx context.Context, soltar, olvidar func(context.Context) error, restos func(context.Context) (bool, error)) (bool, error) {
	if err := soltar(ctx); err != nil {
		return false, err
	}
	if err := olvidar(ctx); err != nil {
		return false, err
	}
	return restos(ctx)
}

// vaciarSoltando es el AlVaciar del Drive: vacía la bóveda y, con la fuente fuera de
// `legacy`, la suelta en esa misma petición (api.WithPQVaultRelease), para que la
// bóveda nueva tenga de dónde importar (ADR 0091, D17).
//
//   - La época es la que lee al empezar, y es la que se pide también al volver de
//     identificarse otra vez. Antes se leía en cada intento y, tras identificarse
//     (minutos) o tras api.ErrFuenteCambiada, se soltaba la de ese momento, que podía
//     haber empezado otro dispositivo y en la que ya escribía.
//   - Lo que se vacía es lo que se vio al confirmar (`vaciar` lleva su Expect), y el
//     servidor compara eso y la época en una sola transacción. Antes se soltaba primero
//     y se vaciaba después: si otro dispositivo escribía en la bóveda entre medias, el
//     vaciado se negaba y la fuente quedaba suelta con la bóveda llena. Ahora, con la
//     bóveda cambiada (pqvault.ErrChanged) o la fuente en otra época
//     (api.ErrFuenteCambiada), no se toca ninguna de las dos.
//
// Con la fuente ya en `legacy` no hay nada que soltar: solo se vacía.
func vaciarSoltando(ctx context.Context, servidor estadoDrive, scope storage.Scope, vaciar, reidentificar func(context.Context) error, misma func() bool) error {
	state, err := servidor.PrivateStorageState(ctx, scope)
	if err != nil {
		return err
	}
	if state.Validate(scope) != nil {
		return privateDrive.ErrSource
	}
	if state.Mode == FuenteLegacy {
		return vaciar(ctx)
	}
	epoca := state.Epoch
	return soltarFuenteAntesDeVaciar(ctx, func(ctx context.Context) error {
		return vaciar(api.WithPQVaultRelease(ctx, epoca))
	}, reidentificar, misma)
}

// restosEnBoveda: ¿la bóveda lleva una marca de copia o guarda algún registro? Tras
// soltar, la importación desde `legacy` solo empieza en una bóveda vacía.
func restosEnBoveda(ctx context.Context, servidor pqvault.Server, scope storage.Scope) (bool, error) {
	llaves, err := servidor.PQVaultKeys(ctx, scope)
	if err != nil {
		return false, err
	}
	if llaves.Copy != nil {
		return true, nil
	}
	return pqvault.HasRecords(ctx, servidor, scope)
}

// soltarFuenteAntesDeVaciar suelta la fuente con `soltar`, que lleva ya la época que
// se vio (a secas, o con el vaciado: vaciarSoltando). Si el servicio pide
// identificarse otra vez, abre Sytue ID (prompt=login, max_age=0) y repite una vez
// para la MISMA cuenta, con esa misma época. Si la fuente ya está en otra
// (api.ErrFuenteCambiada), no repite: soltar la de ahora perdería lo escrito en ella
// sin que nadie lo haya visto, y quien llama vuelve a mirar. Si una fusión tiene
// cerrada la organización (api.ErrFusionEnCurso), tampoco: no se soltó ni se vació
// nada, la fusión puede durar y repetir es otro clic de la persona; quien lo enseña
// dice vault.releaseMerging.
func soltarFuenteAntesDeVaciar(ctx context.Context, soltar, reidentificar func(context.Context) error, misma func() bool) error {
	err := soltar(ctx)
	if errors.Is(err, api.ErrReautenticacion) && reidentificar != nil {
		if errEntrar := reidentificar(ctx); errEntrar != nil {
			return errEntrar
		}
		if !misma() {
			return auth.ErrAuthorizationChanged
		}
		err = soltar(ctx)
	}
	return err
}

// ErrSinBoveda indica que la bóveda todavía no existe (o la fuente de Drive sigue en
// `legacy`): una apertura de solo lectura nunca la crea ni importa nada.
var ErrSinBoveda = errors.New("cifrado: la bóveda no existe todavía")

// ErrBovedaSoloLectura impide cualquier escritura en la bóveda, en la fuente del
// servidor o en el diario cuando se abre solo para leer (ADR 0078, actividad de
// «Mi unidad» en One).
var ErrBovedaSoloLectura = errors.New("cifrado: bóveda abierta solo para leer")

// DriveSoloLectura es el repositorio de Drive abierto únicamente para leer una bóveda
// que ya existe y tiene el recibo de la migración. Close cierra el repositorio y borra
// de memoria las claves de la bóveda (o suelta el préstamo si reutiliza el pool compartido).
type DriveSoloLectura struct {
	Vault      *pqvault.Vault
	Repository *privateDrive.Repository
	Scope      storage.Scope
	cerrar     func()
	once       sync.Once
}

// Close cierra el repositorio y borra de memoria las claves de la bóveda. Idempotente.
func (d *DriveSoloLectura) Close() {
	if d == nil {
		return
	}
	d.once.Do(func() {
		if d.cerrar != nil {
			d.cerrar()
			return
		}
		if d.Repository != nil {
			d.Repository.Close()
		}
		if d.Vault != nil {
			d.Vault.Close()
		}
	})
}

// ConfigDriveSoloLectura reúne las piezas para abrir en solo lectura un Drive ya
// migrado a la bóveda. Server y Source, si se omiten, toman Gateway.
type ConfigDriveSoloLectura struct {
	// Context es la vida del repositorio mientras siga montado; nil usa context.Background().
	Context   context.Context
	Scope     storage.Scope
	Gateway   *api.Drive
	Server    pqvault.Server
	Source    privateDrive.Source
	UnlockKey []byte
	// Espejo es la carpeta donde se recuerda lo ya descifrado (pqvault.Config.Espejo).
	Espejo string
}

// AbrirBovedaExistenteSoloLectura abre una bóveda que YA existe, sin crearla nunca, sin
// reiniciarla aunque esté vacía y la clave no abra, sin añadir ni registrar clave de
// firma y sin aceptar escrituras posteriores. Si la bóveda no existe, devuelve
// ErrSinBoveda.
func AbrirBovedaExistenteSoloLectura(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
	if cfg.Server == nil || !cfg.Scope.Valid() {
		return nil, pqvault.ErrIdentity
	}
	if len(cfg.UnlockKey) != recoverywrap.UnlockKeyLen {
		return nil, pqvault.ErrSignin
	}
	estado, err := cfg.Server.PQVaultKeys(ctx, cfg.Scope)
	if err != nil {
		return nil, err
	}
	if estado.VaultID == "" || len(estado.Keys) == 0 {
		return nil, ErrSinBoveda
	}
	cfg.Server = &servidorBovedaSoloLectura{base: cfg.Server, inicial: &estado}
	cfg.Registry = nil
	cfg.Expect = nil
	cfg.Handover = false
	vault, err := pqvault.Open(ctx, cfg)
	if errors.Is(err, ErrBovedaSoloLectura) {
		return nil, pqvault.ErrWrong
	}
	return vault, err
}

// AbrirDriveSoloLectura abre el Drive de una bóveda existente únicamente para leer
// (actividad reciente de «Mi unidad» en One): nunca crea ni vacía la bóveda, nunca
// congela ni importa una fuente `legacy`, nunca toca el diario de subidas del
// dispositivo y falla con ErrSinBoveda o privateDrive.ErrNotReady si Drive aún no
// está listo en la bóveda.
func AbrirDriveSoloLectura(ctx context.Context, cfg ConfigDriveSoloLectura) (*DriveSoloLectura, error) {
	if !cfg.Scope.Valid() || cfg.Scope.Product != "drive" {
		return nil, ErrPrivateResources
	}
	if cfg.Server == nil {
		cfg.Server = cfg.Gateway
	}
	if cfg.Source == nil {
		cfg.Source = cfg.Gateway
	}
	if cfg.Gateway == nil || cfg.Server == nil || cfg.Source == nil {
		return nil, ErrPrivateResources
	}
	if len(cfg.UnlockKey) != recoverywrap.UnlockKeyLen {
		return nil, pqvault.ErrSignin
	}
	state, err := cfg.Source.PrivateStorageState(ctx, cfg.Scope)
	if err != nil {
		return nil, err
	}
	if state.Validate(cfg.Scope) != nil {
		return nil, privateDrive.ErrSource
	}
	if state.Mode == FuenteLegacy {
		return nil, ErrSinBoveda
	}
	vault, err := AbrirBovedaExistenteSoloLectura(ctx, pqvault.Config{
		Scope:     cfg.Scope,
		Server:    cfg.Server,
		UnlockKey: cfg.UnlockKey,
		Espejo:    cfg.Espejo,
	})
	if err != nil {
		return nil, err
	}
	store, err := vaultfiles.New(vault)
	if err != nil {
		vault.Close()
		return nil, err
	}
	life := cfg.Context
	if life == nil {
		life = context.Background()
	}
	dueno := cfg.Scope.Tenant + "\x00" + cfg.Scope.Subject + "\x00" + cfg.Scope.Product
	journal, err := offline.OpenSealedPort(life, dueno, nuevoPuertoDiarioSoloLectura()) //nolint:contextcheck // life es el contexto de vida del repositorio montado, no el de la llamada de apertura
	if err != nil {
		vault.Close()
		return nil, err
	}
	repo, err := privateDrive.New(privateDrive.Config{ //nolint:contextcheck // life es el contexto de vida del repositorio montado, no el de la llamada de apertura
		Context:      life,
		Scope:        cfg.Scope,
		Crypto:       store,
		Gateway:      cfg.Gateway,
		Source:       &fuenteDriveSoloLectura{base: cfg.Source, inicial: &state},
		Journal:      journal,
		DirectImport: false,
	})
	if err != nil {
		vault.Close()
		return nil, err
	}
	if err := repo.Initialize(ctx); err != nil {
		repo.Close() //nolint:contextcheck // Close cierra el repositorio con su propio ciclo de vida
		vault.Close()
		return nil, err
	}
	return &DriveSoloLectura{Vault: vault, Repository: repo, Scope: cfg.Scope}, nil
}

// AbrirDriveSoloLecturaDeSesion abre en solo lectura la bóveda de Drive existente de la
// cuenta actual de `suite` con la clave de desbloqueo ya presente en el dispositivo.
// Si no hay sesión, organización, clave o bóveda lista, devuelve error sin abrir el
// navegador ni crear ni importar nada.
func AbrirDriveSoloLecturaDeSesion(ctx context.Context, suite *sesion.Suite) (*DriveSoloLectura, error) {
	if suite.SinSesion() {
		return nil, ErrPrivateResources
	}
	owner := suite.Sesion.SnapshotIdentity()
	if owner.Subject == "" || owner.Organization == "" {
		return nil, auth.ErrAuthorizationChanged
	}
	driveURL := suite.URL("drive")
	if prestamo, ok := TomarDriveCompartido(suite, owner, driveURL); ok { //nolint:contextcheck // Comprueba la vida compartida del pool.
		return &DriveSoloLectura{
			Vault:      prestamo.entrada.recursos.Vault,
			Repository: prestamo.DriveRepository(),
			Scope:      prestamo.PrivateStorageScope(),
			cerrar:     prestamo.Close,
		}, nil
	}
	clave, _ := suite.Sesion.Desbloqueo()
	defer clear(clave)
	if len(clave) != recoverywrap.UnlockKeyLen {
		return nil, pqvault.ErrSignin
	}
	session := sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}
	gateway := api.NewDrive(driveURL, session, nil)
	scope := storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: "drive"}
	intentCtx := suite.Sesion.WithAuthorizationIntent(ctx)
	if auth.RequestAuthorizationIntent(intentCtx).Identity() != owner {
		return nil, auth.ErrAuthorizationChanged
	}
	return AbrirDriveSoloLectura(intentCtx, ConfigDriveSoloLectura{
		Context:   ctx,
		Scope:     scope,
		Gateway:   gateway,
		UnlockKey: clave,
		Espejo:    sesion.DirectorioEspejoBoveda(),
	})
}

type servidorBovedaSoloLectura struct {
	base    pqvault.Server
	mu      sync.Mutex
	inicial *api.PQVaultState
}

func (s *servidorBovedaSoloLectura) PQVaultKeys(ctx context.Context, scope storage.Scope) (api.PQVaultState, error) {
	s.mu.Lock()
	if s.inicial != nil {
		estado := *s.inicial
		s.inicial = nil
		s.mu.Unlock()
		return estado, nil
	}
	s.mu.Unlock()
	return s.base.PQVaultKeys(ctx, scope)
}

func (s *servidorBovedaSoloLectura) PutPQVaultKey(context.Context, storage.Scope, recoverywrap.PQVaultWrapper, bool, *api.PQVaultExpect) (api.PQVaultState, error) {
	return api.PQVaultState{}, ErrBovedaSoloLectura
}

func (s *servidorBovedaSoloLectura) AppendPQVaultRecord(context.Context, storage.Scope, string, string, json.RawMessage) (api.PQVaultRecord, error) {
	return api.PQVaultRecord{}, ErrBovedaSoloLectura
}

func (s *servidorBovedaSoloLectura) PQVaultRecord(ctx context.Context, scope storage.Scope, vaultID, eventID string) (api.PQVaultRecord, error) {
	return s.base.PQVaultRecord(ctx, scope, vaultID, eventID)
}

func (s *servidorBovedaSoloLectura) PQVaultRecords(ctx context.Context, scope storage.Scope, vaultID, after string, limit int) (api.PQVaultRecordPage, error) {
	return s.base.PQVaultRecords(ctx, scope, vaultID, after, limit)
}

func (s *servidorBovedaSoloLectura) PQVaultRecordsRange(ctx context.Context, scope storage.Scope, vaultID, after string, minSeq int64, limit int) (api.PQVaultRecordPage, error) {
	if ranged, ok := s.base.(interface {
		PQVaultRecordsRange(context.Context, storage.Scope, string, string, int64, int) (api.PQVaultRecordPage, error)
	}); ok {
		return ranged.PQVaultRecordsRange(ctx, scope, vaultID, after, minSeq, limit)
	}
	return s.base.PQVaultRecords(ctx, scope, vaultID, after, limit)
}

// FindPQVaultRecord busca por transacción: leer un secreto con nombre (la clave de un
// cuaderno) es leer.
func (s *servidorBovedaSoloLectura) FindPQVaultRecord(ctx context.Context, scope storage.Scope, vaultID, transaction string) (api.PQVaultRecord, bool, error) {
	finder, ok := s.base.(pqvault.RecordFinder)
	if !ok {
		return api.PQVaultRecord{}, false, pqvault.ErrNoFinder
	}
	return finder.FindPQVaultRecord(ctx, scope, vaultID, transaction)
}

func (s *servidorBovedaSoloLectura) ErasePQVault(context.Context, storage.Scope, api.PQVaultErase) (api.PQVaultErased, error) {
	return api.PQVaultErased{}, ErrBovedaSoloLectura
}

type fuenteDriveConEstadoInicial struct {
	base    privateDrive.Source
	mu      sync.Mutex
	inicial *storage.LegacyMigrationState
}

func (f *fuenteDriveConEstadoInicial) PrivateStorageState(ctx context.Context, scope storage.Scope) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	if f.inicial != nil {
		estado := *f.inicial
		f.inicial = nil
		f.mu.Unlock()
		return estado, nil
	}
	f.mu.Unlock()
	return f.base.PrivateStorageState(ctx, scope)
}

func (f *fuenteDriveConEstadoInicial) BeginPrivateStorageMigration(ctx context.Context, scope storage.Scope, epoch string) (storage.LegacyMigrationState, error) {
	return f.base.BeginPrivateStorageMigration(ctx, scope, epoch)
}

func (f *fuenteDriveConEstadoInicial) PrivateStorageSourcePage(ctx context.Context, scope storage.Scope, epoch string, cursor storage.LegacySourceCursor) (storage.LegacySourcePage, error) {
	return f.base.PrivateStorageSourcePage(ctx, scope, epoch, cursor)
}

func (f *fuenteDriveConEstadoInicial) OpenPrivateStorageSource(ctx context.Context, scope storage.Scope, epoch, kind, id string, size int64) (io.ReadCloser, error) {
	return f.base.OpenPrivateStorageSource(ctx, scope, epoch, kind, id, size)
}

type fuenteDriveSoloLectura struct {
	base    privateDrive.Source
	mu      sync.Mutex
	inicial *storage.LegacyMigrationState
}

func (f *fuenteDriveSoloLectura) PrivateStorageState(ctx context.Context, scope storage.Scope) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	if f.inicial != nil {
		estado := *f.inicial
		f.inicial = nil
		f.mu.Unlock()
		return estado, nil
	}
	f.mu.Unlock()
	return f.base.PrivateStorageState(ctx, scope)
}

func (f *fuenteDriveSoloLectura) BeginPrivateStorageMigration(context.Context, storage.Scope, string) (storage.LegacyMigrationState, error) {
	return storage.LegacyMigrationState{}, ErrBovedaSoloLectura
}

func (f *fuenteDriveSoloLectura) PrivateStorageSourcePage(context.Context, storage.Scope, string, storage.LegacySourceCursor) (storage.LegacySourcePage, error) {
	return storage.LegacySourcePage{}, ErrBovedaSoloLectura
}

func (f *fuenteDriveSoloLectura) OpenPrivateStorageSource(context.Context, storage.Scope, string, string, string, int64) (io.ReadCloser, error) {
	return nil, ErrBovedaSoloLectura
}

type puertoDiarioSoloLectura struct {
	sem chan struct{}
}

func nuevoPuertoDiarioSoloLectura() *puertoDiarioSoloLectura {
	p := &puertoDiarioSoloLectura{sem: make(chan struct{}, 1)}
	p.sem <- struct{}{}
	return p
}

func (p *puertoDiarioSoloLectura) Read(ctx context.Context, _ string) ([]byte, bool, error) {
	return nil, false, ctx.Err()
}

func (p *puertoDiarioSoloLectura) Write(context.Context, string, []byte) error {
	return ErrBovedaSoloLectura
}

func (p *puertoDiarioSoloLectura) Delete(context.Context, string) error {
	return ErrBovedaSoloLectura
}

func (p *puertoDiarioSoloLectura) Keys(ctx context.Context, _, _ string, _ int) ([]string, string, error) {
	return nil, "", ctx.Err()
}

func (p *puertoDiarioSoloLectura) Lock(ctx context.Context, _ string) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.sem:
		var once sync.Once
		return func() { once.Do(func() { p.sem <- struct{}{} }) }, nil
	}
}

func (p *puertoDiarioSoloLectura) Revalidate(ctx context.Context) error { return ctx.Err() }
