# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [examples/with_doc_annotations.proto](#examples-with-doc-annotations-proto)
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
    - [AccountService](#examples-doc-accountservice)

<a name="examples-with-doc-annotations-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## examples/with_doc_annotations.proto

**Package:** `examples.doc`

<a name="examples-doc-createaccountrequest"></a>

### CreateAccountRequest

CreateAccountRequest contains data for creating a new account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | Unique username for the account. |
| email | string | optional | Email address for account verification and notifications. |
| phone | string | optional | Phone number for two-factor authentication. |
| password | string | optional | Password for the account. |
| profile | [Profile](#examples-doc-profile) | optional | Profile information. |

<a name="examples-doc-createaccountresponse"></a>

### CreateAccountResponse

CreateAccountResponse contains the newly created account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The created account. |

<a name="examples-doc-getaccountrequest"></a>

### GetAccountRequest

GetAccountRequest identifies an account to retrieve.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account_id | string | optional | Account identifier. |

<a name="examples-doc-getaccountresponse"></a>

### GetAccountResponse

GetAccountResponse contains the requested account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The requested account. |

<a name="examples-doc-updateaccountrequest"></a>

### UpdateAccountRequest

UpdateAccountRequest contains fields to update.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account_id | string | optional | Account identifier. |
| email | string | optional | New email address (optional). |
| phone | string | optional | New phone number (optional). |
| profile | [Profile](#examples-doc-profile) | optional | Updated profile information. |

<a name="examples-doc-updateaccountresponse"></a>

### UpdateAccountResponse

UpdateAccountResponse contains the updated account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| account | [Account](#examples-doc-account) | optional | The updated account. |

<a name="examples-doc-listaccountsrequest"></a>

### ListAccountsRequest

ListAccountsRequest contains pagination parameters.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_size | int32 | optional | Maximum number of accounts to return (1-100). |
| page_token | string | optional | Pagination token from previous response. |
| status | [Status](#examples-doc-account-status) | optional | Filter by status. |

<a name="examples-doc-listaccountsresponse"></a>

### ListAccountsResponse

ListAccountsResponse contains paginated accounts.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| accounts | [Account](#examples-doc-account) | repeated | List of accounts. |
| next_page_token | string | optional | Token for fetching the next page. |
| total_count | int32 | optional | Total count of matching accounts. |

<a name="examples-doc-account"></a>

### Account

Account represents a user account.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | Unique account identifier. |
| username | string | optional | Account username. |
| email | string | optional | Account email address. |
| phone | string | optional | Account phone number. |
| status | [Status](#examples-doc-account-status) | optional | Current account status. |
| created_at | string | optional | Account creation timestamp. |
| updated_at | string | optional | Last update timestamp. |
| last_login_at | string | optional | Last login timestamp. |
| profile | [Profile](#examples-doc-profile) | optional | Profile information. |

<a name="examples-doc-account-status"></a>

### Status

Account status values.

| Name | Number | Description |
| ---- | ------ | ----------- |
| STATUS_UNSPECIFIED | 0 |  |
| STATUS_PENDING | 1 |  |
| STATUS_ACTIVE | 2 |  |
| STATUS_SUSPENDED | 3 |  |
| STATUS_DELETED | 4 |  |

<a name="examples-doc-profile"></a>

### Profile

Profile contains user profile information.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| display_name | string | optional | Display name. |
| bio | string | optional | Profile bio/description. |
| avatar_url | string | optional | Profile avatar URL. |
| website | string | optional | Personal website. |
| location | string | optional | Location (city, country). |
| date_of_birth | string | optional | Date of birth. |
| social | [SocialLinks](#examples-doc-sociallinks) | optional | Social links. |

<a name="examples-doc-sociallinks"></a>

### SocialLinks

SocialLinks contains social media profile URLs.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| twitter | string | optional | Twitter/X profile URL. |
| linkedin | string | optional | LinkedIn profile URL. |
| github | string | optional | GitHub profile URL. |

<a name="examples-doc-networkconfig"></a>

### NetworkConfig

NetworkConfig demonstrates network-related formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| hostname | string | optional | Server hostname. |
| ipv4_address | string | optional | Server IPv4 address. |
| ipv6_address | string | optional | Server IPv6 address. |
| cidr | string | optional | Network CIDR block. |
| mac_address | string | optional | MAC address of the network interface. |

<a name="examples-doc-paymentinfo"></a>

### PaymentInfo

PaymentInfo demonstrates identifier formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| card_number | string | optional | Credit card number. |
| iban | string | optional | IBAN for bank transfers. |
| bic | string | optional | Bank BIC/SWIFT code. |

<a name="examples-doc-binarydata"></a>

### BinaryData

BinaryData demonstrates encoding formats.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| content_base64 | string | optional | Base64 encoded binary content. |
| hash_hex | string | optional | Hexadecimal encoded hash. |

<a name="examples-doc-article"></a>

### Article

Article demonstrates slug format.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | Article unique identifier. |
| slug | string | optional | URL-friendly slug for the article. |
| title | string | optional | Article title. |
| content | string | optional | Article content. |
| published_at | string | optional | Publication date. |
| read_duration | string | optional | Time to read (e.g., "5m", "300s"). |

<a name="examples-doc-customformatexample"></a>

### CustomFormatExample

CustomFormatExample demonstrates custom format strings.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| sku | string | optional | Internal product SKU with custom format. |
| license_key | string | optional | License key with custom format. |
| tracking_number | string | optional | Tracking number with carrier-specific format. |

<a name="examples-doc-accountservice"></a>

### AccountService

AccountService manages user accounts.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ----------- |
| CreateAccount | [CreateAccountRequest](#examples-doc-createaccountrequest) | [CreateAccountResponse](#examples-doc-createaccountresponse) | CreateAccount registers a new user account. |
| GetAccount | [GetAccountRequest](#examples-doc-getaccountrequest) | [GetAccountResponse](#examples-doc-getaccountresponse) | GetAccount retrieves account details by ID. |
| UpdateAccount | [UpdateAccountRequest](#examples-doc-updateaccountrequest) | [UpdateAccountResponse](#examples-doc-updateaccountresponse) | UpdateAccount modifies account settings. |
| ListAccounts | [ListAccountsRequest](#examples-doc-listaccountsrequest) | [ListAccountsResponse](#examples-doc-listaccountsresponse) | ListAccounts returns a paginated list of accounts. |

