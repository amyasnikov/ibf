import { parse as parseYaml } from 'yaml';
import { describe, expect, it } from 'vitest';

import {
  formatJsonForView,
  formatYamlForView,
  parseJsonViewData,
} from './json-file-view';

describe('parseJsonViewData', () => {
  it('parses compact objects and arrays with leading whitespace', () => {
    expect(parseJsonViewData('{"a":1,"b":[true,null]}')).toEqual({
      a: 1,
      b: [true, null],
    });
    expect(parseJsonViewData('  \n\t [{"id":1},{"id":2}]')).toEqual([
      { id: 1 },
      { id: 2 },
    ]);
    expect(parseJsonViewData('\uFEFF{"a":1}')).toEqual({ a: 1 });
  });

  it.each([
    '',
    '   \n ',
    'hello',
    'a: 1\nb: 2',
    '{a: 1}',
    "{'a': 1}",
    '{"a":1,}',
    '{"a":1} trailing',
    '{"a":1}{"b":2}',
    '{"a":undefined}',
    '[1,2,]',
    '[1,2',
    '123',
    'true',
    'null',
    '"text"',
    'function f() { return { a: 1 }; }',
  ])('rejects non-JSON or non-container content: %s', (raw) => {
    expect(parseJsonViewData(raw)).toBeUndefined();
  });

  it('accepts keys named __proto__ and constructor without prototype pollution', () => {
    const raw = '{"__proto__":{"polluted":true},"constructor":"field"}';
    const value = parseJsonViewData(raw);
    expect(value).toBeDefined();
    expect(({} as Record<string, unknown>).polluted).toBeUndefined();
    const formatted = formatJsonForView(value);
    expect(formatted).toContain('"__proto__"');
    expect(formatted).toContain('"constructor": "field"');
    expect(formatYamlForView(value)).toContain('__proto__:');
  });
});

describe('formatJsonForView and formatYamlForView', () => {
  it('pretty-prints compact JSON with 2-space indentation and preserves null values', () => {
    const value = parseJsonViewData(
      '{"name":"dev","tags":["a"],"meta":null,"empty":{}}',
    );
    const pretty = formatJsonForView(value);
    expect(pretty).toBe(
      '{\n  "name": "dev",\n  "tags": [\n    "a"\n  ],\n  "meta": null,\n  "empty": {}\n}',
    );
  });

  it('preserves 64-bit integer digits in both JSON and YAML without quotes', () => {
    const value = parseJsonViewData(
      '{"id":9223372036854775807,"neg":-9223372036854775808,"arr":[12345678901234567890],"strId":"9223372036854775807"}',
    );
    const pretty = formatJsonForView(value);
    expect(pretty).toContain('"id": 9223372036854775807');
    expect(pretty).toContain('"neg": -9223372036854775808');
    expect(pretty).toContain('"strId": "9223372036854775807"');
    expect(() => JSON.parse(pretty)).not.toThrow();
    expect(pretty).not.toContain('9223372036854776000');

    const yamlText = formatYamlForView(value);
    expect(yamlText).toContain('id: 9223372036854775807');
    expect(yamlText).toContain('neg: -9223372036854775808');
    expect(yamlText).toContain('- 12345678901234567890');
    expect(yamlText).not.toMatch(/^id: "9223372036854775807"$/m);
    expect(yamlText).toMatch(/^strId: "9223372036854775807"$/m);
    const roundTrip = parseYaml(yamlText, { intAsBigInt: true }) as Record<
      string,
      unknown
    >;
    expect(roundTrip.id).toBe(9223372036854775807n);
    expect(roundTrip.neg).toBe(-9223372036854775808n);
    expect(roundTrip.strId).toBe('9223372036854775807');
  });

  it('handles long floats, exponents, and large numbers in YAML without BigNumber internals', () => {
    const value = parseJsonViewData(
      '{"ratio":0.123456789012345678,"exp":1.23e25,"smallExp":1.234567890123456e-5,"float":1.25}',
    );
    const pretty = formatJsonForView(value);
    expect(pretty).toContain('"ratio": 0.123456789012345678');
    expect(() => JSON.parse(pretty)).not.toThrow();

    const yamlText = formatYamlForView(value);
    const parsed = parseYaml(yamlText) as Record<string, unknown>;
    expect(typeof parsed.ratio).toBe('number');
    expect(typeof parsed.exp).toBe('number');
    expect(typeof parsed.smallExp).toBe('number');
    expect(parsed.float).toBe(1.25);
  });

  it('formats top-level arrays as YAML sequences', () => {
    const value = parseJsonViewData('[{"id":1},{"id":2}]');
    const yamlText = formatYamlForView(value);
    expect(yamlText).toContain('- id: 1');
    expect(yamlText).toContain('- id: 2');
    expect(parseYaml(yamlText)).toEqual([{ id: 1 }, { id: 2 }]);
  });
});
