// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// LOS OBJETOS CIFRADOS DE UNA PERSONA SUPRIMIDA (mail 0047, revisión de H1).
//
// El cuerpo de cada correo que esperaba en la entrada privada está en el almacén,
// en `tenants/<slug>/private-ingress/mail/<blob_id>.age`, y lo único que llevaba a
// él era su tarea. Una supresión RGPD (mail_private_purge, erasure) borra las
// tareas y, en la misma transacción, deja sus claves en
// `mail_private_purge_objects`. Sytue ID no tiene la clave del almacén de Mail (ni
// debe: ver platform/pkg/purgatenant), así que las borra este trabajador.
//
// No es purgatenant.Trabajador: aquel cumple órdenes de borrar el tenant ENTERO
// cuando su base ya está vacía, y sus claves sueltas solo pueden ser del espacio
// compartido. Aquí la organización sigue viva y se borran objetos sueltos de dentro
// de su prefijo.
//
// Desde la 0048 la cola lleva también .eml compartidos (`shared/mensajes/…`) que se
// quedaron sin referencias: al borrar la captura que los retenía, al purgar sus
// mensajes (soltarBlobs) o al purgar el tenant. Esos no se borran por estar en la
// cola: el trabajador bloquea su fila de blob_refs y solo borra si el contador
// sigue en cero, ningún mensaje de ninguna organización los usa y ninguna captura
// los retiene (soltarMensajeCompartido).
//
// Desde la 0050, también las claves PROPIAS (`messages/<cuenta>/<id>.eml`) de
// mensajes purgados mientras una captura las retenía. Esperan en
// mail_claves_propias_retenidas hasta que ninguna captura las retiene; cada pasada
// pasa a la cola las que ya están libres (encolarClavesPropiasLibres), y el objeto
// se borra solo si nadie lo usa ni lo retiene, tampoco una retención legal
// (soltarClavePropia).

// CadaObjetosPrivados: cada cuánto se mira la cola. Una supresión llega como mucho
// cada diez minutos (el barrido de bajas de Sytue ID) y su plazo es de un mes.
const CadaObjetosPrivados = 5 * time.Minute

// AlmacenDeObjetosPrivados es lo que el trabajador necesita del almacén de Mail
// (*objectstore.Client lo cumple). Borrar lo que ya no existe no es un error.
type AlmacenDeObjetosPrivados interface {
	Delete(ctx context.Context, t tenancy.Tenant, key string) error
}

// ObjetoPrivadoPorBorrar es una fila de la cola.
type ObjetoPrivadoPorBorrar struct {
	Slug  string
	Clave string
}

// claveDeEntradaPrivada es la única forma de clave que el trabajador acepta borrar,
// la misma que exige el CHECK de la tabla: un objeto de la entrada privada de Mail.
var claveDeEntradaPrivada = regexp.MustCompile(`^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$`)

// claveDeMensajeCompartido es la forma de un .eml compartido, la misma que admite el
// CHECK de la cola desde la 0048: el de una organización (blobs.Clave) o uno de
// antes de 2026-10-16, común a todas.
var claveDeMensajeCompartido = regexp.MustCompile(`^shared/mensajes/([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?/)?[0-9a-f]{64}\.eml$`)

// claveDeMensajePropio es la forma de una clave propia de un mensaje, la misma que
// admiten el CHECK de la cola y el de mail_claves_propias_retenidas desde la 0050:
// relativa al prefijo de la organización, con la cuenta del mensaje (que dice a
// quién alcanza una retención legal).
var claveDeMensajePropio = regexp.MustCompile(`^messages/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/[A-Za-z0-9_-]{1,128}\.eml$`)

// ErrObjetoPrivadoInvalido: la fila no nombra un objeto de la entrada privada de
// Mail de una organización válida. No se borra nada.
var ErrObjetoPrivadoInvalido = errors.New("store: la cola de objetos privados nombra algo que no es de la entrada privada de Mail")

// accionMensajeCompartido es lo que el trabajador hace con un .eml compartido de la
// cola.
type accionMensajeCompartido int

const (
	// dejarMensaje: no se borra. Sin fila en blob_refs ya lo cerró otro (la purga
	// del tenant, otra fila de la cola) o nunca la tuvo; con referencias, alguien
	// lo volvió a usar. La fila de la cola sale.
	dejarMensaje accionMensajeCompartido = iota
	// corregirMensaje: el contador dice cero pero hay mensajes que lo usan. No se
	// borra y el contador pasa a los que hay.
	corregirMensaje
	// borrarMensaje: contador en cero, ningún mensaje lo usa y ninguna captura lo
	// retiene.
	borrarMensaje
	// esperarMensaje: contador en cero y ningún mensaje lo usa, pero la captura
	// del almacenamiento privado de alguien lo retiene (el contador iba corto: una
	// copia IMAP sin contar). No se borra y la fila se queda en la cola: se vuelve
	// a mirar pasado el reintento, y cuando la captura se vaya se borrará.
	esperarMensaje
)

// decidirMensajeCompartido decide con la fila de blob_refs bloqueada. Solo borra si
// la fila existe, su contador está en cero, ningún mensaje lo usa y ninguna captura
// lo retiene: en la duda no se borra.
func decidirMensajeCompartido(existe bool, refs int, usos int64, retenido bool) accionMensajeCompartido {
	switch {
	case !existe || refs > 0:
		return dejarMensaje
	case usos > 0:
		return corregirMensaje
	case retenido:
		return esperarMensaje
	default:
		return borrarMensaje
	}
}

// decidirClavePropia decide qué hacer con una clave propia de la cola. Sin contador
// que bloquear, mira lo que la usa y lo que la retiene: con un uso (un mensaje de
// cualquier organización, o un envío de la cola de salida) se deja y sale de la
// cola; con una captura o una retención legal, espera; sin nada, se borra. En la
// duda no se borra.
func decidirClavePropia(usos int64, retenida, retencionLegal bool) accionMensajeCompartido {
	switch {
	case usos > 0:
		return dejarMensaje
	case retenida || retencionLegal:
		return esperarMensaje
	default:
		return borrarMensaje
	}
}

// retencionAlcanzaClavePropia dice si una retención legal activa alcanza a la
// clave de la cuenta de `sujeto`: una de toda la organización, o una de esa persona.
// Si la cuenta ya no existe no se sabe de quién era el correo, y basta cualquiera.
func retencionAlcanzaClavePropia(holds pg.LegalHolds, sujeto string, cuentaConocida bool) bool {
	if !cuentaConocida {
		return holds.Any()
	}
	return holds.Covers(sujeto)
}

// borrarObjetoPrivado borra UN objeto, solo si su clave y su organización son las
// que la cola puede contener. El CHECK de la tabla ya lo exige; esto es para que
// una fila escrita a mano o una tabla cambiada no puedan borrar otra cosa del
// almacén.
func borrarObjetoPrivado(ctx context.Context, almacen AlmacenDeObjetosPrivados, o ObjetoPrivadoPorBorrar) error {
	t, err := tenancy.New(o.Slug)
	if err != nil || !claveDeEntradaPrivada.MatchString(o.Clave) {
		return ErrObjetoPrivadoInvalido
	}
	return almacen.Delete(ctx, t, o.Clave)
}

// BorradoDeObjetosPrivados vacía la cola de objetos de las supresiones.
type BorradoDeObjetosPrivados struct {
	Store   *Store
	Almacen AlmacenDeObjetosPrivados
	Log     *slog.Logger
	// Lote y Reintento acotan cada pasada; cero = 100 objetos y 15 minutos.
	Lote      int
	Reintento time.Duration
}

// Ejecutar repite Pasada cada `cada` hasta que se cancela ctx. Sus fallos no paran
// el servicio: van al log como error, que es lo que dispara la alerta.
func (b BorradoDeObjetosPrivados) Ejecutar(ctx context.Context, cada time.Duration) {
	if cada <= 0 {
		cada = CadaObjetosPrivados
	}
	t := time.NewTicker(cada)
	defer t.Stop()
	for {
		if _, err := b.Pasada(ctx); err != nil && ctx.Err() == nil {
			b.log().ErrorContext(ctx, "supresión: no se pudo leer la cola de objetos cifrados", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Pasada reclama un lote y lo borra. Devuelve cuántos objetos borró. Un objeto que
// falla se queda en la cola con su error y se reintenta pasado Reintento.
func (b BorradoDeObjetosPrivados) Pasada(ctx context.Context) (int, error) {
	if b.Store == nil || b.Almacen == nil {
		return 0, errors.New("store: falta la base o el almacén para borrar objetos privados")
	}
	lote, reintento := b.Lote, b.Reintento
	if lote <= 0 {
		lote = 100
	}
	if reintento <= 0 {
		reintento = 15 * time.Minute
	}
	// Antes de reclamar: lo que acaba de quedar libre entra ya en este lote.
	if _, err := b.Store.encolarClavesPropiasLibres(ctx, lote); err != nil {
		return 0, err
	}
	pendientes, err := b.Store.reclamarObjetosPrivados(ctx, lote, reintento)
	if err != nil {
		return 0, err
	}
	hechos := 0
	for _, o := range pendientes {
		var soltar soltarMensaje
		switch {
		case claveDeMensajeCompartido.MatchString(o.Clave):
			soltar = b.Store.soltarMensajeCompartido
		case claveDeMensajePropio.MatchString(o.Clave):
			soltar = b.Store.soltarClavePropia
		}
		if soltar != nil {
			borrado, err := b.pasarMensaje(ctx, o, soltar)
			if err != nil {
				return hechos, err
			}
			if borrado {
				hechos++
			}
			continue
		}
		if err := borrarObjetoPrivado(ctx, b.Almacen, o); err != nil {
			if ctx.Err() != nil {
				return hechos, ctx.Err()
			}
			// Sin la clave: solo la organización. La clave no dice de quién era,
			// pero no hace falta en el log.
			b.log().ErrorContext(ctx, "supresión: no se pudo borrar un objeto cifrado", "tenant", o.Slug, "error", err)
			if e := b.Store.anotarFalloObjetoPrivado(ctx, o, err); e != nil {
				return hechos, e
			}
			continue
		}
		if err := b.Store.cerrarObjetoPrivado(ctx, o); err != nil {
			return hechos, err
		}
		hechos++
	}
	if hechos > 0 {
		b.log().InfoContext(ctx, "supresión: objetos cifrados borrados del almacén", "borrados", hechos)
	}
	return hechos, nil
}

// soltarMensaje resuelve en la base una fila de la cola con un .eml y borra el
// objeto si toca: soltarMensajeCompartido o soltarClavePropia.
type soltarMensaje func(context.Context, AlmacenDeObjetosPrivados, ObjetoPrivadoPorBorrar) (accionMensajeCompartido, error)

// pasarMensaje resuelve una fila de la cola con un .eml, compartido o propio, con
// `soltar`, y dice si borró el objeto. Como con los de la entrada privada, un fallo
// se queda en la cola con su error; solo devuelve error si no puede ni anotarlo (o
// se cancela ctx).
func (b BorradoDeObjetosPrivados) pasarMensaje(ctx context.Context, o ObjetoPrivadoPorBorrar, soltar soltarMensaje) (bool, error) {
	accion, err := soltar(ctx, b.Almacen, o)
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		b.log().ErrorContext(ctx, "mail: no se pudo borrar un .eml que nadie usa", "tenant", o.Slug, "error", err)
		return false, b.Store.anotarFalloObjetoPrivado(ctx, o, err)
	}
	switch accion {
	case corregirMensaje:
		// Un contador más bajo que los mensajes que lo usan: algo restó de más (una
		// copia IMAP de antes del 2026-12-14 no sumaba). Se ha corregido y no se ha
		// borrado nada, pero hay que saberlo.
		b.log().WarnContext(ctx, "mail: un .eml compartido en cero lo usaban mensajes; contador corregido", "tenant", o.Slug)
	case esperarMensaje:
		b.log().InfoContext(ctx, "mail: un .eml sin mensajes lo retiene una captura, una retención legal o una fusión en curso; se volverá a mirar", "tenant", o.Slug)
	case dejarMensaje, borrarMensaje:
	}
	return accion == borrarMensaje, nil
}

func (b BorradoDeObjetosPrivados) log() *slog.Logger {
	if b.Log != nil {
		return b.Log
	}
	return slog.Default()
}

// reclamarObjetosPrivados marca un intento en hasta `lote` filas que no se han
// intentado en `reintento` y las devuelve. SKIP LOCKED: dos réplicas no reclaman
// la misma fila a la vez.
func (s *Store) reclamarObjetosPrivados(ctx context.Context, lote int, reintento time.Duration) ([]ObjetoPrivadoPorBorrar, error) {
	var out []ObjetoPrivadoPorBorrar
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			UPDATE mail_private_purge_objects o SET attempts = o.attempts + 1, last_attempt_at = now()
			WHERE (o.slug, o.key) IN (
			    SELECT slug, key FROM mail_private_purge_objects
			    WHERE last_attempt_at IS NULL OR last_attempt_at < now() - $2::interval
			    ORDER BY last_attempt_at NULLS FIRST, queued_at
			    LIMIT $1 FOR UPDATE SKIP LOCKED)
			RETURNING o.slug, o.key`, lote, fmt.Sprintf("%d seconds", int(reintento.Seconds())))
		if err != nil {
			return fmt.Errorf("store: reclamar objetos privados: %w", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (ObjetoPrivadoPorBorrar, error) {
			var o ObjetoPrivadoPorBorrar
			return o, row.Scan(&o.Slug, &o.Clave)
		})
		return err
	})
	return out, err
}

// soltarMensajeCompartido resuelve una fila de la cola con un .eml compartido, en
// una transacción: bloquea su fila de blob_refs (un mensaje nuevo con el mismo
// contenido espera, y si el objeto se borra su referencia no encuentra la fila y el
// mensaje no entra, en vez de apuntar a un objeto borrado), cuenta los mensajes que
// lo usan y mira si una captura lo retiene si el contador está en cero, y borra el
// objeto y la fila solo si decidirMensajeCompartido lo dice. La fila de la cola sale
// en la misma transacción, salvo si hay que esperar a la captura; si el almacén
// falla, no sale nada y se reintenta.
func (s *Store) soltarMensajeCompartido(ctx context.Context, almacen AlmacenDeObjetosPrivados, o ObjetoPrivadoPorBorrar) (accionMensajeCompartido, error) {
	t, err := tenancy.New(o.Slug)
	if err != nil || !claveDeMensajeCompartido.MatchString(o.Clave) {
		return dejarMensaje, ErrObjetoPrivadoInvalido
	}
	var accion accionMensajeCompartido
	err = s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var refs int
		var usos int64
		var retenido bool
		err := tx.QueryRow(ctx, `SELECT refs FROM blob_refs WHERE key = $1 FOR UPDATE`, o.Clave).Scan(&refs)
		existe := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("store: bloquear blob: %w", err)
		}
		if existe && refs == 0 {
			if err := tx.QueryRow(ctx, `SELECT mail_blob_compartido_usos($1), mail_private_storage_retains_blob($1)`,
				o.Clave).Scan(&usos, &retenido); err != nil {
				return fmt.Errorf("store: usos del blob: %w", err)
			}
		}
		accion = decidirMensajeCompartido(existe, refs, usos, retenido)
		switch accion {
		case borrarMensaje:
			// Las claves compartidas son absolutas: la organización no cambia dónde
			// está el objeto, solo con qué almacén se habla.
			if err := almacen.Delete(ctx, t, o.Clave); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM blob_refs WHERE key = $1 AND refs = 0`, o.Clave); err != nil {
				return fmt.Errorf("store: cerrar blob: %w", err)
			}
		case corregirMensaje:
			if _, err := tx.Exec(ctx, `UPDATE blob_refs SET refs = $2 WHERE key = $1`, o.Clave, usos); err != nil {
				return fmt.Errorf("store: corregir blob: %w", err)
			}
		case esperarMensaje:
			// La fila de la cola se queda: reclamarObjetosPrivados la devuelve
			// pasado el reintento.
			return nil
		case dejarMensaje:
		}
		_, err = tx.Exec(ctx, `DELETE FROM mail_private_purge_objects WHERE slug = $1 AND key = $2`, o.Slug, o.Clave)
		return err
	})
	return accion, err
}

// encolarClavesPropiasLibres pasa a la cola hasta `lote` claves propias anotadas
// (mail_claves_propias_retenidas) que ya no retiene ninguna captura, y las quita de
// la anotación en la misma sentencia. Devuelve cuántas entraron en la cola. Lo hace
// el trabajador y no un disparador de la captura: una purga que anota mientras otra
// transacción borra la captura ve la captura y la anota, y el disparador no ve la
// anotación aún sin confirmar; la pasada siguiente sí. SKIP LOCKED: dos réplicas no
// se llevan la misma.
func (s *Store) encolarClavesPropiasLibres(ctx context.Context, lote int) (int, error) {
	var n int
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			WITH libres AS (
			    SELECT p.slug, p.key FROM mail_claves_propias_retenidas p
			    WHERE NOT mail_private_storage_retains_blob(p.key)
			    ORDER BY p.desde LIMIT $1 FOR UPDATE SKIP LOCKED
			), saldadas AS (
			    DELETE FROM mail_claves_propias_retenidas p USING libres l
			    WHERE p.slug = l.slug AND p.key = l.key
			    RETURNING p.slug, p.key
			)
			INSERT INTO mail_private_purge_objects (slug, key) SELECT slug, key FROM saldadas
			ON CONFLICT (slug, key) DO NOTHING`, lote)
		if err != nil {
			return fmt.Errorf("store: encolar las claves propias libres: %w", err)
		}
		n = int(tag.RowsAffected())
		return nil
	})
	return n, err
}

// soltarClavePropia resuelve una fila de la cola con una clave propia, en una
// transacción: cuenta los mensajes de todas las organizaciones y los envíos de la
// cola de salida que la usan, mira si una captura la retiene y si una retención legal
// alcanza a su cuenta, con los nombres de hoy de su organización (o si está a mitad
// de una fusión: entonces espera), y borra el objeto solo si decidirClavePropia lo
// dice. Con un
// uso, la fila sale de la cola sin borrar nada; si hay que esperar, se queda. No hay
// fila que bloquear, ni hace falta: una clave propia sin mensajes ya no la puede usar
// nadie nuevo (cada envío sube la suya y una copia IMAP parte de un mensaje vivo).
func (s *Store) soltarClavePropia(ctx context.Context, almacen AlmacenDeObjetosPrivados, o ObjetoPrivadoPorBorrar) (accionMensajeCompartido, error) {
	t, err := tenancy.New(o.Slug)
	partes := claveDeMensajePropio.FindStringSubmatch(o.Clave)
	if err != nil || partes == nil {
		return dejarMensaje, ErrObjetoPrivadoInvalido
	}
	cuenta, err := uuid.Parse(partes[1])
	if err != nil {
		return dejarMensaje, ErrObjetoPrivadoInvalido
	}
	var accion accionMensajeCompartido
	err = s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var usos, salientes int64
		var retenida bool
		if err := tx.QueryRow(ctx, `SELECT mail_blob_compartido_usos($1),
			(SELECT count(*) FROM outbound WHERE blob_key = $1), mail_private_storage_retains_blob($1)`,
			o.Clave).Scan(&usos, &salientes, &retenida); err != nil {
			return fmt.Errorf("store: usos de la clave propia: %w", err)
		}
		retencion, err := retencionDeLaCuenta(ctx, tx, o.Slug, cuenta)
		if err != nil {
			return err
		}
		accion = decidirClavePropia(usos+salientes, retenida, retencion)
		switch accion {
		case borrarMensaje:
			if err := almacen.Delete(ctx, t, o.Clave); err != nil {
				return err
			}
			// Borrado el objeto, la anotación de dónde estaba (mail 0052) ya no le
			// sirve a nadie, como en el barrido de Drive: ningún mensaje la usa y
			// una clave propia no se reutiliza. Solo la que apunta adonde se acaba
			// de borrar: una que nombra otra organización dice que el objeto está
			// en otro sitio, y una sin organización, que no se sabe; esas se quedan.
			// Sin esto la tabla solo crecería y su bajada se negaría para siempre.
			if _, err := tx.Exec(ctx, `DELETE FROM mail_prefijo_real WHERE key = $1 AND organizacion = $2`, o.Clave, o.Slug); err != nil {
				return fmt.Errorf("store: olvidar el prefijo real de la clave borrada: %w", err)
			}
		case esperarMensaje:
			// La fila de la cola se queda: reclamarObjetosPrivados la devuelve
			// pasado el reintento.
			return nil
		case dejarMensaje, corregirMensaje:
		}
		_, err = tx.Exec(ctx, `DELETE FROM mail_private_purge_objects WHERE slug = $1 AND key = $2`, o.Slug, o.Clave)
		return err
	})
	return accion, err
}

// retencionDeLaCuenta dice si una retención legal activa alcanza al correo de
// `cuenta`, en la organización bajo la que se purgó (`slug`) y, si una fusión la
// movió después, también en la suya de ahora: lo mismo que leen la purga del tenant y
// la supresión (pg.ActiveLegalHolds). Cada organización se sigue por sus nombres de
// ahora (pg.SucesoresDelAmbito), como el barrido de Drive: una fusión mueve
// legal_holds al destino, y con la cuenta ya borrada el slug anotado puede ser el de
// un origen retirado que ya no tiene ninguna. Con una fusión en curso se espera.
func retencionDeLaCuenta(ctx context.Context, tx pgx.Tx, slug string, cuenta uuid.UUID) (bool, error) {
	var tenant, sujeto string
	err := tx.QueryRow(ctx, `SELECT tenant, subject FROM accounts WHERE id = $1`, cuenta).Scan(&tenant, &sujeto)
	conocida := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, fmt.Errorf("store: cuenta de la clave propia: %w", err)
	}
	organizaciones := []string{slug}
	if conocida && tenant != slug {
		organizaciones = append(organizaciones, tenant)
	}
	q := consultaDeRetencion{
		sucesores:   func(org string) ([]string, bool, error) { return pg.SucesoresDelAmbito(ctx, tx, org) },
		retenciones: func(org string) (pg.LegalHolds, error) { return pg.ActiveLegalHolds(ctx, tx, org) },
	}
	return q.retenida(organizaciones, sujeto, conocida)
}

// consultaDeRetencion es lo que retenida necesita de la base: los nombres de hoy de
// una organización y si está a mitad de una fusión, y sus retenciones activas.
type consultaDeRetencion struct {
	sucesores   func(org string) ([]string, bool, error)
	retenciones func(org string) (pg.LegalHolds, error)
}

// retenida dice si hay que esperar antes de borrar la clave propia de `sujeto`
// (conocida=false: la cuenta ya no existe): una retención activa la alcanza con
// alguno de los nombres que hoy tienen esas organizaciones, o alguna está a mitad de
// una fusión y todavía no se sabe dónde acabarán sus retenciones. En la duda no se
// borra.
func (q consultaDeRetencion) retenida(organizaciones []string, sujeto string, conocida bool) (bool, error) {
	visto := map[string]bool{}
	for _, org := range organizaciones {
		nombres, enFusion, err := q.sucesores(org)
		if err != nil || enFusion {
			return enFusion, err
		}
		for _, nombre := range nombres {
			if visto[nombre] {
				continue
			}
			visto[nombre] = true
			holds, err := q.retenciones(nombre)
			if err != nil {
				return false, err
			}
			if retencionAlcanzaClavePropia(holds, sujeto, conocida) {
				return true, nil
			}
		}
	}
	return false, nil
}

// cerrarObjetoPrivado quita de la cola un objeto ya borrado.
func (s *Store) cerrarObjetoPrivado(ctx context.Context, o ObjetoPrivadoPorBorrar) error {
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM mail_private_purge_objects WHERE slug = $1 AND key = $2`, o.Slug, o.Clave)
		return err
	})
}

// anotarFalloObjetoPrivado deja el error del último intento, recortado a 500
// caracteres (left() cuenta caracteres, no bytes: un error de S3 puede traer texto
// no ASCII).
func (s *Store) anotarFalloObjetoPrivado(ctx context.Context, o ObjetoPrivadoPorBorrar, causa error) error {
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE mail_private_purge_objects SET last_error = left($3, 500) WHERE slug = $1 AND key = $2`,
			o.Slug, o.Clave, strings.TrimSpace(causa.Error()))
		return err
	})
}
