# user-auth

A Go library for JWT-based user authentication and identity propagation across HTTP and gRPC services.

`user-auth` provides reusable components for validating user access tokens, extracting authenticated user identities, and propagating them through internal service communication.

The library is designed to separate user authentication from individual application services.

## Features

- JWT validation using HMAC-SHA256.
- Configurable JWT secret.
- Issuer and expiration claim validation.
- User identity extraction from the JWT `sub` claim.
- HTTP middleware for Bearer token authentication.
- Configurable public HTTP routes.
- User ID propagation through gRPC metadata.
- Context helpers for accessing authenticated user identities.

## Architecture

| Package | Responsibility |
| --- | --- |
| `pkg/infrastructure/verifier` | JWT parsing, validation, and user identity extraction. |
| `pkg/transport/http/middleware` | HTTP authentication middleware and user identity context helpers. |
| `pkg/transport/http/metadata` | Propagation of user IDs from HTTP contexts to gRPC metadata. |
| `pkg/transport/grpc/metadata` | Extraction of user IDs from incoming gRPC metadata. |

## JWT Validation

The `Verifier` validates JWT access tokens using HMAC-SHA256.

The following validation rules are applied:

- Only the HS256 signing algorithm is accepted.
- The token issuer must be `dockloud-auth`.
- An expiration (`exp`) claim is required.
- The token signature and registered claims must be valid.
- The subject (`sub`) claim must contain a user ID.
- The JWT secret must be at least 32 bytes long.

The verifier returns the authenticated user's ID extracted from the `sub` claim.

## Usage

### Creating a Verifier

```go
ver, err := verifier.NewVerifier(jwtSecret)
if err != nil {
    return err
}
```

### HTTP Authentication Middleware

Wrap an HTTP handler with the authentication middleware:

```go
authMiddleware := middleware.UserAuthMiddleware(
    ver,
    "/api/v1/auth/register",
    "/api/v1/auth/login",
)

handler := authMiddleware(nextHandler)
```

Requests to public routes bypass authentication. Other requests must include a valid Bearer token:

```http
Authorization: Bearer <access_token>
```

After successful authentication, the user's ID is stored in the request context.

Retrieve it using:

```go
uid, ok := middleware.UIDFromContext(r.Context())
if !ok {
    // User identity is not available.
}
```

### Propagating User Identity Through gRPC

The library provides a helper for transferring the authenticated user's ID from an HTTP request context into outgoing gRPC metadata.

```go
md := metadata.MetadataWithUID(ctx, r)
```

On the receiving gRPC service, retrieve the user ID from incoming metadata:

```go
uid, ok := grpcmetadata.GetUIDFromMetadata(ctx)
if !ok {
    // User ID is not available.
}
```

The metadata key used for propagation is `x-user-id`.

## Requirements

- Go 1.27 or later.
- `github.com/golang-jwt/jwt/v5`
- `google.golang.org/grpc`

## Testing

Run the test suite:

```bash
go test ./...
```
