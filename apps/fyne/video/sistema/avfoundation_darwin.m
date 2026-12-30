// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin

#import <AVFoundation/AVFoundation.h>
#import <CoreMedia/CoreMedia.h>
#import <CoreVideo/CoreVideo.h>
#include <string.h>
#include "avfoundation_darwin.h"

// SytueAV es un fichero abierto. Un AVAssetReader solo va hacia delante y no se puede volver
// a colocar, así que buscar es hacer otro desde ese punto.
@interface SytueAV : NSObject {
@public
	AVURLAsset *fichero;
	AVAssetTrack *pistaVideo, *pistaAudio;
	AVAssetReader *lector;
	AVAssetReaderTrackOutput *salidaVideo, *salidaAudio;
	// La muestra que ya se ha pedido a cada pista y aún no se ha dado; se da la más temprana.
	CMSampleBufferRef video, audio, lista;
	int giro; // cuartos de vuelta en el sentido de las agujas del reloj
	int ancho, alto; // ya girado
}
@end

@implementation SytueAV
- (void)soltar {
	if (video) CFRelease(video);
	if (audio) CFRelease(audio);
	if (lista) CFRelease(lista);
	video = audio = lista = NULL;
	[lector cancelReading];
	lector = nil;
	salidaVideo = salidaAudio = nil;
}

- (void)dealloc {
	[self soltar];
}

- (BOOL)leerDesde:(int64_t)us {
	[self soltar];
	NSError *error = nil;
	AVAssetReader *l = [AVAssetReader assetReaderWithAsset:fichero error:&error];
	if (l == nil) return NO;
	if (us > 0) l.timeRange = CMTimeRangeMake(CMTimeMake(us, 1000000), kCMTimePositiveInfinity);
	if (pistaVideo != nil) {
		// A escala completa (420f): es como lee Go un YCbCr.
		AVAssetReaderTrackOutput *o = [AVAssetReaderTrackOutput assetReaderTrackOutputWithTrack:pistaVideo
			outputSettings:@{(id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_420YpCbCr8BiPlanarFullRange)}];
		o.alwaysCopiesSampleData = NO;
		if ([l canAddOutput:o]) {
			[l addOutput:o];
			salidaVideo = o;
		}
	}
	if (pistaAudio != nil) {
		AVAssetReaderTrackOutput *o = [AVAssetReaderTrackOutput assetReaderTrackOutputWithTrack:pistaAudio
			outputSettings:@{
				AVFormatIDKey: @(kAudioFormatLinearPCM),
				AVSampleRateKey: @48000,
				AVNumberOfChannelsKey: @1,
				AVLinearPCMBitDepthKey: @16,
				AVLinearPCMIsFloatKey: @NO,
				AVLinearPCMIsBigEndianKey: @NO,
				AVLinearPCMIsNonInterleaved: @NO,
			}];
		o.alwaysCopiesSampleData = NO;
		if ([l canAddOutput:o]) {
			[l addOutput:o];
			salidaAudio = o;
		}
	}
	if (salidaVideo == nil && salidaAudio == nil) return NO;
	if (![l startReading]) return NO;
	lector = l;
	return YES;
}
@end

static int64_t microsegundos(CMTime t) {
	return CMTIME_IS_NUMERIC(t) ? (int64_t)(CMTimeGetSeconds(t) * 1e6) : 0;
}

void *sytueAVAbrir(const char *ruta, SytueAVInfo *info) {
	@autoreleasepool {
		@try {
			SytueAV *s = [SytueAV new];
			NSURL *url = [NSURL fileURLWithFileSystemRepresentation:ruta isDirectory:NO relativeToURL:nil];
			s->fichero = [AVURLAsset URLAssetWithURL:url options:@{AVURLAssetPreferPreciseDurationAndTimingKey: @YES}];
			s->pistaVideo = [s->fichero tracksWithMediaType:AVMediaTypeVideo].firstObject;
			s->pistaAudio = [s->fichero tracksWithMediaType:AVMediaTypeAudio].firstObject;
			if (s->pistaVideo == nil && s->pistaAudio == nil) return NULL;
			if (s->pistaVideo != nil) {
				CGAffineTransform t = s->pistaVideo.preferredTransform;
				if (t.a == 0 && t.d == 0 && t.b != 0) s->giro = t.b > 0 ? 1 : 3;
				else if (t.a < 0 && t.d < 0) s->giro = 2;
			}
			if (![s leerDesde:0]) return NULL;
			memset(info, 0, sizeof *info);
			info->dur_us = microsegundos(s->fichero.duration);
			info->con_audio = s->salidaAudio != nil;
			// El primer fotograma ya descodificado: dice el tamaño de verdad y si se sabe leer.
			if (s->salidaVideo != nil) {
				s->video = [s->salidaVideo copyNextSampleBuffer];
				CVImageBufferRef pb = s->video ? CMSampleBufferGetImageBuffer(s->video) : NULL;
				if (pb != NULL) {
					int w = (int)CVPixelBufferGetWidth(pb) & ~1, h = (int)CVPixelBufferGetHeight(pb) & ~1;
					s->ancho = s->giro & 1 ? h : w;
					s->alto = s->giro & 1 ? w : h;
					info->con_video = w > 0 && h > 0;
				}
				if (!info->con_video) {
					// Sin códec para el vídeo: se queda en el sonido, y el lector se rehace sin
					// la pista que lo ha tumbado.
					s->pistaVideo = nil;
					if (s->pistaAudio == nil || ![s leerDesde:0]) return NULL;
					info->con_audio = s->salidaAudio != nil;
				}
			}
			info->ancho = s->ancho;
			info->alto = s->alto;
			if (!info->con_video && !info->con_audio) return NULL;
			return (void *)CFBridgingRetain(s);
		} @catch (NSException *e) {
			return NULL;
		}
	}
}

int sytueAVBuscar(void *h, int64_t us) {
	@autoreleasepool {
		@try {
			return [(__bridge SytueAV *)h leerDesde:us] ? 1 : 0;
		} @catch (NSException *e) {
			return 0;
		}
	}
}

int sytueAVSiguiente(void *h, int64_t *us, int *bytes) {
	@autoreleasepool {
		SytueAV *s = (__bridge SytueAV *)h;
		@try {
			for (;;) {
				if (s->lista) { CFRelease(s->lista); s->lista = NULL; }
				if (!s->video && s->salidaVideo) s->video = [s->salidaVideo copyNextSampleBuffer];
				if (!s->audio && s->salidaAudio) s->audio = [s->salidaAudio copyNextSampleBuffer];
				if (!s->video && !s->audio) {
					return s->lector == nil || s->lector.status == AVAssetReaderStatusFailed ? SYTUE_AV_ERROR : SYTUE_AV_FIN;
				}
				int64_t tv = s->video ? microsegundos(CMSampleBufferGetPresentationTimeStamp(s->video)) : INT64_MAX;
				int64_t ta = s->audio ? microsegundos(CMSampleBufferGetPresentationTimeStamp(s->audio)) : INT64_MAX;
				if (tv <= ta) {
					s->lista = s->video;
					s->video = NULL;
					if (CMSampleBufferGetImageBuffer(s->lista) == NULL) continue; // una marca, sin imagen
					*us = tv;
					*bytes = s->ancho * s->alto * 3 / 2;
					return SYTUE_AV_IMAGEN;
				}
				s->lista = s->audio;
				s->audio = NULL;
				CMBlockBufferRef b = CMSampleBufferGetDataBuffer(s->lista);
				if (b == NULL || CMBlockBufferGetDataLength(b) < 2) continue;
				*us = ta;
				*bytes = (int)CMBlockBufferGetDataLength(b) & ~1;
				return SYTUE_AV_SONIDO;
			}
		} @catch (NSException *e) {
			return SYTUE_AV_ERROR;
		}
	}
}

// girarPlano copia un plano de w×h puntos, de `paso` bytes entre puntos, girado `giro`
// cuartos de vuelta.
static void girarPlano(uint8_t *d, const uint8_t *o, size_t fila, int paso, int w, int h, int giro) {
	for (int y = 0; y < h; y++) {
		const uint8_t *p = o + (size_t)y * fila;
		for (int x = 0; x < w; x++, p += paso) {
			switch (giro) {
			case 1: d[(size_t)x * h + (h - 1 - y)] = *p; break;
			case 2: d[(size_t)(h - 1 - y) * w + (w - 1 - x)] = *p; break;
			case 3: d[(size_t)(w - 1 - x) * h + y] = *p; break;
			default: d[(size_t)y * w + x] = *p;
			}
		}
	}
}

int sytueAVCopiar(void *h, uint8_t *destino, int cabe) {
	SytueAV *s = (__bridge SytueAV *)h;
	if (s->lista == NULL) return 0;
	int n = 0;
	CVImageBufferRef pb = CMSampleBufferGetImageBuffer(s->lista);
	if (pb != NULL) {
		int w = s->giro & 1 ? s->alto : s->ancho, al = s->giro & 1 ? s->ancho : s->alto;
		n = w * al * 3 / 2;
		if (n > cabe || CVPixelBufferGetPlaneCount(pb) < 2 || (int)CVPixelBufferGetWidth(pb) < w ||
			(int)CVPixelBufferGetHeight(pb) < al || CVPixelBufferLockBaseAddress(pb, kCVPixelBufferLock_ReadOnly) != kCVReturnSuccess) {
			n = 0;
		} else {
			const uint8_t *uv = CVPixelBufferGetBaseAddressOfPlane(pb, 1);
			size_t filaUV = CVPixelBufferGetBytesPerRowOfPlane(pb, 1);
			girarPlano(destino, CVPixelBufferGetBaseAddressOfPlane(pb, 0), CVPixelBufferGetBytesPerRowOfPlane(pb, 0), 1, w, al, s->giro);
			girarPlano(destino + (size_t)w * al, uv, filaUV, 2, w / 2, al / 2, s->giro);
			girarPlano(destino + (size_t)w * al + (size_t)(w / 2) * (al / 2), uv + 1, filaUV, 2, w / 2, al / 2, s->giro);
			CVPixelBufferUnlockBaseAddress(pb, kCVPixelBufferLock_ReadOnly);
		}
	} else {
		CMBlockBufferRef b = CMSampleBufferGetDataBuffer(s->lista);
		n = b ? (int)CMBlockBufferGetDataLength(b) & ~1 : 0;
		if (n > cabe || (n > 0 && CMBlockBufferCopyDataBytes(b, 0, (size_t)n, destino) != kCMBlockBufferNoErr)) n = 0;
	}
	CFRelease(s->lista);
	s->lista = NULL;
	return n;
}

void sytueAVCerrar(void *h) {
	@autoreleasepool {
		CFBridgingRelease(h);
	}
}
