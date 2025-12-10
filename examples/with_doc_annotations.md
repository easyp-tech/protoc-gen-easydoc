# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [examples/with_doc_annotations.proto](#examples-with-doc-annotations-proto)
  - **Services**
    - [AccountService](#examples-doc-accountservice)
  - **Messages**
    - [CreateAccountRequest](#examples-doc-createaccountrequest)
    - [CreateAccountResponse](#examples-doc-createaccountresponse)
    - [GetAccountRequest](#examples-doc-getaccountrequest)
    - [GetAccountResponse](#examples-doc-getaccountresponse)
    - [UpdateAccountRequest](#examples-doc-updateaccountrequest)
    - [UpdateAccountResponse](#examples-doc-updateaccountresponse)
    - [ListAccountsRequest](#examples-doc-listaccountsrequest)
    - [ListAccountsResponse](#examples-doc-listaccountsresponse)
    - [Account](#examples-doc-account)
      - [Status](#examples-doc-account-status)
    - [Profile](#examples-doc-profile)
    - [SocialLinks](#examples-doc-sociallinks)
    - [NetworkConfig](#examples-doc-networkconfig)
    - [PaymentInfo](#examples-doc-paymentinfo)
    - [BinaryData](#examples-doc-binarydata)
    - [Article](#examples-doc-article)
    - [CustomFormatExample](#examples-doc-customformatexample)

<a name="examples-with-doc-annotations-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## examples/with_doc_annotations.proto

**Package:** `examples.doc`

<a name="examples-doc-accountservice"></a>

## AccountService

AccountService manages user accounts.

### Methods Overview

| Method | Type | HTTP | Description |
| ------ | ---- | ---- | ----------- |
| [CreateAccount](#examples-doc-accountservice-createaccount) | ➡️ Unary | — | CreateAccount registers a new user account. |
| [GetAccount](#examples-doc-accountservice-getaccount) | ➡️ Unary | — | GetAccount retrieves account details by ID. |
| [UpdateAccount](#examples-doc-accountservice-updateaccount) | ➡️ Unary | — | UpdateAccount modifies account settings. |
| [ListAccounts](#examples-doc-accountservice-listaccounts) | ➡️ Unary | — | ListAccounts returns a paginated list of accounts. |

<a name="examples-doc-accountservice-createaccount"></a>

### CreateAccount

```protobuf
rpc CreateAccount([CreateAccountRequest](#examples-doc-createaccountrequest)) returns ([CreateAccountResponse](#examples-doc-createaccountresponse))
```

CreateAccount registers a new user account.

#### Request Example

```json
{
  "email": "user@example.com",
  "password": "string",
  "phone": "+14155552671",
  "profile": {
    "avatarUrl": "https://example.com/path",
    "bio": "string",
    "dateOfBirth": "1996-04-10",
    "displayName": "string",
    "location": "string",
    "social": {
      "github": "https://example.com/path",
      "linkedin": "https://example.com/path",
      "twitter": "https://example.com/path"
    },
    "website": "https://example.com/path"
  },
  "username": "string"
}
```

#### Response Example

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

---

<a name="examples-doc-accountservice-getaccount"></a>

### GetAccount

```protobuf
rpc GetAccount([GetAccountRequest](#examples-doc-getaccountrequest)) returns ([GetAccountResponse](#examples-doc-getaccountresponse))
```

GetAccount retrieves account details by ID.

#### Request Example

```json
{
  "accountId": "550e8400-e29b-41d4-a716-446655440000"
}
```

#### Response Example

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

---

<a name="examples-doc-accountservice-updateaccount"></a>

### UpdateAccount

```protobuf
rpc UpdateAccount([UpdateAccountRequest](#examples-doc-updateaccountrequest)) returns ([UpdateAccountResponse](#examples-doc-updateaccountresponse))
```

UpdateAccount modifies account settings.

#### Request Example

```json
{
  "accountId": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "phone": "+14155552671",
  "profile": {
    "avatarUrl": "https://example.com/path",
    "bio": "string",
    "dateOfBirth": "1996-04-10",
    "displayName": "string",
    "location": "string",
    "social": {
      "github": "https://example.com/path",
      "linkedin": "https://example.com/path",
      "twitter": "https://example.com/path"
    },
    "website": "https://example.com/path"
  }
}
```

#### Response Example

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

---

<a name="examples-doc-accountservice-listaccounts"></a>

### ListAccounts

```protobuf
rpc ListAccounts([ListAccountsRequest](#examples-doc-listaccountsrequest)) returns ([ListAccountsResponse](#examples-doc-listaccountsresponse))
```

ListAccounts returns a paginated list of accounts.

#### Request Example

```json
{
  "pageSize": 0,
  "pageToken": "string",
  "status": "Status_VALUE"
}
```

#### Response Example

```json
{
  "accounts": [
    {
      "createdAt": "1996-04-10T10:30:00Z",
      "email": "user@example.com",
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "lastLoginAt": "1996-04-10T10:30:00Z",
      "phone": "+14155552671",
      "profile": {
        "avatarUrl": "https://example.com/path",
        "bio": "string",
        "dateOfBirth": "1996-04-10",
        "displayName": "string",
        "location": "string",
        "social": {
          "github": "https://example.com/path",
          "linkedin": "https://example.com/path",
          "twitter": "https://example.com/path"
        },
        "website": "https://example.com/path"
      },
      "status": "Status_VALUE",
      "updatedAt": "1996-04-10T10:30:00Z",
      "username": "string"
    }
  ],
  "nextPageToken": "string",
  "totalCount": 0
}
```

---

<a name="examples-doc-createaccountrequest"></a>

### CreateAccountRequest

CreateAccountRequest contains data for creating a new account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | **Required** Unique username for the account. *min_length: 3, max_length: 32, pattern: `^[a-z][a-z0-9_-]*$`* |
| email | string | optional | **Required** `email` Email address for account verification and notifications. |
| phone | string | optional | `phone` Phone number for two-factor authentication. |
| password | string | optional | **Required** Password for the account. *min_length: 8, max_length: 128* |
| profile | [Profile](#examples-doc-profile) | optional | Profile information. |

<details>
<summary>JSON Example</summary>

```json
{
  "email": "user@example.com",
  "password": "string",
  "phone": "+14155552671",
  "profile": {
    "avatarUrl": "https://example.com/path",
    "bio": "string",
    "dateOfBirth": "1996-04-10",
    "displayName": "string",
    "location": "string",
    "social": {
      "github": "https://example.com/path",
      "linkedin": "https://example.com/path",
      "twitter": "https://example.com/path"
    },
    "website": "https://example.com/path"
  },
  "username": "string"
}
```

</details>

<a name="examples-doc-createaccountresponse"></a>

### CreateAccountResponse

CreateAccountResponse contains the newly created account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The created account. |

<details>
<summary>JSON Example</summary>

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

</details>

<a name="examples-doc-getaccountrequest"></a>

### GetAccountRequest

GetAccountRequest identifies an account to retrieve.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account_id | string | optional | **Required** `uuid` Account identifier. |

<details>
<summary>JSON Example</summary>

```json
{
  "accountId": "550e8400-e29b-41d4-a716-446655440000"
}
```

</details>

<a name="examples-doc-getaccountresponse"></a>

### GetAccountResponse

GetAccountResponse contains the requested account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The requested account. |

<details>
<summary>JSON Example</summary>

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

</details>

<a name="examples-doc-updateaccountrequest"></a>

### UpdateAccountRequest

UpdateAccountRequest contains fields to update.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account_id | string | optional | **Required** `uuid` Account identifier. |
| email | string | optional | `email` New email address (optional). |
| phone | string | optional | `phone` New phone number (optional). |
| profile | [Profile](#examples-doc-profile) | optional | Updated profile information. |

<details>
<summary>JSON Example</summary>

```json
{
  "accountId": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "phone": "+14155552671",
  "profile": {
    "avatarUrl": "https://example.com/path",
    "bio": "string",
    "dateOfBirth": "1996-04-10",
    "displayName": "string",
    "location": "string",
    "social": {
      "github": "https://example.com/path",
      "linkedin": "https://example.com/path",
      "twitter": "https://example.com/path"
    },
    "website": "https://example.com/path"
  }
}
```

</details>

<a name="examples-doc-updateaccountresponse"></a>

### UpdateAccountResponse

UpdateAccountResponse contains the updated account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The updated account. |

<details>
<summary>JSON Example</summary>

```json
{
  "account": {
    "createdAt": "1996-04-10T10:30:00Z",
    "email": "user@example.com",
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "lastLoginAt": "1996-04-10T10:30:00Z",
    "phone": "+14155552671",
    "profile": {
      "avatarUrl": "https://example.com/path",
      "bio": "string",
      "dateOfBirth": "1996-04-10",
      "displayName": "string",
      "location": "string",
      "social": {
        "github": "https://example.com/path",
        "linkedin": "https://example.com/path",
        "twitter": "https://example.com/path"
      },
      "website": "https://example.com/path"
    },
    "status": "Status_VALUE",
    "updatedAt": "1996-04-10T10:30:00Z",
    "username": "string"
  }
}
```

</details>

<a name="examples-doc-listaccountsrequest"></a>

### ListAccountsRequest

ListAccountsRequest contains pagination parameters.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_size | int32 | optional | Maximum number of accounts to return (1-100). *min: 1, max: 100* |
| page_token | string | optional | Pagination token from previous response. *max_length: 1024* |
| status | [Status](#examples-doc-account-status) | optional | Filter by status. |

<details>
<summary>JSON Example</summary>

```json
{
  "pageSize": 0,
  "pageToken": "string",
  "status": "Status_VALUE"
}
```

</details>

<a name="examples-doc-listaccountsresponse"></a>

### ListAccountsResponse

ListAccountsResponse contains paginated accounts.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| accounts | [Account](#examples-doc-account) | repeated | List of accounts. |
| next_page_token | string | optional | Token for fetching the next page. |
| total_count | int32 | optional | `Output Only` Total count of matching accounts. |

<details>
<summary>JSON Example</summary>

```json
{
  "accounts": [
    {
      "createdAt": "1996-04-10T10:30:00Z",
      "email": "user@example.com",
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "lastLoginAt": "1996-04-10T10:30:00Z",
      "phone": "+14155552671",
      "profile": {
        "avatarUrl": "https://example.com/path",
        "bio": "string",
        "dateOfBirth": "1996-04-10",
        "displayName": "string",
        "location": "string",
        "social": {
          "github": "https://example.com/path",
          "linkedin": "https://example.com/path",
          "twitter": "https://example.com/path"
        },
        "website": "https://example.com/path"
      },
      "status": "Status_VALUE",
      "updatedAt": "1996-04-10T10:30:00Z",
      "username": "string"
    }
  ],
  "nextPageToken": "string",
  "totalCount": 0
}
```

</details>

<a name="examples-doc-account"></a>

### Account

Account represents a user account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | `Output Only` `uuid` Unique account identifier. |
| username | string | optional | `Immutable` Account username. *min_length: 3, max_length: 32* |
| email | string | optional | `email` Account email address. |
| phone | string | optional | `phone` Account phone number. |
| status | [Status](#examples-doc-account-status) | optional | `Output Only` Current account status. |
| created_at | string | optional | `Output Only` `date-time` Account creation timestamp. |
| updated_at | string | optional | `Output Only` `date-time` Last update timestamp. |
| last_login_at | string | optional | `Output Only` `date-time` Last login timestamp. |
| profile | [Profile](#examples-doc-profile) | optional | Profile information. |

<details>
<summary>JSON Example</summary>

```json
{
  "createdAt": "1996-04-10T10:30:00Z",
  "email": "user@example.com",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "lastLoginAt": "1996-04-10T10:30:00Z",
  "phone": "+14155552671",
  "profile": {
    "avatarUrl": "https://example.com/path",
    "bio": "string",
    "dateOfBirth": "1996-04-10",
    "displayName": "string",
    "location": "string",
    "social": {
      "github": "https://example.com/path",
      "linkedin": "https://example.com/path",
      "twitter": "https://example.com/path"
    },
    "website": "https://example.com/path"
  },
  "status": "Status_VALUE",
  "updatedAt": "1996-04-10T10:30:00Z",
  "username": "string"
}
```

</details>

<a name="examples-doc-account-status"></a>

### Status

Account status values.

| Name | Number | Description |
| ---- | ------ | ----------- |
| `STATUS_UNSPECIFIED` | 0 |  |
| `STATUS_PENDING` | 1 |  |
| `STATUS_ACTIVE` | 2 |  |
| `STATUS_SUSPENDED` | 3 |  |
| `STATUS_DELETED` | 4 |  |

<a name="examples-doc-profile"></a>

### Profile

Profile contains user profile information.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| display_name | string | optional | Display name. *max_length: 100* |
| bio | string | optional | Profile bio/description. *max_length: 500* |
| avatar_url | string | optional | `uri` Profile avatar URL. |
| website | string | optional | `uri` Personal website. |
| location | string | optional | Location (city, country). *max_length: 100* |
| date_of_birth | string | optional | `date` Date of birth. |
| social | [SocialLinks](#examples-doc-sociallinks) | optional | Social links. |

<details>
<summary>JSON Example</summary>

```json
{
  "avatarUrl": "https://example.com/path",
  "bio": "string",
  "dateOfBirth": "1996-04-10",
  "displayName": "string",
  "location": "string",
  "social": {
    "github": "https://example.com/path",
    "linkedin": "https://example.com/path",
    "twitter": "https://example.com/path"
  },
  "website": "https://example.com/path"
}
```

</details>

<a name="examples-doc-sociallinks"></a>

### SocialLinks

SocialLinks contains social media profile URLs.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| twitter | string | optional | `uri` Twitter/X profile URL. |
| linkedin | string | optional | `uri` LinkedIn profile URL. |
| github | string | optional | `uri` GitHub profile URL. |

<details>
<summary>JSON Example</summary>

```json
{
  "github": "https://example.com/path",
  "linkedin": "https://example.com/path",
  "twitter": "https://example.com/path"
}
```

</details>

<a name="examples-doc-networkconfig"></a>

### NetworkConfig

NetworkConfig demonstrates network-related formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| hostname | string | optional | **Required** `hostname` Server hostname. |
| ipv4_address | string | optional | `ipv4` Server IPv4 address. |
| ipv6_address | string | optional | `ipv6` Server IPv6 address. |
| cidr | string | optional | `cidr` Network CIDR block. |
| mac_address | string | optional | `mac` MAC address of the network interface. |

<details>
<summary>JSON Example</summary>

```json
{
  "cidr": "192.168.1.0/24",
  "hostname": "example.com",
  "ipv4Address": "192.168.1.1",
  "ipv6Address": "2001:db8::1",
  "macAddress": "00:1B:44:11:3A:B7"
}
```

</details>

<a name="examples-doc-paymentinfo"></a>

### PaymentInfo

PaymentInfo demonstrates identifier formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| card_number | string | optional | `credit-card` Credit card number. |
| iban | string | optional | `iban` IBAN for bank transfers. |
| bic | string | optional | `bic` Bank BIC/SWIFT code. |

<details>
<summary>JSON Example</summary>

```json
{
  "bic": "COBADEFFXXX",
  "cardNumber": "4111111111111111",
  "iban": "DE89370400440532013000"
}
```

</details>

<a name="examples-doc-binarydata"></a>

### BinaryData

BinaryData demonstrates encoding formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| content_base64 | string | optional | `byte` Base64 encoded binary content. *max_length: 10485760* |
| hash_hex | string | optional | `hex` Hexadecimal encoded hash. |

<details>
<summary>JSON Example</summary>

```json
{
  "contentBase64": "SGVsbG8gV29ybGQ=",
  "hashHex": "48656c6c6f"
}
```

</details>

<a name="examples-doc-article"></a>

### Article

Article demonstrates slug format.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | `Output Only` `uuid` Article unique identifier. |
| slug | string | optional | **Required** `slug` URL-friendly slug for the article. *min_length: 3, max_length: 100* |
| title | string | optional | **Required** Article title. *max_length: 200* |
| content | string | optional | Article content. |
| published_at | string | optional | `date-time` Publication date. |
| read_duration | string | optional | `duration` Time to read (e.g., "5m", "300s"). |

<details>
<summary>JSON Example</summary>

```json
{
  "content": "string",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "publishedAt": "1996-04-10T10:30:00Z",
  "readDuration": "3600s",
  "slug": "my-example-slug",
  "title": "string"
}
```

</details>

<a name="examples-doc-customformatexample"></a>

### CustomFormatExample

CustomFormatExample demonstrates custom format strings.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| sku | string | optional | **Required** `XX-000-YYY` Internal product SKU with custom format. Example: `AB-123-XYZ` |
| license_key | string | optional | `XXXX-XXXX-XXXX-XXXX` License key with custom format. Example: `A1B2-C3D4-E5F6-G7H8` |
| tracking_number | string | optional | `1Z999AA10123456784` Tracking number with carrier-specific format. |

<details>
<summary>JSON Example</summary>

```json
{
  "licenseKey": "A1B2-C3D4-E5F6-G7H8",
  "sku": "AB-123-XYZ",
  "trackingNumber": "string"
}
```

</details>

