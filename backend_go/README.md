# Go backend

Go serves HTTP/1.1 at `http://127.0.0.1:8000`. Caddy handles HTTPS at
`https://localhost:8443` using the [same configuration as FastAPI](../backend/Caddyfile).
Run only one backend at a time because both use port 8000.

## Start the server

With Go, PostgreSQL and Caddy installed and the local database and Caddy
service configured, run these commands from the repository root.

```sh
sudo systemctl start postgresql caddy
cd backend_go
go run .
```

Open [the API docs](https://localhost:8443/docs). Keep
`VITE_BACKEND_URL=https://localhost:8443` in `frontend/.env`.
Press Ctrl+C to stop Go. The shared services keep running.

## First-time setup

Use the Go version specified in [go.mod](go.mod). Go loads `DATABASE_URL`
and `JWT_SECRET_KEY` from `backend_go/.env` unless already set in the
environment. Use a private, randomly generated JWT secret outside local development.

If you already use the Python backend, reuse its PostgreSQL database and
Caddy service. For a new local database, run from the repository root:

```sh
sudo systemctl start postgresql
createdb forum
psql -d forum -v ON_ERROR_STOP=1 -f backend/migrations/001.up.sql
```

For a dedicated local Caddy service, install the shared configuration once.
This replaces the system Caddyfile. If it already serves other sites, merge
the localhost block instead.

```sh
sudo cp backend/Caddyfile /etc/caddy/Caddyfile
sudo systemctl start caddy
sudo systemctl reload caddy
```

If the browser doesn't trust the local certificate, run `caddy trust` with
Caddy running and restart the browser. Caddy manages the certificate and key.

## Verify the connection

With Go and Caddy running, check both endpoints in a second terminal.

```sh
curl -sS -o /dev/null -w 'HTTP/%{http_version} %{http_code}\n' http://127.0.0.1:8000/openapi.json
curl --http2 -sS -o /dev/null -w 'HTTP/%{http_version} %{http_code}\n' https://localhost:8443/openapi.json
```

Expect `HTTP/1.1 200` directly and `HTTP/2 200` through Caddy.
Go logs HTTP/1.1 for both because it sees the connection from Caddy.
