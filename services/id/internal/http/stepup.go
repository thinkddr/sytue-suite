// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// REAUTENTICACIÓN FUERTE (step-up) para las acciones de Sytue Admin que no se
// deshacen.
//
// Lo que había: el step-up del IdP se decide UNA vez, al emitir la credencial
// (authorize.go → requiresStepUp), y a partir de ahí el access token vale igual
// para leer el directorio que para rotar el secreto de un cliente OIDC. Con
// refresh, además, un access token recién emitido puede respaldarse en una
// sesión de hace dos semanas: `iat` es de hace un minuto y la persona se
// identificó hace catorce días. Un portátil desatendido con la consola abierta
// bastaba para rotar secretos, cambiar el dominio de correo de toda la
// plantilla o resetear el segundo factor de otra persona.
//
// Lo que exige esto, en la petición y no en el login:
//
//  1. que la sesión acredite SEGUNDO FACTOR (`amr`), y
//  2. que la persona se haya identificado HACE POCO (`auth_time`).
//
// Las dos juntas. Solo la primera no dice nada sobre quién está delante ahora
// mismo; solo la segunda deja pasar una contraseña reciente en un equipo ajeno.
//
// La respuesta es la del RFC 9470: 401 con `insufficient_user_authentication`
// y una cabecera `WWW-Authenticate` que dice QUÉ falta (`max_age`), para que el
// cliente sepa mandar a la persona a `/authorize?prompt=login&max_age=…` en vez
// de enseñar un «prohibido» que parece un fallo de permisos.
package http

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// frescuraStepUp es cuánto vale una identificación para las acciones
// sensibles. Cinco minutos: lo bastante para encadenar varios cambios de la
// misma sesión de trabajo sin volver a pedir nada, y no tanto como para cubrir
// un café con la pantalla desbloqueada.
const frescuraStepUp = 5 * time.Minute

// identificadoHacePoco dice si una identificación hecha en authTime vale todavía
// para una acción sensible: hace menos de frescuraStepUp. Un instante cero no
// vale: es el de un token que no lo trae (los de una impersonación, a propósito).
//
// Es solo la FRESCURA. Qué segundo factor hace falta además lo decide cada acción
// (requireStepUp, identificacionReciente); cambiar con qué se entra —dar de alta o
// quitar una passkey, activar el TOTP, sacar códigos de recuperación— se queda en
// esto, para que una cuenta sin segundo factor pueda añadir el primero.
func identificadoHacePoco(authTime, ahora time.Time) bool {
	return !authTime.IsZero() && ahora.Sub(authTime) <= frescuraStepUp
}

// plazoParaAcabarElAlta es lo que puede durar, una vez empezada con una
// identificación reciente, el alta de una forma de entrar: la ceremonia de una
// passkey (una llave nueva a la que hay que ponerle PIN, un llavero sincronizado
// lento) o escanear el QR del TOTP, que a veces pide instalar antes la app.
const plazoParaAcabarElAlta = 10 * time.Minute

// identificadoParaAcabarElAlta es la regla del SEGUNDO paso de un alta (finish de
// una passkey, confirm del TOTP): la identificación vale frescuraStepUp más
// plazoParaAcabarElAlta.
//
// Con la ventana del primer paso, quien empezaba al minuto cuatro tenía uno para
// acabar, y el rechazo llegaba DESPUÉS de que el autenticador creara la passkey (o
// la app guardara el TOTP): una credencial fantasma que no abre nada. El margen no
// se lo da a una sesión vieja: el primer paso sí pide identificadoHacePoco, y lo
// que entrega —el reto, el secreto— solo lo tiene quien lo pidió.
func identificadoParaAcabarElAlta(authTime, ahora time.Time) bool {
	return !authTime.IsZero() && ahora.Sub(authTime) <= frescuraStepUp+plazoParaAcabarElAlta
}

// errStepUp es la respuesta cuando falta reautenticación. Código estable para
// que el cliente lo distinga de un 403 de permisos: son cosas distintas —una se
// arregla identificándose otra vez, la otra pidiéndole el permiso a alguien—.
var errStepUp = httpx.NewError(http.StatusUnauthorized, "insufficient_user_authentication",
	"This action needs you to confirm your identity again.")

// mfaParaAdministracion mantiene el segundo factor de owner/admin en la API de
// administración, aunque el token se haya obtenido entrando en una app ordinaria.
// Mi cuenta y el alta/onboarding siguen siendo accesibles para poder activar MFA.
// Las acciones sensibles conservan además su comprobación de frescura propia.
func (s *Server) mfaParaAdministracion(next http.Handler) http.Handler {
	stepUp := s.requireStepUp(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rutaDeAdministracion(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		c, ok := claimsFrom(r.Context())
		if !ok {
			httpx.Fail(w, r, httpx.ErrUnauthorized)
			return
		}
		if hasMFA(c.AMR) {
			next.ServeHTTP(w, r)
			return
		}
		roles := c.Roles
		var org *domain.Organization
		// El emisor puede omitir roles si su consulta falla, conservando los
		// permisos delegados de otra consulta. No convertir esa omisión en una
		// excepción a MFA para un owner/admin real. Solo este caso ambiguo lee
		// los roles de nuevo; un miembro delegado conserva su acceso habitual.
		if len(roles) == 0 && c.Tenant != "" {
			found, err := s.store.GetOrgBySlug(r.Context(), c.Tenant)
			if err != nil {
				stepUp.ServeHTTP(w, r)
				return
			}
			org = &found
			roles, err = s.store.RolesForUserInOrg(r.Context(), org.ID, c.Subject)
			if err != nil {
				stepUp.ServeHTTP(w, r)
				return
			}
		}
		if !slices.ContainsFunc(roles, func(role string) bool { return domain.Role(role).RequiresMFA() }) {
			next.ServeHTTP(w, r)
			return
		}
		// La cuenta personal no administra una empresa. Mantiene la excepción
		// que ya tenía /authorize para sus integraciones self-service.
		if org == nil && c.Tenant != "" {
			if found, err := s.store.GetOrgBySlug(r.Context(), c.Tenant); err == nil {
				org = &found
			}
		}
		if org != nil && org.Kind == domain.OrgKindPersonal {
			next.ServeHTTP(w, r)
			return
		}
		stepUp.ServeHTTP(w, r)
	})
}

// requireStepUp exige segundo factor y una identificación reciente.
//
// Va DESPUÉS del gate de permisos de su grupo de rutas, nunca en su lugar: no
// autoriza a nadie, solo comprueba que quien ya estaba autorizado está delante
// ahora mismo.
func (s *Server) requireStepUp(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := claimsFrom(r.Context())
		if !ok {
			httpx.Fail(w, r, httpx.ErrUnauthorized)
			return
		}
		fresca := identificadoHacePoco(c.AuthTime, time.Now())
		if hasMFA(c.AMR) && fresca {
			next.ServeHTTP(w, r)
			return
		}
		// El operador necesita distinguir los dos motivos: «entró sin segundo
		// factor» y «hace demasiado que se identificó» se arreglan de formas
		// distintas. A quien llama se le contesta lo mismo en los dos casos.
		s.log.WarnContext(r.Context(), "step-up: acción sensible sin reautenticación",
			"user_id", c.Subject, "path", logsafe.Text(r.URL.Path), "amr", c.AMR,
			"mfa", hasMFA(c.AMR), "auth_time_fresca", fresca)
		// RFC 9470: decir qué falta, para que el cliente pueda pedirlo.
		w.Header().Set("WWW-Authenticate",
			`Bearer error="insufficient_user_authentication", `+
				`error_description="reauthentication required", `+
				`max_age=`+strconv.Itoa(int(frescuraStepUp.Seconds())))
		httpx.Fail(w, r, errStepUp)
	})
}
