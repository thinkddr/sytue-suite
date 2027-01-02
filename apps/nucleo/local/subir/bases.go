// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// base es una de este equipo con todo lo suyo.
type base struct {
	api.BasesBase
	tablas []tabla
}

type tabla struct {
	api.BasesTable
	vistas    []api.BasesView
	registros []api.BasesRecord
}

// Bases son las bases de este equipo: cada una sube entera, con sus tablas, sus vistas, sus
// registros con sus adjuntos y sus comentarios, y los enlaces entre ellos. Si cambia después,
// va otra vez como otra base: juntar dos que se han editado cada una por su lado no se puede
// hacer sin decidir por la persona.
func Bases(ctx context.Context, e *espacio.Espacio, destino *api.Bases) (*Lote, error) {
	x, err := tablas.AbrirLectura(ctx, e.Rutas.Producto("bases"), e.ID)
	if errors.Is(err, tablas.ErrSinMigrar) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	if err != nil {
		return nil, err
	}
	repo, err := privateBases.NewSobre(x.Scope(), x)
	if err != nil {
		x.Close()
		return nil, err
	}
	es, err := basesDe(ctx, repo, destino)
	if err != nil {
		repo.Close() //nolint:contextcheck // cerrar no depende de ctx
		return nil, err
	}
	return &Lote{Elementos: es, Cerrar: repo.Close}, nil
}

func basesDe(ctx context.Context, repo *privateBases.Repository, destino *api.Bases) ([]Elemento, error) {
	aqui, err := api.NewBases("https://sin-red.invalid", nil, nil).WithPrivateData(repo)
	if err != nil {
		return nil, err
	}
	lista, err := aqui.ListBases(ctx)
	if err != nil {
		return nil, err
	}
	var es []Elemento
	for _, b := range lista {
		entera, err := leerBase(ctx, aqui, b)
		if err != nil {
			return nil, err
		}
		if len(entera.tablas) == 0 {
			continue // vacía: no hay nada que subir
		}
		plazo := 5 * time.Minute
		for _, t := range entera.tablas {
			plazo += time.Duration(len(t.registros)) * 2 * time.Second
			for _, r := range t.registros {
				for _, as := range r.Attachments {
					for _, a := range as {
						plazo += time.Duration(a.Size/(100<<10)) * time.Second
					}
				}
			}
		}
		es = append(es, Elemento{
			Clave: b.ID, Huella: huellaDeBase(entera), Nombre: b.Name, Plazo: plazo,
			Subir: func(ctx context.Context, m *Memoria) (Resultado, error) {
				return subirBase(ctx, m, aqui, destino, entera)
			},
		})
	}
	return es, nil
}

func leerBase(ctx context.Context, aqui *api.Bases, b api.BasesBase) (base, error) {
	out := base{BasesBase: b}
	ts, err := aqui.ListTables(ctx, b.ID)
	if err != nil {
		return out, err
	}
	for _, t := range ts {
		x := tabla{BasesTable: t}
		if x.vistas, err = aqui.ListViews(ctx, t.ID); err != nil {
			return out, err
		}
		for cursor := ""; ; {
			p, err := aqui.ListRecords(ctx, t.ID, "", cursor, 500)
			if err != nil {
				return out, err
			}
			x.registros = append(x.registros, p.Records...)
			if cursor = p.NextCursor; cursor == "" {
				break
			}
		}
		out.tablas = append(out.tablas, x)
	}
	return out, nil
}

// huellaDeBase cambia al cambiar un registro, una tabla o un campo.
func huellaDeBase(b base) string {
	partes := []string{b.Name}
	for _, t := range b.tablas {
		partes = append(partes, t.ID, t.Name)
		for _, c := range t.Fields {
			partes = append(partes, c.ID, c.Name, c.Formula)
		}
		for _, r := range t.registros {
			partes = append(partes, r.ID, strconv.Itoa(r.Rev))
		}
	}
	return Huella(partes...)
}

// copiaDeBase es una base a medio copiar.
type copiaDeBase struct {
	aqui, destino *api.Bases
	ids           copiatabla.IDs
	sin           int
}

// aMedias acaba el nombre de una base mientras se copia: si la app se cierra antes de acabar,
// quien la vea sabe que no está entera.
const aMedias = " ⏳"

func subirBase(ctx context.Context, m *Memoria, aqui, destino *api.Bases, b base) (Resultado, error) {
	// La que dejó a medias un cierre se quita, si la persona no le ha puesto otro nombre.
	if a, ya := m.Apunte(b.ID + medias); ya {
		if vieja, err := destino.GetBase(ctx, a.Destino); err == nil && strings.HasSuffix(vieja.Name, aMedias) {
			if err := destino.DeleteBase(ctx, vieja.ID); err != nil {
				return Resultado{}, err
			}
		}
	}
	nombre := []rune(b.Name)
	nueva, err := destino.CreateBase(ctx, string(nombre[:min(len(nombre), 100)])+aMedias)
	if err != nil {
		return Resultado{}, err
	}
	if err := m.apuntar(Apunte{Clave: b.ID + medias, Destino: nueva.ID}); err != nil {
		return Resultado{}, err
	}
	c := &copiaDeBase{aqui: aqui, destino: destino, ids: copiatabla.IDs{}}
	if err := c.copiar(ctx, nueva.ID, b); err != nil {
		// A medias no sirve: fuera, y la próxima vez se intenta otra vez entera.
		limpiar, soltar := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer soltar()
		_ = destino.DeleteBase(limpiar, nueva.ID)
		return Resultado{}, err
	}
	return Resultado{Destino: nueva.ID, Sin: c.sin}, nil
}

func (c *copiaDeBase) copiar(ctx context.Context, nueva string, b base) error {
	// Las tablas van antes que los campos: un enlace nombra la tabla a la que apunta.
	for _, t := range b.tablas {
		x, err := c.destino.CreateTable(ctx, nueva, t.Name)
		if err != nil {
			return err
		}
		c.ids[t.ID] = x.ID
	}
	if err := c.campos(ctx, b); err != nil {
		return err
	}
	for _, t := range b.tablas {
		for _, v := range t.vistas {
			if _, err := c.destino.CreateView(ctx, c.ids[t.ID], v.Name, v.Kind, copiatabla.Config(v.Config, c.ids)); err != nil {
				return err
			}
		}
	}
	var enlaces []enlace
	for _, t := range b.tablas {
		for _, r := range t.registros {
			suyos, err := c.registro(ctx, t, r)
			if err != nil {
				return err
			}
			enlaces = append(enlaces, suyos...)
		}
	}
	if err := c.enlazar(ctx, enlaces); err != nil {
		return err
	}
	return c.destino.UpdateBase(ctx, nueva, b.Name, b.Description)
}

// campos crea los de todas las tablas: antes los que se escriben y después las fórmulas, que
// pueden leer un campo de otra tabla a través de un enlace.
func (c *copiaDeBase) campos(ctx context.Context, b base) error {
	var todos []api.BasesField
	for _, t := range b.tablas {
		todos = append(todos, t.Fields...)
	}
	for _, x := range copiatabla.Orden(todos) {
		nuevo, err := c.destino.CreateField(ctx, c.ids[x.TableID], api.BasesNewField{
			Name: x.Name, Kind: x.Kind, Choices: x.Choices, LinkTableID: c.ids.Nuevo(x.LinkTableID),
			Formula: copiatabla.Formula(x.Formula, c.ids), Result: x.Result, Currency: x.Currency,
		})
		if err != nil {
			return err
		}
		c.ids[x.ID] = nuevo.ID
		if x.Default != nil {
			if err := c.destino.SetFieldDefault(ctx, nuevo.ID, x.Default); err != nil {
				return err
			}
		}
	}
	for _, t := range b.tablas {
		orden := make([]string, len(t.Fields))
		for i, x := range t.Fields {
			orden[i] = c.ids[x.ID]
		}
		if len(orden) > 1 {
			if err := c.destino.ReorderFields(ctx, c.ids[t.ID], orden); err != nil {
				return err
			}
		}
	}
	return nil
}

// enlace es el valor de un campo de enlace, con los registros de aquí a los que apunta. Se
// escribe cuando ya están todos.
type enlace struct {
	registro, campo string
	destinos        []string
}

func (c *copiaDeBase) registro(ctx context.Context, t tabla, r api.BasesRecord) ([]enlace, error) {
	x := copiatabla.DeRegistro(t.Fields, r, c.ids)
	nuevo, err := c.destino.CreateRecord(ctx, c.ids[t.ID], x.Datos, nil)
	if err != nil {
		return nil, err
	}
	c.ids[r.ID] = nuevo.ID
	c.sin += x.Retirados
	var out []enlace
	for _, m := range []map[string][]string{x.Enlaces, x.Propios} {
		for campo, destinos := range m {
			out = append(out, enlace{nuevo.ID, campo, destinos})
		}
	}
	for campo, as := range r.Attachments {
		for _, a := range as {
			if err := c.adjunto(ctx, r.ID, nuevo.ID, c.ids[campo], a); err != nil {
				return nil, err
			}
		}
	}
	return out, c.comentarios(ctx, r.ID, nuevo.ID)
}

func (c *copiaDeBase) adjunto(ctx context.Context, de, a, campo string, x api.BasesAttachment) error {
	r, err := c.aqui.DownloadAttachment(ctx, de, x.ID)
	if err != nil {
		return err
	}
	datos, err := io.ReadAll(io.LimitReader(r, api.MaxBytesAdjuntoBases+1))
	_ = r.Close()
	if err != nil {
		return err
	}
	if len(datos) > api.MaxBytesAdjuntoBases {
		c.sin++
		return nil
	}
	_, err = c.destino.UploadAttachment(ctx, a, campo, x.Name, datos)
	return err
}

// comentarios copia los de un registro, con sus respuestas.
func (c *copiaDeBase) comentarios(ctx context.Context, de, a string) error {
	todos, err := c.aqui.ListComments(ctx, de)
	if err != nil {
		return err
	}
	slices.SortStableFunc(todos, func(x, y api.BasesComment) int { return x.CreatedAt.Compare(y.CreatedAt) })
	for _, x := range todos {
		if x.Deleted {
			continue
		}
		nuevo, err := c.destino.CreateComment(ctx, a, x.Body, c.ids[x.ParentID])
		if err != nil {
			return err
		}
		c.ids[x.ID] = nuevo.ID
	}
	return nil
}

func (c *copiaDeBase) enlazar(ctx context.Context, enlaces []enlace) error {
	for _, e := range enlaces {
		var destinos []string
		for _, id := range e.destinos {
			if nuevo, hay := c.ids[id]; hay {
				destinos = append(destinos, nuevo)
			}
		}
		if len(destinos) == 0 {
			continue
		}
		if _, err := c.destino.WriteCell(ctx, e.registro, e.campo, api.BasesCell{Links: destinos}, uuid.NewString()); err != nil {
			return err
		}
	}
	return nil
}
