// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"html"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// ParaLaCuenta es una nota guardada sin cuenta (NewLocal) como se puede crear en la de Sytue:
// lo contrario de sinLaSuite. Pasa por la misma lectura y el mismo saneado que un volcado, así
// que lo que aquí pasa allí también, y además:
//
//   - una nota de IMAGEN con la imagen dentro (N-06), que en la cuenta tendría que estar en
//     Drive, va como nota de texto con esa imagen en el cuerpo; si solo tiene la dirección de
//     la que se bajaría, con un enlace a ella;
//   - los enlaces a ficheros de este equipo y a otras notas de aquí se quedan en su texto: en
//     otro sitio no abren nada (los quita el saneado);
//   - una nota que solo era un enlace a otra cosa de aquí (otra nota, un evento) va como texto,
//     con el nombre de aquello; los enlaces a cosas de aquí, el grupo y los controles de una
//     tarea repetida, que nombran algo por un identificador que allí no existe, se quitan.
//
// marca es la de la nota en la cuenta ([api.NoteInput.ConClientID]): con la misma, reintentar
// no la repite.
func ParaLaCuenta(n api.Note, marca string) (api.NoteInput, error) {
	if n.ContentCipher != "" {
		return api.NoteInput{}, model.ErrEncryptedMigrationRequired
	}
	var m model.Note
	if err := recodificar(n, &m); err != nil {
		return api.NoteInput{}, err
	}
	if _, enlaza := model.LinkKindFor(m.Kind); enlaza {
		m = enlaceEnElCuerpo(m)
	}
	m.Links = nil
	if m.Kind == model.KindImage {
		m = imagenEnElCuerpo(m)
	}
	m.Data = sinControlesDeTarea(m.Data)
	in := m.AImportar()
	in.CipherVersion, in.ContentCipher = 0, ""
	if err := in.Normalize(false); err != nil {
		return api.NoteInput{}, err
	}
	in.Visibility = ""
	var out api.NoteInput
	if err := recodificar(in, &out); err != nil {
		return api.NoteInput{}, err
	}
	return out.ConClientID(marca), nil
}

// imagenEnElCuerpo es una nota de imagen como nota de texto: sus imágenes, en el cuerpo, por
// el nombre de su adjunto; sin ninguna, el enlace a la dirección de la que venía.
func imagenEnElCuerpo(m model.Note) model.Note {
	var datos struct {
		URL         string `json:"url"`
		Attachments []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"attachments"`
	}
	_ = json.Unmarshal(m.Data, &datos)
	var cuerpo strings.Builder
	for _, a := range datos.Attachments {
		cuerpo.WriteString(`<p><img src="adjunto:` + html.EscapeString(a.ID) + `" alt="` + html.EscapeString(a.Name) + `"></p>`)
	}
	if cuerpo.Len() == 0 && datos.URL != "" {
		u := html.EscapeString(datos.URL)
		cuerpo.WriteString(`<p><a href="` + u + `">` + u + `</a></p>`)
	}
	m.Kind = model.KindText
	m.Content = cuerpo.String() + m.Content
	m.Data = sinCampos(m.Data, "url")
	return m
}

// enlaceEnElCuerpo es una nota que era un enlace como nota de texto: el nombre de lo que
// enlazaba, en el cuerpo si no es ya su título.
func enlaceEnElCuerpo(m model.Note) model.Note {
	var cuerpo strings.Builder
	for _, l := range m.Links {
		if n := strings.TrimSpace(l.Label); n != "" && n != strings.TrimSpace(m.Title) {
			cuerpo.WriteString("<p>" + html.EscapeString(n) + "</p>")
		}
	}
	m.Kind, m.Data = model.KindText, nil
	m.Content += cuerpo.String()
	return m
}

func sinControlesDeTarea(data json.RawMessage) json.RawMessage {
	return sinCampos(data, "repeated_into", "carried_from", "carry_count")
}

// sinCampos es el objeto data sin esos campos. Lo que no es un objeto se queda como está.
func sinCampos(data json.RawMessage, campos ...string) json.RawMessage {
	var m map[string]json.RawMessage
	if json.Unmarshal(data, &m) != nil || m == nil {
		return data
	}
	for _, c := range campos {
		delete(m, c)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return data
	}
	return raw
}
