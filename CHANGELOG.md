# Changelog

## [0.5.4](https://github.com/nayanjaiswal1/kit/compare/v0.5.3...v0.5.4) (2027-01-02)


### Bug Fixes

* **db:** keep pool_min_conns, lifetime and idle time set in the URL ([#13](https://github.com/nayanjaiswal1/kit/issues/13)) ([27f0a6f](https://github.com/nayanjaiswal1/kit/commit/27f0a6fea6d17110ee6f731cd23245f422b4c7fa))
* **web:** make switches and segmented controls 44px to touch ([#29](https://github.com/nayanjaiswal1/kit/issues/29)) ([54e902c](https://github.com/nayanjaiswal1/kit/commit/54e902c66a2275c33de4596473383798f281fb63))

## [0.5.3](https://github.com/nayanjaiswal1/kit/compare/v0.5.2...v0.5.3) (2026-12-27)


### Bug Fixes

* **llm:** read Claude's answer when the model thinks first ([#23](https://github.com/nayanjaiswal1/kit/issues/23)) ([189c7eb](https://github.com/nayanjaiswal1/kit/commit/189c7ebd91b1b6aeb7e52d6854645bb269314fcb))

## [0.5.2](https://github.com/nayanjaiswal1/kit/compare/v0.5.1...v0.5.2) (2026-12-26)


### Bug Fixes

* **ui:** give outline buttons and off switches a visible edge ([#21](https://github.com/nayanjaiswal1/kit/issues/21)) ([dfbd33b](https://github.com/nayanjaiswal1/kit/commit/dfbd33b00ee8c661bd1a93258fd29bbb580de378))

## [0.5.1](https://github.com/nayanjaiswal1/kit/compare/v0.5.0...v0.5.1) (2026-12-26)


### Bug Fixes

* **db:** start with a role that cannot create tables ([#19](https://github.com/nayanjaiswal1/kit/issues/19)) ([b12b61b](https://github.com/nayanjaiswal1/kit/commit/b12b61b005802d5d4d81ef1f6591c485661a62d8))

## [0.5.0](https://github.com/nayanjaiswal1/kit/compare/v0.4.0...v0.5.0) (2026-12-24)


### Features

* **redistest:** one shared Redis server, a private database per test ([#14](https://github.com/nayanjaiswal1/kit/issues/14)) ([f22793a](https://github.com/nayanjaiswal1/kit/commit/f22793a40ee0176cb72c9767cfabde74ee1daec0))
* storage ErrObjectNotFound, DebouncedSaver keeps a quick revert in flight ([#16](https://github.com/nayanjaiswal1/kit/issues/16)) ([b110f0b](https://github.com/nayanjaiswal1/kit/commit/b110f0bd70b951de21b1c387eb875729f83854ae))

## [0.4.0](https://github.com/nayanjaiswal1/kit/compare/v0.3.0...v0.4.0) (2026-12-04)


### Features

* llm, metrics, storage, shared web components; stronger db ([#5](https://github.com/nayanjaiswal1/kit/issues/5)) ([abd5cbb](https://github.com/nayanjaiswal1/kit/commit/abd5cbb511c328d725ed3f04128253aff7ae5c16))

## [0.3.0](https://github.com/nayanjaiswal1/kit/compare/v0.2.0...v0.3.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* auth.HashToken and auth.RandomHex are removed (use authtoken.Hash / authtoken.RandomHex); Sessions.CreateCSRFToken returns only the token; authtoken and totp constructors no longer return errors.

### Features

* **access:** key-file output for Docker builds ([#2](https://github.com/nayanjaiswal1/kit/issues/2)) ([c783446](https://github.com/nayanjaiswal1/kit/commit/c783446abed46ca4e18f78ea793b9e448a15ba85))
* shared auth primitives, middleware, limiter, SSRF guard and mailer ([#3](https://github.com/nayanjaiswal1/kit/issues/3)) ([9f3e768](https://github.com/nayanjaiswal1/kit/commit/9f3e768c5dd480596dfb475615a47fa01387c12c))
