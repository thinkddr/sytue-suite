/* SPDX-License-Identifier: Apache-2.0 */
/*
 * Relevo del desbloqueo (ADR 0084 y 0085): la página que Sytue ID pinta al acabar la
 * autorización, en lugar de la redirección, cuando la app lo pide
 * (`sytue_unlock=1` en la web, `sytue_unlock_key=<clave pública>` en las nativas).
 *
 * Abre aquí, en el navegador, el sobre de la clave de desbloqueo con la KEK que
 * acaba de derivar la página de inicio de sesión; si la cuenta no tiene ninguna,
 * la crea; si el sobre de ese factor falta o es viejo (contraseña cambiada, passkey
 * nueva), lo rehace con la clave que ya tiene este navegador. Deja la clave en el
 * almacén de este origen, sin nada legible (comun.js), para el puente de las apps
 * web y, para una app nativa, la añade cifrada a su clave efímera a la URL de
 * vuelta. Al servidor solo sube el sobre, que no puede abrir.
 *
 * Pase lo que pase, la persona vuelve a la app: sin desbloquear, si hace falta.
 */
(function (global) {
  "use strict";
  var E = global.SytueE2E;
  if (!E) return;
  function noop() {}

  function pendingFor(cfg, pending, now) {
    if (!pending || !E.sealedKey(pending.kek) || typeof pending.at !== "number")
      return null;
    var age = now - pending.at;
    // Derivada hace menos de diez minutos y ANTES de abrirse esta sesión (con
    // margen): una que llega después es de un intento que no abrió ninguna.
    if (age < 0 || age > E.PENDING_TTL || age + 30000 < (cfg.auth_age || 0))
      return null;
    if (pending.kind === "password")
      return pending.kdf && pending.kdf.salt === cfg.salt ? pending : null;
    if (pending.kind === "passkey")
      return (cfg.creds || []).indexOf(pending.cred) >= 0 ? pending : null;
    return null;
  }

  /**
   * Decide y guarda. Devuelve `{ unlocked, blob }` (la clave queda guardada en el
   * almacén, nunca en el resultado) o `{ lost: true, changed, passkey, startOver }`
   * cuando lo que se acaba de usar no abre la clave de la cuenta y este navegador no
   * la tiene: `changed` si es la contraseña y su sobre ya no abre (se restableció),
   * `passkey` si una passkey de la persona todavía la abre.
   *
   * Los bytes de la clave de desbloqueo existen aquí solo lo que tarda cada paso
   * (abrir el sobre, cerrar uno nuevo, entregarla a una app nativa) y se ponen a
   * cero al acabar; lo que queda es la CryptoKey del puente y la copia cifrada.
   */
  E.relay = function (cfg, opts) {
    opts = opts || {};
    var f = opts.fetch || global.fetch.bind(global);
    var now = (opts.now || Date.now)();
    var envelopes = cfg.envelopes || [];
    /**
     * Sube un sobre (comun.js, `putEnvelope`). Si el servidor lo rechaza, el error
     * lleva su `code` (el de la API): empezar de cero puede rechazarse por algo que
     * la persona sí puede arreglar, y la página tiene que saber qué para decirlo.
     */
    function put(env, reset) {
      return E.putEnvelope(f, cfg.sub, env, reset);
    }
    function sealFor(p, key, prfInput) {
      return E.sealEnvelope({
        kek: p.kek,
        kind: p.kind,
        user: cfg.sub,
        cred: p.kind === "passkey" ? p.cred : "",
        kdf:
          p.kind === "password"
            ? p.kdf
            : { alg: "webauthn-prf-hkdf-sha256", prf_salt: E.b64(prfInput) },
        key: key,
      });
    }
    /**
     * Deja la clave en el almacén (si no estaba ya) y, para una app nativa, la
     * cifra para su clave efímera. `key` son bytes que esta función pone a cero.
     */
    var serverPw = null;
    envelopes.forEach(function (e) {
      if (e.kind === "password") serverPw = e;
    });
    function deliver(key, legacy, stored, pwEnv) {
      var keep = [E.store.del("pending").catch(noop)];
      var record = Promise.resolve(stored);
      if (key && !stored) record = E.saveUnlock(cfg.sub, key);
      // La copia del sobre de contraseña vigente: el que acaba de cerrarse, o el
      // del servidor (ADR 0085, cambio de contraseña).
      keep.push(
        record.then(function () {
          return E.keepPassword(cfg.sub, pwEnv || serverPw).catch(noop);
        }),
      );
      var native = !!(key && cfg.app_key);
      var ikms = Promise.all(
        (legacy || []).map(function (l) {
          return E.revealLegacy(l).then(
            function (ikm) {
              return { item: l, ikm: ikm };
            },
            function () {
              return null;
            },
          );
        }),
      ).then(function (list) {
        return list.filter(Boolean);
      });
      keep.push(
        ikms.then(function (list) {
          if (!list.length) return undefined;
          return Promise.all(
            list.map(function (x) {
              return E.legacyKey(x.item, x.ikm);
            }),
          ).then(function (items) {
            return E.store.put("legacy:" + cfg.sub, {
              v: 2,
              items: items,
              at: now,
            });
          });
        }),
      );
      return Promise.all(keep)
        .then(function () {
          return ikms;
        })
        .then(function (list) {
          if (!native) return { unlocked: !!key, blob: "" };
          return E.sealDelivery(cfg.app_key, {
            v: 1,
            sub: cfg.sub,
            key: E.b64(key),
            legacy: list.map(function (x) {
              var out = { kind: x.item.kind };
              if (x.item.salt) out.salt = x.item.salt;
              if (x.item.credential_id)
                out.credential_id = x.item.credential_id;
              out.ikm = E.b64(x.ikm);
              return out;
            }),
          }).then(function (blob) {
            return { unlocked: true, blob: blob };
          });
        })
        .then(
          function (r) {
            E.wipe(key);
            return ikms.then(function (list) {
              list.forEach(function (x) {
                E.wipe(x.ikm);
              });
              return r;
            });
          },
          function (err) {
            E.wipe(key);
            throw err;
          },
        );
    }
    /** La clave guardada en bytes (para rehacer un sobre o una entrega nativa). */
    function storedBytes(stored) {
      return E.revealUnlock(cfg.sub, stored);
    }

    return Promise.all([
      E.load("pending").catch(noop),
      E.load("auk:" + cfg.sub).catch(noop),
      E.passkeyPRFInput(),
    ]).then(function (r) {
      var p = pendingFor(cfg, r[0], now);
      var stored = r[1];
      var prfInput = r[2];
      if (stored && cfg.hint && stored.hint !== cfg.hint) stored = null;
      var legacy = p && p.legacy ? p.legacy : [];
      if (!p) {
        if (!stored) return deliver(null, [], null);
        // Ya desbloqueado en este navegador: a la web no hay nada que darle; a una
        // app nativa, su copia cifrada para ella.
        if (!cfg.app_key) return deliver(null, [], stored).then(unlocked);
        return storedBytes(stored)
          .then(function (key) {
            return deliver(key, [], stored);
          })
          .then(function (r) {
            // Sin teclear nada ahora: la entrega sale de lo que ya había aquí.
            r.stored = true;
            return r;
          });
      }
      var env = null;
      envelopes.forEach(function (e) {
        if (
          e.kind === p.kind &&
          (p.kind === "password" || e.credential_id === p.cred)
        )
          env = e;
      });
      return (
        env
          ? E.openEnvelope(p.kek, cfg.sub, env).catch(noop)
          : Promise.resolve(null)
      ).then(function (opened) {
        if (opened) {
          if (stored && !cfg.app_key) {
            E.wipe(opened);
            return deliver(null, legacy, stored).then(unlocked);
          }
          return deliver(opened, legacy, stored);
        }
        if (stored || !cfg.hint) {
          // Rehacer el sobre de este factor con la clave que ya tiene este navegador
          // (contraseña cambiada, passkey nueva), o crear la clave de la cuenta.
          var first = !stored;
          return (
            stored ? storedBytes(stored) : Promise.resolve(E.random(32))
          ).then(function (key) {
            var sealed = null;
            return sealFor(p, key, prfInput)
              .then(function (e) {
                sealed = e;
                return put(e, false);
              })
              .then(
                function () {
                  return deliver(key, legacy, stored, sealed);
                },
                function () {
                  // Una clave nueva que el servidor rechaza (otro dispositivo creó
                  // la suya a la vez) no se guarda: la siguiente vez se abre la suya.
                  if (first) {
                    E.wipe(key);
                    return deliver(null, legacy, null);
                  }
                  return deliver(key, legacy, stored);
                },
              );
          });
        }
        // Una passkey que aún no tiene sobre y un navegador sin la clave, en una cuenta
        // con sobre de contraseña: se dice que entre una vez con la contraseña aquí;
        // desde entonces bastará la passkey.
        if (p.kind === "passkey" && serverPw) {
          return deliver(null, legacy, null).then(function (r) {
            r.enroll = true;
            return r;
          });
        }
        // Lo que se acaba de usar no abre la clave de la cuenta y este navegador no la
        // tiene. Se ofrece «Empezar de cero», tras confirmar. Antes solo se ofrecía
        // con un sobre de contraseña que ya no abre; una cuenta cuya clave solo
        // cerraban passkeys (la primera vez entró con una, o un admin le quitó las
        // passkeys) volvía sin nada, y sin contraseña que «escribir una vez» (SSO)
        // tampoco servía el aviso de la passkey: sin bóveda para siempre.
        // `passkey` dice que una passkey suya todavía la abre: es mejor entrar con
        // ella que empezar de cero, que borra también su sobre. El servidor solo deja
        // empezar de cero con identificación reciente y, si la cuenta tiene segundo
        // factor, verificada; si no, la página dice cuál de las dos falta y con qué
        // entrar (`startOver` rechaza con el `code` de la API).
        var lost = {
          lost: true,
          changed: p.kind === "password" && !!env,
          passkey: envelopes.some(function (e) {
            return (
              e.kind === "passkey" &&
              (cfg.creds || []).indexOf(e.credential_id) >= 0 &&
              !(p.kind === "passkey" && e.credential_id === p.cred)
            );
          }),
          startOver: function () {
            var key = E.random(32);
            var sealed = null;
            return sealFor(p, key, prfInput)
              .then(function (e) {
                sealed = e;
                return put(e, true);
              })
              .then(
                function () {
                  return deliver(key, legacy, null, sealed);
                },
                function (err) {
                  E.wipe(key);
                  throw err;
                },
              );
          },
        };
        if (lost.changed) return lost;
        // Sin sobre de este factor esto volvía sin clave guardando lo de la
        // transición 0082 para el puente; se sigue guardando aunque no empiece de cero.
        return deliver(null, legacy, null).then(function () {
          return lost;
        });
      });
    });
  };
  function unlocked(r) {
    r.unlocked = true;
    return r;
  }

  /**
   * A dónde vuelve el relevo: `auto` para salir solo y `manual` para el botón «Volver a
   * la aplicación». La entrega nativa va en la URL (`sytue_unlock`).
   *
   * En Android, la vuelta a un esquema propio (`sytue-mail://auth/callback`) sale sola
   * como `intent://…#Intent;scheme=…;end`: Chrome no siempre deja a una página abrir un
   * esquema propio sin un gesto reciente, y el relevo ya ha esperado al cifrado; el
   * intent es la forma que Chrome documenta para abrir una app. El botón lleva la URL
   * del esquema tal cual, que con el gesto de la persona abre cualquier navegador. Sin
   * `package`: si otra app registrara el mismo esquema, el código no le sirve sin el
   * verificador PKCE y la entrega solo la abre la clave efímera de la app que la pidió.
   */
  E.returnTo = function (next, blob, ua, web) {
    // Solo una vuelta navegable (comun.js, `safeReturn`): el destino sale del bloque
    // de datos del documento y acaba en `location` y en el enlace de «Volver».
    var url = E.safeReturn(next);
    if (!url) return { auto: "", manual: "" };
    // A una app WEB, en el fragmento: el navegador lo conserva al seguir las
    // redirecciones del callback y no lo manda a ningún servidor ni a sus registros.
    // Solo lo abre el puente de esa app (bridge.js, `handoff`).
    if (blob && web)
      return {
        auto: url.split("#")[0] + "#sytue_unlock=" + blob,
        manual: url.split("#")[0] + "#sytue_unlock=" + blob,
      };
    if (blob)
      url += (url.indexOf("?") < 0 ? "?" : "&") + "sytue_unlock=" + blob;
    var m = /^([a-z][a-z0-9+.-]*):\/\/([^#]*)$/i.exec(url);
    if (!m || /^https?$/i.test(m[1]) || !/\bAndroid\b/.test(ua || ""))
      return { auto: url, manual: url };
    return {
      auto: "intent://" + m[2] + "#Intent;scheme=" + m[1] + ";end",
      manual: url,
    };
  };

  /**
   * Qué hace la página con el resultado del relevo.
   *
   * Lo nuevo es el puente de una app web que trae su clave (`cfg.web` y
   * `cfg.app_key`): lo único que le sirve es una entrega. Volver sin ella dejaba a
   * la app pidiendo «Iniciar sesión» otra vez, sin fin y sin decir por qué.
   *
   * - `go` también cuando la clave ya estaba en este navegador y nadie ha
   *   tecleado nada ahora: la clave es de la cuenta y vive en Sytue ID, así que se
   *   entrega sin preguntar. Antes pedía un clic aquí; era un paso más por cada app
   *   (en Safari, cada una tiene su puente aparte) para algo que la persona ya
   *   había decidido al entrar. El origen de la vuelta lo comprueba el servidor
   *   (`origenDelPuente`, `quiereRelevo`): solo vuelve a una app web de la suite.
   * - `login`: no hay clave que entregar y aún no se ha tecleado la contraseña:
   *   se pide (la autorización con `prompt=login`, una sola vez).
   * - `failed`: tampoco tras teclearla. Se explica y se ofrece repetir o volver.
   *
   * Las apps nativas igual, con una diferencia. Antes volvían sin clave cuando el
   * navegador no la tenía. Entonces cada app hacía otro viaje a Sytue ID con
   * `prompt=login`: con iniciar sesión no bastaba. Ahora se pide la contraseña en
   * este mismo viaje. Pero una nativa vuelve igual aunque no haya clave: no se
   * queda en `failed`. Entrar en la app no depende del desbloqueo, y es la app la
   * que enseña su candado.
   */
  E.relayOutcome = function (cfg, r) {
    if (r.enroll) return "enroll";
    if (r.lost) return "lost";
    if (!cfg.app_key || r.blob) return "go";
    // Recién identificada (dos minutos) cuenta como tecleada: pedirlo otra vez no
    // cambiaría nada.
    var fresh = typeof cfg.auth_age === "number" && cfg.auth_age < 120000;
    if (cfg.login && !cfg.typed && !fresh) return "login";
    return cfg.web === true ? "failed" : "go";
  };

  var doc = global.document;
  var el = doc && doc.getElementById("e2e-relay");
  if (!el) return;
  var cfg = JSON.parse(el.textContent);
  var gone = false;
  var link = doc.getElementById("e2e-next");
  function go(blob) {
    if (gone) return;
    gone = true;
    var to = E.returnTo(
      cfg.next,
      blob,
      global.navigator ? global.navigator.userAgent : "",
      cfg.web === true,
    );
    // Una vuelta que no es navegable no se sigue ni se enlaza: quedarse aquí.
    if (!to.auto) return;
    if (link) link.href = to.manual;
    // Por si el navegador no deja salir solo hacia el esquema de una app móvil.
    global.setTimeout(function () {
      var manual = doc.getElementById("e2e-manual");
      if (manual) manual.hidden = false;
    }, 1500);
    global.location.replace(to.auto);
  }
  var timer = global.setTimeout(function () {
    go("");
  }, 20000);
  /** Cambia «Desbloqueando…» por una sección; false si la página no la tiene. */
  function show(id) {
    var section = doc.getElementById(id);
    if (!section) return false;
    var busy = doc.getElementById("e2e-working");
    if (busy) busy.hidden = true;
    section.hidden = false;
    return true;
  }
  E.relay(cfg).then(
    function (r) {
      var outcome = E.relayOutcome(cfg, r);
      global.clearTimeout(timer);
      if (outcome === "enroll" && show("e2e-passkey-first")) return;
      if (outcome === "login") {
        // La entrada tecleada es una ruta de este origen (/oauth2/authorize…): solo
        // se sigue si lo es (comun.js, `safeReturn`); si no, como si fallara.
        var login =
          typeof cfg.login === "string" && cfg.login.charAt(0) === "/"
            ? E.navigableReturn(cfg.login)
            : "";
        if (login) {
          gone = true;
          global.location.replace(login);
          return;
        }
        outcome = "failed";
      }
      if (outcome === "failed" && show("e2e-failed")) return;
      if (outcome !== "lost") {
        go(r.blob);
        return;
      }
      var working = doc.getElementById("e2e-working");
      var lost = doc.getElementById("e2e-lost");
      var check = doc.getElementById("e2e-understood");
      var restart = doc.getElementById("e2e-restart");
      if (working) working.hidden = true;
      if (lost) lost.hidden = false;
      // El texto de siempre habla de una contraseña restablecida; si lo usado nunca
      // tuvo sobre, el otro. Y si una passkey suya aún abre la clave, se dice.
      var changedText = doc.getElementById("e2e-lost-changed");
      var newText = doc.getElementById("e2e-lost-new");
      var passkeyText = doc.getElementById("e2e-lost-passkey");
      if (!r.changed && changedText && newText) {
        changedText.hidden = true;
        newText.hidden = false;
      }
      if (r.passkey && passkeyText) passkeyText.hidden = false;
      if (check && restart) {
        check.addEventListener("change", function () {
          restart.disabled = !check.checked;
        });
        restart.addEventListener("click", function () {
          if (!check.checked) return;
          restart.disabled = true;
          r.startOver().then(
            function (d) {
              go(d.blob);
            },
            function (err) {
              // Rechazado por la identificación: se dice qué falta y la página se
              // queda con las salidas (volver a entrar, «Mi cuenta»). Volver a la
              // app sin decir nada llevaba a repetir lo mismo sin fin; con una
              // llave sin PIN, para siempre. El botón queda desactivado: pulsarlo
              // otra vez con esta sesión daría lo mismo.
              var why = {
                unlock_reset_reauth: "e2e-reset-reauth",
                unlock_reset_verify: "e2e-reset-verify",
              }[(err && err.code) || ""];
              var text = why && doc.getElementById(why);
              var ways = doc.getElementById("e2e-reset-ways");
              if (text && ways) {
                text.hidden = false;
                ways.hidden = false;
                return;
              }
              go("");
            },
          );
        });
      }
    },
    function () {
      go("");
    },
  );
})(typeof window !== "undefined" ? window : globalThis);
