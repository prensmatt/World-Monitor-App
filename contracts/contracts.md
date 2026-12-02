# API Contracts

## 1. Overview

This document defines the HTTP API contract between the Go Publisher and the Java microservices of World Monitor.

It describes:
- HTTP status codes
- Successful batch response format
- Error response format
- Retry policy
- Valid and invalid response examples

The goal is to ensure consistent communication between services.

---

## 2. HTTP Status Codes

The following HTTP status codes are proposed for the batch API.

| HTTP Status | Name | Description |
|---|---|---|
| 200 | OK | The batch request was processed. |
| 400 | Bad Request | The request body is malformed or contains invalid JSON. |
| 401 | Unauthorized | The API key is missing or invalid. |
| 403 | Forbidden | The client does not have permission to perform the operation. |
| 409 | Conflict | The request conflicts with existing data or processing rules. |
| 413 | Payload Too Large | The request body exceeds the allowed size. |
| 415 | Unsupported Media Type | The request content type is not supported. |
| 422 | Unprocessable Entity | The request is valid JSON but fails validation. |
| 429 | Too Many Requests | The client has exceeded the request rate limit. |
| 500 | Internal Server Error | An unexpected server-side error occurred. |
| 502 | Bad Gateway | An upstream service returned an invalid response. |
| 503 | Service Unavailable | The service is temporarily unavailable. |
| 504 | Gateway Timeout | An upstream service did not respond in time. |

### 2.1 Partial Success

A batch request may contain multiple items.

If some items are processed successfully while others fail validation, the API should return `200 OK` with individual results for each item.

The response body must clearly identify successful and failed items.

**This behavior requires team confirmation.**

---

## 3. Success Response

### 3.1 Batch Response Structure

A successful batch response should contain:

| Field | Type | Description |
|---|---|---|
| batchId | String | Unique identifier of the batch request. |
| totalCount | Integer | Total number of submitted items. |
| successCount | Integer | Number of successfully processed items. |
| failureCount | Integer | Number of failed items. |
| results | Array | Processing result for each item. |

Each item in the `results` array should contain:

| Field | Type | Description |
|---|---|---|
| eventId | String | Identifier of the submitted event. |
| status | String | Processing result: ACCEPTED or REJECTED. |
| error | Object / null | Error details if the item was rejected. |

### 3.2 Successful Response Example

HTTP Status: `200 OK`

```json
{
  "batchId": "batch-12345",
  "totalCount": 2,
  "successCount": 2,
  "failureCount": 0,
  "results": [
    {
      "eventId": "event-001",
      "status": "ACCEPTED",
      "error": null
    },
    {
      "eventId": "event-002",
      "status": "ACCEPTED",
      "error": null
    }
  ]
}
```

### 3.3 Partial Success Response Example

HTTP Status: `200 OK`

```json
{
  "batchId": "batch-12345",
  "totalCount": 2,
  "successCount": 1,
  "failureCount": 1,
  "results": [
    {
      "eventId": "event-001",
      "status": "ACCEPTED",
      "error": null
    },
    {
      "eventId": "event-002",
      "status": "REJECTED",
      "error": {
        "code": "VALIDATION_ERROR",
        "message": "Magnitude must be a valid number."
      }
    }
  ]
}
```

---

## 4. Error Response — Problem Details

For request-level errors, the API should use the Problem Details format defined by RFC 9457.

The response should use the media type:

`application/problem+json`

### 4.1 Error Fields

| Field | Type | Description |
|---|---|---|
| type | String | URI identifying the problem type. |
| title | String | Short description of the error. |
| status | Integer | HTTP status code. |
| detail | String | Detailed explanation of the error. |
| instance | String | URI identifying the specific request. |
| errorCode | String | Application-specific error code. |

### 4.2 Error Response Example

HTTP Status: `401 Unauthorized`

```json
{
  "type": "https://worldmonitor.app/problems/unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "The API key is missing or invalid.",
  "instance": "/api/v1/disasters/batch",
  "errorCode": "INVALID_API_KEY"
}
```

### 4.3 Validation Error Example

HTTP Status: `422 Unprocessable Entity`

```json
{
  "type": "https://worldmonitor.app/problems/validation-error",
  "title": "Validation Error",
  "status": 422,
  "detail": "The request contains invalid data.",
  "instance": "/api/v1/disasters/batch",
  "errorCode": "VALIDATION_ERROR"
}
```

---

## 5. Retry Policy

The Go Publisher must follow the retry policy below when sending requests to Java microservices.

| HTTP Status | Retry? | Description |
|---|---|---|
| 200 | No | Request processed successfully. |
| 400 | No | Invalid request. Fix the request before retrying. |
| 401 | No | Check or rotate the API key configuration. |
| 403 | No | Permission denied. |
| 409 | No | Resolve the conflict before retrying. |
| 413 | No | Reduce the request payload size. |
| 415 | No | Use a supported content type. |
| 422 | No | Correct the invalid data. |
| 429 | Yes | Retry after the time specified by Retry-After, if present. |
| 500 | Yes | Temporary or unexpected server failure. |
| 502 | Yes | Upstream service failure. |
| 503 | Yes | Service temporarily unavailable. |
| 504 | Yes | Gateway timeout. |

### 5.1 Retry Rules

- Retry only for the statuses marked as retryable.
- Use exponential backoff between retry attempts.
- Add random jitter to avoid simultaneous retry requests.
- Respect the `Retry-After` header when provided.
- Configure a maximum number of retry attempts.
- Do not retry indefinitely.

### 5.2 Important Note

Retrying a batch request must not create duplicate records.

The API should support idempotent processing, or the publisher must use a stable identifier for each event so that repeated submissions can be recognized.

---

## 6. Content Type

All requests and successful responses must use JSON.

Request header:

`Content-Type: application/json`

Response header:

`Content-Type: application/json`

Request-level error responses must use:

`Content-Type: application/problem+json`

---

## 7. Response Examples

### 7.1 Valid Response

HTTP Status: `200 OK`

```json
{
  "batchId": "batch-100",
  "totalCount": 1,
  "successCount": 1,
  "failureCount": 0,
  "results": [
    {
      "eventId": "earthquake-001",
      "status": "ACCEPTED",
      "error": null
    }
  ]
}
```

### 7.2 Invalid Response

HTTP Status: `400 Bad Request`

```json
{
  "type": "https://worldmonitor.app/problems/bad-request",
  "title": "Bad Request",
  "status": 400,
  "detail": "The request body contains malformed JSON.",
  "instance": "/api/v1/disasters/batch",
  "errorCode": "MALFORMED_JSON"
}
```

---

## 8. Open Questions

The following decisions must be confirmed by the team before implementation:

1. Should partial batch success return `200 OK` with individual item results?
2. Should duplicate events be rejected with `409 Conflict` or treated as successful idempotent submissions?
3. What is the maximum batch size?
4. What is the maximum number of retry attempts?
5. What should the retry delay and exponential backoff limits be?
6. Should the API use a dedicated batch endpoint such as `POST /api/v1/disasters/batch`?

