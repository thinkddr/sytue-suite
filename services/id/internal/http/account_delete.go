// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// «BORRAR MI CUENTA» (ADR 0054): la baja que pide la propia persona.
//
// Es una página de Go y no de la app «Mi cuenta» por la misma razón que el resto
// de formularios de `/account/*`: la reautenticación la hace el IdP con su
// cookie, que la app no ve. Y tiene una URL estable y pública —Google Play la
// pide para enseñarla en la ficha de las trece apps—: sin sesión manda a
// iniciarla y vuelve aquí.
//
// Lo que decide esta pantalla, en orden:
//
//  1. Si la persona es la única que administra alguna organización, NO se
//     puede: se dice cuáles y qué hacer. La cuenta personal no cuenta.
//  2. Tiene que escribir su cuenta (@usuario o correo) y demostrar que es ella
//     AHORA: con su contraseña, o con una identificación de hace menos de cinco
//     minutos (frescuraStepUp). Quien tiene segundo factor no puede saltárselo
//     con la contraseña sola: tiene que volver a entrar con los dos, o con una
//     passkey. Quien entra por el SSO de su organización vuelve a entrar por él
//     y da el segundo factor después (reidentificarEnLaPagina). Quien entró con
//     una llave sin PIN y no tiene código no va al paso del segundo factor, que
//     le ofrecería la misma llave sin fin: la página le dice qué le falta.
//  3. Al confirmar, en una transacción: baja con ventana de 30 días y borrado de
//     todo lo que sirve para entrar (store.BorrarCuentaPropia). Después se
//     cierra la sesión en todas las apps con el mismo barrido del logout. No
//     espera a Rooms: si no contesta, la revocación de Matrix queda en el outbox,
//     la baja se confirma y la página lo dice (ADR 0091, enmienda del
//     2026-12-07).
//
// Lo que otros servicios guardan de la persona y la anonimización de la ficha
// los hace BarrerCuentasBorradas, en segundo plano.
package http

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/callaccess"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// rutaBorrarCuenta es la URL que publica Google Play. No se cambia.
const rutaBorrarCuenta = "/account/delete"

// identificadorCuenta es lo que la persona tiene que escribir para confirmar:
// su @usuario si lo tiene, y si no su correo.
func identificadorCuenta(u domain.User) string {
	if u.Username != "" {
		return "@" + u.Username
	}
	return u.Email
}

// coincideCuenta compara lo escrito con la cuenta sin exigir la arroba ni las
// mayúsculas: lo que se comprueba es la intención, no la mecanografía.
func coincideCuenta(escrito string, u domain.User) bool {
	e := strings.ToLower(strings.TrimSpace(escrito))
	if e == "" {
		return false
	}
	if u.Username != "" && strings.TrimPrefix(e, "@") == strings.ToLower(u.Username) {
		return true
	}
	return strings.EqualFold(e, u.Email)
}

// identificacionReciente dice si la sesión vale por sí sola como
// reautenticación: se abrió hace menos de frescuraStepUp y, si la cuenta tiene
// segundo factor, con él.
//
// El segundo factor tiene que ser uno que VERIFICA a la persona: TOTP (`mfa`/`otp`)
// o una passkey con verificación de usuario, que el login marca también con `mfa`.
// Una llave sin PIN (`webauthn` a secas) solo prueba que se tiene la llave, y
// borrar la cuenta no se deshace.
//
// Qué falta cuando no vale lo dice queFaltaParaReidentificarse, que es esta misma
// regla: una sola, para que la página no mande a arreglar algo distinto de lo que
// luego comprueba.
func identificacionReciente(sess domain.Session, u domain.User) bool {
	return queFaltaParaReidentificarse(sess, u, time.Now()) == yaReidentificada
}

// tieneCuentaPersonal dice si alguna de las membresías es la cuenta personal de
// la persona: su contenido se va con ella y la página lo tiene que decir.
func (s *Server) tieneCuentaPersonal(ctx context.Context, mems []domain.Membership) bool {
	for _, m := range mems {
		if m.Role != domain.RoleOwner {
			continue
		}
		if o, err := s.store.GetOrgByID(ctx, m.OrgID); err == nil && o.Personal() {
			return true
		}
	}
	return false
}

// handleAccountDeleteGet — GET /account/delete.
func (s *Server) handleAccountDeleteGet(w http.ResponseWriter, r *http.Request) {
	loc := i18n.From(r)
	sess, ok := s.currentSession(r)
	if !ok {
		// Vuelta del borrado: ya no hay sesión, y lo que se enseña no depende de
		// quién era. Cualquier otra visita sin sesión va a identificarse.
		if r.URL.Query().Get("hecho") == "1" {
			cuerpo := `<p class="sub">` + html.EscapeString(s.conPrivacidad(i18n.T(loc, "delete.done"))) + `</p>`
			// Solo un texto: la marca viene en la URL y no decide nada.
			if r.URL.Query().Get("rooms") == "pendiente" {
				cuerpo += `<p class="fp">` + html.EscapeString(i18n.T(loc, "delete.done_rooms_pending")) + `</p>`
			}
			escribirPagina(w, http.StatusOK, loginPage(loc, i18n.T(loc, "delete.done_title"),
				cuerpo+`<p class="alt"><a class="btn-link" href="`+html.EscapeString(s.suiteHomeURL())+`">`+
					html.EscapeString(i18n.T(loc, "account.back_to_suite"))+`</a></p>`))
			return
		}
		http.Redirect(w, r, withReturnTo("/login/", rutaBorrarCuenta), http.StatusFound)
		return
	}
	// «Volver a entrar» lleva la marca: lleva a entrar otra vez o al segundo factor,
	// lo que le falte a la sesión, y acaba aquí con ella ya valiendo. Sin esto,
	// quien entra por el SSO de su organización y tiene segundo factor volvía a
	// entrar por el SSO, llegaba con otra sesión sin él y la misma página: no podía
	// borrar su cuenta nunca.
	if r.URL.Query().Get(paramReidentificar) == "1" && s.reidentificarEnLaPagina(w, r, sess, rutaBorrarCuenta) {
		return
	}
	s.pintarBorrarCuenta(w, r, sess, http.StatusOK, "")
}

// pintarBorrarCuenta dibuja la página con un error opcional.
func (s *Server) pintarBorrarCuenta(w http.ResponseWriter, r *http.Request, sess domain.Session, status int, errMsg string) {
	loc := i18n.From(r)
	ctx := r.Context()
	esc := html.EscapeString
	user, err := s.store.GetUserByID(ctx, sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "account.load_failed"))
		return
	}
	bloquean, err := s.store.OrgsSinOtroAdministrador(ctx, nil, user.ID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "account.load_failed"))
		return
	}
	mems, _ := s.store.ListMembershipsForUser(ctx, user.ID)
	ident := identificadorCuenta(user)

	var b strings.Builder
	b.WriteString(`<p class="sub">` + esc(strings.ReplaceAll(i18n.T(loc, "delete.intro"), "{account}", ident)) + `</p>`)
	if errMsg != "" {
		b.WriteString(alertHTML(errMsg))
	}
	parrafo := func(titulo, texto string) {
		b.WriteString(`<h2 class="fp">` + esc(titulo) + `</h2><p class="fp">` + esc(texto) + `</p>`)
	}
	parrafo(i18n.T(loc, "delete.goes_title"), i18n.T(loc, "delete.goes"))
	parrafo(i18n.T(loc, "delete.stays_title"), i18n.T(loc, "delete.stays"))
	if s.tieneCuentaPersonal(ctx, mems) {
		b.WriteString(`<p class="fp">` + esc(i18n.T(loc, "delete.personal")) + `</p>`)
	}
	b.WriteString(`<p class="fp">` + esc(s.conPrivacidad(i18n.T(loc, "delete.grace"))) + `</p>`)

	if len(bloquean) > 0 {
		b.WriteString(alertHTML(i18n.T(loc, "delete.blocked")) + `<ul>`)
		for _, n := range bloquean {
			b.WriteString(`<li>` + esc(n) + `</li>`)
		}
		b.WriteString(`</ul>` + cancelarBorrado(loc))
		escribirPagina(w, status, loginPage(loc, i18n.T(loc, "delete.title"), b.String()))
		return
	}

	b.WriteString(cuerpoIdentificacionBorrar(loc, sess, user, time.Now(), func() bool { return s.totpConfirmed(r, sess.UserID) }, ident))
	escribirPagina(w, status, loginPage(loc, i18n.T(loc, "delete.title"), b.String()))
}

// cuerpoIdentificacionBorrar es la parte de /account/delete que dice cómo se
// demuestra que es ella, hasta el «Cancelar» del final. Con una identificación
// reciente no se pide nada más; sin ella, la contraseña, salvo que la cuenta tenga
// segundo factor (o no tenga contraseña): entonces solo vale volver a entrar.
//
// conCodigo consulta si la cuenta tiene código TOTP; solo se llama con una llave
// sin PIN (pasoSinSalida). Va aparte para probar el texto sin base de datos.
func cuerpoIdentificacionBorrar(loc string, sess domain.Session, user domain.User, ahora time.Time, conCodigo func() bool, ident string) string {
	esc := html.EscapeString
	var b strings.Builder
	volver := cancelarBorrado(loc)
	reciente := identificacionReciente(sess, user)
	conContrasena := !reciente && !user.MFAEnabled && user.PasswordHash != ""
	reauth := `<p class="alt"><a class="btn-link" href="` + esc(conReidentificar(rutaBorrarCuenta)) + `">` +
		esc(i18n.T(loc, "delete.reauth_link")) + `</a></p>`

	// Una llave sin PIN y ningún código: el paso del segundo factor solo ofrecería
	// la misma llave (pasoSinSalida). Se dice qué falta (delete.reauth_verify), y el
	// enlace va al formulario de entrada con la marca, para que la vuelta pida lo
	// que aún falte: sirve en cuanto la llave tiene PIN, con otra passkey que
	// verifique o, tras activar el código en Mi cuenta, con el paso del código.
	if !reciente && queFaltaParaReidentificarse(sess, user, ahora) == faltaElSegundoFactor && pasoSinSalida(sess.AMR, conCodigo) {
		entrar := `<p class="alt"><a class="btn-link" href="` + esc(withReturnTo("/login/", conReidentificar(rutaBorrarCuenta))) + `">` +
			esc(i18n.T(loc, "delete.reauth_link")) + `</a></p>`
		return `<p class="fp">` + esc(i18n.T(loc, "delete.reauth_verify")) + `</p>` + entrar + volver
	}

	if !reciente && !conContrasena {
		return `<p class="fp">` + esc(i18n.T(loc, "delete.reauth")) + `</p>` + reauth + volver
	}
	b.WriteString(`<form method="post" action="` + rutaBorrarCuenta + `">` +
		`<label for="confirm">` + esc(i18n.T(loc, "delete.confirm")) + ` <strong>` + esc(ident) + `</strong></label>` +
		`<input id="confirm" type="text" name="confirm" autocomplete="off" spellcheck="false" autocapitalize="none" required>`)
	if conContrasena {
		b.WriteString(`<label for="password">` + esc(i18n.T(loc, "common.password")) + `</label>` +
			`<input id="password" type="password" name="password" autocomplete="current-password" required>`)
	} else {
		b.WriteString(`<p class="fp hint">` + esc(i18n.T(loc, "delete.fresh")) + `</p>`)
	}
	b.WriteString(`<button type="submit">` + esc(i18n.T(loc, "delete.submit")) + `</button></form>`)
	if conContrasena {
		b.WriteString(reauth)
	}
	b.WriteString(volver)
	return b.String()
}

// cancelarBorrado es el «Cancelar» del final de /account/delete, de vuelta a Mi cuenta.
func cancelarBorrado(loc string) string {
	return `<p class="alt"><a class="btn-link" href="/account">` + html.EscapeString(i18n.T(loc, "common.cancel")) + `</a></p>`
}

// escribirPagina responde HTML sin caché: la página lleva datos de la cuenta. Con
// nosniff también aquí (aunque lo ponga el middleware): el navegador no adivina
// otro tipo que el HTML ya escapado.
func escribirPagina(w http.ResponseWriter, status int, cuerpo string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(cuerpo))
}

// conPrivacidad pone en un texto de la página la dirección a la que escribir a
// privacidad: privacy@ y el dominio de la suite que sale del issuer
// (privacy@sytue.eu en producción). Una fija mandaba a la de producción desde el
// efímero o staging.
func (s *Server) conPrivacidad(texto string) string {
	return strings.ReplaceAll(texto, "{privacy}", "privacy@"+suiteDomain(s.cfg.Issuer))
}

// handleAccountDeletePost — POST /account/delete.
func (s *Server) handleAccountDeletePost(w http.ResponseWriter, r *http.Request) {
	loc := i18n.From(r)
	sess, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, withReturnTo("/login/", rutaBorrarCuenta), http.StatusFound)
		return
	}
	if !s.sameOrigin(r) {
		httpFailHTML(w, r, http.StatusForbidden, i18n.T(loc, "common.bad_origin"))
		return
	}
	if err := r.ParseForm(); err != nil {
		httpFailHTML(w, r, http.StatusBadRequest, i18n.T(loc, "common.bad_form"))
		return
	}
	ctx := r.Context()
	user, err := s.store.GetUserByID(ctx, sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "account.load_failed"))
		return
	}
	if !coincideCuenta(r.Form.Get("confirm"), user) {
		s.pintarBorrarCuenta(w, r, sess, http.StatusUnprocessableEntity, i18n.T(loc, "delete.err_confirm"))
		return
	}
	if !identificacionReciente(sess, user) {
		// La contraseña solo vale sin segundo factor: con él, bastaría robar la
		// contraseña para borrar una cuenta que para entrar pide los dos.
		if user.MFAEnabled || user.PasswordHash == "" {
			s.pintarBorrarCuenta(w, r, sess, http.StatusUnauthorized, i18n.T(loc, "delete.reauth"))
			return
		}
		// El mismo cupo por cuenta que el login: con una cookie robada, esta página
		// no puede servir para probar contraseñas desde muchas IP.
		if s.acctLimiter != nil {
			if res, lerr := s.acctLimiter.Allow(ctx, "login:"+user.Email); lerr == nil && !res.Allowed {
				_ = s.store.Audit(ctx, nil, auditEntry(user.ID, sess.OrgID, "auth.login.locked", "", r))
				s.pintarBorrarCuenta(w, r, sess, http.StatusTooManyRequests, i18n.T(loc, msgTooManyTries))
				return
			}
		}
		if ok, verr := domain.VerifyPassword(r.Form.Get("password"), user.PasswordHash); verr != nil || !ok {
			_ = s.store.Audit(ctx, nil, auditEntry(user.ID, sess.OrgID, "user.self_delete.bad_password", "", r))
			s.pintarBorrarCuenta(w, r, sess, http.StatusUnauthorized, i18n.T(loc, "delete.err_password"))
			return
		}
	}

	// Las membresías se leen ANTES: después de confirmar siguen ahí —se van en la
	// purga—, pero así el orden no depende de eso. También las suspendidas: la foto se
	// quita de las fichas de todas.
	mems, _ := s.store.MembresiasAunSuspendidas(ctx, user.ID)
	var borrada bool
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		var e error
		borrada, e = s.store.BorrarCuentaPropia(ctx, q, user.ID)
		return e
	})
	switch {
	case errors.Is(err, store.ErrUnicoAdministrador):
		s.pintarBorrarCuenta(w, r, sess, http.StatusConflict, "")
		return
	case err != nil:
		// Antes decía «No se pudo cargar tu cuenta», que no era lo que pasaba ni
		// decía qué hacer.
		s.log.ErrorContext(ctx, "borrar mi cuenta", "user_id", user.ID, "error", err)
		httpFailHTML(w, r, estadoDeBajaFallida(err), s.conPrivacidad(i18n.T(loc, "delete.failed")))
		return
	}
	if borrada {
		_ = s.store.Audit(ctx, nil, auditEntry(user.ID, sess.OrgID, "user.self_deleted", user.ID, r))
		// La foto ya no existe en Sytue ID; esto la quita también de las fichas de
		// Contactos de cada organización. Sin esperar: la respuesta no depende de ello.
		sinCancelar := context.WithoutCancel(ctx)
		go func() {
			for _, m := range mems {
				if o, oerr := s.store.GetOrgByID(sinCancelar, m.OrgID); oerr == nil {
					s.propagateAvatarToContactsIn(sinCancelar, o.Slug, user.ID, "")
				}
			}
		}()
	}

	// Sin sesión en ninguna app: el mismo barrido que el logout, y de vuelta aquí.
	s.clearSessionCookie(w)
	destino := s.destinoTrasBorrar(ctx, user.ID)
	barrido := s.suiteLogoutURIs(ctx)
	if len(barrido) == 0 {
		http.Redirect(w, r, destino, http.StatusSeeOther)
		return
	}
	escribirPagina(w, http.StatusOK, logoutSweepPage(i18n.From(r), barrido, destino))
}

// estadoDeBajaFallida es el código de una baja que no se pudo hacer. Rooms ya no
// puede impedirla (la revocación de Matrix espera en el outbox), pero las
// llamadas de documentos sí, si se encienden (mig 0117): eso, y solo eso, es un
// 503 que se arregla solo al volver Rooms. Lo demás es el 500 de siempre.
func estadoDeBajaFallida(err error) int {
	if errors.Is(err, store.ErrRoomsNoContesta) || errors.Is(err, callaccess.ErrUnavailable) {
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

// destinoTrasBorrar es la página a la que vuelve la baja. Si Rooms no contestó,
// lo dice: las sesiones de Rooms que tenga abiertas se cierran cuando vuelva. Un
// fallo al preguntarlo no cambia nada: la baja ya está hecha.
func (s *Server) destinoTrasBorrar(ctx context.Context, userID string) string {
	destino := rutaBorrarCuenta + "?hecho=1"
	if desde, _ := s.store.RevocacionMatrixPendiente(ctx, userID); !desde.IsZero() {
		destino += "&rooms=pendiente"
	}
	return destino
}

// Cada cuánto y cuántas bajas propias atiende el barrido en una pasada.
const (
	BarridoCuentasBorradas = 10 * time.Minute
	loteCuentasBorradas    = 50
)

// BarrerCuentasBorradas termina las bajas propias pendientes: borra lo que los
// otros servicios guardan de cada persona y, vencida la ventana, anonimiza su
// ficha. Termina también las supresiones físicas que una organización ejecuta
// por una solicitud RGPD (admin_privacidad.go), sin esperar la ventana. Idempotente y seguro con varias réplicas a la vez: cada paso se
// comprueba en su WHERE.
//
// La anonimización —y con ella la purga de la cuenta personal y la supresión
// dada por terminada— espera a que Rooms confirme la revocación de Matrix que la
// baja dejó en el outbox (store.PurgarCuentaPropia); el borrado en los otros
// servicios no la necesita y no espera.
func (s *Server) BarrerCuentasBorradas(ctx context.Context) error {
	antes := time.Now().Add(-retencionBaja)
	// Un minuto más que la vida del access token, por los relojes.
	borrarDesde := time.Now().Add(-s.cfg.AccessTokenTTL - time.Minute)
	pend, err := s.store.CuentasPropiasPendientes(ctx, borrarDesde, antes, loteCuentasBorradas)
	if err != nil || len(pend) == 0 {
		return err
	}
	bases := s.basesUnaVez()
	defer bases.cerrar()
	for _, c := range pend {
		if !c.DatosBorrados {
			borrados, err := s.borrarDatosDeLaCuenta(ctx, bases, c)
			if err != nil {
				return err
			}
			if !borrados {
				continue
			}
		}
		// Una supresión RGPD (mig 0130) no espera la ventana: la organización ya
		// decidió y no hay restauración posible.
		if c.Supresion == "" && !c.ClosedAt.Before(antes) {
			continue
		}
		// Una supresión suelta antes sus fuentes congeladas, sin esperar al
		// interruptor de D6, y borra lo muerto que dejan (fuentes_de_bajas.go). Antes
		// de anonimizar: si falla, sigue abierta y se reintenta, en vez de darse por
		// terminada con esas copias ahí.
		if c.Supresion != "" {
			if err := s.soltarFuentesDeLaSupresion(ctx, bases, c.ID); err != nil {
				s.log.ErrorContext(ctx, "supresión RGPD: no se pudieron soltar o borrar sus fuentes retenidas", "user_id", c.ID, "error", err)
				continue
			}
		}
		personales, err := s.store.PurgarCuentaPropia(ctx, c.ID, antes)
		if err != nil {
			return err
		}
		if personales == nil {
			s.avisarSiEsperaARooms(ctx, c)
			continue
		}
		accion := "user.self_deleted.purged"
		if c.Supresion != "" {
			accion = "user.erased.purged"
			if err := s.store.CompletarSupresionRGPD(ctx, nil, c.Supresion); err != nil {
				return err
			}
		} else {
			// Ya anonimizada, la baja propia no la deshace nadie: lo que `alive_if`
			// daba por vivo (el plan aceptado de Photos) se borra ahora, con
			// account_purged. Lo demás de lo muerto ya se borró al borrar sus datos.
			// Sin `estricta` no devuelve error: lo que falla queda en el log.
			_ = s.purgarLoMuertoDeLaCuenta(ctx, bases, c.ID, false)
		}
		_ = s.store.Audit(ctx, nil, store.AuditEntry{
			Action: accion, Target: c.ID,
			Detail: map[string]any{"at": time.Now().UTC().Format(time.RFC3339), "personal_orgs": len(personales)},
		})
		// El contenido de su cuenta personal (correo, archivos, fotos...) ya está
		// en la cola de purga de organizaciones (PurgarCuentaPropia, mig 0129): lo
		// borra BarrerPurgasDeTenant, servicio a servicio.
	}
	return nil
}

// borrarDatosDeLaCuenta borra en los otros servicios los datos personales de `c` y
// los da por borrados. Si no se pudo, lo deja en el log y devuelve false sin error:
// la pasada sigue con la siguiente cuenta y esta se reintenta en la próxima. El
// error, solo si falla marcarlos, que para la pasada como antes.
func (s *Server) borrarDatosDeLaCuenta(ctx context.Context, bases *basesAbiertas, c store.CuentaPropiaPendiente) (bool, error) {
	if err := s.borrarDatosPersonales(ctx, bases, c.ID, c.Supresion != ""); err != nil {
		if soloPorRetencionLegal(err) {
			// Lo que falta lo conserva una retención legal (art. 17.3.e RGPD): no
			// es un fallo que arreglar, y se reintenta hasta que se libere.
			s.log.WarnContext(ctx, "borrar mi cuenta: una retención legal conserva datos; no se da por terminado", "user_id", c.ID, "error", err)
			return false, nil
		}
		// Error y no aviso: mientras falle, ni se borran esos datos ni se purga la
		// ficha, y el plazo de un mes del RGPD sigue corriendo.
		s.log.ErrorContext(ctx, "borrar mi cuenta: no se pudieron borrar los datos en otros servicios", "user_id", c.ID, "error", err)
		return false, nil
	}
	return true, s.store.MarcarDatosPersonalesBorrados(ctx, c.ID)
}

// esperaLargaARooms es cuánto puede esperar una purga a que Rooms confirme la
// revocación de Matrix antes de que el aviso pase a error. Una semana no es una
// caída de Rooms: es una revocación que Rooms rechaza siempre (un 409 si el
// usuario de Synapse tiene rol de administrador) y que hay que resolver a mano
// (docs/operations.md).
const esperaLargaARooms = 7 * 24 * time.Hour

// avisarSiEsperaARooms deja en el registro por qué no se purgó una baja cuya
// ficha ya tocaba anonimizar, si es porque Rooms no ha confirmado su revocación
// (store.PurgarCuentaPropia, que es la que decide). Sin esto, una purga que no
// llega nunca no deja rastro.
//
// La espera se mide desde que se encoló la revocación, no desde la baja: una
// supresión RGPD sobre una cuenta cerrada hace meses encola una nueva sin tocar
// closed_at, y medida desde ahí la primera pasada con Rooms caído ya era un error
// que mandaba a resolver a mano un 409 que no existía.
func (s *Server) avisarSiEsperaARooms(ctx context.Context, c store.CuentaPropiaPendiente) {
	desde, err := s.store.RevocacionMatrixPendiente(ctx, c.ID)
	if err != nil || desde.IsZero() {
		return
	}
	const msg = "borrar mi cuenta: la purga espera a que Rooms confirme la revocación de Matrix"
	if time.Since(desde) > esperaLargaARooms {
		s.log.ErrorContext(ctx, msg, "user_id", c.ID, "esperando_desde", desde, "closed_at", c.ClosedAt)
		return
	}
	s.log.WarnContext(ctx, msg, "user_id", c.ID, "esperando_desde", desde, "closed_at", c.ClosedAt)
}

// borrarDatosPersonales borra en cada servicio de merge.DatosDeLaPersona las filas
// de esta persona, y después lo muerto suyo (lo_muerto_de_bajas.go). Cada base se
// abre una vez por pasada.
//
// Con `supresion` (una solicitud RGPD ya ejecutada), lo muerto que no se pudo
// borrar detiene el borrado como el resto de sus datos: son copias de su contenido,
// y la supresión no se da por terminada mientras sigan ahí. En una baja propia es
// una limpieza más y no detiene nada (purgarLoMuertoDeLaCuenta).
//
// Con `supresion`, además, lo privado de Mail en cada organización donde lo tiene
// (H1, correo_privado_de_bajas.go): el correo congelado, los envíos privados y la
// entrada privada, con su cola congelada cancelada antes. Si no se puede, o una
// retención legal lo conserva, la supresión tampoco se da por terminada. Una baja
// propia no lo toca: esa se queda como estaba.
//
// Y, con las mismas reglas, la entrada privada del Hub y de Calendar
// (entrada_privada_de_bajas.go): sus claves públicas, sus aparatos y lo sellado
// para ella.
func (s *Server) borrarDatosPersonales(ctx context.Context, bases *basesAbiertas, userID string, supresion bool) error {
	for _, d := range merge.DatosDeLaPersona {
		db, hay, err := bases.base(ctx, d.Servicio)
		switch {
		case err != nil:
			return err
		case !hay:
			return fmt.Errorf("borrar datos personales: la base de %s no existe", d.Servicio)
		}
		if _, err := merge.BorrarPersona(ctx, db, d.Tablas, userID, s.documentCallRevoker()); err != nil {
			return err
		}
	}
	muerto := s.purgarLoMuertoDeLaCuenta(ctx, bases, userID, supresion)
	if !supresion {
		return muerto
	}
	return errors.Join(muerto, s.purgarCorreoPrivadoDeLaSupresion(ctx, bases, userID),
		s.purgarEntradaPrivadaDeLaSupresion(ctx, bases, userID))
}
