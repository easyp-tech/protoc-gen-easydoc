# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [doc/v1/doc.proto](#doc-v1-doc-proto)
  - **Messages**
    - [FieldOptions](#doc-v1-fieldoptions)
  - **Enums**
    - [Format](#doc-v1-format)

<a name="doc-v1-doc-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## doc/v1/doc.proto

**Package:** `doc.v1`

<a name="doc-v1-fieldoptions"></a>

### FieldOptions

Field documentation options.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| required | bool | optional | Mark field as required. |
| output_only | bool | optional | Mark field as output-only (set by server, read-only for clients). |
| immutable | bool | optional | Mark field as immutable (can only be set on create). |
| example | string | optional | Example value (overrides auto-generated). |
| min | double | optional | Numeric constraints (for int32, int64, float, double, etc.). |
| max | double | optional |  |
| min_length | int32 | optional | Length constraints (for string, bytes, repeated fields). |
| max_length | int32 | optional |  |
| pattern | string | optional | Regex pattern (for string fields). |


**oneof `format_spec`** — *only one of the following can be set:*

| Field | Type | Description |
| ----- | ---- | ----------- |
| format | [Format](#doc-v1-format) | Well-known format with IDE autocompletion. |
| custom_format | string | Custom format string for non-standard formats. |

<details>
<summary>JSON Example</summary>

```json
{
  "example": "string",
  "format": "Format_VALUE",
  "immutable": true,
  "max": 0,
  "maxLength": 0,
  "min": 0,
  "minLength": 0,
  "outputOnly": true,
  "pattern": "string",
  "required": true
}
```

</details>

<a name="doc-v1-format"></a>

### Format

Well-known field formats.
Provide IDE autocompletion and meaningful example generation.

| Name | Number | Description |
| ---- | ------ | ----------- |
| `FORMAT_UNSPECIFIED` | 0 |  |
| `FORMAT_UUID` | 1 | String formats |
| `FORMAT_EMAIL` | 2 |  |
| `FORMAT_URI` | 3 |  |
| `FORMAT_HOSTNAME` | 4 |  |
| `FORMAT_SLUG` | 5 |  |
| `FORMAT_DATE` | 10 | Date/Time formats |
| `FORMAT_DATE_TIME` | 11 |  |
| `FORMAT_TIME` | 12 |  |
| `FORMAT_DURATION` | 13 |  |
| `FORMAT_IPV4` | 20 | Network formats |
| `FORMAT_IPV6` | 21 |  |
| `FORMAT_MAC` | 22 |  |
| `FORMAT_CIDR` | 23 |  |
| `FORMAT_PHONE` | 30 | Identifiers |
| `FORMAT_CREDIT_CARD` | 31 |  |
| `FORMAT_IBAN` | 32 |  |
| `FORMAT_BIC` | 33 |  |
| `FORMAT_BYTE` | 40 | Encoding |
| `FORMAT_HEX` | 41 |  |

