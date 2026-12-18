// SPDX-License-Identifier: Apache-2.0
package ajustes

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var ErrTrabajoNativoPendiente = errors.New("ajustes: native private work remains pending or uncertain")

// MetadatosTrabajoNativo must inspect or remove only this UID's exact scope.
// Contar reads hashed path metadata, without opening a WAL or decrypting bodies.
// Desechar removes both journals and retained source blocks; it is called only
// for a durable tombstone or the user's explicit discard of this same login.
//
// `avisado` (D10) aparta lo que la app solo cuenta y borra si el intermediario avisa de
// ello antes de salir, como el diario de la bóveda. En Contar es que el intermediario
// cuenta ese producto en el aviso de cualquier salida (EstadoTrabajoNativo.Avisa); en
// Desechar, que el descarte lo pidió una salida que avisó de él y que llegó a cerrarse
// (DesechoAvisado), y que lo que hay no pasa de lo que se contó en ese aviso
// (avisadoCubierto). Sin eso, la app cuenta y borra lo mismo que antes de D10: contarlo
// con un intermediario que no avisa de él dejaría que «Descartar» lo borrara sin haber
// avisado, y borrarlo tras una salida que falló lo perdería con la sesión abierta.
type MetadatosTrabajoNativo struct {
	Contar   func(scope storage.Scope, avisado bool) (int, error)
	Desechar func(ctx context.Context, scope storage.Scope, avisado bool) error
}

func (m MetadatosTrabajoNativo) validar(scope storage.Scope) error {
	if !scope.Valid() || m.Contar == nil || m.Desechar == nil {
		return ErrProtocoloTrabajoSesion
	}
	return nil
}

func (m MetadatosTrabajoNativo) contar(scope storage.Scope, avisado bool) (int, error) {
	count, err := m.Contar(scope, avisado)
	if err != nil {
		return count, err
	}
	if count < 0 || count > 1000000 {
		return count, ErrProtocoloTrabajoSesion
	}
	return count, nil
}

// avisadoCubierto dice si un descarte avisado (D10) de `scope` puede borrar también lo
// que solo se cuenta porque el intermediario avisa de ello, como el diario de la bóveda:
// solo si lo que hay ahora, contado con eso, no pasa de lo que decía el registro cuando
// se pidió (`pendientes`, que no cambia hasta aplicarlo: con el descarte por aplicar no
// se abre trabajo, no se aceptan informes de antes ni se reconcilia).
//
// Si pasa, parte de lo que hay no estaba en el aviso que vio quien eligió «Descartar».
// Pasa en la transición a D10: lo que escribió una app o un intermediario anteriores no
// contaba la bóveda, y su registro dice 0 (o solo lo de Matrix) hasta que la app vuelve
// a abrirse. Con una operación que murió a medias (incierto), el aviso decía «1» y en la
// bóveda podía haber cincuenta subidas. Borrarlas perdería fotos o correos de los que
// nadie avisó; así que el descarte se aplica como uno sin avisar: se borra lo de siempre,
// lo demás se queda y vuelve a contar. En la duda no se borra.
func (m MetadatosTrabajoNativo) avisadoCubierto(scope storage.Scope, pendientes int) (bool, error) {
	count, err := m.contar(scope, true)
	if err != nil {
		return false, err
	}
	return count <= pendientes, nil
}

// PrepararAmbito verifies stable metadata under EX before any private WAL is
// opened. A prior discard is applied and acknowledged first, including staging.
func (t *TrabajoNativo) PrepararAmbito(ctx context.Context, scope storage.Scope, metadata MetadatosTrabajoNativo) error {
	return t.prepararAmbito(ctx, scope, metadata, false)
}

// prepararAmbito es PrepararAmbito y, con `ajenos`, después borra lo que la salida con
// «Descartar» de otra persona dejó en esta app (aplicarDesechosAjenos). Lo pide la
// primera preparación de cada ciclo, no las que repite terminar.
func (t *TrabajoNativo) prepararAmbito(ctx context.Context, scope storage.Scope, metadata MetadatosTrabajoNativo, ajenos bool) error {
	if err := metadata.validar(scope); err != nil {
		return err
	}
	lease, err := t.Arrendar(ctx, true)
	if err != nil {
		return err
	}
	defer lease.Cerrar()
	if err := t.prepararAmbitoCon(ctx, scope, metadata, lease); err != nil {
		return err
	}
	if ajenos {
		t.aplicarDesechosAjenos(ctx, scope, metadata, lease)
	}
	return nil
}

// aplicarDesechosAjenos borra de esta app lo que dejó la salida con «Descartar» de otra
// persona en un aparato compartido, y lo confirma. Antes solo lo borraba la vuelta de
// esa misma persona (ConfirmarDesecho exige su identidad), y mientras tanto se quedaba
// cifrado en esta carpeta. El intermediario solo ofrece lo de una salida que se completó
// y avisó de ese producto (SesionTrabajo.desechosAjenos), y la respuesta ya se validó
// (respuestaTrabajoBroker.desechosAjenos): borrar es lo que esa persona eligió y lo
// mismo que habría borrado su vuelta.
//
// Es lo de otra persona, así que nunca impide abrir la app a quien está dentro: un
// intermediario anterior que no conoce la acción, un fallo al borrar o algo que sigue
// ahí dejan el descarte pedido, sin confirmar, para la próxima vez. Por lo mismo, no se
// lleva más que presupuestoAjenos de la primera operación del ciclo.
func (t *TrabajoNativo) aplicarDesechosAjenos(ctx context.Context, scope storage.Scope, metadata MetadatosTrabajoNativo, lease *ArrendamientoTrabajoNativo) {
	ajenos, err := t.desechosAjenos(ctx, scope, lease)
	if err != nil {
		return
	}
	limite := time.Now().Add(presupuestoAjenos)
	for i, ajeno := range ajenos {
		if ctx.Err() != nil || (i > 0 && !time.Now().Before(limite)) {
			return
		}
		// Como al volver esa persona (prepararAmbitoCon): no se borra más de lo que contaba
		// su registro cuando eligió «Descartar».
		avisado, err := metadata.avisadoCubierto(ajeno.Ambito, ajeno.Pendientes)
		if err != nil || metadata.Desechar(ctx, ajeno.Ambito, avisado) != nil {
			continue
		}
		if count, err := metadata.contar(ajeno.Ambito, avisado); err != nil || count != 0 {
			continue
		}
		_ = t.confirmarDesechoAjeno(ctx, ajeno, lease)
	}
}

// presupuestoAjenos es lo más que aplicarDesechosAjenos sigue empezando a borrar ámbitos
// ajenos. Corre con el EX de la primera operación del ciclo y con su ctx: mientras tanto,
// esa operación espera y una salida desde otra app espera al EX; y lo de Photos pueden ser
// miles de bloques. Pasado el presupuesto no se empieza otro: lo que quede se borra en las
// aperturas siguientes, al menos uno en cada una. Lo que no acota es un ámbito ya
// empezado, porque el borrado de un diario (RemoveAll) no mira el ctx: cuánto tarda en un
// Android real, con un diario grande, está por medir. Las pruebas lo cambian.
var presupuestoAjenos = 500 * time.Millisecond

func (t *TrabajoNativo) prepararAmbitoCon(ctx context.Context, scope storage.Scope, metadata MetadatosTrabajoNativo, lease *ArrendamientoTrabajoNativo) error {
	state, err := t.Resumen(ctx, &scope, false)
	if err != nil {
		return err
	}
	if state.Desecho != "" && !state.DesechoAplicado {
		avisado := state.DesechoAvisado
		if avisado {
			if avisado, err = metadata.avisadoCubierto(scope, state.Pendientes); err != nil {
				return err
			}
		}
		if err := metadata.Desechar(ctx, scope, avisado); err != nil {
			return err
		}
		count, err := metadata.contar(scope, avisado)
		if err != nil {
			return err
		}
		if count != 0 {
			return ErrTrabajoNativoPendiente
		}
		if state, err = t.ConfirmarDesecho(ctx, scope, lease, state.Desecho, 0, false); err != nil {
			return err
		}
		// Lo que ese descarte no cubría (D10: lo que no se avisó, o lo de una salida que
		// no llegó a cerrarse) sigue aquí: se cuenta ya, no cuando haya otra operación.
	}
	count, err := metadata.contar(scope, state.Avisa)
	if err != nil {
		return err
	}
	if state.Incierto || state.Pendientes != count {
		_, err = t.Reconciliar(ctx, scope, lease, count)
	}
	return err
}

type cicloArrendamientoNativo struct {
	trabajo   *TrabajoNativo
	scope     storage.Scope
	metadata  MetadatosTrabajoNativo
	prepare   sync.Mutex
	preparado bool
	// ajenosMirados: este ciclo ya buscó lo que la salida de otra persona dejó por
	// borrar (aplicarDesechosAjenos). Una vez por ciclo basta: lo que no se pudo borrar
	// espera a la próxima apertura, no a cada operación.
	ajenosMirados bool
	activos       atomic.Int32
}

// ArrendamientoPrivado retains a single prepared scope across nested native jobs.
// Dirty is durable before the returned release can expose application/WAL IO.
// Report cleanup holds the existing SH lease and never takes the OIDC mutex.
func (t *TrabajoNativo) ArrendamientoPrivado(scope storage.Scope, metadata MetadatosTrabajoNativo) func(context.Context) (func(), error) {
	cycle := &cicloArrendamientoNativo{trabajo: t, scope: scope, metadata: metadata}
	return cycle.adquirir
}

func (c *cicloArrendamientoNativo) preparar(ctx context.Context) error {
	c.prepare.Lock()
	defer c.prepare.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.preparado || c.activos.Load() > 0 {
		return nil
	}
	if err := c.trabajo.prepararAmbito(ctx, c.scope, c.metadata, !c.ajenosMirados); err != nil {
		return err
	}
	c.preparado = true
	c.ajenosMirados = true
	return nil
}

func (c *cicloArrendamientoNativo) adquirir(ctx context.Context) (func(), error) {
	if err := c.metadata.validar(c.scope); err != nil {
		return nil, err
	}
	if err := c.preparar(ctx); err != nil {
		return nil, err
	}
	lease, err := c.compartidoPreparado(ctx)
	if err != nil {
		return nil, err
	}
	operation, err := c.trabajo.Iniciar(ctx, c.scope, lease)
	if err != nil {
		lease.Cerrar()
		c.prepare.Lock()
		c.preparado = false
		c.prepare.Unlock()
		return nil, err
	}
	c.activos.Add(1)
	var once sync.Once
	return func() { once.Do(func() { c.terminar(ctx, lease, operation) }) }, nil
}

func (c *cicloArrendamientoNativo) compartidoPreparado(ctx context.Context) (*ArrendamientoTrabajoNativo, error) {
	for range 2 {
		lease, err := c.trabajo.Arrendar(ctx, false)
		if err != nil {
			return nil, err
		}
		state, err := c.trabajo.Resumen(ctx, &c.scope, false)
		if err != nil {
			lease.Cerrar()
			return nil, err
		}
		if state.Desecho == "" || state.DesechoAplicado {
			return lease, nil
		}
		lease.Cerrar()
		if c.activos.Load() != 0 {
			return nil, ErrTrabajoNativoPendiente
		}
		c.prepare.Lock()
		c.preparado = false
		c.prepare.Unlock()
		if err := c.preparar(ctx); err != nil {
			return nil, err
		}
	}
	return nil, ErrTrabajoNativoPendiente
}

func (c *cicloArrendamientoNativo) terminar(parent context.Context, lease *ArrendamientoTrabajoNativo, operation *OperacionTrabajoNativo) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), time.Second)
	count, err := c.metadata.contar(c.scope, operation.avisa)
	_, _ = operation.Terminar(ctx, count, err != nil)
	cancel()
	lease.Cerrar()
	if c.activos.Add(-1) != 0 || err != nil {
		return
	}
	// This is after SH, so logout EX never waits for a reporter to reacquire SH.
	// Under contention, a retained count remains conservative until the next EX.
	stable, cancel := context.WithTimeout(context.WithoutCancel(parent), time.Second)
	defer cancel()
	_ = c.trabajo.PrepararAmbito(stable, c.scope, c.metadata)
}

// CierreNativo es un cierre preparado: sostiene EX hasta Soltar, que lo llama quien
// cierra al confirmar o al abandonar. Lo pendiente de otros UID queda en sus registros
// duraderos y nunca se borra desde aquí.
type CierreNativo struct {
	trabajo  *TrabajoNativo
	lease    *ArrendamientoTrabajoNativo
	desechar bool
}

// PrepararCierre holds EX until the caller commits or aborts credential teardown.
// Other UIDs are represented by durable counts/tombstones, never deleted here.
// A failed attempt returns no lease and leaves credentials and dirty work intact.
//
// Con `discard` solo comprueba que lo pendiente se puede descartar: los avisos de
// descarte los pide Desechar, que quien cierra llama después de revocar las
// credenciales. Antes los pedía aquí, y si la revocación fallaba (sin red, que es
// cuando hay cosas sin subir) la salida se abandonaba con la sesión abierta, pero
// el aviso quedaba en el intermediario sin forma de anularlo: la primera operación de
// cualquier app de la cuenta lo aplicaba y borraba lo suyo. Desde D10 eso incluía el
// diario de la bóveda (las subidas de Drive y el correo de Mail).
func (t *TrabajoNativo) PrepararCierre(ctx context.Context, scopes []storage.Scope, metadata MetadatosTrabajoNativo, discard bool) (*CierreNativo, error) {
	seen := map[storage.Scope]bool{}
	for _, scope := range scopes {
		if err := metadata.validar(scope); err != nil {
			return nil, err
		}
		if seen[scope] {
			return nil, ErrProtocoloTrabajoSesion
		}
		seen[scope] = true
	}
	if len(scopes) > 256 {
		return nil, ErrProtocoloTrabajoSesion
	}
	lease, err := t.Arrendar(ctx, true)
	if err != nil {
		return nil, err
	}
	pending, err := t.prepararCierreCon(ctx, scopes, metadata, discard, lease)
	if err != nil {
		lease.Cerrar()
		return nil, err
	}
	return &CierreNativo{trabajo: t, lease: lease, desechar: pending}, nil
}

// prepararCierreCon reconcilia los ámbitos de esta app y dice si queda trabajo que
// solo deja salir descartándolo. No pide ningún descarte: eso es Desechar.
func (t *TrabajoNativo) prepararCierreCon(ctx context.Context, scopes []storage.Scope, metadata MetadatosTrabajoNativo, discard bool, lease *ArrendamientoTrabajoNativo) (bool, error) {
	for _, scope := range scopes {
		state, err := t.Resumen(ctx, &scope, false)
		if err != nil {
			return false, err
		}
		count, err := metadata.contar(scope, state.Avisa)
		if err != nil {
			return false, err
		}
		// Cleanup remains in the captured credential teardown. A failed revocation
		// must not erase local WAL merely because the close was prepared.
		if (state.Desecho == "" || state.DesechoAplicado) && (state.Incierto || state.Pendientes != count) {
			if _, err := t.Reconciliar(ctx, scope, lease, count); err != nil {
				return false, err
			}
		}
	}
	total, err := t.Resumen(ctx, nil, false)
	if err != nil {
		return false, err
	}
	if total.Pendientes == 0 && !total.Incierto {
		return false, nil
	}
	if !discard {
		return false, ErrTrabajoNativoPendiente
	}
	return true, nil
}

// Desechar pide al intermediario los avisos de descarte de todo lo pendiente de esta
// sesión, en todas sus apps, con el EX del cierre. Quien cierra lo llama después de
// revocar las credenciales y antes de borrar la sesión, que el intermediario no deja
// borrar con trabajo pendiente sin esos avisos. Sin nada pendiente, o sin `discard`,
// no hace nada. Cada app borra lo suyo al aplicarlo (PrepararAmbito).
func (c *CierreNativo) Desechar(ctx context.Context) error {
	if c == nil || !c.desechar {
		return nil
	}
	requested, err := c.trabajo.PedirDesecho(ctx, c.lease)
	if err != nil {
		return err
	}
	if !requested.TodoConDesecho {
		return ErrTrabajoNativoPendiente
	}
	return nil
}

// Soltar suelta el EX del cierre, se haya confirmado o no.
func (c *CierreNativo) Soltar() {
	if c != nil {
		c.lease.Cerrar()
	}
}
