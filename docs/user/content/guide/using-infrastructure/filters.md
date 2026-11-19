---
title: "Block filters"
weight: 3
---

# Block filters

Filters help you find the blocks you need in a scope's block list, even when the list is long. Narrow it by name,
template, status, owner management, or a field value, then select the matching rows to plan changes for just those
blocks.

**Saved filters** keep a filter you use often, so you can return to it or share it with your team.

## Open the filter dialog

Open the block filter dialog from the block list of a scope. Set the fields you need and choose **Apply** to update the
list. **Cancel** closes the dialog without changes. **Clear** resets every field and applies the empty filter at once.

| Field | What it matches |
| --- | --- |
| **Search** | Text in block names. Not case-sensitive. |
| **Block templates** | Blocks created from any of the selected templates. Search and pick one or more. |
| **Name** | `is` matches the exact name.{{< br >}}`regex` matches a PostgreSQL regular expression, case-sensitive, such as `^prod-`. |
| **Status** | `Any`, `New`, `Applied`, or `Changed`. See [Working with blocks](../blocks/#status-and-validation). |
| **Owner managed** | `Any`, `Yes`, or `No`. |
| **Block Values** | Blocks whose field values match the rows you add.{{< br >}}See [Filter by block values](#filter-by-block-values). |

Filters that you set in different fields are combined: a block must satisfy all of them. Multiple templates are an
alternative: a block matches if it uses any one of them.

## Filter by block values

Use **Block Values** to match blocks by the value of one of their fields.

1. Choose **Add value**. A new row appears with two inputs.
2. In **Field name**, type the field's key exactly as the block stores it, such as `vlan`. The key is case-sensitive.
   There is no picker, so copy the key from the template definition.
3. In **Field value**, type the value to match, using the rules in the next section.
4. To remove a row, choose its **×** button.

Both inputs are required. Apply and Save do not proceed while a row is incomplete.

### How rows combine

- Rows with different field names must all match. `environment` = `production` and `vlan` = `100` returns blocks
  that satisfy both.
- Rows with the same field name are alternatives. `vlan` = `100` and `vlan` = `101` returns blocks with VLAN 100 or
  101.

### Value types

The form always takes text. InfraBuffet compares that text with the value the block stores, so type each value the way
the block displays it:

| Stored type | Type in **Field value** | Example | Notes |
| --- | --- | --- | --- |
| Text | The text, without quotes | `production` | Exact and case-sensitive. No wildcards or partial matches. |
| Number | The number as stored | `100`, `1.5` | Matches only that exact number. |
| Boolean | `true` or `false` | `false` | Type the word, not a checkbox state. |
| Provider or block reference | The numeric ID of the referenced item | `12` | Use the ID,{{< br >}}not the name shown in the form. |
| List or object | The complete stored value | | Element-level matching is not supported.{{< br >}}Avoid these fields. |

Some conditions cannot **yet** be expressed in this dialog:

- No ranges (`>`, `<`), no "not equal", and no "contains".
- Only top-level fields can be matched, not values nested inside an object.
- A field that is unset or null never matches. You cannot search for blocks where a field is missing.
- You cannot match an empty text value, because the value input is required.

## Save and share a view

Use **Save filter** to keep the current criteria as a named view. The save dialog shows the same fields as the filter
dialog, plus:

| Setting | Meaning |
| --- | --- |
| **Name** | Up to 40 characters. Required. |
| **Ownership** | **Scope consumer** or **Scope owner**.{{< br >}} Filters created by owners are listed first and cannot be deleted by customers. |
| **Order** | Sort position. Owner filters use 0–999, consumer filters use 1000–1999.{{< br >}}Choosing owner sets 0, and choosing consumer sets 1000 by default. |

A saved filter must have a name and at least one criterion or search text.

Saved filters are shared with everyone who can access the scope.

When you select a saved-filter tab, its criteria load into the list. Use the tab's view, edit, or delete actions to
manage it. If you lack edit rights, the dialog opens read-only and is titled **View saved filter**.

