# Admin deactivate

An admin can list accounts and set `isactive` on any account except their own. Login and later requests already reject an inactive account, so this feature only changes the stored flag and adds the admin routes.

Public registration stays `POST /user` and still creates a Standard user. Nothing in the request body can choose a role.

## Admin account

`config.Load` reads `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `ADMIN_EMAIL`.

- All three empty is valid. Startup does not create an admin.
- Any one or two set, with the others empty, fails `Load`.
- All three set are stored on `Config` and passed into route setup. `Load` checks presence only. Username, password, and email rules run in the service.

`UserService.EnsureAdmin` runs from `InitializeRoutes` before the server accepts traffic. A failure aborts startup.

- Validate the username, password, and email with the same rules as registration.
- Look up the username.
- Missing: create an active user with role Admin and that email. A duplicate email aborts startup with the existing conflict error.
- Present and not Admin: set role to Admin and write nothing else. Password, email, and `isactive` stay as they are. The configured email is not applied on promote.
- Already Admin: no write.
- Log the username when a user is created or promoted. Never log the password.

Compose sets the three variables to local-only values, next to the existing development JWT secret: `local-admin`, `local-admin-password`, and `local-admin@localhost`. The README lists them with the other local credentials and adds the two routes to the API table.

## Authorization

`RequireUser` already loads the account to check `isactive`. It stores the user id and the role. Character routes still read only the user id. An inactive or missing account is still 401, before the role is considered.

`RequireAdmin` runs after `RequireUser`. It reads the stored role. A role other than Admin, including an empty role, is 403 `{"error":"forbidden"}`.

## Routes

Both routes use `RequireUser` and `RequireAdmin`.

`GET /admin/user` returns every account, sorted by id:

```json
{"users":[{"id":"...","username":"ada","email":"ada@example.com","role":"Standard","isactive":true}]}
```

An empty collection is `{"users":[]}`.

`PATCH /admin/user/:id` accepts only this body:

```json
{"isactive":false}
```

Success is 200 and the updated account, with the same fields as one list entry. Deactivate and reactivate are the same call.

The response type has `id`, `username`, `email`, `role`, and `isactive`. It has no password field.

## Writes

The handler rejects a body with any field other than `isactive`, a missing `isactive`, or JSON null. Those are 400. An id that is not an ObjectID is 400.

`SetActive` compares the caller id with the target id. A match is `apperr.ErrForbidden`. The repository updates `isactive` and no other field, and returns the stored account. A missing account is `apperr.ErrNotFound`.

`writeServiceError` maps `ErrForbidden` to 403 `{"error":"cannot change your own account"}`. The other mappings stay as they are: not found 404, invalid input 400, anything else 500.

`RequireAdmin`'s 403 and `ErrForbidden`'s 403 stay different messages, because one means "not an admin" and the other means "an admin targeted themselves".

## Tests

Service:

- Create the admin when the username is missing, storing the configured email.
- Promote an existing user and leave password, email, and `isactive` unchanged.
- Do not write when that user is already Admin.
- `SetActive` updates another user, rejects the caller's own id, and returns not found for a missing id.
- The list copy has no password.

Handler:

- A non-admin receives 403 on the list.
- The list JSON has no password field.
- Patching the caller's own id returns 403 with the self-target message.
- Patching another user returns 200 and the new flag.
- An unknown id returns 404.
- An omitted `isactive` returns 400.

Auth:

- A stored Standard role receives 403 from `RequireAdmin`.
- A stored Admin role is allowed through.
- An inactive account receives 401 from `RequireUser` and does not reach the role check.

Config:

- All three admin variables empty succeeds when Mongo and the JWT secret are set.
- One or two admin variables set fails.
- All three set are loaded.

Existing login and `ConfirmActive` tests already cover an inactive account. This work does not change that behavior.

## Out of scope

No user pagination, no role changes through the API, no password change, no `GET /user/me`, and no OpenAPI file. Those belong to the other new-idea items.
