// SPDX-License-Identifier: Apache-2.0
//go:build js && wasm

// Command photos-wasm es el motor de Photos en el navegador (ADR 0106): el mismo que exporta
// en el servicio y que pinta en la app nativa. El editor lo carga la primera vez que una receta
// lleva algo que su motor de TypeScript no sabe pintar: un grupo, un efecto de capa, una
// máscara compuesta.
//
// No tiene red, ni claves, ni almacenamiento: recibe los píxeles de la foto abierta y la
// receta, y devuelve píxeles.
package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"math"
	"slices"
	"syscall/js"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/mesa"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
	"git.sytue.eu/sytue/one/apps/nucleo/webport/rpc"
)

// maxReceta es de sobra: la guardada más grande son 40 KB, y una que aún se edita no llega a
// diez veces eso.
const maxReceta = 1 << 20

// maxNombre es lo que mide el de una foto o el de un fichero.
const maxNombre = 512

func main() {
	m := mesa.Nueva()
	rpc.Serve(rpc.Module{
		ID:      "photos",
		Version: 1,
		Execute: func(operacion string, pide js.Value) (any, error) {
			if operacion != "photos.quitar" {
				return nil, rpc.ErrRejected
			}
			id, err := texto(pide, "foto", maxNombre)
			if err == nil {
				m.Quitar(id)
			}
			return true, err
		},
		Async: map[string]func(context.Context, js.Value) (any, error){
			"photos.poner": func(_ context.Context, pide js.Value) (any, error) { return poner(m, pide) },
			"photos.pintar": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				return pixeles(m.Pintar(ctx, id, r, lado))
			},
			"photos.retocar": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, _, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				return pixeles(m.Retocar(ctx, id, r))
			},
			"photos.encuadrar": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				foto, err := medida(pide)
				if err != nil {
					return nil, err
				}
				return pixeles(m.Encuadrar(ctx, id, r, foto, lado))
			},
			"photos.marco": func(_ context.Context, pide js.Value) (any, error) { return conMarco(pide) },
			"photos.visible": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, _, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				foto, err := medida(pide)
				if err != nil {
					return nil, err
				}
				ve, err := m.Visible(ctx, id, r, foto)
				return []any{ve.Min.X, ve.Min.Y, ve.Dx(), ve.Dy()}, err
			},
			"photos.conppp": func(_ context.Context, pide js.Value) (any, error) {
				datos, err := rpc.BytesArg(pide.Get("datos"), maxFichero)
				if err != nil {
					return nil, err
				}
				ppp := pide.Get("ppp")
				if ppp.Type() != js.TypeNumber {
					return nil, rpc.ErrRejected
				}
				return rpc.BytesValue(render.ConPPP(datos, ppp.Float())), nil
			},
			"photos.malla": func(_ context.Context, pide js.Value) (any, error) {
				id, r, casillas, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				g, err := m.Malla(id, r, casillas)
				if err != nil {
					return nil, err
				}
				var puntos []byte
				hielo := make([]byte, len(g.Hielo))
				for i, p := range g.Puntos {
					puntos = binary.LittleEndian.AppendUint32(puntos, math.Float32bits(float32(p[0])))
					puntos = binary.LittleEndian.AppendUint32(puntos, math.Float32bits(float32(p[1])))
					hielo[i] = byte(255*g.Hielo[i] + 0.5)
				}
				return map[string]any{"ancho": g.NX, "alto": g.NY, "puntos": rpc.BytesValue(puntos), "hielo": rpc.BytesValue(hielo)}, nil
			},
			"photos.mascara": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				coge, err := m.Mascara(ctx, id, r, lado)
				if err != nil {
					return nil, err
				}
				return pixeles(render.MascaraALaVista(coge), nil)
			},
			"photos.cobertura": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				coge, err := m.Mascara(ctx, id, r, lado)
				if err != nil {
					return nil, err
				}
				return map[string]any{"pixeles": rpc.BytesValue(coge.Pix), "ancho": coge.Rect.Dx(), "alto": coge.Rect.Dy()}, nil
			},
			"photos.contorno": rodeando(func(ctx context.Context, id string, r domain.Receta, _ js.Value) (domain.Trazo, bool, error) {
				return m.Contorno(ctx, id, r)
			}),
			"photos.sujeto": rodeando(func(ctx context.Context, id string, r domain.Receta, _ js.Value) (domain.Trazo, bool, error) {
				return m.Sujeto(ctx, id, r)
			}),
			"photos.objeto": rodeando(func(ctx context.Context, id string, r domain.Receta, pide js.Value) (domain.Trazo, bool, error) {
				caja, err := puntos(pide.Get("camino"))
				if err != nil || len(caja) != 2 {
					return domain.Trazo{}, false, rpc.ErrRejected
				}
				return m.Objeto(ctx, id, r, caja[0], caja[1])
			}),
			"photos.pasada": rodeando(func(ctx context.Context, id string, r domain.Receta, pide js.Value) (domain.Trazo, bool, error) {
				camino, err := puntos(pide.Get("camino"))
				radio := pide.Get("radio")
				if err != nil || radio.Type() != js.TypeNumber || !(radio.Float() > 0 && radio.Float() <= 1) {
					return domain.Trazo{}, false, rpc.ErrRejected
				}
				return m.Pasada(ctx, id, r, camino, radio.Float())
			}),
			"photos.iman": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, _, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				camino, err := puntos(pide.Get("camino"))
				if err != nil || len(camino) != 2 {
					return nil, rpc.ErrRejected
				}
				va, err := m.Iman(ctx, id, r, camino[0], camino[1])
				if err != nil {
					return nil, err
				}
				sale := make([]any, 0, 2*len(va))
				for _, p := range va {
					sale = append(sale, p[0], p[1])
				}
				return sale, nil
			},
			"photos.espectro": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				img, ondas, err := m.Espectro(ctx, id, r, lado)
				if err != nil {
					return nil, err
				}
				return map[string]any{"pixeles": rpc.BytesValue(img.Pix), "lado": img.Rect.Dx(), "ondas": ondas}, nil
			},
			"photos.visor": func(ctx context.Context, pide js.Value) (any, error) { return visor(ctx, m, pide) },
			"photos.defrente": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				p, err := paso(pide)
				if err != nil {
					return nil, err
				}
				img, mide, err := m.DeFrente(ctx, id, r, p, lado)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"pixeles": rpc.BytesValue(img.Pix), "ancho": img.Rect.Dx(), "alto": img.Rect.Dy(),
					"anchofoto": mide.X, "altofoto": mide.Y,
				}, nil
			},
			"photos.deformar": func(_ context.Context, pide js.Value) (any, error) { return deformada(pide) },
			"photos.formula": func(_ context.Context, pide js.Value) (any, error) {
				tipo, err := texto(pide, "tipo", maxNombre)
				if err != nil {
					return nil, err
				}
				escrita, err := texto(pide, "texto", utf8.UTFMax*domain.MaxTexto)
				if err != nil {
					return nil, err
				}
				espacio := 0 // el RGB, que es lo que quiere decir una página que aún no lo manda
				if v := pide.Get("espacio"); !v.IsUndefined() {
					if espacio, err = entero(v); err != nil {
						return nil, err
					}
				}
				linea, columna := mesa.RevisarFormula(domain.Paso{
					Tipo: tipo, Texto: escrita, Params: map[string]float64{"espacio": float64(espacio)},
				})
				return map[string]any{"linea": linea, "columna": columna}, nil
			},
			"photos.muestra": func(_ context.Context, pide js.Value) (any, error) { return muestra(pide) },
			"photos.recorte": func(ctx context.Context, pide js.Value) (any, error) {
				id, r, lado, err := loDePintar(pide)
				if err != nil {
					return nil, err
				}
				crudo, err := rpc.BytesArg(pide.Get("mascara"), maxReceta)
				if err != nil {
					return nil, err
				}
				coge, err := mesa.Receta(crudo)
				if err != nil {
					return nil, err
				}
				img, err := m.Recorte(ctx, id, r, coge, lado)
				if err != nil || img == nil {
					return nil, err
				}
				return pixeles(img, nil)
			},
			"photos.figura":   func(_ context.Context, pide js.Value) (any, error) { return figura(pide) },
			"photos.nudos":    func(_ context.Context, pide js.Value) (any, error) { return nudos(pide) },
			"photos.juntar":   func(_ context.Context, pide js.Value) (any, error) { return juntas(pide) },
			"photos.cenyir":   func(_ context.Context, pide js.Value) (any, error) { return cenyidas(pide) },
			"photos.qr":       func(_ context.Context, pide js.Value) (any, error) { return escribirQR(pide) },
			"photos.leerqr":   func(_ context.Context, pide js.Value) (any, error) { return leerQR(pide) },
			"photos.forma":    func(_ context.Context, pide js.Value) (any, error) { return conForma(pide) },
			"photos.dibujo":   func(_ context.Context, pide js.Value) (any, error) { return dibujo(pide) },
			"photos.pinceles": func(_ context.Context, pide js.Value) (any, error) { return leerPinceles(pide) },
			"photos.leerlut":  func(_ context.Context, pide js.Value) (any, error) { return leerLUT(pide) },
			"photos.lut":      func(_ context.Context, pide js.Value) (any, error) { return lut(pide) },
		},
	})
}

// maxFichero es lo que puede pesar una foto ya exportada.
const maxFichero = 256 << 20

// medida es la de la foto de verdad.
func medida(pide js.Value) (p image.Point, err error) {
	if p.X, err = entero(pide.Get("anchofoto")); err == nil {
		p.Y, err = entero(pide.Get("altofoto"))
	}
	if err == nil && (p.X == 0 || p.Y == 0) {
		err = rpc.ErrRejected
	}
	return p, err
}

// figura es lo que se enseña encima de una forma: por dónde va y sus asas. Llega sola, en una receta, con lo
// que mide el marco.
func figura(pide js.Value) (any, error) {
	marco, err := medida(pide)
	if err != nil {
		return nil, err
	}
	crudo, err := rpc.BytesArg(pide.Get("receta"), maxReceta)
	if err != nil {
		return nil, err
	}
	r, err := mesa.Receta(crudo)
	if err != nil {
		return nil, err
	}
	if len(r.Pasos) != 1 || r.Pasos[0].Tipo != domain.PasoTrazado {
		return nil, rpc.ErrRejected
	}
	m, err := trazado.MandosDe(&r.Pasos[0], float64(marco.X), float64(marco.Y))
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(m)
	return string(b), err
}

// formas son las capas que llegan en una receta, y lo que mide el marco en el que están.
func formas(pide js.Value, clave string) (pasos []domain.Paso, w, h float64, err error) {
	marco, err := medida(pide)
	if err != nil {
		return nil, 0, 0, err
	}
	crudo, err := rpc.BytesArg(pide.Get(clave), maxReceta)
	if err != nil {
		return nil, 0, 0, err
	}
	r, err := mesa.Receta(crudo)
	return r.Pasos, float64(marco.X), float64(marco.Y), err
}

func orden(pide js.Value, o any) error {
	escrita, err := rpc.BytesArg(pide.Get("orden"), maxReceta)
	if err != nil {
		return err
	}
	if json.Unmarshal(escrita, o) != nil {
		return rpc.ErrRejected
	}
	return nil
}

// nudos hace lo que dice una orden a las curvas de unas capas. Las de `otras` no cambian: son a lo que se pega
// lo que se mueve.
func nudos(pide js.Value) (any, error) {
	pasos, w, h, err := formas(pide, "receta")
	if err != nil {
		return nil, err
	}
	otras, _, _, err := formas(pide, "otras")
	if err != nil {
		return nil, err
	}
	var o trazado.Orden
	if err := orden(pide, &o); err != nil {
		return nil, err
	}
	sale, err := trazado.Ordenar(pasos, w, h, o, otras...)
	if err != nil {
		return nil, err
	}
	return enJSON(sale)
}

// juntas son las capas que quedan al sumar unas formas, restarlas, convertirlas en curvas… o nada, si no queda
// ninguna o no caben en una receta.
func juntas(pide js.Value) (any, error) {
	pasos, w, h, err := formas(pide, "receta")
	if err != nil {
		return nil, err
	}
	var j trazado.Junta
	if err := orden(pide, &j); err != nil {
		return nil, err
	}
	sale, err := trazado.Juntar(pasos, w, h, j)
	if errors.Is(err, trazado.ErrNadaQueda) {
		return `"nada"`, nil
	} else if errors.Is(err, trazado.ErrNoCabe) {
		return `"nocabe"`, nil
	} else if err != nil {
		return nil, err
	}
	return enJSON(sale)
}

// cenyidas son unas formas compuestas con su caja alrededor de lo que llevan dentro.
func cenyidas(pide js.Value) (any, error) {
	pasos, w, h, err := formas(pide, "receta")
	if err != nil {
		return nil, err
	}
	return enJSON(trazado.Cenyidas(nil, pasos, w, h))
}

// leerQR son los campos de lo que dice un código.
func leerQR(pide js.Value) (any, error) {
	s, err := texto(pide, "texto", domain.MaxTextoQR)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(trazado.LeerQR(s))
	return string(b), err
}

// escribirQR es lo que dice un código con esos campos, cuáles no valen, y si cabe en uno.
func escribirQR(pide js.Value) (any, error) {
	crudo, err := rpc.BytesArg(pide.Get("datos"), maxReceta)
	if err != nil {
		return nil, err
	}
	nivel, err := entero(pide.Get("nivel"))
	if err != nil {
		return nil, err
	}
	var d trazado.DatosQR
	if err := json.Unmarshal(crudo, &d); err != nil {
		return nil, rpc.ErrRejected
	}
	s, malos := d.Escrito()
	b, err := json.Marshal(map[string]any{
		"texto": s, "malos": append([]string{}, malos...), "cabe": trazado.CabeEnQR(s, nivel),
	})
	return string(b), err
}

// conMarco es una receta con otro marco, y con lo que lleva encima —y lo seleccionado— donde estaba.
func conMarco(pide js.Value) (any, error) {
	foto, err := medida(pide)
	if err != nil {
		return nil, err
	}
	crudo, err := rpc.BytesArg(pide.Get("receta"), maxReceta)
	if err != nil {
		return nil, err
	}
	r, err := mesa.Receta(crudo)
	if err != nil {
		return nil, err
	}
	escrita, err := rpc.BytesArg(pide.Get("orden"), maxReceta)
	if err != nil {
		return nil, err
	}
	var orden encuadrar.Orden
	if err := json.Unmarshal(escrita, &orden); err != nil {
		return nil, rpc.ErrRejected
	}
	if r, err = encuadrar.Aplicar(r, foto, orden); err != nil {
		return nil, err
	}
	return enJSON(struct {
		Receta    domain.Receta   `json:"receta"`
		Seleccion *domain.Mascara `json:"seleccion,omitempty"`
	}{r, r.Seleccion})
}

func poner(m *mesa.Mesa, pide js.Value) (any, error) {
	id, err := texto(pide, "foto", maxNombre)
	if err != nil {
		return nil, err
	}
	var n [4]int
	for i, nombre := range []string{"ancho", "alto", "anchoorigen", "altoorigen"} {
		if n[i], err = entero(pide.Get(nombre)); err != nil {
			return nil, err
		}
	}
	pix, err := rpc.BytesArg(pide.Get("pixeles"), 4*mesa.MaxLado*4096)
	if err != nil {
		return nil, err
	}
	return true, m.Poner(id, pix, n[0], n[1], image.Pt(n[2], n[3]))
}

// rodeando es una operación que devuelve los puntos de una zona; ninguno si no hay qué rodear.
func rodeando(hacer func(context.Context, string, domain.Receta, js.Value) (domain.Trazo, bool, error)) func(context.Context, js.Value) (any, error) {
	return func(ctx context.Context, pide js.Value) (any, error) {
		id, r, _, err := loDePintar(pide)
		if err != nil {
			return nil, err
		}
		z, hay, err := hacer(ctx, id, r, pide)
		if err != nil {
			return nil, err
		}
		sale := []any{}
		if hay {
			for _, v := range z.Puntos {
				sale = append(sale, v)
			}
		}
		return sale, nil
	}
}

// puntos lee un camino: x, y, x, y… en fracciones de la foto.
func puntos(v js.Value) ([]zona.Punto, error) {
	if !js.Global().Get("Array").Call("isArray", v).Bool() || v.Length() < 2 || v.Length()%2 != 0 || v.Length() > 2*domain.MaxPuntosPincel {
		return nil, rpc.ErrRejected
	}
	sale := make([]zona.Punto, v.Length()/2)
	for i := range v.Length() {
		n := v.Index(i)
		if n.Type() != js.TypeNumber || !(n.Float() >= -domain.MaxAlcance && n.Float() <= domain.MaxAlcance+1) {
			return nil, rpc.ErrRejected
		}
		sale[i/2][i%2] = n.Float()
	}
	return sale, nil
}

func loDePintar(pide js.Value) (id string, r domain.Receta, lado int, err error) {
	if id, err = texto(pide, "foto", maxNombre); err != nil {
		return
	}
	if lado, err = entero(pide.Get("lado")); err != nil {
		return
	}
	crudo, err := rpc.BytesArg(pide.Get("receta"), maxReceta)
	if err != nil {
		return
	}
	r, err = mesa.Receta(crudo)
	return
}

// leerLUT devuelve la tabla de un fichero, o un texto vacío si no se entiende.
func leerLUT(pide js.Value) (any, error) {
	nombre, err := texto(pide, "nombre", maxNombre)
	if err != nil {
		return nil, err
	}
	datos, err := rpc.BytesArg(pide.Get("datos"), render.MaxLUT)
	if err != nil {
		return nil, err
	}
	tabla, _ := render.LeerLUT(nombre, datos)
	return tabla, nil
}

// lut devuelve el fichero de una receta y las capas que no han cabido en él.
func lut(pide js.Value) (any, error) {
	formato, err := texto(pide, "formato", maxNombre)
	if err != nil || !slices.Contains(render.FormatosDeLUT, formato) {
		return nil, rpc.ErrRejected
	}
	titulo, err := texto(pide, "titulo", maxNombre)
	if err != nil {
		return nil, err
	}
	crudo, err := rpc.BytesArg(pide.Get("receta"), maxReceta)
	if err != nil {
		return nil, err
	}
	r, err := mesa.Receta(crudo)
	if err != nil {
		return nil, err
	}
	fichero, noCaben := render.EscribirLUT(formato, titulo, r)
	fuera := make([]any, len(noCaben))
	for i, p := range noCaben {
		fuera[i] = map[string]any{"tipo": p.Tipo, "nombre": p.Nombre}
	}
	return map[string]any{"fichero": rpc.BytesValue(fichero), "fuera": fuera}, nil
}

// maxMuestra es lo que mide de lado, a lo sumo, un trazo de prueba.
const maxMuestra = 1024

// muestra es un trazo de prueba de un pincel, en negro.
func muestra(pide js.Value) (any, error) {
	p, err := punta(pide)
	if err != nil {
		return nil, err
	}
	var lados [2]int
	for i, nombre := range []string{"ancho", "alto"} {
		if lados[i], err = entero(pide.Get(nombre)); err != nil || lados[i] == 0 || lados[i] > maxMuestra {
			return nil, rpc.ErrRejected
		}
	}
	radio, dureza := pide.Get("radio"), pide.Get("dureza")
	if radio.Type() != js.TypeNumber || dureza.Type() != js.TypeNumber ||
		!(radio.Float() > 0 && radio.Float() <= 0.5) || !(dureza.Float() >= 0 && dureza.Float() <= 1) {
		return nil, rpc.ErrRejected
	}
	return pixeles(render.Muestra(p, radio.Float(), dureza.Float(), [3]float64{}, lados[0], lados[1]), nil)
}

// visor dibuja los tonos o los colores de una foto con su receta, o los de lo que coja `coge`: una
// cobertura, que puede ser de otro tamaño.
func visor(ctx context.Context, m *mesa.Mesa, pide js.Value) (any, error) {
	id, r, lado, err := loDePintar(pide)
	if err != nil {
		return nil, err
	}
	cual, err := texto(pide, "cual", maxNombre)
	ganancia := pide.Get("ganancia")
	if err != nil || !visores.Vale(cual) || ganancia.Type() != js.TypeNumber || !(ganancia.Float() >= 0 && ganancia.Float() <= visores.MaxGanancia) {
		return nil, rpc.ErrRejected
	}
	var coge *image.Alpha
	if suya := pide.Get("coge"); suya.Truthy() {
		pix, err := rpc.BytesArg(suya, mesa.MaxLado*4096)
		if err != nil {
			return nil, err
		}
		w, err := entero(pide.Get("anchocoge"))
		if err != nil || w == 0 || len(pix) == 0 || len(pix)%w != 0 {
			return nil, rpc.ErrRejected
		}
		coge = &image.Alpha{Pix: pix, Stride: w, Rect: image.Rect(0, 0, w, len(pix)/w)}
	}
	img, err := m.Pintar(ctx, id, r, lado)
	if err != nil {
		return nil, err
	}
	return pixeles(visores.Dibujar(img, coge, cual, ganancia.Float()), nil)
}

// maxForma es lo que mide de lado la imagen de la que se saca una punta.
const maxForma = 1024

// conForma es un pincel con otro dibujo, o con otro papel, sacado de una imagen.
func conForma(pide js.Value) (any, error) {
	p, err := punta(pide)
	if err != nil {
		return nil, err
	}
	var n [3]int
	for i, nombre := range []string{"cual", "ancho", "alto"} {
		if n[i], err = entero(pide.Get(nombre)); err != nil {
			return nil, err
		}
	}
	pix, err := rpc.BytesArg(pide.Get("pixeles"), 4*maxForma*maxForma)
	if err != nil {
		return nil, err
	}
	if n[1] > maxForma || n[2] > maxForma || len(pix) != 4*n[1]*n[2] {
		return nil, rpc.ErrRejected
	}
	img := &image.NRGBA{Pix: pix, Stride: 4 * n[1], Rect: image.Rect(0, 0, n[1], n[2])}
	if pide.Get("papel").Truthy() {
		p, err = puntas.ConPapel(p, n[0], img)
	} else {
		p, err = puntas.ConForma(p, n[0], img, pide.Get("color").Truthy())
	}
	if err != nil {
		return nil, err
	}
	return enJSON(p)
}

// dibujo es el primero de una punta, para enseñarlo.
func dibujo(pide js.Value) (any, error) {
	p, err := punta(pide)
	if err != nil {
		return nil, err
	}
	lado, err := entero(pide.Get("lado"))
	if err != nil || lado == 0 || lado > maxMuestra || len(p.Dibujos) == 0 {
		return nil, rpc.ErrRejected
	}
	return pixeles(puntas.Vista(p.Dibujos[0], lado), nil)
}

// leerPinceles es la biblioteca de un fichero, o un texto vacío si no se entiende.
func leerPinceles(pide js.Value) (any, error) {
	datos, err := rpc.BytesArg(pide.Get("datos"), puntas.MaxFichero)
	if err != nil {
		return nil, err
	}
	f, err := puntas.Leer(datos)
	if err != nil {
		return "", nil
	}
	return enJSON(f)
}

func punta(pide js.Value) (p domain.Punta, err error) {
	crudo, err := rpc.BytesArg(pide.Get("punta"), maxReceta)
	if err != nil {
		return p, err
	}
	return mesa.Punta(crudo)
}

func paso(pide js.Value) (p domain.Paso, err error) {
	crudo, err := rpc.BytesArg(pide.Get("paso"), maxReceta)
	if err != nil {
		return p, err
	}
	return mesa.Paso(crudo)
}

// deformada es una malla, una perspectiva o una vista con lo que diga una orden.
func deformada(pide js.Value) (any, error) {
	p, err := paso(pide)
	if err != nil {
		return nil, err
	}
	escrita, err := rpc.BytesArg(pide.Get("orden"), maxReceta)
	if err != nil {
		return nil, err
	}
	var orden deformar.Orden
	if err := json.Unmarshal(escrita, &orden); err != nil {
		return nil, rpc.ErrRejected
	}
	if p, err = deformar.Aplicar(p, orden); err != nil {
		return nil, err
	}
	return enJSON(p)
}

func enJSON(v any) (any, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func pixeles(m *image.NRGBA, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return map[string]any{"pixeles": rpc.BytesValue(m.Pix), "ancho": m.Rect.Dx(), "alto": m.Rect.Dy()}, nil
}

func texto(v js.Value, nombre string, maximo int) (string, error) {
	v = v.Get(nombre)
	if v.Type() != js.TypeString {
		return "", rpc.ErrRejected
	}
	s := v.String()
	if s == "" || len(s) > maximo {
		return "", rpc.ErrRejected
	}
	return s, nil
}

func entero(v js.Value) (int, error) {
	if v.Type() != js.TypeNumber || v.Float() != float64(int(v.Float())) || v.Int() < 0 {
		return 0, rpc.ErrRejected
	}
	return v.Int(), nil
}
