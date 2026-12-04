function minorUnitFactor(fmt: Intl.NumberFormat): number {
  return 10 ** (fmt.resolvedOptions().maximumFractionDigits ?? 2);
}

export function formatMoney(minorUnits: number, currency: string, locale?: string): string {
  const fmt = new Intl.NumberFormat(locale, { style: "currency", currency });
  return fmt.format(minorUnits / minorUnitFactor(fmt));
}

export function toMinorUnits(majorUnits: number, currency: string, locale?: string): number {
  const fmt = new Intl.NumberFormat(locale, { style: "currency", currency });
  return Math.round(majorUnits * minorUnitFactor(fmt));
}

export function toMajorUnits(minorUnits: number, currency: string, locale?: string): number {
  const fmt = new Intl.NumberFormat(locale, { style: "currency", currency });
  return minorUnits / minorUnitFactor(fmt);
}
