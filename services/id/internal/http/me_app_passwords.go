// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Contraseñas de aplicación por API JSON (bearer). Existían solo como formulario
// en `/account`, así que eran la ÚNICA parte de la cuenta que no se podía
// gestionar sin renderizar ese HTML —y es la credencial con la que entra un
// cliente de correo, o sea justo la que más falta hace configurar desde donde
// esté cada cual.
//
// El dominio no cambia: mismo generador, mismo hash y mismo store que el
// formulario. Aquí solo está la cara JSON.
package http

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/validation"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

type createAppPasswordRequest struct {
	Label string `json:"label"`
}

// errContrasenaAppReautenticar: crear una contraseña de aplicación sin haberse
// identificado hace poco. Código propio para que la interfaz mande a volver a
// entrar en vez de enseñar «no se pudo».
var errContrasenaAppReautenticar = httpx.ErrForbidden.WithCode("app_password_reauth").
	WithMessage("Creating an app password needs a fresh sign-in.")

// verjaContrasenasDeAplicacion es LA regla para crear una contraseña de aplicación
// por cualquier camino: la API, el perfil de Apple, su enlace para el iPhone y el
// formulario de /account. Contesta errContrasenaAppReautenticar si quien llama no
// se ha identificado hace menos de frescuraStepUp.
//
// Por qué. Una contraseña de aplicación es una forma de entrar que no caduca, no
// pasa por el segundo factor y se usa desde cualquier sitio (IMAP, SMTP, WebDAV):
// con una sesión vieja robada bastaba para llevarse una y seguir leyendo el correo
// y los archivos de la persona después de que la sesión se cerrara. Es la misma
// razón por la que dar de alta una passkey (verjaPasskeys) o activar el TOTP
// (verjaSegundoFactor) piden haber entrado hace poco.
//
// Solo FRESCURA, como ellas: quien acaba de identificarse la crea sin más, y volver
// a entrar con `max_age=0` siempre lo arregla. Ojo con «acaba de entrar»: el
// `auth_time` es el de la sesión SSO del navegador, no el del momento en que la
// app recibió su token. Una app nativa que entra reutilizando la sesión que el
// navegador abrió hace días trae ese `auth_time` de hace días, y lo mismo una web
// que entra por SSO silencioso. Por eso las apps nativas no pasan por aquí
// (verjaDelToken, clientesNativosSinVerja). Las webs que la crean —Mi cuenta,
// «Conectar tus dispositivos» del portal— tratan app_password_reauth como «vuelve
// a entrar», no como un fallo, y no reintentan en bucle: la respuesta no cambia
// hasta que la persona se identifique. Revocarla no pide nada: no da acceso a nadie.
func verjaContrasenasDeAplicacion(authTime, ahora time.Time) error {
	if !identificadoHacePoco(authTime, ahora) {
		return errContrasenaAppReautenticar
	}
	return nil
}

// clientesNativosSinVerja son los client_id de las apps nativas de la suite
// (authorize_nativa.go). Sus tokens no pasan por verjaContrasenasDeAplicacion.
//
// Por qué. Las versiones ya instaladas (v4.0.26 en adelante) crean contraseñas de
// aplicación por su cuenta —Drive en el sistema, los clientes de un clic del Hub,
// el perfil de Apple— y no saben volver a entrar para eso: su token trae el
// `auth_time` de la sesión del navegador, que suele ser de hace días, y «cerrar
// sesión y entrar» en la app devuelve el mismo. Con la verja dejaban de funcionar
// sin salida, y el servidor no corta lo que una app publicada necesita (ADR 0091).
// El riesgo que la verja cierra es el de una sesión web robada; el token de una app
// nativa vive en el almacén seguro del sistema. Se quita cuando la versión mínima
// admitida de las apps pida volver a entrar al crearla (roadmap).
var clientesNativosSinVerja = map[string]bool{"sytue-desktop": true, "sytue-mobile": true}

// verjaDelToken es verjaContrasenasDeAplicacion para quien llama con Bearer: deja
// pasar a las apps nativas publicadas (clientesNativosSinVerja).
func verjaDelToken(c tokenClaims, ahora time.Time) error {
	if clientesNativosSinVerja[c.ClientID] {
		return nil
	}
	return verjaContrasenasDeAplicacion(c.AuthTime, ahora)
}

// exigirIdentificacionParaContrasenaApp es verjaContrasenasDeAplicacion como
// middleware, para ponerla DELANTE del límite del login (altaDeContrasenaApp).
//
// Por qué delante. Las rutas que crean una contraseña de aplicación van con el
// cubo del login (loginRL: 10 por minuto y por IP, el mismo de POST /login/ y
// /login/mfa). Un cliente que no sepa de app_password_reauth y repita la creación
// en segundo plano —como hacía «Drive en el sistema» en las apps nativas antes de
// clientesNativosSinVerja, una vez por app abierta y por vuelta al primer plano—
// acabaría en 429 justo cuando la persona, o cualquiera detrás de la misma IP (una
// oficina con NAT), intenta entrar.
// La verja no verifica ningún secreto, así que no hay fuerza bruta que limitar: lo
// que pasa de ella sí gasta el cubo, como siempre.
//
// Los handlers la vuelven a comprobar: este middleware solo adelanta la respuesta.
// Mira el token entero (verjaDelToken), como ellos.
func (s *Server) exigirIdentificacionParaContrasenaApp(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFrom(r.Context())
		if !ok {
			httpx.Fail(w, r, httpx.ErrUnauthorized)
			return
		}
		if err := verjaDelToken(c, time.Now()); err != nil {
			httpx.Fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// altaDeContrasenaApp es la cadena de las rutas de la API que dan una contraseña de
// aplicación nueva (crearla, el perfil de Apple y su enlace): primero la verja,
// luego `limite`. Ver exigirIdentificacionParaContrasenaApp.
func (s *Server) altaDeContrasenaApp(limite func(http.Handler) http.Handler) chi.Middlewares {
	return chi.Middlewares{s.exigirIdentificacionParaContrasenaApp, limite}
}

// appPasswordOrg resuelve únicamente la organización activa autenticada. No
// acepta un destino distinto en el cuerpo ni deduce una organización por orden.
func (s *Server) appPasswordOrg(ctx context.Context, userID, tenant string) (domain.Organization, error) {
	if tenant == "" {
		return domain.Organization{}, httpx.ErrNoActiveOrg
	}
	org, err := s.store.GetOrgBySlug(ctx, tenant)
	if errors.Is(err, domain.ErrNotFound) {
		return org, httpx.ErrForbidden
	}
	if err != nil {
		return org, httpx.ErrInternal.Wrap(err)
	}
	if org.Status != domain.StatusActive {
		return org, httpx.ErrForbidden
	}
	if _, err := s.store.GetMembership(ctx, org.ID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return org, httpx.ErrForbidden
		}
		return org, httpx.ErrInternal.Wrap(err)
	}
	return org, nil
}

// handleMeAppPasswords — GET /api/v1/me/app-passwords — las vivas del usuario del
// token. Solo metadatos: el secreto no se guarda, únicamente su hash.
func (s *Server) handleMeAppPasswords(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	list, err := s.store.ListAppPasswords(r.Context(), c.Subject)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"app_passwords": list})
}

// handleMeAppPasswordCreate — POST /api/v1/me/app-passwords — crea una y la
// devuelve EN CLARO, una sola vez.
//
// Es la única respuesta de esta API que contiene un secreto, y por eso no hay
// forma de volver a consultarlo: si se pierde, se revoca y se crea otra. Mismo
// trato que los códigos de recuperación del segundo factor.
func (s *Server) handleMeAppPasswordCreate(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if err := verjaDelToken(c, time.Now()); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var req createAppPasswordRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	etiqueta := acotarEtiqueta(req.Label)
	org, err := s.appPasswordOrg(r.Context(), c.Subject, c.Tenant)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	claro, err := generarAppPassword()
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	fila, err := s.store.CreateAppPassword(r.Context(), c.Subject, org.ID,
		domain.HashToken(NormalizeAppPassword(claro)), etiqueta)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "app_password.created", fila.ID, r))
	httpx.JSON(w, r, http.StatusCreated, map[string]any{
		"id":         fila.ID,
		"org_id":     fila.OrgID,
		"tenant":     fila.Tenant,
		"label":      fila.Label,
		"created_at": fila.CreatedAt,
		// La única vez que viaja. El cliente la enseña y no vuelve a pedirla.
		"password": claro,
	})
}

// handleMeAppPasswordRevoke — DELETE /api/v1/me/app-passwords/{id}.
// La autorización va en el WHERE del store (user_id): un id ajeno no casa.
func (s *Server) handleMeAppPasswordRevoke(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	revocada, err := s.store.RevokeAppPassword(r.Context(), c.Subject, id)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if !revocada {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "app_password.revoked", id, r))
	w.WriteHeader(http.StatusNoContent)
}

// handleMeAppleProfile — POST /api/v1/me/apple-profile — el perfil de Apple de las
// apps nativas, en UN paso: crea una contraseña de aplicación para este equipo y la
// mete en las tres cuentas (correo, calendario y contactos), así que el sistema las
// instala sin pedir nada. La contraseña no viaja de otra forma ni se puede volver a
// leer: se revoca en Mi cuenta como cualquier otra, con su etiqueta.
func (s *Server) handleMeAppleProfile(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	// Lleva dentro una contraseña de aplicación nueva: la misma verja que crearla.
	if err := verjaDelToken(c, time.Now()); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var req createAppPasswordRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	perfil, err := s.perfilConClave(r, c.Subject, c.Tenant, req.Label)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	servirPerfil(w, http.StatusCreated, perfil)
}

// PlazoEnlacePerfil es cuánto vale el enlace del iPhone: lo que tarda Safari en abrirse.
const PlazoEnlacePerfil = 10 * time.Minute

// handleMeAppleProfileLink — POST /api/v1/me/apple-profile/link — el enlace de un solo
// uso que la app del iPhone abre en Safari: iOS solo instala perfiles desde ahí, y
// Safari no tiene la sesión de la app. El perfil (y su contraseña) se crea al canjearlo.
func (s *Server) handleMeAppleProfileLink(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	// El enlace es una contraseña de aplicación aplazada: se crea al canjearlo, en
	// Safari y sin sesión, así que la identificación se mira aquí. El canje tiene
	// los diez minutos del enlace (PlazoEnlacePerfil) para abrirse.
	if err := verjaDelToken(c, time.Now()); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var req createAppPasswordRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if _, err := s.appPasswordOrg(r.Context(), c.Subject, c.Tenant); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	crudo := make([]byte, 32)
	if _, err := rand.Read(crudo); err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	token := base64.RawURLEncoding.EncodeToString(crudo)
	caduca := time.Now().Add(PlazoEnlacePerfil)
	if err := s.store.CreateAppleProfileLink(r.Context(), domain.HashToken(token), c.Subject, c.Tenant, acotarEtiqueta(req.Label), caduca); err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	httpx.JSON(w, r, http.StatusCreated, map[string]any{
		"url":        strings.TrimRight(s.cfg.Issuer, "/") + "/account/apple-profile/" + token,
		"expires_at": caduca.UTC(),
	})
}

// handleAppleProfileLink — GET /account/apple-profile/{token} — canjea el enlace: UNA
// vez y antes de que caduque. El token es la única credencial (Safari no trae sesión),
// por eso el canje es atómico y lo usado no se reabre.
func (s *Server) handleAppleProfileLink(w http.ResponseWriter, r *http.Request) {
	loc := i18n.From(r)
	token := chi.URLParam(r, "token")
	if token == "" {
		httpFailHTML(w, r, http.StatusNotFound, i18n.T(loc, "apple_profile.link_missing"))
		return
	}
	userID, tenant, etiqueta, err := s.store.ConsumeAppleProfileLink(r.Context(), domain.HashToken(token))
	if err != nil {
		httpFailHTML(w, r, http.StatusGone, i18n.T(loc, "apple_profile.link_used"))
		return
	}
	perfil, err := s.perfilConClave(r, userID, tenant, etiqueta)
	if err != nil {
		s.log.Error("perfil .mobileconfig por enlace", "error", err)
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "apple_profile.failed"))
		return
	}
	servirPerfil(w, http.StatusOK, perfil)
}

// acotarEtiqueta deja la etiqueta de una contraseña de aplicación sin espacios en
// los bordes y en 60 letras como mucho, la venga de Mi cuenta, de la API o de una
// app. Se cortaba en 60 BYTES: con una letra de dos bytes en el corte quedaba media
// letra, y Postgres no guarda texto que no es UTF-8 válido.
//
// También es lo que guarda el enlace de Safari del perfil de Apple: vacía si la app
// no mandó ninguna, porque el idioma de la de por defecto se sabe al canjearlo, no
// al pedirlo (las apps no mandan Accept-Language).
func acotarEtiqueta(v string) string {
	return validation.TruncateRunes(strings.TrimSpace(v), 60)
}

// etiquetaPerfil es la de la contraseña de aplicación del perfil: la que mandó la
// app o, sin ella, la de por defecto en el idioma del perfil (loc).
func etiquetaPerfil(loc, v string) string {
	if v = acotarEtiqueta(v); v == "" {
		return i18n.T(loc, "apple_profile.default_label")
	}
	return v
}

// perfilConClave crea una contraseña de aplicación para `userID` y genera el perfil con
// ella dentro. Primero el perfil: si no se puede generar, no queda detrás una credencial
// viva que nadie va a usar.
func (s *Server) perfilConClave(r *http.Request, userID, tenant, etiqueta string) ([]byte, error) {
	user, err := s.store.GetUserByID(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	claro, err := generarAppPassword()
	if err != nil {
		return nil, err
	}
	org, err := s.appPasswordOrg(r.Context(), userID, tenant)
	if err != nil {
		return nil, err
	}
	loc := idiomaDelPerfil(r, user)
	perfil, err := buildAppleProfile(loc, s.cfg, user, s.anclaSMIMEDeLaOrg(r, org.ID), claro,
		s.correoEnLaBoveda(r.Context(), user, org.ID))
	if err != nil {
		return nil, err
	}
	fila, err := s.store.CreateAppPassword(r.Context(), userID, org.ID,
		domain.HashToken(NormalizeAppPassword(claro)), etiquetaPerfil(loc, etiqueta))
	if err != nil {
		return nil, err
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(userID, tenant, "app_password.created", fila.ID, r))
	return perfil, nil
}

// servirPerfil manda el perfil como descarga, sin caché.
func servirPerfil(w http.ResponseWriter, estado int, perfil []byte) {
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="sytue.mobileconfig"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	_, _ = w.Write(perfil)
}
