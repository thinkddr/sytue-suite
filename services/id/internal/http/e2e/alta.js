/* SPDX-License-Identifier: Apache-2.0 */
// El alta de una passkey desde la tarjeta de «Mi cuenta» y desde /e2e/passkey/nueva
// (passkeysScript en account_passkeys.go). Vive en un fichero, como los demás guiones
// de estas páginas, para que packages/offline/src/matrix/sytue-id-pages.test.ts lo
// ejecute como lo hace el navegador: en una constante de Go solo se podía buscar
// trozos de texto, y ninguna prueba recorría sus desenlaces. Va escrito como estaba,
// un trozo por línea, y sin pasos de empaquetado: lo que se sirve es esto tal cual.
(function(){
var w=document.getElementById('pk-add');if(!w){return;}
if(!window.PublicKeyCredential||!navigator.credentials||!navigator.credentials.create){return;}
w.hidden=false;var E=window.SytueE2E;
var b=document.getElementById('pk-go'),n=document.getElementById('pk-name'),e=document.getElementById('pk-err'),v=document.getElementById('pk-reauth');
function fail(m){if(e){e.textContent=m;e.hidden=false;}b.disabled=false;b.textContent=b.dataset.add;}
// passkey_reauth: el aviso con su enlace ya está en la tarjeta, oculto. Se enseña
// en el sitio y el botón vuelve, como en fail(). Navegar a la URL del aviso no
// servía la segunda vez: con la misma URL el navegador no recarga y el botón se
// quedaba en «Confirmando…» sin decir nada.
function reauth(){if(e){e.hidden=true;}if(v){v.hidden=false;}b.disabled=false;b.textContent=b.dataset.add;}
// Las vueltas tras el alta salen del bloque (data-back, data-noprf: las de
// /e2e/passkey/nueva) y solo se siguen si son navegables (comun.js); si no, las de
// la tarjeta. Si la vuelta es esta misma página con otro fragmento, asignarla no
// recarga (el segundo alta sin PRF dejaba el botón en «Confirmando…»), así que se
// recarga.
function ir(u,def){var a=document.createElement('a');a.href=(E&&u&&E.navigableReturn(u))||def;
var r=a.href.split('#')[0]===location.href.split('#')[0];window.location=a.href;if(r){location.reload();}}
function d(s){s=s.replace(/-/g,'+').replace(/_/g,'/');while(s.length%4){s+='=';}var x=atob(s),a=new Uint8Array(x.length),i=0;for(;i<x.length;i++){a[i]=x.charCodeAt(i);}return a.buffer;}
function c(buf){var a=new Uint8Array(buf),s='',i=0;for(;i<a.length;i++){s+=String.fromCharCode(a[i]);}return btoa(s).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'');}
// Una respuesta que no es 2xx se convierte en un error con nombre: `reauth` si el
// servicio pide identificarse otra vez (passkey_reauth), que tiene salida propia;
// cualquier otra cosa es el «no se pudo» de siempre.
function chk(r){if(r.ok){return r;}return r.json().catch(function(){return null;}).then(function(j){
throw {name:j&&j.error&&j.error.code==='passkey_reauth'?'reauth':'srv'};});}
// ADR 0085: la passkey nueva desbloquea desde ya. Se pide la PRF al crearla; si el
// autenticador la da, su KEK (CryptoKey no extraíble) queda en el almacén para
// /e2e/passkey, que cierra con ella la clave de desbloqueo sin pedir nada más. Si
// no la da, esa página la pide una vez.
//
// D4: la PRF se pide SIEMPRE, también sin el desbloqueo cargado (`prf:{}`), para
// saber si el autenticador la tiene: `enabled` al crearla, o ya los resultados.
// Sin ella la passkey sirve para entrar pero no abrirá los datos cifrados, y se
// dice (la vuelta data-noprf, o el aviso sinprf de la tarjeta) en vez de «passkey
// añadida».
function prf(cr){var x=cr.getClientExtensionResults?cr.getClientExtensionResults():{};var f=x&&x.prf&&x.prf.results&&x.prf.results.first;
if(!E||!f){return Promise.resolve();}var raw=new Uint8Array(f.buffer||f).slice();
return E.passkeyKEK(raw).then(function(k){return E.store.put('enroll',{v:2,cred:c(cr.rawId),kek:k,at:Date.now()});}).catch(function(){});}
// D4: la primera passkey de una cuenta SSO trae códigos de recuperación en la
// respuesta del alta (codigosConLaPrimeraPasskey en webauthn.go), y no se vuelven a
// ver: el servicio solo guarda su hash. Se enseñan donde estaba el botón
// (bloqueCodigosDelAlta) y la vuelta de siempre espera a que la persona marque que
// los ha guardado; antes de esto se iba a /e2e/passkey y se perdían. La descarga es
// el mismo .txt que la de los códigos del TOTP (recoveryCodesBody), una línea por
// código. «Seguir sin desbloquear» (pk-skip, solo en /e2e/passkey/nueva) se esconde
// mientras tanto: también se los llevaba. Si la página no tiene el bloque, se sigue
// como siempre.
function codigos(rc,seguir){var q=document.getElementById('pk-codes'),l=document.getElementById('pk-codes-list'),
ok=document.getElementById('pk-codes-ok'),g=document.getElementById('pk-codes-go'),dl=document.getElementById('pk-codes-dl'),fm=document.getElementById('pk-form'),
sk=document.getElementById('pk-skip');
if(!q||!l||!ok||!g){return false;}var txt='',i=0;
for(;i<rc.length;i++){var li=document.createElement('li');li.textContent=String(rc[i]);l.appendChild(li);txt+=rc[i]+'\r\n';}
if(dl){dl.href='data:text/plain;charset=utf-8,'+encodeURIComponent(txt);}
if(fm){fm.hidden=true;}if(sk){sk.hidden=true;}if(e){e.hidden=true;}q.hidden=false;g.disabled=true;
ok.addEventListener('change',function(){g.disabled=!ok.checked;});
g.addEventListener('click',function(){if(ok.checked){g.disabled=true;seguir();}});return true;}
b.addEventListener('click',function(){
if(e){e.hidden=true;}if(v){v.hidden=true;}b.disabled=true;b.textContent=b.dataset.wait;var cr=null;
fetch('/account/passkeys/begin',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'})
.then(chk).then(function(r){return r.json();}).then(function(o){
return (E?E.passkeyPRFInput():Promise.resolve(null)).then(function(first){
var ex=(o.excludeCredentials||[]).map(function(k){return {type:k.type,id:d(k.id)};});
var pk={challenge:d(o.challenge),rp:o.rp,
user:{id:d(o.user.id),name:o.user.name,displayName:o.user.displayName},
pubKeyCredParams:o.pubKeyCredParams,timeout:o.timeout,attestation:o.attestation,
excludeCredentials:ex,authenticatorSelection:o.authenticatorSelection};
pk.extensions={prf:first?{eval:{first:first}}:{}};
return navigator.credentials.create({publicKey:pk});});
}).then(function(x){cr=x;return prf(cr);}).then(function(){var a=cr.response;return fetch('/account/passkeys/finish',{method:'POST',
headers:{'Content-Type':'application/json'},body:JSON.stringify({id:cr.id,rawId:c(cr.rawId),type:cr.type,
name:(n&&n.value)||'',attestationObject:c(a.attestationObject),clientDataJSON:c(a.clientDataJSON)})});})
.then(chk).then(function(r){return r.json().catch(function(){return null;});}).then(function(j){
var pe=(cr.getClientExtensionResults?cr.getClientExtensionResults():{}).prf,
sinPRF=!pe||(pe.enabled!==true&&!(pe.results&&pe.results.first));
function seguir(){if(sinPRF){ir(w.dataset.noprf,'/account?pk=sinprf#claves');return;}
// data-back viaja dentro del return_to de /e2e/passkey, y ir() solo mira esa URL, que
// es de este origen: sin filtrarla aquí, una vuelta que navigableReturn rechaza
// llegaba entera a la página siguiente. Se filtra con la misma regla que data-noprf.
var bk=w.dataset.back;if(!(E&&bk&&E.navigableReturn(bk))){bk='/account?pk=ok#claves';}
ir('/e2e/passkey?cred='+c(cr.rawId)+'&return_to='+encodeURIComponent(bk),'/account?pk=ok#claves');}
var rc=j&&j.recovery_codes;if(rc&&rc.length&&codigos(rc,seguir)){return;}seguir();})
// Cada desenlace dice lo suyo. Cancelar el diálogo del sistema NO es un error del
// que haya que informar como si algo se hubiera roto, y «ya la tienes registrada»
// es la respuesta a la pregunta que se estaba haciendo. Y «vuelve a entrar» se dice
// con su salida: la tarjeta lo pinta con el enlace.
.catch(function(err){var k=err&&err.name;if(E){E.store.del('enroll').catch(function(){});}
if(k==='reauth'){reauth();return;}
fail(k==='NotAllowedError'?b.dataset.cancel:(k==='InvalidStateError'?b.dataset.dup:b.dataset.err));});
});})();
