// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// DUPLICAR UN CUADERNO con sus notas: su forma, sus grupos, sus etiquetas y sus datos. No va
// por exportar e importar porque la importación deja las notas sueltas, sin su árbol, y porque
// de un cuaderno cifrado no admite el fichero.
//
// La copia es SIEMPRE solo mía, aunque el original esté publicado o sea de la organización:
// duplicar no es volver a compartir. De un cuaderno cifrado se copia el criptograma tal cual,
// con los mismos parámetros, así que la copia se abre con la misma clave y nada pasa en claro
// por aquí ni por el servicio; si alguna nota está aún sin cifrar, no se copia.
//
// Espejo de `client/duplicar.ts`.

// plazoDuplicar es el de la copia entera: son una petición o más por nota, y no una.
const plazoDuplicar = 10 * time.Minute

// errSinCifrar es un cuaderno cifrado con notas que aún no lo están: hay que abrirlo antes con
// su clave.
var errSinCifrar = errors.New("notes: el cuaderno tiene notas sin cifrar")

// datosDelOriginal son los que pone el servicio y no se copian: de quién salió una repetición,
// los traslados.
var datosDelOriginal = []string{"client_id", "repeated_into", "carried_from", "carry_count"}

// sinDatosDelOriginal es `data` para la copia de una nota.
func sinDatosDelOriginal(datos json.RawMessage) (json.RawMessage, error) {
	m := map[string]json.RawMessage{}
	if len(datos) > 0 {
		if err := json.Unmarshal(datos, &m); err != nil {
			return nil, err
		}
	}
	if m == nil { // `data` era `null`
		m = map[string]json.RawMessage{}
	}
	for _, k := range datosDelOriginal {
		delete(m, k)
	}
	return api.CodificarDatosNotas(m)
}

// copiaDe es la entrada con la que se crea la copia de `n` en el cuaderno nuevo.
func copiaDe(n api.Note, nb api.Notebook, grupo *string) (api.NoteInput, error) {
	datos, err := sinDatosDelOriginal(n.Data)
	if err != nil {
		return api.NoteInput{}, err
	}
	in := api.NoteInput{
		Kind: n.Kind, Title: n.Title, Content: n.Content, Data: datos,
		X: &n.X, Y: &n.Y, Col: &n.Col, Position: &n.Position, GroupID: grupo,
		Collapsed: &n.Collapsed, Checked: &n.Checked, Pinned: &n.Pinned, Links: n.Links,
	}
	if n.Width > 0 {
		in.Width = &n.Width
	}
	if n.CancelledAt != nil {
		in.Cancelled = new(true)
	}
	if nb.Encrypted {
		in.Data = api.DatosPublicosNotas(datos)
		in.ContentCipher, in.CipherVersion, in.ExpectedCrypto = n.ContentCipher, 2, nb.Crypto
	}
	return in.ConClientID(nuevoClientID()), nil
}

// copiarUna crea la copia de una nota, con sus etiquetas. Da su ID, o nada si no se ha creado.
func copiarUna(ctx context.Context, svc *api.Notes, n api.Note, nb api.Notebook, destino string, grupo *string) (string, error) {
	in, err := copiaDe(n, nb, grupo)
	if err != nil {
		return "", err
	}
	creada, err := svc.CreateNote(ctx, destino, in)
	if err != nil {
		return "", err
	}
	for _, s := range n.States {
		err = errors.Join(err, svc.SetNoteState(ctx, creada.ID, s.TagID, s.StateID))
	}
	return creada.ID, err
}

// tieneAlgoEnClaro es una nota sin criptograma, o con él y restos de antes de cifrar: título,
// texto, datos o enlaces.
func tieneAlgoEnClaro(n api.Note) bool {
	datos, err := api.DatosPrivadosNotas(n.Data)
	return n.ContentCipher == "" || n.Title != "" || n.Content != "" || len(n.Links) > 0 || len(datos) > 0 || err != nil
}

// copiarCuaderno crea la copia de `nb` con ese título y ese padre, y dice cuántas notas no se
// han podido copiar. Fuera del hilo de la interfaz.
func copiarCuaderno(ctx context.Context, svc *api.Notes, nb api.Notebook, titulo string, padre *string) (api.Notebook, int, error) {
	notas, err := svc.ListNotes(ctx, nb.ID)
	if err != nil {
		return api.Notebook{}, 0, err
	}
	if nb.Encrypted && slices.ContainsFunc(notas, tieneAlgoEnClaro) {
		return api.Notebook{}, 0, errSinCifrar
	}
	in := nb.Input()
	in.ExpectedUpdatedAt, in.Title, in.ParentID, in.RoomID = nil, titulo, padre, ""
	// «Privado» además no entra en la búsqueda: si el original no entraba, su copia tampoco.
	if in.Visibility != "private" {
		in.Visibility = "personal"
	}
	if !nb.Encrypted {
		in.Crypto = nil
	}
	copia, err := svc.CreateNotebook(ctx, in)
	if err != nil {
		return api.Notebook{}, 0, err
	}
	// Por niveles: una nota se crea cuando ya existe la copia de la que la agrupa.
	var mu sync.Mutex
	nueva, ids := map[string]string{}, map[string]bool{}
	for _, n := range notas {
		ids[n.ID] = true
	}
	quedan, fallidas := notas, 0
	for len(quedan) > 0 {
		var tanda, resto []api.Note
		for _, n := range quedan {
			if n.GroupID == nil || !ids[*n.GroupID] || nueva[*n.GroupID] != "" {
				tanda = append(tanda, n)
			} else {
				resto = append(resto, n)
			}
		}
		if len(tanda) == 0 {
			// La que agrupa a estas no se pudo copiar: entran sueltas.
			tanda, resto = resto, nil
		}
		_, mal := ui.EnTandas(tanda, func(n api.Note) error {
			var grupo *string
			if n.GroupID != nil {
				mu.Lock()
				if g := nueva[*n.GroupID]; g != "" {
					grupo = &g
				}
				mu.Unlock()
			}
			id, err := copiarUna(ctx, svc, n, nb, copia.ID, grupo)
			mu.Lock()
			nueva[n.ID] = id
			mu.Unlock()
			return err
		}, ui.EnParalelo)
		fallidas += len(mal)
		quedan = resto
	}
	return copia, fallidas, nil
}

// puedeDuplicarCuaderno: con red y uno que existe. De un día del diario no, que hay uno por
// fecha.
func (p *Pantalla) puedeDuplicarCuaderno(c Cuaderno) bool {
	return p.svc != nil && p.hayRed() && c.ID != "" && !esProvisional(c.ID) && c.Crudo.DailyDate == ""
}

// duplicarCuaderno es «Duplicar cuaderno»: la copia queda al lado del original —si su padre es
// mío; si no, en la raíz— y se abre.
func (p *Pantalla) duplicarCuaderno(c Cuaderno) {
	if p.duplicando || !p.puedeDuplicarCuaderno(c) {
		return
	}
	p.duplicando = true
	t := p.tr.T
	nombre := c.Titulo
	if nombre == "" {
		nombre = t("notebook.untitled", nil)
	}
	var padre *string
	if slices.ContainsFunc(p.cuadernos, func(x Cuaderno) bool { return x.ID == c.Padre && p.esMio(x.Crudo.OwnerSub) }) {
		padre = &c.Padre
	}
	p.avisos.Notificar(ui.NuevoAviso(ui.AvisoInfo, t("notebook.duplicating", i18n.Vars{"name": nombre}), ""))
	p.iniciar(func() {
		trabajo, _ := p.contextoTrabajo()
		ctx, cancelar := context.WithTimeout(trabajo, plazoDuplicar)
		defer cancelar()
		copia, fallidas, err := copiarCuaderno(ctx, p.svc, c.Crudo, t("notebook.copyOf", i18n.Vars{"name": nombre}), padre)
		if err == nil {
			p.cargarCuadernos()
		}
		p.enHilo(func() {
			p.duplicando = false
			switch {
			case errors.Is(err, errSinCifrar):
				p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, t("notebook.duplicateLocked", nil), ""))
				return
			case err != nil:
				p.fallo("notebook.duplicateFailed", err)
				return
			case fallidas > 0:
				p.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, t("notebook.duplicatedPartly", i18n.Vars{"count": fallidas}), ""))
			default:
				p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, t("notebook.duplicated", nil), ""))
			}
			// La copia lleva la misma contraseña: si el original está abierto, sale abierta.
			if params, ok := api.CryptoDe(copia.Crypto); ok && p.clave != nil && p.activo.ID == c.ID && bytes.Equal(copia.Crypto, p.activo.Crudo.Crypto) {
				p.recien.Store(&claveRecien{sal: params.Salt, clave: bytes.Clone(p.clave)})
			}
			p.abrirCuaderno(DeCuaderno(copia))
		})
	})
}
