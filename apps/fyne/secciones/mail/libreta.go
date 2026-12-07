// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"sync/atomic"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// La libreta de Contacts que usa el buzón: las sugerencias de Para, CC y CCO,
// «Elegir de Contactos» y «Añadir a Contactos».
//
// Antes el buzón iba siempre al servicio de Contacts. Con la libreta de la persona ya
// en Matrix, ese servicio contesta con la copia que quedó congelada al pasarla y
// rechaza el alta: Mail sugería contactos viejos y «Añadir» fallaba siempre. Ahora la
// abre la misma aplicación de registros que la app de Contacts
// (cifrado.AplicacionRegistros con ModoContacts): por la API mientras la fuente siga
// en `legacy`, como la web, y por Matrix en cuanto no.
//
// Hasta que esa aplicación decide y monta, la libreta está CERRADA: el buzón no lee
// nada y no da de alta nada, y se pide su panel (abrirla puede pedir configurar el
// dispositivo). Caer al servicio mientras tanto sería leer, justo para quien la tiene
// en Matrix, la copia congelada.

// errLibretaCerrada es lo que contesta la libreta mientras no está montada para la
// cuenta del buzón.
var errLibretaCerrada = errors.New("mail: la libreta de Contacts de esta cuenta no está abierta")

// libretaMontada es la libreta de UNA cuenta, como la montó la aplicación de Contacts.
type libretaMontada struct {
	contactos    *api.Contacts
	org, persona string
}

// libretas guarda la libreta montada; la leen los buzones desde sus goroutines.
type libretas struct {
	abierta atomic.Pointer[libretaMontada]
	// pedir enseña el panel de la libreta. Se llama desde cualquier goroutine.
	pedir func()
}

// montar la deja abierta para su cuenta y devuelve con qué cerrarla (el Detach de la
// vista). Cerrar solo cierra ESTA: si ya se montó otra, la deja.
func (l *libretas) montar(contactos *api.Contacts, scope storage.Scope) func() {
	m := &libretaMontada{contactos: contactos, org: scope.Tenant, persona: scope.Subject}
	l.abierta.Store(m)
	return func() { l.abierta.CompareAndSwap(m, nil) }
}

// de es la libreta para el buzón de la cuenta `scope` (la del correo: se compara la
// persona y la organización, no el producto).
func (l *libretas) de(scope storage.Scope) libretaDeCuenta {
	return libretaDeCuenta{libretas: l, org: scope.Tenant, persona: scope.Subject}
}

// libretaDeCuenta es lo que recibe el buzón de una cuenta: cumple Buscador, Libreta y
// FichasContactos, y solo responde con la libreta montada para esa misma persona.
type libretaDeCuenta struct {
	libretas     *libretas
	org, persona string
}

var (
	_ mailUI.FichasContactos = libretaDeCuenta{}
	_ mailUI.Libreta         = libretaDeCuenta{}
)

// abierta es la libreta de la cuenta, o errLibretaCerrada y pide el panel. Una
// libreta montada para OTRA persona (se cambió de cuenta y el buzón viejo aún tiene
// algo en marcha) cuenta como cerrada: sus contactos no son los de este buzón.
func (c libretaDeCuenta) abierta() (*api.Contacts, error) {
	if m := c.libretas.abierta.Load(); m != nil && m.org == c.org && m.persona == c.persona {
		return m.contactos, nil
	}
	if c.libretas.pedir != nil {
		c.libretas.pedir()
	}
	return nil, errLibretaCerrada
}

func (c libretaDeCuenta) Search(ctx context.Context, q string, limite int) ([]api.Contact, error) {
	k, err := c.abierta()
	if err != nil {
		return nil, err
	}
	return k.Search(ctx, q, limite)
}

func (c libretaDeCuenta) All(ctx context.Context, limite, offset int) ([]api.Contact, int, error) {
	k, err := c.abierta()
	if err != nil {
		return nil, 0, err
	}
	return k.All(ctx, limite, offset)
}

func (c libretaDeCuenta) AddressBooks(ctx context.Context) ([]api.AddressBook, error) {
	k, err := c.abierta()
	if err != nil {
		return nil, err
	}
	return k.AddressBooks(ctx)
}

func (c libretaDeCuenta) Create(ctx context.Context, libreta string, in api.ContactInput) (api.Contact, error) {
	k, err := c.abierta()
	if err != nil {
		return api.Contact{}, err
	}
	return k.Create(ctx, libreta, in)
}
