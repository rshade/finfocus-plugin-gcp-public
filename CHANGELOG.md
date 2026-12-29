# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial plugin skeleton for finfocus-plugin-gcp-public (finfocus-spec v0.7.0)
- Basic plugin server implementation (Name, Supports RPC methods)
- Compute Engine instance cost estimation stub
- Cloud Storage and Cloud SQL stubs (not yet implemented)
- Full test coverage for plugin initialization and basic functionality
- Makefile with standard targets (build, test, lint, verify)
- golangci-lint configuration with strict linting
- CLAUDE.md with development guidance
- README.md with overview and quick start
- TASKS.md with dependency-ordered implementation roadmap
- Support for finfocus-spec v0.7.0 features:
  - cost_breakdown map field for cost component breakdown (P2.1a task added)
  - trace_id propagation on validation failures (P6.3 task added)
  - Placeholder for FOCUS 1.4 and cost allocation lineage features

## [0.1.0] - Planned

First stable release with working Compute Engine, Cloud Storage, and Cloud SQL cost estimation.
