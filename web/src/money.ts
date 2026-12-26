import exponents from '../../internal/money/currencies.json' with { type: 'json' };

export const currencies = Object.keys(exponents);

function digits(code: string) {
  if (!Object.hasOwn(exponents, code)) throw new Error('Unsupported currency.');
  return exponents[code as keyof typeof exponents];
}

export function parseUnits(input: string, code: string): bigint {
  const places = digits(code);
  const raw = input.trim();
  const parts = /^([+-]?)([0-9]+)(?:\.([0-9]+))?$/.exec(raw);
  if (!parts || raw.length > 64) throw new Error('Enter a signed decimal amount without separators.');
  const fraction = parts[3] ?? '';
  if (/[1-9]/.test(fraction.slice(places))) throw new Error(code + ' allows ' + places + ' decimal places.');
  const units = BigInt(parts[1] + parts[2] + fraction.slice(0, places).padEnd(places, '0'));
  if (BigInt.asIntN(64, units) !== units) throw new Error('Amount exceeds the supported range.');
  return units;
}

export function decimal(units: bigint, code: string) {
  const places = digits(code);
  const raw = (units < 0n ? -units : units).toString().padStart(places + 1, '0');
  return (units < 0n ? '-' : '') + (places ? raw.slice(0, -places) + '.' + raw.slice(-places) : raw);
}

export function amount(value: unknown, currency: unknown): string {
  if (typeof value !== 'string' || !/^-?\d+$/.test(value)) return '—';
  if (typeof currency !== 'string' || !Object.hasOwn(exponents, currency))
    return value + ' minor units (unsupported currency)';
  const [whole, fraction] = decimal(BigInt(value), currency).split('.');
  return whole.replace('-', '−').replace(/\B(?=(\d{3})+(?!\d))/g, ',') + (fraction ? '.' + fraction : '') + ' ' + currency;
}
