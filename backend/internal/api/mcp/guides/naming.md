# Naming rules

Use the rule for the object you are creating. The examples below use ASCII names.

| Object | Length | Pattern | Examples |
| --- | --- | --- | --- |
| Data source | 2 to 255 | `^[A-Za-z0-9][A-Za-z0-9._-]+$` | `modules-prod`, `config.v2` |
| Block template | 1 to 100 | `^[A-Za-z_][A-Za-z0-9_]*$` | `health_check`, `_network` |
| Scope | 1 to 255 | `^[A-Za-z_][A-Za-z0-9_-]*$` | `health-check`, `_staging` |
| Block | 1 to 100 | `^[A-Za-z_][A-Za-z0-9_-]*$` | `web-01`, `_default` |
| Provider type and provider | 1 to 255 | `^[a-z][a-z0-9-]*$` | `aws`, `aws-west` |

For template form fields, see [form fields](ibf://docs/form-fields). Field names and provider aliases use the
same character rule as block templates.
