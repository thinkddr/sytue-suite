// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// La regla del barrido, caso por caso: nada de lo que pueda volver a usar quien
// todavía puede volver.
//
// VISTO EN ROJO (2026-12-13): tratando la baja sin fecha (SCIM) como vencida,
// «scim» soltaba la organización y Drive; y comparando la ventana al revés,
// «cerrada hace un día» soltaba Drive dentro de la ventana de restauración.
func TestDecidirSueltaNoSueltaAQuienPuedeVolver(t *testing.T) {
	ahora := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ventana := 30 * 24 * time.Hour
	hace := func(d time.Duration) *time.Time { t := ahora.Add(-d); return &t }
	// Ex miembro con la gracia ya vencida: lo que pasa con ella, en
	// TestLaSueltaDelExMiembroEsperaLaGracia.
	viva := QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, SalidaEn: hace(2 * GraciaExMiembro)}
	casos := []struct {
		nombre string
		q      QuienSeFue
		caso   string
		motivo string
		clases []ClaseDeFuente
	}{
		{"miembro activo", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusActive}, CasoMiembro, "", nil},
		{"miembro suspendido", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusSuspended}, CasoMiembro, "", nil},
		{"ex miembro vivo", viva, CasoExMiembro, pg.DepartedMembershipRemoved, []ClaseDeFuente{ClaseOrganizacion}},
		{"ex miembro suspendido", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusSuspended, SalidaEn: hace(2 * GraciaExMiembro)}, CasoExMiembro, pg.DepartedMembershipRemoved, []ClaseDeFuente{ClaseOrganizacion}},
		{"baja propia borrada", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, BajaPropia: true, CerradaEn: hace(time.Hour), DatosBorrados: true}, CasoBorrada, pg.DepartedAccountDeleted, []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda, ClasePersona}},
		{"baja propia aún sin borrar", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusDeleted, BajaPropia: true, CerradaEn: hace(time.Hour)}, CasoBorrandose, "", nil},
		{"supresión", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, Supresion: true, CerradaEn: hace(time.Hour), DatosBorrados: true}, CasoBorrada, pg.DepartedErasure, []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda, ClasePersona}},
		{"cerrada hace un día", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusDeleted, CerradaEn: hace(24 * time.Hour)}, CasoRestaurable, "", nil},
		{"cerrada justo al vencer", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusDeleted, CerradaEn: hace(ventana)}, CasoCerrada, pg.DepartedAccountClosed, []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda}},
		{"cerrada y borrada", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, CerradaEn: hace(2 * ventana), DatosBorrados: true}, CasoCerrada, pg.DepartedAccountClosed, []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda, ClasePersona}},
		{"scim", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusDeleted}, CasoRestaurable, "", nil},
		{"scim sin membresía", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted}, CasoRestaurable, "", nil},
		{"organización desconocida", QuienSeFue{CuentaExiste: true, Estado: domain.StatusActive}, CasoDesconocida, "", nil},
		{"cuenta desconocida", QuienSeFue{OrgExiste: true}, CasoDesconocida, "", nil},
		{"estado raro", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: "pending"}, CasoDesconocida, "", nil},
	}
	for _, c := range casos {
		got := DecidirSuelta(c.q, ahora, ventana)
		if got.Caso != c.caso || got.Motivo != c.motivo || !slices.Equal(got.Clases, c.clases) {
			t.Errorf("%s: %+v; quiero caso %s, motivo %q, clases %v", c.nombre, got, c.caso, c.motivo, c.clases)
		}
	}
}

// La gracia del caso (b): lo de un ex miembro con la cuenta viva no se suelta solo
// hasta pasados 30 días desde que se le quitó, contados desde que empezó a anotarse
// si se fue antes, y nunca si no se sabe ni eso. Justo en el límite todavía espera.
// Los demás casos no la miran.
//
// VISTO EN ROJO (2026-12-13): sin mirar la salida, «quitado ayer» soltaba la
// organización; comparando con ahora.Before en vez de !ahora.After, «justo a los 30
// días» soltaba en el límite; y sin caer en SalidasDesde, «se fue antes de anotarse,
// hace 31 días» no soltaba nunca y «hace un día» no decía hasta cuándo esperaba.
func TestLaSueltaDelExMiembroEsperaLaGracia(t *testing.T) {
	ahora := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ventana := 30 * 24 * time.Hour
	hace := func(d time.Duration) *time.Time { t := ahora.Add(-d); return &t }
	ex := func(estado domain.Status, salida, desde *time.Time) QuienSeFue {
		return QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: estado, SalidaEn: salida, SalidasDesde: desde}
	}
	org := []ClaseDeFuente{ClaseOrganizacion}
	casos := []struct {
		nombre string
		q      QuienSeFue
		suelta bool
		hasta  *time.Time
	}{
		{"quitado ayer", ex(domain.StatusActive, hace(24*time.Hour), hace(90*24*time.Hour)), false, hace(24*time.Hour - GraciaExMiembro)},
		{"justo a los 30 días", ex(domain.StatusActive, hace(GraciaExMiembro), nil), false, &ahora},
		{"un instante después", ex(domain.StatusActive, hace(GraciaExMiembro+time.Nanosecond), nil), true, nil},
		{"hace 31 días", ex(domain.StatusActive, hace(31*24*time.Hour), nil), true, nil},
		{"suspendido, quitado ayer", ex(domain.StatusSuspended, hace(24*time.Hour), nil), false, hace(24*time.Hour - GraciaExMiembro)},
		{"se fue antes de anotarse, hace un día", ex(domain.StatusActive, nil, hace(24*time.Hour)), false, hace(24*time.Hour - GraciaExMiembro)},
		{"se fue antes de anotarse, hace 31 días", ex(domain.StatusActive, nil, hace(31*24*time.Hour)), true, nil},
		{"sin saber nada", ex(domain.StatusActive, nil, nil), false, nil},
	}
	for _, c := range casos {
		got := DecidirSuelta(c.q, ahora, ventana)
		if got.Caso != CasoExMiembro {
			t.Errorf("%s: caso %s", c.nombre, got.Caso)
			continue
		}
		if c.suelta {
			if got.Motivo != pg.DepartedMembershipRemoved || !slices.Equal(got.Clases, org) || got.TrasLaGracia != nil {
				t.Errorf("%s: %+v; quiero soltar la organización", c.nombre, got)
			}
			continue
		}
		if got.Motivo != "" || got.Clases != nil || !got.Espera(ClaseOrganizacion) || got.Espera(ClaseBoveda) {
			t.Errorf("%s: %+v; quiero que espere la gracia sin soltar nada", c.nombre, got)
		}
		if h := c.q.GraciaHasta(); (h == nil) != (c.hasta == nil) || h != nil && !h.Equal(*c.hasta) {
			t.Errorf("%s: gracia hasta %v; quiero %v", c.nombre, h, c.hasta)
		}
	}

	// El «soltar» de administración no espera.
	s, ok := DecidirSueltaDeAdministracion(ex(domain.StatusActive, hace(24*time.Hour), nil), ahora, ventana)
	if !ok || s.Motivo != pg.DepartedAdmin || !slices.Equal(s.Clases, org) {
		t.Fatalf("consola con un ex miembro quitado ayer: %+v %v; quiero soltar la organización ya", s, ok)
	}

	// Los demás casos no la miran: una salida reciente no salva lo de una cuenta
	// cerrada con la ventana vencida, ni hace soltar lo de un miembro.
	cerrada := QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, CerradaEn: hace(2 * ventana), SalidaEn: hace(time.Hour)}
	if got := DecidirSuelta(cerrada, ahora, ventana); got.Caso != CasoCerrada || !got.Permite(ClaseOrganizacion) || got.TrasLaGracia != nil {
		t.Errorf("cerrada con salida reciente: %+v", got)
	}
	miembro := QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusActive, SalidasDesde: hace(2 * ventana)}
	if got := DecidirSuelta(miembro, ahora, ventana); got.Caso != CasoMiembro || got.Clases != nil || got.TrasLaGracia != nil {
		t.Errorf("miembro: %+v", got)
	}
}

// El «soltar» de la consola: nunca a un miembro activo o suspendido, solo la
// clase de la organización a quien todavía puede volver, y Drive y el Hub solo
// donde el barrido también los soltaría.
//
// VISTO EN ROJO (2026-12-13): sin la comprobación del miembro, «miembro activo»
// salía soltable; y copiando las clases del barrido tal cual, el ex miembro
// restaurable no podía soltar ni la organización.
func TestElSoltarDeLaConsolaEsEstrecho(t *testing.T) {
	ahora := time.Now()
	ventana := 30 * 24 * time.Hour
	if _, ok := DecidirSueltaDeAdministracion(QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusActive}, ahora, ventana); ok {
		t.Fatal("la consola puede soltar la fuente de un miembro activo")
	}
	if _, ok := DecidirSueltaDeAdministracion(QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusSuspended}, ahora, ventana); ok {
		t.Fatal("la consola puede soltar la fuente de un miembro suspendido")
	}
	restaurable := QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusDeleted}
	s, ok := DecidirSueltaDeAdministracion(restaurable, ahora, ventana)
	if !ok || s.Motivo != pg.DepartedAdmin || !slices.Equal(s.Clases, []ClaseDeFuente{ClaseOrganizacion}) {
		t.Fatalf("SCIM restaurable: %+v %v; quiero solo la organización", s, ok)
	}
	borrada := QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, BajaPropia: true, DatosBorrados: true}
	s, ok = DecidirSueltaDeAdministracion(borrada, ahora, ventana)
	if !ok || !s.Permite(ClaseBoveda) || !s.Permite(ClasePersona) {
		t.Fatalf("cuenta borrada: %+v %v; quiero todo", s, ok)
	}
	s, ok = DecidirSueltaDeAdministracion(QuienSeFue{OrgExiste: true}, ahora, ventana)
	if !ok || s.Permite(ClaseBoveda) || !s.Permite(ClaseOrganizacion) {
		t.Fatalf("cuenta desconocida: %+v %v; quiero solo la organización", s, ok)
	}
}

// La lista cerrada: Mail fuera, cada base en merge.Services y un producto por
// tabla. La cobertura contra las tablas reales la mira el guardián de
// integración.
//
// VISTO EN ROJO (2026-12-13): añadiendo {"mail", "mail",
// "mail_private_storage_states", ClaseOrganizacion} a la lista, el test lo paró.
func TestFuentesRetenidasSinMail(t *testing.T) {
	vistos := map[string]bool{}
	for _, f := range FuentesRetenidas {
		if f.Producto == "mail" || f.Base == "mail" || f.Tabla == "mail_private_storage_states" {
			t.Fatalf("Mail no se suelta por ninguna vía: %+v", f)
		}
		if !slices.Contains(Services, f.Base) {
			t.Errorf("%s: la base %s no está en merge.Services", f.Producto, f.Base)
		}
		if vistos[f.Producto] || vistos[f.Tabla] {
			t.Errorf("%s repetido", f.Producto)
		}
		vistos[f.Producto], vistos[f.Tabla] = true, true
		if g, ok := FuentePorProducto(f.Producto); !ok || g != f {
			t.Errorf("FuentePorProducto(%q) = %+v", f.Producto, g)
		}
	}
	if _, ok := FuentePorProducto("mail"); ok {
		t.Fatal("FuentePorProducto encuentra mail")
	}
}

// El contrato de la purga no la tumba nunca: aunque la base falle en cada paso,
// devuelve nil y lo anota.
//
// VISTO EN ROJO (2026-12-13): devolviendo el error del SAVEPOINT en vez de
// anotarlo, sobre la base de docs: «el contrato abortó la purga: base caída».
func TestElContratoDeLaPurgaNoLaAborta(t *testing.T) {
	var anotadas []SueltaEnPurga
	contrato := ContratoSoltarDelTenant("docs", "acme", func(s SueltaEnPurga) { anotadas = append(anotadas, s) })
	if err := contrato(t.Context(), txQueFalla{}); err != nil {
		t.Fatalf("el contrato abortó la purga: %v", err)
	}
	if len(anotadas) != 3 {
		t.Fatalf("anotadas %d; quiero las tres fuentes de docs", len(anotadas))
	}
	for _, a := range anotadas {
		if !errors.Is(a.Err, errBaseCaida) {
			t.Errorf("%s: %v", a.Producto, a.Err)
		}
	}
	if err := ContratoSoltarDelTenant("mail", "acme", nil)(t.Context(), txQueFalla{}); err != nil {
		t.Fatal(err)
	}
}

var errBaseCaida = errors.New("base caída")

// txQueFalla es una transacción cuya base ya no contesta.
type txQueFalla struct{ pgx.Tx }

func (txQueFalla) Begin(context.Context) (pgx.Tx, error) { return nil, errBaseCaida }

// Solo la supresión RGPD se suelta sin el interruptor de D6, y solo ella se detiene
// ante una retención legal al soltar: las demás sueltas siguen como estaban.
//
// VISTO EN ROJO (2026-12-13): con SueltaRespetaRetencion cierta para todo motivo,
// la de administración y la de la purga del tenant también se detenían.
func TestSoloLaSupresionNoEsperaYMiraLasRetenciones(t *testing.T) {
	motivos := []string{
		pg.DepartedAccountDeleted, pg.DepartedErasure, pg.DepartedAccountClosed,
		pg.DepartedMembershipRemoved, pg.DepartedTenantPurge, pg.DepartedAdmin,
	}
	for _, motivo := range motivos {
		quiero := motivo == pg.DepartedErasure
		if got := SueltaSinInterruptor(Suelta{Motivo: motivo}); got != quiero {
			t.Errorf("%s sin interruptor: %v", motivo, got)
		}
		if got := SueltaRespetaRetencion(motivo); got != quiero {
			t.Errorf("%s mira las retenciones: %v", motivo, got)
		}
	}
}
