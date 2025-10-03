# Traefik Params to Header Plugin

A Traefik middleware plugin that converts query parameters to request headers.

## Use Cases

- Convert `?token=FOO` to `X-Api-Token: FOO` header
- Convert `?v=0.0.1` to `Api-Version: 0.0.1` header
- Remove sensitive query parameters from URLs after conversion

## Configuration

```yaml
http:
  middlewares:
    params-to-header:
      plugin:
        traefik-params-to-header:
          paramToHeader:
            token: X-Api-Token
            v: Api-Version
          removeParams: true
```

### Options

- **`paramToHeader`** (required): Map of query parameter names to header names
- **`removeParams`** (optional, default: `false`): Remove converted parameters from the URL

## Examples

**Basic conversion:**
```
Request:  GET /api?token=SECRET123
Result:   Header "X-Api-Token: SECRET123" added
```

**Multiple parameters:**
```
Request:  GET /api?token=ABC&v=1.0.0
Result:   Headers "X-Api-Token: ABC" and "Api-Version: 1.0.0" added
```

**With parameter removal:**
```
Request:  GET /api?token=SECRET&other=value (removeParams: true)
Result:   Header "X-Api-Token: SECRET" added, URL becomes /api?other=value
```

## Development

```bash
# Run tests
go test -v

# Run linter
golangci-lint run
```
