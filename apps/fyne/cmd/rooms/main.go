// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command rooms abre Sytue Rooms en una ventana de verdad.
//
// Es SU PROPIA aplicación, como en la web es su propio subdominio: un binario
// instalable por producto (`docs/CONVENTIONS.md` §13.6). Ir a otro producto de la
// suite no es una pantalla de aquí, es invocar a su aplicación por el esquema de URL
// que declara su `FyneApp.toml`.
//
// Para VERLA hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es
// `go test ./apps/rooms/...`, que pinta lo mismo con el pintor de software y compara
// los píxeles contra lo medido en producción.
// paridad-web: apps/frontend/apps/rooms/src/pages/auth/matrix/callback.astro
package main

import (
	"context"
	"net/url"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	_ "time/tzdata" // la hora local de la ficha de una persona, también en Windows

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/rooms"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"

	"git.sytue.eu/sytue/one/apps/fyne/apps/rooms"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/altavoz"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

func init() { catalogos.Registrar("rooms", catalogos.Rooms) }

func main() {
	a := local.NuevaApp("")
	if sincuenta.Correr(a, enlocal.Ejecutar) {
		return // sin cuenta de Sytue: todo en este equipo (ADR 0116)
	}
	a.Settings().SetTheme(tema.Sytue{})

	// La sesión, la apariencia y el idioma son TRANSVERSALES a las trece apps: esto lo
	// lee de donde lo dejó la última que lo tocó. `Abrir` no habla con la red.
	s := sesion.Abrir(a, "")
	// El cromo «papel» de toda la suite (ADR 0080). Aquí y no en `sesion.Abrir`: las
	// pruebas que abren sesión comprueban también el cromo de color.
	tema.ElegirCromo(tema.CromoPapel)

	// El idioma lo decide el SISTEMA, igual que en la web lo decide el middleware:
	// nunca se detecta dentro de una vista. Uno que la suite no sirva cae al inglés.
	l := s.Idioma()
	t, err := rooms.Traductor(l)
	if err != nil {
		panic(err) // el catálogo va embebido: si falla, es un error de compilación
	}

	p := rooms.NuevaPantalla(t, l)
	// Los datos: el mismo servicio que la web, con la sesión transversal. Se arranca
	// en cuanto hay alguien dentro; sin sesión, la barra enseña «Iniciar sesión» y «Usar
	// sin cuenta», como en las demás apps: nadie entra sin pedirlo (ADR 0116).
	base := api.NewRooms(s.URL("rooms"), s.Sesion, s.ClienteConAviso(nil))
	// El widget nativo lo lee su propia Fuente (nunca descifra) y se vuelve a publicar
	// tras cada escritura de Rooms y con lo que traiga el WebSocket.
	s.PublicadorWidget(s.FuenteWidget(t))
	var secure *rooms.Cifrado
	// Los mensajes del primer canal se piden a la vez que se abre el dispositivo: esperan
	// a que acabe, y así salen descifrados de una vez.
	content := mx.NewRoomsService(base, func(ctx context.Context) (*mx.Client, error) {
		return secure.ClienteAlAbrir(ctx, 10*time.Second)
	})
	sala := rooms.NuevaSala(p, content, "")
	sala.AlCambiarDatos = s.AvisarWidget
	store, storeErr := ajustes.Carpeta()
	secure = rooms.NuevoCifrado(sala, base, mx.Config{SytueApex: s.Apex(), StoreDir: filepath.Join(store, "rooms-matrix"), DeviceName: "Sytue Rooms · " + runtime.GOOS}, func(target string) error { return api.AbrirFuera(a, target) })
	// La clave de desbloqueo de Sytue ID abre el cifrado sin preguntar (ADR 0084).
	secure.ConSesion(s)
	if storeErr != nil {
		secure.Base.StoreDir = ""
	}
	secure.Login = func(ctx context.Context, cfg mx.Config) (*mx.Client, error) {
		if runtime.GOOS == "ios" || runtime.GOOS == "android" || (runtime.GOOS == "darwin" && escritorio.DeTienda) {
			return mx.LoginNative(ctx, cfg, base, s.MatrixBrowserReturn)
		}
		return mx.Login(ctx, cfg, func(target string) error {
			opened := make(chan error, 1)
			fyne.Do(func() { opened <- api.AbrirFuera(a, target) })
			select {
			case err := <-opened:
				return err
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	secure.AlEvento = sala.EventoCifrado
	sala.Cifrado = secure
	p.Lateral.TieneCifrado = true
	sala.Apex = s.Apex()
	sala.Org = s.Sesion.Organizacion
	sala.CuentasApps = api.NewIntegraciones(s.URL("integrations"), s.Sesion, nil)
	sala.AutorizarApp = func(ctx context.Context, template, instance string) (string, error) {
		return s.AutorizarApp(ctx, sala.CuentasApps, template, instance, "native-rooms")
	}
	sala.AutorizarAppNueva = func(ctx context.Context, template string) (string, error) {
		return s.AutorizarAppNueva(ctx, sala.CuentasApps, template, "native-rooms")
	}
	sala.AutorizarCanalesTeams = func(ctx context.Context, instance string) (string, error) {
		return s.AutorizarCanalesTeams(ctx, sala.CuentasApps, instance)
	}
	sala.AutorizarConversaciones = func(ctx context.Context, provider, instance string) (string, error) {
		return s.AutorizarConversaciones(ctx, sala.CuentasApps, provider, instance)
	}
	sala.AutorizarReunion = func(ctx context.Context, provider, instance string) (string, error) {
		return s.AutorizarReunion(ctx, sala.CuentasApps, provider, instance)
	}
	sala.GeneracionSesion = func() string { return s.Estado().GeneracionSesion }
	p.Lateral.TieneConversaciones = true
	// Server AI has no access to encrypted Rooms message content.
	sala.Almacen = s.PorPersona()
	sala.Presencias = s.Hub.Presencias
	sala.Directorio = api.NewDirectorio(s.URL("id"), s.Sesion, nil).AgendaEntera
	sala.PrefsAviso, sala.PonerPrefAviso = s.Hub.NotificationPrefs, s.Hub.SetNotificationPref
	sala.Ficheros = content
	// «Guardar en Drive»: el servicio no puede copiar lo que no puede leer. Se cifra aquí
	// para el Drive de la bóveda, que se abre al pulsarlo (cifrado.DriveOficina).
	driveBoveda := cifrado.NuevoDriveOficina(s, a, nil, func(key string) string { return t.T(key, nil) })
	sala.GuardarEnMiDrive = func(ctx context.Context, nombre, tipo string, datos []byte) (string, error) {
		cuenta, err := cifrado.CuentaDeAhora(ctx, s)
		if err != nil {
			return "", err
		}
		drive, err := driveBoveda.Abierto(ctx, cuenta)
		if err != nil {
			return rooms.MotivoDrive(err), err
		}
		_, err = drive.GuardarAdjunto(ctx, nombre, tipo, datos)
		return "", err
	}
	sala.ElegirFicheros, sala.Revelar, sala.AbrirFichero = ficheros.Elegir, ficheros.Revelar, ficheros.Abrir
	// La llamada NATIVA (ADR 0046 enmendado): el mismo SFU y el mismo token que la web,
	// con la tarjeta de sonido del sistema. El micrófono se pide al abrir la antesala.
	// Sin ella (js/wasm, que solo se compila para comprobar tipos) Conectar se queda nil y
	// la llamada se abre en la web.
	if llamada.Disponible {
		sala.Conectar = func(ctx context.Context, call api.RoomsCall, o llamada.Opciones) (rooms.EnCurso, error) {
			o.Audio = sala.ConMedidor(altavoz.Sistema{Micro: sala.MicroElegido, Altavoz: sala.AltavozElegido})
			return secure.ConectarLlamada(ctx, call, o, func(u, token string, opciones llamada.Opciones) (rooms.EnCurso, error) {
				return llamada.Entrar(u, token, opciones)
			})
		}
		// El timbre de una llamada entrante, solo por el altavoz (sin micrófono) y por el
		// elegido en «Dispositivos», que es por donde se va a oír la llamada.
		sala.Timbre = func() func() {
			return llamada.SonarTimbre(altavoz.Sistema{Altavoz: sala.AltavozElegido})
		}
		sala.SonarAviso = func() {
			llamada.SonarAviso(altavoz.Sistema{Altavoz: sala.AltavozElegido, Aviso: true})
		}
		sala.AudioDe = func(micro, alt string) llamada.Dispositivo {
			return altavoz.Sistema{Micro: micro, Altavoz: alt}
		}
		sala.Dispositivos = func() (micros, altavoces, camaras []rooms.Opcion) {
			ms, as := altavoz.Dispositivos()
			for _, d := range ms {
				micros = append(micros, rooms.Opcion{ID: d.ID, Nombre: d.Nombre})
			}
			for _, d := range as {
				altavoces = append(altavoces, rooms.Opcion{ID: d.ID, Nombre: d.Nombre})
			}
			for _, d := range camara.Dispositivos() {
				camaras = append(camaras, rooms.Opcion{ID: d.ID, Nombre: d.Nombre})
			}
			return micros, altavoces, camaras
		}
		sala.Camara = func() (camara.Fuente, error) {
			p := camara.PedidoPorOmision
			p.ID = sala.CamaraElegida
			return camara.Abrir(p)
		}
		// Compartir la pantalla en escritorio y en Android (MediaProjection). En iOS pide
		// una extensión de ReplayKit que `fyne package` no construye (docs/roadmap.md), y
		// un botón que falla no se ofrece.
		if camara.PantallaDisponible {
			camara.TextoAvisoPantalla = t.T("meet.shareScreen", nil)
			sala.Pantalla = camara.AbrirPantalla
		}
	}
	sala.PedirMicro = altavoz.PedirMicro
	sala.AlPonerPresencia, sala.AlPonerEstado = s.PonerPresencia, s.PonerEstado
	ctx := context.Background()
	arrancada := false
	identidad := ""
	// Al volver a la app se relee lo que pudo cambiar en otro dispositivo (la pausa).
	s.AlVolver(func() {
		if arrancada {
			sala.EnPrimerPlano()
		}
	})
	// Y al dejarla, lo que llegue al canal abierto suma al icono: nadie lo está leyendo.
	s.AlFondo(func() {
		if arrancada {
			sala.EnSegundoPlano()
		}
	})
	secure.AlLista = func(sessionCtx context.Context) {
		if !arrancada {
			arrancada = true
			sala.Arrancar(sessionCtx)
			return
		}
		fyne.Do(func() {
			sala.RecargarMensajes()
			p.Refrescar()
		})
	}
	arrancar := func(e sesion.Estado) {
		p.Lateral.Presencia, p.Lateral.EstadoPersonal = rooms.PresenciaDe(e.Presencia), e.Mensaje
		p.Lateral.EstadoCaduca = e.MensajeCaduca
		if !e.Dentro() {
			if identidad != "" {
				sala.MandarBorrados() //nolint:contextcheck // Lo que se dijo borrado tiene que salir antes de soltar las claves.
				secure.Salir()        //nolint:contextcheck // Matrix revocation must finish after the Sytue session was canceled.
				content.Forget()
				sala.Olvidar() //nolint:contextcheck // Ídem: lo pendiente sale aunque la sesión acabe.
			}
			identidad = ""
			arrancada = false
			p.Refrescar()
			return
		}
		actual := e.Sujeto + "\x00" + s.Sesion.Organizacion()
		if actual == identidad {
			secure.NotificarClave() //nolint:contextcheck // Solo repinta: las acciones del aviso usan la vida del dispositivo, no la de este cambio de sesión.
			p.Refrescar()
			return
		}
		sala.MandarBorrados() //nolint:contextcheck // Ídem.
		secure.Cerrar()       //nolint:contextcheck // Closing invalidates the previous device lifecycle before a new session starts.
		content.Forget()
		sala.Olvidar() //nolint:contextcheck // Ídem.
		identidad = actual
		sala.Yo = e.Sujeto
		arrancada = true
		sala.Arrancar(ctx)
		secure.Iniciar(ctx, e.Sujeto, s.Sesion.Organizacion())
		go func() {
			if r, err := s.Sesion.Reclamos(ctx); err == nil {
				admin := slices.Contains(r.Roles, "owner") || slices.Contains(r.Roles, "admin")
				fyne.Do(func() {
					if identidad == actual {
						sala.AdminOrg = admin
					}
				})
			}
		}()
	}
	s.AlCambiar(arrancar)
	// «Compartir en Rooms» de otra app (Drive, Mail…) llega por el esquema
	// (`sytue-rooms:/share?…`, `api.RutaCompartir`): es una ruta PROPIA, no un fichero
	// que abrir ni un destino que no existe.
	s.RutaPropia(func(u *url.URL) bool {
		_, ok := api.LeerCompartir(u)
		_, _, esCanal := api.LeerCanal(u)
		_, esReunion := api.LeerReunion(s.Apex(), u)
		_, esWhatsApp := api.LeerRetornoWhatsApp(u)
		return ok || esCanal || esReunion || api.LeerServicioRooms(u) != "" || api.LeerDenuncias(u) || esWhatsApp || api.LeerInvitacionesRooms(u) ||
			api.LeerAccion("rooms", u) == "create"
	})
	s.AlAbrirURL(func(u *url.URL) {
		if instance, ok := api.LeerRetornoWhatsApp(u); ok {
			sala.ReanudarWhatsApp(instance)
		}
		if c, ok := api.LeerCompartir(u); ok {
			fyne.Do(func() { sala.Compartir(c) })
		}
		// El aviso de una mención o de un mensaje directo abre el canal en el mensaje.
		if canal, mensaje, ok := api.LeerCanal(u); ok {
			fyne.Do(func() { sala.IrAEnlace(canal, mensaje) })
		}
		if destino := api.LeerDestinoServicioRooms(u); destino.Servicio != "" {
			fyne.Do(func() { sala.AbrirServicioPorEnlace(destino) })
		}
		// El aviso de una denuncia abre la cola de quien modera.
		if api.LeerDenuncias(u) {
			fyne.Do(sala.AbrirDenunciasPorEnlace)
		}
		// El aviso de una invitación de otra organización abre la lista (COM-15).
		if api.LeerInvitacionesRooms(u) {
			fyne.Do(sala.AbrirInvitacionesPorEnlace)
		}
		// «Nuevo canal» del lanzador de Sytue One abre el formulario, y nada más.
		if api.LeerAccion("rooms", u) == "create" {
			fyne.Do(sala.AbrirCrearCanalPorEnlace)
		}
		// El enlace de una reunión entra en su llamada: por el App Link de Android, el
		// Universal Link de iOS o la página de la web, que abre la app en escritorio.
		// Con la app cerrada llega aquí igual (la sesión lo guarda hasta apuntarse).
		if id, ok := api.LeerReunion(s.Apex(), u); ok {
			clave := api.ClaveDeReunion(u)
			fyne.Do(func() { sala.EntrarPorEnlace(id, clave) })
		}
	})
	// El título de la ventana es el NOMBRE DEL PRODUCTO y sale de `FyneApp.toml`, no
	// del catálogo: una marca no se traduce y no tiene clave en la web.
	//
	// `Metadata()` devuelve un VALOR (`fyne.AppMetadata`), no un puntero: compararlo
	// con nil no compila. Se ve con `GOOS=js GOARCH=wasm go build ./cmd/...`, que
	// type-chequea sin CGO (no es un destino que sostengamos: es la forma barata de
	// mirar, porque el piloto no puede construir los `cmd/`).
	nombre := "Sytue Rooms"
	if m := fyne.CurrentApp().Metadata(); m.Name != "" {
		nombre = m.Name
	}
	w := a.NewWindow(nombre)
	w.SetPadded(false)
	barra := ui.NuevaBarraSuite(t, s, iconos.Rooms)
	// El icono lleva los no leídos de la sala —el «(3)» del título en la web—, no solo
	// las menciones y directos que cuentan los avisos del Hub.
	sala.AlCambiarNoLeidos = barra.PonerInsignia
	// «Pausar avisos»: mientras dure, los de Rooms no salen al sistema.
	barra.CallarAvisosSi(sala.AvisosEnPausa)
	// La llamada entrante con la ventana sin foco sale también al sistema; pulsarla trae
	// la ventana, donde esperan «Contestar» y «Rechazar».
	sala.AvisarSistema = func(titulo, cuerpo string) {
		go s.AvisarSistema(titulo, cuerpo, func() { fyne.Do(w.RequestFocus) })
	}
	sala.AvisarExterno = func(servicio, titulo, cuerpo string, desde time.Time, abrir func()) {
		if barra.RecibioAvisoExterno(servicio, desde) {
			return
		}
		go s.AvisarSistema(titulo, cuerpo, func() {
			fyne.Do(func() {
				w.RequestFocus()
				abrir()
			})
		})
	}
	sala.LlamarAtencion = func() { ventana.LlamarAtencion(w) }
	// «Responder» y «Marcar como leída» en el propio aviso. Con la sala sin arrancar —la
	// bóveda cerrada—, pulsar el botón abre el canal, como pulsar el aviso.
	for _, tipo := range []string{"rooms.message", "rooms.mention"} {
		barra.AlActuarEnAviso(tipo, func(n api.HubNotification, accion, texto string) bool {
			u, err := api.EnLaApp("rooms", n.URL)
			if err != nil || !arrancada {
				return false
			}
			canal, _, ok := api.LeerCanal(u)
			return ok && sala.DesdeAviso(canal, accion, texto, w.RequestFocus)
		})
	}
	w.SetContent(barra.Montar(driveBoveda.Envolver(p.Objeto())))
	barra.PonerMenu(w, "rooms", t)
	sala.Atajos(w.Canvas())
	// Soltar sobre la ventana, como el `onDrop` del compositor de la web: los ficheros se
	// adjuntan al canal abierto y el texto o el enlace entra en la caja. Mientras hay
	// ficheros encima, la caja dice «Suelta para adjuntar».
	w.SetOnDropped(sala.Soltado)
	soltar.AlArrastrar(w, sala.Arrastrando)
	soltar.AlSoltar(w, func(x soltar.Soltado) { sala.SoltarTexto(x.ComoTexto(), x.Posicion) })
	ventana.Recordar(w, ventana.Principal, fyne.NewSize(1280, 744))
	ventana.Teclas(w)
	ventana.PonerAccionesRapidas(a, "rooms", false, t)
	s.Arrancar(ctx)
	// Con interfaz: lanzada por iOS solo para el widget, ni sala ni Matrix.
	s.CuandoHayaEscena(func() {
		if e := s.Estado(); e.Dentro() {
			arrancar(e)
		}
	})
	w.SetOnClosed(func() {
		sala.MandarBorrados() //nolint:contextcheck // Lo que se dijo borrado tiene que salir antes de soltar las claves.
		driveBoveda.Close()
		secure.Cerrar() //nolint:contextcheck // Closing invalidates the previous device lifecycle before a new session starts.
		content.Forget()
		sala.Olvidar()
	})
	w.ShowAndRun()
}
