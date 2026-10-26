---
title: "Custom filters and saved views"
weight: 3
---

# Custom and saved filters

Filters narrow the block list within a scope. They do not grant access, edit blocks, or limit a whole-scope diff/apply.
Use explicit row selection when you want a targeted plan.

## Custom filters in the UI

Open the block filter dialog to choose templates, name criteria, status, validation state, and values of template
fields. Apply the filter to the current list. The list's search, sorting, pagination, and filter state are represented
in its URL, so you can bookmark or share the view with another user who has scope access.

Select a saved-filter tab to reuse a named view, or use the custom view for a temporary filter. The active saved tab
has its own view/edit/delete actions; editing an owner filter requires owner access.

## API filter reference

Use `GET /api/v1/infras/{infra_id}/blocks` with these query parameters. Without `scope` or `scope__in`, the list
covers every scope of the infrastructure.

| Parameter | Meaning |
| --- | --- |
| `scope` | One scope ID. |
| `scope__in` | One of several scope IDs; repeat the parameter. |
| `q` | Case-insensitive text search in block names. |
| `name` | Exact stored name. |
| `name__regex` | PostgreSQL regular expression on the stored name. |
| `block_template` | One template ID. |
| `block_template__in` | One of several template IDs; repeat the parameter. |
| `status` | `new`, `changed`, or `applied`. |
| `values__KEY` | Exact textual match for a top-level stored value; repeat for alternatives. |
| `saved_filter` | ID of a block filter bound to a scope of this infrastructure; limits results to that scope. |
| `sort` | `name`, `created_at`, `updated_at`, or `id`; prefix `-` for descending. |
| `page`, `size` | Positive integers; defaults are page 1 and 50 items. |

For example, this request finds blocks of scope 7 from either template with VLAN 100 or 101:

```text
/api/v1/infras/3/blocks?scope=7&block_template__in=10&block_template__in=11&values__vlan=100&values__vlan=101
```

Repeated value parameters for the same key are alternatives; filters on different keys are combined. Values are
compared as stored JSON text: use `100` for a numeric value, `false` for a boolean, or the numeric ID for a provider
or block reference. This is not a numeric range or nested-object query. Missing/null values do not match.
URL-encode names, regexes, and values as necessary.

## Save and share a view

Save the current filter with a name and ownership setting. Saved filters are scope records shared with users who
can access the scope, not private per-user preferences.

| Ownership | Who can manage it | Weight range |
| --- | --- | --- |
| Owner | Infrastructure owners and superusers. | 0–999 |
| Consumer | Scope consumers, infrastructure owners, and superusers. | 1000–1999 |

A saved filter has type `block`, `bound_to` equal to its scope ID, a name of 1–40 characters, a weight, and a nonempty
`filters` object. For example:

```json
{
  "type": "block",
  "bound_to": 7,
  "name": "Production networks",
  "belongs_to_owner": true,
  "weight": 100,
  "filters": {"block_template__in": [10, 11], "values__environment": "production"}
}
```

Replace the example IDs with your own. Stored criteria are merged into the list query when the filter is selected;
keep the resulting request simple rather than combining conflicting scalar criteria. A nonexistent filter or a
filter belonging to another scope is ignored by the list service. Saving a filter does not validate every possible
criterion against the current form schema; check its resulting view.
