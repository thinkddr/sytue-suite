// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// Pool compartido de la bóveda de Drive en el proceso (ADR 0095).
//
// En Sytue One (`apps/fyne/conjunto`), Drive, Photos, CertiPDF, Docus, Calcus, Diapos
// y Mail comparten el mismo proceso y el mismo `*auth.Session`. Antes, cada sección
// abría su propia `PuertaBoveda`, descargaba claves y registros, descifraba el espejo
// completo y abría su propio diario SQLite para el mismo Drive de la misma cuenta.
//
// Ahora existe una única entrada compartida por `(session, owner, driveURL)`:
//
//   - La primera sección que abre Drive crea e inicializa una sola pareja
//     `(*RecursosBoveda, *PreparedDriveRepository)` con una vida independiente de esa
//     sección.
//   - Las aperturas concurrentes para la misma clave se agrupan (singleflight) en una
//     sola apertura real; las bóvedas sobrantes se cierran de inmediato.
//   - Cada sección recibe un `*PrestamoDriveCompartido` (referencia contada): cerrar
//     una sección solo suelta su préstamo y NUNCA cierra la bóveda mientras otra
//     sección siga usándola. Al soltar el último préstamo se cierra todo y se borran
//     las claves de memoria.
//   - Al salir o cambiar de cuenta (`suite.AlCambiar`) o al vaciar la bóveda
//     (`InvalidarDriveCompartido`), la entrada se expulsa del pool, se cancela su vida
//     y sus claves se borran de memoria en el acto, sin bloquear el hilo de la interfaz.

import (
	"context"
	"sync"
	"sync/atomic"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// claveDriveCompartido identifica de forma inequívoca el Drive cifrado de una cuenta
// dentro de una sesión del proceso.
type claveDriveCompartido struct {
	session  *auth.Session
	owner    auth.IdentitySnapshot
	driveURL string
}

// PrestamoDriveCompartido es un préstamo sobre el Drive de la bóveda compartido del
// proceso. Implementa `Cuenta`, `repositorioBoveda` y la interfaz `repositorioPrivado`
// de `secciones/drive`.
//
// Close suelta únicamente este préstamo; la bóveda y el repositorio subyacentes solo
// se cierran cuando se suelta el último préstamo, al salir o cambiar de cuenta, o al
// llamar a `InvalidarDriveCompartido`.
type PrestamoDriveCompartido struct {
	*privateDrive.Repository
	entrada *entradaDriveCompartida
	once    sync.Once
	cerrado atomic.Bool
}

var (
	_ Cuenta            = (*PrestamoDriveCompartido)(nil)
	_ repositorioBoveda = (*PrestamoDriveCompartido)(nil)
)

func (p *PrestamoDriveCompartido) Context() context.Context {
	return p.entrada.recursos.Context()
}

func (p *PrestamoDriveCompartido) PrivateStorageScope() storage.Scope {
	return p.entrada.recursos.PrivateStorageScope()
}

func (p *PrestamoDriveCompartido) HTTP() api.Session {
	return p.entrada.recursos.HTTP()
}

// Check falla en cuanto este préstamo se suelta, la bóveda se cierra o la sesión cambia
// de cuenta.
func (p *PrestamoDriveCompartido) Check(ctx context.Context) error {
	if p == nil || p.cerrado.Load() {
		return pqvault.ErrClosed
	}
	return p.entrada.recursos.Check(ctx)
}

// Initialize no vuelve a recorrer ni descifrar los registros: el repositorio compartido
// ya se inicializó una sola vez al entrar en el pool. Solo comprueba que el préstamo y
// la cuenta siguen vigentes.
func (p *PrestamoDriveCompartido) Initialize(ctx context.Context) error {
	return p.Check(ctx)
}

// DriveRepository devuelve el repositorio compartido que envuelve este préstamo.
func (p *PrestamoDriveCompartido) DriveRepository() *privateDrive.Repository {
	if p == nil {
		return nil
	}
	return p.Repository
}

// Close suelta este préstamo de forma idempotente.
func (p *PrestamoDriveCompartido) Close() {
	if p == nil {
		return
	}
	p.once.Do(func() {
		p.cerrado.Store(true)
		p.entrada.soltar()
	})
}

// entradaDriveCompartida es la sesión viva de Drive compartido en el pool.
type entradaDriveCompartida struct {
	almacen  *almacenDriveCompartido
	clave    claveDriveCompartido
	stop     context.CancelFunc
	recursos *RecursosBoveda
	repo     *PreparedDriveRepository

	refs       int
	invalidada bool

	cerrarClavesOnce sync.Once
	cerrarRepoOnce   sync.Once
}

func (e *entradaDriveCompartida) nuevoPrestamo() *PrestamoDriveCompartido {
	var repo *privateDrive.Repository
	if e.repo != nil {
		repo = e.repo.Repository
	}
	return &PrestamoDriveCompartido{Repository: repo, entrada: e}
}

func (e *entradaDriveCompartida) soltar() {
	e.almacen.mu.Lock()
	e.refs--
	cerrar := e.refs <= 0
	if cerrar {
		if e.almacen.entradas[e.clave] == e {
			delete(e.almacen.entradas, e.clave)
		}
		e.invalidada = true
	}
	e.almacen.mu.Unlock()
	if cerrar {
		e.cerrarSync()
	}
}

// cerrarClaves cancela la vida compartida y borra de memoria las claves de la bóveda
// al instante, sin esperar al drenado del diario. Seguro en el hilo de la interfaz.
func (e *entradaDriveCompartida) cerrarClaves() {
	e.cerrarClavesOnce.Do(func() {
		if e.stop != nil {
			e.stop()
		}
		if e.recursos != nil {
			e.recursos.Close()
		}
	})
}

func (e *entradaDriveCompartida) cerrarSync() {
	e.cerrarClaves()
	e.cerrarRepoOnce.Do(func() {
		if e.repo != nil {
			e.repo.Close()
		}
	})
}

func (e *entradaDriveCompartida) cerrarAsync() {
	e.cerrarClaves()
	if e.repo != nil {
		go e.cerrarRepoOnce.Do(func() {
			e.repo.Close()
		})
	}
}

// vueloDriveCompartido agrupa aperturas concurrentes (singleflight) para la misma clave.
type vueloDriveCompartido struct {
	done      chan struct{}
	cancelar  context.CancelFunc
	esperando int
	entrada   *entradaDriveCompartida
	err       error
}

// almacenDriveCompartido guarda las sesiones compartidas de Drive del proceso.
type almacenDriveCompartido struct {
	mu        sync.Mutex
	entradas  map[claveDriveCompartido]*entradaDriveCompartida
	enCurso   map[claveDriveCompartido]*vueloDriveCompartido
	vigiladas map[*auth.Session]struct{}
}

func nuevoAlmacenDriveCompartido() *almacenDriveCompartido {
	return &almacenDriveCompartido{
		entradas:  make(map[claveDriveCompartido]*entradaDriveCompartida),
		enCurso:   make(map[claveDriveCompartido]*vueloDriveCompartido),
		vigiladas: make(map[*auth.Session]struct{}),
	}
}

var driveCompartido = nuevoAlmacenDriveCompartido()

// vigilarSuite apunta una sola vez por `*auth.Session` el cierre automático al salir o
// cambiar de cuenta.
func (a *almacenDriveCompartido) vigilarSuite(suite *sesion.Suite) {
	if suite.SinSesion() {
		return
	}
	session := suite.Sesion
	a.mu.Lock()
	if _, ya := a.vigiladas[session]; ya {
		a.mu.Unlock()
		return
	}
	a.vigiladas[session] = struct{}{}
	a.mu.Unlock()
	suite.AlCambiar(func(e sesion.Estado) {
		actual := session.SnapshotIdentity()
		a.invalidarSesion(session, e, actual)
	})
}

func (a *almacenDriveCompartido) invalidarSesion(session *auth.Session, e sesion.Estado, actual auth.IdentitySnapshot) {
	var aCerrar []*entradaDriveCompartida
	var aCancelar []context.CancelFunc
	a.mu.Lock()
	//nolint:contextcheck // La entrada comparte su propia vida de pool, independiente de cada sección.
	vigente := func(e *entradaDriveCompartida) bool {
		return e != nil && !e.invalidada && e.recursos.Check(e.recursos.Context()) == nil
	}
	for clave, entrada := range a.entradas {
		if clave.session != session {
			continue
		}
		if !e.Dentro() || e.Sujeto != clave.owner.Subject || actual != clave.owner || !vigente(entrada) {
			delete(a.entradas, clave)
			entrada.invalidada = true
			aCerrar = append(aCerrar, entrada)
		}
	}
	for clave, vuelo := range a.enCurso {
		if clave.session != session {
			continue
		}
		if !e.Dentro() || e.Sujeto != clave.owner.Subject || actual != clave.owner {
			delete(a.enCurso, clave)
			if vuelo.cancelar != nil {
				aCancelar = append(aCancelar, vuelo.cancelar)
			}
		}
	}
	a.mu.Unlock()
	for _, cancelar := range aCancelar {
		cancelar()
	}
	for _, entrada := range aCerrar {
		entrada.cerrarAsync()
	}
}

// tomar devuelve un préstamo sobre una entrada ya abierta y vigente, sin bloquear.
func (a *almacenDriveCompartido) tomar(clave claveDriveCompartido) (*PrestamoDriveCompartido, bool) {
	if clave.session == nil || clave.owner.Subject == "" || clave.owner.Organization == "" || clave.driveURL == "" {
		return nil, false
	}
	var caducada *entradaDriveCompartida
	a.mu.Lock()
	entrada, ok := a.entradas[clave]
	if ok {
		if entrada.invalidada || entrada.recursos.Check(entrada.recursos.Context()) != nil {
			delete(a.entradas, clave)
			entrada.invalidada = true
			caducada = entrada
			ok = false
		} else {
			entrada.refs++
		}
	}
	a.mu.Unlock()
	if caducada != nil {
		caducada.cerrarAsync()
	}
	if !ok {
		return nil, false
	}
	return entrada.nuevoPrestamo(), true
}

// enCursoPara dice si hay una apertura en vuelo para `clave`.
func (a *almacenDriveCompartido) enCursoPara(clave claveDriveCompartido) bool {
	if clave.session == nil || clave.owner.Subject == "" || clave.owner.Organization == "" || clave.driveURL == "" {
		return false
	}
	a.mu.Lock()
	_, ok := a.enCurso[clave]
	a.mu.Unlock()
	return ok
}

// esperar toma una entrada ya lista o espera a un vuelo ya en curso; si no hay ni lo
// uno ni lo otro (o el vuelo falla), devuelve (nil, false).
func (a *almacenDriveCompartido) esperar(ctx context.Context, clave claveDriveCompartido) (*PrestamoDriveCompartido, bool) {
	if p, ok := a.tomar(clave); ok { //nolint:contextcheck // tomar comprueba la vida del pool, independiente de ctx.
		return p, true
	}
	a.mu.Lock()
	vuelo := a.enCurso[clave]
	if vuelo == nil {
		a.mu.Unlock()
		return nil, false
	}
	vuelo.esperando++
	a.mu.Unlock()
	p, err := a.esperarVuelo(ctx, clave, vuelo)
	if err != nil || p == nil {
		return nil, false
	}
	return p, true
}

// abrirOCompartir devuelve un préstamo sobre la entrada compartida de `clave`:
// reutiliza la ya abierta, se suma a un vuelo en curso (singleflight) o ejecuta
// `abrir(poolLife)` como líder. `soltarSobrante`, si se pasa, cierra los recursos del
// llamante cuando este no fue líder (p. ej. un `*pqvault.Vault` ya abierto por otra
// puerta).
func (a *almacenDriveCompartido) abrirOCompartir(
	ctx context.Context,
	clave claveDriveCompartido,
	abrir func(poolLife context.Context) (*RecursosBoveda, *PreparedDriveRepository, error),
	soltarSobrante func(),
) (*PrestamoDriveCompartido, error) {
	if clave.session == nil || clave.owner.Subject == "" || clave.owner.Organization == "" || clave.driveURL == "" || abrir == nil {
		if soltarSobrante != nil {
			soltarSobrante()
		}
		return nil, ErrPrivateResources
	}
	if err := ctx.Err(); err != nil {
		if soltarSobrante != nil {
			soltarSobrante()
		}
		return nil, err
	}

	var caducada *entradaDriveCompartida
	a.mu.Lock()
	if entrada, ok := a.entradas[clave]; ok {
		if !entrada.invalidada && entrada.recursos.Check(entrada.recursos.Context()) == nil { //nolint:contextcheck // Comprueba la vida compartida del pool.
			entrada.refs++
			a.mu.Unlock()
			if soltarSobrante != nil {
				soltarSobrante()
			}
			return entrada.nuevoPrestamo(), nil
		}
		delete(a.entradas, clave)
		entrada.invalidada = true
		caducada = entrada
	}
	vuelo := a.enCurso[clave]
	lider := vuelo == nil
	var poolLife context.Context
	var poolStop context.CancelFunc
	if lider {
		// La vida compartida no cuelga del contexto de una sección concreta: cerrar una
		// sección nunca debe cancelar el repositorio que siguen usando las demás.
		poolLife, poolStop = context.WithCancel(context.Background()) //nolint:gosec // G118: entrada.cerrarClaves o el cierre del vuelo llaman a poolStop.
		vuelo = &vueloDriveCompartido{done: make(chan struct{}), cancelar: poolStop}
		a.enCurso[clave] = vuelo
	}
	vuelo.esperando++
	a.mu.Unlock()

	if caducada != nil {
		caducada.cerrarAsync()
	}
	if !lider {
		if soltarSobrante != nil {
			soltarSobrante()
		}
		return a.esperarVuelo(ctx, clave, vuelo)
	}

	go a.ejecutarVuelo(poolLife, clave, vuelo, poolStop, abrir) //nolint:contextcheck // La vida compartida del pool sobrevive al contexto de esta sección.
	return a.esperarVuelo(ctx, clave, vuelo)
}

func (a *almacenDriveCompartido) ejecutarVuelo(
	poolLife context.Context,
	clave claveDriveCompartido,
	vuelo *vueloDriveCompartido,
	poolStop context.CancelFunc,
	abrir func(poolLife context.Context) (*RecursosBoveda, *PreparedDriveRepository, error),
) {
	recursos, repo, err := abrir(poolLife)
	var aCerrar []*entradaDriveCompartida

	a.mu.Lock()
	vigente := a.enCurso[clave] == vuelo
	if vigente {
		delete(a.enCurso, clave)
	}
	if err == nil && (!vigente || vuelo.esperando <= 0 || recursos == nil || repo == nil || recursos.Check(recursos.Context()) != nil) { //nolint:contextcheck // Comprueba la vida propia de los recursos recién abiertos.
		err = pqvault.ErrClosed
	}
	if err != nil {
		vuelo.err = err
		close(vuelo.done)
		a.mu.Unlock()
		poolStop()
		if repo != nil {
			repo.Close()
		}
		if recursos != nil {
			recursos.Close()
		}
		return
	}

	// Aislamiento estricto: si la misma sesión conservaba entradas de otra cuenta, se
	// expulsan y se cierran al instante.
	for otraClave, otra := range a.entradas {
		if otraClave.session == clave.session && otraClave.owner != clave.owner {
			delete(a.entradas, otraClave)
			otra.invalidada = true
			aCerrar = append(aCerrar, otra)
		}
	}
	if previa, existe := a.entradas[clave]; existe {
		delete(a.entradas, clave)
		previa.invalidada = true
		aCerrar = append(aCerrar, previa)
	}

	entrada := &entradaDriveCompartida{
		almacen:  a,
		clave:    clave,
		stop:     poolStop,
		recursos: recursos,
		repo:     repo,
	}
	a.entradas[clave] = entrada
	vuelo.entrada = entrada
	a.mu.Unlock()

	// Las claves de la cuenta expulsada se borran ANTES de soltar a quien espera: si no,
	// el préstamo de la cuenta nueva podía llegar con la bóveda de la anterior aún
	// abierta (TestAlmacenDriveCompartidoInvalidaAlSalirOCambiarCuenta fallaba una vez de
	// cada pocos cientos, también en el CI de la release v4.0.44). Fuera del cerrojo, como
	// en el resto del almacén; quien espera vuelve a mirar la entrada con él.
	for _, vieja := range aCerrar {
		vieja.cerrarAsync()
	}
	close(vuelo.done)
}

func (a *almacenDriveCompartido) esperarVuelo(
	ctx context.Context,
	clave claveDriveCompartido,
	vuelo *vueloDriveCompartido,
) (*PrestamoDriveCompartido, error) {
	var cancelada bool
	select {
	case <-vuelo.done:
	case <-ctx.Done():
		cancelada = true
	}

	var aCerrar *entradaDriveCompartida
	var aCancelar context.CancelFunc
	var prestamo *PrestamoDriveCompartido
	var err error

	a.mu.Lock()
	vuelo.esperando--
	switch {
	case cancelada:
		err = ctx.Err()
		// Si nadie más espera este vuelo en curso, se cancela para no dejar trabajo huérfano.
		if vuelo.esperando == 0 && a.enCurso[clave] == vuelo {
			delete(a.enCurso, clave)
			aCancelar = vuelo.cancelar
		}
	case vuelo.err != nil:
		err = vuelo.err
	case vuelo.entrada != nil && a.entradas[clave] == vuelo.entrada && !vuelo.entrada.invalidada && vuelo.entrada.recursos.Check(vuelo.entrada.recursos.Context()) == nil: //nolint:contextcheck // Comprueba la vida compartida del pool.
		vuelo.entrada.refs++
		prestamo = vuelo.entrada.nuevoPrestamo()
	default:
		err = pqvault.ErrClosed
	}

	// Si el vuelo ya publicó una entrada pero todos los que esperaban cancelaron a la
	// vez y nadie tomó préstamo, se retira de inmediato para no filtrar claves ni recursos.
	if vuelo.esperando == 0 && vuelo.entrada != nil && vuelo.entrada.refs == 0 && a.entradas[clave] == vuelo.entrada {
		delete(a.entradas, clave)
		vuelo.entrada.invalidada = true
		aCerrar = vuelo.entrada
	}
	a.mu.Unlock()

	if aCancelar != nil {
		aCancelar()
	}
	if aCerrar != nil {
		aCerrar.cerrarAsync()
	}
	return prestamo, err
}

// invalidar expulsa y cierra la entrada de `clave` (y cancela cualquier apertura en
// curso). Si `clave.driveURL == ""`, invalida todas las URLs de esa sesión y cuenta.
func (a *almacenDriveCompartido) invalidar(clave claveDriveCompartido) {
	if clave.session == nil {
		return
	}
	var aCerrar []*entradaDriveCompartida
	var aCancelar []context.CancelFunc
	a.mu.Lock()
	for k, entrada := range a.entradas {
		if k.session != clave.session {
			continue
		}
		if clave.owner.Subject != "" && k.owner != clave.owner {
			continue
		}
		if clave.driveURL != "" && k.driveURL != clave.driveURL {
			continue
		}
		delete(a.entradas, k)
		entrada.invalidada = true
		aCerrar = append(aCerrar, entrada)
	}
	for k, vuelo := range a.enCurso {
		if k.session != clave.session {
			continue
		}
		if clave.owner.Subject != "" && k.owner != clave.owner {
			continue
		}
		if clave.driveURL != "" && k.driveURL != clave.driveURL {
			continue
		}
		delete(a.enCurso, k)
		if vuelo.cancelar != nil {
			aCancelar = append(aCancelar, vuelo.cancelar)
		}
	}
	a.mu.Unlock()
	for _, cancelar := range aCancelar {
		cancelar()
	}
	for _, entrada := range aCerrar {
		entrada.cerrarAsync()
	}
}

// TomarDriveCompartido devuelve un préstamo sobre el Drive de la bóveda ya abierto en
// este proceso para `(suite.Sesion, owner, driveURL)`, sin abrir puertas ni hacer red.
func TomarDriveCompartido(suite *sesion.Suite, owner auth.IdentitySnapshot, driveURL string) (*PrestamoDriveCompartido, bool) {
	if suite.SinSesion() || !suite.Estado().Dentro() || suite.Sesion.SnapshotIdentity() != owner {
		return nil, false
	}
	driveCompartido.vigilarSuite(suite)
	return driveCompartido.tomar(claveDriveCompartido{session: suite.Sesion, owner: owner, driveURL: driveURL})
}

// EnCursoDriveCompartido dice si otra sección del proceso está inicializando ahora
// mismo el Drive compartido de `(suite.Sesion, owner, driveURL)`.
func EnCursoDriveCompartido(suite *sesion.Suite, owner auth.IdentitySnapshot, driveURL string) bool {
	if suite.SinSesion() || !suite.Estado().Dentro() || suite.Sesion.SnapshotIdentity() != owner {
		return false
	}
	return driveCompartido.enCursoPara(claveDriveCompartido{session: suite.Sesion, owner: owner, driveURL: driveURL})
}

// EsperarDriveCompartido reutiliza el Drive compartido ya abierto o espera a una
// apertura ya en curso de otra sección del proceso.
func EsperarDriveCompartido(ctx context.Context, suite *sesion.Suite, owner auth.IdentitySnapshot, driveURL string) (*PrestamoDriveCompartido, bool) {
	if suite.SinSesion() || !suite.Estado().Dentro() || suite.Sesion.SnapshotIdentity() != owner {
		return nil, false
	}
	driveCompartido.vigilarSuite(suite) //nolint:contextcheck // Suscripción global a la sesión, ajena a ctx.
	return driveCompartido.esperar(ctx, claveDriveCompartido{session: suite.Sesion, owner: owner, driveURL: driveURL})
}

// AbrirDriveCompartido adopta `vault`, abre e inicializa el repositorio compartido una
// sola vez para `(suite.Sesion, owner, driveURL)` (coalesciendo aperturas concurrentes)
// y devuelve un préstamo para la sección llamante. Si `vault` no se adopta (reutiliza
// uno ya abierto, error o cancelación), la cierra para no dejar claves abiertas.
func AbrirDriveCompartido(
	ctx context.Context,
	suite *sesion.Suite,
	owner auth.IdentitySnapshot,
	driveURL string,
	fabrica FabricaBoveda,
	vault *pqvault.Vault,
) (*PrestamoDriveCompartido, error) {
	if suite.SinSesion() || vault == nil || owner.Subject == "" || owner.Organization == "" || driveURL == "" {
		if vault != nil {
			vault.Close()
		}
		return nil, ErrPrivateResources
	}
	driveCompartido.vigilarSuite(suite) //nolint:contextcheck // Suscripción global a la sesión, ajena a ctx.
	clave := claveDriveCompartido{session: suite.Sesion, owner: owner, driveURL: driveURL}
	return driveCompartido.abrirOCompartir(
		ctx,
		clave,
		func(poolLife context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
			intentCtx := suite.Sesion.WithAuthorizationIntent(poolLife)
			if auth.RequestAuthorizationIntent(intentCtx).Identity() != owner {
				vault.Close()
				return nil, nil, auth.ErrAuthorizationChanged
			}
			recursos, repo, err := AbrirDriveBoveda(intentCtx, fabrica, driveURL, vault)
			if err != nil {
				return nil, nil, err
			}
			if err := repo.Initialize(recursos.Context()); err != nil { //nolint:contextcheck // Inicializa con la vida y autorización compartidas del pool.
				repo.Close()
				recursos.Close()
				return nil, nil, err
			}
			return recursos, repo, nil
		},
		vault.Close,
	)
}

// InvalidarDriveCompartido expulsa y cierra el Drive compartido de `(session, owner,
// driveURL)` borrando sus claves de memoria al instante. Se llama antes de vaciar o
// reiniciar la bóveda (`Vaciar`/`Reset`) y al soltar la fuente retenida.
func InvalidarDriveCompartido(session *auth.Session, owner auth.IdentitySnapshot, driveURL string) {
	driveCompartido.invalidar(claveDriveCompartido{session: session, owner: owner, driveURL: driveURL})
}
