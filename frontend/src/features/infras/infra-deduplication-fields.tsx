import { Info } from 'lucide-react';

import { RequiredMark } from './shared';

const PREFIX_SUFFIX_HINT =
  'Tenant deduplicator will be added to the beginning (prefix) or the end (suffix) of the name of a resource block.';

function FieldHint({ text }: { text: string }) {
  return (
    <button
      aria-label={text}
      className="inline-flex text-slate-400 transition hover:text-slate-600 focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-blue-600"
      title={text}
      type="button"
    >
      <Info aria-hidden="true" className="size-3.5" />
    </button>
  );
}

type PrefixSuffixToggleProps = {
  defaultIsSuffix?: boolean;
  disabled?: boolean;
  name: string;
};

function PrefixSuffixToggle({
  defaultIsSuffix = false,
  disabled = false,
  name,
}: PrefixSuffixToggleProps) {
  return (
    <label
      className={`group flex w-fit items-center gap-3 ${disabled ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'}`}
    >
      <input
        className="sr-only"
        defaultChecked={defaultIsSuffix}
        disabled={disabled}
        name={name}
        type="checkbox"
      />
      <span className="text-sm font-semibold text-slate-900 group-has-checked:font-medium group-has-checked:text-slate-500">
        Prefix
      </span>
      <span
        aria-hidden="true"
        className="relative inline-flex h-7 w-12 shrink-0 rounded-full bg-slate-200 group-has-focus-visible:outline-2 group-has-focus-visible:outline-offset-2 group-has-focus-visible:outline-blue-600 has-disabled:bg-slate-100"
      >
        <span className="absolute top-0.5 left-0.5 size-6 rounded-full bg-white shadow-sm transition-transform group-has-checked:translate-x-5" />
      </span>
      <span className="text-sm font-medium text-slate-500 group-has-checked:font-semibold group-has-checked:text-slate-900">
        Suffix
      </span>
    </label>
  );
}

type InfraDeduplicationFieldsProps = {
  defaultIsSuffix?: boolean;
  defaultLength?: number;
  disabled?: boolean;
  lengthRequired?: boolean;
};

export function InfraDeduplicationFields({
  defaultIsSuffix = false,
  defaultLength = 3,
  disabled = false,
  lengthRequired = true,
}: InfraDeduplicationFieldsProps) {
  return (
    <fieldset
      className="space-y-4 rounded-md border border-slate-200 p-4 sm:col-span-2"
      disabled={disabled}
    >
      <legend className="px-1 text-sm font-semibold text-slate-900">
        Deduplication
      </legend>
      <div className="flex items-center gap-2">
        <PrefixSuffixToggle
          defaultIsSuffix={defaultIsSuffix}
          disabled={disabled}
          name="dedup_is_suffix"
        />
        <FieldHint text={PREFIX_SUFFIX_HINT} />
      </div>
      <label>
        <span className="icn-label">
          Length
          {lengthRequired ? <RequiredMark /> : null}
        </span>
        <input
          className="icn-input max-w-32"
          defaultValue={defaultLength}
          disabled={disabled}
          max="5"
          min="1"
          name="dedup_length"
          required={lengthRequired}
          type="number"
        />
      </label>
    </fieldset>
  );
}
