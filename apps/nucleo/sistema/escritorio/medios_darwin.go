// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework MediaPlayer
#include <stdint.h>
#import <Foundation/Foundation.h>
#import <MediaPlayer/MediaPlayer.h>

extern void sytueMandoMedio(int sesion, int mando, double segundos);

static NSString *sytueTextoMedio(_GoString_ s) {
	return [[[NSString alloc] initWithBytes:_GoStringPtr(s) length:_GoStringLen(s) encoding:NSUTF8StringEncoding] autorelease] ?: @"";
}

// Los mandos son del proceso entero: aquí, los que hay puestos, para poder quitarlos. Solo en
// el hilo principal, y por su cola, que es en serie: «cerrar» no adelanta a «poner».
static NSMutableArray *sytuePuestos;

static void sytuePonerMando(MPRemoteCommand *mando, int sesion, int cual, int hay) {
	mando.enabled = hay != 0;
	if (!hay) {
		return;
	}
	id receptor = [mando addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *e) {
		double s = 0;
		if ([e isKindOfClass:[MPChangePlaybackPositionCommandEvent class]]) {
			s = [(MPChangePlaybackPositionCommandEvent *)e positionTime];
		}
		sytueMandoMedio(sesion, cual, s);
		return MPRemoteCommandHandlerStatusSuccess;
	}];
	[sytuePuestos addObject:@[mando, receptor]];
}

static void sytueQuitarMandos(void) {
	for (NSArray *p in sytuePuestos) {
		[(MPRemoteCommand *)p[0] removeTarget:p[1]];
	}
	[sytuePuestos removeAllObjects];
}

static void sytueAbrirMedios(int sesion, int alternar, int reproducir, int pausar, int buscar) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (sytuePuestos == nil) {
			sytuePuestos = [NSMutableArray new];
		}
		sytueQuitarMandos();
		MPRemoteCommandCenter *c = [MPRemoteCommandCenter sharedCommandCenter];
		sytuePonerMando(c.togglePlayPauseCommand, sesion, 0, alternar);
		sytuePonerMando(c.playCommand, sesion, 1, reproducir);
		sytuePonerMando(c.pauseCommand, sesion, 2, pausar);
		sytuePonerMando(c.changePlaybackPositionCommand, sesion, 3, buscar);
		// Los de música no son de un vídeo: sin esto se pintan apagados pero ahí.
		c.nextTrackCommand.enabled = c.previousTrackCommand.enabled = NO;
	});
}

static void sytuePonerMedio(_GoString_ titulo, _GoString_ autor, double duracion, double posicion, double velocidad, int pausado, int directo, int buscar) {
	@autoreleasepool {
		NSMutableDictionary *d = [NSMutableDictionary dictionaryWithDictionary:@{
			MPMediaItemPropertyTitle : sytueTextoMedio(titulo),
			MPMediaItemPropertyArtist : sytueTextoMedio(autor),
			MPNowPlayingInfoPropertyMediaType : @(MPNowPlayingInfoMediaTypeVideo),
			MPNowPlayingInfoPropertyElapsedPlaybackTime : @(posicion),
			// Parado es velocidad cero: con otra, la barra del sistema seguiría avanzando.
			MPNowPlayingInfoPropertyPlaybackRate : @(pausado ? 0 : velocidad),
			MPNowPlayingInfoPropertyDefaultPlaybackRate : @(1.0),
			MPNowPlayingInfoPropertyIsLiveStream : @(directo != 0),
		}];
		if (duracion > 0 && !directo) {
			d[MPMediaItemPropertyPlaybackDuration] = @(duracion);
		}
		dispatch_async(dispatch_get_main_queue(), ^{
			MPNowPlayingInfoCenter *c = [MPNowPlayingInfoCenter defaultCenter];
			c.nowPlayingInfo = d;
			c.playbackState = pausado ? MPNowPlayingPlaybackStatePaused : MPNowPlayingPlaybackStatePlaying;
			[MPRemoteCommandCenter sharedCommandCenter].changePlaybackPositionCommand.enabled = buscar && !directo;
		});
	}
}

static void sytueCerrarMedios(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		sytueQuitarMandos();
		MPNowPlayingInfoCenter *c = [MPNowPlayingInfoCenter defaultCenter];
		c.nowPlayingInfo = nil;
		c.playbackState = MPNowPlayingPlaybackStateStopped;
	});
}
*/
import "C"

import (
	"sync"
	"time"
)

// mediosMac son los mandos de reproducción de macOS: el centro de control, las teclas y los
// auriculares. El sistema da los suyos a UN proceso, el último que suena, y en él a una sola
// sesión: abrir otra (se ha cambiado de vídeo) deja muda a la anterior.
type mediosMac struct {
	sesion int
	mandos MandosDeMedio
}

var (
	mediosMu     sync.Mutex
	mediosAhora  *mediosMac
	mediosNumero int
)

// Traer no se ofrece: pulsar «Ahora suena» ya trae la app, y lo hace el sistema.
func abrirMedios(_, _ string, m MandosDeMedio) (mediosDelSistema, error) {
	if !hayPaquete() {
		return nil, ErrNoDisponible
	}
	mediosMu.Lock()
	defer mediosMu.Unlock()
	mediosNumero++
	mediosAhora = &mediosMac{sesion: mediosNumero, mandos: m}
	C.sytueAbrirMedios(C.int(mediosNumero), bool2int(m.Alternar != nil), bool2int(m.Reproducir != nil),
		bool2int(m.Pausar != nil), bool2int(m.Buscar != nil))
	return mediosAhora, nil
}

// vigente dice si estos mandos siguen siendo los del proceso. Con el cerrojo cogido.
func (s *mediosMac) vigente() bool { return mediosAhora == s }

func (s *mediosMac) poner(m Medio) {
	mediosMu.Lock()
	defer mediosMu.Unlock()
	if !s.vigente() {
		return
	}
	C.sytuePonerMedio(m.Titulo, m.Autor, C.double(m.Duracion.Seconds()), C.double(m.Posicion.Seconds()),
		C.double(m.Velocidad), bool2int(m.Pausado), bool2int(m.EnDirecto), bool2int(s.mandos.Buscar != nil))
}

func (s *mediosMac) cerrar() {
	mediosMu.Lock()
	defer mediosMu.Unlock()
	if s.vigente() {
		mediosAhora = nil
		C.sytueCerrarMedios()
	}
}

// pulsarMando hace lo que pide el sistema, en su propia rutina. Los números son los de
// sytueAbrirMedios.
func pulsarMando(sesion, mando int, segundos float64) {
	mediosMu.Lock()
	s := mediosAhora
	mediosMu.Unlock()
	if s == nil || s.sesion != sesion {
		return // de un vídeo que ya se ha soltado
	}
	switch m := s.mandos; {
	case mando == 0 && m.Alternar != nil:
		go m.Alternar()
	case mando == 1 && m.Reproducir != nil:
		go m.Reproducir()
	case mando == 2 && m.Pausar != nil:
		go m.Pausar()
	case mando == 3 && m.Buscar != nil:
		go m.Buscar(time.Duration(segundos * float64(time.Second)))
	}
}
