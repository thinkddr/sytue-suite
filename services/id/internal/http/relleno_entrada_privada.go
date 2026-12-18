// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// RELLENO DE LA ENTRADA PRIVADA QUE LAS PURGAS NO VEÍAN (tanda 9, 2026-12-14).
// Operación de una vez.
//
// Hasta la 0021 del Hub y la 0034 de Calendar, la purga de una organización no veía
// la entrada privada de esas bases (private_ingress_*): la contaba como cero, daba
// la base por vacía y la marcaba terminada, y un servicio terminado no se vuelve a
// tocar (purgarTenant). Las organizaciones purgadas antes conservan allí las claves
// públicas, los aparatos y lo que se inscribió en `legacy`. Y las supresiones
// terminadas antes de que la supresión borrara la entrada del Hub y de Calendar
// (entrada_privada_de_bajas.go) conservan la de la persona. Ningún barrido vuelve a
// por ellas.
//
// Esto las recorre una vez, con los mismos caminos y las mismas reglas:
//
//   - cada purga de organización cerrada, en cada base de
//     merge.FuentesConEntradaPrivada, otra vez por purgarEnServicio desde cero: los
//     contratos de la base, la llave del tenant entero, las retenciones legales y la
//     admisión de ámbito. Solo si la organización sigue teniendo el slug que se
//     purgó: si se renombró, ese slug podría ser hoy de otra, y en la duda no se
//     borra (sale como saltada);
//   - cada cuenta suprimida, por purgarEntradaPrivadaDeLaSupresion: la cuenta
//     bloqueada y la decisión dentro. Las bajas propias no: su entrada se retiene.
//
// Antes de recorrer nada comprueba que cada base con entrada tiene la puerta de su
// purga: sin ella, la purga de la organización la volvería a contar como cero y la
// daría por hecha. Lo lanza quien opera (`id purge-departed-ingress`), y se puede
// repetir sin daño: lo borrado ya no está, y lo retenido sigue retenido.

// ResumenEntradaPrivada es lo que deja el relleno de la entrada privada.
type ResumenEntradaPrivada struct {
	// Seco: solo se ha contado lo que se recorrería, sin borrar nada.
	Seco bool
	// Organizaciones: purgas cerradas recorridas (o que se recorrerían). Saltadas:
	// los slugs de las que no, porque su organización ya no lo tiene.
	Organizaciones int
	Saltadas       []string
	// Filas: lo que borró la purga de las organizaciones, por producto. Lo de cada
	// persona va a la auditoría de su organización (org.private_ingress.purged).
	Filas map[string]int
	// Personas: cuentas suprimidas recorridas (o que se recorrerían).
	Personas int
	// Retenidas: lo que conserva una retención legal o la admisión de ámbito, con
	// su motivo. Fallos: lo que no se pudo mirar o borrar. Repetir el relleno
	// vuelve a intentar las dos cosas.
	Retenidas []string
	Fallos    []error
}

// listarPurgasTerminadas es store.PurgasDeTenantTerminadas, para las pruebas.
type listarPurgasTerminadas func(ctx context.Context, despues string, lote int) ([]store.PurgaTerminada, error)

// rellenoDeEntrada es lo que el relleno hace con cada organización en cada base y
// con cada persona; las pruebas lo sustituyen.
type rellenoDeEntrada struct {
	organizacion func(ctx context.Context, p store.PurgaTerminada, f merge.FuenteRetenida) store.ProgresoServicio
	persona      func(ctx context.Context, userID string) error
}

// RellenarEntradaPrivada borra (o, con `seco`, solo cuenta) la entrada privada del
// Hub y de Calendar que dejaron las purgas de organización y las supresiones
// anteriores. Solo necesita el store y el DSN de Sytue ID, del que deriva el de cada
// base de servicio, como la purga de organizaciones. El error es el de comprobar las
// puertas o el de leer la cola o las cuentas; los de cada organización y persona van
// en el resumen.
func RellenarEntradaPrivada(ctx context.Context, st *store.Store, idDSN string, log *slog.Logger, seco bool) (ResumenEntradaPrivada, error) {
	s := &Server{store: st, log: log, cfg: Config{DatabaseDSN: idDSN}}
	return s.rellenoDeLaEntradaPrivada(ctx, seco)
}

// rellenoDeLaEntradaPrivada es RellenarEntradaPrivada con las bases de s.abridor(),
// que las pruebas sustituyen.
func (s *Server) rellenoDeLaEntradaPrivada(ctx context.Context, seco bool) (ResumenEntradaPrivada, error) {
	bases := s.basesUnaVez()
	defer bases.cerrar()
	if err := comprobarPuertasDeEntrada(ctx, bases); err != nil {
		return ResumenEntradaPrivada{Seco: seco}, err
	}
	return s.rellenarEntradaPrivada(ctx, s.store.PurgasDeTenantTerminadas, s.store.CuentasQueNoVuelven, rellenoDeEntrada{
		organizacion: func(ctx context.Context, p store.PurgaTerminada, f merge.FuenteRetenida) store.ProgresoServicio {
			e := purgarEnServicio(ctx, p.Slug, f.Base, store.ProgresoServicio{}, s.abridor(), false)
			if e.Error == "" && e.Retenido == "" && e.Filas > 0 {
				registrarEntradaPrivada(ctx, s.log, s.auditarConElStore(ctx), p.OrgID, "", f.Producto, p.Slug,
					pg.DepartedTenantPurge, merge.EntradaPrivadaPurgada{Filas: e.Filas})
			}
			return e
		},
		persona: func(ctx context.Context, userID string) error {
			return s.purgarEntradaPrivadaDeLaSupresion(ctx, bases, userID)
		},
	}, seco)
}

func (s *Server) rellenarEntradaPrivada(ctx context.Context, listarPurgas listarPurgasTerminadas, listarCuentas listarCuentasQueNoVuelven, hacer rellenoDeEntrada, seco bool) (ResumenEntradaPrivada, error) {
	r := ResumenEntradaPrivada{Seco: seco, Filas: map[string]int{}}
	err := recorrerPaginas(ctx, listarPurgas, loteRelleno, func(p store.PurgaTerminada) string { return p.OrgID }, func(p store.PurgaTerminada) {
		if !p.SlugVigente {
			r.Saltadas = append(r.Saltadas, p.Slug)
			return
		}
		r.Organizaciones++
		if seco {
			return
		}
		for _, f := range merge.FuentesConEntradaPrivada() {
			e := hacer.organizacion(ctx, p, f)
			switch {
			case e.Error != "":
				r.Fallos = append(r.Fallos, fmt.Errorf("entrada privada de %s en %s: %s", f.Producto, p.Slug, e.Error))
			case e.Retenido != "":
				r.Retenidas = append(r.Retenidas, fmt.Sprintf("%s en %s: %s", f.Producto, p.Slug, e.Retenido))
			default:
				r.Filas[f.Producto] += e.Filas
			}
		}
	})
	if err != nil {
		return r, err
	}
	r.Personas, err = recorrerCuentas(ctx, listarCuentas, loteRelleno, cuentaSuprimida, func(id string) {
		if seco {
			return
		}
		switch err := hacer.persona(ctx, id); {
		case err == nil:
		case soloPorRetencionLegal(err):
			r.Retenidas = append(r.Retenidas, "una retención legal conserva la entrada privada de "+id)
		default:
			r.Fallos = append(r.Fallos, err)
		}
	})
	return r, err
}

// cuentaSuprimida es la decisión de la entrada privada con lo que dice la lista:
// solo una supresión RGPD (merge.DecidirPurgaDeEntrada), que se vuelve a tomar con
// la cuenta bloqueada antes de borrar.
func cuentaSuprimida(c store.CuentaQueNoVuelve) bool {
	_, ok := merge.DecidirPurgaDeEntrada(merge.QuienSeFue{
		CuentaExiste: true, Estado: domain.StatusDeleted,
		BajaPropia: c.BajaPropia, Supresion: c.Supresion, Purgada: c.Purgada,
	})
	return ok
}

// comprobarPuertasDeEntrada falla si alguna base con entrada privada aún no tiene la
// puerta de su purga: el relleno la contaría como cero y daría por hecho lo que no
// ha visto. Una base que este despliegue no tiene no cuenta.
func comprobarPuertasDeEntrada(ctx context.Context, bases *basesAbiertas) error {
	var faltan []string
	for _, f := range merge.FuentesConEntradaPrivada() {
		db, hay, err := bases.base(ctx, f.Base)
		if err != nil {
			return fmt.Errorf("relleno de la entrada privada: abrir %s: %w", f.Base, err)
		}
		if !hay {
			continue
		}
		if _, err := pg.ComprobarPuertaDeEntradaPrivada(ctx, db); errors.Is(err, pg.ErrPrivateIngressPurgeMissing) {
			faltan = append(faltan, f.Base)
		} else if err != nil {
			return fmt.Errorf("relleno de la entrada privada: %s: %w", f.Base, err)
		}
	}
	if len(faltan) > 0 {
		return fmt.Errorf("relleno de la entrada privada: %s aún no tiene la puerta de su purga (Hub 0021, Calendar 0034); "+
			"sin ella la purga de una organización la volvería a contar como cero: despliega antes su migración", strings.Join(faltan, ", "))
	}
	return nil
}
