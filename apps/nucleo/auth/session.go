// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package auth mantiene la sesión contra Sytue ID.
//
// Hay UNA sesión y UN margen de caducidad. En el escritorio Fyne eran tres copias con
// tres márgenes (30 s en la web, 1 min el vigilante del Hub, 2 min el cliente de API),
// que es como una app acaba mandando tokens ya caducados sin que nadie lo vea.
//
// Esto es la sesión de las apps NATIVAS: Authorization Code + PKCE y refresh token
// (oidc.go), contra un cliente público. El camino de vuelta del navegador es lo único
// que cambia entre plataformas, y RFC 8252 ya lo separa: en el escritorio, un puerto del
// propio equipo (§7.3, `sytue-desktop`); en el móvil, el esquema propio de cada app
// (§7.1, `sytue-mobile`).
//
// La web no tiene sesión aquí, y es a propósito: allí el token no baja al navegador. Lo
// guarda el BFF tras una cookie httpOnly y lo pone él en cada petición que pasa por su
// proxy, así que ningún script de la página lo alcanza.
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
)

// ErrLoginRequired: no queda nada que renovar; hay que volver a pasar por Sytue ID. Es
// el de `nucleo/autorizacion`, que el cliente `api` mira sin enlazar la sesión.
var ErrLoginRequired = autorizacion.ErrLoginRequired

// ErrLlaveroBloqueado indica que el almacén seguro del sistema está bloqueado
// temporalmente (p. ej. Keychain de Apple con el dispositivo bloqueado, OSStatus -25308).
// No borra la sesión en memoria ni intenta renovar con el IdP: rotar el refresh token
// sin poder persistirlo provocaría su revocación por reuso en otra app al despertar.
var ErrLlaveroBloqueado = errors.New("auth: el almacén seguro está bloqueado mientras el dispositivo está cerrado")

// guardado es lo ÚNICO que llega al almacén seguro del sistema —el llavero en el
// escritorio, el Keystore en Android, el Keychain en iOS—: el refresh token y de quién
// es. El access token se vuelve a pedir al arrancar: dura minutos, y con él dentro la
// entrada no cabría en Windows, donde una credencial admite 2560 bytes.
type guardado struct {
	Refresh string `json:"refresh"`
	Issuer  string `json:"issuer,omitempty"`
	Cliente string `json:"client,omitempty"`
	Subject string `json:"subject,omitempty"`
	// Org es la organización activa al guardar: sin red al arrancar no hay access token,
	// y lo que se guarda sin conexión va por persona Y organización.
	Org string `json:"org,omitempty"`
	// OrgColor es el color por defecto de esa organización (ver
	// Tokens): se guarda para pintar bien desde el primer fotograma, sin red.
	OrgColor string `json:"org_color,omitempty"`
	// Guardado es cuándo se escribió, en nanosegundos Unix: en un Linux que ha tenido la
	// sesión a ratos en el llavero y a ratos en el fichero cifrado, manda la más nueva.
	Guardado int64 `json:"guardado,omitempty"`
	// Desbloqueo y Legado son la clave de desbloqueo del cifrado de Subject y lo que abre
	// sus envoltorios de la ADR 0082 (ver Tokens). Van con la sesión porque así llegan a
	// todas las apps nativas del dispositivo, y se van con ella.
	Desbloqueo []byte                   `json:"desbloqueo,omitempty"`
	Legado     []recoverywrap.LegacyIKM `json:"legado,omitempty"`
}

// serializar y recuperar son ese formato, UNO para las tres plataformas: lo que cambia
// entre ellas es dónde se deja, no qué.
func serializar(t Tokens) ([]byte, error) {
	g := guardado{
		Refresh: t.Refresh, Issuer: t.Issuer, Cliente: t.Cliente, Subject: t.Subject, Org: organizacionDe(t),
		OrgColor: t.OrgColor, Guardado: time.Now().UnixNano(),
	}
	// Sin refresh no hay sesión que guardar, y la clave no sobrevive a la sesión.
	if t.Refresh != "" && t.Desbloqueo.valida() {
		g.Desbloqueo, g.Legado = t.Desbloqueo.Clave, t.Desbloqueo.Legado
	}
	return json.Marshal(g)
}

func recuperar(crudo []byte) (Tokens, error) {
	t, _, err := recuperarConInstante(crudo)
	return t, err
}

// recuperarConInstante es recuperar con el instante en que se guardó (0 si es de antes de
// que se apuntara).
func recuperarConInstante(crudo []byte) (Tokens, int64, error) {
	var g guardado
	if err := json.Unmarshal(crudo, &g); err != nil {
		return Tokens{}, 0, err
	}
	t := Tokens{
		Refresh: g.Refresh, Issuer: g.Issuer, Cliente: g.Cliente, Subject: g.Subject, Organizacion: g.Org,
		OrgColor: nombreDeColor(g.OrgColor),
	}
	if len(g.Desbloqueo) == recoverywrap.UnlockKeyLen {
		t.Desbloqueo = &Desbloqueo{Clave: g.Desbloqueo, Legado: g.Legado}
	}
	return t, g.Guardado, nil
}

// El SOBRE es el formato del fichero de Android (store_android.go), donde lo guardado
// va cifrado y hay que llevar al lado el vector de inicialización que eligió GCM —no
// es secreto, pero sin él no se descifra—:
//
//	[1 byte con la longitud del IV][IV][criptograma]
//
// Vive aquí, sin etiqueta de plataforma, porque es lo único de ese almacén que se puede
// probar en una máquina que no sea un teléfono. El llavero del escritorio y el Keychain
// de iOS no lo necesitan: guardan el valor entero y lo devuelven entero.
func empaquetar(iv, cifrado []byte) ([]byte, error) {
	// El IV de AES/GCM son 12 bytes; el byte de longitud da margen por si un proveedor
	// eligiera otro tamaño, y 255 es todo lo que cabe ahí.
	if len(iv) == 0 || len(iv) > 255 || len(cifrado) == 0 {
		return nil, fmt.Errorf("auth: no se puede guardar un sobre de IV %d y criptograma %d", len(iv), len(cifrado))
	}
	sobre := make([]byte, 0, 1+len(iv)+len(cifrado))
	sobre = append(sobre, byte(len(iv))) //nolint:gosec // G115: len(iv) está acotado a 255 justo arriba
	sobre = append(sobre, iv...)
	return append(sobre, cifrado...), nil
}

func desempaquetar(sobre []byte) (iv, cifrado []byte, err error) {
	if len(sobre) == 0 || 1+int(sobre[0]) >= len(sobre) {
		return nil, nil, errors.New("auth: la sesión guardada está truncada")
	}
	return sobre[1 : 1+int(sobre[0])], sobre[1+int(sobre[0]):], nil
}

// Margen es con cuánta vida por delante se da un token por bueno. Es el de
// `getAccessToken` en @sytue/auth/client.
const Margen = 30 * time.Second

// Tokens es la sesión tal y como se guarda.
type Tokens struct {
	// Issuer y Cliente atan el refresh al emisor y cliente que lo emitieron. Las
	// apps comparten una sesión sólo cuando ambos coinciden.
	Issuer  string    `json:"issuer,omitempty"`
	Cliente string    `json:"client,omitempty"`
	Access  string    `json:"access"`
	Refresh string    `json:"refresh,omitempty"`
	Subject string    `json:"subject,omitempty"`
	Expiry  time.Time `json:"expiry"`
	// Organizacion es la última organización conocida, la que se guarda al lado del
	// `sub`: sin red, al arrancar no hay access token del que leerla.
	Organizacion string `json:"organizacion,omitempty"`
	// OrgColor es el color por defecto de la organización, que fija su administrador;
	// vacío si es el de la casa. Sytue ID lo manda SOLO en el ID token (reclamo
	// `org_color`), y es lo que pinta quien no ha elegido el suyo. La web lo recibe igual
	// y su BFF lo deja en una cookie.
	OrgColor string `json:"org_color,omitempty"`
	// Desbloqueo es la clave de desbloqueo del cifrado de Subject (ADR 0084). No sale de
	// este proceso salvo al almacén seguro del sistema, con la sesión (`json:"-"`). Es un
	// puntero a un valor que no se modifica: así Tokens sigue siendo comparable.
	Desbloqueo *Desbloqueo `json:"-"`
	// conIDToken dice que estos tokens vienen con su ID token: sin él, la apariencia de
	// la organización no se sabe y se conserva la que había (ver conservar).
	conIDToken bool
	// persistenciaAtendida solo acompaña el resultado de Compartida: el almacén ya
	// se ha atendido bajo su cerrojo, incluso si guardar falló. Se consume antes de
	// poner los tokens en memoria; no se serializa ni se hereda en otra renovación.
	persistenciaAtendida bool
	adopcion             bool // interactive login, never retained in memory or serialized
}

// Desbloqueo es lo que el relevo de Sytue ID entrega a una app nativa al iniciar sesión,
// cifrado para la clave efímera de ese inicio de sesión: la clave de desbloqueo de la
// persona, con la que las apps abren su cifrado sin pedir nada, y lo que abre UNA vez
// sus envoltorios de la ADR 0082. No se modifica: se sustituye. La única excepción es
// cerrar sesión, que pone a cero sus bytes en memoria (ADR 0085) cuando la sesión ya
// no existe en ninguna parte.
type Desbloqueo struct {
	Clave  []byte
	Legado []recoverywrap.LegacyIKM
}

func (d *Desbloqueo) valida() bool { return d != nil && len(d.Clave) == recoverywrap.UnlockKeyLen }

// borrar pone a cero la clave y lo que abría los envoltorios de la ADR 0082. Go no
// garantiza que no queden copias que el recolector haya movido, pero las que este
// proceso controla no sobreviven al cierre de sesión.
func (d *Desbloqueo) borrar() {
	if d == nil {
		return
	}
	clear(d.Clave)
	for _, l := range d.Legado {
		clear(l.IKM)
	}
}

func clonarDesbloqueo(d *Desbloqueo) *Desbloqueo {
	if d == nil {
		return nil
	}
	copia := &Desbloqueo{Clave: append([]byte(nil), d.Clave...)}
	if len(d.Legado) > 0 {
		copia.Legado = make([]recoverywrap.LegacyIKM, len(d.Legado))
		for i, l := range d.Legado {
			copia.Legado[i] = recoverywrap.LegacyIKM{
				Kind: l.Kind,
				Salt: append([]byte(nil), l.Salt...),
				IKM:  append([]byte(nil), l.IKM...),
			}
		}
	}
	return copia
}

// nombreDeColor deja pasar solo un nombre de color: letras minúsculas, o
// nada. Es la misma regla con la que la web lo lleva a una cookie.
func nombreDeColor(v string) string {
	if v == "" || len(v) > 16 {
		return ""
	}
	for _, c := range v {
		if c < 'a' || c > 'z' {
			return ""
		}
	}
	return v
}

// Renewer consigue tokens nuevos a partir de los que hay. Devuelve ErrLoginRequired
// cuando el IdP dice que esa sesión ya no vale; cualquier otro error es pasajero.
type Renewer func(ctx context.Context, actuales Tokens) (Tokens, error)

// Session entrega siempre un access token vigente. Es segura entre goroutines.
type Session struct {
	mu             sync.Mutex
	tokens         Tokens
	renovar        Renewer
	guardar        func(Tokens) error
	ahora          func() time.Time
	actionVersion  uint64
	actionIdentity atomic.Pointer[ActionIdentity]
	revision       uint64 // changes whenever tokens are replaced or synchronized
}

// NewSession arranca con los tokens que hubiera guardados (o ninguno). `guardar` recibe
// cada juego nuevo —y uno vacío al cerrar sesión—; en la web es nil.
func NewSession(guardados Tokens, renovar Renewer, guardar func(Tokens) error) *Session {
	guardados.persistenciaAtendida = false
	guardados.Desbloqueo = clonarDesbloqueo(guardados.Desbloqueo)
	session := &Session{tokens: guardados, renovar: renovar, guardar: guardar, ahora: time.Now, actionVersion: 1}
	session.cacheActionIdentity()
	return session
}

// AccessToken devuelve el token vigente, renovándolo antes si le queda menos del Margen.
func (s *Session) AccessToken(ctx context.Context) (string, error) {
	if RequestAuthorizationIntent(ctx) != nil {
		token, _, err := s.AccessTokenScoped(ctx)
		return token, err
	}
	// ponytail: el cerrojo se mantiene durante la renovación. Eso YA es el «una sola
	// petición en vuelo» de la web: quien llega mientras tanto espera y se encuentra
	// el token nuevo. A cambio, esa espera no atiende a su propio ctx; si algún día
	// molesta, singleflight.
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.accessToken(ctx)
}

// accessToken requires mu: scoped and legacy authorization share one renewal path.
func (s *Session) accessToken(ctx context.Context) (string, error) {
	if s.tokens.Access != "" && s.tokens.Expiry.Sub(s.ahora()) > Margen {
		return s.tokens.Access, nil
	}
	nuevos, err := s.renovar(ctx, s.tokens)
	switch {
	case errors.Is(err, ErrSesionNoDisponible):
		// Un fallo del broker o del dueño no es un fallo transitorio de red: no
		// se reutiliza el access vigente ni se escribe en un almacén perdido.
		s.replaceTokens(Tokens{})
		return "", err
	case errors.Is(err, ErrLoginRequired):
		// Descartar todos los datos parciales del renovador, conservando solo que
		// Compartida ya ha limpiado el almacén antes de soltar su cerrojo.
		if errGuardar := s.poner(Tokens{persistenciaAtendida: nuevos.persistenciaAtendida}); errGuardar != nil {
			return "", errors.Join(err, errGuardar)
		}
		return "", err
	case err != nil:
		// Un fallo de red no cierra la sesión: si el token aún no ha caducado del
		// todo, se sigue con él y ya se renovará en la siguiente.
		if s.tokens.Access != "" && s.tokens.Expiry.After(s.ahora()) {
			return s.tokens.Access, nil
		}
		return "", err
	}
	if err := s.poner(conservar(nuevos, s.tokens)); err != nil {
		return "", err
	}
	return nuevos.Access, nil
}

// Invalidate marca como gastado el token que un servicio acaba de rechazar con 401,
// para que la siguiente llamada renueve. Solo si SIGUE siendo el actual: dos peticiones
// rechazadas a la vez no deben provocar dos renovaciones.
func (s *Session) Invalidate(rechazado string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tokens.Access == rechazado {
		s.tokens.Expiry = time.Time{}
	}
}

// Adoptar mete en la sesión los tokens recién traídos del IdP y los guarda, de forma que
// las otras apps de la suite los encuentren. Es lo que se llama al volver del navegador.
//
// Existe para no tener que CAMBIAR el *Session después de entrar: los clientes de `api`
// se quedan con el puntero que se les dio al construirlos, así que sustituirlo los
// dejaba hablando con la sesión vacía de antes del login.
func (s *Session) Adoptar(t Tokens) {
	if err := s.AdoptarCon(context.Background(), t); err != nil {
		slog.Warn("auth: no se pudo adoptar el inicio de sesión", "error", err)
	}
}

// AdoptarCon es Adoptar con el plazo del login para esperar una renovación de otra
// app. Un login cancelado no escribe después de que su contexto haya terminado. Si
// no se puede guardar, devuelve el error y la sesión conserva los tokens anteriores:
// un login que no es durable no se adopta.
func (s *Session) AdoptarCon(ctx context.Context, t Tokens) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	soltar, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		return err
	}
	defer soltar()
	// Adoptar siempre guarda, incluso si le reenvían un resultado de Compartida.
	t.persistenciaAtendida = false
	t.adopcion = true
	// Un inicio de sesión de la MISMA persona que vuelve sin clave de desbloqueo (el
	// navegador no la tenía y no se tecleó nada) no borra la que este dispositivo ya
	// guarda con la sesión: la clave es de la cuenta, no de cada login. Antes un
	// «Entrar» así dejaba todas las apps nativas sin poder abrir sus datos cifrados
	// hasta otro viaje a Sytue ID. La de otra persona nunca pasa (la sesión cambia).
	if !t.Desbloqueo.valida() && t.Subject != "" && t.Subject == s.tokens.Subject && t.Issuer == s.tokens.Issuer && s.tokens.Desbloqueo.valida() {
		t.Desbloqueo = s.tokens.Desbloqueo
	}
	s.actionVersion++
	return s.poner(t)
}

// PonerColorDeOrg apunta el color de la organización que OTRA app de la suite ha
// dejado guardada con la sesión al entrar: esta todavía no ha renovado, y sin esto
// seguiría pintando la de antes hasta que lo hiciera.
func (s *Session) PonerColorDeOrg(colorSuite string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens.OrgColor = nombreDeColor(colorSuite)
}

// ColorDeOrg es el color por defecto de la organización de la sesión, o vacío si es el de
// la casa o no hay sesión.
func (s *Session) ColorDeOrg() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.OrgColor
}

// Subject es el `sub` de la persona, o "" sin sesión. Es el dueño de lo que se guarda
// sin conexión.
func (s *Session) Subject() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.Subject
}

// Grupos son los grupos de Sytue ID de la persona, del reclamo `groups` del access
// token, SIN el pseudo-grupo de la organización (`org/<slug>`), que no es un grupo con el
// que se pueda compartir. Es lo que hace el BFF de Drive en `pages/api/groups.ts`.
//
// Se lee sin verificar la firma, como el `sub` de `subDe`: solo sirve para OFRECER los
// grupos en un selector. Quien autoriza es el servicio, que verifica el token.
func (s *Session) Grupos() []string {
	s.mu.Lock()
	access := s.tokens.Access
	s.mu.Unlock()
	var reclamos struct {
		Groups []string `json:"groups"`
	}
	if !reclamosDe(access, &reclamos) {
		return nil
	}
	out := make([]string, 0, len(reclamos.Groups))
	for _, g := range reclamos.Groups {
		if !strings.HasPrefix(strings.TrimPrefix(g, "/"), "org/") {
			out = append(out, g)
		}
	}
	return out
}

// Organizacion es la organización activa de la persona, del reclamo `tenant` del
// access token o, antes del primer token, la que se guardó con la sesión (lo guardado
// trae el refresh, no el access); "" sin sesión. Es la que llevan los enlaces entre apps como segmento del path
// (ADR 0056): nombra el destino, no autoriza nada —eso lo sigue decidiendo el token
// que cada petición lleva—.
//
// Se lee sin verificar la firma, como el `sub` de [Subject] y los grupos de [Grupos]:
// es un dato para COMPOSER enlaces, y no hay enlace cuyo valor dé un permiso.
func (s *Session) Organizacion() string {
	s.mu.Lock()
	t := s.tokens
	s.mu.Unlock()
	return organizacionDe(t)
}

func organizacionDe(t Tokens) string {
	var reclamos struct {
		Tenant string `json:"tenant"`
	}
	if reclamosDe(t.Access, &reclamos) && reclamos.Tenant != "" {
		return reclamos.Tenant
	}
	return t.Organizacion
}

// reclamosDe desarma la carga de un JWT en `en`. Dice si pudo.
func reclamosDe(jwt string, en any) bool {
	partes := strings.Split(jwt, ".")
	if len(partes) != 3 {
		return false
	}
	crudo, err := base64.RawURLEncoding.DecodeString(partes[1])
	return err == nil && json.Unmarshal(crudo, en) == nil
}

// Sincronizar adopta lo que otra app dejó en el almacén sin volver a guardarlo. Un
// cambio de cuenta invalida inmediatamente el access token anterior. Un cierre no
// genera otra marca: evitaría que las apps se notificaran el mismo cierre sin fin.
func (s *Session) Sincronizar(t Tokens) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.identityLocked()
	defer func() {
		if before != s.identityLocked() {
			s.actionVersion++
		}
		s.cacheActionIdentity()
	}()
	s.revision++
	if t.Refresh == "" || t.Subject != s.tokens.Subject || t.Organizacion != organizacionDe(s.tokens) || t.Issuer != s.tokens.Issuer || t.Cliente != s.tokens.Cliente {
		previo := s.tokens.Desbloqueo
		t.persistenciaAtendida = false
		if t.Desbloqueo != previo {
			t.Desbloqueo = clonarDesbloqueo(t.Desbloqueo)
		}
		s.tokens = t
		if previo != nil && previo != s.tokens.Desbloqueo {
			previo.borrar()
		}
		return
	}
	s.tokens.Refresh = t.Refresh
	s.tokens.Issuer, s.tokens.Cliente = t.Issuer, t.Cliente
	s.tokens.Organizacion = t.Organizacion
	s.tokens.OrgColor = t.OrgColor
	if t.Desbloqueo.valida() && t.Desbloqueo != s.tokens.Desbloqueo {
		previo := s.tokens.Desbloqueo
		s.tokens.Desbloqueo = clonarDesbloqueo(t.Desbloqueo)
		previo.borrar()
	}
}

// Desbloqueo es la clave de desbloqueo del cifrado de la persona de la sesión y lo
// que abre sus envoltorios de la ADR 0082 (copias), o nil si este dispositivo no la
// tiene: entonces hace falta volver a entrar en Sytue ID (ADR 0084).
func (s *Session) Desbloqueo() ([]byte, []recoverywrap.LegacyIKM) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tokens.Subject == "" || !s.tokens.Desbloqueo.valida() {
		return nil, nil
	}
	legado := make([]recoverywrap.LegacyIKM, len(s.tokens.Desbloqueo.Legado))
	for i, l := range s.tokens.Desbloqueo.Legado {
		l.Salt, l.IKM = append([]byte(nil), l.Salt...), append([]byte(nil), l.IKM...)
		legado[i] = l
	}
	return append([]byte(nil), s.tokens.Desbloqueo.Clave...), legado
}

// OlvidarLegado retira lo que abría los envoltorios de la ADR 0082 una vez pasados
// al tipo nuevo, aquí y en el almacén.
func (s *Session) OlvidarLegado(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.tokens.Desbloqueo.valida() || len(s.tokens.Desbloqueo.Legado) == 0 {
		return nil
	}
	soltar, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		return err
	}
	defer soltar()
	t := s.tokens
	t.Desbloqueo = &Desbloqueo{Clave: append([]byte(nil), s.tokens.Desbloqueo.Clave...)}
	if err := guardarTokens(t, s.guardar); err != nil {
		t.Desbloqueo.borrar()
		return err
	}
	previo := s.tokens.Desbloqueo
	s.tokens.Desbloqueo = t.Desbloqueo
	previo.borrar()
	return nil
}

// Logout borra la sesión bajo el mismo cerrojo que su renovación. El orden de
// bloqueos es el de AccessToken: primero esta Session, después el de los procesos.
// Se espera al propietario vivo; salir con un plazo y escribir sin exclusión
// permitiría que su renovación guardara después y resucitara la sesión.
func (s *Session) Logout() error { return s.LogoutCon(context.Background()) }

// LogoutCon is the legacy logout API with a caller's bounded lock wait.
func (s *Session) LogoutCon(ctx context.Context) error { return s.LogoutConGuardia(ctx, nil, nil) }

// LogoutConGuardia runs a captured-action guard under both session locks. Local
// cleanup follows confirmed persistence under the same lock so a new login cannot
// install credentials between deletion and cleanup. Callbacks perform no network.
func (s *Session) LogoutConGuardia(ctx context.Context, guard, cleanup func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// La clave de desbloqueo de esta sesión: a cero cuando la sesión ya no exista en el
	// almacén (ADR 0085). Si guardar falla, la sesión sigue y la clave también.
	previo := s.tokens.Desbloqueo
	if guard != nil {
		if err := guard(); err != nil {
			return err
		}
	} else {
		s.replaceTokens(Tokens{})
	}
	release, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		if guard != nil {
			return err
		}
		final, cancel := context.WithTimeout(context.WithoutCancel(ctx), 250*time.Millisecond)
		defer cancel()
		return errors.Join(err, ajustes.PonerAccesoDriveCon(final, "", false))
	}
	defer release()
	if guard != nil {
		if err := guard(); err != nil {
			return err
		}
		s.replaceTokens(Tokens{})
	}
	if err := guardarTokens(Tokens{}, s.guardar); err != nil {
		return err
	}
	if s.tokens.Desbloqueo != previo {
		previo.borrar()
	}
	if cleanup != nil {
		return cleanup()
	}
	return nil
}

func (s *Session) poner(t Tokens) error {
	atendida := t.persistenciaAtendida
	t.persistenciaAtendida = false
	stored := t
	stored.adopcion = false
	if t.adopcion {
		// An interactive login is only adopted once it is durable. Otherwise this
		// process would act as the new identity while every other app, and this
		// one after a restart, still holds the previous login. The previous tokens
		// stay in memory because they are what the store still contains; the
		// caller reports the error and must not confirm the transition.
		if err := guardarTokens(t, s.guardar); err != nil {
			if errors.Is(err, ErrSesionNoDisponible) {
				s.replaceTokens(Tokens{})
			} else {
				s.cacheActionIdentity()
			}
			return err
		}
		s.replaceTokens(stored)
		return nil
	}
	s.replaceTokens(stored)
	if atendida {
		return nil
	}
	if err := guardarTokens(t, s.guardar); errors.Is(err, ErrSesionNoDisponible) {
		s.replaceTokens(Tokens{})
		return err
	}
	return nil
}

// replaceTokens requires mu. Revisions are never reused, even for identical tokens.
func (s *Session) replaceTokens(t Tokens) {
	before := s.identityLocked()
	previo := s.tokens.Desbloqueo
	if t.Desbloqueo != previo {
		t.Desbloqueo = clonarDesbloqueo(t.Desbloqueo)
	}
	s.revision++
	s.tokens = t
	if previo != nil && previo != s.tokens.Desbloqueo {
		previo.borrar()
	}
	if before != s.identityLocked() {
		s.actionVersion++
	}
	s.cacheActionIdentity()
}

func guardarTokens(t Tokens, guardar func(Tokens) error) error {
	if guardar == nil {
		return nil
	}
	// Un fallo ordinario al guardar una renovación permite esta ejecución; uno al
	// adoptar un login interactivo no (ver poner). ErrSesionNoDisponible exige
	// además olvidar lo recibido: el broker puede haber cerrado otra sesión.
	if err := guardar(t); err != nil {
		slog.Warn("auth: no se pudo guardar la sesión", "error", err)
		return err
	}
	return nil
}

// Compartida envuelve una renovación para cuando VARIOS procesos comparten la sesión
// guardada: las apps de escritorio son trece binarios y una sola entrada del llavero.
//
// Sytue ID rota el refresh token en cada uso y, si le presentan uno ya gastado, revoca la
// familia entera. Con Mail y Calendar abiertas a la vez, la que renovara segunda con el
// token que tenía en memoria —ya rotado por la otra— las dejaba a las dos sin sesión. Así
// que antes de renovar se mira lo guardado: si hay otro refresh token, manda ese; si no
// hay ninguno, otra app ha cerrado la sesión y esta no la resucita.
//
// Y eso NO basta por sí solo. Dos apps que caduquen a la vez leen las dos el mismo token
// antes de que ninguna guarde el nuevo, así que las dos lo presentan y la segunda tumba a
// las dos. Por eso las tres cosas —leer lo guardado, pedir el token nuevo y guardarlo—
// van dentro de un cerrojo ENTRE PROCESOS (apps/nucleo/ajustes.Cerrojo); la que llega
// segunda espera, encuentra el token ya rotado y no llega a presentar el viejo. El
// resultado indica a Session que no vuelva a persistir fuera del cerrojo: otra app
// podría haber rotado otra vez mientras tanto. Lo prueba
// TestSessionCompartidaNoSobrescribeUnaRotacionPosterior.
//
// Si no puede obtenerse el cerrojo, se conserva la sesión y se devuelve el error.
// Renovar sin él podría reutilizar un refresh token rotado y revocar toda la familia.
// Con guardar=nil no se marca persistencia atendida: Session conserva su guardado normal.
func Compartida(renovar Renewer, cargar func() (Tokens, error), guardar func(Tokens) error) Renewer {
	persistir := func(t Tokens) (Tokens, error) {
		t.persistenciaAtendida = false
		if guardar != nil {
			if err := guardarTokens(t, guardar); errors.Is(err, ErrSesionNoDisponible) {
				return Tokens{}, err
			}
			// También tras un fallo ordinario: reintentar fuera del cerrojo podría pisar una
			// sesión posterior. El error ya se ha avisado y el token sigue en memoria.
			t.persistenciaAtendida = true
		}
		return t, nil
	}
	return func(ctx context.Context, actuales Tokens) (Tokens, error) {
		actuales.persistenciaAtendida = false
		soltar, err := ajustes.CerrojoSesion(ctx)
		if err != nil {
			return Tokens{}, err
		}
		defer soltar()
		guardados, err := cargar()
		switch {
		case errors.Is(err, ErrSesionNoDisponible):
			return Tokens{}, err
		case errors.Is(err, ErrLlaveroBloqueado):
			// Almacén bloqueado temporalmente (pantalla bloqueada): no se rota el
			// refresh en el IdP sin poder guardarlo y se conserva la sesión en memoria.
			return Tokens{}, err
		case err != nil:
			// Lo guardado no se deja leer: se sigue con lo que hay en memoria.
		case guardados.Refresh == "":
			// El almacén ya está vacío; no borrarlo de nuevo después del cerrojo.
			return Tokens{persistenciaAtendida: guardar != nil}, ErrLoginRequired
		default:
			// La cuenta puede haber cambiado en otra app. El refresh y su dueño
			// son una sola unidad; no se conserva el sub de la sesión anterior.
			mismaCuenta := actuales.Subject != "" && actuales.Subject == guardados.Subject &&
				(actuales.Issuer == "" || guardados.Issuer == "" || actuales.Issuer == guardados.Issuer)
			if !mismaCuenta {
				actuales = guardados
			}
			actuales.Refresh, actuales.Subject = guardados.Refresh, guardados.Subject
			actuales.Issuer, actuales.Cliente = guardados.Issuer, guardados.Cliente
			actuales.Organizacion = guardados.Organizacion
			actuales.OrgColor = guardados.OrgColor
			if guardados.Desbloqueo.valida() || !mismaCuenta {
				actuales.Desbloqueo = guardados.Desbloqueo
			}
		}
		nuevos, err := renovar(ctx, actuales)
		nuevos.persistenciaAtendida = false
		if errors.Is(err, ErrLoginRequired) {
			vacios, errGuardar := persistir(Tokens{})
			return vacios, errors.Join(err, errGuardar)
		}
		if err != nil {
			return nuevos, err
		}
		return persistir(conservar(nuevos, actuales))
	}
}

// conservar rellena con lo viejo lo que el IdP no ha mandado: puede no rotar el refresh
// token, y el `sub` solo viene en el ID token del login.
func conservar(nuevos, viejos Tokens) Tokens {
	if nuevos.Refresh == "" {
		nuevos.Refresh = viejos.Refresh
	}
	if nuevos.Subject == "" {
		nuevos.Subject = viejos.Subject
	}
	if nuevos.Issuer == "" {
		nuevos.Issuer = viejos.Issuer
	}
	if nuevos.Cliente == "" {
		nuevos.Cliente = viejos.Cliente
	}
	// Con ID token, lo que diga —vacío es «la de la casa»—; sin él, lo que se sabía.
	if !nuevos.conIDToken {
		nuevos.OrgColor = viejos.OrgColor
	}
	// Una renovación no trae la clave de desbloqueo: sigue la de la misma persona.
	if !nuevos.Desbloqueo.valida() && nuevos.Subject == viejos.Subject &&
		(nuevos.Issuer == "" || viejos.Issuer == "" || nuevos.Issuer == viejos.Issuer) &&
		viejos.Desbloqueo.valida() {
		nuevos.Desbloqueo = viejos.Desbloqueo
	}
	return nuevos
}

// LogoutConTestigo closes only the login that was drained. A concurrent login
// remains intact both in this process and in the shared credential store. Unlike
// the classic Logout API, a failed persistence keeps memory available for retry.
//
//nolint:contextcheck // Native credential callbacks have their own deadline.
func (s *Session) LogoutConTestigo(ctx context.Context, store *AlmacenSesion, witness TestigoTrabajo) error {
	return s.LogoutConTestigoConLimpieza(ctx, store, witness, nil)
}

// LogoutConTestigoConLimpieza performs local data cleanup while the captured
// identity still owns both session locks. Cleanup must not perform network IO.
// A cleanup failure retains credentials and memory so the same action can retry.
//
//nolint:contextcheck // Native credential callbacks have their own deadline.
func (s *Session) LogoutConTestigoConLimpieza(ctx context.Context, store *AlmacenSesion, witness TestigoTrabajo, cleanup func() error) error {
	if available, err := ajustes.EstadoTrabajoSesionCompartido(); err != nil || !available {
		return errors.Join(ajustes.ErrTrabajoCompartidoNoDisponible, err)
	}
	if store == nil || witness.Almacen != store.Identificador() {
		return ErrTrabajoSesion
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.identityLocked().IdentidadSesion() != witness.Acceso.Identidad {
		return ErrTrabajoSesion
	}
	release, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		return err
	}
	defer release()
	current, err := ajustes.LeerAccesoSesion(witness.Almacen)
	if err != nil || !current.Activo || current.Identidad != witness.Acceso.Identidad || current.Revision != witness.Acceso.Revision {
		return errors.Join(ErrTrabajoSesion, err)
	}
	persisted, err := store.Cargar()
	if err != nil {
		return err
	}
	identity := IdentitySnapshot{Issuer: store.emisor, Client: store.cliente, Subject: persisted.Subject, Organization: organizacionDe(persisted)}
	if persisted.Refresh == "" || identity.IdentidadSesion() != witness.Acceso.Identidad {
		return ErrTrabajoSesion
	}
	if cleanup != nil {
		if err := cleanup(); err != nil {
			return err
		}
	}
	if err := store.Guardar(Tokens{}); err != nil {
		return err
	}
	s.replaceTokens(Tokens{})
	return nil
}
