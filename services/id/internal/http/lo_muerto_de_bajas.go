// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LO MUERTO DE QUIEN NO VUELVE (D2, tanda 2, segunda parte; 2026-12-13).
//
// Las capturas de una época ya soltada no las lee nadie, pero eran inmutables y se
// quedaban en el servidor para siempre. La purga del tenant las borra con su
// contrato (purga_tenants.go, merge.ContratoPurgarLoMuertoDelTenant). Aquí, las de
// una cuenta borrada por su titular o suprimida por una solicitud RGPD, en las
// organizaciones que siguen:
//
//   - al borrar sus datos personales (borrarDatosPersonales): lo que ya estaba en
//     `legacy`, porque lo soltó ella misma o administración;
//   - justo después de que el barrido de D6 suelte una de sus fuentes
//     (soltarFuenteDeBaja), que hasta entonces seguía congelada.
//
// Y otra vez cuando la baja propia ya está anonimizada (BarrerCuentasBorradas, tras
// PurgarCuentaPropia), con account_purged: entonces ya no vuelve nadie a lo que
// `alive_if` daba por vivo.
//
// Cada borrado va con la cuenta bloqueada en Sytue ID (store.SituacionDeDuena) y
// vuelve a decidir dentro (merge.DecidirPurgaDeLoMuerto), como la suelta. NO
// dependen del interruptor de D6 (SYTUE_ID_RELEASE_DEPARTED_SOURCES): borrar lo
// muerto no suelta nada, como en la purga del tenant, y con el interruptor apagado
// por defecto una supresión RGPD se daba por terminada dejando las copias de su
// contenido en todas las organizaciones. La segunda vía sí, porque solo hay suelta
// con él; salvo la de una supresión, que no lo espera (merge.SueltaSinInterruptor) y
// suelta sus fuentes antes de darse por terminada (soltarFuentesDeLaSupresion).
//
// Con una retención legal activa sobre la persona o sobre la organización no se
// borra nada (pg.ErrPrivateStorageLegalHold): se dice en el log y en la auditoría
// de esa organización, una vez (retenciones_anotadas.go), y no detiene la baja ni
// la supresión, que la ley exceptúa en lo que hay que conservar (art. 17.3.e RGPD).

// loMuertoDeUnaFuente es lo que pasó con lo muerto de una persona en una fuente de
// una organización o, en seco, lo que pasaría.
type loMuertoDeUnaFuente struct {
	// Borra: DecidirPurgaDeLoMuerto lo permite y nada lo conserva. En seco, que se
	// borraría; las filas solo las sabe la purga (sytue_merge_row_dead).
	Borra bool
	// Retenida: una retención legal activa sobre la persona o la organización.
	Retenida bool
	Filas    int
}

// accionLoMuerto borra lo muerto de UNA persona en UNA fuente (purgarLoMuertoDeBaja)
// o solo lo cuenta (contarLoMuertoDeBaja).
type accionLoMuerto func(ctx context.Context, db pg.Database, f merge.FuenteRetenida, tenant, owner string) (loMuertoDeUnaFuente, error)

// recuentoLoMuerto suma, por producto, lo que dejan una o varias cuentas.
type recuentoLoMuerto struct {
	fuentes, filas, retenidas map[string]int
	// sinFuncion: bases que aún no tienen sytue_private_storage_purge_departed.
	// No es un fallo (el despliegue la trae), pero se dice.
	sinFuncion map[string]bool
	fallos     []error
}

func nuevoRecuentoLoMuerto() *recuentoLoMuerto {
	return &recuentoLoMuerto{fuentes: map[string]int{}, filas: map[string]int{}, retenidas: map[string]int{}, sinFuncion: map[string]bool{}}
}

func (r *recuentoLoMuerto) anotar(producto string, l loMuertoDeUnaFuente) {
	if l.Borra {
		r.fuentes[producto]++
		r.filas[producto] += l.Filas
	}
	if l.Retenida {
		r.retenidas[producto]++
	}
}

// purgarLoMuertoDeLaCuenta borra lo muerto de `userID` en todas las fuentes. Una
// base que no existe o que aún no tiene la función se salta.
//
// Con `estricta` (la supresión RGPD) devuelve lo que no se pudo borrar, para que el
// barrido de bajas lo reintente como el resto de sus datos y no dé la supresión por
// terminada. Sin ella (la baja propia) es una limpieza más: lo dice en el log y
// devuelve nil, porque una copia que no lee nadie no puede dejar parada la baja de
// nadie, ni su anonimización, ni la suelta de D6, que espera a DatosBorrados.
func (s *Server) purgarLoMuertoDeLaCuenta(ctx context.Context, bases *basesAbiertas, userID string, estricta bool) error {
	r := nuevoRecuentoLoMuerto()
	s.recorrerLoMuertoDeLaCuenta(ctx, bases, userID, s.purgarLoMuertoDeBaja, r)
	err := errors.Join(r.fallos...)
	if err != nil && !estricta {
		s.log.WarnContext(ctx, "borrar mi cuenta: no se pudo borrar todo lo muerto; se queda como estaba", "user_id", userID, "error", err)
		return nil
	}
	return err
}

// recorrerLoMuertoDeLaCuenta pasa `accion` por cada fuente en `legacy` de `userID`
// en todas las bases, y lo anota en `r`. Lo comparten la baja, la supresión y el
// relleno de lo muerto (RellenarLoMuerto), que así no pueden decidir distinto.
func (s *Server) recorrerLoMuertoDeLaCuenta(ctx context.Context, bases *basesAbiertas, userID string, accion accionLoMuerto, r *recuentoLoMuerto) {
	for _, base := range basesConFuentes() {
		db, hay, err := bases.base(ctx, base)
		switch {
		case err != nil:
			r.fallos = append(r.fallos, fmt.Errorf("lo muerto de la cuenta en %s: %w", base, err))
		case hay:
			s.recorrerLoMuertoDeLaCuentaEn(ctx, db, base, userID, accion, r)
		}
	}
}

func (s *Server) recorrerLoMuertoDeLaCuentaEn(ctx context.Context, db pg.Database, base, userID string, accion accionLoMuerto, r *recuentoLoMuerto) {
	for _, f := range merge.FuentesRetenidas {
		if f.Base != base {
			continue
		}
		rep, err := pg.ListDeadPrivateStorage(ctx, db, f.Tabla, pg.RetainedFilter{Owner: userID, Limit: topeFilasPorFuente})
		switch {
		case err != nil:
			r.fallos = append(r.fallos, fmt.Errorf("lo muerto de la cuenta en %s: %w", f.Producto, err))
			continue
		case rep.Missing || len(rep.Rows) == 0:
			continue
		case !rep.Purgeable:
			s.log.WarnContext(ctx, "borrar mi cuenta: la base aún no sabe borrar lo muerto", "producto", f.Producto)
			r.sinFuncion[f.Producto] = true
			continue
		}
		for _, fila := range rep.Rows {
			l, err := accion(ctx, db, f, fila.Tenant, fila.Owner)
			if err != nil {
				r.fallos = append(r.fallos, fmt.Errorf("lo muerto de la cuenta en %s: %w", f.Producto, err))
				continue
			}
			r.anotar(f.Producto, l)
		}
	}
}

// purgarLoMuertoTrasSoltar borra lo muerto de la fuente que el barrido de D6 acaba
// de soltar, si es de una cuenta que no vuelve. Un fallo no deshace la suelta, que
// ya está hecha y registrada: se dice en el log y lo muerto se queda como estaba.
func (s *Server) purgarLoMuertoTrasSoltar(ctx context.Context, db pg.Database, f merge.FuenteRetenida, tenant, owner string) {
	if _, err := s.purgarLoMuertoDeBaja(ctx, db, f, tenant, owner); err != nil {
		s.log.WarnContext(ctx, "fuentes de quien se va: soltada, pero no se pudo borrar lo muerto",
			"producto", f.Producto, "tenant", tenant, "error", err)
	}
}

// purgarLoMuertoDeBaja borra lo muerto de UNA persona en UNA fuente con su cuenta
// bloqueada, si DecidirPurgaDeLoMuerto lo permite con lo que hay en ese momento.
// Una fuente que sigue retenida no es un error: no se borra nada. Una retención
// legal tampoco: se dice en el log y en la auditoría la primera vez
// (anotarRetencion), y se devuelve Retenida.
func (s *Server) purgarLoMuertoDeBaja(ctx context.Context, db pg.Database, f merge.FuenteRetenida, tenant, owner string) (loMuertoDeUnaFuente, error) {
	var filas int
	var motivo, orgID string
	retenida := claveRetencion{accion: accionPurgaRetenida, producto: f.Producto, tenant: tenant, owner: owner}
	err := s.store.InTx(ctx, func(q pg.Querier) error {
		sit, err := s.store.SituacionDeDuena(ctx, q, tenant, owner, true)
		if err != nil {
			return err
		}
		m, ok := merge.DecidirPurgaDeLoMuerto(quienSeFue(sit))
		if !ok {
			return nil
		}
		motivo, orgID = m, sit.OrgID
		// Como la suelta: el borrado del servicio se confirma ANTES que esta
		// transacción, con la cuenta aún bloqueada.
		filas, err = merge.PurgarLoMuertoDeFuente(ctx, db, f, tenant, owner, motivo)
		return err
	})
	switch {
	case errors.Is(err, pg.ErrPrivateStorageStillRetained):
		return loMuertoDeUnaFuente{}, nil
	case errors.Is(err, pg.ErrPrivateStorageLegalHold):
		// Una vez por retención (anotarRetencion): la supresión que espera a Rooms
		// pasa por aquí cada diez minutos.
		s.anotarRetencion(ctx, retenida, orgID, motivo, "lo muerto de quien no vuelve: una retención legal lo conserva")
		return loMuertoDeUnaFuente{Retenida: true}, nil
	case err != nil:
		return loMuertoDeUnaFuente{}, err
	case motivo == "":
		return loMuertoDeUnaFuente{}, nil
	}
	s.retenciones.olvidar(retenida)
	if filas > 0 {
		_ = s.store.Audit(ctx, nil, store.AuditEntry{
			OrgID: orgID, Action: "org.retained_source.dead_purged", Target: owner,
			Detail: map[string]any{"product": f.Producto, "rows": filas, "reason": motivo, "tenant": tenant},
		})
	}
	return loMuertoDeUnaFuente{Borra: true, Filas: filas}, nil
}

// contarLoMuertoDeBaja es purgarLoMuertoDeBaja en seco: la misma decisión con la
// cuenta tal y como está (sin bloquearla, que no se escribe nada) y la misma
// retención legal que miraría la función de la base, leída en una transacción de
// solo lectura. No sabe cuántas filas: lo que está muerto lo decide la purga.
func (s *Server) contarLoMuertoDeBaja(ctx context.Context, db pg.Database, _ merge.FuenteRetenida, tenant, owner string) (loMuertoDeUnaFuente, error) {
	sit, err := s.store.SituacionDeDuena(ctx, nil, tenant, owner, false)
	if err != nil {
		return loMuertoDeUnaFuente{}, err
	}
	if _, ok := merge.DecidirPurgaDeLoMuerto(quienSeFue(sit)); !ok {
		return loMuertoDeUnaFuente{}, nil
	}
	var holds pg.LegalHolds
	err = db.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
			return err
		}
		holds, err = pg.ActiveLegalHolds(ctx, tx, tenant)
		return err
	})
	if err != nil {
		return loMuertoDeUnaFuente{}, err
	}
	if holds.Covers(owner) {
		return loMuertoDeUnaFuente{Retenida: true}, nil
	}
	return loMuertoDeUnaFuente{Borra: true}, nil
}

// anotarLoMuertoEnPurga deja en el progreso de la purga del tenant cuántas filas
// de lo muerto se borraron y dónde no se pudo, sin repetir el mismo fallo una vez
// por persona.
func anotarLoMuertoEnPurga(e *store.ProgresoServicio, muertos []merge.LoMuertoEnPurga) {
	var fallos []string
	for _, m := range muertos {
		if m.Err != nil {
			fallos = append(fallos, m.Producto+": "+m.Err.Error())
			continue
		}
		e.CapturasMuertas += m.Filas
	}
	slices.Sort(fallos)
	e.CapturasSinBorrar = strings.Join(slices.Compact(fallos), "; ")
}
