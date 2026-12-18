// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Cancelar es el último recurso sobre una fusión, y lo que entra por la línea de
// órdenes es lo que se escribe para siempre en `org_merges` y en el registro: sin
// motivo, con un identificador a medias o con una opción mal escrita que se ignora
// (un `--dyr` que cancela de verdad), no se arranca.
//
// VISTO EN ROJO (2026-12-14): con una lectura que no exige el motivo ni comprueba
// el UUID ni rechaza lo desconocido, fallan «sin motivo», «motivo en blanco», «no es
// un UUID», «UUID nulo», «opción mal escrita» y «dos fusiones».
func TestCancelMergeNoArrancaSinLoQueQuedaEscrito(t *testing.T) {
	const id = "6f1d1c8e-2b4a-4c7e-9a51-0d3b2f7c9e10"
	buenas := []struct {
		nombre string
		args   []string
		quiere ordenCancelMerge
	}{
		{"con motivo", []string{id, "--motivo", "  no se van a juntar  "}, ordenCancelMerge{id: id, motivo: "no se van a juntar"}},
		{"motivo con igual", []string{"--motivo=el ERP no se junta", id}, ordenCancelMerge{id: id, motivo: "el ERP no se junta"}},
		{"en seco no pide motivo", []string{"--dry", "6F1D1C8E-2B4A-4C7E-9A51-0D3B2F7C9E10"}, ordenCancelMerge{id: id, seco: true}},
	}
	for _, c := range buenas {
		got, err := leerCancelMerge(c.args)
		if err != nil || got != c.quiere {
			t.Errorf("%s: leerCancelMerge(%q) = %+v, %v; quiero %+v", c.nombre, c.args, got, err, c.quiere)
		}
	}
	malas := []struct {
		nombre string
		args   []string
	}{
		{"sin motivo", []string{id}},
		{"motivo en blanco", []string{id, "--motivo", "   "}},
		{"motivo sin texto", []string{id, "--motivo"}},
		{"no es un UUID", []string{"acme", "--motivo", "x"}},
		{"UUID nulo", []string{"00000000-0000-0000-0000-000000000000", "--motivo", "x"}},
		{"opción mal escrita", []string{id, "--dyr", "--motivo", "x"}},
		{"dos fusiones", []string{id, "0b9f3c55-8f0e-4f7a-b2c4-1d6e5a3c7f21", "--motivo", "x"}},
	}
	for _, c := range malas {
		if got, err := leerCancelMerge(c.args); err == nil {
			t.Errorf("%s: leerCancelMerge(%q) = %+v, sin error", c.nombre, c.args, got)
		}
	}
}

// pasosDePrueba apunta, en orden, lo que la cancelación lee y escribe, y contesta
// lo que cada caso le dice.
type pasosDePrueba struct {
	llamadas    *[]string
	movida      bool
	errIdentid  error
	cerradas    [][]string // una respuesta por lectura de la admisión, en orden
	errCancelar error
	errReabrir  error
	cancelada   store.OrgMerge
}

func (p *pasosDePrueba) apunta(que string) { *p.llamadas = append(*p.llamadas, que) }

func (p *pasosDePrueba) identidadMovida(context.Context) (bool, error) {
	p.apunta("identidad")
	return p.movida, p.errIdentid
}

func (p *pasosDePrueba) admisionCerrada(context.Context) ([]string, error) {
	p.apunta("admisión")
	if len(p.cerradas) == 0 {
		return nil, nil
	}
	c := p.cerradas[0]
	p.cerradas = p.cerradas[1:]
	return c, nil
}

func (p *pasosDePrueba) cancelar(_ context.Context, motivo string) (store.OrgMerge, error) {
	p.apunta("cancelar:" + motivo)
	return p.cancelada, p.errCancelar
}

func (p *pasosDePrueba) reabrir(context.Context) error {
	p.apunta("reabrir")
	return p.errReabrir
}

// La secuencia de `id cancel-merge`, que es lo delicado de la orden: no se cancela
// sin saber si la identidad se movió; lo que no se puede cancelar no escribe nada;
// en seco no escribe nada y sale con el mismo código; `aborted` se escribe ANTES de
// reabrir la admisión (al revés, una fusión con la admisión abierta y sin cancelar
// se podría reanudar con alguien congelando una fuente a medias); repetirla sobre
// una cancelada solo reabre; y después de reabrir se vuelve a mirar.
//
// VISTO EN ROJO (2026-12-14): reabriendo antes de escribir `aborted`, fallan «se
// cancela y reabre», «cancelar falla», «reabrir falla» y «sigue cerrada tras
// reabrir»; sin volver a mirar la admisión tras reabrir, fallan «se cancela y
// reabre», «ya cancelada solo reabre» y «sigue cerrada tras reabrir»; y escribiendo
// también en seco, falla «en seco».
func TestCancelMergeEscribeAntesDeReabrirYNadaEnSeco(t *testing.T) {
	const id = "6f1d1c8e-2b4a-4c7e-9a51-0d3b2f7c9e10"
	detenida := store.OrgMerge{ID: id, Status: "failed", Services: map[string]string{}}
	primerMovimiento := time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)
	cancelada := store.OrgMerge{ID: id, Status: "aborted", Services: map[string]string{}, CancelReason: "no se juntan"}
	casos := []struct {
		nombre   string
		m        store.OrgMerge
		orden    ordenCancelMerge
		pasos    pasosDePrueba
		codigo   int
		llamadas []string
		dice     string
	}{
		{
			nombre: "se cancela y reabre", m: detenida, orden: ordenCancelMerge{id: id, motivo: "no se juntan"},
			pasos:  pasosDePrueba{cerradas: [][]string{{"mail", "drive"}, nil}, cancelada: cancelada},
			codigo: 0, llamadas: []string{"identidad", "admisión", "cancelar:no se juntan", "reabrir", "admisión"},
			dice: "cancelada la fusión",
		},
		{
			nombre: "en seco", m: detenida, orden: ordenCancelMerge{id: id, seco: true},
			pasos:  pasosDePrueba{cerradas: [][]string{{"mail"}}},
			codigo: 0, llamadas: []string{"identidad", "admisión"}, dice: "en seco",
		},
		{
			nombre: "en seco lo que no se puede cancelar", m: store.OrgMerge{ID: id, Status: "failed", Services: map[string]string{"mail": "failed"}},
			orden: ordenCancelMerge{id: id, seco: true}, codigo: 1, llamadas: []string{"identidad"}, dice: "punto de no retorno",
		},
		{
			nombre: "ya cancelada solo reabre", m: cancelada, orden: ordenCancelMerge{id: id, motivo: "otra vez"},
			codigo: 0, llamadas: []string{"identidad", "admisión", "reabrir", "admisión"}, dice: "ya estaba cancelada",
		},
		{
			nombre: "sin saber si la identidad se movió", m: detenida, orden: ordenCancelMerge{id: id, motivo: "x"},
			pasos:  pasosDePrueba{errIdentid: errors.New("sin conexión")},
			codigo: 1, llamadas: []string{"identidad"}, dice: "no se cancela",
		},
		{
			nombre: "con la identidad movida", m: detenida, orden: ordenCancelMerge{id: id, motivo: "x"},
			pasos:  pasosDePrueba{movida: true},
			codigo: 1, llamadas: []string{"identidad"}, dice: "reanúdala (POST /api/v1/platform/merges/" + id + "/resume)",
		},
		{
			nombre: "con un servicio que ya intentó moverse aunque services esté vacío",
			m:      store.OrgMerge{ID: id, Status: "failed", Services: map[string]string{}, FirstMoveAt: &primerMovimiento},
			orden:  ordenCancelMerge{id: id, motivo: "x"}, codigo: 1, llamadas: []string{"identidad"},
			dice: "docs/operations.md#fusion-antes-de-firmar",
		},
		{
			nombre: "cancelar falla", m: detenida, orden: ordenCancelMerge{id: id, motivo: "x"},
			pasos:  pasosDePrueba{errCancelar: errors.New("55000")},
			codigo: 1, llamadas: []string{"identidad", "admisión", "cancelar:x"}, dice: "no se ha cambiado nada",
		},
		{
			nombre: "reabrir falla", m: detenida, orden: ordenCancelMerge{id: id, motivo: "x"},
			pasos:  pasosDePrueba{errReabrir: errors.New("rooms no contesta"), cancelada: cancelada},
			codigo: 1, llamadas: []string{"identidad", "admisión", "cancelar:x", "reabrir"}, dice: "queda cancelada",
		},
		{
			nombre: "sigue cerrada tras reabrir", m: detenida, orden: ordenCancelMerge{id: id, motivo: "x"},
			pasos:  pasosDePrueba{cerradas: [][]string{{"mail"}, {"mail"}}, cancelada: cancelada},
			codigo: 1, llamadas: []string{"identidad", "admisión", "cancelar:x", "reabrir", "admisión"}, dice: "sigue cerrada en mail",
		},
	}
	for _, c := range casos {
		var llamadas []string
		p := c.pasos
		p.llamadas = &llamadas
		var out, errOut bytes.Buffer
		codigo := decidirCancelacion(context.Background(), &out, &errOut, &p, c.m, "origen", "destino", c.orden)
		if codigo != c.codigo || !slices.Equal(llamadas, c.llamadas) {
			t.Errorf("%s: código %d y pasos %q; quiero %d y %q", c.nombre, codigo, llamadas, c.codigo, c.llamadas)
		}
		if dicho := out.String() + errOut.String(); !strings.Contains(dicho, c.dice) {
			t.Errorf("%s: no dice %q:\n%s", c.nombre, c.dice, dicho)
		}
	}
}

// El cerrojo que coge la orden es UNO por base para todas las operaciones de
// organización, no uno por fusión. Con la fusión detenida, si está ocupado es por
// otra fusión o un renombrado, no porque esta se haya reanudado sola.
//
// VISTO EN ROJO (2026-12-14): con el texto de antes («la fusión la está ejecutando
// ahora una réplica de Sytue ID»), la detenida decía que estaba en marcha y no
// nombraba otra operación.
func TestCancelMergeConElCerrojoOcupadoNoDiceQueEstaEnMarcha(t *testing.T) {
	detenida := cerrojoOcupado(store.OrgMerge{ID: "m-1", Status: "failed"})
	for _, quiero := range []string{"m-1", "otra operación de organización", "otra fusión o un renombrado", "No se ha cambiado nada"} {
		if !strings.Contains(detenida, quiero) {
			t.Errorf("con la fusión detenida no dice %q: %s", quiero, detenida)
		}
	}
	for _, sobra := range []string{"esta misma fusión", "la está ejecutando", "en marcha"} {
		if strings.Contains(detenida, sobra) {
			t.Errorf("con la fusión detenida dice %q: %s", sobra, detenida)
		}
	}
	if enMarcha := cerrojoOcupado(store.OrgMerge{ID: "m-1", Status: "running"}); !strings.Contains(enMarcha, "esta misma fusión") {
		t.Errorf("en marcha, puede ser ella: %s", enMarcha)
	}
}
