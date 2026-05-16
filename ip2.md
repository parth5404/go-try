# Production Fixes Implementation Plan (IP2)

This plan implements the production-readiness improvements discussed in our analysis. It focuses on using Interfaces for Dependency Injection, proper context passing, correct error handling, and resource management.

## User Review Required

Please review the proposed changes below. Once approved, I will apply these modifications to the codebase.

## Proposed Changes

### `cmd/api`

#### [MODIFY] [main.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/cmd/api/main.go)
- Add missing error check for `config.ConnectDb()`.
- Add `defer dbPool.Close()` to ensure proper resource cleanup on shutdown.

---

### `internal/config`

#### [MODIFY] [db.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/config/db.go)
- Remove `log.Printf` inside `ConnectDb` before returning the error. We should just return the error and let the caller (`main.go`) log and handle it.

---

### `internal/repository`

#### [MODIFY] [user_repo.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/repository/user_repo.go)
- Update `SaveUser` to accept `ctx context.Context` as its first parameter.
- Pass `ctx` to `us.DB.Exec` instead of using `context.Background()`.

---

### `internal/service`

#### [MODIFY] [auth.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/service/auth.go)
- Define a `UserRepository` interface that specifies the `SaveUser` method.
- Update the `Auth` struct to depend on the `UserRepository` interface instead of the concrete `*repository.UserRepo` struct.
- Update `SignUp` to accept `ctx context.Context` as its first parameter, and pass it down to `userRepo.SaveUser(ctx, req)`.
- Remove redundant `log.Printf` calls when returning an error from `userRepo.SaveUser(req)` and `jwt.SignedString`. Just return the error.

---

### `internal/handlers`

#### [MODIFY] [auth_handler.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/handlers/auth_handler.go)
- Define an `AuthService` interface that specifies the `SignUp` and `LoginJWT` methods (with their updated signatures).
- Update the `AuthHandler` struct to depend on the `AuthService` interface instead of the concrete `*service.Auth` struct.
- In `SignUp`, extract the request context using `c.Request.Context()` and pass it to `ah.authsvc.SignUp(c.Request.Context(), req)`.

## Verification Plan

### Automated Tests
- Build the Go application (`go build ./...`) to ensure all layers compile correctly with the new interfaces and context passing.

### Manual Verification
- We will test the `/signup` and `/login` endpoints to verify that everything still works properly end-to-end without crashing.
