// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tpv

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/erp/dominio"
)

// Cierre es el arqueo con el que se cierra una caja. Efectivo es lo cobrado en efectivo
// que VIO quien contó: si entretanto entró otra venta ya no cuadra lo contado con nada, y
// se pide volver a contar en vez de cerrar con un descuadre inventado. Nota es la línea
// que queda en el historial de la sesión, ya escrita en el idioma de quien cierra.
type Cierre struct {
	Sesion   string `json:"sesion"`
	Efectivo int64  `json:"efectivo"`
	Contado  int64  `json:"contado"`
	Nota     string `json:"nota"`
}

// Los estados de una sesión de caja.
const (
	CajaAbierta = "abierto"
	CajaCerrada = "cerrado"
)

var (
	// ErrCajaCerrada: la sesión ya se cerró (otra ventana, otra persona).
	ErrCajaCerrada = errors.New("la caja ya está cerrada")
	// ErrCajaCambiada: ha entrado una venta en efectivo desde que se contó.
	ErrCajaCambiada = errors.New("la caja ha cambiado desde que se contó")
)

// TopeContado es lo más que se admite como efectivo contado, en céntimos.
const TopeContado = 1000000000

// MaxNotaCierre es el largo de la nota del arqueo.
const MaxNotaCierre = 1000

// Validar comprueba la forma del cierre antes de abrir la escritura.
func (c Cierre) Validar() error {
	nota := strings.TrimSpace(c.Nota)
	if uuid.Validate(c.Sesion) != nil || c.Contado < 0 || c.Contado > TopeContado || nota == "" || len([]rune(nota)) > MaxNotaCierre {
		return fmt.Errorf("cierre de caja inválido: %w", dominio.ErrDatos)
	}
	return nil
}

// Comprobar mira, con la sesión ya bloqueada, que se puede cerrar: sigue abierta y lleva
// el mismo efectivo que se vio al contar.
func (c Cierre) Comprobar(estado string, data map[string]any) error {
	if estado != CajaAbierta {
		return ErrCajaCerrada
	}
	efectivo, err := dominio.Centimos(data, Efectivo)
	if err != nil {
		return err
	}
	if efectivo != c.Efectivo {
		return ErrCajaCambiada
	}
	return nil
}
