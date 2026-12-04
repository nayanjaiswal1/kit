# Changelog

## [0.4.0](https://github.com/nayanjaiswal1/kit/compare/v0.3.0...v0.4.0) (2026-12-04)


### Features

* llm, metrics, storage, shared web components; stronger db ([#5](https://github.com/nayanjaiswal1/kit/issues/5)) ([abd5cbb](https://github.com/nayanjaiswal1/kit/commit/abd5cbb511c328d725ed3f04128253aff7ae5c16))

## [0.3.0](https://github.com/nayanjaiswal1/kit/compare/v0.2.0...v0.3.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* auth.HashToken and auth.RandomHex are removed (use authtoken.Hash / authtoken.RandomHex); Sessions.CreateCSRFToken returns only the token; authtoken and totp constructors no longer return errors.

### Features

* **access:** key-file output for Docker builds ([#2](https://github.com/nayanjaiswal1/kit/issues/2)) ([c783446](https://github.com/nayanjaiswal1/kit/commit/c783446abed46ca4e18f78ea793b9e448a15ba85))
* shared auth primitives, middleware, limiter, SSRF guard and mailer ([#3](https://github.com/nayanjaiswal1/kit/issues/3)) ([9f3e768](https://github.com/nayanjaiswal1/kit/commit/9f3e768c5dd480596dfb475615a47fa01387c12c))
