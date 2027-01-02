/**
 * El color por defecto de la organización (ADR 0071).
 *
 * Lo que se fija aquí NO es la elección de nadie: es lo que ve quien no ha elegido lo
 * suyo en su menú de cuenta. Se guarda al pulsar y no hay botón: no es un formulario,
 * es una elección entre las opciones que la suite ofrece.
 *
 * TRAS GUARDAR SE REFRESCA LA SESIÓN. El valor viaja en el id_token (`org_color`), así
 * que sin ese refresco la consola seguiría enseñando —y pintando— el anterior hasta que
 * caducara el token del propio administrador: guardar, recargar y ver el valor viejo.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import {
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  Icon,
  THEME_COLORS,
  cx,
  themeColorSwatch,
  type ThemeColor,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { useSesionCaida } from '@sytue/shell';
import { useT } from '../i18n/index.js';

export function OrgColorCard({ locale, color }: { locale: Locale; color: string }): JSX.Element {
  const t = useT(locale);
  const [actual, setActual] = useState(color);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState(false);
  const sesion = useSesionCaida({ locale, enOtraPestana: false });

  async function elegir(o: ThemeColor) {
    if (o === actual || ocupado) return;
    setOcupado(true);
    setError(false);
    try {
      const res = await sesion.mandar('/api/admin/org/color', {
        method: 'PUT',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ color: o }),
      });
      if (!res) return;
      // Sin mirar la respuesta, un 403 marcaba la opción y el valor seguía siendo
      // el anterior: éxito fingido.
      if (!res.ok) throw new Error(String(res.status));
      setActual(o);
      // Mejor esfuerzo: si falla, el valor llega igual con el siguiente token.
      await fetch('/auth/refresh', { method: 'POST' }).catch(() => undefined);
    } catch {
      setError(true);
    } finally {
      setOcupado(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t('orgColor.title')}</CardTitle>
      </CardHeader>
      <CardBody class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t('orgColor.description')}</p>
        <div role="radiogroup" aria-label={t('orgColor.title')} class="flex flex-wrap gap-2">
          {THEME_COLORS.map((o) => (
            <button
              key={o}
              type="button"
              role="radio"
              aria-checked={actual === o}
              disabled={ocupado}
              onClick={() => void elegir(o)}
              class={cx(
                'sytue-focus-ring rounded-control flex h-10 items-center gap-2 border px-3 text-sm font-medium',
                actual === o
                  ? 'border-primary bg-selected text-text'
                  : 'border-border-strong text-text-muted hover:bg-bg-subtle',
              )}
            >
              {/* La muestra sale de la hoja, no del primario en vigor: hay que ver
                  también el color que no está pintado. */}
              <span
                aria-hidden="true"
                class="size-4 rounded-full"
                style={{ background: themeColorSwatch(o) }}
              />
              {translate(locale, `account.color.${o}`)}
              {/* La marca, además del borde: la elección no puede leerse solo por color. */}
              {actual === o ? <Icon name="check" size={16} /> : null}
            </button>
          ))}
        </div>
        {sesion.aviso}
        {error ? (
          <p class="text-danger-text text-xs" role="alert">
            {t('orgColor.error')}
          </p>
        ) : null}
      </CardBody>
    </Card>
  );
}
