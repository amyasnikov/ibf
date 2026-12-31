import BigNumber from 'bignumber.js';
import JSONbig from 'json-bigint';
import { stringify } from 'yaml';

const jsonBig = JSONbig({
  protoAction: 'preserve',
  constructorAction: 'preserve',
});

export function parseJsonViewData(raw: string): unknown {
  const start = raw.search(/\S/);
  if (start === -1) return undefined;
  const first = raw[start];
  if (first !== '{' && first !== '[') return undefined;
  try {
    const value: unknown = jsonBig.parse(raw.slice(start));
    return value !== null && typeof value === 'object' ? value : undefined;
  } catch {
    return undefined;
  }
}

export function formatJsonForView(value: unknown): string {
  return jsonBig.stringify(value, null, 2) ?? '';
}

function toYamlValue(value: unknown): unknown {
  if (BigNumber.isBigNumber(value)) {
    return value.isInteger()
      ? BigInt(value.toFixed())
      : Number(value.toString());
  }
  if (Array.isArray(value)) return value.map(toYamlValue);
  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [key, toYamlValue(item)]),
    );
  }
  return value;
}

export function formatYamlForView(value: unknown): string {
  return stringify(toYamlValue(value));
}
