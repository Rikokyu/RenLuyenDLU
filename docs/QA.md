# Isolated QA environment

The QA Compose stack is separate from the development stack. It uses loopback-only ports and dedicated PostgreSQL/MinIO volumes. Its database initialization loads the schema and synthetic fixtures only; it does not mount `insert_data.sql` or `seed_activity_demo.sql`, which contain non-synthetic sample records and destructive demo cleanup.

## Configure and start

1. Copy `.env.qa.example` to `.env.qa` and replace every placeholder with unique local QA credentials. Keep `.env.qa` out of source control.
2. Validate the Compose configuration:

   ```powershell
   docker compose --env-file .env.qa -p renluyen-qa -f docker-compose.qa.yml config --quiet
   ```

3. Start only the isolated QA stack:

   ```powershell
   docker compose --env-file .env.qa -p renluyen-qa -f docker-compose.qa.yml up -d --build
   ```

4. Wait for `qa-postgres`, `qa-minio`, and `qa-backend` to become healthy. The QA API is `http://localhost:8181`; PostgreSQL is `localhost:5544`; MinIO is `localhost:9102` (console `localhost:9103`).
5. The seed creates synthetic users `qa-admin`, `qa-assistant`, `qa-teacher`, `qa-officer`, and `qa-student`. All use the value configured by `QA_SEED_PASSWORD` in `.env.qa`. Never reuse this password outside the local QA stack.
6. Backend PostgreSQL connections are pooled; `DB_MAX_OPEN_CONNS` defaults to 50. In the QA stack, override it with `QA_DB_MAX_OPEN_CONNS` in `.env.qa`. Keep the sum across backend replicas below PostgreSQL's available connection limit.

The QA PostgreSQL initializer mounts `create_table.sql`, which contains `DROP TABLE` statements. This is safe only because it runs against the dedicated, initially empty `renluyen_qa_postgres_data` volume. Do not mount this initializer into the existing development database, and do not point `TEST_DATABASE_URL` at a non-QA database.

## Run backend integration tests

Set the connection values from `.env.qa` in the current PowerShell session, then run all backend tests:

```powershell
$env:TEST_DATABASE_URL = "postgresql://<QA_DB_USER>:<QA_DB_PASSWORD>@localhost:5544/<QA_DB_NAME>?sslmode=disable"
$env:MINIO_TEST_ENDPOINT = "localhost:9102"
$env:MINIO_TEST_ACCESS_KEY = "<QA_MINIO_ACCESS_KEY>"
$env:MINIO_TEST_SECRET_KEY = "<QA_MINIO_SECRET_KEY>"
$env:MINIO_TEST_BUCKET = "<QA_MINIO_BUCKET>"
Set-Location backend
go test ./...
```

Run `go vet ./...` as a separate static check. To run the race detector, use a Go environment with CGO enabled and a supported C compiler, such as a Linux CI runner.

## Test frontend against QA

Set the API base URL before starting Vite:

```powershell
$env:VITE_API_BASE_URL = "http://localhost:8181/api/v1"
Set-Location frontend
npm run dev
```

Use the synthetic accounts only. Perform create/update/delete, evidence upload/review, and other state-changing scenarios only against this QA stack.

## Stop QA

Stop the QA services without removing their data:

```powershell
docker compose --env-file .env.qa -p renluyen-qa -f docker-compose.qa.yml down
```

Do not use `down --volumes` unless you deliberately want to discard the isolated QA database and MinIO objects.
