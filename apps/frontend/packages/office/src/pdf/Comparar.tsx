/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El diálogo «Comparar»: con qué documento. Lo que sale va a `VistaComparada`; aquí se queda lo
 * que impide llegar a ella, que es donde se puede arreglar (la ruta, la contraseña).
 */
import { Button, Spinner } from '@sytue/ui';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { ErrorPDF, pideContrasena } from './api';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';
import type { Comparado } from './VistaComparada';

export function Comparar({
  t,
  path,
  clave,
  onComparado,
}: {
  t: DocsT;
  path: string;
  /** Con la que se abrió el documento, si la pide. */
  clave: string;
  onComparado: (c: Comparado) => void;
}) {
  const fuente = useFuentePdf(path);
  const [ruta, setRuta] = useState('');
  const [fichero, setFichero] = useState<File | null>(null);
  const [suClave, setSuClave] = useState('');
  const [conClave, setConClave] = useState(false);
  const [trabajando, setTrabajando] = useState(false);
  const [fallo, setFallo] = useState('');
  const campoClave = useRef<HTMLInputElement>(null);
  const abierto = useRef(true);
  useEffect(() => {
    abierto.current = true;
    return () => {
      abierto.current = false;
    };
  }, []);
  useEffect(() => {
    if (conClave) campoClave.current?.focus();
  }, [conClave]);

  const cambiaElOtro = () => {
    setFallo('');
    setSuClave('');
    setConClave(false);
  };
  const comparar = async () => {
    setTrabajando(true);
    setFallo('');
    const con = fuente.compararCon({ de: fichero ?? ruta.trim(), clave: suClave }, clave);
    try {
      const r = await con.comparar();
      if (abierto.current) onComparado({ con, nombre: fichero?.name ?? ruta.trim(), ...r });
      else con.soltar();
    } catch (e) {
      con.soltar();
      if (!abierto.current) return;
      if (pideContrasena(e)) {
        setConClave(true);
        if (suClave) setFallo(t('sheet.msg.wrongPassword'));
      } else if (e instanceof ErrorPDF && e.codigo === 'download_failed') {
        setFallo(t('pdf.dialog.comparar.error'));
      } else setFallo(mensajeDeError(e, t, 'pdf.compare.failed'));
    } finally {
      if (abierto.current) setTrabajando(false);
    }
  };

  return (
    <form
      class="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        void comparar();
      }}
    >
      <p class="text-text-muted text-xs">{t('pdf.compare.help')}</p>
      <Etiquetado rotulo={t('pdf.dialog.comparar.path')}>
        <input
          required={fichero === null}
          value={ruta}
          onInput={(e) => {
            setRuta(e.currentTarget.value);
            setFichero(null);
            cambiaElOtro();
          }}
          placeholder="/Documentos/contrato-v2.pdf"
          class={CAMPO}
        />
      </Etiquetado>
      {/* Uno del equipo no sale de él: solo se ofrece cuando se compara aquí. */}
      {fuente.local && (
        <label class="border-border text-text-muted hover:bg-bg-subtle sytue-focus-ring-within flex min-h-11 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-md border border-dashed px-3 py-2 text-xs">
          {fichero && (
            <span class="text-text max-w-full truncate" title={fichero.name}>
              {fichero.name}
            </span>
          )}
          {t('pdf.open.pick')}
          <input
            type="file"
            accept="application/pdf,.pdf"
            class="sr-only"
            onChange={(e) => {
              const f = e.currentTarget.files?.[0];
              e.currentTarget.value = ''; // volver a elegir el MISMO fichero
              if (!f) return;
              setFichero(f);
              setRuta('');
              cambiaElOtro();
            }}
          />
        </label>
      )}
      {conClave && (
        <Etiquetado rotulo={t('pdf.compare.password')}>
          <input
            ref={campoClave}
            type="password"
            required
            autocomplete="off"
            value={suClave}
            onInput={(e) => setSuClave(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
      )}
      {fallo !== '' && (
        <p class="text-danger-text text-xs" role="alert">
          {fallo}
        </p>
      )}
      <div class="flex items-center justify-end gap-3">
        {trabajando && (
          <span role="status" class="text-text-muted flex items-center gap-2 text-xs">
            <Spinner size={14} />
            {t('pdf.working')}
          </span>
        )}
        <Button type="submit" disabled={trabajando}>
          {t('pdf.dialog.comparar.run')}
        </Button>
      </div>
    </form>
  );
}
