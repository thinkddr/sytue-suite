// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// EL «SOLTAR» DE ADMINISTRACIÓN (D6, enmienda de la ADR 0091).
//
// El barrido (BarrerFuentesDeBajas) suelta solo lo que nadie puede volver a
// usar. Lo que queda —la fuente de un ex miembro que sigue vivo, la de una cuenta
// que todavía se puede restaurar— lo puede soltar la administración de la
// organización desde la consola, con una matriz estrecha:
//
//   - a un miembro con la cuenta activa o suspendida, NUNCA (409): eso lo
//     descartó la ADR 0091, y con las apps de la v4.0.26 perdería lo que
//     escribió después de congelar sin que nadie se lo preguntara;
//   - a un owner dado de baja que conserva su membresía, solo otro owner (403,
//     adminMayManage, como cerrarle o suspenderle la cuenta);
//   - a cualquier otro, la clase de la organización;
//   - Drive y el Hub, solo donde el barrido también los soltaría;
//   - y nada con SYTUE_ID_RELEASE_DEPARTED_SOURCES apagado (409).
//
// Mail no se suelta por ninguna vía: «mail» es un 400, no un producto más.
//
// Las comprobaciones van en un orden que no revela nada: primero que la persona
// tenga algo retenido en ESTA organización (404 si no, antes de leer su cuenta),
// y solo después quién es. Pide identidad reciente con segundo factor (step-up),
// y la entrada de `releases` guarda quién soltó, su auth_time y su amr.

// topeItemsSoltar: tantos como fuentes hay; uno más es un error del cliente.
const topeItemsSoltar = 16

type peticionSoltarRetenida struct {
	Subject string `json:"subject"`
	Items   []struct {
		Product string `json:"product"`
		Epoch   string `json:"epoch"`
	} `json:"items"`
	// DiscardPrivateWrites es la confirmación explícita de que lo escrito en el
	// almacenamiento privado después de congelar deja de usarse, como en la
	// suelta de la dueña (soltarfuente): no basta la casilla de la interfaz.
	DiscardPrivateWrites bool `json:"discard_private_writes"`
}

type itemSoltar struct {
	fuente merge.FuenteRetenida
	epoca  uuid.UUID
}

// validarPeticionSoltar comprueba la petición antes de mirar ninguna base.
func validarPeticionSoltar(p peticionSoltarRetenida, yo string) ([]itemSoltar, *httpx.Error) {
	if p.Subject == "" || len(p.Subject) > 1024 || strings.ContainsRune(p.Subject, 0) {
		return nil, httpx.ErrBadRequest.WithCode("invalid_subject")
	}
	if len(p.Items) == 0 || len(p.Items) > topeItemsSoltar {
		return nil, httpx.ErrBadRequest.WithCode("invalid_items")
	}
	if !p.DiscardPrivateWrites {
		return nil, httpx.ErrBadRequest.WithCode("discard_private_writes_required")
	}
	items := make([]itemSoltar, 0, len(p.Items))
	vistos := map[string]bool{}
	for _, it := range p.Items {
		if it.Product == "mail" {
			return nil, httpx.ErrBadRequest.WithCode("retained_source_mail").
				WithMessage("Mail is never released: its way out is Empty.")
		}
		f, ok := merge.FuentePorProducto(it.Product)
		if !ok || vistos[it.Product] {
			return nil, httpx.ErrBadRequest.WithCode("unknown_product")
		}
		vistos[it.Product] = true
		epoca, err := uuid.Parse(it.Epoch)
		if err != nil || epoca == uuid.Nil {
			return nil, httpx.ErrBadRequest.WithCode("invalid_epoch")
		}
		items = append(items, itemSoltar{fuente: f, epoca: epoca})
	}
	if p.Subject == yo {
		// Lo suyo se lo suelta cada uno desde su app, con su identificación.
		return nil, httpx.ErrForbidden.WithCode("own_retained_source")
	}
	return items, nil
}

// basesAbiertas abre cada base una vez por petición, por pasada de un barrido o
// por ejecución del relleno de lo muerto.
//
// Una base que no se pudo abrir tampoco se vuelve a intentar: devuelve el mismo
// error a cada persona. Antes solo se recordaba la que no existe, y una caída
// costaba un intento de conexión (hasta los 5 s del ping de pg.Connect) por cada
// persona de la pasada, y en el relleno, por cada cuenta que no vuelve de toda la
// historia. La pasada o la ejecución siguiente lo vuelve a intentar.
type basesAbiertas struct {
	abrir    abridorDeBases
	abiertas map[string]pg.Database
	fallidas map[string]error
	cierres  []func()
}

func (s *Server) basesUnaVez() *basesAbiertas {
	return &basesAbiertas{abrir: s.abridor(), abiertas: map[string]pg.Database{}}
}

// base devuelve la base abierta; hay=false si no existe en este despliegue (un
// servicio apagado no guarda nada de nadie).
func (b *basesAbiertas) base(ctx context.Context, nombre string) (db pg.Database, hay bool, err error) {
	if db, ok := b.abiertas[nombre]; ok {
		return db, db != nil, nil
	}
	if err, ok := b.fallidas[nombre]; ok {
		return nil, false, err
	}
	db, cerrar, err := b.abrir(ctx, nombre)
	if err != nil {
		if baseInexistente(err) {
			b.abiertas[nombre] = nil
			return nil, false, nil
		}
		if b.fallidas == nil {
			b.fallidas = map[string]error{}
		}
		b.fallidas[nombre] = err
		return nil, false, err
	}
	b.abiertas[nombre] = db
	b.cierres = append(b.cierres, cerrar)
	return db, true, nil
}

func (b *basesAbiertas) cerrar() {
	for _, c := range b.cierres {
		c()
	}
}

// retenidaDe es lo retenido de `owner` en `tenant` en una fuente: la fila, si hay.
func (b *basesAbiertas) retenidaDe(ctx context.Context, f merge.FuenteRetenida, tenant, owner string) (*pg.RetainedPrivateStorage, bool, error) {
	db, hay, err := b.base(ctx, f.Base)
	if err != nil || !hay {
		return nil, false, err
	}
	rep, err := pg.ListRetainedPrivateStorage(ctx, db, f.Tabla, pg.RetainedFilter{Tenant: tenant, Owner: owner, Limit: 1})
	if err != nil || len(rep.Rows) == 0 {
		return nil, rep.Releasable, err
	}
	return &rep.Rows[0], rep.Releasable, nil
}

type resultadoSoltar struct {
	Product string `json:"product"`
	// Result: released, stale (ya no está retenida en esa época),
	// not_releasable (esta persona no puede perder esa clase), merging (no se
	// soltó porque una fusión tiene cerrada la organización: se repite cuando
	// acabe) o error (no se soltó: falló, o no dio tiempo a empezarla).
	Result string `json:"result"`
	Epoch  string `json:"epoch,omitempty"`
}

// errRechazoDeConsola saca de la transacción el rechazo ya preparado.
var errRechazoDeConsola = errors.New("rechazo del soltar de administración")

// sueltaDeConsola decide qué puede soltar `quien` (con `roles`) de `objetivo`:
//
//   - de un miembro con la cuenta activa o suspendida, nada (409): eso lo
//     descartó la ADR 0091;
//   - de un miembro dado de baja (la baja por administración y SCIM conservan la
//     membresía), solo lo que adminMayManage deja hacerle: a un owner, solo otro
//     owner (403), como cerrarle o suspenderle la cuenta. Soltar no se deshace, y
//     restaurarle después le devolvería las apps sin lo escrito en la bóveda;
//   - del resto, merge.DecidirSueltaDeAdministracion.
func sueltaDeConsola(quien string, roles []string, objetivo string, sit store.SituacionDeDuena, ahora time.Time) (merge.Suelta, *httpx.Error) {
	suelta, ok := merge.DecidirSueltaDeAdministracion(quienSeFue(sit), ahora, retencionBaja)
	if !ok {
		return suelta, httpx.ErrConflict.WithCode("retained_source_not_releasable").
			WithMessage("This person is an active or suspended member of the organisation: only they can release their own data.")
	}
	if sit.Miembro {
		if e := adminMayManage(quien, objetivo, roles, sit.Rol); e != nil {
			return suelta, e.WithCode("retained_source_owner_only")
		}
	}
	return suelta, nil
}

// margenParaSoltar es lo que tiene que quedarle a la petición para empezar una
// suelta más: lo que puede esperar a un cerrojo y un segundo para contestar.
const margenParaSoltar = merge.EsperaCerrojoSuelta + time.Second

// plazoFirme acota lo ya empezado cuando la petición se corta: terminar la suelta
// en curso (merge.SoltarFuente se da 30 s), auditarla, avisar y cerrar la
// transacción de Sytue ID que tiene la cuenta bloqueada.
const plazoFirme = 2 * time.Minute

// quedaTiempo dice si a la petición le da tiempo a empezar otra suelta.
func quedaTiempo(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	limite, ok := ctx.Deadline()
	return !ok || time.Until(limite) > margenParaSoltar
}

// soltarEnFila suelta los productos de uno en uno. Antes de EMPEZAR cada uno mira
// la petición: cortada, o sin tiempo para otra suelta, lo que queda sale «error»
// (no se soltó) sin tocarlo. Lo empezado se hace con `firme`, que no se cancela
// con la petición, y se anota (auditoría y aviso) en cuanto se confirma: una suelta
// confirmada en la base del servicio no se deshace, y no puede quedarse sin rastro
// porque la petición se cortara después.
func soltarEnFila(peticion, firme context.Context, productos []string,
	soltar func(ctx context.Context, i int) resultadoSoltar, anotar func(ctx context.Context, res resultadoSoltar),
) []resultadoSoltar {
	out := make([]resultadoSoltar, len(productos))
	for i, producto := range productos {
		if !quedaTiempo(peticion) {
			out[i] = resultadoSoltar{Product: producto, Result: "error"}
			continue
		}
		out[i] = soltar(firme, i)
		anotar(firme, out[i])
	}
	return out
}

// handleAdminReleaseRetainedSources — POST /api/v1/admin/retained-sources/release.
func (s *Server) handleAdminReleaseRetainedSources(w http.ResponseWriter, r *http.Request) {
	c, _ := claimsFrom(r.Context())
	org, err := s.activeOrg(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var p peticionSoltarRetenida
	if err := httpx.DecodeJSON(w, r, &p); err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.Wrap(err))
		return
	}
	items, apiErr := validarPeticionSoltar(p, c.Subject)
	if apiErr != nil {
		httpx.Fail(w, r, apiErr)
		return
	}
	if !s.cfg.ReleaseDepartedSources {
		// Apagado, Sytue ID no suelta nada de nadie (SYTUE_ID_RELEASE_DEPARTED_SOURCES):
		// la consola lista para contar, como el barrido.
		httpx.Fail(w, r, httpx.ErrConflict.WithCode("retained_source_release_disabled").
			WithMessage("Releasing retained sources is not enabled on this deployment."))
		return
	}
	ctx := r.Context()
	bases := s.basesUnaVez()
	defer bases.cerrar()

	// 1) ¿Tiene algo retenido aquí? Antes de leer nada de su cuenta.
	filas := make([]*pg.RetainedPrivateStorage, len(items))
	soltables := make([]bool, len(items))
	productos := make([]string, len(items))
	alguna := false
	for i, it := range items {
		fila, conFuncion, err := bases.retenidaDe(ctx, it.fuente, org.Slug, p.Subject)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
			return
		}
		filas[i], soltables[i], productos[i] = fila, conFuncion, it.fuente.Producto
		alguna = alguna || fila != nil
	}
	if !alguna {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}

	// 2) Quién es, con la cuenta bloqueada hasta que esté soltado. Desde aquí lo que
	// se empieza se termina aunque la petición se corte (soltarEnFila).
	firme, cancelar := context.WithTimeout(context.WithoutCancel(ctx), plazoFirme)
	defer cancelar()
	var resultados []resultadoSoltar
	var rechazo *httpx.Error
	soltadas := 0
	err = s.store.InTx(firme, func(q pg.Querier) error {
		sit, err := s.store.SituacionDeDuena(firme, q, org.Slug, p.Subject, true)
		if err != nil {
			return err
		}
		suelta, e := sueltaDeConsola(c.Subject, c.Roles, p.Subject, sit, time.Now())
		if e != nil {
			rechazo = e
			return errRechazoDeConsola
		}
		viva := sit.CuentaExiste && (sit.Estado == domain.StatusActive || sit.Estado == domain.StatusSuspended)
		resultados = soltarEnFila(ctx, firme, productos,
			func(ctx context.Context, i int) resultadoSoltar {
				return s.soltarDeAdministracion(ctx, bases, items[i], filas[i], soltables[i], suelta, org.Slug, p.Subject, c.Subject, c.AuthTime, c.AMR)
			},
			func(ctx context.Context, res resultadoSoltar) {
				if res.Result != "released" {
					return
				}
				soltadas++
				// Fuera de esta transacción: lo soltado ya está confirmado en el
				// servicio y su auditoría no puede depender de que esta confirme.
				e := auditEntry(c.Subject, org.ID, "org.retained_source.released", p.Subject, r)
				e.Detail["product"], e.Detail["epoch"], e.Detail["reason"] = res.Product, res.Epoch, pg.DepartedAdmin
				if err := s.store.Audit(ctx, nil, e); err != nil {
					s.log.ErrorContext(ctx, "soltar de administración: soltado y sin auditar", "producto", res.Product, "error", err)
				}
				if viva {
					// En la campana de una organización suya: de esta ya no es miembro.
					s.avisarALaPersona(ctx, "", soltarfuente.AvisoDeAdministracion(storage.Scope{Subject: p.Subject, Product: res.Product}))
				}
			})
		return nil
	})
	switch {
	case rechazo != nil:
		httpx.Fail(w, r, rechazo)
		return
	case err != nil && soltadas == 0:
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	case err != nil:
		// Lo soltado ya está confirmado y auditado: contestar 500 diría que no se
		// hizo. Solo falló cerrar la transacción que tenía la cuenta bloqueada.
		s.log.WarnContext(ctx, "soltar de administración: la transacción de Sytue ID no se cerró bien", "error", err)
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"subject": p.Subject, "results": resultados})
}

// soltarDeAdministracion suelta UN producto dentro de la transacción que tiene la
// cuenta bloqueada.
func (s *Server) soltarDeAdministracion(ctx context.Context, bases *basesAbiertas, it itemSoltar, fila *pg.RetainedPrivateStorage,
	conFuncion bool, suelta merge.Suelta, tenant, owner, actor string, authTime time.Time, amr []string,
) resultadoSoltar {
	res := resultadoSoltar{Product: it.fuente.Producto}
	switch {
	case fila == nil || fila.Epoch != it.epoca:
		res.Result = "stale"
		return res
	case !suelta.Permite(it.fuente.Clase):
		res.Result = "not_releasable"
		return res
	case !conFuncion:
		res.Result = "error"
		return res
	}
	db, hay, err := bases.base(ctx, it.fuente.Base)
	if err != nil || !hay {
		res.Result = "error"
		return res
	}
	epoca, err := merge.SoltarFuente(ctx, db, it.fuente, pg.DepartedRelease{
		Tenant: tenant, Owner: owner, Reason: pg.DepartedAdmin, Expected: it.epoca,
		Actor: actor, AuthTime: authTime, AMR: amr,
	})
	switch {
	case errors.Is(err, pg.ErrPrivateStorageReleaseStale):
		res.Result = "stale"
	case pg.IsPrivateStorageAdmissionClosed(err):
		// La valla de admisión: una fusión tiene cerrada la organización. No se
		// soltó nada y no es un fallo de nadie; la consola dice que se repita
		// cuando acabe, no «no se pudo soltar».
		res.Result = "merging"
	case err != nil:
		s.log.WarnContext(ctx, "soltar de administración: falló", "producto", it.fuente.Producto, "error", err)
		res.Result = "error"
	default:
		res.Result, res.Epoch = "released", epoca.String()
	}
	return res
}

// fuenteRetenidaVista es una fuente en el listado de la consola.
type fuenteRetenidaVista struct {
	Product    string    `json:"product"`
	Epoch      string    `json:"epoch"`
	Mode       string    `json:"mode"`
	StartedAt  time.Time `json:"started_at"`
	Releasable bool      `json:"releasable"`
}

type personaRetenidaVista struct {
	Subject   string                `json:"subject"`
	Name      string                `json:"name,omitempty"`
	Email     string                `json:"email,omitempty"`
	Situation string                `json:"situation"`
	Sources   []fuenteRetenidaVista `json:"sources"`
	// Departure, solo de un ex miembro con la cuenta viva (former_member): cuándo
	// salió y hasta cuándo la suelta automática espera a que vuelva.
	Departure *salidaVista `json:"departure,omitempty"`
}

// salidaVista es lo que administración tiene que saber antes de soltar lo de un ex
// miembro: el «soltar» de aquí no espera la gracia (merge.GraciaExMiembro) y no se
// deshace, y quizá quitarle fue un error que se arregla volviéndole a invitar.
type salidaVista struct {
	// At: cuándo se le quitó de la organización.
	At *time.Time `json:"at,omitempty"`
	// Before: sin At, se fue antes de que Sytue ID anotara las salidas (migración
	// 0133), y esto es cuándo empezó a anotarlas.
	Before *time.Time `json:"before,omitempty"`
	// GraceUntil: hasta cuándo el barrido no suelta nada suyo; si vuelve antes,
	// encuentra lo suyo como lo dejó.
	GraceUntil time.Time `json:"grace_until"`
}

// salidaDe es la salida de un ex miembro para la consola; nil si no es un ex
// miembro con la cuenta viva o si Sytue ID no sabe nada de cuándo se fue.
func salidaDe(sit store.SituacionDeDuena, suelta merge.Suelta) *salidaVista {
	if suelta.Caso != merge.CasoExMiembro {
		return nil
	}
	hasta := quienSeFue(sit).GraciaHasta()
	if hasta == nil {
		return nil
	}
	v := &salidaVista{At: sit.SalidaEn, GraceUntil: *hasta}
	if sit.SalidaEn == nil {
		v.Before = sit.SalidasDesde
	}
	return v
}

// topePersonasRetenidas acota el listado de la consola: como mucho tantas
// personas, cada una con todas sus fuentes. Las que no caben salen cuando se
// sueltan las primeras (y `more` lo dice).
const topePersonasRetenidas = 200

// filaRetenida es una fuente retenida tal como la lee el listado.
type filaRetenida struct {
	f          merge.FuenteRetenida
	row        pg.RetainedPrivateStorage
	conFuncion bool
}

// recogerRetenidas lee lo retenido en el tenant (de una persona, si `subject`)
// en todas las fuentes, sin las personas de `excluir`, como mucho `tope` filas por
// fuente, agrupado por persona.
func recogerRetenidas(ctx context.Context, bases *basesAbiertas, tenant, subject string, excluir []string, tope int) (map[string][]filaRetenida, error) {
	porPersona := map[string][]filaRetenida{}
	for _, f := range merge.FuentesRetenidas {
		db, hay, err := bases.base(ctx, f.Base)
		if err != nil {
			return nil, err
		}
		if !hay {
			continue
		}
		rep, err := pg.ListRetainedPrivateStorage(ctx, db, f.Tabla, pg.RetainedFilter{Tenant: tenant, Owner: subject, Limit: tope, ExcludeOwners: excluir})
		if err != nil {
			return nil, err
		}
		for _, row := range rep.Rows {
			porPersona[row.Owner] = append(porPersona[row.Owner], filaRetenida{f, row, rep.Releasable})
		}
	}
	return porPersona, nil
}

// primerasPersonas son las `tope` primeras personas por orden de bytes, y si había
// más. Cada fuente se leyó en ese mismo orden (COLLATE "C") con un tope de al
// menos `tope` filas, así que las que quedan dentro tienen todas sus fuentes: si a
// una le faltara la de alguna tabla, esa tabla habría llenado su tope con
// `tope` personas anteriores a ella, y ya no estaría entre las primeras.
func primerasPersonas(porPersona map[string][]filaRetenida, tope int) ([]string, bool) {
	orden := slices.Sorted(maps.Keys(porPersona))
	if len(orden) > tope {
		return orden[:tope], true
	}
	return orden, false
}

// vistaDePersona es la entrada del listado; ok=false si es un miembro activo o
// suspendido, que no se puede soltar desde aquí. Con `soltar` apagado, o si quien
// mira no puede soltar lo de esta persona (un owner dado de baja y quien mira no
// es owner), sale con todo `releasable: false`.
func vistaDePersona(owner string, sit store.SituacionDeDuena, filas []filaRetenida, decidir func(store.SituacionDeDuena) (merge.Suelta, *httpx.Error), soltar bool) (personaRetenidaVista, bool) {
	suelta, e := decidir(sit)
	if e != nil && e.Status == http.StatusConflict {
		return personaRetenidaVista{}, false
	}
	puede := soltar && e == nil
	p := personaRetenidaVista{Subject: owner, Situation: suelta.Caso, Departure: salidaDe(sit, suelta)}
	if sit.CuentaExiste {
		p.Name, p.Email = sit.Nombre, sit.Email
	}
	for _, x := range filas {
		p.Sources = append(p.Sources, fuenteRetenidaVista{
			Product: x.f.Producto, Epoch: x.row.Epoch.String(), Mode: x.row.Mode, StartedAt: x.row.StartedAt,
			Releasable: puede && x.conFuncion && suelta.Permite(x.f.Clase),
		})
	}
	return p, true
}

// handleAdminListRetainedSources — GET /api/v1/admin/retained-sources[?subject=]
// — las fuentes retenidas de quien ya no es miembro de la organización activa.
// Los miembros activos o suspendidos no salen: no se pueden soltar desde aquí, y
// se dejan fuera ya en cada base. Con `subject`, 404 si no tiene nada retenido
// aquí, antes de leer su cuenta. Lee como mucho topePersonasRetenidas+1 filas por
// fuente y la situación de todas en una consulta: el panel lo pide al abrir
// Usuarios.
func (s *Server) handleAdminListRetainedSources(w http.ResponseWriter, r *http.Request) {
	c, _ := claimsFrom(r.Context())
	org, err := s.activeOrg(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	subject := r.URL.Query().Get("subject")
	if len(subject) > 1024 || strings.ContainsRune(subject, 0) {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithCode("invalid_subject"))
		return
	}
	ctx := r.Context()
	var excluir []string
	if subject == "" {
		if excluir, err = s.store.MiembrosQueNoSeSueltan(ctx, org.ID); err != nil {
			httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
			return
		}
	}
	bases := s.basesUnaVez()
	defer bases.cerrar()
	porPersona, err := recogerRetenidas(ctx, bases, org.Slug, subject, excluir, topePersonasRetenidas+1)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if subject != "" && len(porPersona) == 0 {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	orden, mas := primerasPersonas(porPersona, topePersonasRetenidas)
	situaciones, err := s.store.SituacionesDeDuenas(ctx, org.Slug, orden)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	ahora := time.Now()
	personas := make([]personaRetenidaVista, 0, len(orden))
	for _, owner := range orden {
		decidir := func(sit store.SituacionDeDuena) (merge.Suelta, *httpx.Error) {
			return sueltaDeConsola(c.Subject, c.Roles, owner, sit, ahora)
		}
		p, ok := vistaDePersona(owner, situaciones[owner], porPersona[owner], decidir, s.cfg.ReleaseDepartedSources)
		switch {
		case ok:
			personas = append(personas, p)
		case subject != "":
			httpx.Fail(w, r, httpx.ErrConflict.WithCode("retained_source_not_releasable"))
			return
		}
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{
		"people": personas, "more": mas, "release_enabled": s.cfg.ReleaseDepartedSources,
	})
}
