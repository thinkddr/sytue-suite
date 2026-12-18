// SPDX-License-Identifier: Apache-2.0

package http

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// En el progreso de la purga cuentan las filas de lo muerto que se borraron,
// sumadas a las de intentos anteriores, y cada fallo sale una vez aunque se repita
// en cada persona de la misma fuente.
//
// VISTO EN ROJO (2026-12-13): sin quitar los repetidos, «sheets: 42883» salía dos
// veces.
func TestLaPurgaCuentaLoMuertoBorrado(t *testing.T) {
	e := store.ProgresoServicio{CapturasMuertas: 4}
	anotarLoMuertoEnPurga(&e, []merge.LoMuertoEnPurga{
		{Producto: "calendar", Owner: "ada", Filas: 3},
		{Producto: "calendar", Owner: "bea"},
		{Producto: "sheets", Owner: "ada", Err: errors.New("42883")},
		{Producto: "sheets", Owner: "bea", Err: errors.New("42883")},
	})
	if e.CapturasMuertas != 7 {
		t.Fatalf("borradas %d; quiero 7", e.CapturasMuertas)
	}
	if e.CapturasSinBorrar != "sheets: 42883" {
		t.Fatalf("sin borrar: %q", e.CapturasSinBorrar)
	}
}

// Borrar lo muerto de una cuenta no suelta nada, así que no espera al interruptor
// de D6: apagado (el valor por defecto) también mira cada base con fuentes. Antes,
// una supresión RGPD se daba por terminada dejando sus copias en todas.
//
// VISTO EN ROJO (2026-12-13): con la vuelta temprana de antes
// (`if !s.cfg.ReleaseDepartedSources { return nil }`) no abría ninguna.
func TestLoMuertoDeLaCuentaNoEsperaAlInterruptor(t *testing.T) {
	var abiertas []string
	s := &Server{basesDeServicio: func(_ context.Context, base string) (pg.Database, func(), error) {
		abiertas = append(abiertas, base)
		return nil, nil, &pgconn.PgError{Code: "3D000"}
	}}
	if err := s.purgarLoMuertoDeLaCuenta(t.Context(), s.basesUnaVez(), "0b8f3a2e-9d1c-4f6a-8e2b-7c5d4a3b2e1f", true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(abiertas, basesConFuentes()) {
		t.Fatalf("abrió %v; quiero %v", abiertas, basesConFuentes())
	}
}

// Lo muerto que no se pudo borrar solo detiene una supresión RGPD, que no se da
// por terminada mientras sigan ahí copias de su contenido; y aun así se intenta en
// todas las bases antes de decirlo. En una baja propia se dice en el log y la baja
// sigue: su anonimización, y la suelta de D6 que espera a sus datos borrados, no
// pueden quedarse paradas por copias que no lee nadie.
//
// VISTO EN ROJO (2026-12-13): devolviendo siempre el error (como antes), la baja
// propia se paraba; y parando en la primera base, la supresión solo intentaba una.
func TestSoloLaSupresionSeDetienePorLoMuerto(t *testing.T) {
	caida := errors.New("base caída")
	var registro bytes.Buffer
	var abiertas int
	s := &Server{log: slog.New(slog.NewTextHandler(&registro, nil)), basesDeServicio: func(context.Context, string) (pg.Database, func(), error) {
		abiertas++
		return nil, nil, caida
	}}
	const cuenta = "0b8f3a2e-9d1c-4f6a-8e2b-7c5d4a3b2e1f"
	if err := s.purgarLoMuertoDeLaCuenta(t.Context(), s.basesUnaVez(), cuenta, false); err != nil {
		t.Fatalf("la baja propia se paró: %v", err)
	}
	if !strings.Contains(registro.String(), "base caída") {
		t.Fatalf("el fallo no quedó en el log: %s", registro.String())
	}
	abiertas = 0
	err := s.purgarLoMuertoDeLaCuenta(t.Context(), s.basesUnaVez(), cuenta, true)
	if !errors.Is(err, caida) {
		t.Fatalf("la supresión siguió: %v", err)
	}
	if abiertas != len(basesConFuentes()) {
		t.Fatalf("la supresión intentó %d bases; quiero %d", abiertas, len(basesConFuentes()))
	}
}

// quienSeFue lleva a la regla todo lo que el store sabe de la cuenta: un campo de
// la regla que nadie rellena (como Purgada) la deja decidiendo con un cero.
//
// VISTO EN ROJO (2026-12-13): sin la línea de Purgada en quienSeFue.
func TestQuienSeFueLlevaTodaLaSituacion(t *testing.T) {
	regla := reflect.TypeFor[merge.QuienSeFue]()
	for i := range regla.NumField() {
		campo := regla.Field(i)
		var sit store.SituacionDeDuena
		origen := reflect.ValueOf(&sit).Elem().FieldByName(campo.Name)
		if !origen.IsValid() {
			t.Errorf("store.SituacionDeDuena no tiene %s", campo.Name)
			continue
		}
		switch origen.Kind() {
		case reflect.Bool:
			origen.SetBool(true)
		case reflect.String:
			origen.SetString("x")
		case reflect.Pointer:
			origen.Set(reflect.New(origen.Type().Elem()))
		default:
			t.Fatalf("%s: tipo %s sin probar", campo.Name, origen.Kind())
		}
		if reflect.ValueOf(quienSeFue(sit)).Field(i).IsZero() {
			t.Errorf("quienSeFue no lleva %s", campo.Name)
		}
	}
}
