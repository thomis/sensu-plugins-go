# Changelog

All notable changes will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/)
and this project adheres to [Semantic Versioning](http://semver.org/).

## [2.79.0] - 2027-01-02

### Added

- Credentials from the environment, so that a password no longer has to be an argument (where every user of the machine can read it while the check runs): when `--user`/`--username` or `--password` is not given, the check reads `PGUSER`/`PGPASSWORD` (check-postgres, check-postgres-query), `ORACLE_USERNAME`/`ORACLE_PASSWORD` (check-oracle-ping, check-oracle-query, check-oracle-validity; single connection, not `--file`), `HTTP_USERNAME`/`HTTP_PASSWORD` (check-http, check-http-json) or `RABBITMQ_USER`/`RABBITMQ_PASSWORD` (check-rabbitmq). An option on the command line always wins; checks that pass their credentials as options work as before

### Changed

- check-mysql-ping, check-mysql-processes: `MYSQL_USER` and `MYSQL_PASSWORD` are read after the options instead of being their default, so `--help` no longer prints the password from the environment. What they do is unchanged

## [2.78.0] - 2027-01-01

### Added

- check-chrony: asks chrony whether the system clock is synchronised, alerts when the last update from the time source is too old (warning after 1 hour, critical after 2 hours) and optionally when the clock is too far off

## [2.77.0] - 2026-12-20

### Changed

- A check that cannot do its work (connection refused, timeout, error) exits with 2 (critical) instead of 3 (unknown): a service that is down is critical. The output still starts with `ERROR:`

## [2.76.0] - 2026-12-10

### Changed

- Update dependencies (go 1.27.5)

## [2.75.0] - 2026-11-28

### Changed

- Update dependencies

## [2.74.0] - 2026-11-10

### Changed

- Update dependencies (go 1.27.4)
- Makefile: replace `tools_install` with `tools-install` (aligned with ikey.cloud/tools)

## [2.73.0] - 2026-11-10

### Changed

- Update dependencies

## [2.72.0] - 2026-10-20

### Changed

- Update dependencies (go 1.27.3)
 
## [2.71.0] - 2026-10-09

### Changed

- Update dependencies (go 1.27.2)

### Fixed

- CI lint: build staticcheck against the latest golang.org/x/tools so it can read Go 1.27.2 export data

## [2.70.0] - 2026-10-01

### Changed

- Update dependencies

## [2.69.1] - 2026-09-12

### Changed

- Update dependencies
 
## [2.69.0] - 2026-09-02

### Changed

- Update dependencies (go 1.27.1)

## [2.68.0] - 2026-08-22

### Added

- check-http: new option `-p, --pattern` with a regular expression the response body must match. Reports critical if the pattern is not found (e.g. to detect content changes on a page)

## [2.67.1] - 2026-08-20

### Changed

- Update dependencies

## [2.67.0] - 2026-08-19

### Changed

- Update dependencies (go 1.27.0)

## [2.66.0] - 2026-08-13

### Changed

- Update dependencies (go 1.26.6)

## [2.65.0] - 2026-08-11

### Changed

- Update dependencies
- 
## [2.64.0] - 2026-07-27

### Changed

- Update dependencies

## [2.63.0] - 2026-07-09

### Changed

- Update dependencies (go 1.26.5)

## [2.62.0] - 2026-06-28

### Changed

- Update dependencies

## [2.61.0] - 2026-06-18

### Added

- New `check-postgres-query` plugin: query-driven PostgreSQL check — a query (or stored function) returns a status (`ok`/`warn`/`warning`/`error`) and a message that map to the Sensu exit code. Inline (`-q`) or file (`--query-file`).
- New `pkg/dbquery` package holding the database-agnostic query/status logic shared by the query checks (query resolution, status mapping, batch aggregation).

### Changed

- Documented all database checks with READMEs (`check-postgres`, `check-mysql-ping`, `check-mysql-processes`, `check-redis`).
- Documented all application service checks with READMEs (`check-elasticsearch`, `check-nginx`, `check-postfix`, `check-postfix-queue`, `check-rabbitmq`).
- Documented all metrics plugins and event handlers with READMEs (`metrics-cpu`, `metrics-disk`, `metrics-memory`, `metrics-traffic`, `metrics-snmp`, `handler-slack`, `handler-elasticsearch`, `handler-hubot`, `handler-delete`).
- Separated pure logic from system/database I/O across several checks (`check-cpu`, `check-memory`, `check-uptime`, `check-ping`, `check-process`, `check-postgres`, `check-mysql-ping`, `check-mysql-processes`, `check-nginx`) and added focused unit tests, raising overall statement coverage from ~30% to over 41%.

### Fixed

- `check-postgres` and `check-mysql-ping` no longer panic when the server version banner cannot be parsed; they now return a clear error instead.

## [2.60.0] - 2026-06-17

### Added

- New `check-oracle-query` plugin: runs a custom SQL query or PL/SQL block (procedure/function) that returns a status (`ok`/`warn`/`warning`/`error`) and a message, mapping the status to the corresponding Sensu exit code. The query can be passed inline (`-q`) or from a file (`--query-file`). Batch mode (`-f`) runs the same query against multiple connections in parallel (worst-status-wins), consistent with `check-oracle-ping` and `check-oracle-validity`.

### Changed

- Refactored the Oracle checks (`check-oracle-ping`, `check-oracle-validity`, `check-oracle-query`) to separate database execution from connection handling and to inject the per-connection runner, substantially increasing unit-test coverage (mocked DB via `go-sqlmock`).

### Fixed

- Oracle batch mode no longer leaks goroutines when the overall timeout is reached (result channel is now buffered).

## [2.59.0] - 2026-06-17

### Fixed

- Build Linux release binaries for broad glibc compatibility. Pure-Go plugins are now linked statically (`CGO_ENABLED=0`), and the CGO-based Oracle plugins are built inside a Rocky Linux 8 (glibc 2.28) container. Release artifacts now run on older runtimes such as RHEL/Rocky 8 and AWS Fargate, fixing `GLIBC_2.xx not found` errors.

## [2.58.0] - 2026-06-12

### Changed

- Update dependencies

## [2.57.0] - 2026-06-02

### Changed

- Update dependencies (go 1.26.4)

## [2.56.3] - 2026-05-24

### Changed

- Update dependencies
 
## [2.56.2] - 2026-05-15

### Changed

- Update dependencies

## [2.56.1] - 2026-05-09

### Changed

- Update dependencies

## [2.56.0] - 2026-05-07

### Changed

- Update dependencies (go 1.26.3)

## [2.55.2] - 2026-05-01

### Changed

- Update dependencies

## [2.55.1] - 2026-04-11

### Changed

- There was a jump in the release which is now fixed
- Update dependencies

## [2.54.0] - 2026-04-08

### Changed

- Update dependencies (go 1.26.2)

## [2.53.0] - 2026-03-18

### Changed

- Update dependencies

## [2.52.0] - 2026-03-14

### Changed

- Update dependencies

## [2.51.0] - 2026-03-11

### Changed

- Update dependencies

## [2.50.0] - 2026-03-06

### Changed

- Update dependencies (go 1.26.1)

## [2.49.0] - 2026-03-04

### Changed

- Update dependencies
 
## [2.48.0] - 2026-02-19

### Changed

- Update dependencies
 
## [2.47.0] - 2026-02-10

### Changed

- Update dependencies (go 1.26.0)
- Align version numbering with GitHub releases
  
## [2.45.0] - 2026-02-03

### Changed

- Update dependencies
  
## [2.44.0] - 2026-01-30

### Changed

- Update dependencies

## [2.43.0] - 2026-01-15

### Changed

- Update dependencies (go 1.25.6)

## [2.42.0] - 2026-01-10

### Changed

- Update dependencies 

## [2.41.0] - 2025-12-17

### Changed

- Update dependencies 

## [2.40.0] - 2025-12-02

### Changed

- Update dependencies (go 1.25.5)

## [2.39.1] - 2025-11-20

### Changed

- Update dependencies

## [2.39.0] - 2025-11-05

### Changed

- Update dependencies (go 1.25.4)

## [2.38.1] - 2025-11-02

### Changed

- Update dependencies

## [2.38.0] - 2025-10-14

### Changed

- Update dependencies (go 1.25.3)

## [2.37.0] - 2025-10-08

### Changed

- Update dependencies (go 1.25.2)

## [2.36.0] - 2025-10-05

### Changed

- Update dependencies

## [2.35.0] - 2025-09-13

### Changed

- Update dependencies

## [2.34.0] - 2025-09-07

### Changed

- Update dependencies

## [2.33.1] - 2025-09-05

### Changed

- Update dependencies (godror 0.49.2)

## [2.33.0] - 2025-09-04

### Changed

- Update dependencies (go 1.25.1)

## [2.32.0] - 2025-09-02

### Changed

- Update dependencies

## [2.31.0] - 2025-08-20

### Changed

- Update dependencies

## [2.30.0] - 2025-08-13

### Changed

- Update dependencies (go 1.25.0)

## [2.29.0] - 2025-08-12

### Changed

- Check certificate refactoring and testing

## [2.28.0] - 2025-08-10

### Changed

- Update dependencies (go 1.24.6)

## [2.27.0] - 2025-07-08

### Changed

- Update dependencies (go 1.24.5)

## [2.26.0] - 2025-06-07

### Changed

- Update dependencies (go 1.24.4)

## [2.25.0] - 2025-05-07

### Changed

- Update dependencies (go 1.24.3)

## [2.24.0] - 2025-04-18

### Changed

- Update dependencies

## [2.23.0] - 2025-04-03

### Changed

- Update dependencies (go 1.24.2)

## [2.22.0] - 2025-04-01

### Changed

- Update dependencies

## [2.21.0] - 2025-03-27

### Changed

- Update dependencies

## [2.20.0] - 2025-03-07

### Changed

- Update dependencies (golang 1.24.1)

## [2.19.0] - 2025-02-18

### Changed

- Update dependencies
- Fix non-constant format string in call to fmt.Errorf

## [2.18.0] - 2025-02-12

### Changed

- Update dependencies (golang 1.24.0)

## [2.17.0] - 2025-02-04

### Changed

- Update dependencies (golang 1.23.6)

## [2.16.0] - 2025-01-17

### Changed

- Update dependencies (golang 1.23.5)

## [2.15.0] - 2024-12-03

### Changed

- Update dependencies (golang 1.23.4)

## [2.14.0] - 2024-11-24

### Changed

- Update dependencies

## [2.13.0] - 2024-11-07

### Changed

- Update dependencies (golang 1.23.3)

## [2.12.0] - 2024-10-02

### Changed

- Update dependencies (golang 1.23.2)

## [2.11.0] - 2024-09-07

### Changed

- Update dependencies (golang 1.23.1)

## [2.10.0] - 2024-08-30

### Changed

- Update dependencies
- Switch process package

## [2.9.0] - 2024-08-25

### Changed

- Update dependencies

## [2.8.0] - 2024-08-13

### Changed

- Update dependencies (golang 1.23.0)

## [2.7.1] - 2024-08-10

### Changed

- Update dependencies

## [2.7.0] - 2024-08-07

### Changed

- Update dependencies (plus golang 1.22.6)

## [2.6.0] - 2024-07-03

### Changed

- Update dependencies (golang 1.22.5)

## [2.5.0] - 2024-06-29

### Changed

- Update dependencies

## [2.4.0] - 2024-06-23

### Changed

- Update dependencies

## [2.3.0] - 2024-06-07

### Changed

- Update dependencies (golang 1.22.4)

## [2.2.0] - 2024-05-30

### Changed

- Update dependencies

## [2.1.0] - 2024-05-07

### Changed

- Update dependencies (golang 1.22.3)

## [2.0.0] - 2024-04-03

### Changed

- Update dependencies (golang 1.22.2)

## [1.9.0] - 2024-03-28

### Changed

- Update dependencies

## [1.8.0] - 2024-03-16

### Changed

- Update dependencies

## [1.7.0] - 2024-03-06

### Changed

- Update dependencies (golang 1.22.1)

## [1.6.0] - 2024-02-07

### Changed

- Update dependencies (golang 1.22.0)

## [1.5.0] - 2024-02-06

### Changed

- Update dependencies

## [1.4.0] - 2024-01-30

### Changed

- Update dependencies
- Build against macOS (ARM)

## [1.3.0] - 2024-01-22

### Changed

- Update dependencies

## [1.2.0] - 2024-01-09

### Changed

- Update to golang 1.21.6

## [1.1.0] - 2024-01-05

### Added

- Test for common package

### Changed

- Code refactorings

## [1.0.0] - 2024-01-05

### Changed

- Restructure project folders
- Update dependencies

## [0.41.0] - 2023-12-25

### Changed

- Update dependencies

## [0.40.0] - 2023-12-06

### Changed

- Update dependencies

## [0.39.0] - 2023-12-02

### Changed

- Update dependencies

## [0.38.0] - 2023-11-11

### Changed

- Update dependencies

## [0.37.0] - 2023-11-05

### Changed

- Update dependencies

## [0.36.0] - 2023-10-11

### Changed

- Update to golang 1.21.3
- Update dependencies

## [0.35.0] - 2023-10-06

### Changed

- Update to golang 1.21.2
- Update dependencies

## [0.34.0] - 2023-09-06

### Changed

- Update dependencies

## [0.33.0] - 2023-09-03

### Changed

- Update dependencies

## [0.32.0] - 2023-08-19

### Changed

- Update dependencies

## [0.31.0] - 2023-08-12

### Changed

- Update dependencies

## [0.30.0] - 2023-08-08

### Changed

- Update to golang 1.21.0
- Update dependencies

## [0.29.0] - 2023-08-02

### Changed
- Update dependencies

## [0.28.0] - 2023-07-11

### Changed
- Update dependencies

## [0.27.0] - 2023-06-06

### Changed
- Update dependencies

## [0.26.0] - 2023-05-27

### Changed
- Update dependencies

## [0.25.0] - 2023-05-07

### Changed
- Update dependencies

## [0.24.0] - 2023-04-16

### Changed
- Update dependencies

### Added
- Add linux arm version

## [0.23.0] - 2023-04-07

### Changed
- Update dependencies

## [0.22.0] - 2023-04-04

### Changed
- Update dependencies

## [0.21.0] - 2023-04-01

### Changed
- Update dependencies

## [0.20.0] - 2023-03-18

### Changed
- Update dependencies

## [0.19.0] - 2023-03-07

### Changed
- Update dependencies

## [0.18.0] - 2023-03-03

### Changed
- Update dependencies

## [0.17.0] - 2023-02-23

### Changed
- Update dependencies

## [0.16.0] - 2023-02-14

### Changed
- Update dependencies
- Update to golang 1.20.1

## [0.15.0] - 2023-02-11

### Changed
- Update dependencies

## [0.14.0] - 2023-02-04

### Changed
- Update dependencies

## [0.13.0] - 2023-02-02

### Changed
- Update dependencies

## [0.12.0] - 2023-01-07

### Changed
- Update dependencies

## [0.11.0] - 2022-12-08

### Changed
- Update to go 1.19.4
- Update dependencies

## [0.10.0] - 2022-12-03

### Changed
- Update dependencies

## [0.9.0] - 2022-11-20

### Changed
- Update dependencies

## [0.8.0] - 2022-11-03

### Changed
- Update to go 1.19.3

## [0.7.0] - 2022-10-06

### Changed
- Update to go 1.19.2

## [0.6.0] - 2022-10-01

### Changed
- Update dependencies

## [0.5.0] - 2022-09-11

### Changed
- Update dependencies

## [0.4.0] - 2022-09-07

### Changed
- Update golang 1.19.1
- Linting, testing, formatting and vulnerability checking

## [0.3.0] - 2022-09-03

### Changed
- Update dependencies

## [0.2.0] - 2022-07-29

### Added
- Use of GitHub actions for CI/CD
- Use of Dependabot to keep dependencies up to date
- Use of test and linter steps
- Support for 3 platforms (linux.amd64, darvin.arm64, darvin.amd64, but currently no oracle support for darwin.arm64)
- Use of Code Climate features
- Minor code changes based on go linter feedback

## [0.1.0] - 2021-10-02

With manual build pipeline.

### Added
- check-certificate
- check-http-json
- check-oracle-ping
- check-oracle-validity
- check-process
- check-uptime

## [0.0.1] - 2020-02-28

### Added

- Initial version based on fork from [nixwiz/sensu-plugins-go](https://github.com/nixwiz/sensu-plugins-go)
