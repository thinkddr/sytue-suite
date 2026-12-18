// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// Candidatos a huérfano (migración 0022): las claves COMPARTIDAS que una fila dejó
// de usar y, desde la 0051, las propias que deja la purga de lo muerto de una
// persona que se va. Las anota quien suelta la clave; las lee y las borra el
// mantenimiento.

// AnotarBlobCandidato apunta una clave compartida que una fila dejó de usar.
// Idempotente; conserva la fecha de la primera anotación.
//
// Toma antes el cerrojo de la cola en compartido (migración 0052), como el
// disparador de la baja: si el barrido está sacando de la cola una clave que vio
// en uso —quizá esta, por la fila que la papelera acaba de purgar—, esto espera a
// que termine con esa clave (milisegundos: el barrido no borra del almacén con el
// cerrojo) y anota después. Sin él, el INSERT chocaba con la fila que el barrido
// tenía bloqueada, no hacía nada, y el barrido la sacaba de la cola: la clave se
// quedaba sin nadie que la borrara.
func (s *Store) AnotarBlobCandidato(ctx context.Context, key string) error {
	return s.pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT drive_blobs_candidatos_al_soltar()`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO blobs_candidatos (storage_key) VALUES ($1) ON CONFLICT DO NOTHING`, key)
		return err
	})
}

// OlvidarBlobCandidato retira una clave de los candidatos: alguien la vuelve a
// usar. Si el barrido la está procesando en ese momento, ESPERA a que acabe
// (la fila está bloqueada) y así quien reutiliza sabe, al volver, si el objeto
// sobrevivió: por eso se comprueba la existencia DESPUÉS de llamar aquí.
func (s *Store) OlvidarBlobCandidato(ctx context.Context, key string) error {
	return s.pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM blobs_candidatos WHERE storage_key = $1`, key)
		return err
	})
}

// BlobCandidato es una clave anotada para el barrido de huérfanos. Las
// compartidas (shared/…) no llevan organización: su clave ya es absoluta. Las
// propias las encola la purga de lo muerto de una persona que se va (migración
// 0051) con la organización de la fila que la soltó, que no cambia aunque la
// organización se renombre o se fusione después.
//
// Almacen es bajo qué organización está el objeto, y lo resuelve el barrido
// (migración 0052): si la fila llegó a esa organización por una fusión, el objeto
// sigue bajo el nombre del origen (blobs_prefijo_real). Vacío en las compartidas.
type BlobCandidato struct {
	Clave        string
	Organizacion string
	Almacen      string
}

// Propia dice si la clave es relativa a una organización (tenants/<slug>/…).
func (c BlobCandidato) Propia() bool { return c.Organizacion != "" }

// PersonaDeBaja es de quién era una clave que soltó la baja o la supresión de una
// persona (blobs_candidatos_personas): la organización en la que estaba y la
// persona. El barrido le mira la retención legal antes de borrar.
type PersonaDeBaja struct {
	Organizacion string
	Persona      string
}

// accionCandidato es lo que el barrido hace con un candidato.
type accionCandidato int

const (
	// borrarCandidato: nadie lo usa; se borra el objeto y luego la fila.
	borrarCandidato accionCandidato = iota
	// soltarCandidato: alguien lo usa; sale de la cola sin tocar el objeto.
	soltarCandidato
	// aplazarCandidato: alguien de quien era está bajo retención legal, o su
	// organización está a mitad de una fusión; se queda en la cola, al final, y
	// se vuelve a mirar en otro barrido.
	aplazarCandidato
	// apartarCandidato: nadie lo usa ni lo retiene, pero no se sabe bajo qué
	// organización está el objeto (blobs_prefijo_real con organización NULL), ni
	// el almacén lo ha resuelto (buscarAlmacen). No se borra: se queda en la cola
	// con sin_almacen, fuera de las pasadas, y se cuenta
	// (Store.CandidatosSinAlmacen).
	apartarCandidato
	// dejarCandidato: no se toca en esta pasada; la siguiente lo vuelve a mirar.
	// Lo decide el barrido cuando no puede sacar de la cola con seguridad algo
	// que ve en uso (soltarConCerrojo) o el almacén no contesta (buscarAlmacen).
	dejarCandidato
)

// vistaDeCandidato es lo que el barrido sabe de un candidato antes de decidir.
type vistaDeCandidato struct {
	// enUso: alguna fila usa la clave.
	enUso bool
	// esperar: alguien de quien era está en retención, o una de sus
	// organizaciones está a mitad de una fusión.
	esperar bool
	// sinAlmacen: es propia y no se sabe bajo qué organización está su objeto.
	sinAlmacen bool
	// almacen: bajo qué organización está el objeto de una propia.
	almacen string
}

// decidirCandidato decide qué hacer con un candidato. Una clave en uso no se borra
// NUNCA, tampoco con la retención levantada; una que hay que esperar (retenida)
// espera, sea propia o compartida: desde el 2026-10-16 una compartida es por
// organización y puede ser solo de quien se fue. Y una de la que no se sabe dónde
// está su objeto no se borra en ningún sitio: en la duda no se borra.
func decidirCandidato(v vistaDeCandidato) accionCandidato {
	switch {
	case v.enUso:
		return soltarCandidato
	case v.esperar:
		return aplazarCandidato
	case v.sinAlmacen:
		return apartarCandidato
	default:
		return borrarCandidato
	}
}

// consultaDeCandidato es lo que el barrido pregunta a la base sobre un candidato
// que ninguna fila usa con su misma clave. Va en funciones para que la decisión se
// pruebe sin base.
type consultaDeCandidato struct {
	// sucesores: con qué nombres se busca hoy lo de una organización
	// (pg.SucesoresDelAmbito) y si está a mitad de una fusión.
	sucesores func(organizacion string) ([]string, bool, error)
	// enUsoEn: si algo de esas organizaciones usa la clave (blobReferenced, que
	// cuenta también los cifrados).
	enUsoEn func(organizaciones []string, clave string) (bool, error)
	// retenidaEn: si hay una retención activa sobre la persona o sobre toda la
	// organización con alguno de esos nombres. Con persona vacía, solo la de toda
	// la organización.
	retenidaEn func(organizaciones []string, persona string) (bool, error)
	// prefijo: lo que anotó una fusión sobre dónde está el objeto de una clave
	// propia (blobs_prefijo_real). anotada=false: ninguna fusión la movió y está
	// bajo la organización de la fila; con anotada y organización vacía, no se sabe.
	prefijo func(clave string) (organizacion string, anotada bool, err error)
}

// almacenDe dice bajo qué organización está el objeto de una clave propia que
// soltó una fila de `organizacion`, con lo que anotó la fusión: si nada, bajo la
// de la fila, porque solo una fusión mueve filas de una organización a otra; si
// una organización, bajo esa; si NULL, no se sabe (seguro=false).
func almacenDe(organizacion, anotado string, anotada bool) (almacen string, seguro bool) {
	switch {
	case !anotada:
		return organizacion, true
	case anotado != "":
		return anotado, true
	default:
		return "", false
	}
}

// mirar dice si un candidato está en uso dentro de su organización, si hay que
// esperar para borrarlo y, si es propio, bajo qué organización está su objeto. Lo
// retenido no se borra: ni la clave propia de quien está en retención, ni la
// compartida que soltó su baja, ni la de cualquiera de las personas que la
// soltaron. Las retenciones se buscan con el nombre que la organización tiene
// ahora, porque una fusión o un renombrado mueven legal_holds y no el objeto; y con
// una fusión en curso se espera. Una compartida sin personas (la que suelta la
// papelera, que ya miró la retención del fichero antes de purgarlo) no pregunta
// nada.
//
// Si el objeto de una propia está bajo otra organización (la fila llegó por una
// fusión), el uso se mira también con los nombres de esa: lo que queda de ella, un
// cifrado por ejemplo, ha pasado a su sucesora.
func (q consultaDeCandidato) mirar(c BlobCandidato, personas []PersonaDeBaja) (v vistaDeCandidato, err error) {
	if c.Propia() {
		anotado, anotada, err := q.prefijo(c.Clave)
		if err != nil {
			return vistaDeCandidato{}, err
		}
		almacen, seguro := almacenDe(c.Organizacion, anotado, anotada)
		v.almacen, v.sinAlmacen = almacen, !seguro
		organizaciones := []string{c.Organizacion}
		if seguro && almacen != c.Organizacion {
			organizaciones = append(organizaciones, almacen)
		}
		for _, org := range organizaciones {
			nombres, enFusion, err := q.sucesores(org)
			if err != nil || enFusion {
				return vistaDeCandidato{esperar: enFusion}, err
			}
			if enUso, err := q.enUsoEn(nombres, c.Clave); err != nil || enUso {
				return vistaDeCandidato{enUso: enUso}, err
			}
		}
		if len(personas) == 0 {
			// Una propia sin persona no debería existir (las dos filas se anotan
			// juntas); si la hay, al menos la retención de toda la organización.
			personas = []PersonaDeBaja{{Organizacion: c.Organizacion}}
		}
	}
	for _, p := range personas {
		nombres, enFusion, err := q.sucesores(p.Organizacion)
		if err != nil || enFusion {
			return vistaDeCandidato{esperar: enFusion}, err
		}
		if retenida, err := q.retenidaEn(nombres, p.Persona); err != nil || retenida {
			return vistaDeCandidato{esperar: retenida}, err
		}
	}
	return v, nil
}

// AlmacenDelBarrido es lo que el barrido necesita del almacén de objetos.
type AlmacenDelBarrido struct {
	// Borrar borra el objeto de un candidato: una compartida por su clave, una
	// propia bajo c.Almacen.
	Borrar func(ctx context.Context, c BlobCandidato) error
	// Existe dice si hay un objeto con `clave` bajo `organizacion`. Con él, el
	// barrido busca dónde está el objeto de una clave propia dudosa antes de
	// apartarla (migración 0052); sin él, la aparta sin buscar.
	Existe func(ctx context.Context, organizacion, clave string) (bool, error)
}

// ResultadoDelBarrido es lo que hizo una pasada del barrido.
type ResultadoDelBarrido struct {
	// Borrados: objetos borrados del almacén.
	Borrados int
	// EnEspera: claves en uso que no salieron de la cola porque en ese momento
	// alguien estaba soltando claves (el cerrojo de la cola). Siguen en la cola
	// para la pasada siguiente; si no bajan nunca, alguien tiene el cerrojo
	// cogido sin soltarlo.
	EnEspera int
}

// PurgarBlobsCandidatos recorre hasta `limit` candidatos anotados antes de
// `antesDe` y, para cada uno, decide con la referencia GLOBAL —todas las
// organizaciones, bajo el mantenimiento— si sigue en uso, y luego con
// consultaDeCandidato.mirar si lo usa algo de su organización, hay que esperar por
// una retención o no se sabe dónde está su objeto. Los que nadie usa se entregan a
// AlmacenDelBarrido.Borrar DENTRO de la transacción que bloquea su fila, para que
// nadie pueda reutilizar la clave mientras se está borrando (OlvidarBlobCandidato
// espera a esa fila).
//
// Cada candidato va en su propia transacción: la fila bloqueada y, si hace falta,
// el cerrojo de la cola duran lo que dura ese candidato, no la pasada entera. Así
// quien suelta claves —una petición que purga la papelera, una baja con
// lock_timeout— espera como mucho a una clave, no a doscientos borrados del
// almacén.
//
// El cerrojo de la cola (migración 0052) solo se toma para SACAR de la cola una
// clave que se ve en uso: es lo único que puede perder una clave, si quien la usa
// la está soltando en ese momento (su borrado aún no se ve y su anotación choca
// con la fila bloqueada). Quien suelta claves lo tiene en compartido hasta que su
// transacción termina; el barrido lo pide en exclusiva sin esperar y vuelve a
// mirar con él: si no está libre, o la clave ya no está en uso, la deja como está
// para la pasada siguiente. Borrar no lo necesita: solo se borra lo que no usa
// ninguna fila, y quien suelta una clave la estaba usando. El barrido nunca espera
// por el cerrojo, y nadie toma otro: no hay interbloqueo posible.
func (s *Store) PurgarBlobsCandidatos(ctx context.Context, antesDe time.Time, limit int, almacen AlmacenDelBarrido) (ResultadoDelBarrido, error) {
	var r ResultadoDelBarrido
	if limit <= 0 {
		limit = 200
	}
	var lote []BlobCandidato
	if err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var err error
		lote, err = listarCandidatos(ctx, tx, antesDe, limit)
		return err
	}); err != nil {
		return r, err
	}
	for _, c := range lote {
		hecho, err := s.pasarCandidato(ctx, c, antesDe, almacen)
		if err != nil {
			return r, err
		}
		switch hecho {
		case candidatoBorrado:
			r.Borrados++
		case candidatoEnEspera:
			r.EnEspera++
		case candidatoSinBorrar:
		}
	}
	return r, nil
}

// resultadoDeCandidato es lo que una pasada hizo con un candidato.
type resultadoDeCandidato int

const (
	candidatoSinBorrar resultadoDeCandidato = iota
	candidatoBorrado
	candidatoEnEspera
)

// pasarCandidato decide y aplica, en una transacción, lo que toca a un candidato.
func (s *Store) pasarCandidato(ctx context.Context, c BlobCandidato, antesDe time.Time, almacen AlmacenDelBarrido) (resultadoDeCandidato, error) {
	hecho := candidatoSinBorrar
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		sigue, err := bloquearCandidato(ctx, tx, c, antesDe)
		if err != nil || !sigue {
			return err
		}
		q := consultaEn(ctx, tx)
		v, err := mirarCandidato(ctx, tx, q, c)
		if err != nil {
			return err
		}
		accion := decidirCandidato(v)
		switch accion {
		case soltarCandidato:
			if accion, err = soltarConCerrojo(ctx, tx, q, c); err != nil {
				return err
			}
			if accion == dejarCandidato {
				hecho = candidatoEnEspera
			}
		case apartarCandidato:
			if v.almacen, accion, err = buscarAlmacen(ctx, tx, q, c, almacen.Existe); err != nil {
				return err
			}
		case borrarCandidato, aplazarCandidato, dejarCandidato:
		}
		c.Almacen = v.almacen
		borrado, err := aplicarCandidato(ctx, tx, c, accion, almacen.Borrar)
		if borrado {
			hecho = candidatoBorrado
		}
		return err
	})
	return hecho, err
}

// soltarConCerrojo decide si un candidato que se ve en uso sale de la cola: solo
// con el cerrojo de la cola en exclusiva y si, con él, sigue en uso. Sin el
// cerrojo, alguien está soltando claves y quizá esta: se deja. Con él, quien la
// soltaba ya terminó y su borrado se ve; si ya no está en uso, también se deja,
// y la pasada siguiente la decide.
func soltarConCerrojo(ctx context.Context, tx pgx.Tx, q consultaDeCandidato, c BlobCandidato) (accionCandidato, error) {
	var libre bool
	if err := tx.QueryRow(ctx, `SELECT drive_blobs_candidatos_al_sacar()`).Scan(&libre); err != nil {
		return dejarCandidato, fmt.Errorf("store: cerrojo de la cola: %w", err)
	}
	if !libre {
		return dejarCandidato, nil
	}
	v, err := mirarCandidato(ctx, tx, q, c)
	if err != nil {
		return dejarCandidato, err
	}
	if decidirCandidato(v) != soltarCandidato {
		return dejarCandidato, nil
	}
	return soltarCandidato, nil
}

// buscarAlmacen pregunta al almacén dónde está el objeto de una clave propia
// dudosa: bajo la organización de la fila o bajo alguno de los nombres que se
// fusionaron en ella (drive_nombres_anteriores), los únicos sitios donde pudo
// subirse. Si está bajo uno solo, se borra ahí; si no está en ninguno o está en
// varios, se aparta. Si el almacén no contesta, o el nombre bajo el que está sigue a mitad
// de una fusión o algo suyo la usa, no se toca y se vuelve a mirar en otra pasada.
func buscarAlmacen(ctx context.Context, tx pgx.Tx, q consultaDeCandidato, c BlobCandidato,
	existe func(ctx context.Context, organizacion, clave string) (bool, error),
) (string, accionCandidato, error) {
	if existe == nil {
		return "", apartarCandidato, nil
	}
	var anteriores []string
	if err := tx.QueryRow(ctx, `SELECT drive_nombres_anteriores($1)`, c.Organizacion).Scan(&anteriores); err != nil {
		return "", dejarCandidato, fmt.Errorf("store: nombres anteriores: %w", err)
	}
	donde, ok, err := almacenUnico(append([]string{c.Organizacion}, anteriores...), func(org string) (bool, error) {
		return existe(ctx, org, c.Clave)
	})
	switch {
	case err != nil:
		return "", dejarCandidato, nil //nolint:nilerr // el almacén no contesta: otra pasada
	case !ok:
		return "", apartarCandidato, nil
	case donde == c.Organizacion:
		return donde, borrarCandidato, nil
	}
	nombres, enFusion, err := q.sucesores(donde)
	if err != nil || enFusion {
		return "", dejarCandidato, err
	}
	if enUso, err := q.enUsoEn(nombres, c.Clave); err != nil || enUso {
		return "", dejarCandidato, err
	}
	return donde, borrarCandidato, nil
}

// almacenUnico dice bajo cuál de `posibles` está el objeto de una clave, con
// `existe`: el único donde está. Si no está en ninguno, o está en más de uno (dos
// objetos con el mismo nombre relativo), no se sabe: en la duda no se borra. Un
// fallo del almacén se devuelve tal cual.
func almacenUnico(posibles []string, existe func(org string) (bool, error)) (almacen string, ok bool, err error) {
	for _, org := range posibles {
		hay, err := existe(org)
		if err != nil {
			return "", false, err
		}
		if !hay {
			continue
		}
		if almacen != "" {
			return "", false, nil
		}
		almacen = org
	}
	return almacen, almacen != "", nil
}

// consultaEn es consultaDeCandidato sobre una transacción de mantenimiento.
func consultaEn(ctx context.Context, tx pgx.Tx) consultaDeCandidato {
	return consultaDeCandidato{
		sucesores: func(org string) ([]string, bool, error) { return pg.SucesoresDelAmbito(ctx, tx, org) },
		enUsoEn: func(orgs []string, clave string) (bool, error) {
			for _, org := range orgs {
				if enUso, err := blobReferenced(ctx, tx, org, clave); err != nil || enUso {
					return enUso, err
				}
			}
			return false, nil
		},
		retenidaEn: func(orgs []string, persona string) (bool, error) {
			return retencionActivaTx(ctx, tx, orgs, persona)
		},
		prefijo: func(clave string) (string, bool, error) { return prefijoAnotado(ctx, tx, clave) },
	}
}

// prefijoAnotado lee lo que anotó una fusión sobre dónde está el objeto de una
// clave propia (blobs_prefijo_real, migración 0052).
func prefijoAnotado(ctx context.Context, tx pgx.Tx, clave string) (organizacion string, anotada bool, err error) {
	var org *string
	err = tx.QueryRow(ctx, `SELECT organizacion FROM blobs_prefijo_real WHERE storage_key = $1`, clave).Scan(&org)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", false, nil
	case err != nil:
		return "", false, fmt.Errorf("store: prefijo de la clave: %w", err)
	case org == nil:
		return "", true, nil
	}
	return *org, true, nil
}

// CandidatosSinAlmacen cuenta las claves propias que el barrido ha apartado porque
// no se sabe bajo qué organización está su objeto (migración 0052). No se borran:
// las decide alguien a mano (docs/operations.md).
func (s *Store) CandidatosSinAlmacen(ctx context.Context) (int, error) {
	var n int
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM blobs_candidatos WHERE sin_almacen IS NOT NULL`).Scan(&n)
	})
	return n, err
}

// mirarCandidato junta lo que el barrido sabe de un candidato: si alguna fila usa
// su clave en cualquier organización y, si no, lo que diga consultaDeCandidato.mirar
// con las personas que lo soltaron.
func mirarCandidato(ctx context.Context, tx pgx.Tx, q consultaDeCandidato, c BlobCandidato) (vistaDeCandidato, error) {
	// La fuente retenida de la bóveda también lo usa: lo importa de aquí aunque el
	// fichero ya se haya purgado (ver blobReferenced), salvo que su captura se haya
	// retirado (capturasQueRetienen, 0053). Para una clave propia la pregunta
	// global es de más —la misma cadena en otra organización es otro objeto—, y eso
	// solo puede conservar de más.
	var enUso bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM files         WHERE storage_key = $1)
		    OR EXISTS (SELECT 1 FROM file_versions WHERE storage_key = $1)
		    OR EXISTS (SELECT 1 FROM `+capturasQueRetienen+` r WHERE r.storage_key = $1)`, c.Clave).Scan(&enUso); err != nil {
		return vistaDeCandidato{}, fmt.Errorf("store: referencia global: %w", err)
	}
	if enUso {
		return vistaDeCandidato{enUso: true}, nil
	}
	// Las personas de la CLAVE, de cualquier organización, y no solo las de este
	// candidato: tras una fusión, el mismo objeto puede estar en la cola dos veces
	// (lo soltó una baja en el origen antes de fusionar y otra en el destino
	// después), y la retención de cualquiera de ellas lo frena. Con dos objetos
	// distintos con la misma clave relativa, conserva de más.
	rows, err := tx.Query(ctx, `SELECT organizacion, persona FROM blobs_candidatos_personas
		 WHERE storage_key = $1 ORDER BY organizacion, persona`, c.Clave)
	if err != nil {
		return vistaDeCandidato{}, fmt.Errorf("store: personas del candidato: %w", err)
	}
	personas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PersonaDeBaja, error) {
		var p PersonaDeBaja
		err := row.Scan(&p.Organizacion, &p.Persona)
		return p, err
	})
	if err != nil {
		return vistaDeCandidato{}, fmt.Errorf("store: personas del candidato: %w", err)
	}
	v, err := q.mirar(c, personas)
	if err != nil {
		return vistaDeCandidato{}, fmt.Errorf("store: retención o uso del candidato: %w", err)
	}
	return v, nil
}

// listarCandidatos lee, sin bloquearlos, hasta `limit` candidatos anotados antes
// de `antesDe`, los más antiguos primero, sin los apartados por no saber dónde está
// su objeto. Cada uno se bloquea después en su propia transacción
// (bloquearCandidato).
func listarCandidatos(ctx context.Context, tx pgx.Tx, antesDe time.Time, limit int) ([]BlobCandidato, error) {
	rows, err := tx.Query(ctx, `
		SELECT storage_key, coalesce(organizacion, '') FROM blobs_candidatos
		 WHERE desde < $1 AND sin_almacen IS NULL
		 ORDER BY desde
		 LIMIT $2`, antesDe, limit)
	if err != nil {
		return nil, fmt.Errorf("store: candidatos: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BlobCandidato, error) {
		var c BlobCandidato
		err := row.Scan(&c.Clave, &c.Organizacion)
		return c, err
	})
}

// bloquearCandidato bloquea la fila de un candidato si sigue en la cola, vencido y
// sin apartar. SKIP LOCKED: si la tiene otro barrido, o quien la está soltando o
// reutilizando, se salta. Dice si la bloqueó.
func bloquearCandidato(ctx context.Context, tx pgx.Tx, c BlobCandidato, antesDe time.Time) (bool, error) {
	var sigue bool
	err := tx.QueryRow(ctx, `
		SELECT true FROM blobs_candidatos
		 WHERE storage_key = $1 AND organizacion IS NOT DISTINCT FROM NULLIF($2, '')
		   AND desde < $3 AND sin_almacen IS NULL
		 FOR UPDATE SKIP LOCKED`, c.Clave, c.Organizacion, antesDe).Scan(&sigue)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: bloquear candidato: %w", err)
	}
	return sigue, nil
}

// aplicarCandidato hace lo decidido con un candidato y dice si borró su objeto.
//
// De quién era una clave (blobs_candidatos_personas) solo se quita cuando su objeto
// se borra: mientras exista, la retención de quien lo soltó lo sigue frenando
// aunque la clave salga de la cola porque alguien la usa y vuelva más tarde desde
// la papelera, sin personas (migración 0052, punto 5).
func aplicarCandidato(ctx context.Context, tx pgx.Tx, c BlobCandidato, accion accionCandidato,
	borrar func(ctx context.Context, c BlobCandidato) error,
) (bool, error) {
	switch accion {
	case dejarCandidato:
		return false, nil
	case aplazarCandidato:
		// Al final de la cola: si se quedara delante, un puñado de claves
		// retenidas taparía al resto (el barrido va por orden de llegada).
		_, err := tx.Exec(ctx, `UPDATE blobs_candidatos SET desde = now()
			 WHERE storage_key = $1 AND organizacion IS NOT DISTINCT FROM NULLIF($2, '')`, c.Clave, c.Organizacion)
		return false, err
	case apartarCandidato:
		// Fuera de las pasadas y a la vista: ni se borra ni se olvida.
		_, err := tx.Exec(ctx, `UPDATE blobs_candidatos SET sin_almacen = now()
			 WHERE storage_key = $1 AND organizacion IS NOT DISTINCT FROM NULLIF($2, '')`, c.Clave, c.Organizacion)
		return false, err
	case borrarCandidato:
		if err := borrar(ctx, c); err != nil {
			return false, nil //nolint:nilerr // el candidato se queda: lo intentará el siguiente barrido, y los demás siguen
		}
		if err := quitarCandidato(ctx, tx, c); err != nil {
			return false, err
		}
		// Borrado el objeto, de quién era y dónde estaba ya no le sirven a nadie,
		// salvo a otro candidato con la misma clave (el mismo objeto encolado dos
		// veces tras una fusión, o el de otra organización con la misma clave
		// relativa): con él, se quedan. Sin esto las dos tablas solo crecerían.
		if _, err := tx.Exec(ctx, `DELETE FROM blobs_candidatos_personas p
			 WHERE p.storage_key = $1 AND NOT EXISTS (SELECT 1 FROM blobs_candidatos c WHERE c.storage_key = $1)`, c.Clave); err != nil {
			return false, err
		}
		_, err := tx.Exec(ctx, `DELETE FROM blobs_prefijo_real
			 WHERE storage_key = $1 AND NOT EXISTS (SELECT 1 FROM blobs_candidatos WHERE storage_key = $1)`, c.Clave)
		return true, err
	case soltarCandidato:
		return false, quitarCandidato(ctx, tx, c)
	}
	return false, fmt.Errorf("store: acción de candidato desconocida: %d", accion)
}

// quitarCandidato quita el candidato de la cola. No toca de quién era la clave:
// ver aplicarCandidato.
func quitarCandidato(ctx context.Context, tx pgx.Tx, c BlobCandidato) error {
	_, err := tx.Exec(ctx, `DELETE FROM blobs_candidatos
		 WHERE storage_key = $1 AND organizacion IS NOT DISTINCT FROM NULLIF($2, '')`, c.Clave, c.Organizacion)
	return err
}
