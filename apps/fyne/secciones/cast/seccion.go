// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package cast es Sytue Cast como sección (`apps/fyne/conjunto`): lo que era
// `cmd/cast/main.go` menos lo que es del proceso. `cmd/cast` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
package cast

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/cast"
	"git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/altavoz"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/cast"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateCast "git.sytue.eu/sytue/one/apps/nucleo/cast"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// anchoInicial es el ancho con el que Cast calcula su primera rejilla.
const anchoInicial = 1280

func init() { catalogos.Registrar("cast", catalogos.Cast) }

// Seccion es Sytue Cast.
var Seccion = conjunto.Seccion{
	Producto:  "cast",
	Marca:     iconos.Cast,
	Traductor: cast.Traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// extensionesOriginal son las que Cast acepta al subir (api.CastExtensionesOriginal),
// sin el punto, que es como las pide el selector.
func extensionesOriginal() []string {
	out := make([]string, len(api.CastExtensionesOriginal))
	for i, e := range api.CastExtensionesOriginal {
		out[i] = strings.TrimPrefix(e, ".")
	}
	return out
}

func configurarLlamadaCast(p *cast.App) {
	if !llamada.Disponible {
		return
	}
	p.Audio = altavoz.Sistema{}
	p.Conectar = func(u, token string, o llamada.Opciones) (cast.Sala, error) {
		l, err := llamada.Entrar(u, token, o)
		if err != nil {
			return nil, err
		}
		return l, nil
	}
	p.Camara = func() (camara.Fuente, error) {
		pedido := camara.PedidoPorOmision
		pedido.ID = p.CamaraElegida()
		return camara.Abrir(pedido)
	}
	if camara.PantallaDisponible {
		p.Pantalla = camara.AbrirPantalla
	}
	p.Camaras = camara.Dispositivos
	p.CamaraConcedida = camara.Concedido
	p.PedirMicro = altavoz.PedirMicro
	p.Microfonos = func() []camara.Dispositivo {
		micros, _ := altavoz.Dispositivos()
		out := make([]camara.Dispositivo, len(micros))
		for i, m := range micros {
			out[i] = camara.Dispositivo{ID: m.ID, Nombre: m.Nombre}
		}
		return out
	}
	p.AudioDe = func(micro string) llamada.Dispositivo { return altavoz.Sistema{Micro: micro} }
}

func configurarMovilCast(c *conjunto.Contexto, p *cast.App, view *castView) func() {
	p.PantallaEncendida = func(si bool) { sesion.PantallaEncendida(c.App, si) }
	p.PiPMovil = sesion.ImagenEnImagen
	sesion.AlSucesoPiP(func(que int) {
		if c.Activa() {
			view.pip(que == sesion.PiPCerrada)
		}
	})
	var (
		mu       sync.Mutex
		parar    chan struct{}
		desmont  bool
		anterior = ui.AlEscribir
	)
	gancho := func(cnv fyne.Canvas) {
		if !c.Activa() {
			if anterior != nil {
				anterior(cnv)
			}
			return
		}
		mu.Lock()
		if desmont {
			mu.Unlock()
			return
		}
		if parar != nil {
			close(parar)
		}
		ch := make(chan struct{})
		parar = ch
		mu.Unlock()
		go vigilarTecladoCast(c, p, cnv, ch)
	}
	ui.AlEscribir = gancho
	return func() {
		mu.Lock()
		desmont = true
		if parar != nil {
			close(parar)
			parar = nil
		}
		mu.Unlock()
		if ui.AlEscribir != nil {
			ui.AlEscribir = anterior
		}
	}
}

func vigilarTecladoCast(c *conjunto.Contexto, p *cast.App, cnv fyne.Canvas, parar <-chan struct{}) {
	medir := func() float32 {
		res := make(chan float32, 1)
		fyne.Do(func() { res <- ui.AltoTeclado(cnv) })
		select {
		case px := <-res:
			return px
		case <-parar:
			return 0
		}
	}
	antes := float32(-1)
	for range 20 {
		select {
		case <-parar:
			return
		case <-time.After(100 * time.Millisecond):
		}
		px := medir()
		if px > 0 && px == antes {
			fyne.Do(func() {
				if c.Activa() {
					p.MostrarCampo(px)
				}
			})
			break
		}
		antes = px
	}
	for sesion.AltoTeclado() > 0 {
		select {
		case <-parar:
			return
		case <-time.After(300 * time.Millisecond):
		}
	}
	fyne.Do(func() {
		select {
		case <-parar:
			return
		default:
			p.MostrarCampo(0)
		}
	})
}

func configurarPresentadorCast(c *conjunto.Contexto, p *cast.App, resources cifrado.Cuenta, movil bool, view *castView) func() {
	s, tr := c.Suite, c.Traductor
	p.ConSesion = func() bool { return true }
	p.Yo = func() string { return resources.PrivateStorageScope().Subject }
	p.AlEntrar = func() { go func() { _ = s.Entrar(context.Background()) }() }
	p.WebDe = func(ruta string) string { return api.AppURL(s.Apex(), "cast", "", ruta) }
	p.AbrirDrive = func() { _ = c.Abrir("drive", "/") }
	p.Elegir = func() ([]string, error) {
		return ficheros.ElegirConTipos(tr.T("upload.choose", nil), extensionesOriginal()...)
	}
	p.ElegirImagen = func() (string, error) {
		fs, err := ficheros.ElegirConTipos(tr.T("manage.posterUpload", nil), "jpg", "jpeg", "png", "webp")
		if err != nil || len(fs) == 0 {
			return "", err
		}
		return fs[0], nil
	}
	p.Guardar = func(nombre string, r io.Reader) (string, error) {
		carpeta, err := ficheros.Carpeta()
		if err != nil {
			return "", err
		}
		return ficheros.Guardar(carpeta, nombre, r)
	}
	p.Almacen = s.PorPersona()
	// Lo grabado y sin subir: cifrado, y a nombre de esta cuenta y su organización.
	if almacen, err := sesion.Almacen(); err == nil {
		p.Grabaciones = cast.NuevasGrabaciones(almacen, s.DuenoSinSubir())
	} else {
		slog.Warn("cast: sin almacén para lo grabado sin subir", "error", err)
	}
	p.ElegirSubtitulos = func() (string, error) {
		fs, err := ficheros.ElegirConTipos(tr.T("player.captionsOpen", nil), "srt", "vtt")
		if err != nil || len(fs) == 0 {
			return "", err
		}
		return fs[0], nil
	}
	configurarLlamadaCast(p)
	if movil {
		return configurarMovilCast(c, p, view)
	}
	return nil
}

//nolint:gocognit // Es el cuerpo de cmd/cast/main.go, que el lint exime (cmd/.*/main.go): su complejidad es de enumeración de receptores y partirlo repartiría el orden de arranque.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor
	movil := a.Driver().Device().IsMobile()

	// La app privada en curso y el enlace que llegó antes de montarse.
	var current *cast.App
	var pendiente *url.URL
	var views castViews
	if movil {
		// Suite keeps these callbacks for the app lifetime. Register once so
		// these callbacks do not retain or call a retired presenter.
		views.registerLifecycle(s)
	}

	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	mount := func(resources cifrado.Cuenta, facade *api.Cast) cifrado.ApplicationView {
		teca := photos.NuevaFototeca()
		v := cast.Vista{T: tr, Ventana: anchoInicial, Variante: tema.De(a.Settings().ThemeVariant()), Teca: teca, Movil: movil}
		p := cast.Nueva(facade, v, w)
		p.Movil = movil
		p.SoltarCopia = sesion.SoltarElegido
		view := views.mount(p)
		teca.Pedir = p.PedirPoster
		// Un póster que llega repinta la página: las tarjetas lo piden a la caché al pintarse.
		teca.AlLlegar = view.poster(fyne.Do)
		soltarMovil := configurarPresentadorCast(c, p, resources, movil, view)
		// Soltar un vídeo encima de la ventana lo prepara para subir.
		soltar.AlArrastrar(w, p.Arrastrando)
		current = p
		// La portada pública es texto legible del servidor: el presentador privado
		// abre en los vídeos personales del repositorio cifrado.
		p.Ir(cast.RutaGestionar)
		p.Arrancar()
		if u := pendiente; u != nil {
			pendiente = nil
			p.AbrirEnlace(u)
		}
		// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
		subida.Ofrecer(subida.Oferta{
			App: a, Ventana: w, Idioma: tr.Locale(), Producto: "cast", Vida: resources.Context(), Alcance: resources.PrivateStorageScope(),
			AlFrente: c.Activa,
			Abrir: func(_ context.Context, e *espacio.Espacio) (*subir.Lote, error) {
				return subir.Videos(e, facade)
			},
			AlCopiar: func() {
				if p.Ruta() == cast.RutaGestionar {
					p.Recargar()
				}
			},
		})
		return cifrado.ApplicationView{
			Object: p.Objeto(),
			Detach: func() {
				if soltarMovil != nil {
					soltarMovil()
				}
				wasCurrent := view.detach(teca)
				if wasCurrent && current == p {
					current = nil
				}
				p.Cerrar()
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateCast.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateCast.Repository]{
			Suite: s, Application: a, Window: w, Product: "cast",
			Translate: func(key string) string { return tr.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateCast.Repository], error) {
				return castPlan(ctx, resources, s)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateCast.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewCast(s.URL("cast"), resources.HTTP(), nil).WithPrivateData(repository.Data())
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				// El widget lee este repositorio mientras esté montado: el servidor de esta
				// cuenta está congelado desde que pasó a Matrix (ADR 0078). Vive lo que la cuenta
				// montada, no esta petición de montaje.
				//nolint:contextcheck // la vida es la de la cuenta (resources.Context).
				s.WidgetDesdeRegistrosPrivados(resources.Context(), resources.HTTP(), facade)
				return mount(resources, facade), nil //nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("cast")),
		Modo: func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
			state, err := api.NewCast(s.URL("cast"), session, nil).PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewCast(s.URL("cast"), cuenta.HTTP(), s.ClienteConAviso(nil))), nil
		},
		Local: func() (cifrado.ApplicationView, error) {
			return montarCastPublico(c, movil, &views, &current, &pendiente), nil
		},
		LocalSinSesion: true,
		EtiquetaLocal:  tr.T("nav.home", nil),
	})
	if err != nil {
		return nil, err
	}

	// Un enlace a un vídeo, a un canal o a una pantalla de Cast llega como
	// `sytue-cast:/cast/watch/<id>` (o su dirección web): se abre aquí, y antes del
	// montaje pasa al modo público si la fuente está retenida o no hay sesión.
	s.RutaPropiaDe(c.Producto, cast.EsEnlaceDeCast)
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		fyne.Do(func() {
			if current != nil {
				current.AbrirEnlace(u)
				return
			}
			if cast.EsEnlaceDeCast(u) {
				pendiente = u
				private.AbrirLocal()
			}
		})
	})

	return &conjunto.Montada{
		Objeto: private.Objeto(),
		Barra: func(b *ui.BarraSuite) {
			// Cast SÍ sirve sin sesión —la portada pública, los canales y los vídeos públicos—
			// y cada pantalla que la necesita ofrece entrar.
			b.ConSinSesionPropia()
			b.ConAtajosDeApp(func() []ui.GrupoDeAtajos {
				if current == nil {
					return nil
				}
				return current.GruposDeAtajos()
			})
		},
		Arrancar:     private.Start,
		AlDesactivar: views.background,
		// Con algo grabado y sin subir se pregunta, con la sección a la vista.
		AntesDeCerrar: func() bool {
			if current == nil || !current.HayGrabacion() {
				return true
			}
			if !c.Activa() {
				if err := c.Abrir(c.Producto, ""); err != nil {
					slog.Info("cast: no se ha podido pasar al frente", "error", err)
				}
			}
			current.PreguntarPorGrabacion(c.Cerrar)
			return false
		},
		Cerrar: private.Close,
	}, nil
}

// montarCastPublico monta la portada pública de Cast SIN sesión ni datos privados (D5):
// sin sesión se enseña directamente; con la fuente retenida se ofrece «Inicio» y se abre
// también al llegar un enlace público.
func montarCastPublico(c *conjunto.Contexto, movil bool, views *castViews, current **cast.App, pendiente **url.URL) cifrado.ApplicationView {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor
	facade := api.NewCast(s.URL("cast"), nil, nil)
	teca := photos.NuevaFototeca()
	v := cast.Vista{T: tr, Ventana: anchoInicial, Variante: tema.De(a.Settings().ThemeVariant()), Teca: teca, Movil: movil}
	p := cast.Nueva(facade, v, w)
	p.Movil = movil
	p.ConSesion = func() bool { return false }
	p.AlEntrar = func() { go func() { _ = s.Entrar(context.Background()) }() }
	p.WebDe = func(ruta string) string { return api.AppURL(s.Apex(), "cast", "", ruta) }
	p.AbrirDrive = func() { _ = c.Abrir("drive", "/") }
	view := views.mount(p)
	teca.Pedir = p.PedirPoster
	teca.AlLlegar = view.poster(fyne.Do)
	*current = p
	p.Arrancar()
	if u := *pendiente; u != nil {
		*pendiente = nil
		p.AbrirEnlace(u)
	}
	return cifrado.ApplicationView{
		Object: p.Objeto(),
		Detach: func() {
			wasCurrent := view.detach(teca)
			if wasCurrent && *current == p {
				*current = nil
			}
			p.Cerrar()
		},
	}
}
