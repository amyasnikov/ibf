import { DEDUPLICATOR_LENGTH_HINT } from './deduplication-hint';
import { FieldHint } from './deduplication-hint-ui';
import { RequiredMark } from './shared';

type InfraDeduplicationFieldsProps = {
  defaultLength?: number;
  disabled?: boolean;
  lengthRequired?: boolean;
};

export function InfraDeduplicationFields({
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
      <label>
        <span className="icn-label inline-flex items-center gap-1.5">
          Length
          {lengthRequired ? <RequiredMark /> : null}
          <FieldHint text={DEDUPLICATOR_LENGTH_HINT} />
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
