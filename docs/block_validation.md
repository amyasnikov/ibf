## Functional Validation

Infra owners can attach JavaScript validation code to a block template. The code must define:

```javascript
function validate(block, context) {
    if (block.values.size === "large" && context.userContext.env !== "prod") {
        return "large blocks are allowed only in prod"
    }
}
```

`validate` receives:

- `block`: current block data with `id`, `name`, `template`, `scope`, `infra`, and `values`. `template`, `scope`,
  and `infra` are objects with `id` and `name` (e.g. `block.scope.id`).
- `context.userContext`: custom JSON configured on the block template validator.
- `context.client`: a scoped API client for reading existing InfraBuffet entities during validation.

Return nothing, `null`, `false`, or another falsy value when validation passes. Return a string to reject the block with that message.

## `context.client`

Use `context.client.get(path, queryParams)` to read API data:

```javascript
function validate(block, context) {
    const providers = context.client.get(
        `/api/infras/${context.userContext.infra_id}/providers`,
        {name: "aws-prod", page: 1, size: 1}
    )

    if (!providers.ok) {
        return `cannot check provider: ${providers.status}`
    }

    if (providers.data.items.length === 0) {
        return "aws-prod provider is required"
    }

    block.values.provider = providers.data.items[0].id
}
```

The response shape is:

```json
{
    "ok": true,
    "status": 200,
    "data": {}
}
```

`path` must start with `/api/`. The optional `queryParams` argument must be an object. The client is limited to the current infra and scope where relevant, and validation has a small request limit - 20 queries.

`block.name` and `block.values` are mutable, so the changes made in the validator code will be persisted unless they don't comply with Template fields validation.
