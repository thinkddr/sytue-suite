// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package chat

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que una cuenta Matrix hace además de leer y escribir: crear salas, directos,
// invitar, explorar el directorio del servidor, adjuntos sin cifrar y sus hilos.

var (
	_ Creador      = (*Matrix)(nil)
	_ Directos     = (*Matrix)(nil)
	_ Personas     = (*Matrix)(nil)
	_ Invitador    = (*Matrix)(nil)
	_ Explorador   = (*Matrix)(nil)
	_ Adjuntos     = (*Matrix)(nil)
	_ HilosPropios = (*Matrix)(nil)
)

// infoMx es el `info` de un m.image, m.file, m.video o m.audio.
type infoMx struct {
	Tipo   string `json:"mimetype,omitempty"`
	Tamano int64  `json:"size,omitempty"`
}

// adjuntoMx es el adjunto de un mensaje con fichero SIN cifrar (`url` mxc://). Los
// cifrados llevan `file` en vez de `url`, y aquí ni llegan: van en m.room.encrypted.
func adjuntoMx(c contenidoMx) (api.RoomsAttachment, bool) {
	switch c.Tipo {
	case "m.image", "m.file", "m.video", "m.audio":
	default:
		return api.RoomsAttachment{}, false
	}
	if !strings.HasPrefix(c.URL, "mxc://") {
		return api.RoomsAttachment{}, false
	}
	a := api.RoomsAttachment{FileID: c.URL, Name: cmp.Or(c.Fichero, c.Cuerpo, "fichero")}
	if c.Info != nil {
		a.ContentType, a.SizeBytes = c.Info.Tipo, c.Info.Tamano
	}
	return a, true
}

// tipoMx es el msgtype de un fichero por su tipo MIME.
func tipoMx(mime string) string {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "m.image"
	case strings.HasPrefix(mime, "video/"):
		return "m.video"
	case strings.HasPrefix(mime, "audio/"):
		return "m.audio"
	}
	return "m.file"
}

// salaNueva pone en la caché una sala recién creada o a la que se acaba de entrar,
// para poder abrirla antes de que llegue por /sync (que la rellena). Con m.mu cogido.
func (m *Matrix) salaNueva(id, nombre, asunto, reglas string) *salaMx {
	s := m.salas[id]
	if s == nil {
		s = &salaMx{id: id, miembros: map[string]string{m.Usuario: localpart(m.Usuario)}, reacciones: map[string]reaccionMx{}, creada: time.Now(), completa: true}
		m.salas[id] = s
	}
	s.nombre, s.asunto, s.reglas = cmp.Or(nombre, s.nombre), cmp.Or(asunto, s.asunto), cmp.Or(reglas, s.reglas)
	return s
}

// CrearCanal crea una sala (createRoom). Pública: en el directorio del servidor y con
// entrada libre; privada: solo por invitación. No se pide cifrado: esta edición no lo
// lee. Si el servidor lo pone por su cuenta a las salas privadas, la sala sale como
// cifrada, igual que cualquier otra.
func (m *Matrix) CrearCanal(ctx context.Context, nombre, asunto string, privado bool) (api.RoomsChannel, error) {
	if err := m.asegurar(ctx); err != nil {
		return api.RoomsChannel{}, err
	}
	cuerpo := map[string]any{"name": strings.TrimSpace(nombre), "preset": "public_chat", "visibility": "public"}
	reglas := "public"
	if privado {
		cuerpo["preset"], cuerpo["visibility"], reglas = "private_chat", "private", "invite"
	}
	if asunto = strings.TrimSpace(asunto); asunto != "" {
		cuerpo["topic"] = asunto
	}
	var r struct {
		ID string `json:"room_id"`
	}
	if err := m.pedir(ctx, http.MethodPost, "/_matrix/client/v3/createRoom", nil, cuerpo, &r); err != nil {
		return api.RoomsChannel{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.salaNueva(r.ID, strings.TrimSpace(nombre), asunto, reglas)
	s.creador = m.Usuario
	return m.canalDe(s), nil
}

// AbrirDirecto reutiliza el directo con esa persona si ya hay uno (m.direct); si no,
// crea una sala directa (`is_direct`, `trusted_private_chat`), invita a las personas y
// la apunta en el m.direct de la cuenta para que los demás clientes la vean como
// directo.
func (m *Matrix) AbrirDirecto(ctx context.Context, personas []string) (api.RoomsChannel, error) {
	if err := m.asegurar(ctx); err != nil {
		return api.RoomsChannel{}, err
	}
	personas = slices.DeleteFunc(slices.Clone(personas), func(p string) bool { return p == m.Usuario || p == Yo || p == "" })
	if len(personas) == 0 {
		return api.RoomsChannel{}, errors.New("chat: falta con quién")
	}
	for _, p := range personas {
		if !strings.HasPrefix(p, "@") || !strings.Contains(p, ":") {
			return api.RoomsChannel{}, fmt.Errorf("chat: %q no es un usuario de Matrix (@nombre:servidor)", p)
		}
	}
	m.mu.Lock()
	if len(personas) == 1 {
		for _, id := range m.directosDe[personas[0]] {
			if s := m.salas[id]; s != nil {
				c := m.canalDe(s)
				m.mu.Unlock()
				return c, nil
			}
		}
	}
	m.mu.Unlock()
	var r struct {
		ID string `json:"room_id"`
	}
	cuerpo := map[string]any{"is_direct": true, "preset": "trusted_private_chat", "invite": personas}
	if err := m.pedir(ctx, http.MethodPost, "/_matrix/client/v3/createRoom", nil, cuerpo, &r); err != nil {
		return api.RoomsChannel{}, err
	}
	m.mu.Lock()
	d := map[string][]string{}
	for k, v := range m.directosDe {
		d[k] = slices.Clone(v)
	}
	for _, p := range personas {
		d[p] = append(d[p], r.ID)
	}
	m.directosDe, m.directos[r.ID] = d, true
	s := m.salaNueva(r.ID, "", "", "invite")
	for _, p := range personas {
		s.miembros[p] = localpart(p)
	}
	c := m.canalDe(s)
	m.mu.Unlock()
	// La sala ya existe y es directa (`is_direct`): si no se guarda el m.direct, los
	// demás clientes la enseñan como sala, pero no se deshace.
	_ = m.pedir(ctx, http.MethodPut, ruta("/_matrix/client/v3/user/", m.Usuario, "/account_data/m.direct"), nil, d, nil)
	return c, nil
}

// Gente es quien sale en las salas cargadas, sin repetir y sin quien mira.
func (m *Matrix) Gente(ctx context.Context) ([]api.RoomsMember, error) {
	if err := m.asegurar(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	vistos := map[string]string{}
	for _, s := range m.salas {
		for mx, n := range s.miembros {
			if mx != m.Usuario {
				vistos[mx] = cmp.Or(vistos[mx], n)
			}
		}
	}
	out := make([]api.RoomsMember, 0, len(vistos))
	for mx, n := range vistos {
		out = append(out, api.RoomsMember{Subject: mx, Name: n, Role: "member"})
	}
	slices.SortFunc(out, func(a, b api.RoomsMember) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Subject, b.Subject))
	})
	return out, nil
}

// ErrNoEncontrada: no hay nadie con eso.
var ErrNoEncontrada = errors.New("chat: no se encontró a nadie con eso")

// Resolver busca a alguien: un `@nombre:servidor` por su perfil; lo demás, en el
// directorio de usuarios del servidor (el primero que salga).
func (m *Matrix) Resolver(ctx context.Context, q string) (api.RoomsPerson, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return api.RoomsPerson{}, ErrNoEncontrada
	}
	if strings.HasPrefix(q, "@") && strings.Contains(q, ":") {
		var r struct {
			Nombre string `json:"displayname"`
		}
		if err := m.pedir(ctx, http.MethodGet, ruta("/_matrix/client/v3/profile/", q), nil, nil, &r); err != nil {
			var e *ErrMatrix
			if errors.As(err, &e) && e.Estado == http.StatusNotFound {
				return api.RoomsPerson{}, ErrNoEncontrada
			}
			return api.RoomsPerson{}, err
		}
		return api.RoomsPerson{UserID: q, Name: cmp.Or(r.Nombre, localpart(q)), Username: localpart(q)}, nil
	}
	var r struct {
		Resultados []struct {
			ID     string `json:"user_id"`
			Nombre string `json:"display_name"`
		} `json:"results"`
	}
	if err := m.pedir(ctx, http.MethodPost, "/_matrix/client/v3/user_directory/search", nil,
		map[string]any{"search_term": strings.TrimPrefix(q, "@"), "limit": 10}, &r); err != nil {
		return api.RoomsPerson{}, err
	}
	for _, x := range r.Resultados {
		if x.ID != m.Usuario {
			return api.RoomsPerson{UserID: x.ID, Name: cmp.Or(x.Nombre, localpart(x.ID)), Username: localpart(x.ID)}, nil
		}
	}
	return api.RoomsPerson{}, ErrNoEncontrada
}

// Anadir invita a alguien a la sala: en Matrix se entra aceptando, así que vuelve como
// pendiente.
func (m *Matrix) Anadir(ctx context.Context, canal, persona string) (api.RoomsMember, error) {
	if !strings.HasPrefix(persona, "@") || !strings.Contains(persona, ":") {
		return api.RoomsMember{}, fmt.Errorf("chat: %q no es un usuario de Matrix (@nombre:servidor)", persona)
	}
	if err := m.pedir(ctx, http.MethodPost, ruta("/_matrix/client/v3/rooms/", canal, "/invite"), nil, map[string]string{"user_id": persona}, nil); err != nil {
		return api.RoomsMember{}, err
	}
	m.mu.Lock()
	nombre := localpart(persona)
	if s := m.salas[canal]; s != nil {
		s.miembros[persona] = cmp.Or(s.miembros[persona], nombre)
		nombre = s.miembros[persona]
	}
	m.mu.Unlock()
	return api.RoomsMember{Subject: persona, Name: nombre, Role: "member", Pending: true}, nil
}

// Explorar busca en el directorio de salas públicas del servidor de la cuenta; las
// salas en las que ya se está no salen.
func (m *Matrix) Explorar(ctx context.Context, q string) ([]api.RoomsChannel, error) {
	if err := m.asegurar(ctx); err != nil {
		return nil, err
	}
	cuerpo := map[string]any{"limit": 50}
	if q = strings.TrimSpace(q); q != "" {
		cuerpo["filter"] = map[string]string{"generic_search_term": q}
	}
	var r struct {
		Trozo []struct {
			ID      string `json:"room_id"`
			Nombre  string `json:"name"`
			Alias   string `json:"canonical_alias"`
			Asunto  string `json:"topic"`
			Dentro  int    `json:"num_joined_members"`
			Entrada string `json:"join_rule"`
		} `json:"chunk"`
	}
	if err := m.pedir(ctx, http.MethodPost, "/_matrix/client/v3/publicRooms", nil, cuerpo, &r); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []api.RoomsChannel
	for _, x := range r.Trozo {
		if _, ya := m.salas[x.ID]; ya || (x.Entrada != "" && x.Entrada != "public") {
			continue
		}
		out = append(out, api.RoomsChannel{ID: x.ID, Slug: x.ID, Name: cmp.Or(x.Nombre, x.Alias, x.ID), Topic: x.Asunto, Purpose: x.Asunto, Kind: "public", NotifyLevel: "all"})
	}
	return out, nil
}

// Unirse entra en una sala pública (o en una a la que se está invitado).
func (m *Matrix) Unirse(ctx context.Context, canal string) (api.RoomsChannel, error) {
	var r struct {
		ID string `json:"room_id"`
	}
	if err := m.pedir(ctx, http.MethodPost, ruta("/_matrix/client/v3/join/", canal), nil, map[string]any{}, &r); err != nil {
		return api.RoomsChannel{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.canalDe(m.salaNueva(cmp.Or(r.ID, canal), "", "", "public")), nil
}

// ----- Cerrar una sala pública -----

// poderesMx es lo que se usa de m.room.power_levels: el nivel de cada cual y el que
// pide cada evento de estado, con los valores por defecto del estándar.
type poderesMx struct {
	Usuarios        map[string]int `json:"users"`
	UsuariosDefecto int            `json:"users_default"`
	Eventos         map[string]int `json:"events"`
	EstadoDefecto   *int           `json:"state_default"`
}

func (p *poderesMx) nivel(mxid string) int {
	if n, ok := p.Usuarios[mxid]; ok {
		return n
	}
	return p.UsuariosDefecto
}

// pide es el nivel que hace falta para mandar ese evento de estado: el suyo, o
// state_default, que si falta es 50.
func (p *poderesMx) pide(evento string) int {
	if n, ok := p.Eventos[evento]; ok {
		return n
	}
	if p.EstadoDefecto != nil {
		return *p.EstadoDefecto
	}
	return 50
}

// puedeCerrar dice si yo puede cambiar quién entra (m.room.join_rules) y, si cualquiera
// lee la sala sin entrar, quién lee su historia: las dos cosas que hacen falta para
// que «privada» sea verdad. Sin power_levels conocido, solo quien la creó, que es
// quien manda en una sala sin ese evento.
func (s *salaMx) puedeCerrar(yo string) bool {
	if s.poderes == nil {
		return s.creador != "" && s.creador == yo
	}
	n := s.poderes.nivel(yo)
	if n < s.poderes.pide("m.room.join_rules") {
		return false
	}
	return s.historia != "world_readable" || n >= s.poderes.pide("m.room.history_visibility")
}

// PuedeHacerPrivado dice si se ofrece cerrar la sala: pública, no un directo, y quien
// mira tiene el nivel que piden los cambios. El servidor decide de verdad; esto es
// para no enseñar un botón que contestaría M_FORBIDDEN.
func (m *Matrix) PuedeHacerPrivado(canal string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.salas[canal]
	return s != nil && !m.directos[canal] && s.reglas == "public" && s.puedeCerrar(m.Usuario)
}

// HacerPrivado cierra una sala pública, que es lo que Sytue Rooms llama pasar un canal
// a privado: la entrada pasa a ser por invitación y la sala sale del directorio del
// servidor. Quien ya está sigue dentro; quien no, ya no la encuentra ni puede entrar.
// Si cualquiera podía leerla sin entrar (world_readable), la historia pasa a ser solo
// de los miembros («shared»), y eso va PRIMERO: si lo segundo falla, la sala se queda
// abierta pero no a la vista, en vez de cerrada y aún legible por cualquiera.
//
// Quitarla del directorio no hace fallar lo anterior: algunos servidores solo dejan a
// sus administradores tocarlo, y con la entrada por invitación ya nadie puede unirse
// aunque la vea listada. Sobre una sala que ya no era pública contesta sin hacer nada.
func (m *Matrix) HacerPrivado(ctx context.Context, canal string) (api.RoomsChannel, error) {
	if err := m.asegurar(ctx); err != nil {
		return api.RoomsChannel{}, err
	}
	m.mu.Lock()
	s, err := m.sala(canal)
	if err != nil || m.directos[canal] {
		m.mu.Unlock()
		return api.RoomsChannel{}, cmp.Or(err, ErrNoDisponible)
	}
	if s.reglas != "public" {
		defer m.mu.Unlock()
		return m.canalDe(s), nil
	}
	abierta := s.historia == "world_readable"
	m.mu.Unlock()

	estado := ruta("/_matrix/client/v3/rooms/", canal, "/state/")
	if abierta {
		if err := m.pedir(ctx, http.MethodPut, estado+"m.room.history_visibility", nil,
			map[string]string{"history_visibility": "shared"}, nil); err != nil {
			return api.RoomsChannel{}, err
		}
	}
	if err := m.pedir(ctx, http.MethodPut, estado+"m.room.join_rules", nil,
		map[string]string{"join_rule": "invite"}, nil); err != nil {
		return api.RoomsChannel{}, err
	}
	_ = m.pedir(ctx, http.MethodPut, ruta("/_matrix/client/v3/directory/list/room/", canal), nil,
		map[string]string{"visibility": "private"}, nil)

	m.mu.Lock()
	defer m.mu.Unlock()
	s.reglas = "invite"
	if abierta {
		s.historia = "shared"
	}
	return m.canalDe(s), nil
}

// ----- Adjuntos -----

// crudo hace una petición sin JSON (subir o bajar medios). El que llama cierra el
// cuerpo de la respuesta.
func (m *Matrix) crudo(ctx context.Context, metodo, ruta string, q url.Values, cuerpo io.Reader, tipo string, tamano int64) (*http.Response, error) {
	u := m.Servidor + ruta
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, metodo, u, cuerpo)
	if err != nil {
		return nil, err
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	if tamano > 0 {
		req.ContentLength = tamano
	}
	if m.token != "" {
		req.Header.Set("Authorization", "Bearer "+m.token)
	}
	resp, err := m.cli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		e := &ErrMatrix{Estado: resp.StatusCode}
		var c struct {
			Errcode string `json:"errcode"`
			Error   string `json:"error"`
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		_ = json.Unmarshal(raw, &c)
		e.Codigo, e.Mensaje = c.Errcode, c.Error
		return nil, e
	}
	return resp, nil
}

// subir sube un fichero al repositorio de medios y devuelve su mxc://. Sin cifrar: la
// sala tampoco lo está.
func (m *Matrix) subir(ctx context.Context, f Fichero) (string, error) {
	rc, err := f.Abrir()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	resp, err := m.crudo(ctx, http.MethodPost, "/_matrix/media/v3/upload", url.Values{"filename": {f.Nombre}}, rc,
		cmp.Or(f.Tipo, "application/octet-stream"), f.Tamano)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var r struct {
		URI string `json:"content_uri"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&r); err != nil {
		return "", err
	}
	if !strings.HasPrefix(r.URI, "mxc://") {
		return "", errors.New("chat: el servidor Matrix no devolvió el mxc:// del fichero")
	}
	return r.URI, nil
}

// EnviarFicheros sube cada fichero y lo manda como su propio mensaje (m.image, m.file…);
// el texto va de pie del primero (`filename` + `body`, Matrix 1.10). Devuelve el
// primero; los demás llegan por /sync como cualquier mensaje.
func (m *Matrix) EnviarFicheros(ctx context.Context, canal, raiz, texto string, fs []Fichero) (api.RoomsMessage, error) {
	if len(fs) == 0 {
		return m.Enviar(ctx, canal, raiz, texto)
	}
	if err := m.asegurar(ctx); err != nil {
		return api.RoomsMessage{}, err
	}
	if err := m.cifrada(canal); err != nil {
		return api.RoomsMessage{}, err
	}
	var primero api.RoomsMessage
	for i, f := range fs {
		mxc, err := m.subir(ctx, f)
		if err != nil {
			return primero, err
		}
		c := contenidoMx{Tipo: tipoMx(f.Tipo), Cuerpo: f.Nombre, URL: mxc, Info: &infoMx{Tipo: f.Tipo, Tamano: f.Tamano}}
		if i == 0 && strings.TrimSpace(texto) != "" {
			c.Cuerpo, c.Fichero = texto, f.Nombre
		}
		if raiz != "" {
			c.Relacion = &relacionMx{Tipo: "m.thread", Evento: raiz, Recurre: true}
			c.Relacion.Respues = &struct {
				Evento string `json:"event_id"`
			}{raiz}
		}
		id, err := m.mandar(ctx, canal, "m.room.message", c)
		if err != nil {
			return primero, err
		}
		if i > 0 {
			continue
		}
		raw, _ := json.Marshal(c)
		m.mu.Lock()
		if s, err := m.sala(canal); err == nil {
			_, primero, _ = m.aplicar(s, eventoMx{Tipo: "m.room.message", ID: id, Remite: m.Usuario, Hora: time.Now().UnixMilli(), Contenid: raw}, false)
			if primero.ID == "" {
				if j := s.indice(id); j >= 0 {
					primero = s.eventos[j]
				}
			}
		}
		m.mu.Unlock()
	}
	return primero, nil
}

// partirMxc parte mxc://servidor/medio.
func partirMxc(mxc string) (servidor, medio string, err error) {
	resto, ok := strings.CutPrefix(mxc, "mxc://")
	servidor, medio, ok2 := strings.Cut(resto, "/")
	if !ok || !ok2 || servidor == "" || medio == "" || strings.Contains(medio, "/") {
		return "", "", fmt.Errorf("chat: %q no es un mxc://", mxc)
	}
	return servidor, medio, nil
}

// Bajar trae un medio: primero por la API autenticada (Matrix 1.11) y, si el servidor
// no la tiene, por la vieja. La miniatura la escala el servidor.
func (m *Matrix) Bajar(ctx context.Context, _, fichero string, miniatura bool) (io.ReadCloser, error) {
	servidor, medio, err := partirMxc(fichero)
	if err != nil {
		return nil, err
	}
	clase, q := "/download/", url.Values(nil)
	if miniatura {
		clase, q = "/thumbnail/", url.Values{"width": {"320"}, "height": {"320"}, "method": {"scale"}}
	}
	resp, err := m.crudo(ctx, http.MethodGet, ruta("/_matrix/client/v1/media"+clase, servidor, "/", medio), q, nil, "", 0)
	var e *ErrMatrix
	if errors.As(err, &e) && (e.Estado == http.StatusNotFound || e.Estado == http.StatusMethodNotAllowed) && e.Codigo != "M_NOT_FOUND" {
		resp, err = m.crudo(ctx, http.MethodGet, ruta("/_matrix/media/v3"+clase, servidor, "/", medio), q, nil, "", 0)
	}
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// Lo que «Hilos» pide al servidor: a las maxSalasHilos salas de actividad más reciente,
// hasta hilosPorSala hilos de cada una, con pedidosHilos peticiones a la vez. Una cuenta
// con cientos de salas no hace cientos de peticiones cada vez que se abre el panel, y la
// sala que lleva tiempo callada rara vez tiene un hilo vivo.
const (
	maxSalasHilos = 25
	hilosPorSala  = 20
	pedidosHilos  = 4
)

// MisHilos son las raíces con respuestas de las salas cargadas y, de las salas de más
// actividad, las de los hilos en los que quien mira escribió aunque sean de antes de lo
// cargado: esas las sabe el servidor (GET /threads con include=participated, Matrix 1.4)
// y sin preguntarle «Hilos» solo veía lo ya cargado. Un servidor que no lo tiene, o una
// sala que falla, deja las cargadas: el panel no se queda vacío por eso.
func (m *Matrix) MisHilos(ctx context.Context) ([]api.RoomsThreadSummary, error) {
	if err := m.asegurar(ctx); err != nil {
		cargados, _ := m.hilosCargados()
		return cargados, err
	}
	cargados, salas := m.hilosCargados()
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		turno = make(chan struct{}, pedidosHilos)
		del   = map[string][]raizMx{}
	)
	for _, sala := range salas {
		wg.Go(func() {
			turno <- struct{}{}
			defer func() { <-turno }()
			rs, err := m.hilosDeSala(ctx, sala)
			if err != nil {
				return
			}
			mu.Lock()
			del[sala] = rs
			mu.Unlock()
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for sala, rs := range del {
		s := m.salas[sala]
		if s == nil {
			continue // se salió mientras se preguntaba
		}
		for _, r := range rs {
			if h, ok := m.hiloDe(s, r); ok {
				cargados = unirHilo(cargados, h)
			}
		}
	}
	return cargados, nil
}

// hilosCargados son las raíces con respuestas de la caché y las salas a las que
// preguntar, de la de actividad más reciente a la más vieja.
func (m *Matrix) hilosCargados() ([]api.RoomsThreadSummary, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []api.RoomsThreadSummary
	type salaYHora struct {
		id     string
		ultima time.Time
	}
	salas := make([]salaYHora, 0, len(m.salas))
	for _, s := range m.salas {
		sh := salaYHora{id: s.id}
		for _, e := range s.eventos {
			if e.CreatedAt.After(sh.ultima) {
				sh.ultima = e.CreatedAt
			}
			if e.ParentID != nil || e.ReplyCount == 0 {
				continue
			}
			e.ThreadParticipants = slices.Clone(e.ThreadParticipants)
			h := api.RoomsThreadSummary{Root: e, LastActivity: e.CreatedAt}
			if e.LastReplyAt != nil {
				h.LastActivity = *e.LastReplyAt
			}
			out = append(out, h)
		}
		salas = append(salas, sh)
	}
	slices.SortFunc(salas, func(a, b salaYHora) int { return cmp.Or(b.ultima.Compare(a.ultima), strings.Compare(a.id, b.id)) })
	ids := make([]string, 0, min(len(salas), maxSalasHilos))
	for _, s := range salas[:min(len(salas), maxSalasHilos)] {
		ids = append(ids, s.id)
	}
	return out, ids
}

// hilosDeSala pide al servidor los hilos de una sala en los que quien mira escribió.
func (m *Matrix) hilosDeSala(ctx context.Context, sala string) ([]raizMx, error) {
	var r struct {
		Raices []raizMx `json:"chunk"`
	}
	q := url.Values{"include": {"participated"}, "limit": {strconv.Itoa(hilosPorSala)}}
	err := m.pedir(ctx, http.MethodGet, ruta("/_matrix/client/v1/rooms/", sala, "/threads"), q, nil, &r)
	return r.Raices, err
}

// hiloDe es el resumen de un hilo que da el servidor, como los de la caché: la raíz con
// cuántas respuestas tiene, cuándo fue la última, quién la escribió y, si escribió en
// él, quien mira. Lo que no es un mensaje, o no es raíz de nada, no cuenta. Con m.mu
// cogido.
func (m *Matrix) hiloDe(s *salaMx, r raizMx) (api.RoomsThreadSummary, bool) {
	hilo := r.Sin.Relaciones.Hilo
	if hilo == nil || hilo.Cuenta <= 0 || r.ID == "" {
		return api.RoomsThreadSummary{}, false
	}
	cuando := time.UnixMilli(r.Hora)
	var raiz api.RoomsMessage
	switch r.Tipo {
	case "m.room.encrypted":
		raiz = api.RoomsMessage{ID: r.ID, ChannelID: s.id, AuthorSub: m.autor(r.Remite), AuthorName: s.nombreDe(r.Remite), Body: TextoCifrado, CreatedAt: cuando, Type: "notice"}
	case "m.room.message":
		var c contenidoMx
		if json.Unmarshal(r.Contenid, &c) != nil {
			return api.RoomsThreadSummary{}, false
		}
		raiz = m.mensajeDe(s, r.eventoMx, c, cuando)
	default:
		return api.RoomsThreadSummary{}, false
	}
	raiz.ReplyCount = hilo.Cuenta
	h := api.RoomsThreadSummary{Root: raiz, LastActivity: cuando}
	if hilo.Ultimo.Hora > 0 {
		ultima := time.UnixMilli(hilo.Ultimo.Hora)
		h.Root.LastReplyAt, h.LastActivity = &ultima, ultima
	}
	if hilo.Ultimo.Remite != "" {
		h.Root.ThreadParticipants = append(h.Root.ThreadParticipants, api.RoomsThreadParticipant{Sub: m.autor(hilo.Ultimo.Remite), Name: s.nombreDe(hilo.Ultimo.Remite)})
	}
	if hilo.Participo && !participa(h.Root.ThreadParticipants, Yo) {
		h.Root.ThreadParticipants = append(h.Root.ThreadParticipants, api.RoomsThreadParticipant{Sub: Yo})
	}
	return h, true
}

// unirHilo añade h a hs o, si ya está su raíz, junta los dos: el servidor cuenta todas
// las respuestas, y lo cargado puede traer una más reciente que su respuesta.
func unirHilo(hs []api.RoomsThreadSummary, h api.RoomsThreadSummary) []api.RoomsThreadSummary {
	i := slices.IndexFunc(hs, func(x api.RoomsThreadSummary) bool { return x.Root.ID == h.Root.ID })
	if i < 0 {
		return append(hs, h)
	}
	c := &hs[i]
	c.Root.ReplyCount = max(c.Root.ReplyCount, h.Root.ReplyCount)
	if h.LastActivity.After(c.LastActivity) {
		c.LastActivity, c.Root.LastReplyAt = h.LastActivity, h.Root.LastReplyAt
	}
	for _, p := range h.Root.ThreadParticipants {
		if !participa(c.Root.ThreadParticipants, p.Sub) {
			c.Root.ThreadParticipants = append(c.Root.ThreadParticipants, p)
		}
	}
	return hs
}

func participa(ps []api.RoomsThreadParticipant, sub string) bool {
	return slices.ContainsFunc(ps, func(p api.RoomsThreadParticipant) bool { return p.Sub == sub })
}
