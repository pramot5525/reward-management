# reward-management

Reward catalogue and redemption API: admins create rewards and load redeemable codes, users list the rewards available to them and redeem one code at a time.

Go, Fiber, GORM (MySQL), Redis, S3. Laid out as ports and adapters:

```
cmd/api                      wiring and server start-up
internal/core/domain         entities and their rules
internal/core/ports          input (use cases) and output (repositories, cache, storage) interfaces
internal/core/services       use-case implementations
internal/adapters/primary    HTTP handlers, DTOs, middleware, OpenAPI docs
internal/adapters/secondary  MySQL, Redis and S3 implementations
pkg                          config, datasources, errors, logger
```

## Run locally

```bash
cp .env.example .env.local
docker compose up
```

This starts the API on `:8080` with live reload, plus MySQL, Redis and LocalStack (S3). Tables are created by GORM auto-migration on start-up.

API docs are served at `http://localhost:8080/docs`; a Postman collection is in `reward-management.postman_collection.json`.

All `/api/v1` routes and `POST /bucket/image` need `Authorization: Bearer <jwt>`, an HMAC-signed token carrying a `user_id` claim. To mint one for local use:

```bash
go run scripts/gen_token.go user-001
```

## Configuration

Set through environment variables; see `.env.example` for the full list. The service refuses to start without `APP_JWT_SECRET`, `DATABASE_MYSQL_HOST`, `DATABASE_MYSQL_USERNAME`, `DATABASE_MYSQL_NAME` and `AWS_S3BUCKET`. Leave `AWS_LOCALSTACK_ENDPOINT` unset outside local development to use real AWS credentials.

Reward dates (`startDate`, `endDate`) are calendar dates in the server's time zone, so set `TZ` (for example `TZ=Asia/Bangkok`) to the time zone the business runs in; without it the day boundaries are UTC.

## Redemption rules

`POST /api/v1/reward/redeem` hands out one code when all of these hold:

- the reward exists, is active, and today is within `startDate`..`endDate` (both inclusive)
- for `conditionBy: "userId"` rewards, the caller is on the reward's user list
- if `isLimitRedeem` is set, the caller has redeemed it fewer than `countLimitRedeem` times
- an available, unexpired code remains

The limit check, code hand-out and transaction record run in one database transaction that locks the reward row, so concurrent requests cannot share a code or exceed the limit.

Code values must be unique within a reward, and a code that a user has redeemed cannot be made available again.

Errors are returned as `{"error": "...", "code": 400003}`; codes are listed in `pkg/errs/errors.go`.

## Test

```bash
go test ./...
```
