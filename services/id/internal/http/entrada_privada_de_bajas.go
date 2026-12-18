// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LA ENTRADA PRIVADA DEL HUB Y DE CALENDAR EN LA SUPRESIÓN (tanda 9, 2026-12-14).
//
// Una supresión RGPD borraba los avisos de la persona en el Hub y lo privado de
// Mail, entrada privada incluida, y se daba por terminada con su entrada privada del
// Hub y de Calendar todavía en la organización: sus claves públicas, sus aparatos y
// lo sellado para ella (ver merge/entrada_privada.go). Aquí se borra, organización
// a organización, con la cuenta bloqueada y decidiendo dentro
// (merge.DecidirPurgaDeEntrada), como lo privado de Mail.
//
// Lo que no se puede borrar no deja terminar la supresión, y el barrido la
// reintenta: una retención legal (se dice en el log; soloPorRetencionLegal lo deja
// en aviso), la admisión del tenant cerrada por una fusión o retirada, y una base
// que aún no tiene la puerta de la purga. Lo borrado va al log y a la auditoría de
// la organización solo como recuento, como el correo privado.

// accionEntradaPurgada es la acción de auditoría de una entrada privada borrada en
// una supresión.
const accionEntradaPurgada = "org.private_ingress.purged"

// purgarEntradaPrivadaDeLaSupresion borra la entrada privada de `userID` en cada
// producto de merge.FuentesConEntradaPrivada y en cada tenant donde tiene fila de
// estado. Una base que este despliegue no tiene se salta. Devuelve lo que no se
// pudo, para que la supresión no se dé por terminada.
func (s *Server) purgarEntradaPrivadaDeLaSupresion(ctx context.Context, bases *basesAbiertas, userID string) error {
	var fallos []error
	for _, f := range merge.FuentesConEntradaPrivada() {
		db, hay, err := bases.base(ctx, f.Base)
		switch {
		case err != nil:
			fallos = append(fallos, fmt.Errorf("entrada privada de %s en la supresión: %w", f.Producto, err))
			continue
		case !hay:
			continue
		}
		tenants, err := merge.TenantsConEntradaPrivada(ctx, db, f, userID)
		if err != nil {
			fallos = append(fallos, fmt.Errorf("entrada privada de %s en la supresión: %w", f.Producto, err))
			continue
		}
		for _, tenant := range tenants {
			if err := s.purgarEntradaPrivadaDeUnaSupresion(ctx, db, f.Producto, tenant, userID); err != nil {
				fallos = append(fallos, fmt.Errorf("entrada privada de %s en la supresión en %s: %w", f.Producto, tenant, err))
			}
		}
	}
	return errors.Join(fallos...)
}

// purgarEntradaPrivadaDeUnaSupresion borra la entrada privada de UNA persona en UN
// producto y UN tenant con su cuenta bloqueada, si merge.DecidirPurgaDeEntrada lo
// permite con lo que hay en ese momento. Es la vía común de lo privado de una
// supresión (purgarLoPrivadoDeUnaSupresion), la misma que el correo privado de Mail:
// son las mismas tablas, y una retención legal deja la supresión abierta igual.
func (s *Server) purgarEntradaPrivadaDeUnaSupresion(ctx context.Context, db pg.Database, producto, tenant, userID string) error {
	return s.purgarLoPrivadoDeUnaSupresion(ctx, tenant, userID, purgaPrivadaDeUnaSupresion{
		que:     "la entrada privada",
		attrs:   []any{"producto", producto},
		decidir: merge.DecidirPurgaDeEntrada,
		purgar: func(string) (func(orgID, motivo string), error) {
			r, err := merge.PurgarEntradaPrivada(ctx, db, producto, tenant, userID)
			if err != nil || r.Filas == 0 {
				return nil, err
			}
			return func(orgID, motivo string) {
				registrarEntradaPrivada(ctx, s.log, s.auditarConElStore(ctx), orgID, userID, producto, tenant, motivo, r)
			}, nil
		},
	})
}

// registrarEntradaPrivada deja en el log y en la auditoría de la organización lo que
// borró la purga de la entrada privada de una persona, SOLO con números: ni claves,
// ni aparatos, ni qué tablas.
func registrarEntradaPrivada(ctx context.Context, log *slog.Logger, auditar func(store.AuditEntry) error, orgID, objetivo, producto, tenant, motivo string, r merge.EntradaPrivadaPurgada) {
	if log != nil {
		log.InfoContext(ctx, "entrada privada purgada", "motivo", motivo, "producto", producto, "tenant", tenant,
			"objetivo", objetivo, "filas", r.Filas)
	}
	if auditar != nil {
		_ = auditar(store.AuditEntry{
			OrgID: orgID, Action: accionEntradaPurgada, Target: objetivo,
			Detail: map[string]any{"reason": motivo, "product": producto, "tenant": tenant, "rows": r.Filas},
		})
	}
}
