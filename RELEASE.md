Release procedure
=================

This document describes how to release a new version of sabakan.

Versioning
----------

Sabakan has two kind of versions: _API version_ and _schema version_.

API version should follow [semantic versioning 2.0.0][semver] to choose the new version number.
It is also used for archive versions.

Schema version is a positive integer.  It must be incremented when some data format has been changed.

Increment schema version
------------------------
When a backward-incompatible change in the data structure which is stored in etcd is to be merged to `main`, the schema version must be incremented
and conversion from old schema need to be implemented.

1. Increment `SchemaVersion` in [version.go](./version.go) by 1.
2. Increment schema version at the top of [docs/schema.md](./docs/schema.md) by 1.
3. Add conversion method from old schema.  Example: [models/etcd/convert2.go](./models/etcd/convert2.go).
4. Call the conversion method from `driver.Upgrade` defined in [models/etcd/schema.go](./models/etcd/schema.go).

Release a new version
---------------------

1. Update the [VERSION](VERSION) file with a new version
   without the "v" prefix.
2. Create a pull request and merge it into `main`.

The [release workflow](.github/workflows/release.yaml)
automatically publishes container images, creates a Git
tag, and creates a GitHub release with generated release notes.

For a stable release, both `X.Y.Z` and `X.Y` image tags
are published. For a pre-release, only the full version
tag is published.

Wait until the previous release has completed before
updating VERSION again.

If the release workflow fails, re-run it after resolving
the cause. If a Git tag exists without a GitHub release,
manual recovery is required.

See [GitHub Releases](https://github.com/cybozu-go/sabakan/releases)
for the release history.

[semver]: https://semver.org/spec/v2.0.0.html
