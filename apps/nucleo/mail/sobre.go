// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"io"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El correo que llega por SMTP a una cuenta con bóveda trae un sobre PELADO: id, buzón,
// tamaño y llegada. El servidor no guarda más porque no debe, y cuenta con que el
// receptor saque el resto del MIME. Sin sacarlo, la lista no tenía ni remitente ni
// asunto, y ni la búsqueda ni las reglas podían casar con nada.
//
// Lo que llega ahora se guarda ya completo (placeReceived). Lo que se guardó pelado se
// completa al LEERLO y se recuerda en el diario cifrado del dispositivo: reescribir
// esos documentos desde dos dispositivos a la vez dejaría dos cabezas, y con dos
// cabezas el buzón entero deja de listarse.

const (
	sobresNamespace = "mail-private-sobres-v1"
	sobresID        = "sobres"
	versionSobres   = 1
	// sobresEnVuelo: cuántos MIME se leen a la vez para completar una lista.
	sobresEnVuelo = 6
	// tandaSobres acota los que completa una sola operación: entre tanda y tanda se
	// suelta el repositorio y los demás listados siguen.
	tandaSobres = 60
	// maxDireccionesSobre acota las direcciones que el sobre guarda de un mensaje a
	// cientos de personas: el sobre tiene tope y el MIME las conserva todas.
	maxDireccionesSobre = 100
	maxAsuntoSobre      = 998 // el de una línea de RFC 5322
	maxExtracto         = 280
	// maxMIMEDeExtracto: hasta aquí el MIME se lee entero (openMIMEReader ya lo trae de
	// una vez) y hay extracto; de uno mayor solo la cabecera.
	maxMIMEDeExtracto = 1 << 20
)

// sobresLeidos es la parte del sobre sacada del MIME, por la referencia del MIME, que
// no cambia nunca.
type sobresLeidos struct {
	mu      sync.Mutex
	cargado bool
	datos   map[string]api.MailMessage
}

type indiceSobres struct {
	Version int                        `json:"v"`
	Sobres  map[string]api.MailMessage `json:"sobres"`
}

// sobrePelado: el de SMTP, sin nada del mensaje. Un borrador vacío no lo es.
func sobrePelado(m api.MailMessage) bool {
	return m.From == "" && m.Subject == "" && m.MessageID == "" && !m.Has(`\Draft`)
}

// recortar deja n runas como mucho.
func recortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// extracto es la primera línea que enseña la lista: el texto del correo o, si solo trae
// HTML, el texto de ese HTML.
func extracto(m eml.Mensaje) string {
	texto := m.Texto
	if strings.TrimSpace(texto) == "" {
		texto = htmltext.Text(m.HTML)
	}
	return recortar(strings.Join(strings.Fields(texto), " "), maxExtracto)
}

// conSobre pone en m lo que dice el mensaje leído, y solo eso: carpeta, marcas, tamaño
// y llegada son de quien lo recibió.
func conSobre(m, leido api.MailMessage) api.MailMessage {
	m.MessageID, m.InReplyTo, m.Subject = leido.MessageID, leido.InReplyTo, leido.Subject
	m.From, m.FromName, m.To, m.Cc, m.ReplyTo = leido.From, leido.FromName, leido.To, leido.Cc, leido.ReplyTo
	m.Preview, m.HasAttachment = leido.Preview, leido.HasAttachment
	if !leido.Date.IsZero() {
		m.Date = leido.Date
	}
	return m
}

func sobreDe(parsed eml.Mensaje, size int64) api.MailMessage {
	m := draftMessage("", "", parsed, size)
	direcciones := func(lista []string) []string { return lista[:min(len(lista), maxDireccionesSobre)] }
	m.To, m.Cc, m.ReplyTo, m.Bcc = direcciones(m.To), direcciones(m.Cc), direcciones(m.ReplyTo), nil
	m.Subject, m.FromName = recortar(m.Subject, maxAsuntoSobre), recortar(m.FromName, maxAsuntoSobre)
	m.Preview, m.Keywords = extracto(parsed), nil
	return m
}

// leerSobre lee el MIME sin quedarse con los adjuntos. Un mensaje mal formado da lo que
// se haya podido leer; el error solo cuenta si no salió nada.
func leerSobre(ctx context.Context, source io.Reader, size, limite int64) (eml.Mensaje, error) {
	parsed, err := eml.LeerConAdjuntos(ctx, source, limite, func(_ context.Context, _ eml.Adjunto, cuerpo io.Reader) error {
		_, err := io.Copy(io.Discard, cuerpo)
		return err
	})
	if err != nil && (ctx.Err() != nil || sobrePelado(sobreDe(parsed, size))) {
		return parsed, err
	}
	return parsed, nil
}

func claveSobre(ref storage.Reference) string { return ref.RoomID + " " + ref.EventID }

func (r *Repository) sobreLeido(ref storage.Reference) (api.MailMessage, bool) {
	r.sobres.mu.Lock()
	defer r.sobres.mu.Unlock()
	if !r.sobres.cargado {
		r.sobres.cargado = true
		var indice indiceSobres
		if found, err := r.cfg.Journal.Read(r.receiptOwner(), sobresNamespace, sobresID, &indice); err == nil && found && indice.Version == versionSobres {
			r.sobres.datos = indice.Sobres
		}
	}
	m, ok := r.sobres.datos[claveSobre(ref)]
	return m, ok
}

// recordarSobres apunta lo leído. Si el diario no lo guarda, se vuelve a leer otro día.
func (r *Repository) recordarSobres(leidos map[string]api.MailMessage) {
	if len(leidos) == 0 {
		return
	}
	r.sobres.mu.Lock()
	defer r.sobres.mu.Unlock()
	if r.sobres.datos == nil {
		r.sobres.datos = map[string]api.MailMessage{}
	}
	for clave, m := range leidos {
		r.sobres.datos[clave] = m
	}
	_ = r.cfg.Journal.Write(r.receiptOwner(), sobresNamespace, sobresID, indiceSobres{Version: versionSobres, Sobres: r.sobres.datos})
}

// olvidarSobres quita los de los MIME que se eliminaron del todo: llevan el remitente, el
// asunto y las primeras palabras.
func (r *Repository) olvidarSobres(claves []string) {
	if len(claves) == 0 {
		return
	}
	_, _ = r.sobreLeido(storage.Reference{}) // los carga del diario si aún no se leyeron
	r.sobres.mu.Lock()
	defer r.sobres.mu.Unlock()
	antes := len(r.sobres.datos)
	for _, clave := range claves {
		delete(r.sobres.datos, clave)
	}
	if len(r.sobres.datos) != antes {
		_ = r.cfg.Journal.Write(r.receiptOwner(), sobresNamespace, sobresID, indiceSobres{Version: versionSobres, Sobres: r.sobres.datos})
	}
}

func (l *sobresLeidos) vaciar() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.datos, l.cargado = nil, false
}

// completar lee de su MIME el sobre de los mensajes pelados de lista que falten, hasta
// tandaSobres, y los rellena en el sitio. Devuelve cuántos quedan sin leer de los que
// aún se pueden intentar. Un MIME que no se deja leer se queda como estaba: la lista no
// deja de salir por él.
func (r *Repository) completar(ctx context.Context, s storage.AtomicCatalogSnapshot, lista []api.MailMessage, pelados map[string]storage.Reference) int {
	var faltan []int
	for i := range lista {
		ref, ok := pelados[lista[i].ID]
		if !ok {
			continue
		}
		if m, ok := r.sobreLeido(ref); ok {
			lista[i] = conSobre(lista[i], m)
			delete(pelados, lista[i].ID)
			continue
		}
		faltan = append(faltan, i)
	}
	tanda := faltan[:min(len(faltan), tandaSobres)]
	leidos := make([]*api.MailMessage, len(tanda))
	paralelo.RepartirEnVuelo(len(tanda), sobresEnVuelo, func(i int) {
		m := lista[tanda[i]]
		if leido, cierto := r.sobreDelMIME(ctx, s, m.ID, pelados[m.ID], m.Size); cierto {
			leidos[i] = &leido
		}
	})
	nuevos := map[string]api.MailMessage{}
	for i, leido := range leidos {
		id := lista[tanda[i]].ID
		if leido != nil {
			nuevos[claveSobre(pelados[id])] = *leido
			lista[tanda[i]] = conSobre(lista[tanda[i]], *leido)
		}
		delete(pelados, id)
	}
	r.recordarSobres(nuevos)
	return len(faltan) - len(tanda)
}

// sobreDelMIME lee el sobre de un MIME. cierto dice si vale para recordarlo: lo leído, o
// nada si el MIME está roto y mañana dirá lo mismo (fallaIgual). Si falló la red o se
// canceló, no.
func (r *Repository) sobreDelMIME(ctx context.Context, s storage.AtomicCatalogSnapshot, id string, ref storage.Reference, size int64) (leido api.MailMessage, cierto bool) {
	version, err := r.readMIMEVersion(s, ref, id)
	if err != nil {
		return leido, fallaIgual(err) && ctx.Err() == nil
	}
	reader, err := r.openMIMEReader(ctx, ctx, version, size)
	if err != nil {
		return leido, fallaIgual(err) && ctx.Err() == nil
	}
	defer cerrarYEsperar(reader)
	vigilado := &lectorVigilado{r: reader}
	var parsed eml.Mensaje
	if size > maxMIMEDeExtracto {
		parsed, err = eml.LeerCabecera(ctx, vigilado)
	} else {
		parsed, err = leerSobre(ctx, vigilado, size, r.messageLimit())
	}
	if err != nil {
		return leido, (vigilado.err == nil || fallaIgual(vigilado.err)) && ctx.Err() == nil
	}
	leido = sobreDe(parsed, size)
	// Un correo de más de un mega sin adjuntos es una rareza; bajarlo entero para
	// comprobarlo, no.
	leido.HasAttachment = leido.HasAttachment || size > maxMIMEDeExtracto
	return leido, true
}
