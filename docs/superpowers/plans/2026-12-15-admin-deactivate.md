# Admin deactivate Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An admin created from environment variables can list accounts and set `isactive` on any account except their own.

**Architecture:** `config.Load` accepts all three admin variables or none. Route setup calls `UserService.EnsureAdmin` before serving. `RequireUser` stores the role it already loaded, and `RequireAdmin` reads that role. `GET /admin/user` and `PATCH /admin/user/:id` sit behind both middleware checks. The repository writes only `role` on promote and only `isactive` on a status change.

**Tech Stack:** Go 1.26, Gin, MongoDB Go driver v2, JWT bearer tokens, bcrypt cost 12.

## Global Constraints

- `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `ADMIN_EMAIL` are all empty or all set. A partial set fails startup.
- Compose values are `local-admin`, `local-admin-password`, and `local-admin@localhost`.
- `GET /admin/user` returns `{"users":[...]}` sorted by id. An empty collection is `{"users":[]}`.
- Each account JSON object has `id`, `username`, `email`, `role`, and `isactive`. It has no password field.
- `PATCH /admin/user/:id` accepts only `{"isactive":true}` or `{"isactive":false}`.
- A non-admin receives 403 `{"error":"forbidden"}`.
- An admin targeting their own id receives 403 `{"error":"cannot change your own account"}`.
- An inactive account receives 401 from `RequireUser` before the role is considered.
- `POST /user` still creates a Standard user. The request body cannot choose a role.
- Promoting an existing user does not change password, email, or `isactive`. The configured email is used only when the admin user is created.

## File structure

- `app/config/config.go` reads the three admin variables onto `Config.Admin`.
- `app/apperr/errors.go` adds `ErrForbidden`.
- `app/model/user.go` adds `Account` and `AccountList`. The Mongo `User` document stays the storage type.
- `app/repository/user.go` lists users and updates one field at a time.
- `app/service/user.go` owns bootstrap, listing, and `SetActive`.
- `app/auth/token.go` stores the role from the existing account lookup and adds `RequireAdmin`.
- `app/handler/admin.go` binds the one-field body and writes the public account.
- `app/handler/errors.go` maps `ErrForbidden`.
- `app/routes/routes.go` wires the routes and calls `EnsureAdmin`.
- `main.go` passes `cfg.Admin` into route setup.
- `README.md` and `docker-compose.yml` document the local admin.

---

### Task 1: Admin configuration

**Files:**
- Modify: `app/config/config.go`
- Test: `app/config/config_test.go`

**Interfaces:**
- Consumes: nothing
- Produces: `config.AdminAccount{Username, Password, Email string}` and `Config.Admin`. `Load` returns an error when one or two of the three variables are set.

- [ ] **Step 1: Write the failing test**

Add these tests to `app/config/config_test.go`. Also set the three admin variables to empty in `TestLoadRequiresMongoAndSecret` and `TestLoadDefaultsPort`, so a developer shell cannot change the result.

```go
func TestLoadRejectsPartialAdminConfig(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("JWT_SECRET", "local-dev-jwt-secret-change-me")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "local-admin")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ADMIN_EMAIL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want partial admin configuration rejected")
	}
}

func TestLoadReadsCompleteAdminConfig(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("JWT_SECRET", "local-dev-jwt-secret-change-me")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "local-admin")
	t.Setenv("ADMIN_PASSWORD", "local-admin-password")
	t.Setenv("ADMIN_EMAIL", "local-admin@localhost")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Admin.Username != "local-admin" || cfg.Admin.Password != "local-admin-password" || cfg.Admin.Email != "local-admin@localhost" {
		t.Fatalf("admin = %+v", cfg.Admin)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./app/config/ -count=1 -run 'TestLoadRejectsPartialAdminConfig|TestLoadReadsCompleteAdminConfig'`

Expected: FAIL. `TestLoadRejectsPartialAdminConfig` returns a nil error. `TestLoadReadsCompleteAdminConfig` does not compile because `cfg.Admin` does not exist.

- [ ] **Step 3: Write minimal implementation**

Replace `app/config/config.go` with:

```go
package config

import (
	"fmt"
	"os"
)

// AdminAccount is the optional bootstrap admin. All three fields are set, or all three are empty.
type AdminAccount struct {
	Username string
	Password string
	Email    string
}

// Config is the runtime configuration for the API process.
type Config struct {
	MongoURI  string
	Port      string
	JWTSecret string
	Admin     AdminAccount
}

// Load reads configuration from the environment.
// PORT defaults to 8080. MONGODB_URI and JWT_SECRET are required.
// ADMIN_USERNAME, ADMIN_PASSWORD, and ADMIN_EMAIL must all be set or all be empty.
func Load() (Config, error) {
	cfg := Config{
		MongoURI:  os.Getenv("MONGODB_URI"),
		Port:      os.Getenv("PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Admin: AdminAccount{
			Username: os.Getenv("ADMIN_USERNAME"),
			Password: os.Getenv("ADMIN_PASSWORD"),
			Email:    os.Getenv("ADMIN_EMAIL"),
		},
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.MongoURI == "" {
		return Config{}, fmt.Errorf("MONGODB_URI is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}
	adminFields := 0
	for _, value := range []string{cfg.Admin.Username, cfg.Admin.Password, cfg.Admin.Email} {
		if value != "" {
			adminFields++
		}
	}
	if adminFields != 0 && adminFields != 3 {
		return Config{}, fmt.Errorf("ADMIN_USERNAME, ADMIN_PASSWORD, and ADMIN_EMAIL must all be set or all be empty")
	}
	return cfg, nil
}
```

In the two existing tests, add:

```go
t.Setenv("ADMIN_USERNAME", "")
t.Setenv("ADMIN_PASSWORD", "")
t.Setenv("ADMIN_EMAIL", "")
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./app/config/ -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add app/config/config.go app/config/config_test.go
git commit -m "$(cat <<'EOF'
Reject a partial admin bootstrap configuration.

EOF
)"
```

---

### Task 2: Bootstrap, list, and set active

**Files:**
- Modify: `app/apperr/errors.go`
- Modify: `app/model/user.go`
- Modify: `app/repository/user.go`
- Modify: `app/service/user.go`
- Modify: `app/service/user_test.go`
- Modify: `app/handler/user_test_commons.go`

**Interfaces:**
- Consumes: `config.AdminAccount` is not used in this task. The service takes plain strings.
- Produces:
  - `apperr.ErrForbidden`
  - `model.Account` and `model.AccountList`
  - `IUserRepository.ListUsers(ctx) ([]*model.User, error)`
  - `IUserRepository.SetActive(ctx, userID string, active bool) (*model.User, error)`
  - `IUserRepository.SetRole(ctx, userID string, role model.UserRole) error`
  - `IUserService.EnsureAdmin(ctx, username, password, email string) error`
  - `IUserService.ListAccounts(ctx) ([]model.Account, error)`
  - `IUserService.SetActive(ctx, actorID, targetID string, active bool) (model.Account, error)`

- [ ] **Step 1: Write the failing test**

Replace the `recordingUserRepository` struct fields in `app/service/user_test.go` with the fields below. Keep `CreateUser`, `FindByUsername`, and `FindByID` as they are, and add `ListUsers`, `SetActive`, and `SetRole`.

```go
type recordingUserRepository struct {
	saved       *model.User
	byUsername  *model.User
	byID        *model.User
	users       []*model.User
	insertErr   error
	findErr     error
	updateErr   error
	creates     int
	roleWrites  int
	activeWrite string
	activeValue bool
}

func (r *recordingUserRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.users == nil {
		return []*model.User{}, nil
	}
	return r.users, nil
}

func (r *recordingUserRepository) SetActive(ctx context.Context, userID string, active bool) (*model.User, error) {
	r.activeWrite = userID
	r.activeValue = active
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	if r.byID == nil {
		return nil, apperr.ErrNotFound
	}
	updated := *r.byID
	updated.IsActive = active
	return &updated, nil
}

func (r *recordingUserRepository) SetRole(ctx context.Context, userID string, role model.UserRole) error {
	r.roleWrites++
	if r.updateErr != nil {
		return r.updateErr
	}
	if r.byUsername == nil {
		return apperr.ErrNotFound
	}
	r.byUsername.Role = role
	return nil
}
```

Add the tests below `TestConfirmActive`. Import `encoding/json` in the test file.

```go
func TestEnsureAdminCreatesMissingUser(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "local-admin", "local-admin-password", "local-admin@localhost")
	require.NoError(t, err)
	require.NotNil(t, repo.saved)
	assert.Equal(t, model.Admin, repo.saved.Role)
	assert.Equal(t, "local-admin@localhost", repo.saved.Email)
	assert.True(t, repo.saved.IsActive)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(repo.saved.Password), []byte("local-admin-password")))
}

func TestEnsureAdminPromotesWithoutChangingCredentials(t *testing.T) {
	existing := &model.User{
		ID:       bson.NewObjectID(),
		Username: "ada",
		Email:    "ada@example.com",
		Password: "kept-hash",
		Role:     model.Standard,
		IsActive: false,
	}
	repo := &recordingUserRepository{byUsername: existing}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "ada", "local-admin-password", "other@example.com")
	require.NoError(t, err)
	assert.Zero(t, repo.creates)
	assert.Equal(t, 1, repo.roleWrites)
	assert.Equal(t, model.Admin, existing.Role)
	assert.Equal(t, "kept-hash", existing.Password)
	assert.Equal(t, "ada@example.com", existing.Email)
	assert.False(t, existing.IsActive)
}

func TestEnsureAdminLeavesAnExistingAdminUntouched(t *testing.T) {
	existing := &model.User{Username: "ada", Role: model.Admin, Password: "kept-hash", IsActive: false}
	repo := &recordingUserRepository{byUsername: existing}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "ada", "local-admin-password", "ada@example.com")
	require.NoError(t, err)
	assert.Zero(t, repo.creates)
	assert.Zero(t, repo.roleWrites)
	assert.Equal(t, "kept-hash", existing.Password)
	assert.False(t, existing.IsActive)
}

func TestEnsureAdminReturnsDuplicateEmail(t *testing.T) {
	repo := &recordingUserRepository{insertErr: apperr.ErrConflict}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "local-admin", "local-admin-password", "taken@example.com")
	assert.ErrorIs(t, err, apperr.ErrConflict)
}

func TestListAccountsOmitsPassword(t *testing.T) {
	repo := &recordingUserRepository{users: []*model.User{{
		Username: "ada",
		Email:    "ada@example.com",
		Password: "secret-hash",
		Role:     model.Standard,
		IsActive: true,
	}}}
	svc := NewUserService(repo)

	accounts, err := svc.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	body, err := json.Marshal(accounts)
	require.NoError(t, err)
	assert.NotContains(t, string(body), "password")
	assert.NotContains(t, string(body), "secret-hash")
	assert.Equal(t, "ada", accounts[0].Username)
}

func TestSetActiveUpdatesAnotherUser(t *testing.T) {
	targetID := bson.NewObjectID()
	repo := &recordingUserRepository{byID: &model.User{ID: targetID, Username: "ada", IsActive: true}}
	svc := NewUserService(repo)

	account, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), targetID.Hex(), false)
	require.NoError(t, err)
	assert.Equal(t, targetID.Hex(), repo.activeWrite)
	assert.False(t, repo.activeValue)
	assert.False(t, account.IsActive)
	assert.Equal(t, "ada", account.Username)
}

func TestSetActiveRejectsSelfTarget(t *testing.T) {
	actorID := bson.NewObjectID().Hex()
	repo := &recordingUserRepository{byID: &model.User{IsActive: true}}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), actorID, actorID, false)
	assert.ErrorIs(t, err, apperr.ErrForbidden)
	assert.Empty(t, repo.activeWrite)
}

func TestSetActiveReturnsNotFound(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), bson.NewObjectID().Hex(), true)
	assert.ErrorIs(t, err, apperr.ErrNotFound)
}

func TestSetActiveRejectsABadID(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), "nope", false)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Empty(t, repo.activeWrite)
}
```

Add `"go.mongodb.org/mongo-driver/v2/bson"` to the test imports.

Add stub methods on both handler mocks in `app/handler/user_test_commons.go` so the widened interface still compiles. These stubs are not the behavior under test.

```go
func (mus *MockUserService) EnsureAdmin(ctx context.Context, username, password, email string) error {
	return nil
}

func (mus *MockUserService) ListAccounts(ctx context.Context) ([]model.Account, error) {
	return []model.Account{}, nil
}

func (mus *MockUserService) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	return model.Account{}, nil
}

func (muswe *MockUserServiceWithErrors) EnsureAdmin(ctx context.Context, username, password, email string) error {
	return helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) ListAccounts(ctx context.Context) ([]model.Account, error) {
	return nil, helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	return model.Account{}, helper.ErrorMessageTesting
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./app/service/ -count=1 -run 'TestEnsureAdmin|TestListAccounts|TestSetActive'`

Expected: FAIL to compile. `EnsureAdmin`, `ListAccounts`, and `SetActive` are undefined, and `model.Account` does not exist yet.

- [ ] **Step 3: Write minimal implementation**

Add the sentinel in `app/apperr/errors.go`:

```go
ErrForbidden = errors.New("forbidden")
```

Add the public types at the end of `app/model/user.go`:

```go
// Account is a user as the API returns it. It has no password field.
type Account struct {
	ID       bson.ObjectID `json:"id"`
	Username string        `json:"username"`
	Email    string        `json:"email"`
	Role     UserRole      `json:"role"`
	IsActive bool          `json:"isactive"`
}

// AccountList is the admin user collection.
type AccountList struct {
	Users []Account `json:"users"`
}
```

Add these methods to `IUserRepository` in `app/repository/user.go`:

```go
ListUsers(ctx context.Context) ([]*model.User, error)
SetActive(ctx context.Context, userID string, active bool) (*model.User, error)
SetRole(ctx context.Context, userID string, role model.UserRole) error
```

Implement them on `UserRepository`:

```go
func (ur *UserRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	cursor, err := ur.userCollection.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	users := []*model.User{}
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (ur *UserRepository) SetActive(ctx context.Context, userID string, active bool) (*model.User, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	var user model.User
	err = ur.userCollection.FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "isactive", Value: active}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepository) SetRole(ctx context.Context, userID string, role model.UserRole) error {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	result, err := ur.userCollection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "role", Value: role}}}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
```

Add the service methods to `IUserService` and `user.go`. Import `log/slog`.

```go
EnsureAdmin(ctx context.Context, username, password, email string) error
ListAccounts(ctx context.Context) ([]model.Account, error)
SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error)
```

```go
func (us *UserService) EnsureAdmin(ctx context.Context, username, password, email string) error {
	candidate := model.User{Username: username, Password: password, Email: email}
	if err := validateNewUser(candidate); err != nil {
		return err
	}

	existing, err := us.UserRepository.FindByUsername(ctx, username)
	if errors.Is(err, apperr.ErrNotFound) {
		if _, err := us.CreateUser(ctx, candidate, model.Admin); err != nil {
			return err
		}
		slog.Info("admin user created", "username", username)
		return nil
	}
	if err != nil {
		return err
	}
	if existing.Role == model.Admin {
		return nil
	}
	if err := us.UserRepository.SetRole(ctx, existing.ID.Hex(), model.Admin); err != nil {
		return err
	}
	slog.Info("admin user promoted", "username", username)
	return nil
}

func (us *UserService) ListAccounts(ctx context.Context) ([]model.Account, error) {
	users, err := us.UserRepository.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	accounts := make([]model.Account, 0, len(users))
	for _, user := range users {
		accounts = append(accounts, accountFrom(user))
	}
	return accounts, nil
}

func (us *UserService) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	if actorID == "" || targetID == "" {
		return model.Account{}, fmt.Errorf("%w: id is required", apperr.ErrInvalidInput)
	}
	if actorID == targetID {
		return model.Account{}, apperr.ErrForbidden
	}
	if _, err := bson.ObjectIDFromHex(targetID); err != nil {
		return model.Account{}, fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	user, err := us.UserRepository.SetActive(ctx, targetID, active)
	if err != nil {
		return model.Account{}, err
	}
	return accountFrom(user), nil
}

func accountFrom(user *model.User) model.Account {
	return model.Account{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}
}
```

Import `go.mongodb.org/mongo-driver/v2/bson` in `app/service/user.go`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./app/service/ ./app/handler/ ./app/repository/ -count=1`

Expected: PASS. `TestEnsureAdminCreatesMissingUser` hashes at bcrypt cost 12, so the package can take several seconds.

- [ ] **Step 5: Commit**

```bash
git add app/apperr/errors.go app/model/user.go app/repository/user.go app/service/user.go app/service/user_test.go app/handler/user_test_commons.go
git commit -m "$(cat <<'EOF'
Let an admin account be created, listed, and activated.

EOF
)"
```

---

### Task 3: Store the role on the request

**Files:**
- Modify: `app/auth/token.go`
- Modify: `app/auth/token_test.go`
- Modify: `app/service/user.go`
- Modify: `app/service/user_test.go`
- Modify: `app/handler/user_test_commons.go`

**Interfaces:**
- Consumes: `model.UserRole`, `model.Admin`, `model.Standard`, `apperr.ErrInvalidCredentials`
- Produces:
  - `ConfirmActive(ctx, userID string) (model.UserRole, error)` on `IUserService` and `auth.ActiveChecker`
  - `auth.CurrentRole(c *gin.Context) (model.UserRole, bool)`
  - `auth.RequireAdmin() gin.HandlerFunc`

- [ ] **Step 1: Write the failing test**

Change `stubActive` in `app/auth/token_test.go`:

```go
type stubActive struct {
	err  error
	role model.UserRole
}

func (s stubActive) ConfirmActive(context.Context, string) (model.UserRole, error) {
	return s.role, s.err
}
```

Import `github.com/HallenWeaver/go-rest-api-example/app/model`.

Add:

```go
func TestRequireAdminUsesTheStoredRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		users  stubActive
		want   int
		called bool
	}{
		{name: "standard", users: stubActive{role: model.Standard}, want: http.StatusForbidden},
		{name: "admin", users: stubActive{role: model.Admin}, want: http.StatusOK, called: true},
		{name: "inactive", users: stubActive{err: apperr.ErrInvalidCredentials, role: model.Admin}, want: http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			router := gin.New()
			router.GET("/admin/user", RequireUser(svc, tc.users), RequireAdmin(), func(c *gin.Context) {
				called = true
				c.Status(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/admin/user", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if called != tc.called {
				t.Fatalf("handler called = %v, want %v", called, tc.called)
			}
		})
	}
}
```

The inactive case must be 401, and `called` must stay false.

Update `TestConfirmActive` so the active fixture has `Role: model.Standard` and the success call checks the returned role:

```go
role, err := svc.ConfirmActive(context.Background(), "user-1")
assert.NoError(t, err)
assert.Equal(t, model.Standard, role)
```

The inactive, missing, and repository-failure calls ignore the role and still assert the existing errors.

Change both handler mock `ConfirmActive` methods to return `(model.UserRole, error)`. `MockUserService` returns `(model.Standard, nil)`. `MockUserServiceWithErrors` returns `("", helper.ErrorMessageTesting)`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./app/auth/ -count=1 -run TestRequireAdminUsesTheStoredRole`

Expected: FAIL to compile. `RequireAdmin` is undefined, and `ConfirmActive` still returns only an error, so the new stub does not implement `ActiveChecker`.

- [ ] **Step 3: Write minimal implementation**

Change `ActiveChecker` and `UserService.ConfirmActive` to return `(model.UserRole, error)`. On not found or inactive, return `("", apperr.ErrInvalidCredentials)`. On another error, return `("", err)`. On success, return `user.Role`.

In `RequireUser`, store the role after the successful check:

```go
role, err := users.ConfirmActive(c.Request.Context(), userID)
if err != nil {
	if errors.Is(err, apperr.ErrInvalidCredentials) {
		c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
		return
	}
	slog.Error("active user check failed", "error", err, "path", c.Request.URL.Path)
	c.AbortWithStatusJSON(500, gin.H{"error": "internal server error"})
	return
}
c.Set(userIDKey, userID)
c.Set(roleKey, role)
c.Next()
```

Add `roleKey = "authUserRole"` next to `userIDKey`.

```go
// CurrentRole returns the role stored by RequireUser.
func CurrentRole(c *gin.Context) (model.UserRole, bool) {
	value, ok := c.Get(roleKey)
	if !ok {
		return "", false
	}
	role, ok := value.(model.UserRole)
	if !ok || role == "" {
		return "", false
	}
	return role, true
}

// RequireAdmin rejects a request whose stored role is not Admin.
// RequireUser must already have run.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := CurrentRole(c)
		if !ok || role != model.Admin {
			c.AbortWithStatusJSON(403, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./app/auth/ ./app/service/ ./app/handler/ -count=1`

Expected: PASS. The inactive subtest is 401 and does not call the handler. The standard subtest is 403. The admin subtest is 200.

- [ ] **Step 5: Commit**

```bash
git add app/auth/token.go app/auth/token_test.go app/service/user.go app/service/user_test.go app/handler/user_test_commons.go
git commit -m "$(cat <<'EOF'
Remember the account role from the active-user check.

EOF
)"
```

---

### Task 4: Admin routes and local docs

**Files:**
- Create: `app/handler/admin.go`
- Create: `app/handler/admin_test.go`
- Modify: `app/handler/errors.go`
- Modify: `app/routes/routes.go`
- Modify: `main.go`
- Modify: `README.md`
- Modify: `docker-compose.yml`

**Interfaces:**
- Consumes: `ListAccounts`, `SetActive`, `EnsureAdmin`, `RequireUser`, `RequireAdmin`, `config.AdminAccount`, `apperr.ErrForbidden`, `model.AccountList`
- Produces: `InitializeRoutes(router *gin.Engine, mongoClient *mongo.Client, tokens *auth.Service, admin config.AdminAccount) error`

- [ ] **Step 1: Write the failing test**

Create `app/handler/admin_test.go`:

```go
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type adminService struct {
	MockUserService
	role     model.UserRole
	accounts []model.Account
	setErr   error
	setCalls int
	lastID   string
	lastFlag bool
}

func (s *adminService) ConfirmActive(context.Context, string) (model.UserRole, error) {
	return s.role, nil
}

func (s *adminService) ListAccounts(context.Context) ([]model.Account, error) {
	return s.accounts, nil
}

func (s *adminService) SetActive(_ context.Context, _, targetID string, active bool) (model.Account, error) {
	s.setCalls++
	s.lastID = targetID
	s.lastFlag = active
	if s.setErr != nil {
		return model.Account{}, s.setErr
	}
	return model.Account{ID: bson.ObjectID{}, Username: "ada", IsActive: active}, nil
}

func adminRequest(method, target, token, body string) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func TestAdminListRejectsAStandardUser(t *testing.T) {
	svc := &adminService{role: model.Standard}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.JSONEq(t, `{"error":"forbidden"}`, rec.Body.String())
}

func TestAdminListOmitsPassword(t *testing.T) {
	svc := &adminService{
		role: model.Admin,
		accounts: []model.Account{{
			Username: "ada",
			Email:    "ada@example.com",
			Role:     model.Standard,
			IsActive: true,
		}},
	}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "password")
	assert.Contains(t, rec.Body.String(), `"users"`)
}

func TestAdminPatchRejectsSelfTarget(t *testing.T) {
	actorID := bson.NewObjectID().Hex()
	svc := &adminService{role: model.Admin, setErr: apperr.ErrForbidden}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(actorID)
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+actorID, token, `{"isactive":false}`))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.JSONEq(t, `{"error":"cannot change your own account"}`, rec.Body.String())
}

func TestAdminPatchUpdatesAnotherUser(t *testing.T) {
	targetID := bson.NewObjectID().Hex()
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+targetID, token, `{"isactive":false}`))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 1, svc.setCalls)
	assert.Equal(t, targetID, svc.lastID)
	assert.False(t, svc.lastFlag)

	var account model.Account
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &account))
	assert.False(t, account.IsActive)
	assert.NotContains(t, rec.Body.String(), "password")
}

func TestAdminPatchReturnsNotFound(t *testing.T) {
	svc := &adminService{role: model.Admin, setErr: apperr.ErrNotFound}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":true}`))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAdminListReturnsAnEmptyCollection(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"users":[]}`, rec.Body.String())
}

func TestAdminPatchRejectsANullFlag(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":null}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}

func TestAdminPatchRejectsAMissingFlag(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}

func TestAdminPatchRejectsAnUnknownField(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":false,"role":"Admin"}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}
```

`TestMain` in `user_test_commons.go` already sets Gin test mode.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./app/handler/ -count=1 -run 'TestAdmin'`

Expected: FAIL to compile. `NewAdminHandler` is undefined.

- [ ] **Step 3: Write minimal implementation**

Map the sentinel in `writeServiceError`, before the default branch:

```go
case errors.Is(err, apperr.ErrForbidden):
	c.JSON(http.StatusForbidden, gin.H{"error": "cannot change your own account"})
```

Create `app/handler/admin.go`:

```go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	UserService service.IUserService
}

func NewAdminHandler(userService service.IUserService) *AdminHandler {
	return &AdminHandler{UserService: userService}
}

func (h *AdminHandler) ListAccounts(c *gin.Context) {
	accounts, err := h.UserService.ListAccounts(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if accounts == nil {
		accounts = []model.Account{}
	}
	c.JSON(http.StatusOK, model.AccountList{Users: accounts})
}

func (h *AdminHandler) SetActive(c *gin.Context) {
	active, ok := bindActiveFlag(c)
	if !ok {
		return
	}
	actorID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}
	account, err := h.UserService.SetActive(c.Request.Context(), actorID, c.Param("id"), active)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, account)
}

func bindActiveFlag(c *gin.Context) (bool, bool) {
	var body struct {
		IsActive *bool `json:"isactive"`
	}
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || body.IsActive == nil || decoder.More() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "isactive is required"})
		return false, false
	}
	return *body.IsActive, true
}
```

Change `InitializeRoutes` to take `admin config.AdminAccount`. After `userService` is constructed, and before the character routes:

```go
if admin.Username != "" {
	adminCtx, cancelAdmin := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelAdmin()
	if err := userService.EnsureAdmin(adminCtx, admin.Username, admin.Password, admin.Email); err != nil {
		return err
	}
}
```

Add the route group:

```go
adminHandler := handler.NewAdminHandler(userService)
initializeAdminRoutes(router, adminHandler, tokens, userService)
```

```go
func initializeAdminRoutes(router *gin.Engine, adminHandler *handler.AdminHandler, tokens *auth.Service, users auth.ActiveChecker) {
	admin := router.Group("/admin/user", auth.RequireUser(tokens, users), auth.RequireAdmin())
	admin.GET("", adminHandler.ListAccounts)
	admin.PATCH("/:id", adminHandler.SetActive)
}
```

Import `app/config` in `app/routes/routes.go`. In `main.go`, change the call to:

```go
if err := routes.InitializeRoutes(router, client, tokens, cfg.Admin); err != nil {
	return err
}
```

In `README.md`, add these rows after `POST /authenticate`:

```markdown
| GET | `/admin/user` | admin bearer | List accounts without passwords |
| PATCH | `/admin/user/:id` | admin bearer | Set `isactive` on another account |
```

Add this paragraph after the local-credentials sentence in "Run with Docker":

```markdown
The compose file also creates a local admin account: `local-admin` / `local-admin-password`, email `local-admin@localhost`. Leave `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `ADMIN_EMAIL` all unset to start without that account. Setting only some of them stops the process.
```

Add the same three exports to the host-run example:

```bash
export ADMIN_USERNAME='local-admin'
export ADMIN_PASSWORD='local-admin-password'
export ADMIN_EMAIL='local-admin@localhost'
```

In `docker-compose.yml`, under the api service environment, after `JWT_SECRET`:

```yaml
ADMIN_USERNAME: local-admin
ADMIN_PASSWORD: local-admin-password
ADMIN_EMAIL: local-admin@localhost
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./... -count=1`

Expected: PASS. `gofmt -l app main.go` prints nothing.

- [ ] **Step 5: Commit**

```bash
git add app/handler/admin.go app/handler/admin_test.go app/handler/errors.go app/routes/routes.go main.go README.md docker-compose.yml
git commit -m "$(cat <<'EOF'
Add admin routes to list accounts and set isactive.

EOF
)"
```
