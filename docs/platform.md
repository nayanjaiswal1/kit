# Platform

Storage, configuration, rate limiting, outbound-network safety and test helpers. Back to the [docs index](README.md).

## db, db/dbtest

- `Connect(ctx, url, opts...)`:
  - waits up to a minute for Postgres instead of failing on the first refusal;
  - defaults to 25 connections, 2 kept warm, a one-hour lifetime and a 30-minute idle timeout; the URL overrides each with `pool_max_conns`, `pool_min_conns`, `pool_max_conn_lifetime` and `pool_max_conn_idle_time`;
  - defaults `statement_timeout` to 60s (unless the URL sets it), so a runaway query cannot hold a connection;
  - `WithTracer` attaches a pgx tracer (`metrics.Set.Tracer()`), and `OnPool` runs hooks on the new pool
    (`metrics.Set.RegisterPool`).
- `IsUniqueViolation` (23505), `IsExclusionViolation` (23P01).
- `Migrate` applies `*.sql` files, skipping `*.down.sql`, in lexical order:
  - Each file runs in one transaction together with its tracking row.
  - A `pg_advisory_lock` serialises replicas that boot together.
  - `statement_timeout` is off for the migration session, because a long backfill is expected. `lock_timeout`
    (default 10s) makes a migration that waits on a busy table fail, instead of queueing every query behind it.
  - It refuses to run when the database has applied files this release does not ship, older than its newest file
    (`Diverged`). That database was built from another migration chain. Newer unknown files are allowed, so
    rolling back a release still boots.
  - With nothing pending it only reads the tracking table, so an app may start as a role that cannot change the
    schema (`SELECT` on that table is enough). A pending file then fails: run migrations as the owner first.
  - The table name is trusted configuration, never user input.
- `Hash(fsys)` fingerprints a migrations directory.
- Test databases. Both refuse a URL whose host is not local, or that points at `DATABASE_URL` (`CheckURL`):
  - `dbtest.New(t, migrations)`: a fresh schema per test on `TEST_DATABASE_URL`, dropped afterwards. Tests skip
    when it is unset.
  - `dbtest.Template{Container, Hash, LockKey, Migrate}.New(t)`: a fresh database per test, cloned from a template
    that is migrated once per migrations hash. Cloning is far faster than migrating per test. It uses `TESTDB_URL`,
    or a reused testcontainers Postgres (tmpfs, fsync off) when that is unset.

## metrics

`metrics.New(namespace, registerer)` returns a `Set`. Series keep the product's prefix (`<namespace>_http_requests_total`):

- `Middleware`: request count and duration by method, chi route pattern (`unmatched` otherwise) and status. Its
  response writer keeps `http.Flusher`, so SSE handlers still stream.
- `Tracer()`: pgx query and connect round-trips (excluding pool waits). `RedisHook()`: Redis command, pipeline
  and dial times. `RegisterPool`: pool acquire, wait and connection stats. Registering a second pool replaces the
  first without double registration. `Pool()` returns it for app gauges.
- `RecordJobRun(handler, status, d)`: background job runs.
- `Handler()` serves `/metrics`; protect it with `middleware.RequireBearer`.

## storage

S3-compatible object storage (MinIO client), configured with `storage.Config`.

- `MinioClient` (public bucket): `EnsureBucket` creates the bucket with anonymous read on objects. `Upload`
  returns the public URL. `PresignedPost` signs a browser upload that is bound to the key, content type and a
  1..`maxBytes` size range, valid for 30 minutes. `PresignedGetURL` signs a read. Presigning uses the public
  endpoint, so the signed host is the one browsers reach.
- `PrivateMinioClient` (private bucket, no public policy): upload, download, delete, list by prefix.
- `NoopClient` / `NoopPrivateClient` stand in when storage is not configured. Reads return `ErrStorageUnavailable`.
- `Download` of a key that does not exist wraps `ErrObjectNotFound`, so a caller can tell a missing object (data
  to restore) from an outage (retry).

## envconf

Collects every missing or invalid variable, then reports them in one error, so a bad deploy shows all of
its problems at once.

## secrets

AES-256-GCM for values that must be sent back out (for example a user's GitHub token). Values that are only
ever compared are hashed instead. The output is `nonce || ciphertext`. `Decrypt` tries the current key, then
the previous one, during a rotation. The AES key is the SHA-256 of the configured key, which must be at least `MinKeyLen` long.

## ratelimit

- `Limiter` is a sliding window in a Redis sorted set, run as one Lua script. The members are
  `nanotime-random`, so two requests in the same nanosecond (or from two replicas) never collapse into a
  single entry.
- When rejecting, it returns the real wait until the oldest entry ages out. This is often much shorter than the window.
- If Redis is unreachable, it falls back to an in-process window: enforcement degrades to per-replica rather than
  disappearing. The fallback map is garbage-collected at most once a minute, because account-scoped keys
  are attacker-chosen and would otherwise grow without bound.
- `Semaphore` caps concurrent leases across processes. It never falls back to in-process state, since a cap
  that silently became per-replica would be wrong. Leases expire unless renewed (every ttl/3), so a crashed
  holder frees its slot within one ttl. The lease context is cancelled if the lease is lost.

## netguard

SSRF defence for any outbound call to a host that an admin or user supplied.

- `IsDenylisted` rejects these ranges:
  - loopback, RFC 1918 and unique-local;
  - link-local, which includes the 169.254.169.254 metadata address;
  - unspecified, multicast and AWS's IPv6 IMDS address;
  - CGNAT `100.64/10`, benchmarking `198.18/15`, `0/8`, `192.0.0/24` and reserved `240/4`;
  - IPv6 prefixes that embed an arbitrary IPv4 target: NAT64 `64:ff9b::/96` and `64:ff9b:1::/48`,
    6to4 `2002::/16`, Teredo `2001::/32`, and site-local `fec0::/10`.

  IPv4-mapped IPv6 addresses are unwrapped first. A nil IP is denied.
- `GuardedTransport` resolves the host itself, checks every answer, then dials the checked IP. Re-resolving
  would let DNS rebinding swap in an unchecked address. Proxies from the environment are disabled, because
  the guard would otherwise check the proxy rather than the target.
- `NewHTTPClient` adds a redirect cap and refuses https→http downgrades. Each hop is dialled through the guard.

## textsim

`Similarity` matches Postgres `pg_trgm` `similarity()`: the Jaccard index of trigram sets. Each lower-cased
word is padded with two leading spaces and one trailing space. Use it when the match happens in Go instead of SQL.

## redistest

`redistest.New(t)` gives each test its own empty Redis logical database, for real Lua, TTL and MULTI behaviour.
All tests share one server: `TESTREDIS_URL` (local hosts only, like `TESTDB_URL`), or else a reused container
`kit-testredis` started with 1024 databases. Starting a container per test cost seconds each and, with many test
processes at once, timed out the Docker daemon. A counter in database 0 hands out databases 1..N-1 across
processes; each is flushed when handed out and again after the test. Pub/Sub channels are server-wide, so two
tests that subscribe to the same channel can see each other's messages. Docker (or `TESTREDIS_URL`) is required
and the tests never skip silently. A container that fails to start is retried a few times, because that happens on
loaded CI daemons. `dbtest.PrepareDocker()` sets the Docker environment both helpers need (Ryuk off so a reused
container outlives the first process, the Windows named pipe).
