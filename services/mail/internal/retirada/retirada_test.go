// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package retirada

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// doble hace de base, de Drive y de almacén, y apunta el orden en que se les llama.
type doble struct {
	orden   []string
	cuentas []store.CuentaPorRetirar
	pasos   []store.PasoDeRetirada // lo que contesta RetirarFuente, por orden
	entrada int                    // lotes de entrada sellada que quedan
	estado  store.EstadoDeRetirada
	drive   store.BovedaDeDrive
	// driveFalla: a partir de qué pregunta deja de contestar (0 = nunca).
	driveFalla, preguntas int
	almacenFalla          error
	terminadas            int
}

func (d *doble) ReclamarRetiradas(context.Context, int) ([]store.CuentaPorRetirar, error) {
	return d.cuentas, nil
}

func (d *doble) RetirarFuente(_ context.Context, _ store.CuentaPorRetirar, drive store.BovedaDeDrive, _ time.Duration) (store.PasoDeRetirada, error) {
	if len(d.pasos) == 0 {
		return "", errors.New("un paso de más")
	}
	paso := d.pasos[0]
	d.pasos = d.pasos[1:]
	d.orden = append(d.orden, string(paso)+"@"+drive.VaultID)
	return paso, nil
}

func (d *doble) TerminarRetirada(context.Context, store.CuentaPorRetirar, store.BovedaDeDrive, time.Duration) (bool, error) {
	d.orden = append(d.orden, "terminar")
	d.terminadas++
	return true, nil
}

func (d *doble) RetirarEntradaConfirmada(context.Context, store.CuentaPorRetirar, store.BovedaDeDrive, time.Duration) (int, error) {
	if d.entrada == 0 {
		return 0, nil
	}
	d.entrada--
	d.orden = append(d.orden, "entrada")
	return 1, nil
}

func (d *doble) EstadoDeRetirada(context.Context, string) (store.EstadoDeRetirada, error) {
	return d.estado, nil
}

func (d *doble) Boveda(context.Context, storage.Scope) (store.BovedaDeDrive, error) {
	d.preguntas++
	if d.driveFalla > 0 && d.preguntas >= d.driveFalla {
		return store.BovedaDeDrive{}, ErrSinDrive
	}
	d.orden = append(d.orden, "drive")
	return d.drive, nil
}

func (d *doble) DeletePrefix(_ context.Context, t tenancy.Tenant, prefijo string) error {
	d.orden = append(d.orden, "prefijo "+t.Slug+" "+prefijo)
	return d.almacenFalla
}

var cuenta = store.CuentaPorRetirar{Tenant: "acme", Cuenta: uuid.MustParse("6f1c5a8e-2f8f-4b0e-9f52-0d9f1f7f4a11"), Sujeto: "ana"}

func nueva(d *doble) *Retirada {
	d.cuentas = []store.CuentaPorRetirar{cuenta}
	d.drive.VaultID = "v1"
	return &Retirada{Store: d, Drive: d, Objetos: d, Gracia: 7 * 24 * time.Hour, Log: slog.New(slog.DiscardHandler)}
}

// A Drive se le pregunta antes de CADA paso, también entre lote y lote, y la cuenta solo
// se cierra después de borrar del almacén las subidas sin enviar.
//
// VISTO EN ROJO (2026-12-22), preguntando una vez por cuenta: el orden pierde los «drive»
// de entre los lotes.
func TestSePreguntaADriveAntesDeCadaPaso(t *testing.T) {
	d := &doble{entrada: 1, pasos: []store.PasoDeRetirada{store.RetiradaEmpezada, store.RetiradaBorrada, store.RetiradaBorrada, store.RetiradaVacia}}
	if err := nueva(d).Ronda(t.Context()); err != nil {
		t.Fatal(err)
	}
	quiero := []string{
		"drive", "entrada", "drive",
		"drive", "empezada@v1", "drive", "borrada@v1", "drive", "borrada@v1", "drive", "vacia@v1",
		"prefijo acme blobs/" + cuenta.Cuenta.String() + "/", "terminar",
	}
	if !slices.Equal(d.orden, quiero) {
		t.Fatalf("orden:\n %v\nquiero:\n %v", d.orden, quiero)
	}
}

// Marcar es lo último que se hace con una cuenta en esa ronda: el borrado, en otra. Y
// quien aún espera no hace que se pida nada más.
func TestMarcarYBorrarNoVanEnLaMismaRonda(t *testing.T) {
	for _, paso := range []store.PasoDeRetirada{store.RetiradaConfirmada, store.RetiradaMarcada, store.RetiradaOlvidada, store.RetiradaEspera, store.RetiradaTerminada} {
		d := &doble{pasos: []store.PasoDeRetirada{paso, store.RetiradaBorrada}}
		if err := nueva(d).Ronda(t.Context()); err != nil || len(d.pasos) != 1 || d.terminadas != 0 {
			t.Errorf("tras %q siguió: %v (%v)", paso, d.orden, err)
		}
	}
}

// Si Drive deja de contestar a mitad, no se borra ni un lote más; si falla el almacén, la
// cuenta no se da por terminada. Las demás cuentas siguen.
//
// VISTO EN ROJO (2026-12-22), cerrando aunque falle el almacén: «terminadas: 1».
func TestLoQueFallaDejaLaCuentaParaOtraRonda(t *testing.T) {
	d := &doble{driveFalla: 4, pasos: []store.PasoDeRetirada{store.RetiradaEmpezada, store.RetiradaBorrada, store.RetiradaBorrada, store.RetiradaVacia}}
	if err := nueva(d).Ronda(t.Context()); err != nil || len(d.pasos) != 2 || d.terminadas != 0 {
		t.Fatalf("sin Drive: quedan %v, orden %v, %v", d.pasos, d.orden, err)
	}
	d = &doble{almacenFalla: errors.New("almacén caído"), pasos: []store.PasoDeRetirada{store.RetiradaVacia, store.RetiradaEspera}}
	r := nueva(d)
	d.cuentas = append(d.cuentas, cuenta)
	if err := r.Ronda(t.Context()); err != nil || d.terminadas != 0 || len(d.pasos) != 0 {
		t.Fatalf("terminadas: %d, quedan %v, %v", d.terminadas, d.pasos, err)
	}
}

// Sin margen, o sin saber a quién preguntar por la bóveda, no se mira ni una cuenta y
// queda dicho en el registro.
//
// VISTO EN ROJO (2026-12-22), sin mirar el Drive nil en apagada(): el barrido no volvía.
func TestApagadaNoMiraNada(t *testing.T) {
	for nombre, apagar := range map[string]func(*Retirada){
		"margen a 0": func(r *Retirada) { r.Gracia = 0 },
		"sin Drive":  func(r *Retirada) { r.Drive = NuevoDrive("", "secreto") },
	} {
		var registro strings.Builder
		d := &doble{}
		r := nueva(d)
		r.Log = slog.New(slog.NewTextHandler(&registro, nil))
		apagar(r)
		ctx, cancelar := context.WithTimeout(t.Context(), 2*time.Second)
		r.Ejecutar(ctx)
		if ctx.Err() != nil || len(d.orden) != 0 || !strings.Contains(registro.String(), "no se retira") {
			t.Errorf("%s: ctx %v, orden %v, registro %q", nombre, ctx.Err(), d.orden, registro.String())
		}
		cancelar()
	}
}

func dia(n int) *time.Time {
	v := time.Date(2026, 12, n, 0, 0, 0, 0, time.UTC)
	return &v
}

// Lo que se le dice a la app en cada momento.
//
// VISTO EN ROJO (2026-12-22): sin comparar la bóveda, la que importó la fuente entera
// recibía el recuento reducido («importada: Reducida:true»), que no casa con su estado.
func TestVistaDeLaRetirada(t *testing.T) {
	scope := cuenta.Scope()
	empezada := store.EstadoDeRetirada{Boveda: "v1", Confirmada: dia(1), Marcada: dia(8), Empezada: dia(9), Filas: 5, Cuerpos: 1, Envios: 40}
	for _, tc := range []struct {
		nombre  string
		estado  store.EstadoDeRetirada
		boveda  string
		apagada bool
		quiero  Vista
	}{
		{"sin confirmar", store.EstadoDeRetirada{}, "v1", false, Vista{}},
		{"confirmada", store.EstadoDeRetirada{Boveda: "v1", Confirmada: dia(1)}, "v1", false, Vista{SeRetira: dia(8)}},
		{"confirmada y apagada", store.EstadoDeRetirada{Boveda: "v1", Confirmada: dia(1)}, "v1", true, Vista{}},
		{"marcada", store.EstadoDeRetirada{Boveda: "v1", Confirmada: dia(1), Marcada: dia(8)}, "v2", false, Vista{Retirada: dia(8)}},
		{"marcada y apagada", store.EstadoDeRetirada{Boveda: "v1", Confirmada: dia(1), Marcada: dia(8)}, "v1", true, Vista{}},
		{"importada", empezada, "v1", false, Vista{Retirada: dia(8), Empezada: true, Filas: 5, Cuerpos: 1, Envios: 40}},
		{"vaciada después", empezada, "v2", false, Vista{Retirada: dia(8), Empezada: true, Reducida: true, Filas: 5, Cuerpos: 1, Envios: 40}},
		{"empezada y apagada después", empezada, "v2", true, Vista{Retirada: dia(8), Empezada: true, Reducida: true, Filas: 5, Cuerpos: 1, Envios: 40}},
	} {
		d := &doble{estado: tc.estado}
		r := nueva(d)
		d.drive.VaultID = tc.boveda
		if tc.apagada {
			r.Gracia = 0
		}
		v, err := r.Vista(t.Context(), scope)
		if a, b := aJSON(t, v), aJSON(t, tc.quiero); err != nil || a != b {
			t.Errorf("%s: %s (%v); quiero %s", tc.nombre, a, err, b)
		}
	}
	d := &doble{estado: empezada, driveFalla: 1}
	if _, err := nueva(d).Vista(t.Context(), scope); !errors.Is(err, ErrSinDrive) {
		t.Fatalf("empezada y sin Drive: %v; quiero un error, no un recuento", err)
	}
}

func aJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Drive: con el secreto, y todo lo que no sea una respuesta entera es no saber.
//
// VISTO EN ROJO (2026-12-22), con bool en vez de *bool: «sin held: <nil>», es decir, nada
// retenido.
func TestDriveSoloVale(t *testing.T) {
	estado, cuerpo := http.StatusOK, `{"vault_id":"!pqv_A","copying":true,"held":true}`
	var pedido string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		pedido = r.Method + " " + r.URL.Path + " " + r.Header.Get("Authorization") + " " + string(b)
		w.WriteHeader(estado)
		_, _ = io.WriteString(w, cuerpo)
	}))
	defer srv.Close()
	d := NuevoDrive(srv.URL+"/", "secreto")
	v, err := d.Boveda(t.Context(), cuenta.Scope())
	if err != nil || v != (store.BovedaDeDrive{VaultID: "!pqv_A", Copiando: true, Retenida: true}) {
		t.Fatalf("%+v %v", v, err)
	}
	if pedido != `POST /internal/pq-vault/state Bearer secreto {"scope":{"tenant":"acme","subject":"ana","product":"mail"}}` {
		t.Fatalf("pedido: %s", pedido)
	}
	for nombre, c := range map[string]struct {
		estado int
		cuerpo string
	}{
		"caído": {503, cuerpo}, "vacío": {200, ``}, "sin vault_id": {200, `{"copying":false,"held":false}`},
		"sin copying": {200, `{"vault_id":"v","held":false}`}, "sin held": {200, `{"vault_id":"v","copying":false}`},
	} {
		estado, cuerpo = c.estado, c.cuerpo
		if _, err := d.Boveda(t.Context(), cuenta.Scope()); !errors.Is(err, ErrSinDrive) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if _, err := NuevoDrive(srv.URL, "").Boveda(t.Context(), cuenta.Scope()); !errors.Is(err, ErrSinDrive) {
		t.Errorf("sin configurar: %v", err)
	}
}

// El aviso al Hub que no se puede dar es un error: el evento espera en la bandeja.
func TestAvisoAlHubSinHubEspera(t *testing.T) {
	ev, err := events.NewEvent("mail", hubnotify.EventoCorreoRetirado, "acme", map[string]string{"subject": "ana"})
	if err != nil {
		t.Fatal(err)
	}
	if err := AvisoAlHub(nil)(t.Context(), ev); err == nil {
		t.Fatal("sin Hub, el evento se dio por entregado")
	}
	ev.Payload = json.RawMessage(`[]`)
	if err := AvisoAlHub(nil)(t.Context(), ev); err == nil {
		t.Fatal("un evento ilegible se dio por entregado")
	}
}
