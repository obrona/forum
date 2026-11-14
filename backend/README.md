How to start: `uv run --env-file=.env fastapi dev src/route.py`<br>
How to run tests `uv run --env-file=.env.test pytest`

To initialise server database:
```bash
createdb forum
psql -d forum -v ON_ERROR_STOP=1 -f migrations/001.up.sql
```

To initialise test database:
```bash
createdb forum_test
psql -d forum_test -v ON_ERROR_STOP=1 -f migrations/001.up.sql
```