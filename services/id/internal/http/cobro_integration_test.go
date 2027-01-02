// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// El cobro con Mollie de punta a punta, contra PostgreSQL real y un Mollie de
// mentira en el transporte: el webhook, lo que lee de la base y el derecho que
// deja. Antes de encender el cobro había cinco fallos que ninguna prueba veía
// porque nada recorría este camino entero:
//
//   - el primer pago no activaba nada: SubscriptionForPayment pedía columnas sin
//     alias en un JOIN y PostgreSQL contestaba «ambiguous»;
//   - las mensualidades de un centro educativo se rechazaban: el webhook esperaba
//     asientos × la tarifa de hoy, sin descuento;
//   - un contrato firmado antes de una subida de tarifa (Enterprise a 20 EUR) se
//     quedaba sin acceso, y marcar o desmarcar a la organización como educativa
//     con el contrato vivo, también: se comprobaba la tarifa de hoy y no la firmada.
//
// Y marcar como educativa a una organización con un contrato vivo no le bajaba
// el precio hasta que contratara de nuevo (ADR 0038, enmienda del 2026-12-04).
package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/commerce"
	"git.sytue.eu/sytue/one/platform/pkg/pagos/mollie"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// mollieDeMentira contesta como la API de Mollie a lo que el webhook le pregunta:
// el pago (GET /payments/{id}) y la suscripción recurrente que crea tras el primer
// cobro; y a lo que pide la rebaja de un contrato vivo: leer esa suscripción y
// cambiarle el importe. Apunta el cuerpo de cada suscripción creada y de cada
// cambio, y con fallarCambio contesta a los cambios con un error.
type mollieDeMentira struct {
	mu            sync.Mutex
	pagos         map[string]string // id → JSON del pago
	suscripciones []map[string]any
	cambios       []map[string]any
	fallarCambio  bool
}

func (m *mollieDeMentira) pago(id, cliente, suscripcion string, centimos int) {
	m.pagoCreado(id, cliente, suscripcion, centimos, time.Time{})
}

// pagoCreado es un pago con la fecha en que Mollie lo creó: la que decide si una
// mensualidad cobra el precio de antes o el de después de una rebaja.
func (m *mollieDeMentira) pagoCreado(id, cliente, suscripcion string, centimos int, creado time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pagado := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	creadoEn := ""
	if !creado.IsZero() {
		creadoEn = fmt.Sprintf(`,"createdAt":%q`, creado.UTC().Format(time.RFC3339))
	}
	m.pagos[id] = fmt.Sprintf(`{"id":%q,"status":"paid","customerId":%q,"subscriptionId":%q,`+
		`"amount":{"currency":"EUR","value":"%d.%02d"},"paidAt":%q%s}`,
		id, cliente, suscripcion, centimos/100, centimos%100, pagado, creadoEn)
}

// suscripcion es la suscripción creada con ese id (sub_recurrenteNN), o nil.
func (m *mollieDeMentira) suscripcion(id string) map[string]any {
	var n int
	if _, err := fmt.Sscanf(id, "sub_recurrente%02d", &n); err != nil || n < 1 || n > len(m.suscripciones) {
		return nil
	}
	return m.suscripciones[n-1]
}

func (m *mollieDeMentira) RoundTrip(r *http.Request) (*http.Response, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cuerpo, codigo := `{}`, http.StatusOK
	switch {
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v2/payments/"):
		var ok bool
		if cuerpo, ok = m.pagos[strings.TrimPrefix(r.URL.Path, "/v2/payments/")]; !ok {
			cuerpo, codigo = `{}`, http.StatusNotFound
		}
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/subscriptions"):
		cuerpo = `{"_embedded":{"subscriptions":[]}}`
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/subscriptions"):
		var s map[string]any
		_ = json.NewDecoder(r.Body).Decode(&s)
		m.suscripciones = append(m.suscripciones, s)
		cuerpo = fmt.Sprintf(`{"id":"sub_recurrente%02d"}`, len(m.suscripciones))
	case strings.Contains(r.URL.Path, "/subscriptions/sub_"):
		id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		creada := m.suscripcion(id)
		switch {
		case creada == nil:
			codigo = http.StatusNotFound
		case r.Method == http.MethodGet:
			meta, _ := json.Marshal(creada["metadata"])
			cuerpo = fmt.Sprintf(`{"id":%q,"metadata":%s}`, id, meta)
		case r.Method == http.MethodPatch && m.fallarCambio:
			codigo = http.StatusUnprocessableEntity
		case r.Method == http.MethodPatch:
			var c map[string]any
			_ = json.NewDecoder(r.Body).Decode(&c)
			m.cambios = append(m.cambios, c)
			cuerpo = fmt.Sprintf(`{"id":%q}`, id)
		default:
			codigo = http.StatusBadRequest
		}
	default:
		codigo = http.StatusBadRequest
	}
	return &http.Response{
		StatusCode: codigo, Request: r, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(cuerpo)),
	}, nil
}

// conMollie engancha el Mollie de mentira al servidor de la prueba.
func (l *liveServer) conMollie() *mollieDeMentira {
	m := &mollieDeMentira{pagos: map[string]string{}}
	l.srv.billing = mollie.New("test_cobroDePrueba", "").ConTransporte(m)
	return m
}

// webhook manda a Sytue ID lo único que Mollie le manda: el id del pago.
func (l *liveServer) webhook(t *testing.T, pago string) int {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/billing/webhooks/mollie",
		strings.NewReader(url.Values{"id": {pago}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	l.mux.ServeHTTP(rr, r)
	return rr.Code
}

// organizacionConCheckout crea la organización y su primer cobro tal como lo deja
// el checkout: el contrato con su precio por usuario y el pago pendiente.
func (l *liveServer) organizacionConCheckout(t *testing.T, slug string, educativa bool, plan commerce.Plan, asientos, precio int) domain.Organization {
	t.Helper()
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: slug, Name: slug})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	if educativa {
		if org, err = l.st.SetOrgEducation(l.ctx, org.ID, true); err != nil {
			t.Fatalf("SetOrgEducation: %v", err)
		}
	}
	if err := l.st.RegisterSubscriptionCheckout(l.ctx, org.ID, "cst_"+slug+"01", "tr_primero"+slug,
		asientos, asientos*precio, plan); err != nil {
		t.Fatalf("RegisterSubscriptionCheckout: %v", err)
	}
	return org
}

func (l *liveServer) conDerecho(t *testing.T, org domain.Organization) bool {
	t.Helper()
	ok, err := l.st.OrgSubscriptionEntitled(l.ctx, org.ID, time.Now())
	if err != nil {
		t.Fatalf("OrgSubscriptionEntitled: %v", err)
	}
	return ok
}

// Un centro educativo paga el Pro a mitad: su primer pago lo activa, su
// mensualidad se acepta, y desmarcarlo como educativo no le cierra la puerta.
func TestCobroDeUnCentroEducativo(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	m := l.conMollie()
	org := l.organizacionConCheckout(t, "colegio", true, commerce.PlanPro, 4, 250)

	m.pago("tr_primerocolegio", "cst_colegio01", "", 1000)
	if code := l.webhook(t, "tr_primerocolegio"); code != http.StatusOK {
		t.Fatalf("el primer pago de 4 × 2,50 EUR no se aceptó: HTTP %d", code)
	}
	if !l.conDerecho(t, org) {
		t.Fatal("el primer pago verificado no activó la suscripción")
	}
	// La recurrente que se crea cobra lo que se firmó, y lo dice en sus metadatos.
	if len(m.suscripciones) != 1 {
		t.Fatalf("suscripciones recurrentes creadas: %d, quiero 1", len(m.suscripciones))
	}
	importe, _ := m.suscripciones[0]["amount"].(map[string]any)
	meta, _ := m.suscripciones[0]["metadata"].(map[string]any)
	if importe["value"] != "10.00" || meta["unit_price_cents"] != float64(250) {
		t.Fatalf("la recurrente no cobra el contrato: importe %v, metadatos %v", importe, meta)
	}

	// La mensualidad de la recurrente: el mismo importe del contrato.
	m.pago("tr_mensualcolegio", "cst_colegio01", "sub_recurrente01", 1000)
	if code := l.webhook(t, "tr_mensualcolegio"); code != http.StatusOK {
		t.Fatalf("la mensualidad del centro educativo se rechazó: HTTP %d", code)
	}
	// Un importe que no es el del contrato, no.
	m.pago("tr_otroimporte01", "cst_colegio01", "sub_recurrente01", 2000)
	if code := l.webhook(t, "tr_otroimporte01"); code != http.StatusBadRequest {
		t.Fatalf("una mensualidad con otro importe se aceptó: HTTP %d", code)
	}

	// La plataforma le quita la marca: el contrato vivo sigue siendo el que firmó.
	if _, err := l.st.SetOrgEducation(l.ctx, org.ID, false); err != nil {
		t.Fatalf("SetOrgEducation: %v", err)
	}
	if !l.conDerecho(t, org) {
		t.Fatal("desmarcarlo como educativo con el contrato vivo le cerró el acceso")
	}
}

// Enterprise subió de 20 a 25 EUR el 2026-09-22: quien lo firmó a 20 sigue
// pagando 20, y sus cobros se aceptan.
func TestUnContratoAnteriorALaSubidaSigueCobrando(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	m := l.conMollie()
	org := l.organizacionConCheckout(t, "veterana", false, commerce.PlanEnterprise, 3, 2000)

	m.pago("tr_primeroveterana", "cst_veterana01", "", 6000)
	if code := l.webhook(t, "tr_primeroveterana"); code != http.StatusOK {
		t.Fatalf("el primer pago del contrato a 20 EUR no se aceptó: HTTP %d", code)
	}
	m.pago("tr_mensualveterana", "cst_veterana01", "sub_recurrente01", 6000)
	if code := l.webhook(t, "tr_mensualveterana"); code != http.StatusOK {
		t.Fatalf("la mensualidad del contrato a 20 EUR se rechazó: HTTP %d", code)
	}
	if !l.conDerecho(t, org) {
		t.Fatal("el contrato a 20 EUR se quedó sin acceso tras la subida a 25")
	}
	// Marcarla como educativa no cambia nada: Enterprise no tiene descuento, y el
	// contrato vivo es el que es.
	if _, err := l.st.SetOrgEducation(l.ctx, org.ID, true); err != nil {
		t.Fatalf("SetOrgEducation: %v", err)
	}
	if !l.conDerecho(t, org) {
		t.Fatal("marcarla como educativa con el contrato vivo le cerró el acceso")
	}
}

// marcarEducativa pide a la API de plataforma, como lo hace la consola, que
// marque o desmarque a la organización como educativa.
func (l *liveServer) marcarEducativa(t *testing.T, admin string, org domain.Organization, educativa bool) *httptest.ResponseRecorder {
	t.Helper()
	return l.pimReq(t, http.MethodPost, "/api/v1/platform/orgs/"+org.ID+"/education", admin, []string{"pwd", "mfa"},
		fmt.Sprintf(`{"education":%t,"reason":"centro concertado"}`, educativa))
}

// Una academia con el Pro vivo a 5 EUR pasa a ser educativa: su suscripción de
// Mollie pasa a cobrar 2,50 desde la próxima mensualidad, sin volver a contratar.
// La mensualidad que Mollie ya había creado (un adeudo SEPA tarda días) se acepta
// con el precio de antes; una nueva, solo con el de ahora. Desmarcarla no le sube
// el precio, y si Mollie no acepta el cambio no se marca nada.
func TestMarcarEducativaRebajaElContratoVivo(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	m := l.conMollie()
	admin := pimActor(t, l, "plataforma@id.test")
	if rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/activate", admin, []string{"pwd", "mfa"},
		`{"justification":"pruebas"}`); rec.Code != http.StatusOK {
		t.Fatalf("elevar: código=%d body=%s", rec.Code, rec.Body)
	}
	org := l.organizacionConCheckout(t, "academia", false, commerce.PlanPro, 4, 500)
	m.pago("tr_primeroacademia", "cst_academia01", "", 2000)
	if code := l.webhook(t, "tr_primeroacademia"); code != http.StatusOK {
		t.Fatalf("el primer pago no se aceptó: HTTP %d", code)
	}
	// Mollie ya ha creado la mensualidad de este mes, aún sin cobrar.
	m.pagoCreado("tr_encursoacademia", "cst_academia01", "sub_recurrente01", 2000, time.Now().Add(-time.Hour))

	// Si Mollie no acepta el cambio, no se marca nada: marcarla sin rebajarla
	// sería decir que paga a mitad mientras se le sigue cobrando entero.
	m.fallarCambio = true
	if rec := l.marcarEducativa(t, admin, org, true); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("con Mollie fallando: código=%d, quiero 503 (body=%s)", rec.Code, rec.Body)
	}
	if o, _ := l.st.GetPlatformOrg(l.ctx, org.ID); o.Education {
		t.Fatal("se marcó como educativa sin rebajarle el contrato")
	}
	m.fallarCambio = false

	rec := l.marcarEducativa(t, admin, org, true)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"unit_price_cents":250`) {
		t.Fatalf("marcar: código=%d body=%s", rec.Code, rec.Body)
	}
	if len(m.cambios) != 1 {
		t.Fatalf("cambios en Mollie: %d, quiero 1", len(m.cambios))
	}
	importe, _ := m.cambios[0]["amount"].(map[string]any)
	meta, _ := m.cambios[0]["metadata"].(map[string]any)
	if importe["value"] != "10.00" || meta["unit_price_cents"] != float64(250) ||
		meta["initial_payment_id"] != "tr_primeroacademia" {
		t.Fatalf("la suscripción no se rebajó bien: importe %v, metadatos %v", importe, meta)
	}
	sub, err := l.st.GetOrgSubscription(l.ctx, org.ID)
	if err != nil {
		t.Fatalf("GetOrgSubscription: %v", err)
	}
	if sub.UnitPriceCents != 250 || sub.PrecioAnteriorCents != 500 || !sub.Education {
		t.Fatalf("contrato local tras la rebaja: %+v", sub)
	}

	// La mensualidad creada antes cobra lo de antes, y se acepta.
	if code := l.webhook(t, "tr_encursoacademia"); code != http.StatusOK {
		t.Fatalf("la mensualidad creada antes de la rebaja se rechazó: HTTP %d", code)
	}
	// Las nuevas, solo con el precio rebajado.
	m.pagoCreado("tr_nuevaacademia", "cst_academia01", "sub_recurrente01", 1000, time.Now().Add(time.Minute))
	if code := l.webhook(t, "tr_nuevaacademia"); code != http.StatusOK {
		t.Fatalf("la mensualidad rebajada se rechazó: HTTP %d", code)
	}
	m.pagoCreado("tr_caraacademia", "cst_academia01", "sub_recurrente01", 2000, time.Now().Add(time.Minute))
	if code := l.webhook(t, "tr_caraacademia"); code != http.StatusBadRequest {
		t.Fatalf("una mensualidad nueva al precio de antes se aceptó: HTTP %d", code)
	}
	if !l.conDerecho(t, org) {
		t.Fatal("la rebaja le cerró el acceso")
	}

	// Desmarcarla y volver a marcarla no toca Mollie: ni sube lo firmado ni lo
	// baja dos veces.
	for _, educativa := range []bool{false, true} {
		if rec := l.marcarEducativa(t, admin, org, educativa); rec.Code != http.StatusOK {
			t.Fatalf("educativa=%t: código=%d body=%s", educativa, rec.Code, rec.Body)
		}
	}
	if len(m.cambios) != 1 {
		t.Fatalf("cambios en Mollie: %d, quiero 1", len(m.cambios))
	}
	if sub, _ = l.st.GetOrgSubscription(l.ctx, org.ID); sub.UnitPriceCents != 250 {
		t.Fatalf("desmarcarla cambió el precio: %d", sub.UnitPriceCents)
	}
}
