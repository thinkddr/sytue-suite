// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// REIDENTIFICARSE CON EL SEGUNDO FACTOR TRAS UN SSO (hallazgo 26).
//
// Soltar una fuente, vaciar o traspasar una bóveda, empezar de cero y borrar la
// cuenta exigen una identificación reciente y, si la cuenta tiene segundo factor,
// con él (authn.IdentificacionReciente en los servicios; identificacionReciente
// aquí). Quien entra con contraseña lo da siempre: el login pide el código a toda
// cuenta con `mfa_enabled`. Quien entra por el SSO de su organización, no: la
// sesión nace con amr=["federated"] o ["saml"] y nada le pedía el código después.
// Volver a entrar daba otra sesión igual, así que una cuenta SSO con segundo
// factor no pasaba NUNCA esa comprobación, y la única salida era que un
// administrador le reseteara el MFA. Una cuenta sin salida propia.
//
// El SSO de la organización no cuenta como segundo factor (authn.SegundoFactor):
// es el primer factor de esa cuenta, y lo que pase dentro del IdP corporativo
// Sytue no lo ve. Lo que se hace es pedir, sobre la sesión SSO recién abierta, el
// paso del segundo factor de siempre —TOTP o una passkey que verifica—, el mismo
// que ya se pedía para entrar en la consola (desviarAStepUp).
//
// Cuándo: cuando la petición pide una identificación reciente. En /authorize eso
// es `max_age`, y la vuelta del login que obliga a hacer lleva paramReidentificar
// porque ya no lleva `max_age` (vueltaTrasIdentificarse: con él era un bucle); y
// también el «volver a entrar» del relevo cuando empezar de cero falta por la
// identificación (relevoSalidas.Reentrar). En las páginas de Sytue ID que no pasan
// por /authorize (borrar la cuenta), la misma marca en su enlace de «volver a
// entrar» (reidentificarEnLaPagina). Cualquier `max_age`, no solo el 0
// de soltar una fuente: también el del bloqueo de las apps nativas o el de la
// consola. Es lo que ya le pasa a quien entra con contraseña, a quien el login de
// `max_age` le pide el código siempre; con esto el SSO queda igual, no por encima.
package http

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// paramReidentificar marca una autorización, o una página de Sytue ID, a la que se
// llega para identificarse otra vez: si la cuenta tiene segundo factor, la sesión
// tiene que acreditarlo antes de seguir.
//
// Un cliente que la añada por su cuenta solo se pide más a sí mismo, y uno que la
// quite no se ahorra nada: el que decide si la identificación basta es el servicio,
// con el `auth_time` y el `amr` del token.
const paramReidentificar = "sytue_reauth"

// conReidentificar añade la marca a una ruta interna ya construida. Si la ruta no
// se puede leer, la devuelve tal cual: sin la marca se vuelve a lo de antes, que
// emitía el código sin pedir nada.
func conReidentificar(ruta string) string {
	u, err := url.Parse(ruta)
	if err != nil {
		return ruta
	}
	q := u.Query()
	q.Set(paramReidentificar, "1")
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// pideReidentificarse dice si la autorización quiere una identificación reciente:
// lleva `max_age` (OIDC Core §3.1.2.1) o viene del login que este mismo pidió.
func pideReidentificarse(req authzRequest) bool {
	return req.MaxAge != nil || req.Reidentificar
}

// faltaSegundoFactor dice si, antes de emitir el código, hay que pedir el segundo
// factor: la petición quiere una identificación reciente, la sesión no trae NINGÚN
// segundo factor (un SSO, o la contraseña sola) y la cuenta lo tiene.
//
// cuentaConMFA lee la cuenta y solo se llama si lo anterior se cumple: es una
// consulta a la base que la inmensa mayoría de las autorizaciones no necesita.
//
// Ningún segundo factor (hasMFA), y no «ninguno que verifique» (authn.SegundoFactor),
// a propósito: lo que sale del paso es una sesión con `mfa` (el código) o con
// `webauthn` (la passkey del mismo formulario), y cualquiera de las dos pasa aquí
// sin más. Así el paso se pide como mucho una vez por viaje y no hay bucle posible,
// tampoco con una llave sin PIN, que con la regla estricta volvería a dar `webauthn`
// y otra vuelta al formulario sin salida. Esa sesión la acepta la consola
// (requireStepUp) y la rechaza el servicio que exige verificación, como antes: con
// ella se vuelve a entrar con la contraseña y el código, o se le pone un PIN a la
// llave, que es lo que dice el relevo (errEmpezarDeCeroVerificar). Quien entra por
// SSO no tenía esa salida, y es a quien le falta este paso.
//
// La frescura no se mira aquí: la resuelven antes `max_age` y, sin él, la marca
// (pideIdentificarseOtraVez): una sesión que llega hasta aquí es reciente, y el
// paso conserva su `auth_time` (sesionTrasElCodigo).
func faltaSegundoFactor(ctx context.Context, req authzRequest, sess domain.Session, cuentaConMFA func(context.Context) (bool, error)) (bool, error) {
	if !pideReidentificarse(req) || hasMFA(sess.AMR) {
		return false, nil
	}
	return cuentaConMFA(ctx)
}

// desviarAlSegundoFactor es faltaSegundoFactor en /authorize: si falta, manda al
// paso del segundo factor con la vuelta `volver` y devuelve true; si no se puede
// comprobar, contesta server_error al cliente (también true). Con false, la
// autorización sigue.
func (s *Server) desviarAlSegundoFactor(w http.ResponseWriter, r *http.Request, req authzRequest, sess domain.Session, clientID, volver string, redirectErr func(code, desc string)) bool {
	falta, err := faltaSegundoFactor(r.Context(), req, sess, func(ctx context.Context) (bool, error) {
		u, err := s.store.GetUserByID(ctx, sess.UserID)
		return u.MFAEnabled, err
	})
	if err != nil {
		redirectErr("server_error", "")
		return true
	}
	if !falta {
		return false
	}
	if err := s.pedirSegundoFactor(w, r, sess, clientID, volver); err != nil {
		redirectErr("server_error", "")
	}
	return true
}

// pedirSegundoFactor manda a completar el segundo factor sobre la sesión que ya
// existe (no se vuelve a pedir el primero: lo que falta es el segundo). Emite el
// token de continuación que consume el formulario del paso 2; `volver` es a donde
// lleva el código correcto, y la salida «Volver a iniciar sesión» del formulario.
//
// La continuación lleva el `amr` y el `auth_time` de esta sesión: la que abre el
// código los conserva y añade `mfa` (sesionTrasElCodigo). El paso prueba el
// segundo factor, no vuelve a identificar a nadie, así que una sesión de hace días
// sigue siendo de hace días: para una identificación reciente hay que volver a
// entrar (pideIdentificarseOtraVez, queFaltaParaReidentificarse).
func (s *Server) pedirSegundoFactor(w http.ResponseWriter, r *http.Request, sess domain.Session, clientID, volver string) error {
	if err := s.beginMFAStepUp(w, r, sess.UserID, sess.OrgID, volver, sess.AMR, sess.AuthTime); err != nil {
		return err
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(sess.UserID, sess.OrgID, "auth.mfa.challenge", clientID, r))
	stepURL := "/login/?" + url.Values{
		"return_to": {volver},
		"step_up":   {"1"},
	}.Encode()
	http.Redirect(w, r, stepURL, http.StatusFound)
	return nil
}

// faltaParaReidentificarse es lo que le falta a una sesión para valer como
// identificación reciente en una página de Sytue ID.
type faltaParaReidentificarse int

const (
	// yaReidentificada: vale tal cual.
	yaReidentificada faltaParaReidentificarse = iota
	// faltaEntrar: la sesión es de hace más de frescuraStepUp; volver a entrar.
	faltaEntrar
	// faltaElSegundoFactor: es reciente, pero la cuenta tiene segundo factor y la
	// sesión no lo acredita (un SSO, o una llave sin PIN).
	faltaElSegundoFactor
)

// queFaltaParaReidentificarse es la regla de identificacionReciente separando lo
// que falta, porque se arregla de dos formas distintas.
//
// La frescura va primero a propósito: con una sesión SSO de hace días, el paso del
// segundo factor daría una sesión «de ahora» cuyo primer factor es de hace días.
// Se vuelve a entrar, y el segundo factor se pide sobre esa entrada recién hecha.
func queFaltaParaReidentificarse(sess domain.Session, u domain.User, ahora time.Time) faltaParaReidentificarse {
	switch {
	case sess.AuthTime.IsZero() || ahora.Sub(sess.AuthTime) > frescuraStepUp:
		return faltaEntrar
	case u.MFAEnabled && !authn.SegundoFactor(sess.AMR):
		return faltaElSegundoFactor
	}
	return yaReidentificada
}

// reidentificarEnLaPagina lleva a quien llega a una página de Sytue ID con la marca
// (paramReidentificar) por lo que le falte a su sesión: volver a entrar si es vieja,
// y el paso del segundo factor si es reciente y no lo acredita. Devuelve si ya ha
// contestado; si no, la página se pinta como siempre.
//
// Las dos vueltas llevan la marca y acaban aquí: la del login con una sesión
// recién abierta, y la del segundo factor con una que ya lo acredita, que pasa sin
// más. Cada desvío espera a que la persona haga algo: no hay bucle que corra solo.
func (s *Server) reidentificarEnLaPagina(w http.ResponseWriter, r *http.Request, sess domain.Session, ruta string) bool {
	u, err := s.store.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		// La página lee la cuenta otra vez y dice que no pudo cargarla.
		return false
	}
	return s.llevarAReidentificarse(w, r, sess, u, ruta, func() bool { return s.totpConfirmed(r, sess.UserID) })
}

// llevarAReidentificarse es reidentificarEnLaPagina con la cuenta ya leída y la
// consulta del código TOTP aparte (conCodigo, que solo se hace con una llave sin
// PIN): así se prueba sin base de datos que una llave sin PIN y sin código no va al
// paso del segundo factor, donde daría vueltas sin fin.
func (s *Server) llevarAReidentificarse(w http.ResponseWriter, r *http.Request, sess domain.Session, u domain.User, ruta string, conCodigo func() bool) bool {
	vuelta := conReidentificar(ruta)
	switch queFaltaParaReidentificarse(sess, u, time.Now()) {
	case faltaEntrar:
		http.Redirect(w, r, withReturnTo("/login/", vuelta), http.StatusFound)
		return true
	case faltaElSegundoFactor:
		if pasoSinSalida(sess.AMR, conCodigo) {
			// La página dice qué falta y cómo conseguirlo (pintarBorrarCuenta).
			return false
		}
		if err := s.pedirSegundoFactor(w, r, sess, "", vuelta); err != nil {
			s.log.WarnContext(r.Context(), "reidentificar: no se pudo pedir el segundo factor", "error", err)
			return false
		}
		return true
	case yaReidentificada:
	}
	return false
}

// pasoSinSalida dice si mandar al paso del segundo factor sería dar vueltas: la
// sesión entró con una passkey que no verificó a la persona (llaveSinVerificar) y
// la cuenta no tiene código TOTP. El formulario del paso ofrece el código, que no
// existe, y la passkey, que vuelve a ser la misma llave sin PIN: otra sesión igual
// y otra vez al paso, sin fin. Lo que falta no se arregla ahí sino fuera —ponerle
// un PIN a la llave, añadir en Mi cuenta una passkey que verifique o activar allí
// el código TOTP (las dos piden solo frescura, que esta sesión tiene)—, y eso es lo
// que la página tiene que decir. Entrar con la contraseña no lo arregla: la cuenta
// tiene passkey, así que pide el segundo factor y vuelve a ofrecer la misma llave.
//
// conCodigo lee la cuenta y solo se llama con una llave sin PIN: es una consulta
// que el resto de sesiones no necesita. Si falla, cuenta como sin código: lo peor
// es enseñar la explicación con su enlace a entrar, que no deja a nadie dentro de
// un bucle.
func pasoSinSalida(amr []string, conCodigo func() bool) bool {
	return llaveSinVerificar(amr) && !conCodigo()
}

// llaveSinVerificar dice si la sesión entró con una passkey sin verificación de
// usuario: `webauthn` sin un segundo factor que verifique (authn.SegundoFactor).
func llaveSinVerificar(amr []string) bool {
	return slices.Contains(amr, "webauthn") && !authn.SegundoFactor(amr)
}
