// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// accionesFalso añade al servidor falso lo de crear, invitar, explorar y medios.
type accionesFalso struct {
	*servidorFalso
	mu       sync.Mutex
	creadas  []map[string]any
	invites  []string
	directo  map[string][]string
	medios   map[string][]byte
	unidas   []string
	viejaAPI bool // el servidor no tiene la API de medios autenticada
	// cambios son los PUT de estado y de directorio, en orden («tipo cuerpo»);
	// fallaEstado, el tipo de estado al que el servidor contesta M_FORBIDDEN.
	cambios     []string
	fallaEstado string
}

func (f *accionesFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	responder := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	p := r.URL.Path
	if r.Header.Get("Authorization") != "Bearer tok" {
		f.servidorFalso.ServeHTTP(w, r)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case p == "/_matrix/client/v3/createRoom":
		var c map[string]any
		_ = json.NewDecoder(r.Body).Decode(&c)
		f.creadas = append(f.creadas, c)
		responder(map[string]string{"room_id": "!nueva" + string(rune('0'+len(f.creadas))) + ":ejemplo.org"})
	case strings.HasSuffix(p, "/invite"):
		var c map[string]string
		_ = json.NewDecoder(r.Body).Decode(&c)
		f.invites = append(f.invites, c["user_id"])
		responder(map[string]any{})
	case strings.HasSuffix(p, "/account_data/m.direct"):
		_ = json.NewDecoder(r.Body).Decode(&f.directo)
		responder(map[string]any{})
	case p == "/_matrix/client/v3/publicRooms":
		responder(map[string]any{"chunk": []any{
			map[string]any{"room_id": salaClara, "name": "General", "join_rule": "public"},
			map[string]any{"room_id": "!plaza:ejemplo.org", "name": "Plaza", "topic": "De todo", "join_rule": "public"},
		}})
	case r.Method == http.MethodPut && strings.Contains(p, "/state/"):
		raw, _ := io.ReadAll(r.Body)
		tipo := p[strings.LastIndex(p, "/")+1:]
		f.cambios = append(f.cambios, tipo+" "+strings.TrimSpace(string(raw)))
		if tipo == f.fallaEstado {
			w.WriteHeader(http.StatusForbidden)
			responder(map[string]string{"errcode": "M_FORBIDDEN", "error": "nivel"})
			return
		}
		responder(map[string]string{"event_id": "$estado"})
	case r.Method == http.MethodPut && strings.HasPrefix(p, "/_matrix/client/v3/directory/list/room/"):
		raw, _ := io.ReadAll(r.Body)
		f.cambios = append(f.cambios, "directorio "+strings.TrimSpace(string(raw)))
		// Synapse, de serie, solo deja tocar el directorio a sus administradores.
		w.WriteHeader(http.StatusForbidden)
		responder(map[string]string{"errcode": "M_FORBIDDEN", "error": "directorio"})
	case strings.HasPrefix(p, "/_matrix/client/v3/join/"):
		f.unidas = append(f.unidas, strings.TrimPrefix(p, "/_matrix/client/v3/join/"))
		responder(map[string]string{"room_id": "!plaza:ejemplo.org"})
	case strings.HasPrefix(p, "/_matrix/client/v3/profile/"):
		if strings.HasSuffix(p, otroMx) {
			responder(map[string]string{"displayname": "Luis"})
			return
		}
		w.WriteHeader(http.StatusNotFound)
		responder(map[string]string{"errcode": "M_NOT_FOUND"})
	case p == "/_matrix/client/v3/user_directory/search":
		responder(map[string]any{"results": []any{map[string]string{"user_id": otroMx, "display_name": "Luis"}}})
	case p == "/_matrix/media/v3/upload":
		raw, _ := io.ReadAll(r.Body)
		if f.medios == nil {
			f.medios = map[string][]byte{}
		}
		id := "m" + string(rune('0'+len(f.medios)))
		f.medios[id] = raw
		if r.URL.Query().Get("filename") == "" || r.Header.Get("Content-Type") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		responder(map[string]string{"content_uri": "mxc://ejemplo.org/" + id})
	case strings.HasPrefix(p, "/_matrix/client/v1/media/") && f.viejaAPI:
		w.WriteHeader(http.StatusNotFound)
		responder(map[string]string{"errcode": "M_UNRECOGNIZED"})
	case strings.HasPrefix(p, "/_matrix/client/v1/media/download/ejemplo.org/"), strings.HasPrefix(p, "/_matrix/media/v3/download/ejemplo.org/"):
		i := strings.LastIndex(p, "/")
		_, _ = w.Write(f.medios[p[i+1:]])
	default:
		f.mu.Unlock()
		f.servidorFalso.ServeHTTP(w, r)
		f.mu.Lock()
	}
}

func nuevaMatrixAcciones(t *testing.T) (*accionesFalso, *Matrix) {
	base, _ := nuevoFalso(t)
	f := &accionesFalso{servidorFalso: base}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	m := NuevaMatrix(srv.URL, yoMx, "tok", srv.Client())
	if _, _, err := m.Canales(context.Background()); err != nil {
		t.Fatal(err)
	}
	return f, m
}

func TestMatrixCrearSalaYDirecto(t *testing.T) {
	ctx := context.Background()
	f, m := nuevaMatrixAcciones(t)
	c, err := m.CrearCanal(ctx, "Proyecto", "El tema", true)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Proyecto" || c.Kind != "private" || c.Topic != "El tema" {
		t.Fatalf("canal creado: %+v", c)
	}
	if f.creadas[0]["preset"] != "private_chat" || f.creadas[0]["topic"] != "El tema" {
		t.Fatalf("createRoom: %v", f.creadas[0])
	}
	if _, ok := f.creadas[0]["initial_state"]; ok {
		t.Fatal("no se pide cifrado")
	}
	// La sala nueva se puede abrir antes del siguiente /sync.
	if _, err := m.Mensajes(ctx, c.ID, time.Time{}, 50); err != nil {
		t.Fatalf("la sala recién creada no se abre: %v", err)
	}

	d, err := m.AbrirDirecto(ctx, []string{otroMx})
	if err != nil {
		t.Fatal(err)
	}
	if d.Kind != "direct" || len(d.PeerSubs) != 1 || d.PeerSubs[0] != otroMx {
		t.Fatalf("directo: %+v", d)
	}
	if f.creadas[1]["is_direct"] != true || f.creadas[1]["preset"] != "trusted_private_chat" {
		t.Fatalf("createRoom del directo: %v", f.creadas[1])
	}
	if got := f.directo[otroMx]; len(got) != 1 || got[0] != d.ID {
		t.Fatalf("m.direct: %v", f.directo)
	}
	// El segundo se reutiliza.
	otra, err := m.AbrirDirecto(ctx, []string{otroMx})
	if err != nil || otra.ID != d.ID || len(f.creadas) != 2 {
		t.Fatalf("el directo no se reutiliza: %+v %v (%d creadas)", otra, err, len(f.creadas))
	}
	if _, err := m.AbrirDirecto(ctx, []string{"luis"}); err == nil {
		t.Fatal("un nombre sin servidor no es un usuario de Matrix")
	}
}

func TestMatrixPersonasInvitarYExplorar(t *testing.T) {
	ctx := context.Background()
	f, m := nuevaMatrixAcciones(t)
	g, err := m.Gente(ctx)
	if err != nil || len(g) != 1 || g[0].Subject != otroMx || g[0].Name != "Luis" {
		t.Fatalf("gente: %+v %v", g, err)
	}
	p, err := m.Resolver(ctx, otroMx)
	if err != nil || p.UserID != otroMx || p.Name != "Luis" {
		t.Fatalf("resolver por mxid: %+v %v", p, err)
	}
	if _, err := m.Resolver(ctx, "@nadie:ejemplo.org"); !errors.Is(err, ErrNoEncontrada) {
		t.Fatalf("quien no existe: %v", err)
	}
	if p, err := m.Resolver(ctx, "lu"); err != nil || p.UserID != otroMx {
		t.Fatalf("resolver en el directorio: %+v %v", p, err)
	}
	mb, err := m.Anadir(ctx, salaClara, "@eva:ejemplo.org")
	if err != nil || !mb.Pending || f.invites[0] != "@eva:ejemplo.org" {
		t.Fatalf("invitar: %+v %v %v", mb, err, f.invites)
	}
	cs, err := m.Explorar(ctx, "")
	if err != nil || len(cs) != 1 || cs[0].ID != "!plaza:ejemplo.org" {
		t.Fatalf("explorar (sin las salas en las que ya se está): %+v %v", cs, err)
	}
	c, err := m.Unirse(ctx, cs[0].ID)
	if err != nil || c.ID != "!plaza:ejemplo.org" || len(f.unidas) != 1 {
		t.Fatalf("unirse: %+v %v", c, err)
	}
}

func TestMatrixAdjuntosIdaYVuelta(t *testing.T) {
	for _, vieja := range []bool{false, true} {
		ctx := context.Background()
		f, m := nuevaMatrixAcciones(t)
		f.viejaAPI = vieja
		datos := []byte("\x89PNG falso")
		fs := []Fichero{
			{Nombre: "foto.png", Tipo: "image/png", Tamano: int64(len(datos)), Abrir: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(datos)), nil }},
			{Nombre: "acta.pdf", Tipo: "application/pdf", Tamano: 3, Abrir: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("pdf")), nil }},
		}
		msg, err := m.EnviarFicheros(ctx, salaClara, "", "mirad", fs)
		if err != nil {
			t.Fatal(err)
		}
		if len(msg.Attachments) != 1 || msg.Attachments[0].Name != "foto.png" || msg.Body != "mirad" || msg.Attachments[0].ContentType != "image/png" {
			t.Fatalf("mensaje con adjunto: %+v", msg)
		}
		f.servidorFalso.mu.Lock()
		env := f.enviados
		f.servidorFalso.mu.Unlock()
		if len(env) != 2 || env[0]["msgtype"] != "m.image" || env[1]["msgtype"] != "m.file" || env[0]["filename"] != "foto.png" || env[1]["body"] != "acta.pdf" {
			t.Fatalf("eventos mandados: %v", env)
		}
		rc, err := m.Bajar(ctx, salaClara, msg.Attachments[0].FileID, false)
		if err != nil {
			t.Fatalf("bajar (API vieja %v): %v", vieja, err)
		}
		got, _ := io.ReadAll(rc)
		rc.Close()
		if !bytes.Equal(got, datos) {
			t.Fatalf("bajado %q", got)
		}
		if _, err := m.Bajar(ctx, salaClara, "https://otro/sitio", false); err == nil {
			t.Fatal("solo mxc://")
		}
	}
	// En una sala cifrada no se manda nada.
	_, m := nuevaMatrixAcciones(t)
	if _, err := m.EnviarFicheros(context.Background(), salaCifrada, "", "", []Fichero{{Nombre: "x"}}); !errors.Is(err, ErrSalaCifrada) {
		t.Fatalf("sala cifrada: %v", err)
	}
}

func TestMatrixLeeAdjuntosYHilos(t *testing.T) {
	s := &salaMx{id: salaClara, miembros: map[string]string{}, reacciones: map[string]reaccionMx{}}
	m := NuevaMatrix("https://x", yoMx, "tok", nil)
	raw, _ := json.Marshal(map[string]any{"msgtype": "m.file", "body": "informe.pdf", "url": "mxc://x/abc", "info": map[string]any{"mimetype": "application/pdf", "size": 42}})
	_, msg, ok := m.aplicar(s, eventoMx{Tipo: "m.room.message", ID: "$f", Remite: otroMx, Hora: 1, Contenid: raw}, false)
	if !ok || msg.Body != "" || len(msg.Attachments) != 1 || !igualAdjunto(msg.Attachments[0], api.RoomsAttachment{FileID: "mxc://x/abc", Name: "informe.pdf", ContentType: "application/pdf", SizeBytes: 42}) {
		t.Fatalf("adjunto leído: %+v", msg)
	}
	raw, _ = json.Marshal(map[string]any{"msgtype": "m.text", "body": "respuesta", "m.relates_to": map[string]any{"rel_type": "m.thread", "event_id": "$f"}})
	m.aplicar(s, eventoMx{Tipo: "m.room.message", ID: "$r", Remite: yoMx, Hora: 2, Contenid: raw}, false)
	m.salas[salaClara] = s
	hs, _ := m.MisHilos(context.Background())
	if len(hs) != 1 || hs[0].Root.ID != "$f" || hs[0].Root.ThreadParticipants[0].Sub != Yo {
		t.Fatalf("hilos: %+v", hs)
	}
}

// raizConHilo es una raíz de GET /threads: el evento con el resumen de su hilo.
func raizConHilo(raiz map[string]any, ultimo string, hora int64, cuenta int, participo bool) map[string]any {
	resp := ev("m.room.message", raiz["event_id"].(string)+"-ultima", ultimo, hora, map[string]any{
		"msgtype": "m.text", "body": "la última", "m.relates_to": map[string]any{"rel_type": "m.thread", "event_id": raiz["event_id"]},
	})
	raiz["unsigned"] = map[string]any{"m.relations": map[string]any{"m.thread": map[string]any{
		"latest_event": resp, "count": cuenta, "current_user_participated": participo,
	}}}
	return raiz
}

// TestMatrixHilosDeAntesDeLoCargado: «Hilos» trae del servidor (GET /threads con
// include=participated, Matrix 1.4) los hilos en los que quien mira escribió aunque
// empezaran antes de lo cargado, con cuántas respuestas tienen, cuándo fue la última y
// quién la escribió; uno que también está cargado sale una vez, con lo más nuevo de los
// dos; y la sala cuyo servidor no tiene /threads deja lo cargado. VISTO EN ROJO con el
// MisHilos de antes (solo lo cargado: no salía «$vieja»), uniendo con un append (salía
// dos veces «$hola») y sin el current_user_participated (en «$vieja», en la que solo
// escribió Luis lo último, quien mira no participaba y «Hilos» la habría quitado).
func TestMatrixHilosDeAntesDeLoCargado(t *testing.T) {
	ctx := context.Background()
	f, srv := nuevoFalso(t)
	f.hilos = map[string][]any{salaClara: {
		raizConHilo(ev("m.room.message", "$vieja", otroMx, 500, map[string]any{"msgtype": "m.text", "body": "¿quién trae el pastel?"}), otroMx, 2600, 7, true),
		raizConHilo(ev("m.room.message", "$hola", otroMx, 3000, map[string]any{"msgtype": "m.text", "body": "hola Ana"}), otroMx, 3250, 3, true),
	}}
	m := NuevaMatrix(srv.URL, yoMx, "tok", srv.Client())
	if _, _, err := m.Canales(ctx); err != nil {
		t.Fatal(err)
	}
	// Una respuesta de quien mira a «$hola», ya cargada y más nueva que la del servidor.
	raw, _ := json.Marshal(map[string]any{"msgtype": "m.text", "body": "¡hola!", "m.relates_to": map[string]any{"rel_type": "m.thread", "event_id": "$hola"}})
	m.mu.Lock()
	m.aplicar(m.salas[salaClara], eventoMx{Tipo: "m.room.message", ID: "$mia", Remite: yoMx, Hora: 3300, Contenid: raw}, false)
	m.mu.Unlock()

	hs, err := m.MisHilos(ctx)
	if err != nil || len(hs) != 2 {
		t.Fatalf("hilos: %+v %v; quiero «$vieja» y «$hola», una vez cada uno", hs, err)
	}
	slices.SortFunc(hs, func(a, b api.RoomsThreadSummary) int { return strings.Compare(a.Root.ID, b.Root.ID) })
	hola, vieja := hs[0], hs[1]
	if vieja.Root.ID != "$vieja" || vieja.Root.Body != "¿quién trae el pastel?" || vieja.Root.ChannelID != salaClara || vieja.Root.ReplyCount != 7 ||
		!vieja.LastActivity.Equal(time.UnixMilli(2600)) || !participa(vieja.Root.ThreadParticipants, Yo) || !participa(vieja.Root.ThreadParticipants, otroMx) {
		t.Errorf("el hilo de antes de lo cargado: %+v", vieja)
	}
	if hola.Root.ID != "$hola" || hola.Root.ReplyCount != 3 || !hola.LastActivity.Equal(time.UnixMilli(3300)) ||
		!participa(hola.Root.ThreadParticipants, Yo) || !participa(hola.Root.ThreadParticipants, otroMx) {
		t.Errorf("el hilo cargado y del servidor: %+v", hola)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if q := f.pedidosHilos[salaClara]; q != "include=participated&limit=20" {
		t.Errorf("la consulta de /threads es %q", q)
	}
	if _, ok := f.pedidosHilos[salaCifrada]; !ok {
		t.Error("no se ha preguntado por la sala cifrada, que también puede tener hilos")
	}
}

func igualAdjunto(a, b api.RoomsAttachment) bool {
	return a.FileID == b.FileID && a.Name == b.Name && a.ContentType == b.ContentType && a.SizeBytes == b.SizeBytes
}

// salaConEstado mete en la cuenta una sala con ese estado, como la traería /sync.
func salaConEstado(t *testing.T, m *Matrix, id string, estados ...map[string]any) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"state": map[string]any{"events": estados}})
	if err != nil {
		t.Fatal(err)
	}
	var s salaSync
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.aplicarSala(id, s, "s1")
	m.mu.Unlock()
}

// Cerrar una sala pública desde Sytue Office. Se ofrece solo donde el nivel de quien
// mira alcanza a lo que hay que cambiar (o, sin power_levels, a quien la creó); la
// historia legible por cualquiera se cierra ANTES que la entrada; el directorio que el
// servidor no deja tocar no lo hace fallar; una sala que ya no era pública no pide
// nada; y si el servidor dice que no, sigue pública. Notas no lo ofrece.
//
// VISTO EN ROJO (2026-12-06): sin mirar el nivel de history_visibility, se ofrecía en
// el mirador; sin el caso de quien la creó, no se ofrecía en la vieja; con la entrada
// cerrada antes que la historia, falló el orden de los cambios; y con el directorio
// haciendo fallar el cierre, el 403 de Synapse dejó la plaza sin cerrar.
func TestMatrixCerrarSalaPublica(t *testing.T) {
	ctx := context.Background()
	a, n, f := agregadorConMatrix(t)
	p, err := a.prov("mx1")
	if err != nil {
		t.Fatal(err)
	}
	m := p.(*Matrix)
	publica := estado("m.room.join_rules", "", map[string]any{"join_rule": "public"})
	legible := estado("m.room.history_visibility", "", map[string]any{"history_visibility": "world_readable"})
	poderes := func(yo int) map[string]any {
		return estado("m.room.power_levels", "", map[string]any{
			"users": map[string]any{yoMx: yo, otroMx: 100}, "state_default": 50,
			"events": map[string]any{"m.room.history_visibility": 100},
		})
	}
	creada := estado("m.room.create", "", map[string]any{})
	creada["sender"] = yoMx
	salaConEstado(t, m, "!plaza:ejemplo.org", publica, legible, poderes(100))
	salaConEstado(t, m, "!mirador:ejemplo.org", publica, legible, poderes(50))
	salaConEstado(t, m, "!foro:ejemplo.org", publica, poderes(0))
	salaConEstado(t, m, "!vieja:ejemplo.org", publica, creada)

	ofrece := map[string]bool{
		"!plaza:ejemplo.org": true, "!mirador:ejemplo.org": false, "!foro:ejemplo.org": false,
		"!vieja:ejemplo.org": true, salaClara: false,
	}
	for sala, quiero := range ofrece {
		if got := a.PuedeHacerPrivado(IDCanal("mx1", sala)); got != quiero {
			t.Errorf("¿se ofrece cerrar %s? %v, y debía %v", sala, got, quiero)
		}
	}
	notas, _, _ := n.Canales(ctx)
	if a.PuedeHacerPrivado(IDCanal(CuentaNotas, notas[0].ID)) {
		t.Error("Notas ofrece cerrar un canal")
	}
	if _, err := a.MakeChannelPrivate(ctx, IDCanal(CuentaNotas, notas[0].ID)); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("cerrar en Notas: %v", err)
	}

	plaza := IDCanal("mx1", "!plaza:ejemplo.org")
	c, err := a.MakeChannelPrivate(ctx, plaza)
	if err != nil || c.Kind != "private" || c.ID != plaza {
		t.Fatalf("cerrar la plaza: %+v, %v", c, err)
	}
	quiero := []string{
		`m.room.history_visibility {"history_visibility":"shared"}`,
		`m.room.join_rules {"join_rule":"invite"}`,
		`directorio {"visibility":"private"}`,
	}
	if !slices.Equal(f.cambios, quiero) {
		t.Fatalf("cambios al cerrar: %q", f.cambios)
	}
	if a.PuedeHacerPrivado(plaza) {
		t.Error("cerrada, se sigue ofreciendo")
	}

	f.cambios = nil
	if c, err := a.MakeChannelPrivate(ctx, IDCanal("mx1", salaClara)); err != nil || c.Kind != "private" || len(f.cambios) != 0 {
		t.Fatalf("una sala que no era pública: %+v, %v, %q", c, err, f.cambios)
	}

	f.fallaEstado = "m.room.join_rules"
	vieja := IDCanal("mx1", "!vieja:ejemplo.org")
	if _, err := a.MakeChannelPrivate(ctx, vieja); err == nil {
		t.Fatal("el M_FORBIDDEN del servidor no llega")
	}
	if !a.PuedeHacerPrivado(vieja) || slices.Contains(f.cambios, `directorio {"visibility":"private"}`) {
		t.Fatalf("tras el no del servidor la sala no sigue pública: %q", f.cambios)
	}
}
