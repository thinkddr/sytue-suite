// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// Logos es lo que el buzón necesita del servicio para el avatar de un remitente: el
// logo de la web de su dominio (`api.Mail.SenderLogo`), que el servicio busca,
// normaliza y guarda. Es una interfaz APARTE de Servicio porque es opcional: un
// servicio que no la tiene (los dobles de los guardianes, la edición local sin
// servidor) se queda con las iniciales.
type Logos interface {
	SenderLogo(ctx context.Context, dominio string) ([]byte, error)
}

var _ Logos = (*api.Mail)(nil)

// estadoLogo es lo que se sabe del logo de un dominio en esta sesión: nil mientras
// se pide o si no tiene. Un dominio se pide UNA vez por sesión cuando el servicio
// confirma `api.ErrSinLogo`; un fallo transitorio de red/sesión se libera para poder
// reintentar. Menu es que lo pidió también el lateral (el logo de una cuenta externa):
// al llegar se rehace el menú, además de la bandeja y el lector.
type estadoLogo struct {
	img  image.Image
	menu bool
}

// repintarLogos agrupa los logos que llegan seguidos —una bandeja nueva pide veinte
// a la vez— en un solo repintado.
const repintarLogos = 120 * time.Millisecond

// dominioCorreo es el dominio registrable del remitente cuya marca puede tener logo
// (`corp.vodafone.es` → `vodafone.es`), o "" si es un buzón personal gratuito o una
// dirección mal formada (misma regla que el servicio y la web).
func dominioCorreo(correo string) string {
	c := strings.TrimSpace(correo)
	if strings.HasPrefix(c, "<") && strings.HasSuffix(c, ">") {
		c = strings.TrimSpace(c[1 : len(c)-1])
	}
	i := strings.LastIndex(c, "@")
	if i < 1 || i == len(c)-1 {
		return ""
	}
	d := model.DominioRegistrable(c[i+1:])
	if d == "" || model.BuzonPersonal(d) {
		return ""
	}
	return d
}

// enSpam es la vista de spam, donde NO se pintan logos: ahí abundan los remitentes
// suplantados, y el logo de un banco en un correo falso le presta una credibilidad
// que no tiene. Es el `enSpam` de MailApp.tsx.
func (b *Buzon) enSpam() bool {
	if b.externa != nil {
		return b.rolExterno() == "junk"
	}
	i := slices.IndexFunc(b.carpetas, func(m api.Mailbox) bool { return m.ID == b.carpetaID })
	return i >= 0 && b.carpetas[i].Role == "junk"
}

// LogoDe es el logo del remitente `correo` si ya ha llegado, o nil —y entonces se
// pide, y la bandeja y el lector se repintan cuando llegue—. Lo llaman la fila y la
// tarjeta del lector al pintarse.
func (b *Buzon) LogoDe(correo string) image.Image {
	if b.enSpam() {
		return nil
	}
	return b.logo(correo, false)
}

// logoDeCuenta es el logo de la web del dominio de una cuenta externa, para el lateral
// (Menu.LogoCuenta). TAMBIÉN en la vista de spam: la cuenta es de la persona, no un
// remitente que pueda suplantar a nadie.
func (b *Buzon) logoDeCuenta(correo string) image.Image { return b.logo(correo, true) }

// logo es lo común: la caché de la sesión y la petición al servicio.
func (b *Buzon) logo(correo string, menu bool) image.Image {
	s, ok := b.S.(Logos)
	if !ok {
		return nil
	}
	d := dominioCorreo(correo)
	if d == "" {
		return nil
	}
	if b.logos == nil {
		b.logos = map[string]*estadoLogo{}
	}
	if e, hay := b.logos[d]; hay {
		e.menu = e.menu || menu
		return e.img
	}
	e := &estadoLogo{menu: menu}
	b.logos[d] = e
	pedir(b, func(ctx context.Context) (image.Image, error) {
		datos, err := s.SenderLogo(ctx, d)
		if err != nil {
			return nil, err
		}
		// El servicio siempre manda PNG: es él quien reescribe lo que llega.
		return png.Decode(bytes.NewReader(datos))
	}, func(img image.Image, err error) {
		if err != nil || img == nil {
			// Solo recordar el «no tiene logo» (404) toda la sesión; un fallo
			// transitorio (sin red, 502, 409) no envenena el dominio.
			if err != nil && !errors.Is(err, api.ErrSinLogo) && b.logos[d] == e {
				delete(b.logos, d)
			}
			return
		}
		e.img = img
		if e.menu {
			b.P.Refrescar()
			return
		}
		b.repintarPorLogos()
	})
	return nil
}

// repintarPorLogos repinta la bandeja y el lector, una vez por tanda de logos.
func (b *Buzon) repintarPorLogos() {
	if b.pendienteLogos {
		return
	}
	b.pendienteLogos = true
	ciclo := b.ciclo
	b.Esperar(repintarLogos, func() {
		b.pendienteLogos = false
		if ciclo != b.ciclo {
			return
		}
		b.P.Bandeja.RefrescarFilas()
		if b.hiloID != "" {
			b.P.Lector.Refresh()
		}
	})
}
