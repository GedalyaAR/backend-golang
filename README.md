# Backend Golang

A small REST API written in Go. It stores users in MySQL. It can register a
user, log a user in, and do create, read, update, and delete work on users.

The API uses these main tools:

- **Gin** - handles HTTP requests and routes.
- **GORM** - talks to MySQL without writing all SQL by hand.
- **bcrypt** - stores passwords as hashes, not as plain text.
- **JWT** - gives a token after login. The token is used to protect some routes.
- **godotenv** - reads settings from a `.env` file.
- **gin-contrib/cors** - allows a web page from another address to call the API.
- **air** - optional tool. It restarts the server when a `.go` file changes.

## What you need

1. Go 1.27.4 or newer. Check with `go version`.
2. MySQL. You can run MySQL in Podman or install it on your computer.
3. `air` is optional. It is only for development.

## Project structure

```text
.
├── main.go                  Starts the program
├── config/
│   └── config.go            Reads the .env file and environment variables
├── database/
│   └── database.go          Opens MySQL and runs the table migration
├── models/
│   └── user.go              The User table model used by GORM
├── controllers/
│   ├── controller_register.go   Register handler
│   ├── controller_login.go      Login handler
│   └── controller_user.go       List, create, get, update, delete handlers
├── middlewares/
│   └── auth_middlewares.go   Checks the JWT token before a protected route
├── helpers/
│   ├── hash.go              Password hashing with bcrypt
│   ├── jwt.go               Token creation
│   └── validator.go         Turns validation and database errors into text
├── structs/
│   ├── response_success.go  JSON shape for a successful answer
│   ├── response_error.go    JSON shape for a failed answer
│   └── user.go              JSON shapes for requests and answers
├── routes/
│   └── routes.go            All routes are listed here
├── .air.toml                air settings
├── .env.example             Example settings, safe to commit
└── README.md                This file
```

## How to run the project

### Step 1 - get the code

```bash
git clone https://github.com/GedalyaAR/backend-golang.git
cd backend-golang
```

### Step 2 - make your .env file

Copy the example file. Then change the values if your database is different.

```bash
cp .env.example .env
```

On Windows PowerShell, use:

```powershell
Copy-Item .env.example .env
```

The real `.env` file is not pushed to GitHub. It can contain passwords.
The file `.env.example` has example values only.

### Step 3 - start MySQL

If you use Podman, this command starts a MySQL container named `mysql`:

```bash
podman run -d --name mysql \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=devroot \
  -e MYSQL_DATABASE=mys_golang \
  -v mysqldata:/var/lib/mysql \
  mysql:9.7
```

If the container already exists but is stopped, start it again:

```bash
podman start mysql
```

Check that MySQL is ready:

```bash
podman exec mysql mysqladmin ping -uroot -pdevroot
```

The answer should contain the word `alive`.

### Step 4 - install Go packages and start the API

```bash
go mod download
go run .
```

The server listens on port `3000` by default. You should see text like:

```text
Database connected successfully!
Database migrated successfully!
[GIN-debug] Listening and serving HTTP on :3000
```

`AutoMigrate` creates the `users` table if it does not exist yet. You do not
need to create the table by hand.

For development you can use `air` instead. It watches the files and restarts
the server after each change:

```bash
air
```

### Step 5 - check that the API is alive

```bash
curl -i http://localhost:3000/api/users
```

Without a token, the answer is `401` with `{"error":"Token is required"}`.
That is the expected answer. It means the server and the auth middleware work.

On Windows PowerShell, use `curl.exe` instead of `curl`.

## Environment variables

| Name | Example | What it does |
| --- | --- | --- |
| `APP_PORT` | `3000` | Port used by the HTTP server |
| `DB_HOST` | `localhost` | MySQL address |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | Database user |
| `DB_PASS` | `devroot` | Database password |
| `DB_NAME` | `mys_golang` | Database name |
| `JWT_SECRET` | long random text | Secret used to sign JWT tokens |

`config.GetEnv(key, default)` reads a value from the environment. If the key is
missing, it returns the default value. This is why the program can still start
when a key is not set.

## How the program works

### At startup

1. `main.go` calls `config.LoadEnv()`. This reads `.env` into the process.
2. `database.InitDB()` builds the MySQL address from the settings, opens the
   connection, and calls `AutoMigrate` for the `User` model.
3. `routes.SetupRouter()` creates the Gin router. It adds the CORS middleware,
   all public routes, and all protected routes.
4. The server starts on `APP_PORT`.

If MySQL is not reachable, the program stops with a log message. It does not
start the HTTP server in that case.

### When a request comes in

1. Gin matches the URL and method to a handler.
2. A protected route first runs `AuthMiddleware()`.
3. The middleware reads the `Authorization` header. It expects
   `Bearer <token>`.
4. It removes the word `Bearer`, then checks the JWT signature and expiry.
5. If the token is good, the username from the token (`sub`) is saved in the
   Gin context with the name `username`. Then the handler runs.
6. If the token is missing or wrong, the answer is `401` and the handler does
   not run.

### Passwords and tokens

- On register and create, the password is hashed with bcrypt before it is
  saved. The plain password is not stored.
- On login, the program reads the user by username. Then it uses bcrypt to
  compare the given password with the stored hash.
- If both match, `helpers.GenerateToken()` makes a JWT. The token has the
  username in `sub` and expires after 60 minutes.

### JSON answers

Successful answers use this shape:

```json
{
  "success": true,
  "message": "User created successfully",
  "data": { "id": 1, "name": "Budi" }
}
```

Failed answers use this shape:

```json
{
  "success": false,
  "message": "Validation Errors",
  "errors": { "Email": "Email is required" }
}
```

The `errors` object can be empty when the error does not come from validation
or from a known database error.

## API endpoints

| Method | Path | Token needed | What it does |
| --- | --- | --- | --- |
| POST | `/api/register` | No | Creates a user. Returns `201`. |
| POST | `/api/login` | No | Checks password. Returns a token with `200`. |
| GET | `/api/users` | Yes | Lists all users. |
| POST | `/api/users` | Yes | Creates a user. |
| GET | `/api/users/:id` | Yes | Gets one user by ID. |
| PUT | `/api/users/:id` | Yes | Updates one user by ID. |
| DELETE | `/api/users/:id` | Yes | Deletes one user by ID. |

Replace `:id` with a number, for example `/api/users/3`.

### Register and login body

Both use the same fields:

```json
{
  "name": "Budi",
  "username": "budi",
  "email": "budi@example.com",
  "password": "secret123"
}
```

`name`, `username`, `email`, and `password` are required. Username and email
must be unique in the database.

Successful login answer:

```json
{
  "success": true,
  "message": "Login Success",
  "data": {
    "id": 1,
    "name": "Budi",
    "username": "budi",
    "email": "budi@example.com",
    "created_at": "2026-11-28 16:00:00 +0000 UTC",
    "updated_at": "2026-11-28 16:00:00 +0000 UTC",
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

Copy the `token` value. You will send it in the next requests.

## Example requests with curl

Register a user:

```bash
curl -X POST http://localhost:3000/api/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Budi","username":"budi","email":"budi@example.com","password":"secret123"}'
```

Log in and keep the answer in a file:

```bash
curl -X POST http://localhost:3000/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"budi","password":"secret123"}' > login.json
```

Read the token from `login.json`, then use it:

```bash
curl http://localhost:3000/api/users \
  -H "Authorization: Bearer PASTE_THE_TOKEN_HERE"
```

Update a user:

```bash
curl -X PUT http://localhost:3000/api/users/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer PASTE_THE_TOKEN_HERE" \
  -d '{"name":"Budi Santoso","username":"budi","email":"budi@example.com","password":"secret123"}'
```

Delete a user:

```bash
curl -X DELETE http://localhost:3000/api/users/1 \
  -H "Authorization: Bearer PASTE_THE_TOKEN_HERE"
```

You can also use the Yaak app to send these requests with a graphical screen.

## Good to know before using this in production

These points are left simple on purpose. They are fine for learning and local
work, but they need attention before a real deployment:

1. The JWT secret is read when the program starts, before `.env` is loaded.
   If you only set `JWT_SECRET` in `.env`, both login and middleware currently
   use the default text `secret_key`. Set `JWT_SECRET` in the system
   environment before starting the program, or move the secret read into the
   request functions.
2. `UpdateUser` always hashes the `password` field. If you send an update
   without a password, the old password is replaced with the hash of an empty
   text. Send the new password, or change the handler to skip empty passwords.
3. `GET /api/users` returns the full database model, including the password
   hash. Send only the fields the client needs.
4. CORS allows every origin (`*`). Limit this to your own front-end address.
5. `POST /api/users` answers `500` for a duplicate username or email.
   `POST /api/register` answers `409` for the same problem.
6. Gin warns that all proxies are trusted. Set a trusted proxy list when the
   API runs behind a load balancer.

## Useful commands

| Command | What it does |
| --- | --- |
| `go run .` | Starts the API |
| `go build .` | Builds the program |
| `go vet ./...` | Checks for common Go mistakes |
| `go test ./...` | Runs tests |
| `air` | Starts the API with auto restart |
| `podman start mysql` | Starts the MySQL container |
| `podman ps` | Shows running containers |
