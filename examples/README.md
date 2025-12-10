# Examples

This directory contains example protobuf files demonstrating all features supported by `protoc-gen-easydoc`.

## Petstore API

The `petstore.proto` file is a comprehensive example showcasing:

### Services

| Service | Description | HTTP/REST |
|---------|-------------|-----------|
| `PetService` | Pet management (CRUD, search, streaming) | ✅ grpc-gateway |
| `StoreService` | Inventory and orders | ✅ grpc-gateway |
| `UserService` | Authentication and user profiles | ❌ gRPC only |

### Features Demonstrated

#### 1. HTTP/REST Annotations (grpc-gateway)

- `GET`, `POST`, `PUT`, `PATCH`, `DELETE` methods
- Path parameters: `/v1/pets/{pet_id}`
- Query parameters for filtering
- Request body mapping: `body: "pet"`, `body: "*"`
- Response body mapping: `response_body: "users"`
- Additional bindings (multiple HTTP methods for one RPC)
- Custom methods: `/v1/pets:search`, `/v1/orders/{order_id}:cancel`

#### 2. Field Types

- **Scalars:** `string`, `int32`, `int64`, `float`, `double`, `bool`, `bytes`
- **Messages:** nested and referenced
- **Enums:** top-level and nested
- **Maps:** `map<string, string>`, `map<string, int32>`
- **Repeated:** arrays of scalars, messages, enums
- **Oneofs:** mutually exclusive fields
- **Well-known types:** `Timestamp`, `Duration`, `FieldMask`, `Struct`, `Empty`, `BoolValue`

#### 3. Validation Rules (protoc-gen-validate)

- String: `min_len`, `max_len`, `pattern`, `email`, `uuid`, `uri`, `const`, `in`
- Numbers: `gte`, `lte`, `gt`, `lt`
- Bytes: `min_len`, `max_len`
- Enums: `defined_only`, `not_in`
- Repeated: `min_items`, `max_items`, `unique`
- Maps: `max_pairs`, key/value constraints
- Messages: `required`
- Timestamps: `gt_now`, `lt_now`

#### 4. Field Behaviors (google.api.field_behavior)

- `REQUIRED` — field must be provided
- `OUTPUT_ONLY` — field is read-only (set by server)

#### 5. Streaming RPCs

- **Server streaming:** `WatchPets` — real-time pet updates
- **Client streaming:** `BatchCreatePets` — bulk creation
- **Bidirectional:** `SyncPets` — offline sync protocol

#### 6. Documentation

- Service-level markdown documentation
- Method-level descriptions with examples
- Field-level documentation
- Code blocks in comments
- Links and tables in markdown
- Deprecation notices

#### 7. Deprecation

- Deprecated methods: `GetPetStatistics`
- Deprecated fields: `Pet.store_id`
- Deprecated enum values: with migration notes

#### 8. Reserved Fields

- Reserved field numbers: `reserved 50 to 100;`
- Reserved field names: `reserved "internal_notes", "cost_price";`
- Reserved enum values

#### 9. Nested Types

- Nested messages: `Pet.BiologicalInfo`, `Pet.BiologicalInfo.Age`
- Nested enums: `Pet.Category`, `Pet.Status`, `Order.Status`
- Deeply nested: `User.Preferences.NotificationSettings`

## Generating Documentation

### Prerequisites

```bash
# Install the plugin
go install github.com/easyp-tech/protoc-gen-easydoc/cmd/protoc-gen-easydoc@latest

# Ensure dependencies are available
# - google/api/annotations.proto (grpc-gateway)
# - google/api/field_behavior.proto
# - google/protobuf/*.proto (well-known types)
# - validate/validate.proto (protoc-gen-validate)
```

### Generate HTML Documentation

```bash
protoc \
  --easydoc_out=. \
  --easydoc_opt=formats=html \
  -I . \
  -I /path/to/googleapis \
  -I /path/to/protoc-gen-validate \
  examples/petstore.proto
```

### Generate JSON Documentation

```bash
protoc \
  --easydoc_out=. \
  --easydoc_opt=formats=json \
  -I . \
  -I /path/to/googleapis \
  -I /path/to/protoc-gen-validate \
  examples/petstore.proto
```

### Generate Markdown Documentation

```bash
protoc \
  --easydoc_out=. \
  --easydoc_opt=formats=md \
  -I . \
  -I /path/to/googleapis \
  -I /path/to/protoc-gen-validate \
  examples/petstore.proto
```

### Using easyp

If you're using [easyp](https://github.com/easyp-tech/easyp), add to your `easyp.yaml`:

```yaml
generate:
  plugins:
    - name: easydoc
      out: docs
      opts:
        formats: "html"
```

Then run:

```bash
easyp generate
```

## Output

The generator produces three files for each input `.proto` file:

| File | Description |
|------|-------------|
| `petstore.html` | Interactive HTML documentation with search, tabs, and examples |
| `petstore.json` | Machine-readable JSON for integrations and tooling |
| `petstore.md` | Markdown documentation for GitHub/GitLab wikis |

## Customization

The HTML output includes:

- **Protocol tabs:** Switch between gRPC and HTTP views
- **Example toggle:** Show/hide request/response examples
- **Search:** Full-text search across services, methods, and messages
- **Copy buttons:** Copy examples to clipboard
- **Syntax highlighting:** JSON examples with color coding
- **Navigation:** Collapsible sidebar with scroll spy
- **Responsive:** Works on desktop and mobile