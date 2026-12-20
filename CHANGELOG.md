# Changelog

All notable changes to this fork are documented here. Format loosely follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Unreleased

### Added
- Documented `dremio_user` creation: the example now shows creating a user with an
  ephemeral `initial_password_wo` next to the import flow, and the `name`
  description no longer says the user must already exist.
- `dremio_user` can create a local Community Edition account with an
  `initial_password_wo` write-only attribute. Passwords never enter plan or
  state; permissions stay independently managed.
- `dremio_user` destroy now deletes the account through the legacy
  `DELETE /apiv2/user/{name}?version=<tag>` endpoint (`/api/v3` has no DELETE and
  SQL `DROP USER` is Enterprise-only). Deletion is refused while the user is
  still a member of any role (implicit PUBLIC excluded); grants and ownership are
  not enumerable per principal and must be destroyed first. A missing account is
  treated as already deleted and an identity mismatch is refused.
- `dremio_ownership`: stable target import, explicit adoption and in-place
  USER/ROLE owner transfer with policy OCC. Live ownership destroy is refused;
  only proven-deleted namespace IDs permit exact ownership-only cleanup.
  Existing ownership requires import. SYSTEM ownership and bootstrap are unsupported.
  Isolated OpenTofu acceptance covers import, transfer, no-op and safe cleanup.
- `dremio_grant`: one explicit concrete privilege per stable object/principal
  tuple, canonical import key and OCC. Delete leaves other/inherited access intact.
  ALL, bulk grants, ownership and versioned refs are unsupported.
  Isolated OpenTofu acceptance covers mixed role/membership/grant lifecycle.
- `dremio_role_membership`: manage one explicit USER/ROLE assignment by stable
  IDs, canonical import key and policy OCC; no bulk replacement or name adoption.
  Server reuses cycle/last-active-ADMIN guards. OpenTofu fixture acceptance
  covers dependency-ordered create/destroy, import and repeated no-op plans.
- RBAC resources serialize read-modify-write mutations within one provider
  client; external writers still produce policy OCC conflicts without auto-retry.
- Experimental `dremio_role` for the OSS RBAC fork: stable-ID import, create/read
  and OCC-protected non-cascading delete through `/api/v3/rbac/roles`.
  RBAC writes are never automatically retried; system roles cannot be mutated.
  Bootstrap is not yet managed by the provider; ownership is a separate resource.
- Isolated OpenTofu acceptance for role create, no-op plan, stable-ID import and
  destroy runs against a local HTTP fixture in CI; no live state or credentials.
- `dremio_user`: import existing local Community Edition users by UUID and
  manage profile metadata without storing passwords or changing permissions.
  Enterprise/external users are rejected.

### Changed
- Release artifacts are limited to `darwin_amd64`, `darwin_arm64`, `linux_amd64`,
  `linux_arm64` and `windows_amd64` (was 15 GOOS/GOARCH combinations incl. freebsd and
  32-bit). Already published versions keep all their archives.

### Fixed
- Read source metadata with `maxChildren=0` so import and refresh can succeed
  when listing datasets fails because the backing store is offline.
- `dremio_user` now reads `initial_password_wo` from resource configuration
  during create. OpenTofu removes write-only values from the plan by design;
  reading it from the plan previously rejected valid password input.
- Releases now ship `terraform-registry-manifest.json` (as `_manifest.json`, included in
  the signed `SHA256SUMS`) declaring protocol `6.0`; without it registry.opentofu.org
  advertised the provider as protocol `5.0` although it runs on terraform-plugin-framework.

### Added
- `dremio_source` now refuses to apply a metadata-impacting config change
  (anything Dremio's own `POST /apiv2/sources/isMetadataImpacting` flags -
  confirmed live to delete and rediscover every dataset under the source,
  silently dropping reflections/formats/permissions, with no warning at the
  API level) unless `DREMIO_ALLOW_METADATA_IMPACTING_CHANGE` is set in the
  environment running `tofu apply`.
- New `dremio_dataset` data source: resolves a dataset's current catalog id
  by path. Reference it from `dremio_raw_reflection`/`dremio_aggr_reflection`'s
  `dataset_id` instead of a hardcoded id so a reflection self-heals on the
  next `tofu apply` after an acknowledged metadata-impacting change, instead
  of being permanently orphaned against an id that no longer exists.
- `Importer` on `dremio_source`, so an existing source (e.g. created through
  the Dremio UI) can be brought under management with `tofu import` instead
  of being recreated.
- Unit tests for the GCS config mapping, the retry transport, and the
  not-found detection.
- CI workflow (`.github/workflows/ci.yml`): build, vet, test, and a docs
  drift check on every push/PR.
- Dependabot config for `gomod` and `github-actions`.
- Retrying HTTP transport (network errors, 429, 5xx) with capped exponential
  backoff, so a transient blip doesn't fail a whole `tofu apply`.

### Fixed
- `dremio_source` read no longer hard-fails when the source has been deleted
  out of band; it now clears the resource from state like other providers do,
  so the next plan proposes a recreate instead of erroring.
- `type` is validated against the set of source types this provider actually
  implements (`NAS`, `MSSQL`, `GCS`), instead of failing late and generically
  at apply time.
- `docs/` regenerated with `tfplugindocs`; it had never been updated since
  the initial scaffold and didn't reflect the real schema.
- `Makefile` fixed: `go test -i` (removed in Go 1.16), and `NAMESPACE`/
  `HOSTNAME`/`OS_ARCH` no longer hardcoded to the upstream repo and Windows.

## v0.5.0 - 2026-09-27
- Added `Importer` support for `dremio_source` (see Unreleased "Added" above;
  this was the first tagged release with it).

## v0.4.1 - 2026-09-27
- Release checksums are now GPG-signed with the `nitra` provider key
  registered at registry.opentofu.org.

## v0.4.0 - 2026-09-26
- Forked from [saltxwater/terraform-provider-dremio](https://github.com/saltxwater/terraform-provider-dremio).
- Added `GCS` support to `dremio_source` (`project_id`, `auth_mode`,
  `root_path`, `bucket_whitelist`, `async_enabled`, `caching_enable`,
  `cache_percent`, `client_email`, `client_id`, `private_key_id`,
  `secure_config.private_key`), matching `com.dremio.plugins.gcs.GCSConf` in
  dremio-oss.
- `go 1.16` -> `1.25.8`, `terraform-plugin-sdk/v2` `v2.4.4` -> `v2.40.1`, and
  the rest of the dependency graph bumped to clear known vulnerabilities.
