**Note:** `caddy` and `postgresql` are disabled at boot so start them first:
```bash
sudo systemctl start postgresql caddy
```
Stop them again when done with `sudo systemctl stop postgresql caddy`.

How to start
```bash
uv run --env-file=.env fastapi dev src/route.py
```

How to run tests 
```bash
uv run --env-file=.env.test pytest
```

To initialise server database
```bash
createdb forum
psql -d forum -v ON_ERROR_STOP=1 \
  -f migrations/001.up.sql \
  -f migrations/001.init.sql
```

To initialise test database:
```bash
createdb forum_test
psql -d forum_test -v ON_ERROR_STOP=1 -f migrations/001.up.sql
```

## Caddy (HTTPS + HTTP/2 proxy)
Caddy serves the backend at `https://localhost:8443` over HTTP/2, so the browser's
6-connections-per-host HTTP/1.1 limit isn't hit by open SSE streams.

The systemd service reads `/etc/caddy/Caddyfile` (and the `caddy` user can't read
files in your home dir), so copy this repo's `Caddyfile` there after editing it:
```bash
sudo cp Caddyfile /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

One-time: trust Caddy's local CA (with the caddy service running) so the browser accepts the cert:
```bash
caddy trust
```
Restart Firefox afterwards. The frontend's `VITE_BACKEND_URL` should be `https://localhost:8443`.
