// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// REIMPORTAR UN CUADERNO CIFRADO (.onex / HTML nativo) EN EL CLIENTE.
//
// Paridad web: `apps/frontend/apps/notes/src/client/importarCifrado.ts`.
// El servicio rechaza cualquier volcado cifrado para que ni la contraseña ni el
// descifrado salgan nunca del dispositivo. Aquí se valida el sobre con las mismas
// reglas de transferencia (`model.LeerImportable` -> `LeerNativoTransferencia`),
// se pide la contraseña, se descifra en memoria para la vista previa saneada y,
// al confirmar, se crea un cuaderno cifrado NUEVO con sal y clave nuevas y se
// resella cada nota con un IV aleatorio antes de subirla a `/encrypted-notes`.

type volcadoCifrado struct {
	nb      model.Notebook
	entrada model.NotebookInput
	crypto  api.NotesCrypto
	notas   []model.Note
}

type notaCifradaDescifrada struct {
	origen model.Note
	claro  api.NotaEnClaro
}

type preparadoCifrado struct {
	vc          volcadoCifrado
	notas       []notaCifradaDescifrada
	descartadas int
}

// leerVolcadoCifradoLocal detecta y valida en local un volcado cifrado (`.onex` o
// HTML nativo). Devuelve (vc, true, nil) si es un volcado cifrado limpio listo para
// pedir la contraseña, (_, false, err) si es un volcado cifrado inseguro/legacy que
// nunca debe subirse, y (_, false, nil) si no es cifrado (sigue el camino normal).
func leerVolcadoCifradoLocal(volcado []byte, nombre string) (volcadoCifrado, bool, error) {
	datos := volcado
	if embebido, ok := model.VolcadoDeHTML(volcado); ok {
		datos = embebido
	}
	nb, notas, err := model.LeerImportable(datos, nombre)
	if err != nil {
		if errors.Is(err, model.ErrEncryptedBackupReview) {
			return volcadoCifrado{}, false, err
		}
		return volcadoCifrado{}, false, nil
	}
	if !nb.Encrypted {
		return volcadoCifrado{}, false, nil
	}
	entrada := nb.AImportar()
	if err := entrada.Normalize(); err != nil {
		return volcadoCifrado{}, false, model.ErrEncryptedBackupReview
	}
	cryptoJSON, err := json.Marshal(entrada.Crypto)
	if err != nil {
		return volcadoCifrado{}, false, model.ErrEncryptedBackupReview
	}
	c, ok := api.CryptoDe(cryptoJSON)
	if !ok {
		return volcadoCifrado{}, false, model.ErrEncryptedBackupReview
	}
	return volcadoCifrado{nb: nb, entrada: entrada, crypto: c, notas: notas}, true, nil
}

// descifrarVolcadoCifrado descifra cada nota en local para la vista previa saneada y
// conserva el claro sin recortar para resellado.
func descifrarVolcadoCifrado(vc volcadoCifrado, claveOrigen []byte) (preparadoCifrado, api.VistaPreviaVolcado) {
	prep := preparadoCifrado{vc: vc}
	vp := api.VistaPreviaVolcado{
		Notebook: api.Notebook{
			Title:      vc.entrada.Title,
			Emoji:      vc.entrada.Emoji,
			Color:      vc.entrada.Color,
			Layout:     string(vc.entrada.Layout),
			Visibility: visibilidadImportCifrado(vc.entrada.Visibility),
			Encrypted:  true,
		},
	}
	for _, n := range vc.notas {
		claro, err := api.DesempaquetarNota(claveOrigen, n.ContentCipher)
		if err != nil || claro.LinksJSON != nil {
			prep.descartadas++
			continue
		}
		prep.notas = append(prep.notas, notaCifradaDescifrada{origen: n, claro: claro})
		vp.Notas = append(vp.Notas, api.Note{
			Kind:      string(n.Kind),
			Title:     claro.Title,
			Content:   model.SanitizeHTML(claro.Content),
			Data:      claro.Data,
			X:         n.X,
			Y:         n.Y,
			Col:       n.Col,
			Position:  n.Position,
			Width:     n.Width,
			Collapsed: n.Collapsed,
			Checked:   n.Checked,
			Pinned:    n.Pinned,
			CreatedAt: n.CreatedAt,
			UpdatedAt: n.UpdatedAt,
		})
	}
	vp.Descartadas = prep.descartadas
	return prep, vp
}

func visibilidadImportCifrado(v model.Visibility) string {
	if v == model.VisPrivate {
		return "private"
	}
	return "personal"
}

// importarVolcadoCifrado crea el cuaderno cifrado nuevo con parámetros recién derivados,
// resella cada nota con la clave destino y la sube por el endpoint cifrado.
func importarVolcadoCifrado(
	ctx context.Context,
	svc *api.Notes,
	prep preparadoCifrado,
	claveDestino []byte,
	cryptoDestino api.NotesCrypto,
) (api.Importacion, error) {
	cryptoJSON, err := json.Marshal(cryptoDestino)
	if err != nil {
		return api.Importacion{}, err
	}
	nbIn := api.NotebookInput{
		Title:      prep.vc.entrada.Title,
		Emoji:      prep.vc.entrada.Emoji,
		Color:      prep.vc.entrada.Color,
		Layout:     string(prep.vc.entrada.Layout),
		Visibility: visibilidadImportCifrado(prep.vc.entrada.Visibility),
		Indexable:  new(false),
		Encrypted:  true,
		Crypto:     cryptoJSON,
	}
	creado, err := svc.CreateNotebook(ctx, nbIn)
	if err != nil {
		return api.Importacion{}, err
	}
	importadas, fallidas := 0, 0
	for _, item := range prep.notas {
		cifrado, err := api.EmpaquetarNota(claveDestino, item.claro)
		if err != nil {
			fallidas++
			continue
		}
		o := item.origen
		x, y, col, pos := o.X, o.Y, o.Col, o.Position
		collapsed, checked, pinned := o.Collapsed, o.Checked, o.Pinned
		in := api.NoteInput{
			CipherVersion:  model.EncryptedNoteWriteVersion,
			ExpectedCrypto: cryptoJSON,
			Kind:           string(o.Kind),
			ContentCipher:  cifrado,
			Data:           json.RawMessage(`{}`),
			X:              &x,
			Y:              &y,
			Col:            &col,
			Position:       &pos,
			Collapsed:      &collapsed,
			Checked:        &checked,
			Pinned:         &pinned,
			Indexable:      new(false),
		}
		if o.Width >= 80 && o.Width <= 1200 {
			w := o.Width
			in.Width = &w
		}
		if !o.Checked && o.CancelledAt != nil {
			in.Cancelled = new(true)
		}
		in = in.ConClientID(nuevoClientID())
		if _, err := svc.CreateNote(ctx, creado.ID, in); err != nil {
			fallidas++
			continue
		}
		importadas++
	}
	return api.Importacion{
		Notebook:    creado,
		Importadas:  importadas,
		Descartadas: prep.descartadas + fallidas,
	}, nil
}

// importarCifrado pide la contraseña del volcado, lo descifra en local, deriva una
// clave nueva para el cuaderno destino y enseña la vista previa antes de escribir nada.
func (p *Pantalla) importarCifrado(vc volcadoCifrado) {
	p.dialogoClave(false, func(pass string) (func(bool), error) {
		claveOrigen, err := api.AbrirCifradoNotas(vc.crypto, pass)
		if err != nil {
			return nil, err
		}
		defer clear(claveOrigen)
		nuevoCrypto, claveDestino, err := api.NuevoCifradoNotas(pass)
		if err != nil {
			return nil, err
		}
		prep, vp := descifrarVolcadoCifrado(vc, claveOrigen)
		return func(sigue bool) {
			if !sigue {
				clear(claveDestino)
				return
			}
			p.dialogoImportarCon(vp, func() {
				p.importarAparte(func() { p.confirmarImportacionCifrada(prep, claveDestino, nuevoCrypto) })
			}, func() {
				clear(claveDestino)
				p.dejarImportacion()
			})
		}, nil
	})
}

func (p *Pantalla) confirmarImportacionCifrada(prep preparadoCifrado, claveDestino []byte, cryptoDestino api.NotesCrypto) {
	defer clear(claveDestino)
	trabajo, _ := p.contextoTrabajo()
	ctx, cancelar := context.WithTimeout(trabajo, plazoDuplicar)
	defer cancelar()
	r, err := importarVolcadoCifrado(ctx, p.svc, prep, claveDestino, cryptoDestino)
	if err != nil {
		// Se vuelve por la contraseña: la clave preparada se borra al salir de aquí.
		p.importacionFallida(err, func() { p.importarCifrado(prep.vc) })
		return
	}
	p.enHilo(p.dejarImportacion)
	p.cargarCuadernos()
	recien := &claveRecien{sal: cryptoDestino.Salt, clave: bytes.Clone(claveDestino)}
	p.enHilo(func() {
		p.recien.Store(recien) // su contraseña se acaba de escribir para importarlo
		p.abrirCuaderno(DeCuaderno(r.Notebook))
		if r.Descartadas > 0 {
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, p.tr.T("import.someSkipped",
				i18n.Vars{"count": r.Importadas, "skipped": r.Descartadas}), ""))
			return
		}
		p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, p.tr.T("import.done", i18n.Vars{"count": r.Importadas}), ""))
	})
}
