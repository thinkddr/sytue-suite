// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// La marca de una retirada en el espejo, con su origen y la fila a la que vuelve
// (Rooms 0089), igual para la cuenta entera (matrix_identity_access) y para su
// paso por una organización (matrix_tenant_access). Las decisiones están en
// matrix_lifecycle_orden.go, sin base de datos; aquí solo se leen y se escriben.

// espejoCiclo es una de las dos tablas del espejo y la clave de una fila.
type espejoCiclo struct {
	tabla string
	// insertar crea la fila, activa, si no existe.
	insertar string
	clave    []any
}

func espejoDeCuenta(subject string) espejoCiclo {
	return espejoCiclo{
		tabla:    "matrix_identity_access",
		insertar: `INSERT INTO matrix_identity_access(subject) VALUES($1) ON CONFLICT DO NOTHING`,
		clave:    []any{subject},
	}
}

func espejoDeOrganizacion(tenant, subject string) espejoCiclo {
	return espejoCiclo{
		tabla:    "matrix_tenant_access",
		insertar: `INSERT INTO matrix_tenant_access(tenant,subject,status,version,applied) VALUES($1,$2,'active',0,true) ON CONFLICT DO NOTHING`,
		clave:    []any{tenant, subject},
	}
}

// donde es la condición de la clave, con los parámetros desde $desde.
func (e espejoCiclo) donde(desde int) string {
	if len(e.clave) == 1 {
		return fmt.Sprintf("subject=$%d", desde)
	}
	return fmt.Sprintf("tenant=$%d AND subject=$%d", desde, desde+1)
}

// con devuelve los valores seguidos de la clave, para una consulta que pone la
// condición de la clave detrás de ellos.
func (e espejoCiclo) con(valores ...any) []any { return append(valores, e.clave...) }

// filaTx lee el estado de la fila con el cerrojo dado (filaParaEscribir o
// filaParaLlamar).
func (e espejoCiclo) filaTx(ctx context.Context, tx pgx.Tx, cerrojo string) (filaCiclo, error) {
	var f filaCiclo
	err := tx.QueryRow(ctx, `SELECT status,version,applied FROM `+e.tabla+` WHERE `+e.donde(1)+` `+cerrojo, e.clave...).Scan(&f.estado, &f.version, &f.aplicada)
	return f, err
}

// marcaTx lee la fila con su marca. sellada se calcula aquí, con el xmin de la
// versión de la fila que se lee.
func (e espejoCiclo) marcaTx(ctx context.Context, tx pgx.Tx, cerrojo string) (filaEspejo, error) {
	var f filaEspejo
	var antesEstado, antesOrigen *string
	var antesVersion *int64
	var antesAplicada *bool
	err := tx.QueryRow(ctx, `SELECT status,version,applied,coalesce(marca_origen,''),coalesce(marca_huella=xmin::text,false),
 antes_status,antes_version,antes_applied,antes_origen FROM `+e.tabla+` WHERE `+e.donde(1)+` `+cerrojo, e.clave...).
		Scan(&f.estado, &f.version, &f.aplicada, &f.origen, &f.sellada, &antesEstado, &antesVersion, &antesAplicada, &antesOrigen)
	if err == nil && antesEstado != nil && antesVersion != nil && antesAplicada != nil {
		f.antes = &antesDeMarca{fila: filaCiclo{estado: *antesEstado, version: *antesVersion, aplicada: *antesAplicada}}
		if antesOrigen != nil {
			f.antes.origen = *antesOrigen
		}
	}
	return f, err
}

// valoresDeAntes son antes_status, antes_version, antes_applied y antes_origen
// de una fila: NULL si no se sabe.
func valoresDeAntes(a *antesDeMarca) []any {
	if a == nil {
		return []any{nil, nil, nil, nil}
	}
	var origen any
	if a.origen != "" {
		origen = a.origen
	}
	return []any{a.fila.estado, a.fila.version, a.fila.aplicada, origen}
}

// condicion es cuándo se escribe la fila entera.
type condicion int

const (
	// siempre: quien escribe ya la tiene tomada y ha decidido con ella.
	siempre condicion = iota
	// siSigueSuMarca: la fila sigue exactamente en la marca de la orden y
	// deshacible. Es lo que decidió decidirDeshacer, repetido en la misma
	// escritura: entre la lectura y aquí pudo entrar otra orden.
	siSigueSuMarca
)

// escribirTx escribe la fila entera —estado y marca— y, si queda deshacible, la
// sella con el xmin de esta escritura. Con siSigueSuMarca, o es la orden cuya
// marca se deshace. Devuelve si la escribió.
func (e espejoCiclo) escribirTx(ctx context.Context, tx pgx.Tx, nueva filaEspejo, cuando condicion, o ordenCiclo) (bool, error) {
	var origen any
	if nueva.origen != "" {
		origen = nueva.origen
	}
	args := append([]any{nueva.estado, nueva.version, nueva.aplicada, origen}, valoresDeAntes(nueva.antes)...)
	sql := `UPDATE ` + e.tabla + ` SET status=$1,version=$2,applied=$3,marca_origen=$4,marca_huella=NULL,
 antes_status=$5,antes_version=$6,antes_applied=$7,antes_origen=$8 WHERE ` + e.donde(len(args)+1)
	args = append(args, e.clave...)
	if cuando == siSigueSuMarca {
		sql += fmt.Sprintf(` AND status=$%d AND version=$%d AND NOT applied AND marca_origen='sincrona' AND marca_huella=xmin::text`, len(args)+1, len(args)+2)
		args = append(args, o.estado, o.version)
	}
	return e.sellarTrasTx(ctx, tx, sql+` RETURNING xmin::text`, nueva.sellada, args...)
}

// saltarTx cambia la fila a la que vuelve la marca más nueva que hay encima de la
// de o por antes (saltarSuMarca), si esa sigue deshacible y guarda la de o. Solo
// toca las columnas de antes: el estado no cambia, ni los disparadores de las
// migraciones 0068 y 0074 tienen nada que hacer. Devuelve si la cambió.
func (e espejoCiclo) saltarTx(ctx context.Context, tx pgx.Tx, o ordenCiclo, antes antesDeMarca) (bool, error) {
	args := valoresDeAntes(&antes)
	sql := `UPDATE ` + e.tabla + ` SET antes_status=$1,antes_version=$2,antes_applied=$3,antes_origen=$4 WHERE ` + e.donde(len(args)+1)
	args = append(args, e.clave...)
	n := len(args)
	sql += fmt.Sprintf(` AND version>$%[2]d AND status<>'active' AND NOT applied AND marca_origen='sincrona' AND marca_huella=xmin::text
 AND antes_status=$%[1]d AND antes_version=$%[2]d AND NOT antes_applied AND antes_origen='sincrona' RETURNING xmin::text`, n+1, n+2)
	args = append(args, o.estado, o.version)
	return e.sellarTrasTx(ctx, tx, sql, true, args...)
}

// sellarTrasTx ejecuta una escritura de la fila que devuelve su xmin y, si la
// fila queda deshacible, guarda ese xmin como su huella en la misma transacción
// (que no cambia el xmin: es la misma). Devuelve si escribió.
func (e espejoCiclo) sellarTrasTx(ctx context.Context, tx pgx.Tx, sql string, sellar bool, args ...any) (bool, error) {
	var huella string
	err := tx.QueryRow(ctx, sql, args...).Scan(&huella)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil || !sellar {
		return err == nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE `+e.tabla+` SET marca_huella=$1 WHERE `+e.donde(2), e.con(huella)...)
	return err == nil, err
}

// cederTx es lo que hace una orden que cede ante una fila más nueva f: nada,
// salvo que sea una retirada decidida que se da por entregada sobre una marca
// (cedeSobreMarca). Entonces la marca que haya ahora encima —la que vio, u otra
// más nueva que entró desde que la leyó— pasa a valer como decidida y sin sellar,
// y ya no se deshace: se iría con ella.
func (e espejoCiclo) cederTx(ctx context.Context, tx pgx.Tx, o ordenCiclo, origen OrigenOrden, f filaCiclo) error {
	if !o.cedeSobreMarca(origen, f) {
		return nil
	}
	// Ni status ni applied: los disparadores 0068 y 0074 miran status. Cambiar
	// la marca cambia el xmin, y eso lo ve también una réplica anterior a 0089.
	_, err := tx.Exec(ctx, `UPDATE `+e.tabla+` SET marca_origen='decidida',marca_huella=NULL WHERE `+e.donde(2)+`
 AND version>$1 AND status<>'active' AND NOT applied`, e.con(o.version)...)
	return err
}

// confirmarRetiradaTx deja la marca de una retirada que Synapse ya aplicó sin
// sellar: aplicada, no se deshace nunca.
func (e espejoCiclo) confirmarRetiradaTx(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `UPDATE `+e.tabla+` SET marca_huella=NULL WHERE `+e.donde(1)+` AND marca_huella IS NOT NULL`, e.clave...)
	return err
}

// activarTx confirma una activación que Synapse (o Sytue ID, en una organización)
// ya aplicó: abre la fila y olvida cualquier marca.
func (e espejoCiclo) activarTx(ctx context.Context, tx pgx.Tx, o ordenCiclo) error {
	_, err := e.escribirTx(ctx, tx, filaEspejo{filaCiclo: filaCiclo{estado: o.estado, version: o.version, aplicada: true}}, siempre, o)
	return err
}

// marcaHecha es lo que deja el paso 1 de una retirada para poder deshacerla: la
// fila que vio al marcar, a la que vuelve si la fila ya no guarda ninguna. nil si
// no la vio: la fila ya era su marca (un reintento).
type marcaHecha struct {
	antes *antesDeMarca
}

// marcarTx es el paso 1 de una orden, en la cuenta o en una organización: crea la
// fila si no existe, la toma, decide y, si es una retirada, la marca. Devuelve si
// hay que seguir y, con una retirada, la marca hecha.
//
// Si la fila ya es esta misma marca (un reintento del outbox de una retirada que
// falló), no se reescribe: se perdería a qué fila vuelve.
func marcarTx(ctx context.Context, tx pgx.Tx, e espejoCiclo, orden ordenCiclo, origen OrigenOrden) (bool, marcaHecha, error) {
	if _, err := tx.Exec(ctx, e.insertar, e.clave...); err != nil {
		return false, marcaHecha{}, err
	}
	fila, err := e.marcaTx(ctx, tx, filaParaEscribir)
	if err != nil {
		return false, marcaHecha{}, err
	}
	switch orden.decidir(fila.filaCiclo) {
	case cicloNada:
		return false, marcaHecha{}, e.cederTx(ctx, tx, orden, origen, fila.filaCiclo)
	case cicloConflicto:
		return false, marcaHecha{}, domain.ErrConflict
	case cicloAplicar:
	}
	if !orden.retira() || fila.filaCiclo == orden.marca() {
		return true, marcaHecha{}, nil
	}
	marcada := orden.marcada(origen, fila)
	if _, err := e.escribirTx(ctx, tx, marcada, siempre, orden); err != nil {
		return false, marcaHecha{}, err
	}
	return true, marcaHecha{antes: marcada.antes}, nil
}

// cuentaHumanaDeSynapse abre y cierra en Synapse la cuenta de Rooms de una
// persona. La implementa el cliente de Synapse (matrix.Client); deshacer la
// marca de una retirada síncrona que llegó a cerrarla la necesita, y sin ella la
// marca se queda.
type cuentaHumanaDeSynapse interface {
	AbrirCuentaHumana(ctx context.Context, subject string) error
	CerrarCuentaHumana(ctx context.Context, subject string) error
}

// plazoDeshacerMarca es lo que se espera para deshacer una marca: el cerrojo del
// ciclo, que otra orden de la misma persona puede tener mientras llama a Synapse,
// la fila y, si la orden cerró la cuenta, volver a abrirla en Synapse (el
// cliente espera hasta 15 s cada llamada). Pasado, la marca se queda, que es
// fallar cerrado como antes.
const plazoDeshacerMarca = 15 * time.Second

// errSinCuentaHumana: hay que volver a abrir la cuenta en Synapse y no hay con
// qué. La marca se queda.
var errSinCuentaHumana = errors.New("rooms: sin cliente de Synapse para volver a abrir la cuenta")

// resultadoDeshacer es lo que pasó al intentar deshacer, para el registro.
type resultadoDeshacer int

const (
	marcaQueSeQueda resultadoDeshacer = iota
	marcaDeshecha
	marcaSaltada
)

// deshacerMarca intenta deshacer lo que dejó en el espejo una retirada síncrona
// que Synapse no aplicó (pasoLlamar.sinAplicar): su marca, si sigue en la fila, o
// su paso por debajo de una marca síncrona más nueva (decidirDeshacer). abrir
// abre la transacción de la tabla (mantenimiento para la cuenta, la organización
// para su paso por ella). cerro dice si la orden llegó a cerrar en Synapse la
// cuenta humana (domain.CierreEnSynapse).
//
// Toma el cerrojo del ciclo, como las órdenes, para que ninguna otra de la misma
// persona esté llamando a Synapse mientras tanto, y lee la fila sin tomarla para
// escribir (filaParaLlamar): la puerta no espera, tampoco mientras se vuelve a
// abrir Synapse. La escritura repite lo decidido en su condición: si entró otra
// orden desde la lectura, no escribe.
//
// Si la orden cerró la cuenta humana y su marca vuelve a una activación, primero
// la vuelve a abrir en Synapse; si no puede, la marca se queda (mejor negada en
// el espejo y cerrada en Synapse que activa en el espejo y cerrada en Synapse).
// Si la abrió y al final no deshizo ni saltó la marca, la vuelve a cerrar con el
// cerrojo aún tomado, y si eso también falla lo deja en el registro como error.
//
// No se cancela con la petición: si Sytue ID dejó de esperar, tampoco cambiará
// nada por su lado, y la marca sobra igual.
func (s *Store) deshacerMarca(ctx context.Context, e espejoCiclo, subject string, abrir func(context.Context, func(pgx.Tx) error) error,
	origen OrigenOrden, orden ordenCiclo, marca marcaHecha, cerro bool,
) {
	base := context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(base, plazoDeshacerMarca)
	defer cancel()
	var intento intentoDeshacer
	err := abrir(ctx, func(tx pgx.Tx) error {
		var err error
		intento, err = s.deshacerMarcaTx(ctx, base, tx, e, subject, origen, orden, marca, cerro)
		return err
	})
	registrarDeshacer(ctx, e, subject, orden, cerro, intento, err)
}

// intentoDeshacer es cómo acabó deshacerMarcaTx, para el registro: qué hizo con
// la marca, si dejó la cuenta abierta en Synapse y, si no pudo volver a
// cerrarla, por qué.
type intentoDeshacer struct {
	resultado        resultadoDeshacer
	abierta          bool
	sinVolverACerrar error
}

// deshacerMarcaTx es deshacerMarca dentro de su transacción. base es el contexto
// sin la cancelación de la petición, para volver a cerrar Synapse con su propio
// plazo.
func (s *Store) deshacerMarcaTx(ctx, base context.Context, tx pgx.Tx, e espejoCiclo, subject string,
	origen OrigenOrden, orden ordenCiclo, marca marcaHecha, cerro bool,
) (intentoDeshacer, error) {
	var intento intentoDeshacer
	if err := cerrojoDelCicloTx(ctx, tx, subject); err != nil {
		return intento, err
	}
	f, err := e.marcaTx(ctx, tx, filaParaLlamar)
	if err != nil {
		return intento, err
	}
	accion := decidirDeshacer(origen, orden, f)
	destino, hay := destinoDeLaAccion(accion, f, marca)
	if !hay {
		return intento, nil
	}
	cuenta, conCuenta := s.matrixGate.(cuentaHumanaDeSynapse)
	if abreSynapse(cerro, destino) {
		if !conCuenta {
			return intento, errSinCuentaHumana
		}
		if err := cuenta.AbrirCuentaHumana(ctx, subject); err != nil {
			return intento, fmt.Errorf("volver a abrir la cuenta en Synapse: %w", err)
		}
		intento.abierta = true
	}
	hecho := false
	if accion == deshacerSuMarca {
		if hecho, err = e.escribirTx(ctx, tx, restaurada(destino), siSigueSuMarca, orden); hecho {
			intento.resultado = marcaDeshecha
		}
	}
	// Entró otra orden desde la lectura, o ya estaba encima: si es una síncrona
	// más nueva que guarda esta marca, esta se salta.
	if err == nil && !hecho {
		if hecho, err = e.saltarTx(ctx, tx, orden, destino); hecho {
			intento.resultado = marcaSaltada
		}
	}
	if intento.abierta && !hecho {
		// Con el cerrojo del ciclo aún tomado: ninguna orden más nueva ha llamado
		// a Synapse desde que se abrió. Con su propio plazo, que el de deshacer
		// puede haberse ido abriendo.
		cerrar, cancelar := context.WithTimeout(base, plazoDeshacerMarca)
		defer cancelar()
		if errCerrar := cuenta.CerrarCuentaHumana(cerrar, subject); errCerrar != nil {
			intento.sinVolverACerrar = errCerrar
		} else {
			intento.abierta = false
		}
	}
	return intento, err
}

// destinoDeLaAccion es la fila a la que vuelve lo que decidió decidirDeshacer:
// la de antes de su marca, o la que pasa a guardar la marca de encima al
// saltarse. false si no hay nada que hacer o no se sabe a qué volver.
func destinoDeLaAccion(accion accionDeshacer, f filaEspejo, marca marcaHecha) (antesDeMarca, bool) {
	switch accion {
	case deshacerSuMarca:
		return destinoAlDeshacer(f, marca.antes)
	case saltarSuMarca:
		if marca.antes != nil {
			return *marca.antes, true
		}
	case deshacerNada:
	}
	return antesDeMarca{}, false
}

// registrarDeshacer deja en el registro lo que no terminó bien al deshacer una
// marca.
func registrarDeshacer(ctx context.Context, e espejoCiclo, subject string, orden ordenCiclo, cerro bool, intento intentoDeshacer, err error) {
	switch {
	case intento.sinVolverACerrar != nil:
		log.From(ctx).ErrorContext(ctx, "matrix: se volvió a abrir la cuenta en Synapse para deshacer una retirada síncrona, la marca no se deshizo y no se pudo volver a cerrar; el espejo niega y Synapse la deja entrar hasta la próxima orden de esta persona",
			"user_id", subject, "version", orden.version, "error", errors.Join(err, intento.sinVolverACerrar))
	case err != nil && intento.abierta && intento.resultado != marcaQueSeQueda:
		// La escritura se hizo y la transacción no llegó a confirmarse: el espejo
		// sigue negando con la cuenta ya abierta en Synapse. No se vuelve a cerrar
		// sin el cerrojo del ciclo: una activación más nueva podría haberla
		// abierto ya, y cerrarla dejaría la cuenta inutilizable con el espejo
		// activo. Abierta es como la deja Sytue ID, que no cambió nada y compensa.
		log.From(ctx).ErrorContext(ctx, "matrix: se volvió a abrir la cuenta en Synapse para deshacer una retirada síncrona y la marca no llegó a deshacerse; el espejo niega hasta la compensación de Sytue ID",
			"user_id", subject, "version", orden.version, "error", err)
	case err != nil:
		log.From(ctx).WarnContext(ctx, "matrix: no se pudo deshacer la marca de una retirada síncrona que Synapse no aplicó; niega hasta la compensación de Sytue ID",
			"user_id", subject, "tabla", e.tabla, "version", orden.version, "cerro_synapse", cerro, "error", err)
	case intento.resultado == marcaQueSeQueda:
		log.From(ctx).InfoContext(ctx, "matrix: la marca de una retirada síncrona que Synapse no aplicó se queda: entró otra orden o una retirada decidida se dio por entregada sobre ella",
			"user_id", subject, "tabla", e.tabla, "version", orden.version)
	}
}
