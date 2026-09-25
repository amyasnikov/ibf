import {
  useEffect,
  useRef,
  type RefObject,
  type SelectHTMLAttributes,
} from 'react';
import { isCancelledError } from '@tanstack/react-query';
import TomSelect from 'tom-select';
import type { TomOption } from 'tom-select/dist/esm/types/core.js';

import { queryClient } from '../app/query-client';

export const ENTITY_PICKER_PAGE_SIZE = 10;

export type EntityOption = {
  value: number;
  label: string;
  description?: string;
  disabled?: boolean;
};

export type EntityPage = {
  options: EntityOption[];
  lastPage: boolean;
};

// Shared result mapping belongs next to the picker contract.
// eslint-disable-next-line react-refresh/only-export-components
export function toEntityPage<Item>(
  result: { items?: Item[]; last_page?: boolean },
  map: (item: Item) => EntityOption,
): EntityPage {
  return {
    options: (result.items ?? []).map(map),
    lastPage: result.last_page !== false,
  };
}

type CommonProps = Pick<
  SelectHTMLAttributes<HTMLSelectElement>,
  | 'aria-describedby'
  | 'aria-invalid'
  | 'aria-label'
  | 'className'
  | 'disabled'
  | 'id'
  | 'name'
  | 'required'
> & {
  placeholder?: string;
  selectedOption?: EntityOption;
  selectedOptions?: EntityOption[];
  multiple?: boolean;
  values?: number[];
  onValuesChange?: (values: number[]) => void;
  value?: number;
  defaultValue?: number;
  onValueChange?: (value: number | undefined) => void;
};

type RemoteProps = CommonProps & {
  queryKey: readonly unknown[];
  loadOptions: (
    query: string,
    page: number,
    signal: AbortSignal,
  ) => Promise<EntityPage>;
  options?: never;
};

type StaticProps = CommonProps & {
  options: EntityOption[];
  queryKey?: never;
  loadOptions?: never;
};

export type EntityPickerProps = RemoteProps | StaticProps;

type PageToken = { query: string; page: number };
const livePickers = new WeakSet<TomSelect>();

const clearButtonPlugin = {
  clear_button: {
    title: 'Clear selection',
    html: (data: {
      className: string;
      title: string;
      role: string;
      tabindex: string | number;
    }) =>
      `<div class="${data.className}" title="${data.title}" role="${data.role}" tabindex="${data.tabindex}" aria-label="${data.title}"><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg></div>`,
  },
};

function isRemote(props: EntityPickerProps): props is RemoteProps {
  return typeof props.loadOptions === 'function';
}

function optionMarkup(option: TomOption, escape: (value: string) => string) {
  const description = option.description
    ? `<span class="entity-picker-description">${escape(String(option.description))}</span>`
    : '';
  return `<div class="entity-picker-option"><span class="entity-picker-label">${escape(String(option.label))}</span>${description}</div>`;
}

function initialOptions(props: EntityPickerProps): EntityOption[] {
  const selected = [
    ...(props.selectedOptions ?? []),
    ...(props.selectedOption ? [props.selectedOption] : []),
  ];
  const options = 'options' in props && props.options ? props.options : [];
  return [
    ...options,
    ...selected.filter(
      (item) => !options.some((option) => option.value === item.value),
    ),
  ];
}

function selectedValue(props: EntityPickerProps): string {
  const value = Object.hasOwn(props, 'value')
    ? props.value
    : (props.defaultValue ?? props.selectedOption?.value);
  return value ? String(value) : '';
}

function uniqueOptions(
  picker: TomSelect,
  options: EntityOption[],
  page: number,
) {
  const values = new Set<string>();
  return options.filter((option) => {
    const value = String(option.value);
    if (values.has(value) || (page > 1 && picker.options[value])) return false;
    values.add(value);
    return true;
  });
}

function remoteSettings(
  props: RemoteProps,
  onChange: (value: string | string[] | number) => void,
) {
  const cacheKey = ['entity-picker', ...props.queryKey] as const;
  return {
    plugins: {
      virtual_scroll: {},
      ...(props.multiple
        ? { remove_button: { title: 'Remove' } }
        : clearButtonPlugin),
    },
    firstUrl: (query: string): PageToken => ({ query, page: 1 }),
    load(
      this: TomSelect,
      query: string,
      callback: (options?: TomOption[]) => void,
    ) {
      const token = this.getUrl(query) as PageToken | undefined;
      if (!token) return callback();
      void loadRemotePage(this, props, cacheKey, token, callback);
    },
    loadThrottle: 300,
    maxOptions: null,
    preload: 'focus',
    searchField: [],
    shouldLoad: () => true,
    onChange,
  };
}

async function loadRemotePage(
  picker: TomSelect,
  props: RemoteProps,
  cacheKey: readonly unknown[],
  token: PageToken,
  callback: (options?: TomOption[]) => void,
) {
  try {
    const result = await queryClient.fetchQuery({
      queryKey: [...cacheKey, token.query, token.page],
      queryFn: ({ signal }) =>
        props.loadOptions(token.query, token.page, signal),
      retry: false,
      staleTime: 30_000,
    });
    if (!livePickers.has(picker)) return;
    picker.setNextUrl(
      token.query,
      result.lastPage ? undefined : { ...token, page: token.page + 1 },
    );
    callback(uniqueOptions(picker, result.options, token.page));
  } catch (error) {
    if (!livePickers.has(picker)) return;
    if (isCancelledError(error)) {
      picker.setNextUrl(token.query, undefined);
      return callback();
    }
    picker.setNextUrl(token.query, token);
    callback([
      {
        value: `__error_${token.query}_${token.page}`,
        label:
          error instanceof Error ? error.message : 'Could not load options',
        disabled: true,
        loadError: true,
      },
    ]);
  }
}

function hasScrollClippingAncestor(element: HTMLElement): boolean {
  let node = element.parentElement;
  while (node && node !== document.body) {
    const { overflow, overflowX, overflowY } = getComputedStyle(node);
    if (
      [overflow, overflowX, overflowY].some((value) =>
        /auto|scroll|hidden|clip/.test(value),
      )
    ) {
      return true;
    }
    node = node.parentElement;
  }
  return false;
}

function resolveDropdownParent(
  element: HTMLSelectElement,
): 'body' | HTMLElement | null {
  const dialog = element.closest('dialog');
  if (dialog instanceof HTMLElement) return dialog;
  if (hasScrollClippingAncestor(element)) return 'body';
  return null;
}

function enableAnchoredDropdownPosition(
  picker: TomSelect,
  parent: HTMLElement,
) {
  const position = () => {
    if (!picker.isOpen) return;
    const controlRect = picker.control.getBoundingClientRect();
    const parentRect = parent.getBoundingClientRect();
    Object.assign(picker.dropdown.style, {
      position: 'absolute',
      width: `${controlRect.width}px`,
      top: `${controlRect.bottom - parentRect.top + parent.scrollTop}px`,
      left: `${controlRect.left - parentRect.left + parent.scrollLeft}px`,
      right: 'auto',
      bottom: 'auto',
      marginTop: '0.25rem',
    });
  };

  picker.on('dropdown_open', position);
  const onReposition = () => position();
  window.addEventListener('resize', onReposition);
  parent.addEventListener('scroll', onReposition, true);
  picker.on('destroy', () => {
    window.removeEventListener('resize', onReposition);
    parent.removeEventListener('scroll', onReposition, true);
  });
}

function enableKeyboardPagination(picker: TomSelect) {
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== 'ArrowDown') return;
    queueMicrotask(() => {
      if (
        livePickers.has(picker) &&
        picker.settings.shouldLoadMore.call(picker)
      ) {
        picker.dropdown_content.dispatchEvent(new Event('scroll'));
      }
    });
  };
  picker.control_input.addEventListener('keydown', onKeyDown);
  picker.on('destroy', () => {
    picker.control_input.removeEventListener('keydown', onKeyDown);
  });
}

function createPicker(
  element: HTMLSelectElement,
  props: EntityPickerProps,
): TomSelect {
  const initialValue = selectedValue(props);
  const initialValues = props.multiple
    ? (props.values ?? []).map(String)
    : initialValue
      ? [initialValue]
      : [];
  const dropdownParent = resolveDropdownParent(element);
  const onChange = (raw: string | string[] | number) => {
    if (props.multiple) {
      props.onValuesChange?.(
        (Array.isArray(raw) ? raw : raw ? [raw] : [])
          .map(Number)
          .filter((value) => Number.isInteger(value) && value > 0),
      );
      return;
    }
    const value = Number(raw);
    props.onValueChange?.(
      Number.isInteger(value) && value > 0 ? value : undefined,
    );
  };
  const common = {
    allowEmptyOption: false,
    copyClassesToDropdown: dropdownParent !== null,
    create: false,
    ...(dropdownParent ? { dropdownParent } : {}),
    labelField: 'label',
    valueField: 'value',
    disabledField: 'disabled',
    maxItems: props.multiple ? null : 1,
    items: initialValues,
    options: initialOptions(props),
    placeholder: props.placeholder ?? 'Search and select…',
    refreshThrottle: 0,
    render: {
      item: optionMarkup,
      option: optionMarkup,
      no_results: () => '<div class="no-results">No matching results</div>',
      loading_more: () =>
        '<div class="loading-more-results">Loading more…</div>',
      no_more_results: () =>
        '<div class="no-more-results">End of results</div>',
    },
  };
  const settings = isRemote(props)
    ? remoteSettings(props, onChange)
    : {
        plugins: props.multiple
          ? { remove_button: { title: 'Remove' } }
          : clearButtonPlugin,
        onChange,
      };
  const picker = new TomSelect(element, {
    ...common,
    ...settings,
  } as ConstructorParameters<typeof TomSelect>[1]);
  livePickers.add(picker);
  if (dropdownParent && dropdownParent !== 'body') {
    enableAnchoredDropdownPosition(picker, dropdownParent);
  }
  if (isRemote(props)) {
    enableKeyboardPagination(picker);
    picker.on('type', () => {
      void queryClient.cancelQueries({
        queryKey: ['entity-picker', ...props.queryKey],
      });
    });
  }
  return picker;
}

function NativeEntitySelect({
  props,
  selectRef,
}: {
  props: EntityPickerProps;
  selectRef: RefObject<HTMLSelectElement>;
}) {
  return (
    <select
      aria-describedby={props['aria-describedby']}
      aria-invalid={props['aria-invalid']}
      aria-label={props['aria-label']}
      className={`icn-entity-picker ${props.className ?? ''}`}
      disabled={props.disabled}
      id={props.id}
      name={props.name}
      multiple={props.multiple}
      ref={selectRef}
      required={props.required}
    />
  );
}

export function EntityPicker(props: EntityPickerProps) {
  const selectRef = useRef<HTMLSelectElement>(null);
  const pickerRef = useRef<TomSelect>();
  const scopeKey = isRemote(props)
    ? JSON.stringify([props.multiple, ...props.queryKey])
    : JSON.stringify(['static-options', props.multiple, props.options]);
  const controlled = Object.hasOwn(props, props.multiple ? 'values' : 'value');

  useEffect(() => {
    if (!selectRef.current) return;
    const picker = createPicker(selectRef.current, props);
    pickerRef.current = picker;
    return () => {
      livePickers.delete(picker);
      if (isRemote(props)) {
        void queryClient.cancelQueries({
          queryKey: ['entity-picker', ...props.queryKey],
        });
      }
      picker.destroy();
      pickerRef.current = undefined;
    };
    // Reinitialization is intentional when the relationship scope changes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scopeKey]);

  useEffect(() => {
    const picker = pickerRef.current;
    if (!picker) return;
    if (props.disabled) picker.disable();
    else picker.enable();
  }, [props.disabled]);

  useEffect(() => {
    const picker = pickerRef.current;
    if (!picker || !controlled) return;
    if (props.multiple) {
      for (const option of props.selectedOptions ?? []) {
        const key = String(option.value);
        if (picker.options[key]) picker.updateOption(key, option);
        else picker.addOption(option);
      }
      picker.setValue((props.values ?? []).map(String), true);
      return;
    }
    if (
      props.value &&
      props.selectedOption &&
      props.selectedOption.value === props.value
    ) {
      const key = String(props.value);
      if (picker.options[key]) picker.updateOption(key, props.selectedOption);
      else picker.addOption(props.selectedOption);
    }
    picker.setValue(props.value ? String(props.value) : '', true);
  }, [
    controlled,
    props.multiple,
    props.selectedOption,
    props.selectedOptions,
    props.value,
    props.values,
  ]);

  return <NativeEntitySelect props={props} selectRef={selectRef} />;
}
