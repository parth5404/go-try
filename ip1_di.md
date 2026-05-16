# Adding Dependency Injection & Productionizing

This plan outlines how we will refactor the codebase to use Dependency Injection (DI) and improve production readiness. Currently, the application relies on global variables and direct package-level function calls, making it difficult to test and maintain.

## User Review Required

> [!IMPORTANT]  
> **1. Connection Pooling:** I propose switching from `*pgx.Conn` to `*pgxpool.Pool` in `internal/config/db.go`. `pgx.Conn` represents a single connection to the database, which is not suitable for a concurrent web server. `pgxpool` manages a pool of connections automatically.
> 
> **2. Login Verification:** Currently, `LoginJWT` in `internal/service/login.go` generates a token directly from the request data without verifying if the user exists in the database or if the password is correct. Do you want me to implement password hashing (e.g., using `bcrypt`) and actual database verification during this refactor?

## Proposed Changes

We will introduce structs and interfaces for each layer to decouple them.

### `internal/config`

#### [MODIFY] [db.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/config/db.go)
- Remove the global `var DB *pgx.Conn`.
- Refactor `ConnectDb` to return `*pgxpool.Pool` and `error`. 

---

### `internal/repository`

#### [MODIFY] [user_repo.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/repository/user_repo.go)
- Define a `UserRepository` interface with a `SaveUser` method (and optionally a `GetUserByEmail` method if fixing the login logic).
- Create a `userRepository` struct that holds the `*pgxpool.Pool`.
- Implement `NewUserRepository(db *pgxpool.Pool) UserRepository`.

---

### `internal/service`

#### [NEW] [auth_service.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/service/auth_service.go)
- Define an `AuthService` interface with `SignUp` and `LoginJWT` methods.
- Create an `authService` struct that holds a reference to `repository.UserRepository`.
- Implement `NewAuthService(repo repository.UserRepository) AuthService`.

#### [MODIFY] [login.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/service/login.go) & [signup.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/service/signup.go)
- Convert the standalone functions into methods on the `authService` struct.
- (If approved) Add password hashing in SignUp and password verification in Login.

---

### `internal/handlers`

#### [MODIFY] [auth_handler.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/internal/handlers/auth_handler.go)
- Create an `AuthHandler` struct that holds a reference to `service.AuthService`.
- Implement `NewAuthHandler(svc service.AuthService) *AuthHandler`.
- Convert `Login` and `SignUp` functions to be methods on the `AuthHandler` struct.

---

### `cmd/api`

#### [MODIFY] [main.go](file:///home/parth-lahoti/Desktop/GO_Proj/auth-crud-go/cmd/api/main.go)
- Wire dependencies explicitly in `main`:
  ```go
  dbPool, err := config.ConnectDb()
  // ...
  userRepo := repository.NewUserRepository(dbPool)
  authService := service.NewAuthService(userRepo)
  authHandler := handlers.NewAuthHandler(authService)
  
  r.POST("/login", authHandler.Login)
  r.POST("/signup", authHandler.SignUp)
  ```

## Verification Plan

### Automated Tests
- Build the Go application to ensure all layers compile correctly with the new dependency injection flow.

### Manual Verification
- We will test the `/signup` and `/login` endpoints using `curl` or Postman to verify that the application still works end-to-end.
