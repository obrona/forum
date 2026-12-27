# Go backend

Start each section from the repository root. On a new machine, complete
[first-time setup](#first-time-setup) first.

## Start the server

```sh
sudo systemctl start postgresql caddy
cd backend_go
go run .
```

Open the [API docs](https://localhost:8443/docs). Caddy serves HTTPS and
HTTP/2 on port 8443 and forwards requests to Go at `http://127.0.0.1:8000`.
Keep `VITE_BACKEND_URL=https://localhost:8443` in `frontend/.env`.

To verify HTTP/2, run this in a second terminal and expect `HTTP/2 200`.

```sh
curl --http2 -fsS -o /dev/null -w 'HTTP/%{http_version} %{http_code}\n' https://localhost:8443/openapi.json
```

Press Ctrl+C to stop Go. PostgreSQL and Caddy keep running.

## Run the tests

The API and database tests need PostgreSQL and a separate test database.
You can leave Go and Caddy stopped.

```sh
sudo systemctl start postgresql
cd backend_go
go test -count=1 ./...
```

The `-count=1` flag forces a fresh run. To run just the login test with
verbose output, stay in `backend_go` and run

```sh
go test -count=1 -v ./api -run '^TestLogin$'
```

## First-time setup

Install the Go version listed in [go.mod](go.mod) and PostgreSQL.
The commands below assume Linux with systemd and a local PostgreSQL role
that can create databases.

### Configure PostgreSQL

Check the environment files in `backend_go` before running the commands.

- `.env` must exist for server startup. Set `DATABASE_URL` to the development
  database (`forum`) and provide a local `JWT_SECRET_KEY`.
- `.env.test` must set `DATABASE_URL` to a dedicated database such as
  `forum_test`. Tests write data and require the database name to end in
  `_test`.

Both files are tracked by Git. Keep production credentials out of them.

Create only the databases you need and apply the schema once per empty
database. Use the same PostgreSQL role and host as the corresponding URL.

```sh
sudo systemctl start postgresql
cd backend_go
createdb forum
psql -d forum -v ON_ERROR_STOP=1 -f migrations/001.up.sql
createdb forum_test
psql -d forum_test -v ON_ERROR_STOP=1 -f migrations/001.up.sql
```

To add sample data to the development database, run
`psql -d forum -v ON_ERROR_STOP=1 -f migrations/001.init.sql` from `backend_go`.

### Configure Caddy for local HTTPS

#### 1. Install Caddy on Ubuntu or Debian

Skip this step if `caddy version` already works and the systemd service is
installed. For a new installation, use the
[official stable repository](https://caddyserver.com/docs/install#debian-ubuntu-raspbian).

```sh
sudo apt update
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl gnupg
curl -fsSL https://dl.cloudsmith.io/public/caddy/stable/gpg.key |
  sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -fsSL https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt |
  sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo chmod a+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg /etc/apt/sources.list.d/caddy-stable.list
sudo apt update
sudo apt install -y caddy
caddy version
```

#### 2. Configure the reverse proxy

On a fresh install, copy the project's [Caddyfile](Caddyfile) to the
location used by the systemd service. Run this from the repository root.
**This replaces the entire system Caddyfile.**

```sh
sudo cp backend_go/Caddyfile /etc/caddy/Caddyfile
```

If you have existing configuration to keep, skip the copy command.
Run `sudoedit /etc/caddy/Caddyfile` and add or update only this block.

```caddyfile
localhost:8443 {
    reverse_proxy 127.0.0.1:8000
}
```

#### 3. Validate and load the configuration

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
```

Once validation succeeds, start the service and reload the configuration
so the changes also apply if Caddy was already running.

```sh
sudo systemctl start caddy
sudo systemctl reload caddy
systemctl is-active caddy
```

Expect `active`. If startup or reload fails, check the logs with
`sudo journalctl -u caddy -n 50 --no-pager`.

#### 4. Trust the local certificate

Caddy generates and renews the certificate for `localhost`. With the service
running, install its local root certificate in the system trust store once.

```sh
sudo caddy trust
```

Restart your browser. If it still warns about the certificate, follow
[Caddy's local HTTPS instructions](https://caddyserver.com/docs/running#local-https)
to import the service's public root certificate into the browser's
certificate authorities. The default path is
`/var/lib/caddy/.local/share/caddy/pki/authorities/local/root.crt`.

#### 5. Verify HTTPS and HTTP/2

Follow [Start the server](#start-the-server) from the repository root and
run the curl check there. If you see `502 Bad Gateway`, check that Go is
running by opening <http://127.0.0.1:8000/docs> directly.
