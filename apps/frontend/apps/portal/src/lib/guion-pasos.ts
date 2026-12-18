/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL GUION DE ANTES DE PINTAR DE LOS «PRIMEROS PASOS», CONSTANTE.
 *
 * Va en línea JUSTO DETRÁS de la isla de la portada: aplica lo que este navegador
 * recuerda (tarjeta oculta, Sytue One ya instalada) al HTML del SSR antes del primer
 * pintado. Sin él, quien ocultó la tarjeta la vería aparecer y esfumarse en cada
 * visita: el servidor no puede leer `localStorage`. Al hidratar, el componente llega
 * a lo mismo con `pasosVisibles` y Preact quita lo que este guion solo escondió.
 *
 * Por qué constante: la CSP del portal no admite scripts en línea (`sytueCsp`), y uno
 * en línea solo corre si su hash está en la política, que se fija al construir. La
 * clave de las preferencias (persona y organización) la lee de `data-clave` en la
 * tarjeta; antes iba dentro del guion y cada persona tenía uno distinto. Este módulo
 * no importa nada: lo lee también `astro.config.mjs` para calcular el hash.
 *
 * Una tarjeta con `data-recuperacion-fija` (cuenta personal) no se esconde entera al
 * estar oculta: se queda el paso de recuperación. Y si, por oculta o porque «instalar»
 * se va al estar ya instalada, lo único que queda a la vista es ese paso, se va
 * también el botón «Ocultar» (`data-ocultar`), que ya no tendría nada que quitar. Es
 * lo que hacen `pasosVisibles` y `puedeOcultar` en el componente: si el guion dejara
 * el botón y el componente lo quitara, la cabecera cambiaría de alto al hidratar y
 * las apps de debajo se moverían.
 */

/** El `id` de la tarjeta: lo busca el guion de antes de pintar. */
export const ID_TARJETA_PASOS = 'primeros-pasos';

/** El atributo de la tarjeta con la clave de las preferencias en `localStorage`. */
export const ATRIBUTO_CLAVE_PASOS = 'data-clave';

export const GUION_ANTES_DE_PINTAR =
  `(function(){try{var c=document.getElementById(${JSON.stringify(ID_TARJETA_PASOS)});if(!c)return;` +
  `var k=c.getAttribute(${JSON.stringify(ATRIBUTO_CLAVE_PASOS)});if(!k)return;` +
  `var p=JSON.parse(localStorage.getItem(k)||'{}')||{};var f=c.hasAttribute('data-recuperacion-fija');` +
  `if(p.oculto===true){if(!f){c.hidden=true;return}` +
  `var o=c.querySelectorAll('[data-paso]:not([data-paso="recuperacion"])');` +
  `for(var j=0;j<o.length;j++)o[j].hidden=true}` +
  `if(p.instalada===true||matchMedia('(display-mode: standalone)').matches){` +
  `var i=c.querySelector('[data-paso="instalar"]');if(i)i.hidden=true}` +
  `if(!c.querySelector('[data-paso]:not([hidden])')){c.hidden=true;return}` +
  `if(f&&!c.querySelector('[data-paso]:not([hidden]):not([data-paso="recuperacion"])')){` +
  `var b=c.querySelector('[data-ocultar]');if(b)b.hidden=true}}catch(e){}})();`;
