// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// AnclaDibujo es el ancla de un comentario sobre un dibujo de Docus (`editor/dibujo.ts`): a
// una forma, por su id —no cambia al moverla—, o a un punto del lienzo. Text es lo que se
// enseña citado: el nombre de la forma, o las coordenadas. Es la forma que valida
// `ancla.Validar` en el servicio.
type AnclaDibujo struct {
	Dibujo string   `json:"dibujo"`
	Nodo   string   `json:"nodo,omitempty"`
	X      *float64 `json:"x,omitempty"`
	Y      *float64 `json:"y,omitempty"`
	Text   string   `json:"text,omitempty"`
}

// AnclaDeForma señala la forma `nodo` del dibujo, citada por su nombre.
func AnclaDeForma(dibujo, nodo, nombre string) AnclaDibujo {
	if r := []rune(nombre); len(r) > maxTextoAncla {
		nombre = string(r[:maxTextoAncla])
	}
	return AnclaDibujo{Dibujo: dibujo, Nodo: nodo, Text: nombre}
}

// AnclaDePunto señala un punto del lienzo del dibujo, a una décima.
func AnclaDePunto(dibujo string, x, y float64) AnclaDibujo {
	decima := func(v float64) float64 { return math.Floor(v*10+0.5) / 10 }
	x, y = decima(x), decima(y)
	cifra := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return AnclaDibujo{Dibujo: dibujo, X: &x, Y: &y, Text: cifra(x) + ", " + cifra(y)}
}

// AnclaDibujo es el ancla de dibujo del comentario (`leerAnclaDibujo` de la web), o false si
// no lo es o está mal formada.
func (c DocComment) AnclaDibujo() (AnclaDibujo, bool) {
	var o struct {
		Dibujo, Nodo, X, Y, Text any
	}
	if len(c.Anchor) == 0 || json.Unmarshal(c.Anchor, &o) != nil {
		return AnclaDibujo{}, false
	}
	d, ok := o.Dibujo.(string)
	if !ok || !reIDEje.MatchString(d) {
		return AnclaDibujo{}, false
	}
	a := AnclaDibujo{Dibujo: d}
	if n, ok := o.Nodo.(string); ok && reIDEje.MatchString(n) {
		a.Nodo = n
	}
	x, conX := o.X.(float64)
	if y, conY := o.Y.(float64); conX && conY {
		a.X, a.Y = &x, &y
	}
	a.Text, _ = o.Text.(string)
	return a, true
}

// DocsDibujos es lo que cumple además el almacén privado que guarda comentarios de dibujos.
// Va aparte de [DocsData] para que quien no los tenga siga cumpliéndola.
type DocsDibujos interface {
	CreateDrawingDocumentComment(ctx context.Context, id, cuerpo string, a AnclaDibujo) (DocComment, error)
}

// GuardaComentariosDeDibujos dice si CreateDrawingComment puede funcionar con este cliente: con
// el servicio, siempre; con un almacén privado, si cumple [DocsDibujos].
func (d *Docs) GuardaComentariosDeDibujos() bool {
	if d == nil {
		return false
	}
	if d.private != nil {
		_, ok := d.private.(DocsDibujos)
		return ok
	}
	return !d.privateMode && d.c != nil
}

// CreateDrawingComment abre un hilo anclado a un dibujo del documento ([AnclaDibujo]).
func (d *Docs) CreateDrawingComment(ctx context.Context, id, cuerpo string, a AnclaDibujo) (DocComment, error) {
	cuerpo = strings.TrimSpace(cuerpo)
	if cuerpo == "" {
		return DocComment{}, ErrComentarioVacio
	}
	if !d.GuardaComentariosDeDibujos() {
		return DocComment{}, ErrPrivateDataOnly
	}
	if privada, es := d.private.(DocsDibujos); es {
		return privada.CreateDrawingDocumentComment(ctx, id, cuerpo, a)
	}
	out, err := PostJSON[struct {
		Comment DocComment `json:"comment"`
	}](ctx, d.c, "/documents/"+url.PathEscape(id)+"/comments", map[string]any{"body": cuerpo, "anchor": a})
	return out.Comment, err
}
