// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/agenda"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/libreta"
)

// contactos es la libreta de este equipo camino de la de la cuenta.
type contactos struct {
	aqui    *libreta.Libreta
	destino *api.Contacts
	libros  []api.AddressBook // los de aquí que no son de otra cuenta

	favoritos map[string]bool

	mu     sync.Mutex
	alla   []api.AddressBook
	hay    map[string]string // la ficha de lo que la cuenta ya tiene, y su UID allí
	nuevos map[string]string // UID de aquí → UID de allí de lo copiado en esta vuelta
}

// Contactos es la libreta de este equipo: cada contacto sube con su tarjeta entera (la foto y
// lo que la ficha no enseña), su estrella y sus etiquetas, a la libreta de la cuenta que se
// llame igual. Uno que la cuenta ya tenga —el mismo nombre, correos y teléfonos— no se
// repite. Las libretas que son de una cuenta de Google o CardDAV ya viven allí y no suben.
func Contactos(ctx context.Context, e *espacio.Espacio, destino *api.Contacts) (*Lote, error) {
	dir := e.Rutas.Producto("contacts")
	aqui, err := libreta.AbrirLectura(ctx, dir, e.ID)
	if errors.Is(err, libreta.ErrSinMigrar) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	if err != nil {
		return nil, err
	}
	c := &contactos{aqui: aqui, destino: destino, favoritos: map[string]bool{}, hay: map[string]string{}, nuevos: map[string]string{}}
	es, err := c.leer(ctx, agenda.Sincronizadas(filepath.Join(dir, "agenda")))
	if err != nil {
		_ = aqui.Cerrar()
		return nil, err
	}
	return &Lote{Elementos: es, ALaVez: aLaVez, Antes: c.antes, Despues: c.etiquetar, Cerrar: aqui.Close}, nil
}

// aLaVez es cuántas cosas pequeñas suben a la vez.
const aLaVez = 4

func (c *contactos) leer(ctx context.Context, ajenas map[string]bool) ([]Elemento, error) {
	libros, err := c.aqui.AddressBooks(ctx)
	if err != nil {
		return nil, err
	}
	c.libros = slices.DeleteFunc(libros, func(b api.AddressBook) bool { return ajenas[b.ID] })
	favoritos, err := c.aqui.Favorites(ctx)
	if err != nil {
		return nil, err
	}
	for _, uid := range favoritos {
		c.favoritos[uid] = true
	}
	todos, err := c.aqui.Contactos(ctx)
	if err != nil {
		return nil, err
	}
	var es []Elemento
	for _, x := range todos {
		if ajenas[x.AddressBookID] {
			continue
		}
		es = append(es, Elemento{Clave: x.ID, Nombre: x.DisplayName(), Subir: func(ctx context.Context, _ *Memoria) (Resultado, error) { return c.subir(ctx, x) }})
	}
	return es, nil
}

func (c *contactos) antes(ctx context.Context) error {
	var err error
	if c.alla, err = c.destino.AddressBooks(ctx); err != nil {
		return err
	}
	for _, b := range c.alla {
		for cursor := ""; ; {
			p, err := c.destino.InBookPage(ctx, b.ID, cursor)
			if err != nil {
				return err
			}
			for _, x := range p.Contacts {
				c.hay[ficha(x)] = x.UID
			}
			if cursor = p.NextCursor; cursor == "" {
				break
			}
		}
	}
	return nil
}

func (c *contactos) subir(ctx context.Context, x api.Contact) (Resultado, error) {
	f := ficha(x)
	c.mu.Lock()
	uid, ya := c.hay[f]
	c.mu.Unlock()
	if ya {
		return Resultado{Destino: uid, YaEstaba: true}, nil
	}
	tarjeta, err := c.aqui.VCard(ctx, x.ID)
	if err != nil {
		return Resultado{}, err
	}
	libro, err := c.libroAlla(ctx, x.AddressBookID)
	if err != nil {
		return Resultado{}, err
	}
	nuevo, err := c.destino.ImportCard(ctx, libro, string(tarjeta))
	if err != nil {
		return Resultado{}, err
	}
	c.mu.Lock()
	c.hay[f], c.nuevos[x.UID] = nuevo.UID, nuevo.UID
	c.mu.Unlock()
	if c.favoritos[x.UID] {
		// La estrella es un adorno: el contacto ya está, y sin ella no se vuelve a subir.
		_ = c.destino.SetFavorite(ctx, nuevo.UID, true)
	}
	return Resultado{Destino: nuevo.UID}, nil
}

// libroAlla es la libreta de la cuenta a la que va lo de la de aquí: la predeterminada a la
// predeterminada, y las demás a la que se llame igual, que se crea si falta.
func (c *contactos) libroAlla(ctx context.Context, id string) (string, error) {
	i := slices.IndexFunc(c.libros, func(b api.AddressBook) bool { return b.ID == id })
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.alla) == 0 {
		return "", errors.New("subir: la cuenta no tiene ninguna libreta")
	}
	if i < 0 || c.libros[i].IsDefault {
		j := max(slices.IndexFunc(c.alla, func(b api.AddressBook) bool { return b.IsDefault }), 0)
		return c.alla[j].ID, nil
	}
	nombre := nombreDeLibro(c.libros[i])
	if j := slices.IndexFunc(c.alla, func(b api.AddressBook) bool { return igual(nombreDeLibro(b), nombre) }); j >= 0 {
		return c.alla[j].ID, nil
	}
	b, err := c.destino.CreateAddressBook(ctx, nombre)
	if err != nil {
		return "", err
	}
	c.alla = append(c.alla, b)
	return b.ID, nil
}

func nombreDeLibro(b api.AddressBook) string {
	if n := strings.TrimSpace(b.DisplayName); n != "" {
		return n
	}
	return b.Name
}

// etiquetar pone a lo copiado en esta vuelta las etiquetas que tenía aquí. Una que ya esté en
// la cuenta con ese nombre se reutiliza.
func (c *contactos) etiquetar(ctx context.Context) error {
	var errs []error
	for _, libro := range c.libros {
		grupos, err := c.aqui.Groups(ctx, libro.ID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, g := range grupos {
			var uids []string
			for _, m := range g.Members {
				if uid := c.nuevos[m]; uid != "" {
					uids = append(uids, uid)
				}
			}
			if len(uids) > 0 {
				errs = append(errs, c.etiqueta(ctx, libro.ID, g.Name, uids))
			}
		}
	}
	return errors.Join(errs...)
}

func (c *contactos) etiqueta(ctx context.Context, libro, nombre string, uids []string) error {
	alla, err := c.libroAlla(ctx, libro)
	if err != nil {
		return err
	}
	grupos, err := c.destino.Groups(ctx, alla)
	if err != nil {
		return err
	}
	var id string
	if i := slices.IndexFunc(grupos, func(g api.ContactGroup) bool { return igual(g.Name, nombre) }); i >= 0 {
		id = grupos[i].ID
	} else {
		g, err := c.destino.CreateGroup(ctx, alla, nombre)
		if err != nil {
			return err
		}
		id = g.ID
	}
	for lote := range slices.Chunk(uids, api.MaxLoteContactos) {
		if err := c.destino.BatchGroupMembers(ctx, id, lote, true); err != nil {
			return err
		}
	}
	return nil
}

// ficha resume quién es un contacto: su nombre, su organización, sus correos y las cifras de
// sus teléfonos. Dos con la misma son el mismo.
func ficha(x api.Contact) string {
	correos := make([]string, 0, len(x.Emails))
	for _, e := range x.Emails {
		correos = append(correos, strings.ToLower(strings.TrimSpace(e.Email)))
	}
	telefonos := make([]string, 0, len(x.Phones))
	for _, t := range x.Phones {
		telefonos = append(telefonos, strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) || r == '+' {
				return r
			}
			return -1
		}, t.Phone))
	}
	slices.Sort(correos)
	slices.Sort(telefonos)
	return Huella(strings.ToLower(strings.TrimSpace(x.DisplayName())), strings.ToLower(strings.TrimSpace(x.Organization)),
		strings.Join(correos, "\n"), strings.Join(telefonos, "\n"))
}
