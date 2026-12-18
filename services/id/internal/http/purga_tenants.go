// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// PURGA DEL CONTENIDO DE UNA ORGANIZACIÓN QUE DESAPARECE (ADR 0054, enmienda del
// 2026-11-25).
//
// Lo que antes era «borrado manual, avisado a nivel error», ahora lo hace este
// barrido: por cada organización de la cola (mig 0129) recorre las bases de
// merge.Services y en cada una
//
//  1. borra las filas del tenant (pg.PurgarTenant: mismas credenciales y mismo
//     camino que la fusión, sin endpoints internos ni secretos nuevos), y
//  2. cuando la base ya no guarda nada, espera a que el propio servicio borre
//     sus objetos (platform/pkg/purgatenant), que es quien tiene la clave del
//     almacén.
//
// Un servicio terminado no se vuelve a tocar; los demás se reintentan con espera
// creciente. Lo retenido —una retención legal activa, un guardián de integridad
// como el libro diario del ERP— no se fuerza: se deja escrito con su motivo y va
// al log a nivel error, que es lo que dispara la alerta, porque el plazo de un
// mes del art. 12.3 RGPD sigue corriendo.

const (
	lotePurgas = 5
	// arriendoPurga es cuánto se reserva una fila mientras se trabaja en ella:
	// de sobra para dieciséis bases.
	arriendoPurga = 30 * time.Minute
	// esperaObjetos es cuándo se vuelve a mirar una purga que solo espera a que
	// un servicio borre sus objetos (su trabajador mira cada cinco minutos).
	esperaObjetos = BarridoCuentasBorradas
	// esperaMaxPurga acota la espera creciente de una purga que falla.
	esperaMaxPurga = 24 * time.Hour
)

// abridorDeBases abre la base de un servicio y devuelve con qué cerrarla. En
// producción deriva el DSN del de Sytue ID (merge.DSNForDatabase); los tests lo
// sustituyen por sus bases efímeras.
type abridorDeBases func(ctx context.Context, servicio string) (pg.Database, func(), error)

// BarrerPurgasDeTenant atiende las purgas de organizaciones cuyo turno ha
// llegado. Idempotente y seguro con varias réplicas: cada fila se reclama con
// arriendo (store.ReclamarPurgasDeTenant).
func (s *Server) BarrerPurgasDeTenant(ctx context.Context) error {
	pend, err := s.store.ReclamarPurgasDeTenant(ctx, lotePurgas, arriendoPurga)
	if err != nil || len(pend) == 0 {
		return err
	}
	abrir := s.abridor()
	for _, p := range pend {
		// Los nombres que absorbió, para las bases sin admisión de ámbito (Cloud,
		// Pages): sus objetos siguen bajo esos nombres. Sin ellos este intento no
		// purga nada y se reintenta con su espera: una base que se vacía deja su
		// orden de objetos UNA vez, y si saliera sin esos nombres, lo suyo se
		// quedaría en el almacén para siempre sin que nadie lo viera. Retrasar se ve
		// (la cola guarda el error y el log lo alerta); olvidarlo, no.
		absorbidos, err := s.store.NombresAbsorbidos(ctx, p.OrgID)
		if err != nil {
			s.log.ErrorContext(ctx, "purga de organización: no se pudieron leer los nombres que absorbió",
				"org_id", p.OrgID, "tenant", p.Slug, "intentos", p.Intentos, "error", err)
			// El progreso, tal cual: un mapa vacío y no `null`, que es lo que guarda
			// la columna de una purga sin empezar.
			prog := p.Progreso
			if prog == nil {
				prog = map[string]store.ProgresoServicio{}
			}
			if err := s.store.GuardarPurgaDeTenant(ctx, p.OrgID, prog, false, esperaPurga(p.Intentos),
				"nombres absorbidos: "+err.Error()); err != nil {
				return err
			}
			continue
		}
		p.Absorbidos = absorbidos
		prog, completa, resumen := purgarTenant(ctx, p, abrir, merge.Services, s.cfg.ReleaseDepartedSources, s.log)
		espera := esperaObjetos
		if resumen.fallos > 0 {
			espera = esperaPurga(p.Intentos)
		}
		if err := s.store.GuardarPurgaDeTenant(ctx, p.OrgID, prog, completa, espera, resumen.error()); err != nil {
			return err
		}
		if resumen.correo.Algo() {
			registrarCorreoPrivado(ctx, s.log, s.auditarConElStore(ctx), p.OrgID, "", p.Slug, pg.DepartedTenantPurge, resumen.correo)
		}
		switch {
		case completa:
			s.log.InfoContext(ctx, "purga de organización terminada", "org_id", p.OrgID, "tenant", p.Slug, "filas", resumen.filas)
			_ = s.store.Audit(ctx, nil, store.AuditEntry{
				Action: "org.content.purged", Target: p.OrgID,
				Detail: map[string]any{"reason": p.Motivo, "rows": resumen.filas, "requested_at": p.Solicitada.UTC().Format(time.RFC3339)},
			})
		case resumen.fallos > 0:
			// Error y no aviso: mientras falle, el contenido sigue ahí y el plazo
			// del RGPD corre.
			s.log.ErrorContext(ctx, "purga de organización: hay servicios que no se pudieron purgar",
				"org_id", p.OrgID, "tenant", p.Slug, "intentos", p.Intentos, "detalle", resumen.error())
		default:
			s.log.InfoContext(ctx, "purga de organización: esperando a que los servicios borren sus objetos",
				"org_id", p.OrgID, "tenant", p.Slug, "servicios", strings.Join(resumen.esperando, ","))
		}
	}
	return nil
}

// resumenPurga cuenta lo que pasó en un intento, para el log y la cola.
type resumenPurga struct {
	filas     int
	fallos    int
	detalles  []string
	esperando []string
	// correo es lo que la purga del correo privado de Mail hizo en ESTE intento,
	// para su auditoría (solo números).
	correo merge.CorreoPrivadoPurgado
}

func (r resumenPurga) error() string { return strings.Join(r.detalles, "; ") }

// purgarTenant hace UN intento sobre todas las bases. Devuelve el progreso
// nuevo y si ya no queda nada en ninguna.
func purgarTenant(ctx context.Context, p store.PurgaDeTenant, abrir abridorDeBases, servicios []string, soltar bool, log *slog.Logger) (map[string]store.ProgresoServicio, bool, resumenPurga) {
	prog := make(map[string]store.ProgresoServicio, len(servicios))
	for k, v := range p.Progreso {
		prog[k] = v
	}
	var r resumenPurga
	completa := true
	for _, svc := range servicios {
		e := prog[svc]
		if e.Hecho {
			continue
		}
		antes := e
		e = purgarEnServicioConAbsorbidos(ctx, p.Slug, p.Absorbidos, svc, e, abrir, soltar)
		r.correo.Sumar(correoDelIntento(antes, e))
		ahora := time.Now().UTC()
		e.Actualizado = &ahora
		prog[svc] = e
		if !e.Hecho {
			completa = false
		}
		switch {
		case e.Error != "":
			r.fallos++
			r.detalles = append(r.detalles, svc+": "+e.Error)
		case e.Retenido != "":
			r.fallos++
			r.detalles = append(r.detalles, svc+": retenido: "+e.Retenido)
		case e.EsperaObjetos:
			r.esperando = append(r.esperando, svc)
		}
		if log != nil && e.Error != "" {
			log.WarnContext(ctx, "purga de organización: un servicio falló", "tenant", p.Slug, "servicio", svc, "error", e.Error)
		}
	}
	for _, e := range prog {
		r.filas += e.Filas
	}
	sort.Strings(r.detalles)
	return prog, completa, r
}

// contratosDePurga son los contratos que la purga corre al empezar en la base
// `svc`: el de escritura de Notepads, como en la fusión (inocuo en las demás
// bases y obligatorio para borrar en la suya); con `soltar`, el que suelta las
// fuentes retenidas del tenant (D6): nadie va a volver a él; y, el último, el que
// borra lo muerto de esas fuentes (D2, tanda 2), sin lo que la fila de estado ya
// soltada no se puede borrar (23503). Ninguno de los dos aborta nunca la purga; lo
// que no pudieron hacer se anota. Sin `soltar` (SYTUE_ID_RELEASE_DEPARTED_SOURCES
// apagado) no se suelta nada de nadie, como antes de D6; lo muerto se borra igual,
// porque no suelta nada y nadie lo puede leer en una organización que desaparece.
//
// En la base de Mail, purgarEnServicio añade después el que borra lo privado del
// tenant (contratosDeLaBase, H1): Mail no tiene fuentes que soltar ni reglas de lo
// muerto, y sin él su fila de estado congelada retenía la purga con PTP01.
func contratosDePurga(svc, slug string, soltar bool, anotar func(merge.SueltaEnPurga), anotarMuerto func(merge.LoMuertoEnPurga)) []func(context.Context, pgx.Tx) error {
	contratos := []func(context.Context, pgx.Tx) error{notesdb.MarkWriteTransaction}
	if soltar {
		contratos = append(contratos, merge.ContratoSoltarDelTenant(svc, slug, anotar))
	}
	return append(contratos, merge.ContratoPurgarLoMuertoDelTenant(svc, slug, anotarMuerto))
}

// purgarEnServicio avanza la purga en UNA base todo lo que se pueda ahora.
func purgarEnServicio(ctx context.Context, slug, svc string, e store.ProgresoServicio, abrir abridorDeBases, soltar bool) store.ProgresoServicio {
	return purgarEnServicioConAbsorbidos(ctx, slug, nil, svc, e, abrir, soltar)
}

// purgarEnServicioConAbsorbidos es purgarEnServicio con los nombres que la
// organización absorbió según Sytue ID (store.NombresAbsorbidos). Solo los usa una
// base sin admisión de ámbito (pg.PurgarTenantConAbsorbidos).
func purgarEnServicioConAbsorbidos(ctx context.Context, slug string, absorbidos []string, svc string, e store.ProgresoServicio, abrir abridorDeBases, soltar bool) store.ProgresoServicio {
	e.Error, e.Retenido, e.EsperaObjetos = "", "", false
	db, cerrar, err := abrir(ctx, svc)
	if err != nil {
		if baseInexistente(err) {
			// Un servicio que este despliegue no tiene (Sytue Bases apagada) no
			// guarda nada de nadie.
			e.SinBase, e.BaseVacia, e.Hecho = true, true, true
			return e
		}
		e.Error = "sin conexión: " + err.Error()
		return e
	}
	defer cerrar()
	if !e.BaseVacia {
		var sueltas []merge.SueltaEnPurga
		var muertos []merge.LoMuertoEnPurga
		var correo []merge.CorreoPrivadoEnPurga
		res, err := pg.PurgarTenantConAbsorbidos(ctx, db, slug, absorbidos, contratosDeLaBase(svc, slug, soltar,
			func(s merge.SueltaEnPurga) { sueltas = append(sueltas, s) },
			func(m merge.LoMuertoEnPurga) { muertos = append(muertos, m) },
			func(c merge.CorreoPrivadoEnPurga) { correo = append(correo, c) })...)
		if err == nil {
			// Solo cuenta lo confirmado: si la purga falla, su ROLLBACK deshace
			// también las sueltas y lo muerto borrado.
			anotarSueltasEnPurga(&e, sueltas)
			anotarLoMuertoEnPurga(&e, muertos)
			if len(res.Absorbidos) > 0 {
				e.Absorbidos = res.Absorbidos
			}
		}
		anotarCorreoPrivadoEnPurga(&e, correo, err == nil)
		e.Filas += res.Total
		var ret *pg.PurgaRetenidaError
		switch {
		case errors.As(err, &ret):
			e.Retenido = ret.Motivo
			return e
		case err != nil:
			e.Error = err.Error()
			return e
		case !res.Completa():
			partes := make([]string, 0, len(res.Retenidas))
			for _, t := range res.Retenidas {
				partes = append(partes, fmt.Sprintf("%s (%d filas: %s)", t.Tabla, t.Filas, t.Motivo))
			}
			e.Retenido = strings.Join(partes, ", ")
			return e
		case e.CorreoPrivadoSinBorrar != "":
			// La entrada privada de Mail solo la ve su dueña: sin su purga, la del
			// tenant «terminaría» dejándola atrás. Se reintenta con su espera.
			e.Error = "correo privado sin borrar: " + e.CorreoPrivadoSinBorrar
			return e
		}
		e.BaseVacia = true
	}
	est, err := pg.ConsultarPurgaDeObjetos(ctx, db, slug)
	if err != nil {
		e.Error = "estado de los objetos: " + err.Error()
		return e
	}
	if !est.Hecho() {
		e.EsperaObjetos = true
		if est.UltimoErr != "" {
			e.Error = "objetos: " + est.UltimoErr
		}
		return e
	}
	e.Hecho = true
	return e
}

// anotarSueltasEnPurga deja en el progreso cuántas fuentes de quien se va se
// soltaron y qué no se pudo soltar, para que la cola lo enseñe.
func anotarSueltasEnPurga(e *store.ProgresoServicio, sueltas []merge.SueltaEnPurga) {
	var fallos []string
	for _, s := range sueltas {
		switch {
		case s.Err != nil:
			fallos = append(fallos, s.Producto+": "+s.Err.Error())
		case s.Epoca != uuid.Nil:
			e.FuentesSoltadas++
		}
	}
	e.FuentesSinSoltar = strings.Join(fallos, "; ")
}

// esperaPurga es la espera creciente tras un intento fallido: diez minutos,
// veinte, cuarenta... hasta un día.
func esperaPurga(intentos int) time.Duration {
	espera := BarridoCuentasBorradas
	for i := 1; i < intentos && espera < esperaMaxPurga; i++ {
		espera *= 2
	}
	return min(espera, esperaMaxPurga)
}

// abridor es con qué se abren las bases de los servicios: las de producción
// (abrirBaseDeServicio) o las efímeras de las pruebas (basesDeServicio).
func (s *Server) abridor() abridorDeBases {
	if s.basesDeServicio != nil {
		return s.basesDeServicio
	}
	return s.abrirBaseDeServicio
}

// abrirBaseDeServicio deriva el DSN de la base del servicio del de Sytue ID, como
// la fusión y el borrado de datos personales.
func (s *Server) abrirBaseDeServicio(ctx context.Context, servicio string) (pg.Database, func(), error) {
	dsn, err := merge.DSNForDatabase(s.cfg.DatabaseDSN, servicio)
	if err != nil {
		return nil, nil, err
	}
	pool, err := pg.Connect(ctx, pg.Config{DSN: dsn, MaxConns: 1})
	if err != nil {
		return nil, nil, err
	}
	return pool, pool.Close, nil
}

// baseInexistente reconoce «esa base no existe», directo (3D000) o a través de
// PgBouncer, que lo dice con su propio mensaje.
func baseInexistente(err error) bool {
	var pge *pgconn.PgError
	if errors.As(err, &pge) && pge.Code == "3D000" {
		return true
	}
	return strings.Contains(err.Error(), "no such database")
}
