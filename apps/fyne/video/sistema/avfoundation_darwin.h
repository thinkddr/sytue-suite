// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

#include <stdint.h>

// SytueAVInfo es lo que se sabe del fichero al abrirlo (el tamaño, ya girado).
typedef struct {
	int64_t dur_us;
	int ancho, alto;
	int con_video, con_audio;
} SytueAVInfo;

// Lo que devuelve sytueAVSiguiente.
enum { SYTUE_AV_ERROR = -1, SYTUE_AV_FIN = 0, SYTUE_AV_IMAGEN = 1, SYTUE_AV_SONIDO = 2 };

// sytueAVAbrir abre un fichero; NULL si AVFoundation no lo lee.
void *sytueAVAbrir(const char *ruta, SytueAVInfo *info);
// sytueAVBuscar vuelve a leer desde ese instante; 0 si no puede.
int sytueAVBuscar(void *h, int64_t us);
// sytueAVSiguiente deja preparada la muestra siguiente: su instante y cuántos bytes ocupa.
int sytueAVSiguiente(void *h, int64_t *us, int *bytes);
// sytueAVCopiar copia la muestra preparada y la suelta: la imagen en I420 sin relleno o el
// sonido en PCM mono de 16 bits. Devuelve los bytes copiados.
int sytueAVCopiar(void *h, uint8_t *destino, int cabe);
void sytueAVCerrar(void *h);
