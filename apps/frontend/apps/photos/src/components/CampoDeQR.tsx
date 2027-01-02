/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que dice un código QR, por campos: un enlace, una red wifi, un contacto. Quien sabe escribirlo, y
 * leerlo de uno que ya está puesto, es el núcleo.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import { Button, Input, Textarea } from '@sytue/ui';
import {
  TIPOS_DE_QR,
  type CampoDeQR as Campo,
  type NombreDeQR,
} from '../editor/catalogo-formas.js';
import { deUnaEnUna, escribirQR, leerQR, type DatosDeQR } from '../editor/nucleo.js';
import type { T } from '../i18n/index.js';
import { Lista, Opcion } from './Campos.js';

const nombreDe = (t: T, x: NombreDeQR): string => ('nombre' in x ? x.nombre : t(x.rotulo));

export function CampoDeQR({
  t,
  texto,
  nivel,
  alEscribir,
  alFallar,
}: {
  t: T;
  texto: string;
  /** Lo que aguanta que se tape. */
  nivel: number;
  alEscribir: (texto: string) => void;
  alFallar: () => void;
}): JSX.Element | null {
  const [datos, setDatos] = useState<DatosDeQR | null>(null);
  const [malos, setMalos] = useState<readonly string[]>([]);
  const [cabe, setCabe] = useState(true);
  const [enCola] = useState(deUnaEnUna);
  /** El último que ha salido de aquí: ese no hay que leerlo. */
  const suyo = useRef<string | null>(null);
  const fallar = useRef(alFallar);
  fallar.current = alFallar;
  useEffect(() => {
    if (texto === suyo.current) return;
    let vivo = true;
    leerQR(texto).then(
      (leidos) => {
        if (!vivo) return;
        suyo.current = texto;
        setDatos(leidos);
        setMalos([]);
        setCabe(true);
      },
      () => vivo && fallar.current(),
    );
    return () => {
      vivo = false;
    };
  }, [texto]);
  if (!datos) return null;
  const con = (nuevos: DatosDeQR) => {
    setDatos(nuevos);
    enCola(async () => {
      try {
        const hecho = await escribirQR(nuevos, nivel);
        setMalos(hecho.malos);
        setCabe(hecho.cabe || hecho.malos.length > 0);
        // A medio escribir se queda el de antes: la foto no pasa por un código que no dice nada.
        if (!hecho.cabe || hecho.malos.length > 0) return;
        suyo.current = hecho.texto;
        alEscribir(hecho.texto);
      } catch {
        fallar.current();
      }
    });
  };
  const tipo = TIPOS_DE_QR.find((x) => x.id === datos.tipo) ?? TIPOS_DE_QR[0]!;
  return (
    <>
      <Lista
        rotulo={t('editor.qrContent')}
        valor={tipo.id}
        opciones={TIPOS_DE_QR.map((x) => ({ valor: x.id, rotulo: nombreDe(t, x) }))}
        // Los campos que tenga el otro se quedan: el teléfono de un mensaje es el de una llamada.
        alCambiar={(id) => con({ ...datos, tipo: id })}
      />
      {tipo.campos.map((campo) => (
        <UnCampo
          key={campo.id}
          {...{ t, campo }}
          valor={datos.campos[campo.id] ?? ''}
          mal={malos.includes(campo.id)}
          alCambiar={(v) => con({ ...datos, campos: { ...datos.campos, [campo.id]: v } })}
        />
      ))}
      {cabe ? null : (
        <p role="alert" class="text-danger-text text-xs">
          {t('editor.qrTooLong')}
        </p>
      )}
      {/^https?:\/\//i.test(texto) ? (
        <Button
          href={texto}
          target="_blank"
          rel="noopener noreferrer"
          variant="ghost"
          size="sm"
          class="self-start"
        >
          {t('editor.qrVisit')}
        </Button>
      ) : null}
    </>
  );
}

function UnCampo({
  t,
  campo: { rotulo, que, teclado, opciones = [] },
  valor,
  mal,
  alCambiar,
}: {
  t: T;
  campo: Campo;
  valor: string;
  mal: boolean;
  alCambiar: (v: string) => void;
}): JSX.Element {
  const id = useId();
  if (que === 'lista') {
    return (
      <Lista
        rotulo={t(rotulo)}
        valor={valor || opciones[0]!.id}
        opciones={opciones.map((x) => ({ valor: x.id, rotulo: nombreDe(t, x) }))}
        alCambiar={alCambiar}
      />
    );
  }
  if (que === 'siono') {
    return (
      <div>
        <Opcion puesta={valor === '1'} alPulsar={() => alCambiar(valor === '1' ? '' : '1')}>
          {t(rotulo)}
        </Opcion>
      </div>
    );
  }
  // Uno vacío no está mal: está por escribir.
  const avisa = mal && valor.trim() !== '';
  const comunes = {
    id,
    value: valor,
    autocomplete: 'off',
    spellcheck: que === 'largo',
    'aria-invalid': avisa,
    ...(avisa ? { 'aria-describedby': `${id}-mal` } : {}),
    onInput: (e: { currentTarget: { value: string } }) => alCambiar(e.currentTarget.value),
  };
  return (
    <div class="flex min-w-0 flex-col gap-1 text-sm">
      <label htmlFor={id}>{t(rotulo)}</label>
      {que === 'largo' ? (
        <Textarea rows={2} {...comunes} />
      ) : (
        <Input size="sm" {...comunes} {...(teclado ? { inputMode: teclado } : {})} />
      )}
      {avisa ? (
        <p id={`${id}-mal`} class="text-danger-text text-xs">
          {t('editor.qrFieldBad')}
        </p>
      ) : null}
    </div>
  );
}
