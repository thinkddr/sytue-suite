// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/traidos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ancla"
)

// documentos son los de una app de la ofimática de este equipo camino de los de la cuenta.
type documentos struct {
	aqui    *biblioteca.Biblioteca
	destino *api.Docs
	tipo    api.DocKind
	clave   string
	// traido dice si un documento que vino de Sytue sigue como vino.
	traido func(id, contenido string) bool
	// titulos son los de la cuenta; solo se piden si hay alguno traído.
	titulos []string
	hay     bool
}

// Documentos son los documentos de este equipo de una app: "docs", "sheets" o "slides". Cada
// uno sube tal cual es por dentro, sin pasar por un fichero, con sus comentarios.
//
// Uno que ya subió y ha cambiado aquí pone al día el de la cuenta si allí sigue como se dejó;
// si también ha cambiado, o tiene comentarios, va aparte, como otro documento.
func Documentos(ctx context.Context, e *espacio.Espacio, producto string, destino *api.Docs) (*Lote, error) {
	tipo, ok := biblioteca.Producto(producto)
	if !ok {
		return nil, biblioteca.ErrProducto
	}
	dir := filepath.Join(e.Rutas.Biblioteca(), producto)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	aqui, err := biblioteca.Abrir(e.Rutas.Biblioteca(), producto, e.Persona())
	if err != nil {
		return nil, err
	}
	vinieron := traidos.LeerDocumentos(filepath.Join(e.Rutas.Datos, "Drive"))
	d := &documentos{
		aqui: aqui, destino: destino, tipo: tipo, clave: api.DocContentKey(tipo),
		traido: func(id, contenido string) bool { return vinieron.SigueIgual(producto, id, contenido) },
	}
	var es []Elemento
	for cursor := ""; ; {
		docs, siguiente, err := aqui.ListDocuments(ctx, api.DocsFilter{Cursor: cursor, Limit: 200})
		if err != nil {
			return nil, err
		}
		for _, x := range docs {
			if x.Seq == 0 {
				continue // en blanco: se creó y no se escribió nada
			}
			d.hay = d.hay || strings.HasPrefix(x.SourceRef, traidos.PrefijoOrigen)
			es = append(es, Elemento{
				Clave: x.ID, Huella: strconv.FormatInt(x.Seq, 10), Nombre: x.Title,
				Subir: func(ctx context.Context, m *Memoria) (Resultado, error) { return d.subir(ctx, m, x) },
			})
		}
		if cursor = siguiente; cursor == "" {
			break
		}
	}
	return &Lote{Elementos: es, Antes: d.antes}, nil
}

func (d *documentos) antes(ctx context.Context) error {
	if !d.hay {
		return nil
	}
	for cursor := ""; ; {
		docs, siguiente, err := d.destino.List(ctx, api.DocsFilter{Kind: d.tipo, Cursor: cursor, Limit: 200})
		if err != nil {
			return err
		}
		for _, x := range docs {
			d.titulos = append(d.titulos, x.Title)
		}
		if cursor = siguiente; cursor == "" {
			return nil
		}
	}
}

func (d *documentos) subir(ctx context.Context, m *Memoria, x api.Document) (Resultado, error) {
	c, err := d.aqui.DocumentContent(ctx, x.ID, d.clave)
	if err != nil {
		return Resultado{}, err
	}
	if d.traido(x.ID, c.Value) && slices.ContainsFunc(d.titulos, func(t string) bool { return igual(t, x.Title) }) {
		return Resultado{YaEstaba: true}, nil
	}
	comentarios, err := d.aqui.DocumentComments(ctx, x.ID, true)
	if err != nil {
		return Resultado{}, err
	}
	if antes, ya := m.Apunte(x.ID); ya && antes.Destino != "" && len(comentarios) == 0 {
		if r, ok, err := d.ponerAlDia(ctx, antes, c.Value); ok || err != nil {
			return r, err
		}
	}
	return d.nuevo(ctx, x, c.Value, comentarios)
}

// ponerAlDia deja contenido en el documento de la cuenta que se subió la otra vez. ok es falso
// si allí ya no está o no es como se dejó.
func (d *documentos) ponerAlDia(ctx context.Context, antes Apunte, contenido string) (r Resultado, ok bool, err error) {
	alla, err := d.destino.Content(ctx, antes.Destino, d.clave)
	if err != nil {
		if e, esAPI := errors.AsType[*api.Error](err); esAPI && !SinRemedio(e) {
			return Resultado{}, false, nil
		}
		return Resultado{}, false, err
	}
	if Huella(alla.Value) != antes.Suma {
		return Resultado{}, false, nil
	}
	quedo, err := d.destino.SaveChecked(ctx, antes.Destino, d.clave, contenido, alla, api.DocDot{Actor: actor(), Counter: 1}, d.tipo == api.DocText)
	if errors.Is(err, api.ErrDocConflicto) {
		return Resultado{}, false, nil
	}
	if err != nil {
		return Resultado{}, false, err
	}
	return Resultado{Destino: antes.Destino, Suma: Huella(quedo.Value)}, true, nil
}

func (d *documentos) nuevo(ctx context.Context, x api.Document, contenido string, comentarios []api.DocComment) (Resultado, error) {
	doc, err := d.destino.Create(ctx, d.tipo, x.Title)
	if err != nil {
		return Resultado{}, err
	}
	// Los comentarios van antes que el contenido, como al abrir un fichero: el contenido lleva
	// la señal de los que han quedado guardados y de ningún otro.
	sin := 0
	var anclados []string
	if cs := importados(comentarios); len(cs) > 0 {
		if anclados, err = d.destino.ImportComments(ctx, doc.ID, cs); err != nil {
			anclados, sin = nil, len(cs)
		}
	}
	contenido = api.Importado{Kind: d.tipo, Content: contenido}.ContenidoConMarks(anclados)
	if _, err := d.destino.SaveContent(ctx, doc.ID, d.clave, contenido, api.DocDot{Actor: actor(), Counter: 1}, 1, false); err != nil {
		// Vacío no sirve de nada: fuera, y la próxima vez se intenta otra vez entero.
		limpiar, soltar := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer soltar()
		_ = d.destino.Delete(limpiar, doc.ID)
		return Resultado{}, err
	}
	return Resultado{Destino: doc.ID, Suma: Huella(contenido), Sin: sin}, nil
}

func actor() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "fyne-" + hex.EncodeToString(b)
}

// importados son los comentarios de un documento de aquí como los admite uno recién creado:
// los hilos con sus respuestas, y cada uno con el trozo o la celda a la que se refiere.
func importados(comentarios []api.DocComment) []api.ImportadoComentario {
	ids := map[string]string{}
	var out []api.ImportadoComentario
	for _, c := range comentarios {
		if c.ParentID != "" {
			continue
		}
		i := api.ImportadoComentario{ID: c.ID, Text: c.Body, Quote: c.AnchorText(), Resolved: c.Resolved}
		if marca := c.AnchorMark(); ancla.EsMarca(marca) {
			i.ID, i.Anchored = marca, true
		} else if celda, ok := c.AnclaCelda(); ok {
			i.Cell = &api.ImportadoCelda{Hoja: celda.Hoja, Fila: celda.Fila, Col: celda.Col, Text: celda.Text}
		}
		ids[c.ID] = i.ID
		out = append(out, i)
	}
	for _, c := range comentarios {
		if padre := ids[c.ParentID]; c.ParentID != "" {
			out = append(out, api.ImportadoComentario{ID: c.ID, ParentID: cmp.Or(padre, c.ParentID), Text: c.Body, Resolved: c.Resolved})
		}
	}
	return out
}
