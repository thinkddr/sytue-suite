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
	"html"
	"net/http"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"

	"git.sytue.eu/sytue/one/services/id/internal/i18n"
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
			nombre := c.Name
			if strings.TrimSpace(nombre) == "" {
				nombre = i18n.T(loc, "passkeys.unnamed")
			}
			cuando := i18n.T(loc, "passkeys.added_on") + " " + fecha(loc, c.CreatedAt.Local(), false)
			if c.LastUsedAt != nil {
				cuando += " · " + i18n.T(loc, "passkeys.used_on") + " " + fecha(loc, c.LastUsedAt.Local(), false)
			} else {
				cuando += " · " + i18n.T(loc, "passkeys.never_used")
			}
			b.WriteString(`<li class="pk-item">` +
				`<span class="pk-ico">` + iconKey + `</span>` +
				`<span class="pk-body"><span class="pk-name">` + esc(nombre) + `</span>` +
				`<span class="pk-when">` + esc(cuando) + `</span></span>` +
				`<form method="post" action="/account/passkeys/delete">` +
				`<input type="hidden" name="credential_id" value="` + esc(c.ID) + `">` +
				`<button type="submit" class="s-btn" aria-label="` + esc(i18n.T(loc, "passkeys.remove")+" "+nombre) + `">` + esc(i18n.T(loc, "passkeys.remove")) + `</button>` +
				`</form></li>`)
		}
		b.WriteString(`</ul>`)
	}

	b.WriteString(bloqueAltaPasskey(loc, "/account#claves", "", ""))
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
	return `<div class="pk-add" id="pk-add" hidden` + vueltas + `>` +
		`<div class="row2"><div>` +
		`<label for="pk-name">` + esc(i18n.T(loc, "passkeys.name")) + `</label>` +
		`<input type="text" id="pk-name" maxlength="60" placeholder="` + esc(i18n.T(loc, "passkeys.name_placeholder")) + `" autocomplete="off">` +
		`</div><button type="button" id="pk-go"` +
		` data-add="` + esc(i18n.T(loc, "passkeys.add")) + `"` +
		` data-wait="` + esc(i18n.T(loc, "passkeys.confirming")) + `"` +
		` data-err="` + esc(i18n.T(loc, "passkeys.failed")) + `"` +
		` data-dup="` + esc(i18n.T(loc, "passkeys.already")) + `"` +
		` data-cancel="` + esc(i18n.T(loc, "passkeys.cancelled")) + `">` +
		esc(i18n.T(loc, "passkeys.add")) + `</button></div>` +
		`<p class="pk-err" id="pk-err" hidden role="alert"></p>` +
		// Lo enseña el script si el alta contesta passkey_reauth (ver passkeysScript).
		`<div id="pk-reauth" hidden>` + avisoVolverAEntrar(loc, "passkeys.reauth", vuelta) + `</div></div>`
}

// handlePasskeyDelete quita una passkey del usuario (formulario POST, PRG).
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

	// Guard contra dejar la cuenta con el segundo factor activado y ningún factor
	// con el que cumplirlo: si esta es la última passkey y no hay TOTP confirmado,
	// quitarla dejaría mfa_enabled=true sin nada detrás, y la siguiente aplicación
	// que exija MFA daría un paso imposible en vez de un acceso. Se rechaza y se
	// dice cómo salir del paso.
	creds, err := s.store.ListCredentialsForUser(r.Context(), sess.UserID)
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(i18n.From(r), "passkeys.load_failed"))
		return
	}
	if len(creds) <= 1 && !s.totpConfirmed(r, sess.UserID) {
		user, uerr := s.store.GetUserByID(r.Context(), sess.UserID)
		if uerr == nil && user.MFAEnabled {
			http.Redirect(w, r, "/account?pk=ultima#claves", http.StatusSeeOther)
			return
		}
	}

	var borrada bool
	ctx := r.Context()
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		var e error
		borrada, e = s.store.DeleteCredentialForUser(ctx, q, sess.UserID, id)
		return e
	})
	if err != nil {
		httpFailHTML(w, r, http.StatusInternalServerError, i18n.T(i18n.From(r), "passkeys.remove_failed"))
		return
	}
	if borrada {
		_ = s.store.Audit(r.Context(), nil,
			auditEntry(sess.UserID, sess.OrgID, "webauthn.credential.removed", id, r))
		s.avisarSeguridad(r.Context(), sess.OrgID, sess.UserID, "security.passkey.removed", nil)
	}
	http.Redirect(w, r, "/account?pk=borrada#claves", http.StatusSeeOther)
}
