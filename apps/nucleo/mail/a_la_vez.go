// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// DOS DISPOSITIVOS QUE CAMBIAN LO MISMO A LA VEZ.
//
// La bóveda no compara versiones al publicar: si el teléfono marca un mensaje como leído
// mientras el ordenador lo mueve, el mensaje queda con dos cabezas. Con una sola así, `list`
// daba ErrConflict y el buzón ENTERO dejaba de abrirse, en los dos dispositivos y también
// al instalar la app otra vez, sin que hubiera nada que la persona pudiera resolver.
//
// Aquí se unen esos cambios contra la versión de la que salieron los dos: lo que tocó solo
// uno se queda, y las marcas y etiquetas que puso o quitó cada uno se suman. Si los dos
// tocaron lo mismo de dos maneras se elige siempre igual, por el orden de las referencias y
// no por ningún reloj. Un borrador escrito en los dos sitios no se elige: el segundo texto
// queda en un borrador aparte.
//
// Se une solo lo que la persona edita. El recibo de la importación, los archivos de origen y
// los envíos siguen siendo un conflicto si difieren: de un envío responde el relé, y elegir
// aquí podría mandarlo dos veces.

// deLaPersona son los tipos que se unen aunque difieran.
var deLaPersona = []string{"mailbox", "message", "mime", "label", "signature", "templates", "filter", "vacation", "routing"}

// union es lo que queda de varias cabezas: un contenido nuevo, el de una de ellas o, sin
// nada, el de la primera porque todas son la misma.
type union struct {
	payload []byte
	elegida *storage.ObjectVersion
}

// unirCambios une lo que dos dispositivos cambiaron a la vez y devuelve el catálogo como
// queda. Sin cabezas dobles no lee ni escribe nada.
func (r *Repository) unirCambios(ctx context.Context, s storage.AtomicCatalogSnapshot) (storage.AtomicCatalogSnapshot, error) {
	dobles := conVariasCabezas(s, deLaPersona)
	if len(dobles) == 0 || !r.puedePublicar(s.Binding.Target) {
		return s, nil
	}
	unidas := 0
	for _, versions := range dobles {
		// Un commit admite maxPadres padres: el resto, en la próxima.
		versions = versions[:min(len(versions), maxPadres)]
		queda, err := r.unionDe(ctx, s, versions)
		if ilegible(ctx, err) {
			continue // alguna no se deja leer: no se une a ciegas, y sigue como estaba
		}
		if err != nil {
			return s, err
		}
		err = r.unirCabezas(ctx, s.Binding.Target, versions, queda)
		clear(queda.payload)
		if err != nil {
			return s, err
		}
		unidas++
	}
	if unidas == 0 {
		return s, nil
	}
	return r.cargar(ctx)
}

// conVariasCabezas son las cabezas de cada objeto de esos tipos que tiene más de una; las
// carpetas primero, que de ellas depende dónde queda un mensaje. Las cabezas del catálogo
// van por objeto y evento (storage.HeadsOf): las de un objeto están seguidas.
func conVariasCabezas(s storage.AtomicCatalogSnapshot, tipos []string) [][]storage.ObjectVersion {
	var carpetas, resto [][]storage.ObjectVersion
	for i := 0; i < len(s.Heads); {
		j := i + 1
		for j < len(s.Heads) && s.Heads[j].ObjectID == s.Heads[i].ObjectID {
			j++
		}
		if j > i+1 {
			if h, err := decodeHeader(s.Heads[i]); err == nil && slices.Contains(tipos, h.Type) {
				if h.Type == "mailbox" {
					carpetas = append(carpetas, s.Heads[i:j:j])
				} else {
					resto = append(resto, s.Heads[i:j:j])
				}
			}
		}
		i = j
	}
	return append(carpetas, resto...)
}

func (r *Repository) unionDe(ctx context.Context, s storage.AtomicCatalogSnapshot, versions []storage.ObjectVersion) (union, error) {
	h, err := decodeHeader(versions[0])
	if err != nil {
		return union{}, err
	}
	if h.Type == "mime" {
		// Cada mensaje señala su MIME por la referencia exacta, y las dos siguen en la
		// historia: cuál quede de cabeza no cambia nada.
		return union{elegida: &versions[0]}, nil
	}
	lados := make([][]byte, 0, len(versions))
	defer func() { borrarTodos(lados) }()
	for _, version := range versions {
		lado, err := r.readDocument(ctx, version)
		if err != nil {
			return union{}, err
		}
		lados = append(lados, lado)
	}
	if !slices.ContainsFunc(lados[1:], func(lado []byte) bool { return !bytes.Equal(lado, lados[0]) }) {
		return union{}, nil // el mismo cambio en los dos: vale el de cualquiera
	}
	base, err := r.deDondeSalen(ctx, s, versions)
	if err != nil {
		return union{}, err
	}
	defer clear(base)
	switch h.Type {
	case "message":
		return r.unirMensaje(ctx, s, h.ID, versions, base, lados)
	case "mailbox", "label":
		payload, err := unirCampos(base, lados, nil)
		return union{payload: payload}, err
	case "templates":
		return unirPlantillas(base, lados)
	default:
		// La firma, una regla o el aviso de vacaciones se leen enteros: mezclar medio de cada
		// uno daría algo que no escribió nadie.
		return union{elegida: &versions[elCambiado(base, lados)]}, nil
	}
}

func borrarTodos(documentos [][]byte) {
	for _, documento := range documentos {
		clear(documento)
	}
}

// elCambiado es el primero que no es lo que había.
func elCambiado(base []byte, lados [][]byte) int {
	return max(0, slices.IndexFunc(lados, func(lado []byte) bool { return !bytes.Equal(lado, base) }))
}

// deDondeSalen es el contenido de la última versión que tenían en común; nil si no la hay o
// si su contenido ya no está.
func (r *Repository) deDondeSalen(ctx context.Context, s storage.AtomicCatalogSnapshot, versions []storage.ObjectVersion) ([]byte, error) {
	object := versions[0].ObjectID
	var ninguna []byte
	var historia []storage.ObjectVersion
	padres := map[storage.Reference][]storage.Reference{}
	for _, version := range s.History {
		if version.ObjectID == object {
			historia = append(historia, version)
			padres[version.Reference] = version.Commit.Parents
		}
	}
	comunes := map[storage.Reference]int{}
	for _, version := range versions {
		vistos := map[storage.Reference]bool{}
		for pendientes := slices.Clone(version.Commit.Parents); len(pendientes) > 0; {
			ref := pendientes[len(pendientes)-1]
			pendientes = pendientes[:len(pendientes)-1]
			if !vistos[ref] {
				vistos[ref] = true
				comunes[ref]++
				pendientes = append(pendientes, padres[ref]...)
			}
		}
	}
	// La historia va de padres a hijos: la última en común es la más cercana a todas.
	for _, version := range slices.Backward(historia) {
		if comunes[version.Reference] != len(versions) {
			continue
		}
		base, err := r.readDocument(ctx, version)
		if err != nil && sinContenido(s, object)[version.Reference] {
			return nil, ctx.Err() // se borró, y cada almacén lo dice a su manera
		}
		return base, soloSiNoEsElDocumento(err)
	}
	return ninguna, nil
}

// unirCampos une varias versiones de un objeto JSON campo a campo: el que cambió uno solo
// queda como lo dejó, y del que cambiaron varios se queda el del primero, salvo que
// especiales diga cómo se unen.
func unirCampos(base []byte, lados [][]byte, especiales map[string]func(base json.RawMessage, lados []json.RawMessage) (json.RawMessage, error)) ([]byte, error) {
	antes, err := camposDe(base)
	if err != nil {
		return nil, err
	}
	nombres := map[string]bool{}
	for nombre := range antes {
		nombres[nombre] = true
	}
	valores := make([]map[string]json.RawMessage, len(lados))
	for i, lado := range lados {
		if valores[i], err = camposDe(lado); err != nil {
			return nil, err
		}
		for nombre := range valores[i] {
			nombres[nombre] = true
		}
	}
	out := map[string]json.RawMessage{}
	for nombre := range nombres {
		var cambios []json.RawMessage
		for _, lado := range valores {
			if !bytes.Equal(lado[nombre], antes[nombre]) {
				cambios = append(cambios, lado[nombre])
			}
		}
		valor := antes[nombre]
		if len(cambios) > 0 {
			valor = cambios[0]
		}
		if especial := especiales[nombre]; especial != nil && len(cambios) > 1 {
			if valor, err = especial(antes[nombre], cambios); err != nil {
				return nil, err
			}
		}
		if valor != nil {
			out[nombre] = valor
		}
	}
	return json.Marshal(out)
}

// camposDe son los campos de un objeto JSON, cada valor escrito como lo escribe
// json.Marshal, para poder compararlos. Los números se quedan con todas sus cifras.
func camposDe(raw []byte) (map[string]json.RawMessage, error) {
	campos := map[string]json.RawMessage{}
	if raw == nil {
		return campos, nil
	}
	if json.Unmarshal(raw, &campos) != nil {
		return nil, ErrRecord
	}
	for nombre, valor := range campos {
		igual, err := json.Marshal(valor)
		if err != nil {
			return nil, ErrRecord
		}
		campos[nombre] = igual
	}
	return campos, nil
}

// unirMensaje une el sitio, las marcas y las etiquetas de un mensaje. Un borrador que se
// escribió en dos sitios deja aquí uno de los dos textos y el otro en un borrador aparte.
func (r *Repository) unirMensaje(ctx context.Context, s storage.AtomicCatalogSnapshot, id string, versions []storage.ObjectVersion, base []byte, lados [][]byte) (union, error) {
	documentos := make([]MessageDocument, len(lados))
	sobres := make([][]byte, len(lados))
	defer func() { borrarTodos(sobres) }()
	for i, lado := range lados {
		_, documento, err := decodeMessage(lado, id)
		sobres[i] = documento.Envelope
		if err != nil {
			return union{}, err
		}
		documentos[i] = documento
	}
	var antes MessageDocument
	if base != nil {
		var err error
		_, antes, err = decodeMessage(base, id)
		defer clear(antes.Envelope)
		if err != nil {
			return union{}, err
		}
	}
	queda := max(0, slices.IndexFunc(documentos, func(d MessageDocument) bool { return d.MIME != antes.MIME }))
	for i := range documentos {
		if documentos[i].MIME == documentos[queda].MIME || documentos[i].MIME == antes.MIME {
			continue
		}
		if err := r.apartarTexto(ctx, s, id, versions[i], documentos[queda].MIME, documentos[i]); err != nil {
			return union{}, err
		}
		// De un texto que se aparta solo cuentan aquí su sitio y sus marcas: el asunto o el
		// tamaño son del otro MIME.
		solo, err := soloSitioYMarcas(sobres[queda], sobres[i])
		if err != nil {
			return union{}, err
		}
		clear(sobres[i])
		sobres[i] = solo
	}
	carpetas, err := r.pesoDeCarpetas(ctx, s)
	if err != nil {
		return union{}, err
	}
	sobre, err := unirCampos(antes.Envelope, sobres, map[string]func(json.RawMessage, []json.RawMessage) (json.RawMessage, error){
		"keywords":   unirMarcas,
		"mailbox_id": carpetas.elegir,
	})
	if err != nil {
		return union{}, err
	}
	// Sin Operation: quien repita una escritura suya la reconoce por ella, y esto no es
	// ninguna de las dos.
	payload, err := json.Marshal(MessageDocument{Kind: messageKind, Envelope: sobre, MIME: documentos[queda].MIME})
	clear(sobre)
	if err != nil {
		return union{}, err
	}
	if _, documento, err := decodeMessage(payload, id); err != nil {
		clear(documento.Envelope)
		return union{}, err
	}
	return union{payload: payload}, nil
}

func soloSitioYMarcas(sobre, de []byte) ([]byte, error) {
	campos, err := camposDe(sobre)
	if err != nil {
		return nil, err
	}
	suyos, err := camposDe(de)
	if err != nil {
		return nil, err
	}
	for _, nombre := range []string{"mailbox_id", "keywords"} {
		delete(campos, nombre)
		if suyos[nombre] != nil {
			campos[nombre] = suyos[nombre]
		}
	}
	return json.Marshal(campos)
}

// unirMarcas suma lo que puso cada uno y quita lo que quitó cada uno.
func unirMarcas(base json.RawMessage, lados []json.RawMessage) (json.RawMessage, error) {
	lista := func(raw json.RawMessage) ([]string, error) {
		var marcas []string
		if raw != nil && json.Unmarshal(raw, &marcas) != nil {
			return nil, ErrRecord
		}
		return marcas, nil
	}
	tiene := func(marcas []string, marca string) bool {
		return slices.ContainsFunc(marcas, func(otra string) bool { return strings.EqualFold(otra, marca) })
	}
	antes, err := lista(base)
	if err != nil {
		return nil, err
	}
	quedan := slices.Clone(antes)
	for _, raw := range lados {
		lado, err := lista(raw)
		if err != nil {
			return nil, err
		}
		quedan = slices.DeleteFunc(quedan, func(marca string) bool { return tiene(antes, marca) && !tiene(lado, marca) })
		for _, marca := range lado {
			if !tiene(antes, marca) && !tiene(quedan, marca) {
				quedan = append(quedan, marca)
			}
		}
	}
	return json.Marshal(quedan)
}

// pesos ordena las carpetas para cuando dos dispositivos llevan el mismo mensaje a dos
// sitios: gana la que menos arriesga perderlo.
type pesos map[string]int

func (r *Repository) pesoDeCarpetas(ctx context.Context, s storage.AtomicCatalogSnapshot) (pesos, error) {
	out := pesos{}
	_, err := r.recorrer(ctx, s, "mailbox", func(id string, raw []byte) error {
		var carpeta api.Mailbox
		if err := propio(raw, id, &carpeta); err != nil {
			return err
		}
		switch carpeta.Role {
		case "trash":
			out[id] = 1
		case "junk":
			out[id] = 2
		default:
			out[id] = 3
		}
		return nil
	})
	return out, err
}

// elegir: una carpeta cualquiera antes que spam, spam antes que la papelera, y la papelera
// antes que una carpeta que ya no está. Entre iguales, la del primero.
func (p pesos) elegir(_ json.RawMessage, lados []json.RawMessage) (json.RawMessage, error) {
	mejor, peso := lados[0], -1
	for _, lado := range lados {
		var id string
		if json.Unmarshal(lado, &id) != nil {
			return nil, ErrRecord
		}
		if p[id] > peso {
			mejor, peso = lado, p[id]
		}
	}
	return mejor, nil
}

// apartarTexto guarda en un mensaje nuevo el texto que no se queda en el suyo. El
// identificador sale de la cabeza que lo tenía: dos dispositivos que lo aparten a la vez
// guardan el mismo.
func (r *Repository) apartarTexto(ctx context.Context, s storage.AtomicCatalogSnapshot, id string, version storage.ObjectVersion, otro storage.Reference, documento MessageDocument) error {
	uno, err := r.readMIMEVersion(s, otro, id)
	if err != nil {
		return err
	}
	suyo, err := r.readMIMEVersion(s, documento.MIME, id)
	if err != nil {
		return err
	}
	// El mismo correo recogido por dos dispositivos a la vez: dos ficheros con lo mismo.
	if igual, err := r.mismosFicheros(ctx, []storage.ObjectVersion{uno, suyo}); err != nil || igual {
		return err
	}
	raw, err := r.readDocument(ctx, suyo)
	if err != nil {
		return err
	}
	defer clear(raw)
	copia := "copia_" + digest([]byte(version.Reference.RoomID+"\x00"+version.Reference.EventID))
	campos, err := camposDe(documento.Envelope)
	if err != nil {
		return err
	}
	nombre, _ := json.Marshal(copia)
	if propio, _ := json.Marshal(id); bytes.Equal(campos["thread_id"], propio) {
		campos["thread_id"] = nombre
	}
	campos["id"] = nombre
	sobre, err := json.Marshal(campos)
	if err != nil {
		return err
	}
	defer clear(sobre)
	var mensaje ingestMessage
	if json.Unmarshal(sobre, &mensaje) != nil {
		return ErrRecord
	}
	operacion, err := r.recogidaDe(ctx, copia)
	if err != nil {
		return err
	}
	if len(heads(s, objectID("message", copia))) > 0 {
		return r.olvidarRecogida(ctx, operacion) // ya lo apartó otro, y quizá ya lo eliminaron
	}
	return r.storeMessage(ctx, s, operacion, mensaje, sobre, bytes.NewReader(raw), int64(len(raw)))
}

// recogidaDe es la operación con la que este dispositivo guarda ese mensaje: la que dejó a
// medias, si la hay, o una nueva. No puede salir del mensaje, porque el fichero no se cifra
// igual dos veces: con la misma en dos dispositivos, el segundo no podría terminar la suya.
func (r *Repository) recogidaDe(ctx context.Context, id string) (string, error) {
	filas, err := r.cfg.Journal.List(r.receiptOwner(), ingestNamespace)
	if err != nil {
		return "", err
	}
	operacion := ""
	for _, fila := range filas {
		var work ingestIntent
		if json.Unmarshal(fila.Value, &work) == nil && work.ID == id {
			operacion = work.Operation
		}
		clear(work.Envelope)
		clear(fila.Value)
	}
	if operacion == "" {
		operacion = uuid.NewString()
	}
	return operacion, ctx.Err()
}

// unirPlantillas une la lista por plantilla: lo que añadió, cambió o quitó cada uno. La que
// cambiaron los dos se queda como la dejó el último en guardarla.
func unirPlantillas(base []byte, lados [][]byte) (union, error) {
	lista := func(raw []byte) ([]ReplyTemplate, error) {
		var plantillas []ReplyTemplate
		if raw != nil && json.Unmarshal(raw, &plantillas) != nil {
			return nil, ErrRecord
		}
		return plantillas, nil
	}
	de := func(plantillas []ReplyTemplate, id string) int {
		return slices.IndexFunc(plantillas, func(p ReplyTemplate) bool { return p.ID == id })
	}
	antes, err := lista(base)
	if err != nil {
		return union{}, err
	}
	quedan := slices.Clone(antes)
	for _, raw := range lados {
		lado, err := lista(raw)
		if err != nil {
			return union{}, err
		}
		quedan = slices.DeleteFunc(quedan, func(p ReplyTemplate) bool {
			i := de(antes, p.ID)
			return i >= 0 && antes[i] == p && de(lado, p.ID) < 0
		})
		for _, plantilla := range lado {
			if i := de(antes, plantilla.ID); i >= 0 && antes[i] == plantilla {
				continue
			}
			if i := de(quedan, plantilla.ID); i < 0 {
				quedan = append(quedan, plantilla)
			} else if plantilla.UpdatedAt.After(quedan[i].UpdatedAt) {
				quedan[i] = plantilla
			}
		}
	}
	// Las que ya estaban van primero: si juntas no caben, sobra lo último que se añadió.
	quedan = quedan[:min(len(quedan), TemplatesMax)]
	nombresDistintos(quedan)
	payload, err := plantillasOrdenadas(quedan)
	return union{payload: payload}, err
}

// nombresDistintos numera las plantillas que se llaman igual: el nombre es único.
func nombresDistintos(plantillas []ReplyTemplate) {
	usados := map[string]bool{}
	for i := range plantillas {
		nombre := plantillas[i].Name
		for n := 2; usados[strings.ToLower(plantillas[i].Name)]; n++ {
			sufijo := " (" + strconv.Itoa(n) + ")"
			corto := []rune(nombre)
			corto = corto[:min(len(corto), TemplateNameMax-len(sufijo))]
			plantillas[i].Name = strings.TrimSpace(string(corto)) + sufijo
		}
		usados[strings.ToLower(plantillas[i].Name)] = true
	}
}

// carpetasVivas son las carpetas que hay y cuál es la Entrada.
type carpetasVivas struct {
	hay     map[string]bool
	entrada string
}

func (r *Repository) carpetasVivas(ctx context.Context, s storage.AtomicCatalogSnapshot) (carpetasVivas, error) {
	out := carpetasVivas{hay: map[string]bool{}}
	_, err := r.recorrer(ctx, s, "mailbox", func(id string, raw []byte) error {
		var carpeta api.Mailbox
		if err := propio(raw, id, &carpeta); err != nil {
			return err
		}
		out.hay[id] = true
		if carpeta.Role == "inbox" {
			out.entrada = id
		}
		return nil
	})
	return out, err
}

// donde está un mensaje. Una carpeta se elimina vacía, pero otro dispositivo pudo meterle
// algo a la vez: sin carpeta no se veía en ningún sitio, así que sale en la Entrada.
func (c carpetasVivas) donde(id string) string {
	if c.hay[id] || c.entrada == "" {
		return id
	}
	return c.entrada
}
