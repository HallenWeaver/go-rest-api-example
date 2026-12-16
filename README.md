# Go REST API Example

A small Go API for fictional characters. It uses Gin, the MongoDB Go driver, and JWT bearer tokens, with a handler, service, and repository split.

## Requirements

- Go 1.26
- Docker, if you want the compose stack

## Run with Docker

From the repository root:

```bash
docker compose up -d --build
```

The API listens on 127.0.0.1 port 8080. Mongo Express is on 127.0.0.1 port 8081. The compose file uses local-only credentials (`admin` / `pass`, and a development JWT secret). Change those before using this anywhere other than your machine.

The compose file also creates a local admin account: `local-admin` / `local-admin-password`, email `local-admin@localhost`. Leave `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `ADMIN_EMAIL` all unset to start without that account. Setting only some of them stops the process.

Stop the stack with `docker compose down`.

To run the API on the host instead, point it at a reachable MongoDB:

```bash
export MONGODB_URI='mongodb://admin:pass@localhost:27017/?authSource=admin'
export JWT_SECRET='local-dev-jwt-secret-change-me'
export ADMIN_USERNAME='local-admin'
export ADMIN_PASSWORD='local-admin-password'
export ADMIN_EMAIL='local-admin@localhost'
export PORT=8080
go run .
```

`JWT_SECRET` must be at least 16 characters. The process shuts down on SIGINT or SIGTERM.

## API

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/health` | no | Process is up |
| GET | `/ready` | no | MongoDB is reachable |
| POST | `/user` | no | Register a standard user |
| POST | `/authenticate` | no | Exchange username and password for a JWT |
| GET | `/admin/user` | admin bearer | List accounts without passwords |
| PATCH | `/admin/user/:id` | admin bearer | Set `isactive` on another account |
| GET | `/character` | bearer | List the caller's characters (`limit` 1–100, default 10, optional `after` cursor). The body is `{characters, next}` |
| GET | `/character/:id` | bearer | Fetch one character |
| POST | `/character` | bearer | Create a character |
| PUT | `/character/:id` | bearer | Update a character |
| DELETE | `/character/:id` | bearer | Delete a character |

Send `Authorization: Bearer <token>` on character routes. Passwords are stored as bcrypt hashes and are not returned after registration. A wrong login returns 401. Unknown character ids that belong to someone else, or that do not exist, return 404. `GET /character` is sorted by id. Pass the previous response's `next` value as `after` to read the following page. Registration and login allow a burst of five requests, then ten per minute for each client.

## Tests

```bash
go test ./...
```

GitHub Actions runs the same command on push and pull request. The unit tests do not need MongoDB.

## Version history

### Version 0.7.0

* Go 1.26, Gin 1.12, and MongoDB Go Driver 2
* Removed the abandoned `dgrijalva/jwt-go` module, plus unused SQLite and Viper dependencies
* Module path is now `github.com/HallenWeaver/go-rest-api-example`
* Graceful shutdown, structured logging, and a separate readiness check
* Repository errors are returned instead of calling `log.Fatal`
* Login failures, missing records, and duplicate users map to 401, 404, and 409
* Multi-stage image runs as a non-root user; Compose pins MongoDB 8 and persists data
* Removed the checked-in `gorest` binary

### Version 0.6.0

* Added proper interfacing to ensure decoupling
* Added unit testing

### Version 0.5.0

* Added JWT token based login capabilities and cleaned up some classes

### Version 0.4.1

* Added first version of an Insomnia collection with all current endpoints for quick testing

### Version 0.4.0

* Switched SQLite solution for a containerized MongoDB instance running on Docker
* Dockerized the application
* Added a Mongo Express endpoint to visualize the database

### Version 0.3.0

* Implemented a simple version of the controller/service/repository pattern

### Version 0.2.0

* Switched in-memory array for a temporary SQLite solution

### Version 0.1.1

* Added POST, PUT and DELETE verbs to the character API

### Version 0.1.0

* First version of the API, backed by an in-memory array

## Still open

* Deploy the API
* Add rate limiting
* Expand the character model
* Flesh out the admin role
