# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [examples/petstore.proto](#examples-petstore-proto)
    - [Pet](#petstore-v1-pet)
        - [BiologicalInfo](#petstore-v1-pet-biologicalinfo)
            - [Age](#petstore-v1-pet-biologicalinfo-age)
            - [Vaccination](#petstore-v1-pet-biologicalinfo-vaccination)
            - [Sex](#petstore-v1-pet-biologicalinfo-sex)
        - [Category](#petstore-v1-pet-category)
        - [Status](#petstore-v1-pet-status)
    - [Money](#petstore-v1-money)
    - [PetEvent](#petstore-v1-petevent)
        - [EventType](#petstore-v1-petevent-eventtype)
    - [GetPetRequest](#petstore-v1-getpetrequest)
    - [GetPetResponse](#petstore-v1-getpetresponse)
    - [ListPetsRequest](#petstore-v1-listpetsrequest)
        - [SortOrder](#petstore-v1-listpetsrequest-sortorder)
    - [ListPetsResponse](#petstore-v1-listpetsresponse)
    - [SearchPetsRequest](#petstore-v1-searchpetsrequest)
    - [SearchPetsResponse](#petstore-v1-searchpetsresponse)
        - [SearchResult](#petstore-v1-searchpetsresponse-searchresult)
    - [CreatePetRequest](#petstore-v1-createpetrequest)
    - [CreatePetResponse](#petstore-v1-createpetresponse)
    - [UpdatePetRequest](#petstore-v1-updatepetrequest)
    - [UpdatePetResponse](#petstore-v1-updatepetresponse)
    - [DeletePetRequest](#petstore-v1-deletepetrequest)
    - [UploadPetImageRequest](#petstore-v1-uploadpetimagerequest)
    - [UploadPetImageResponse](#petstore-v1-uploadpetimageresponse)
    - [WatchPetsRequest](#petstore-v1-watchpetsrequest)
    - [BatchCreatePetsResponse](#petstore-v1-batchcreatepetsresponse)
    - [PetSyncRequest](#petstore-v1-petsyncrequest)
        - [PetChange](#petstore-v1-petsyncrequest-petchange)
        - [SyncAck](#petstore-v1-petsyncrequest-syncack)
        - [ChangeType](#petstore-v1-petsyncrequest-changetype)
    - [PetSyncResponse](#petstore-v1-petsyncresponse)
        - [ChangeConfirmation](#petstore-v1-petsyncresponse-changeconfirmation)
        - [ServerChange](#petstore-v1-petsyncresponse-serverchange)
        - [SyncConflict](#petstore-v1-petsyncresponse-syncconflict)
            - [ResolutionStrategy](#petstore-v1-petsyncresponse-syncconflict-resolutionstrategy)
    - [GetPetStatisticsRequest](#petstore-v1-getpetstatisticsrequest)
    - [GetPetStatisticsResponse](#petstore-v1-getpetstatisticsresponse)
    - [Order](#petstore-v1-order)
        - [Status](#petstore-v1-order-status)
    - [Address](#petstore-v1-address)
    - [GetInventoryRequest](#petstore-v1-getinventoryrequest)
    - [GetInventoryResponse](#petstore-v1-getinventoryresponse)
    - [PlaceOrderRequest](#petstore-v1-placeorderrequest)
    - [PlaceOrderResponse](#petstore-v1-placeorderresponse)
    - [GetOrderRequest](#petstore-v1-getorderrequest)
    - [GetOrderResponse](#petstore-v1-getorderresponse)
    - [CancelOrderRequest](#petstore-v1-cancelorderrequest)
    - [ListOrdersRequest](#petstore-v1-listordersrequest)
    - [ListOrdersResponse](#petstore-v1-listordersresponse)
    - [User](#petstore-v1-user)
        - [Preferences](#petstore-v1-user-preferences)
            - [NotificationSettings](#petstore-v1-user-preferences-notificationsettings)
        - [Status](#petstore-v1-user-status)
    - [CreateUserRequest](#petstore-v1-createuserrequest)
    - [CreateUserResponse](#petstore-v1-createuserresponse)
    - [GetUserRequest](#petstore-v1-getuserrequest)
    - [GetUserResponse](#petstore-v1-getuserresponse)
    - [UpdateUserRequest](#petstore-v1-updateuserrequest)
    - [UpdateUserResponse](#petstore-v1-updateuserresponse)
    - [DeleteUserRequest](#petstore-v1-deleteuserrequest)
    - [LoginRequest](#petstore-v1-loginrequest)
    - [LoginResponse](#petstore-v1-loginresponse)
    - [LogoutRequest](#petstore-v1-logoutrequest)
    - [RefreshTokenRequest](#petstore-v1-refreshtokenrequest)
    - [RefreshTokenResponse](#petstore-v1-refreshtokenresponse)
    - [ListUserFavoritesRequest](#petstore-v1-listuserfavoritesrequest)
    - [ListUserFavoritesResponse](#petstore-v1-listuserfavoritesresponse)
    - [AddFavoriteRequest](#petstore-v1-addfavoriterequest)
    - [RemoveFavoriteRequest](#petstore-v1-removefavoriterequest)
    - [PetService](#petstore-v1-petservice)
    - [StoreService](#petstore-v1-storeservice)
    - [UserService](#petstore-v1-userservice)

<a name="examples-petstore-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## examples/petstore.proto

**Package:** `petstore.v1`

<a name="petstore-v1-pet"></a>

### Pet

Pet represents a pet available in the store.

## Example

```json
{
"id": "550e8400-e29b-41d4-a716-446655440000",
"name": "Max",
"category": "CATEGORY_DOG",
"status": "STATUS_AVAILABLE",
"price": {
"amount": "299.99",
"currency": "USD"
},
"tags": ["friendly", "trained", "vaccinated"]
}
```

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | `OUTPUT_ONLY` Unique identifier for the pet (UUID v4). *Constraints: must be a valid UUID* |
| name | string | optional | `REQUIRED` Display name of the pet.  Must be unique within the category. *Constraints: min length: 1; max length: 100; pattern: ^[a-zA-Z][a-zA-Z0-9 ._-]*$* |
| category | [Category](#petstore-v1-pet-category) | optional | `REQUIRED` Category classifying the type of pet. *Constraints: must be a defined enum value; must not be one of: [0]* |
| status | [Status](#petstore-v1-pet-status) | optional | `OUTPUT_ONLY` Current availability status. *Constraints: must be a defined enum value* |
| tags | string | repeated | Searchable tags for filtering.  Examples: `"friendly"`, `"vaccinated"`, `"trained"` *Constraints: max items: 20; items must be unique* |
| image_urls | string | repeated | URLs of pet images. *Constraints: max items: 10* |
| price | [Money](#petstore-v1-money) | optional | `REQUIRED` Sale price. |
| description | string | optional | Detailed description supporting **Markdown** formatting. *Constraints: max length: 5000* |
| bio | [BiologicalInfo](#petstore-v1-pet-biologicalinfo) | optional | Biological details about the pet. |
| attributes | map<string, string> | — | Additional custom attributes.  Use for store-specific metadata that doesn't fit standard fields. *Constraints: max pairs: 50* |
| metadata | Struct | optional | Extended metadata as structured data.  Allows arbitrary JSON-like structures for advanced use cases. |
| created_at | Timestamp | optional | `OUTPUT_ONLY` When the pet was added to the store. |
| updated_at | Timestamp | optional | `OUTPUT_ONLY` When the pet record was last modified. |
| store_id | string | optional | **Deprecated.** Store location identifier.  **Deprecated:** Use `locations` field instead for multi-location support. *Constraints: must be a valid UUID* |
| location_ids | string | repeated | Store locations where this pet is available. *Constraints: max items: 10* |
| avg_stay_duration | Duration | optional | Average time the pet spends in the store before adoption. |
| is_featured | BoolValue | optional | Whether this pet is featured on the homepage. |

**oneof `contact_preference`** — *only one of the following can be set:*

| Field | Type | Description |
| ----- | ---- | ----------- |
| ┃ contact_email | string | Email for inquiries. *Constraints: must be a valid email* |
| ┃ contact_phone | string | Phone number for inquiries. *Constraints: pattern: ^\+[1-9]\d{1,14}$* |
| ┃ contact_url | string | Contact form URL. *Constraints: must be a valid URI* |

> ⚠️ **Reserved:** 50 to 100, `internal_notes`, `cost_price`, `supplier_id`

<a name="petstore-v1-pet-category"></a>

### Category

Category of pet.

Used for organizing pets in the catalog and search filtering.

| Name | Number | Description |
| ---- | ------ | ----------- |
| CATEGORY_UNSPECIFIED | 0 | Unspecified category — invalid for new pets. |
| CATEGORY_DOG | 1 | Dog — Canis lupus familiaris |
| CATEGORY_CAT | 2 | Cat — Felis catus |
| CATEGORY_BIRD | 3 | Bird — various species |
| CATEGORY_FISH | 4 | Fish — aquatic pets |
| CATEGORY_REPTILE | 5 | Reptile — snakes, lizards, turtles |
| CATEGORY_SMALL_ANIMAL | 6 | Small animal — hamsters, rabbits, guinea pigs |
| CATEGORY_EXOTIC | 7 | Exotic — unusual pets requiring special care |

> ⚠️ **Reserved:** 50 to 99, `CATEGORY_INSECT`

<a name="petstore-v1-pet-status"></a>

### Status

Availability status of a pet.

| Name | Number | Description |
| ---- | ------ | ----------- |
| STATUS_UNSPECIFIED | 0 | Unspecified status. |
| STATUS_AVAILABLE | 1 | Available for purchase/adoption. |
| STATUS_PENDING | 2 | Reserved by a customer, pending payment. |
| STATUS_SOLD | 3 | Sold to a customer. |
| STATUS_UNAVAILABLE | 4 | Not available (medical hold, etc.). |

> ⚠️ **Reserved:** 10 to 19, `STATUS_RESERVED`

<a name="petstore-v1-pet-biologicalinfo"></a>

### BiologicalInfo

Biological information about the pet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| breed | string | optional | Breed or species name.  Examples: "Golden Retriever", "Persian", "Cockatiel" *Constraints: max length: 100* |
| age | [Age](#petstore-v1-pet-biologicalinfo-age) | optional | Age of the pet. |
| sex | [Sex](#petstore-v1-pet-biologicalinfo-sex) | optional | Sex of the pet. *Constraints: must be a defined enum value* |
| weight_kg | double | optional | Weight in kilograms. *Constraints: must be ≤ 1000; must be ≥ 0* |
| color | string | optional | Color or coloring pattern. *Constraints: max length: 100* |
| is_neutered | bool | optional | Whether the pet is spayed/neutered. |
| vaccinations | [Vaccination](#petstore-v1-pet-biologicalinfo-vaccination) | repeated | Vaccination records. *Constraints: max items: 50* |
| health_notes | string | repeated | Health conditions or special needs. *Constraints: max items: 20* |

<a name="petstore-v1-pet-biologicalinfo-sex"></a>

### Sex

Biological sex.

| Name | Number | Description |
| ---- | ------ | ----------- |
| SEX_UNSPECIFIED | 0 |  |
| SEX_MALE | 1 |  |
| SEX_FEMALE | 2 |  |

<a name="petstore-v1-pet-biologicalinfo-age"></a>

### Age

Age representation.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| years | int32 | optional | Years component. *Constraints: must be ≤ 100; must be ≥ 0* |
| months | int32 | optional | Months component (0-11). *Constraints: must be < 12; must be ≥ 0* |

<a name="petstore-v1-pet-biologicalinfo-vaccination"></a>

### Vaccination

Vaccination record.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| name | string | optional | Name of the vaccine. *Constraints: min length: 1; max length: 100* |
| date | Timestamp | optional | Date administered. |
| expires_at | Timestamp | optional | Expiration date (if applicable). |
| veterinarian | string | optional | Veterinarian who administered. *Constraints: max length: 200* |

<a name="petstore-v1-money"></a>

### Money

Money represents a monetary value.

Following Google's Money type pattern for precision.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| amount | string | optional | `REQUIRED` Amount in decimal string format.  Use string to avoid floating-point precision issues. Examples: "10.00", "299.99", "1000" *Constraints: pattern: ^\d+(\.\d{1,2})?$* |
| currency | string | optional | `REQUIRED` ISO 4217 currency code.  Examples: "USD", "EUR", "GBP" *Constraints: length must be 3; pattern: ^[A-Z]{3}$* |

<a name="petstore-v1-petevent"></a>

### PetEvent

PetEvent represents a real-time update about a pet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| type | [EventType](#petstore-v1-petevent-eventtype) | optional | Type of event. |
| pet | [Pet](#petstore-v1-pet) | optional | The pet that was affected. |
| timestamp | Timestamp | optional | When the event occurred. |
| actor_id | string | optional | User who triggered the event (if applicable). |

<a name="petstore-v1-petevent-eventtype"></a>

### EventType

Type of pet event.

| Name | Number | Description |
| ---- | ------ | ----------- |
| EVENT_TYPE_UNSPECIFIED | 0 |  |
| EVENT_TYPE_CREATED | 1 | Pet was added to the store. |
| EVENT_TYPE_UPDATED | 2 | Pet details were updated. |
| EVENT_TYPE_DELETED | 3 | Pet was removed from the store. |
| EVENT_TYPE_STATUS_CHANGED | 4 | Pet status changed. |
| EVENT_TYPE_PRICE_CHANGED | 5 | Pet price changed. |

<a name="petstore-v1-getpetrequest"></a>

### GetPetRequest

Request message for GetPet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet to retrieve. *Constraints: must be a valid UUID* |
| field_mask | FieldMask | optional | Fields to include in the response.  If not specified, all fields are returned. Use this to reduce response size for bandwidth optimization.  Examples: `"name,status,price"`, `"bio.breed,bio.age"` |

<a name="petstore-v1-getpetresponse"></a>

### GetPetResponse

Response message for GetPet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet | [Pet](#petstore-v1-pet) | optional | The requested pet. |

<a name="petstore-v1-listpetsrequest"></a>

### ListPetsRequest

Request message for ListPets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_size | int32 | optional | Maximum number of pets to return.  Default: 20, Maximum: 100 *Constraints: must be ≤ 100; must be ≥ 0* |
| page_token | string | optional | Pagination token from previous response. *Constraints: max length: 1024* |
| statuses | [Status](#petstore-v1-pet-status) | repeated | Filter by status. *Constraints: max items: 5* |
| categories | [Category](#petstore-v1-pet-category) | repeated | Filter by category. *Constraints: max items: 10* |
| tags | string | repeated | Filter by tags (AND logic — pet must have all specified tags). *Constraints: max items: 10* |
| min_price | [Money](#petstore-v1-money) | optional | Minimum price filter. |
| max_price | [Money](#petstore-v1-money) | optional | Maximum price filter. |
| sort_order | [SortOrder](#petstore-v1-listpetsrequest-sortorder) | optional | Sort order for results. |
| location_id | string | optional | Filter by store location. *Constraints: must be a valid UUID* |

> ⚠️ **Reserved:** 20 to 30, `include_sold`

<a name="petstore-v1-listpetsrequest-sortorder"></a>

### SortOrder

Sort order options.

| Name | Number | Description |
| ---- | ------ | ----------- |
| SORT_ORDER_UNSPECIFIED | 0 | Default sorting (by relevance/created_at desc). |
| SORT_ORDER_NAME_ASC | 1 | Sort by name A-Z. |
| SORT_ORDER_NAME_DESC | 2 | Sort by name Z-A. |
| SORT_ORDER_PRICE_ASC | 3 | Sort by price low to high. |
| SORT_ORDER_PRICE_DESC | 4 | Sort by price high to low. |
| SORT_ORDER_CREATED_DESC | 5 | Sort by newest first. |
| SORT_ORDER_CREATED_ASC | 6 | Sort by oldest first. |

<a name="petstore-v1-listpetsresponse"></a>

### ListPetsResponse

Response message for ListPets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pets | [Pet](#petstore-v1-pet) | repeated | List of pets matching the criteria. |
| next_page_token | string | optional | Token for the next page.  Empty if this is the last page. |
| total_count | int32 | optional | Total count of matching pets (across all pages). |

<a name="petstore-v1-searchpetsrequest"></a>

### SearchPetsRequest

Request message for SearchPets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| query | string | optional | `REQUIRED` Search query string.  Supports full-text search with advanced syntax: - Exact phrase: `"golden retriever"` - Boolean: `dog OR cat` - Field search: `name:max` - Exclusion: `-sold` *Constraints: min length: 1; max length: 500* |
| page_size | int32 | optional | Maximum results to return. *Constraints: must be ≤ 100; must be ≥ 0* |
| page_token | string | optional | Pagination token. *Constraints: max length: 1024* |
| fuzzy | bool | optional | Enable fuzzy matching for typo tolerance. |
| highlight | bool | optional | Highlight matching terms in results. |

<a name="petstore-v1-searchpetsresponse"></a>

### SearchPetsResponse

Response message for SearchPets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| results | [SearchResult](#petstore-v1-searchpetsresponse-searchresult) | repeated | Search results with relevance scoring. |
| next_page_token | string | optional | Token for next page. |
| total_count | int32 | optional | Total matching results. |
| took | Duration | optional | Search took this long. |

<a name="petstore-v1-searchpetsresponse-searchresult"></a>

### SearchResult

Single search result.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet | [Pet](#petstore-v1-pet) | optional | The matching pet. |
| score | float | optional | Relevance score (0.0 - 1.0). |
| highlights | map<string, string> | — | Highlighted snippets (if requested). |

<a name="petstore-v1-createpetrequest"></a>

### CreatePetRequest

Request message for CreatePet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet | [Pet](#petstore-v1-pet) | optional | `REQUIRED` **Required.** Pet to create.  The `id`, `status`, `created_at`, and `updated_at` fields are ignored. |
| idempotency_key | string | optional | Idempotency key to prevent duplicate creation.  If provided, subsequent requests with the same key will return the existing pet instead of creating a duplicate. *Constraints: must be a valid UUID* |

<a name="petstore-v1-createpetresponse"></a>

### CreatePetResponse

Response message for CreatePet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet | [Pet](#petstore-v1-pet) | optional | The created pet with server-generated fields populated. |

<a name="petstore-v1-updatepetrequest"></a>

### UpdatePetRequest

Request message for UpdatePet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet to update. *Constraints: must be a valid UUID* |
| pet | [Pet](#petstore-v1-pet) | optional | `REQUIRED` **Required.** Updated pet data. |
| update_mask | FieldMask | optional | Fields to update.  If not specified, all provided fields are updated. For partial updates, specify only the fields to change. |

<a name="petstore-v1-updatepetresponse"></a>

### UpdatePetResponse

Response message for UpdatePet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet | [Pet](#petstore-v1-pet) | optional | The updated pet. |

<a name="petstore-v1-deletepetrequest"></a>

### DeletePetRequest

Request message for DeletePet.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet to delete. *Constraints: must be a valid UUID* |
| force | bool | optional | Force deletion even if pet has pending orders.  Default: false — deletion fails if there are pending orders. |

<a name="petstore-v1-uploadpetimagerequest"></a>

### UploadPetImageRequest

Request message for UploadPetImage.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet. *Constraints: must be a valid UUID* |
| image_data | bytes | optional | `REQUIRED` Image data as bytes. *Constraints: min length: 1 bytes; max length: 10485760 bytes* |
| content_type | string | optional | `REQUIRED` MIME type of the image.  Supported: `image/jpeg`, `image/png`, `image/webp` *Constraints: must be one of: image/jpeg, image/png, image/webp* |
| alt_text | string | optional | Alt text for accessibility. *Constraints: max length: 500* |
| set_as_primary | bool | optional | Set as primary image. |

<a name="petstore-v1-uploadpetimageresponse"></a>

### UploadPetImageResponse

Response message for UploadPetImage.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| image_url | string | optional | URL of the uploaded image. |
| thumbnail_url | string | optional | Generated thumbnail URL. |

<a name="petstore-v1-watchpetsrequest"></a>

### WatchPetsRequest

Request message for WatchPets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| categories | [Category](#petstore-v1-pet-category) | repeated | Filter events by pet category. |
| event_types | [EventType](#petstore-v1-petevent-eventtype) | repeated | Filter events by type. |
| pet_ids | string | repeated | Only receive events for specific pets. *Constraints: max items: 100* |
| resume_from | Timestamp | optional | Resume from a specific point in the stream.  Use the `timestamp` from the last received event to resume. |

<a name="petstore-v1-batchcreatepetsresponse"></a>

### BatchCreatePetsResponse

Response message for BatchCreatePets.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pets | [Pet](#petstore-v1-pet) | repeated | Created pets. |
| success_count | int32 | optional | Number of pets successfully created. |
| errors | map<int32, string> | — | Errors for pets that failed (keyed by stream index). |

<a name="petstore-v1-petsyncrequest"></a>

### PetSyncRequest

Request message for bidirectional pet sync.

**oneof `operation`** — *only one of the following can be set:*

| Field | Type | Description |
| ----- | ---- | ----------- |
| ┃ local_change | [PetChange](#petstore-v1-petsyncrequest-petchange) | Send local changes to server. |
| ┃ ack | [SyncAck](#petstore-v1-petsyncrequest-syncack) | Acknowledge receipt of server change. |

<a name="petstore-v1-petsyncrequest-changetype"></a>

### ChangeType

Type of sync change.

| Name | Number | Description |
| ---- | ------ | ----------- |
| CHANGE_TYPE_UNSPECIFIED | 0 |  |
| CHANGE_TYPE_CREATE | 1 |  |
| CHANGE_TYPE_UPDATE | 2 |  |
| CHANGE_TYPE_DELETE | 3 |  |

<a name="petstore-v1-petsyncrequest-petchange"></a>

### PetChange

Local change to sync.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| local_id | string | optional | Local ID (client-generated). |
| pet | [Pet](#petstore-v1-pet) | optional | The pet data. |
| type | [ChangeType](#petstore-v1-petsyncrequest-changetype) | optional | Type of change. |
| client_timestamp | Timestamp | optional | Client timestamp of the change. |

<a name="petstore-v1-petsyncrequest-syncack"></a>

### SyncAck

Acknowledgment of received server change.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| change_id | string | optional | Server change ID being acknowledged. |

<a name="petstore-v1-petsyncresponse"></a>

### PetSyncResponse

Response message for bidirectional pet sync.

**oneof `response`** — *only one of the following can be set:*

| Field | Type | Description |
| ----- | ---- | ----------- |
| ┃ confirmation | [ChangeConfirmation](#petstore-v1-petsyncresponse-changeconfirmation) | Confirmation of client change. |
| ┃ server_change | [ServerChange](#petstore-v1-petsyncresponse-serverchange) | Server-side change to apply locally. |
| ┃ conflict | [SyncConflict](#petstore-v1-petsyncresponse-syncconflict) | Conflict requiring resolution. |

<a name="petstore-v1-petsyncresponse-changeconfirmation"></a>

### ChangeConfirmation

Confirmation that a client change was applied.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| local_id | string | optional | Local ID from the request. |
| server_id | string | optional | Server-assigned ID (for creates). |
| server_timestamp | Timestamp | optional | Server timestamp of the change. |

<a name="petstore-v1-petsyncresponse-serverchange"></a>

### ServerChange

Server change to apply locally.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| change_id | string | optional | Unique ID for this change (for ack). |
| pet | [Pet](#petstore-v1-pet) | optional | The pet data. |
| type | [ChangeType](#petstore-v1-petsyncrequest-changetype) | optional | Type of change. |
| timestamp | Timestamp | optional | Server timestamp. |

<a name="petstore-v1-petsyncresponse-syncconflict"></a>

### SyncConflict

Conflict between client and server changes.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| local_id | string | optional | Local ID of the conflicting change. |
| client_version | [Pet](#petstore-v1-pet) | optional | Client's version. |
| server_version | [Pet](#petstore-v1-pet) | optional | Server's version. |
| suggested_resolution | [ResolutionStrategy](#petstore-v1-petsyncresponse-syncconflict-resolutionstrategy) | optional | Suggested resolution. |

<a name="petstore-v1-petsyncresponse-syncconflict-resolutionstrategy"></a>

### ResolutionStrategy

Conflict resolution strategy.

| Name | Number | Description |
| ---- | ------ | ----------- |
| RESOLUTION_STRATEGY_UNSPECIFIED | 0 |  |
| RESOLUTION_STRATEGY_CLIENT_WINS | 1 | Accept client version. |
| RESOLUTION_STRATEGY_SERVER_WINS | 2 | Accept server version. |
| RESOLUTION_STRATEGY_MERGE | 3 | Merge non-conflicting fields. |

<a name="petstore-v1-getpetstatisticsrequest"></a>

### GetPetStatisticsRequest

Request message for GetPetStatistics (deprecated).

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| start_time | Timestamp | optional | Time range for statistics. |
| end_time | Timestamp | optional |  |

<a name="petstore-v1-getpetstatisticsresponse"></a>

### GetPetStatisticsResponse

**Deprecated.** This message is deprecated.

Response message for GetPetStatistics (deprecated).

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| total_pets | int32 | optional | Total number of pets. |
| by_category | map<string, int32> | — | Pets by category. |
| by_status | map<string, int32> | — | Pets by status. |
| average_price | [Money](#petstore-v1-money) | optional | Average price. |

<a name="petstore-v1-order"></a>

### Order

Order represents a customer order.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | `OUTPUT_ONLY` Unique order identifier. *Constraints: must be a valid UUID* |
| pet_id | string | optional | `REQUIRED` ID of the pet being ordered. *Constraints: must be a valid UUID* |
| quantity | int32 | optional | `REQUIRED` Quantity ordered. *Constraints: must be ≤ 10; must be ≥ 1* |
| ship_date | Timestamp | optional | Requested ship date. *Constraints: must be in the future* |
| status | [Status](#petstore-v1-order-status) | optional | `OUTPUT_ONLY` Current order status. |
| created_at | Timestamp | optional | `OUTPUT_ONLY` When the order was placed. |
| total | [Money](#petstore-v1-money) | optional | `OUTPUT_ONLY` Total order amount. |
| shipping_address | [Address](#petstore-v1-address) | optional | `REQUIRED` Shipping address. |
| complete | bool | optional | `OUTPUT_ONLY` Order completion (successfully delivered or cancelled). |

<a name="petstore-v1-order-status"></a>

### Status

Order status enumeration.

| Name | Number | Description |
| ---- | ------ | ----------- |
| STATUS_UNSPECIFIED | 0 |  |
| STATUS_PLACED | 1 | Order placed, awaiting approval. |
| STATUS_APPROVED | 2 | Order approved, preparing for shipment. |
| STATUS_SHIPPED | 3 | Order shipped. |
| STATUS_DELIVERED | 4 | Order delivered. |
| STATUS_CANCELLED | 5 | Order cancelled. |

<a name="petstore-v1-address"></a>

### Address

Address represents a postal address.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| line1 | string | optional | `REQUIRED` Street address line 1. *Constraints: min length: 1; max length: 200* |
| line2 | string | optional | Street address line 2 (apartment, suite, etc.). *Constraints: max length: 200* |
| city | string | optional | `REQUIRED` City name. *Constraints: min length: 1; max length: 100* |
| state | string | optional | State or province. *Constraints: max length: 100* |
| postal_code | string | optional | `REQUIRED` Postal/ZIP code. *Constraints: min length: 1; max length: 20* |
| country | string | optional | `REQUIRED` ISO 3166-1 alpha-2 country code. *Constraints: length must be 2; pattern: ^[A-Z]{2}$* |

<a name="petstore-v1-getinventoryrequest"></a>

### GetInventoryRequest

Request message for GetInventory.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| location_id | string | optional | Filter by store location. *Constraints: must be a valid UUID* |

<a name="petstore-v1-getinventoryresponse"></a>

### GetInventoryResponse

Response message for GetInventory.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| inventory | map<string, int32> | — | Inventory counts by status.  Keys are status names (e.g., "available", "pending", "sold"). |
| updated_at | Timestamp | optional | Last updated timestamp. |

<a name="petstore-v1-placeorderrequest"></a>

### PlaceOrderRequest

Request message for PlaceOrder.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order | [Order](#petstore-v1-order) | optional | `REQUIRED` **Required.** Order to place. |

<a name="petstore-v1-placeorderresponse"></a>

### PlaceOrderResponse

Response message for PlaceOrder.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order | [Order](#petstore-v1-order) | optional | The placed order with server-generated fields. |
| estimated_delivery | Timestamp | optional | Estimated delivery date. |

<a name="petstore-v1-getorderrequest"></a>

### GetOrderRequest

Request message for GetOrder.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order_id | string | optional | `REQUIRED` ID of the order to retrieve. *Constraints: must be a valid UUID* |

<a name="petstore-v1-getorderresponse"></a>

### GetOrderResponse

Response message for GetOrder.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order | [Order](#petstore-v1-order) | optional | The requested order. |
| pet | [Pet](#petstore-v1-pet) | optional | Related pet information. |

<a name="petstore-v1-cancelorderrequest"></a>

### CancelOrderRequest

Request message for CancelOrder.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order_id | string | optional | `REQUIRED` ID of the order to cancel. *Constraints: must be a valid UUID* |
| reason | string | optional | Reason for cancellation. *Constraints: max length: 500* |

<a name="petstore-v1-listordersrequest"></a>

### ListOrdersRequest

Request message for ListOrders.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_size | int32 | optional | Maximum orders to return. *Constraints: must be ≤ 100; must be ≥ 0* |
| page_token | string | optional | Pagination token. *Constraints: max length: 1024* |
| statuses | [Status](#petstore-v1-order-status) | repeated | Filter by status. |

<a name="petstore-v1-listordersresponse"></a>

### ListOrdersResponse

Response message for ListOrders.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| orders | [Order](#petstore-v1-order) | repeated | List of orders. |
| next_page_token | string | optional | Token for next page. |
| total_count | int32 | optional | Total order count. |

<a name="petstore-v1-user"></a>

### User

User represents a registered user.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | string | optional | `OUTPUT_ONLY` Unique user identifier. *Constraints: must be a valid UUID* |
| username | string | optional | `REQUIRED` Unique username. *Constraints: min length: 3; max length: 50; pattern: ^[a-z][a-z0-9_-]*$* |
| email | string | optional | `REQUIRED` Email address. *Constraints: must be a valid email* |
| first_name | string | optional | First name. *Constraints: max length: 100* |
| last_name | string | optional | Last name. *Constraints: max length: 100* |
| phone | string | optional | Phone number (E.164 format). *Constraints: pattern: ^\+[1-9]\d{1,14}$* |
| status | [Status](#petstore-v1-user-status) | optional | `OUTPUT_ONLY` Account status. |
| created_at | Timestamp | optional | `OUTPUT_ONLY` When the user registered. |
| preferences | [Preferences](#petstore-v1-user-preferences) | optional | User preferences. |

<a name="petstore-v1-user-status"></a>

### Status

User account status.

| Name | Number | Description |
| ---- | ------ | ----------- |
| STATUS_UNSPECIFIED | 0 |  |
| STATUS_ACTIVE | 1 | Account is active. |
| STATUS_SUSPENDED | 2 | Account is suspended. |
| STATUS_DEACTIVATED | 3 | Account is deactivated. |

<a name="petstore-v1-user-preferences"></a>

### Preferences

User preferences.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| language | string | optional | Preferred language (ISO 639-1). *Constraints: length must be 2; pattern: ^[a-z]{2}$* |
| currency | string | optional | Preferred currency (ISO 4217). *Constraints: length must be 3; pattern: ^[A-Z]{3}$* |
| notifications | [NotificationSettings](#petstore-v1-user-preferences-notificationsettings) | optional | Email notification settings. |

<a name="petstore-v1-user-preferences-notificationsettings"></a>

### NotificationSettings

Notification settings.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| order_updates | bool | optional | Receive order updates. |
| promotions | bool | optional | Receive promotional emails. |
| newsletter | bool | optional | Receive newsletter. |

<a name="petstore-v1-createuserrequest"></a>

### CreateUserRequest

Request message for CreateUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| user | [User](#petstore-v1-user) | optional | `REQUIRED` **Required.** User data. |
| password | string | optional | `REQUIRED` Password for the new account.  Requirements: - Minimum 8 characters - At least one uppercase letter - At least one lowercase letter - At least one digit - At least one special character (!@#$%^&*) *Constraints: min length: 8; max length: 128; pattern: ^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[!@#$%^&*]).+$* |

<a name="petstore-v1-createuserresponse"></a>

### CreateUserResponse

Response message for CreateUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| user | [User](#petstore-v1-user) | optional | The created user. |

<a name="petstore-v1-getuserrequest"></a>

### GetUserRequest

Request message for GetUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | `REQUIRED` Username to look up. *Constraints: min length: 3; max length: 50* |

<a name="petstore-v1-getuserresponse"></a>

### GetUserResponse

Response message for GetUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| user | [User](#petstore-v1-user) | optional | The requested user. |

<a name="petstore-v1-updateuserrequest"></a>

### UpdateUserRequest

Request message for UpdateUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | `REQUIRED` Username of the user to update. *Constraints: min length: 3; max length: 50* |
| user | [User](#petstore-v1-user) | optional | **Required.** Updated user data. |
| update_mask | FieldMask | optional | Fields to update. |

<a name="petstore-v1-updateuserresponse"></a>

### UpdateUserResponse

Response message for UpdateUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| user | [User](#petstore-v1-user) | optional | The updated user. |

<a name="petstore-v1-deleteuserrequest"></a>

### DeleteUserRequest

Request message for DeleteUser.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | `REQUIRED` Username of the user to delete. *Constraints: min length: 3; max length: 50* |
| confirmation | string | optional | `REQUIRED` Confirmation phrase to prevent accidental deletion.  Must be exactly: "DELETE MY ACCOUNT" *Constraints: must be 'DELETE MY ACCOUNT'* |

<a name="petstore-v1-loginrequest"></a>

### LoginRequest

Request message for Login.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | string | optional | `REQUIRED` Username or email. *Constraints: min length: 3; max length: 255* |
| password | string | optional | `REQUIRED` Account password. *Constraints: min length: 8; max length: 128* |
| remember_me | bool | optional | Request a long-lived session (remember me). |

<a name="petstore-v1-loginresponse"></a>

### LoginResponse

Response message for Login.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| access_token | string | optional | JWT access token.  Include in requests as: `Authorization: Bearer <access_token>` |
| refresh_token | string | optional | Refresh token for obtaining new access tokens. |
| expires_at | Timestamp | optional | When the access token expires. |
| token_type | string | optional | Token type (always "Bearer"). |
| user | [User](#petstore-v1-user) | optional | Authenticated user information. |

<a name="petstore-v1-logoutrequest"></a>

### LogoutRequest

Request message for Logout.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| refresh_token | string | optional | Refresh token to invalidate. *Constraints: min length: 1* |

<a name="petstore-v1-refreshtokenrequest"></a>

### RefreshTokenRequest

Request message for RefreshToken.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| refresh_token | string | optional | `REQUIRED` Refresh token to exchange. *Constraints: min length: 1* |

<a name="petstore-v1-refreshtokenresponse"></a>

### RefreshTokenResponse

Response message for RefreshToken.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| access_token | string | optional | New access token. |
| refresh_token | string | optional | New refresh token (refresh tokens are rotated). |
| expires_at | Timestamp | optional | When the new access token expires. |

<a name="petstore-v1-listuserfavoritesrequest"></a>

### ListUserFavoritesRequest

Request message for ListUserFavorites.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_size | int32 | optional | Maximum favorites to return. *Constraints: must be ≤ 100; must be ≥ 0* |
| page_token | string | optional | Pagination token. *Constraints: max length: 1024* |

<a name="petstore-v1-listuserfavoritesresponse"></a>

### ListUserFavoritesResponse

Response message for ListUserFavorites.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pets | [Pet](#petstore-v1-pet) | repeated | List of favorite pets. |
| next_page_token | string | optional | Token for next page. |
| total_count | int32 | optional | Total favorites count. |

<a name="petstore-v1-addfavoriterequest"></a>

### AddFavoriteRequest

Request message for AddFavorite.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet to favorite. *Constraints: must be a valid UUID* |

<a name="petstore-v1-removefavoriterequest"></a>

### RemoveFavoriteRequest

Request message for RemoveFavorite.

| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| pet_id | string | optional | `REQUIRED` ID of the pet to unfavorite. *Constraints: must be a valid UUID* |

<a name="petstore-v1-petservice"></a>

### PetService

PetService manages pets in the store.

This service provides full CRUD operations for pet management,
including search, filtering, and real-time updates via streaming.

## Quick Start

1. List available pets: `GET /v1/pets?status=AVAILABLE`
2. Get pet details: `GET /v1/pets/{pet_id}`
3. Add a new pet: `POST /v1/pets`

## Permissions

| Operation | Required Role |
|-----------|---------------|
| List/Get  | `user`        |
| Create    | `admin`       |
| Update    | `admin`       |
| Delete    | `admin`       |

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ----------- |
| GetPet | [GetPetRequest](#petstore-v1-getpetrequest) | [GetPetResponse](#petstore-v1-getpetresponse) | GetPet retrieves a pet by its unique identifier.  Returns `NOT_FOUND` if the pet does not exist.  ## Example  ```bash curl -X GET "https://api.petstore.com/v1/pets/550e8400-e29b-41d4-a716-446655440000" ``` |
| ListPets | [ListPetsRequest](#petstore-v1-listpetsrequest) | [ListPetsResponse](#petstore-v1-listpetsresponse) | ListPets returns a paginated list of pets with optional filtering.  Results can be filtered by: - `status` — pet availability status - `category` — pet category (dog, cat, etc.) - `tags` — associated tags  ## Pagination  Use `page_token` from the response to fetch the next page. The `page_size` parameter controls how many results are returned (max 100). |
| SearchPets | [SearchPetsRequest](#petstore-v1-searchpetsrequest) | [SearchPetsResponse](#petstore-v1-searchpetsresponse) | SearchPets performs a full-text search across pet names and descriptions.  Supports advanced query syntax: - `"golden retriever"` — exact phrase match - `dog OR cat` — boolean OR - `name:max` — field-specific search |
| CreatePet | [CreatePetRequest](#petstore-v1-createpetrequest) | [CreatePetResponse](#petstore-v1-createpetresponse) | CreatePet adds a new pet to the store.  The pet will be assigned a unique ID and initial status of `PENDING`.  ## Request Body  ```json { "pet": { "name": "Max", "category": "CATEGORY_DOG", "tags": ["friendly", "trained"] } } ```  ## Errors  - `INVALID_ARGUMENT` — validation failed - `ALREADY_EXISTS` — pet with same name in category exists |
| UpdatePet | [UpdatePetRequest](#petstore-v1-updatepetrequest) | [UpdatePetResponse](#petstore-v1-updatepetresponse) | UpdatePet modifies an existing pet.  Supports both full replacement (PUT) and partial updates (PATCH). Use `update_mask` to specify which fields to update.  ## Partial Update Example  To update only the status: ```json { "pet": { "status": "SOLD" }, "update_mask": "status" } ``` |
| DeletePet | [DeletePetRequest](#petstore-v1-deletepetrequest) | Empty | DeletePet removes a pet from the store.  This is a **soft delete** — the pet is marked as deleted but can be restored within 30 days by contacting support.  Returns `NOT_FOUND` if the pet does not exist. |
| UploadPetImage | [UploadPetImageRequest](#petstore-v1-uploadpetimagerequest) | [UploadPetImageResponse](#petstore-v1-uploadpetimageresponse) | UploadPetImage uploads an image for a pet.  Supported formats: JPEG, PNG, WebP (max 10MB).  ## cURL Example  ```bash curl -X POST "https://api.petstore.com/v1/pets/{pet_id}/images" \ -H "Content-Type: multipart/form-data" \ -F "file=@photo.jpg" ``` |
| WatchPets | [WatchPetsRequest](#petstore-v1-watchpetsrequest) | stream [PetEvent](#petstore-v1-petevent) | WatchPets streams real-time pet updates.  Use this to receive notifications when pets are: - Added to the store - Updated (status change, price change, etc.) - Removed from the store  The stream will remain open until the client disconnects.  ## WebSocket  For HTTP clients, connect via WebSocket: ``` wss://api.petstore.com/v1/pets:watch ``` |
| BatchCreatePets | stream [CreatePetRequest](#petstore-v1-createpetrequest) | [BatchCreatePetsResponse](#petstore-v1-batchcreatepetsresponse) | BatchCreatePets creates multiple pets in a single request.  This is more efficient than multiple CreatePet calls. Maximum 100 pets per batch.  **Note:** This is an all-or-nothing operation. If any pet fails validation, the entire batch is rejected. |
| SyncPets | stream [PetSyncRequest](#petstore-v1-petsyncrequest) | stream [PetSyncResponse](#petstore-v1-petsyncresponse) | SyncPets performs bidirectional synchronization of pet data.  Used for offline-first clients to sync local changes with the server. The client sends local changes, server responds with conflicts and server-side changes. |
| GetPetStatistics | [GetPetStatisticsRequest](#petstore-v1-getpetstatisticsrequest) | [GetPetStatisticsResponse](#petstore-v1-getpetstatisticsresponse) | **Deprecated.** GetPetStatistics retrieves aggregated statistics about pets.  **Deprecated:** Use `AnalyticsService.GetPetMetrics` instead. This method will be removed in API version 2.0. |

<a name="petstore-v1-storeservice"></a>

### StoreService

StoreService handles store inventory and orders.

## Order Lifecycle

```
PLACED → APPROVED → SHIPPED → DELIVERED
↓
CANCELLED
```

Orders can only be cancelled before shipping.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ----------- |
| GetInventory | [GetInventoryRequest](#petstore-v1-getinventoryrequest) | [GetInventoryResponse](#petstore-v1-getinventoryresponse) | GetInventory returns current inventory levels grouped by status.  No authentication required for this endpoint. |
| PlaceOrder | [PlaceOrderRequest](#petstore-v1-placeorderrequest) | [PlaceOrderResponse](#petstore-v1-placeorderresponse) | PlaceOrder creates a new order for a pet.  ## Order Constraints  - Pet must have status `AVAILABLE` - Quantity must be at least 1 - Ship date must be in the future |
| GetOrder | [GetOrderRequest](#petstore-v1-getorderrequest) | [GetOrderResponse](#petstore-v1-getorderresponse) | GetOrder retrieves an order by ID.  Users can only access their own orders unless they have `admin` role. |
| CancelOrder | [CancelOrderRequest](#petstore-v1-cancelorderrequest) | Empty | CancelOrder cancels a pending order.  Returns `FAILED_PRECONDITION` if the order has already been shipped. |
| ListOrders | [ListOrdersRequest](#petstore-v1-listordersrequest) | [ListOrdersResponse](#petstore-v1-listordersresponse) | ListOrders returns the authenticated user's orders. |

<a name="petstore-v1-userservice"></a>

### UserService

UserService manages user accounts and authentication.

This service is **gRPC-only** and does not expose HTTP/REST endpoints.
Use the gRPC client libraries to interact with this service.

## gRPCurl Example

```bash
grpcurl -d '{"username": "john", "password": "secret"}' \
api.petstore.com:443 petstore.v1.UserService/Login
```

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ----------- |
| CreateUser | [CreateUserRequest](#petstore-v1-createuserrequest) | [CreateUserResponse](#petstore-v1-createuserresponse) | CreateUser registers a new user account.  ## Password Requirements  - Minimum 8 characters - At least one uppercase letter - At least one lowercase letter - At least one digit - At least one special character |
| GetUser | [GetUserRequest](#petstore-v1-getuserrequest) | [GetUserResponse](#petstore-v1-getuserresponse) | GetUser retrieves user information by username. |
| UpdateUser | [UpdateUserRequest](#petstore-v1-updateuserrequest) | [UpdateUserResponse](#petstore-v1-updateuserresponse) | UpdateUser modifies user account details.  Users can only update their own account unless they have `admin` role. |
| DeleteUser | [DeleteUserRequest](#petstore-v1-deleteuserrequest) | Empty | DeleteUser removes a user account.  **Warning:** This action is irreversible. All associated data (orders, favorites, etc.) will be permanently deleted. |
| Login | [LoginRequest](#petstore-v1-loginrequest) | [LoginResponse](#petstore-v1-loginresponse) | Login authenticates a user and returns access tokens.  ## Token Lifetime  - Access token: 15 minutes - Refresh token: 7 days  Use the refresh token to obtain new access tokens without re-authenticating. |
| Logout | [LogoutRequest](#petstore-v1-logoutrequest) | Empty | Logout invalidates the current session. |
| RefreshToken | [RefreshTokenRequest](#petstore-v1-refreshtokenrequest) | [RefreshTokenResponse](#petstore-v1-refreshtokenresponse) | RefreshToken exchanges a refresh token for new access tokens. |
| ListUserFavorites | [ListUserFavoritesRequest](#petstore-v1-listuserfavoritesrequest) | [ListUserFavoritesResponse](#petstore-v1-listuserfavoritesresponse) | ListUserFavorites returns the user's favorite pets. |
| AddFavorite | [AddFavoriteRequest](#petstore-v1-addfavoriterequest) | Empty | AddFavorite adds a pet to the user's favorites. |
| RemoveFavorite | [RemoveFavoriteRequest](#petstore-v1-removefavoriterequest) | Empty | RemoveFavorite removes a pet from the user's favorites. |

