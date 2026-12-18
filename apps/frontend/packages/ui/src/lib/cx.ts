/** Utilidad de clases condicionales para los componentes de @sytue/ui (cero dependencias). */
export type ClassValue =
  string | number | bigint | boolean | null | undefined | ClassDictionary | ClassArray;
export interface ClassDictionary {
  [id: string]: unknown;
}
export type ClassArray = ClassValue[];

function appendClass(value: ClassValue, out: string[]): void {
  if (!value) return;
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'bigint') {
    out.push(String(value));
    return;
  }
  if (Array.isArray(value)) {
    for (const item of value) appendClass(item, out);
    return;
  }
  if (typeof value === 'object') {
    for (const [key, active] of Object.entries(value)) {
      if (active) out.push(key);
    }
  }
}

export function cx(...inputs: ClassValue[]): string {
  const out: string[] = [];
  for (const input of inputs) appendClass(input, out);
  return out.join(' ');
}
