// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Ventas APARCADAS: el espejo de `lib/aparcadas.ts`, con los casos de
// `testdata/aparcadas.json`. Viven solo en este dispositivo, por persona, organización y
// caja; ni descuentan existencias ni crean nada en el servicio. NO tienen nada que ver con
// el cobro pendiente de confirmar (`tpv_pendiente.go`), que guarda una petición ya enviada:
// van en otro espacio del almacén.

const (
	// EspacioAparcadasTPV es el espacio del almacén, el de la web.
	EspacioAparcadasTPV = "erp-tpv-aparcadas"
	// MaxAparcadasTPV es `MAX_APARCADAS`.
	MaxAparcadasTPV = 30
)

// LineaAparcada es un producto de una venta aparcada, con el precio que se vio (céntimos).
type LineaAparcada struct {
	Producto string `json:"producto"`
	Nombre   string `json:"nombre"`
	Cantidad int64  `json:"cantidad"`
	Precio   int64  `json:"precio"`
}

// VentaAparcada es una cesta dejada a un lado.
type VentaAparcada struct {
	ID            string          `json:"id"`
	Cuando        string          `json:"cuando"`
	Cliente       string          `json:"cliente"`
	NombreCliente string          `json:"nombre_cliente"`
	Lineas        []LineaAparcada `json:"lineas"`
}

// Total es lo que sumaba al aparcarla, en céntimos.
func (v VentaAparcada) Total() (n int64) {
	for _, l := range v.Lineas {
		n += l.Precio * l.Cantidad
	}
	return n
}

// Unidades son las que lleva.
func (v VentaAparcada) Unidades() (n int64) {
	for _, l := range v.Lineas {
		n += l.Cantidad
	}
	return n
}

// AparcadasTPV las guarda en el almacén sin conexión a nombre de la cuenta de ahora.
type AparcadasTPV struct {
	s      *offline.Store
	cuenta func() string
}

// NuevasAparcadasTPV las guarda en `s`; sin almacén, nil: no se ofrece aparcar.
func NuevasAparcadasTPV(s *offline.Store, cuenta func() string) *AparcadasTPV {
	if s == nil || cuenta == nil {
		return nil
	}
	return &AparcadasTPV{s: s, cuenta: cuenta}
}

// claveCajaTPV es la caja por su NOMBRE: la sesión de mañana es otra.
func claveCajaTPV(nombre string) string { return strings.ToLower(strings.TrimSpace(nombre)) }

// Leer son las aparcadas de una caja.
func (a *AparcadasTPV) Leer(caja string) ([]VentaAparcada, error) {
	dueno := a.cuenta()
	if dueno == "" {
		return nil, nil
	}
	var out []VentaAparcada
	_, err := a.s.Read(dueno, EspacioAparcadasTPV, claveCajaTPV(caja), &out)
	return out, err
}

// errSinCuentaTPV: sin nadie dentro no hay a nombre de quién guardar.
var errSinCuentaTPV = errors.New("erp: aparcar una venta necesita una cuenta")

// Aparcar añade una y devuelve cómo queda la lista: sin ella, si ya no caben más.
func (a *AparcadasTPV) Aparcar(caja string, v VentaAparcada) ([]VentaAparcada, error) {
	var queda []VentaAparcada
	err := a.cambiar(caja, func(antes []VentaAparcada) []VentaAparcada {
		queda = antes
		if len(antes) < MaxAparcadasTPV {
			queda = append(slices.Clone(antes), v)
		}
		return queda
	})
	return queda, err
}

// Sacar quita una. estaba es falso si otra ventana ya la había recuperado: la misma cesta
// no puede acabar en dos ventas.
func (a *AparcadasTPV) Sacar(caja, id string) (estaba bool, queda []VentaAparcada, err error) {
	err = a.cambiar(caja, func(antes []VentaAparcada) []VentaAparcada {
		queda = slices.DeleteFunc(slices.Clone(antes), func(v VentaAparcada) bool { return v.ID == id })
		estaba = len(queda) != len(antes)
		return queda
	})
	return estaba, queda, err
}

func (a *AparcadasTPV) cambiar(caja string, f func([]VentaAparcada) []VentaAparcada) error {
	dueno := a.cuenta()
	if dueno == "" {
		return errSinCuentaTPV
	}
	return a.s.Mutate(dueno, EspacioAparcadasTPV, claveCajaTPV(caja), func(anterior json.RawMessage) (any, error) {
		var antes []VentaAparcada
		if len(anterior) > 0 {
			if err := json.Unmarshal(anterior, &antes); err != nil {
				return nil, err
			}
		}
		if queda := f(antes); len(queda) > 0 {
			return queda, nil
		}
		return nil, nil
	})
}

// AvisoAparcada es algo que cambió desde que se aparcó. Que es «quitado», «precio» o
// «existencias».
type AvisoAparcada struct {
	Que, Nombre  string
	Antes, Ahora int64
	Hay          string
	Pide         int64
}

var decimalTPV = regexp.MustCompile(`^-?\d+(\.\d{1,6})?$`)

func cantidadTPV(s string) (*big.Rat, bool) {
	if !decimalTPV.MatchString(s) {
		return nil, false
	}
	return new(big.Rat).SetString(s)
}

// SumarCantidades suma cantidades decimales sin perder ninguna cifra.
func SumarCantidades(cantidades []string) string {
	total := new(big.Rat)
	for _, c := range cantidades {
		if n, ok := cantidadTPV(c); ok {
			total.Add(total, n)
		}
	}
	return strings.TrimSuffix(strings.TrimRight(total.FloatString(6), "0"), ".")
}

// RevisarAparcada es la venta con los productos de AHORA. `productos` trae los que siguen
// existiendo; `existencias`, lo que hay de cada uno (sin entrada, no se lleva la cuenta). Lo
// que ya no se vende se quita; el precio pasa al de hoy; lo que no alcanza se avisa y se
// deja, que decide quien cobra.
func RevisarAparcada(v VentaAparcada, productos map[string]Registro, existencias map[string]string) ([]LineaTPV, []AvisoAparcada) {
	var lineas []LineaTPV
	var avisos []AvisoAparcada
	for _, l := range v.Lineas {
		p, hay := productos[l.Producto]
		if !hay || p.Estado == "pausada" || !ListoTPV(p) {
			nombre := l.Nombre
			if hay {
				nombre = NombreDe(p)
			}
			avisos = append(avisos, AvisoAparcada{Que: "quitado", Nombre: nombre})
			continue
		}
		lineas = append(lineas, LineaTPV{Producto: p, Cantidad: l.Cantidad})
		if ahora, _ := PrecioTPV(p); ahora != l.Precio {
			avisos = append(avisos, AvisoAparcada{Que: "precio", Nombre: NombreDe(p), Antes: l.Precio, Ahora: ahora})
		}
		if tiene, ok := cantidadTPV(existencias[l.Producto]); ok && tiene.Cmp(new(big.Rat).SetInt64(l.Cantidad)) < 0 {
			avisos = append(avisos, AvisoAparcada{Que: "existencias", Nombre: NombreDe(p), Hay: existencias[l.Producto], Pide: l.Cantidad})
		}
	}
	return lineas, avisos
}
