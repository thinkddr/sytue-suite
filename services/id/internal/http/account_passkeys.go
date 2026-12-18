// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Tarjeta «Claves de acceso» de /account: alta, renombrado y baja de passkeys
// desde la interfaz. El registro WebAuthn ya existía como API con Bearer
// (webauthn.go); lo que faltaba era poder usarlo desde el navegador con la
// sesión abierta, que es como lo hace una persona.
//
// Es la única parte del self-service que necesita JavaScript, porque
// navigator.credentials.create() no tiene equivalente en HTML. El alta se
// degrada con dignidad: si el navegador no soporta WebAuthn, el bloque de alta
// no aparece y el resto de la tarjeta —lista y bajas, que son formularios
// normales— sigue funcionando.
package http

import (
	_ "embed"
	"errors"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// passkeysCSS estiliza la lista de claves. Contenido puro (sin <style>): su
// sha256 entra en la CSP (ver cspStyleHashes en middleware).
const passkeysCSS = `.pk-list{margin:14px 0 0;padding:0;list-style:none}` +
	`.pk-item{display:flex;align-items:center;gap:10px;padding:11px 0;border-bottom:1px solid var(--border)}` +
	`.pk-item:last-child{border-bottom:0}` +
	`.pk-ico{flex:none;width:32px;height:32px;border-radius:8px;display:grid;place-items:center;` +
	`background:var(--bg);border:1px solid var(--border);color:var(--muted)}` +
	`.pk-ico svg{width:16px;height:16px}` +
	`.pk-body{flex:1;min-width:0}` +
	`.pk-name{font-size:14px;font-weight:600;overflow-wrap:anywhere}` +
	`.pk-when{margin-top:2px;color:var(--muted);font-size:12px}` +
	`.pk-add{margin-top:16px;padding-top:16px;border-top:1px solid var(--border)}` +
	`.pk-add .row2{display:flex;gap:8px;align-items:flex-end}` +
	`.pk-add .row2>div{flex:1;min-width:0}` +
	`.pk-add label{margin:0 0 4px}` +
	`.pk-add button{margin:0;width:auto;flex:none;padding:10px 14px;white-space:nowrap}` +
	`.pk-none{margin:12px 0 0;color:var(--muted);font-size:13px;line-height:1.5}`

// passkeysScript da de alta una passkey desde «Mi cuenta». Mismo baile
// base64url ↔ ArrayBuffer que el login (WebAuthn habla en binario y JSON no),
// pero con create() en vez de get(). Su sha256 entra en la CSP: sin
// 'unsafe-inline' y recalculado solo si se edita (ver cspScriptHashes).
//
// Dos cosas que estaban mal y hacían que esto pareciera roto sin serlo:
//
//   - No reenviaba `excludeCredentials`, así que un dispositivo que ya guardaba
//     una passkey de esta cuenta contestaba InvalidStateError y el alta fallaba
//     siempre. Ahora se manda, y el navegador avisa en vez de reventar.
//   - Todos los desenlaces se aplanaban al mismo «no se pudo»: cancelar el
//     diálogo, tener ya la llave registrada y que fallara el servidor se leían
//     igual. Se distinguen por el `name` de la excepción, y los textos vienen
//     del catálogo por data-* en vez de estar escritos en castellano aquí
//     dentro, que es lo que había.
//
// El guion vive en e2e/alta.js, como los del desbloqueo, para que la prueba de
// packages/offline/src/matrix/sytue-id-pages.test.ts lo ejecute: siendo una
// constante de Go solo se podían buscar trozos de su texto.
//
//go:embed e2e/alta.js
var passkeysScript string

// avisoVolverAEntrarPasskeys es lo que dice la tarjeta ante passkey_reauth, de
// vuelta a ella misma. Lo pinta el servidor tras la baja por formulario (?pk=reauth)
// y lo enseña el script del alta: el mismo texto.
func avisoVolverAEntrarPasskeys(loc string) string {
	return avisoVolverAEntrar(loc, "passkeys.reauth", "/account#claves")
}

// passkeysSectionHTML construye la tarjeta con las claves del usuario.
func (s *Server) passkeysSectionHTML(r *http.Request, userID string) string {
	esc := html.EscapeString
	loc := i18n.From(r)
	var b strings.Builder

	b.WriteString(`<p class="hint">` + esc(i18n.T(loc, "passkeys.hint")) + `</p>`)
	b.WriteString(avisoDelAlta(loc, r.URL.Query().Get("pk")))

	creds, err := s.store.ListCredentialsForUser(r.Context(), userID)
	if err != nil {
		b.WriteString(`<p class="pk-none">` + esc(i18n.T(loc, "passkeys.load_failed")) + `</p>`)
		return b.String()
	}
	if len(creds) == 0 {
		b.WriteString(`<p class="pk-none">` + esc(i18n.T(loc, "passkeys.none")) + `</p>`)
	} else {
		b.WriteString(`<ul class="pk-list">`)
		for _, c := range creds {
			b.WriteString(filaPasskeyHTML(loc, c))
		}
		b.WriteString(`</ul>`)
	}

	b.WriteString(bloqueAltaPasskey(loc, "/account#claves", "", ""))
	return b.String()
}

// nombreDePasskey es el nombre con el que sale una passkey en la tarjeta y en su
// confirmación.
func nombreDePasskey(loc string, c domain.WebAuthnCredential) string {
	if strings.TrimSpace(c.Name) == "" {
		return i18n.T(loc, "passkeys.unnamed")
	}
	return c.Name
}

// filaPasskeyHTML es una passkey de la lista, con su botón de quitar. El botón lleva
// a la confirmación (GET, handlePasskeyDeleteConfirm): mandaba la baja directamente,
// y quitar una passkey se lleva también sus sobres de la clave de desbloqueo.
func filaPasskeyHTML(loc string, c domain.WebAuthnCredential) string {
	esc := html.EscapeString
	nombre := nombreDePasskey(loc, c)
	cuando := i18n.T(loc, "passkeys.added_on") + " " + fecha(loc, c.CreatedAt.Local(), false)
	if c.LastUsedAt != nil {
		cuando += " · " + i18n.T(loc, "passkeys.used_on") + " " + fecha(loc, c.LastUsedAt.Local(), false)
	} else {
		cuando += " · " + i18n.T(loc, "passkeys.never_used")
	}
	return `<li class="pk-item">` +
		`<span class="pk-ico">` + iconKey + `</span>` +
		`<span class="pk-body"><span class="pk-name">` + esc(nombre) + `</span>` +
		`<span class="pk-when">` + esc(cuando) + `</span></span>` +
		`<form method="get" action="` + rutaQuitarPasskey + `">` +
		`<input type="hidden" name="credential_id" value="` + esc(c.ID) + `">` +
		`<button type="submit" class="s-btn" aria-label="` + esc(i18n.T(loc, "passkeys.remove")+" "+nombre) + `">` + esc(i18n.T(loc, "passkeys.remove")) + `</button>` +
		`</form></li>`
}

// rutaQuitarPasskey es la confirmación (GET) y la baja (POST) de una passkey en
// /account.
const rutaQuitarPasskey = "/account/passkeys/delete"

// abreLosDatosAlQuitar dice si la confirmación de quitar `cred` avisa de que los datos
// cifrados dejarán de abrirse donde no lo estén ya. Es la regla de «Mi cuenta»
// (SeguridadCard.tsx, `ultima || last_unlock_way`): la última passkey, siempre,
// porque no todo sobre de contraseña viejo está marcado (la 0135 marca desde la
// auditoría solo los que no dejan duda); y la que es lo único que todavía abre la
// clave (ultimaQueAbre), aunque queden otras. Si los sobres no se pueden leer, solo
// la última, como antes.
func abreLosDatosAlQuitar(cred domain.WebAuthnCredential, creds []domain.WebAuthnCredential, sobres []store.UnlockEnvelopeRow, errSobres error) bool {
	if len(creds) == 1 {
		return true
	}
	return errSobres == nil && ultimaQueAbre(sobres, creds) == b64u.EncodeToString(cred.CredID)
}

// queDiceQuitar decide qué enseña la confirmación de quitar una passkey, con lo que
// le quedaría a la cuenta sin ella (`queda`) y su `mfa_enabled` de ahora. Es la regla
// de quitarPasskey, sin tocar nada: si el POST se va a negar, la negativa con la que
// vuelve a la tarjeta (`ultima`, `exigido`), para no preguntar algo que luego se niega;
// si no, si con la baja se apaga el segundo paso.
//
// La confirmación decía «se desactivará el segundo paso y volverá a bastar tu
// contraseña» a quien su organización se lo exige, y el POST después se negaba. La
// política solo se lee si la baja lo apaga, como en apagarSeNiega, y si no se puede
// leer el error vuelve: el POST tampoco la quitaría.
func queDiceQuitar(mfa bool, queda store.FactoresDeEntrada, exigido func() (bool, error)) (negativa string, apaga bool, err error) {
	if queda.SinFormaDeEntrar() {
		return "ultima", false, nil
	}
	if err := apagarSeNiega(mfa, queda, exigido); err != nil {
		if errors.Is(err, errSegundoPasoObligatorio) {
			return "exigido", false, nil
		}
		return "", false, err
	}
	return "", mfa && !queda.SegundoPaso(), nil
}

// cuerpoQuitarPasskey es la página que confirma quitar una passkey: lo mismo que el
// diálogo de «Mi cuenta». Con qué ya no se podrá entrar, que se apaga el segundo
// paso si es la última passkey y no hay app de autenticación, y el aviso de los datos
// cifrados si toca. La baja lleva confirm=1, sin el que el POST vuelve aquí.
func cuerpoQuitarPasskey(loc string, cred domain.WebAuthnCredential, apagaElSegundoPaso, abreLosDatos bool) string {
	esc := html.EscapeString
	clave := "passkeys.remove_confirm"
	if apagaElSegundoPaso {
		clave = "passkeys.remove_last_confirm"
	}
	var b strings.Builder
	b.WriteString(`<p class="sub">` + esc(strings.ReplaceAll(i18n.T(loc, clave), "{name}", nombreDePasskey(loc, cred))) + `</p>`)
	if abreLosDatos {
		b.WriteString(alertHTML(i18n.T(loc, "passkeys.last_unlocks")))
	}
	b.WriteString(`<form method="post" action="` + rutaQuitarPasskey + `">` +
		`<input type="hidden" name="credential_id" value="` + esc(cred.ID) + `">` +
		`<input type="hidden" name="confirm" value="1">` +
		`<button type="submit">` + esc(i18n.T(loc, "passkeys.remove")) + `</button></form>` +
		`<p class="alt"><a class="btn-link" href="/account#claves">` + esc(i18n.T(loc, "common.cancel")) + `</a></p>`)
	return b.String()
}

// avisoDelAlta es el aviso de la tarjeta según el ?pk= con el que vuelve el alta o
// la baja.
func avisoDelAlta(loc, pk string) string {
	switch pk {
	case "ok":
		return okMsgHTML(i18n.T(loc, "passkeys.added"))
	case "borrada":
		return okMsgHTML(i18n.T(loc, "passkeys.removed"))
	case "ultima":
		return alertHTML(i18n.T(loc, "passkeys.last_one"))
	case "exigido":
		return alertHTML(i18n.T(loc, "passkeys.org_requires"))
	case "reauth":
		// Baja por el formulario sin identificación reciente (passkey_reauth).
		return avisoVolverAEntrarPasskeys(loc)
	case "sinprf":
		// D4: el autenticador no dio PRF. La passkey sirve para entrar, pero no abre
		// los datos cifrados: se dice, en vez de «passkey añadida» sin más.
		return alertHTML(i18n.T(loc, "e2e.passkey_no_prf"))
	}
	return ""
}

// bloqueAltaPasskey es el alta de una passkey: el de la tarjeta de «Mi cuenta» y el
// de /e2e/passkey/nueva (D4). `vuelta` es a donde vuelve el aviso de identificarse
// otra vez; `back` y `noprf`, las vueltas del script tras el alta (con PRF, por
// /e2e/passkey; sin ella, al aviso). Vacías, las de la tarjeta.
func bloqueAltaPasskey(loc, vuelta, back, noprf string) string {
	esc := html.EscapeString
	vueltas := ""
	if back != "" {
		vueltas += ` data-back="` + esc(back) + `"`
	}
	if noprf != "" {
		vueltas += ` data-noprf="` + esc(noprf) + `"`
	}
	// hidden por defecto: el script lo muestra solo si el navegador sabe WebAuthn.
	// Al revés (mostrar y ocultar) el botón parpadearía en los que no lo soportan.
	// pk-form envuelve el formulario para que alta.js lo esconda al enseñar los códigos:
	// .row2 lleva display:flex, que le gana al atributo hidden.
	return `<div class="pk-add" id="pk-add" hidden` + vueltas + `>` +
		`<div id="pk-form"><div class="row2"><div>` +
		`<label for="pk-name">` + esc(i18n.T(loc, "passkeys.name")) + `</label>` +
		`<input type="text" id="pk-name" maxlength="60" placeholder="` + esc(i18n.T(loc, "passkeys.name_placeholder")) + `" autocomplete="off">` +
		`</div><button type="button" id="pk-go"` +
		` data-add="` + esc(i18n.T(loc, "passkeys.add")) + `"` +
		` data-wait="` + esc(i18n.T(loc, "passkeys.confirming")) + `"` +
		` data-err="` + esc(i18n.T(loc, "passkeys.failed")) + `"` +
		` data-dup="` + esc(i18n.T(loc, "passkeys.already")) + `"` +
		` data-cancel="` + esc(i18n.T(loc, "passkeys.cancelled")) + `">` +
		esc(i18n.T(loc, "passkeys.add")) + `</button></div></div>` +
		`<p class="pk-err" id="pk-err" hidden role="alert"></p>` +
		// Lo enseña el script si el alta contesta passkey_reauth (ver passkeysScript).
		`<div id="pk-reauth" hidden>` + avisoVolverAEntrar(loc, "passkeys.reauth", vuelta) + `</div>` +
		bloqueCodigosDelAlta(loc) + `</div>`
}

// bloqueCodigosDelAlta es donde alta.js enseña los códigos de recuperación que da la
// primera passkey de una cuenta SSO (codigosConLaPrimeraPasskey): llegan en la
// respuesta del alta y no se vuelven a ver, así que la página no sigue hasta que la
// persona marca que los ha guardado. Sin la casilla, el «Continuar» de siempre los
// perdía con un clic de más (como en CodigosRecuperacion.tsx de «Mi cuenta» web).
//
// La maqueta y los estilos son los de recoveryCodesBody (securityCSS); la lista y la
// descarga las rellena el guion, porque los códigos no pasan por el HTML. Va oculto:
// el resto de altas no lo enseñan nunca.
func bloqueCodigosDelAlta(loc string) string {
	t := func(k string) string { return html.EscapeString(i18n.T(loc, k)) }
	return `<div id="pk-codes" hidden>` +
		`<p class="rc-intro">` + t("passkeys.codes_intro") + `</p>` +
		`<ul class="rc-list" id="pk-codes-list"></ul>` +
		`<label class="check"><input type="checkbox" id="pk-codes-ok"> ` + t("passkeys.codes_saved") + `</label>` +
		`<div class="rc-actions">` +
		`<a class="rc-dl" id="pk-codes-dl" href="#" download="sytue-codigos-recuperacion.txt">` + t("common.download") + `</a>` +
		`<button type="button" id="pk-codes-go" disabled>` + t("common.continue") + `</button>` +
		`</div></div>`
}

// handlePasskeyDeleteConfirm — GET /account/passkeys/delete?credential_id= — pide
// confirmar la baja de una passkey, con el aviso de los datos cifrados si es lo que
// los abre. Solo lee: la baja es el POST.
//
// La verja de la identificación reciente va también aquí: confirmar algo que el POST
// va a negar es hacer perder un paso.
func (s *Server) handlePasskeyDeleteConfirm(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login/?return_to=/account", http.StatusFound)
		return
	}
	if verjaPasskeys(sess.AuthTime, time.Now()) != nil {
		http.Redirect(w, r, "/account?pk=reauth#claves", http.StatusSeeOther)
		return
	}
	loc := i18n.From(r)
	ctx := r.Context()
	id := r.URL.Query().Get("credential_id")
	if !uuidRe.MatchString(id) {
		http.Redirect(w, r, "/account#claves", http.StatusSeeOther)
		return
	}
	creds, err := s.store.ListCredentialsForUser(ctx, sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "passkeys.load_failed"))
		return
	}
	i := slices.IndexFunc(creds, func(c domain.WebAuthnCredential) bool { return c.ID == id })
	if i < 0 {
		// Ya no está (otra pestaña la quitó) o no es suya: la lista dice lo que hay.
		http.Redirect(w, r, "/account#claves", http.StatusSeeOther)
		return
	}
	user, err := s.store.GetUserByID(ctx, sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "account.load_failed"))
		return
	}
	// Lo que le quedaría sin ella, leído como lo lee la baja (store.FactoresDe), y la
	// misma regla (queDiceQuitar): si el POST se va a negar, se dice ya.
	queda, err := s.store.FactoresDe(ctx, s.store.DB(), sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "passkeys.load_failed"))
		return
	}
	queda.Passkeys = len(creds) - 1
	negativa, apaga, err := queDiceQuitar(user.MFAEnabled, queda, func() (bool, error) { return s.segundoPasoExigido(ctx, sess.UserID) })
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(loc, "passkeys.load_failed"))
		return
	}
	if negativa != "" {
		http.Redirect(w, r, "/account?pk="+negativa+"#claves", http.StatusSeeOther)
		return
	}
	sobres, errSobres := s.store.UnlockEnvelopes(ctx, sess.UserID)
	abre := abreLosDatosAlQuitar(creds[i], creds, sobres, errSobres)
	// «Volverá a bastar tu contraseña» solo con contraseña, como «Mi cuenta». Con SSO
	// también se apaga, pero ahí el segundo paso de Sytue ID no es por donde entra.
	escribirPagina(w, http.StatusOK, loginPage(loc, i18n.T(loc, "passkeys.remove_title"),
		cuerpoQuitarPasskey(loc, creds[i], apaga && queda.ConContrasena, abre)))
}

// handlePasskeyDelete quita una passkey del usuario (formulario POST, PRG). Sin
// confirm=1 no quita nada y lleva a la confirmación: es lo que manda una pestaña con
// la /account de antes, cuyo botón «Quitar» hacía la baja de un clic.
func (s *Server) handlePasskeyDelete(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login/?return_to=/account", http.StatusFound)
		return
	}
	if !s.sameOrigin(r) {
		httpFailHTML(w, r, http.StatusForbidden, i18n.T(i18n.From(r), "common.bad_origin"))
		return
	}
	// Quitar una passkey retira también sus sobres de la clave de desbloqueo: con la
	// sesión sola, una robada podía forzar a la persona a empezar de cero. La regla
	// es la de la API (verjaPasskeys), y la tarjeta dice cómo volver a entrar.
	if verjaPasskeys(sess.AuthTime, time.Now()) != nil {
		http.Redirect(w, r, "/account?pk=reauth#claves", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpFailHTML(w, r, http.StatusBadRequest, i18n.T(i18n.From(r), "common.bad_form"))
		return
	}
	id := r.Form.Get("credential_id")
	if !uuidRe.MatchString(id) {
		http.Redirect(w, r, "/account#claves", http.StatusSeeOther)
		return
	}
	if r.Form.Get("confirm") != "1" {
		http.Redirect(w, r, rutaQuitarPasskey+"?"+url.Values{"credential_id": {id}}.Encode(), http.StatusSeeOther)
		return
	}

	// La regla es la de la API (quitarPasskey): la última passkey de una cuenta sin
	// TOTP apaga el segundo paso, y lo que se niega es quedarse sin nada con lo que
	// entrar (?pk=ultima) o apagarlo a quien su organización se lo exige (?pk=exigido).
	borrada, apagado, err := s.quitarPasskey(r.Context(), sess.UserID, id)
	if errors.Is(err, errSinFormaDeEntrar) {
		http.Redirect(w, r, "/account?pk=ultima#claves", http.StatusSeeOther)
		return
	}
	if errors.Is(err, errSegundoPasoObligatorio) {
		http.Redirect(w, r, "/account?pk=exigido#claves", http.StatusSeeOther)
		return
	}
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(i18n.From(r), "passkeys.remove_failed"))
		return
	}
	if borrada {
		s.avisarPasskeyQuitada(r, sess.OrgID, sess.UserID, id, apagado)
	}
	http.Redirect(w, r, "/account?pk=borrada#claves", http.StatusSeeOther)
}
