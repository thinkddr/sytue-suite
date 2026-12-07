// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// # La señal de cambios a quienes ven un documento
//
// Lo que escribe una persona en un documento ajeno —renombrarlo, comentarlo, una
// versión, editarlo en vivo— cambia los recientes de Docus, Calcus o Diapos de su
// propietario y de las demás personas con permiso: les llega la señal de cambios del
// widget (ADR 0078), como en Calendar. Hasta el 2026-11-25 solo la recibía quien
// escribía, y la edición en vivo ni eso.
//
// - Por REST (`/documents/{id}/…`), conQuienesVen suma a la señal de la escritura en
//   curso (hubnotify.TrasEscribir) al propietario y a las personas con permiso: una
//   lectura del documento y otra de su ACL, solo si hay señal y una vez por petición.
// - La edición en vivo (`/ops` por REST y las operaciones del WebSocket) va a ritmo de
//   tecla y por eso va sin TrasEscribir: avisarEnVivo manda la señal a quien escribe y a
//   quienes ven el documento como mucho UNA vez por documento y VentanaEnVivo, antes de
//   leer nada. El resto de la sesión de edición la recoge el latido del widget.

// VentanaEnVivo es cada cuánto, como mucho, la edición en vivo de un documento manda la
// señal de cambios. En memoria y por réplica, como hubnotify.UnaVez.
const VentanaEnVivo = time.Minute

// quienesVenDocumento son el propietario del documento y quienes tienen un permiso sobre
// él, como destinatarios de la señal (destinoDeLaSenal). Los enlaces no: quien entra por
// uno no tiene sesión que avisar.
func (h *Handler) quienesVenDocumento(ctx context.Context, id string) (*domain.Document, []string, error) {
	doc, err := h.store.GetDocument(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	perms, err := h.store.ListPermissions(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	quienes := []string{doc.OwnerSub}
	for _, p := range perms {
		if d := destinoDeLaSenal(p, doc.Tenant); d != "" && !slices.Contains(quienes, d) {
			quienes = append(quienes, d)
		}
	}
	return doc, quienes, nil
}

// destinoDeLaSenal es a quién llega la señal por un permiso del documento de `tenant`: a
// la persona; a un grupo y a toda la organización, como destinatarios colectivos que el
// Hub reparte entre sus sesiones, porque aquí no se sabe quiénes son. Hasta el
// 2026-12-05 esos no la recibían. Un permiso de grupo se compara en Docs con los ROLES
// del token y con `org/<tenant>` (subjectFrom), así que la señal va a los mismos:
// hubnotify.AlRol, o toda la organización.
func destinoDeLaSenal(p domain.Permission, tenant string) string {
	switch p.PrincipalKind {
	case domain.PrincipalUser:
		return p.PrincipalID
	case domain.PrincipalGroup:
		if p.PrincipalID == "org/"+tenant {
			return hubnotify.ATodaLaOrganizacion
		}
		if p.PrincipalID != "" {
			return hubnotify.AlRol(p.PrincipalID)
		}
	case domain.PrincipalTenant:
		if p.PrincipalID == tenant {
			return hubnotify.ATodaLaOrganizacion
		}
	case domain.PrincipalPublic:
		// Quien entra por un enlace no tiene sesión que avisar.
	}
	return ""
}

// conQuienesVen es el middleware de `/documents/{id}`: en una escritura con señal, suma
// a quienes ven el documento. Se mira ANTES de escribir: borrado, ya no se lee.
func (h *Handler) conQuienesVen(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := chi.URLParam(r, "id"); id != "" {
			ctx := r.Context()
			hubnotify.AvisarQuienesVen(ctx, "docs/"+id, func() ([]string, error) {
				_, quienes, err := h.quienesVenDocumento(ctx, id)
				return quienes, err
			})
		}
		next.ServeHTTP(w, r)
	})
}

// avisarEnVivo es la señal de la edición en vivo de `id` por `quien` (arriba).
func (h *Handler) avisarEnVivo(ctx context.Context, quien, id string) {
	if h.hubNotifier == nil || h.enVivo == nil {
		return
	}
	t, err := tenancy.From(ctx)
	if err != nil || !h.enVivo.Primera(t.Slug+"\x00"+id) {
		return
	}
	doc, quienes, err := h.quienesVenDocumento(ctx, id)
	if err != nil {
		log.From(ctx).Warn("docs: quiénes ven el documento editado en vivo", "error", err)
		return
	}
	h.hubNotifier.AvisarCambio(ctx, t.Slug, origenDe(doc.Kind), append(quienes, quien)...)
}

// aplicarOps es domain.Service.ApplyOps con la señal de la edición en vivo.
func (h *Handler) aplicarOps(ctx context.Context, subj domain.Subject, id string, ops []domain.Op, baseSeq *int64) ([]domain.SequencedOp, int64, error) {
	seqd, seq, err := h.svc.ApplyOps(ctx, subj, id, ops, baseSeq)
	if err == nil && len(seqd) > 0 {
		h.avisarEnVivo(ctx, subj.Sub, id)
	}
	return seqd, seq, err
}
