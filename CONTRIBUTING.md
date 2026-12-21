# Contribution Guidelines

<details><summary>Table of Contents</summary>

- [Contribution Guidelines](#contribution-guidelines)
  - [Introduction](#introduction)
  - [Issues](#issues)
    - [How to Report Issues](#how-to-report-issues)
    - [Types of Issues](#types-of-issues)
    - [Using Issue and PR Templates](#using-issue-and-pr-templates)
    - [Discuss Your Design Before Implementation](#discuss-your-design-before-implementation)
  - [Building trackd](#building-trackd)
    - [Prerequisites](#prerequisites)
    - [Local Development](#local-development)
  - [Dependencies](#dependencies)
  - [Project Structure](#project-structure)
  - [Styleguide](#styleguide)
  - [Testing](#testing)
  - [Code Review](#code-review)
    - [Pull Request Format](#pull-request-format)
    - [PR Title and Summary](#pr-title-and-summary)
    - [Labels](#labels)
    - [Breaking PRs](#breaking-prs)
    - [Maintaining Open PRs](#maintaining-open-prs)
    - [Getting PRs Merged](#getting-prs-merged)
    - [Commit Messages](#commit-messages)
  - [Documentation](#documentation)
  - [API Guidelines](#api-guidelines)
    - [When to Use What HTTP Method](#when-to-use-what-http-method)
    - [Requirements for API Routes](#requirements-for-api-routes)
  - [Developer Certificate of Origin (DCO)](#developer-certificate-of-origin-dco)
  - [Maintainers](#maintainers)
  - [Versions](#versions)

</details>

## Introduction

First off, thank you for considering contributing to trackd! It's people like you that make trackd such a great tool.

This document explains how to contribute changes to the trackd project. It assumes you have a working Go development environment set up.

Security issues must **not** be reported in public issues. Use [GitHub private vulnerability reporting](https://github.com/vivasoft-ltd/trackd/security/advisories/new) as described in the [Security Policy](SECURITY.md).

Questions belong in [GitHub Discussions](https://github.com/vivasoft-ltd/trackd/discussions); see [SUPPORT.md](SUPPORT.md).

## Issues

### How to Report Issues

Please search the issues on the issue tracker with a variety of related keywords to ensure that your issue has not already been reported.

If your issue has not been reported yet, [open an issue](https://github.com/vivasoft-ltd/trackd/issues/new/choose) and answer the questions so we can understand and reproduce the problematic behavior.

Please write clear and concise instructions so that we can reproduce the behavior — even if it seems obvious. The more detailed and specific you are, the faster we can fix the issue.

Please follow the guidelines described in [How to Report Bugs Effectively](http://www.chiark.greenend.org.uk/~sgtatham/bugs.html) for your report.

Please be kind and respectful to everyone involved. trackd is free to use, and the community provides support on a best-effort basis.

### Types of Issues

Typically, issues fall into one of the following categories:

| Type | Description |
|------|-------------|
| `bug` | Something in the service behaves unexpectedly |
| `security issue` | Bug with serious implications such as data leakage. **Do not file publicly**: follow [SECURITY.md](SECURITY.md) instead |
| `feature` | Completely new functionality. Describe in enough detail that anyone can understand how it should be implemented |
| `enhancement` | An existing feature should get an upgrade |
| `refactoring` | Parts of the code base don't conform with other parts and should be changed to improve maintainability |

### Using Issue and PR Templates

This project provides GitHub templates to standardize reporting and contributions:

| Template | Location | Purpose |
|----------|----------|---------|
| Bug Report | `.github/ISSUE_TEMPLATE/bug_report.yml` | Report bugs with structured fields for component, environment, steps to reproduce |
| Feature Request | `.github/ISSUE_TEMPLATE/feature_request.yml` | Suggest features with problem statement, proposed solution, and category |
| Pull Request | `.github/PULL_REQUEST_TEMPLATE.md` | What and why, how it was tested, and a short checklist |

When creating issues or PRs, these templates will automatically populate the form. Please fill them out completely to help maintainers understand and address your contribution efficiently.

### Discuss Your Design Before Implementation

We welcome submissions! If you want to change or add something, please let everyone know what you're working on — [file an issue](https://github.com/vivasoft-ltd/trackd/issues/new/choose) or comment on an existing one before starting your work!

Significant changes such as new features must go through the change proposal process before they can be accepted. This is mainly to save yourself the trouble of implementing it, only to find out that your proposed implementation has some potential problems.

Furthermore, this process gives everyone a chance to validate the design, helps prevent duplication of effort, and ensures that the idea fits inside the goals for the project.

**Pull requests should not be the place for architecture discussions.**

## Building trackd

### Prerequisites

- Go: the version in [`go.mod`](go.mod) (`.go-version` pins the patch release for version managers)
- Docker with Compose v2
- Make
- [golangci-lint](https://golangci-lint.run/welcome/install/) v2, for `make lint` and `make fmt`

### Local Development

```bash
# Full stack in Docker: TimescaleDB, KeyDB, migrations and the server on :8989
cp deploy/docker/.env.example deploy/docker/.env
sed -i "s/^APP_KEY=.*/APP_KEY=$(openssl rand -hex 32)/" deploy/docker/.env
make dev-up

# Or run only the dependencies in Docker and the server from source
./deploy/docker/compose.sh up -d --db --cache
APP_CONFIG=config/default_config.yaml go run . migrate
APP_KEY=$(openssl rand -hex 32) make run
```

`make help` lists every target. For the full stack deployment, see [DEPLOY.md](docs/DEPLOY.md) for an overview and [ARCHITECTURE_DOCKER.md](docs/ARCHITECTURE_DOCKER.md) for Docker Compose.

## Dependencies

Go dependencies are managed using [Go Modules](https://go.dev/cmd/go/#hdr-Module_maintenance). You can find more details in the [go mod documentation](https://go.dev/ref/mod).

Pull requests should only modify `go.mod` and `go.sum` where it is related to your change, be it a bugfix or a new feature. Apart from that, these files should only be modified by Pull Requests whose only purpose is to update dependencies.

The `go.mod`, `go.sum` update needs to be justified as part of the PR description, and must be verified by the reviewers to always reference an existing upstream commit.

Prefer the standard library. A new dependency needs a reason in the PR: what it does that the standard library or an existing dependency does not, and that it is maintained. Dependabot opens grouped update PRs weekly, and CI runs `govulncheck` on every PR.

## Project Structure

trackd is a single Go service with a layered layout. The [Developer Guide](docs/DEVELOPER.md) explains each package, and the [ADRs](docs/adr/README.md) explain why it is built this way.

| Component | Purpose |
|-----------|---------|
| `cmd/` | Server entrypoint and database migrations |
| `config/` | Configuration loading and constants |
| `internal/domain/` | Core types (entities, pagination) and domain errors |
| `internal/` | Implementation details (client, repository, server, service, worker) |
| `deploy/` | Docker Compose deployment manifests |
| `docs/` | API, deployment, developer docs and [ADRs](docs/adr/README.md) |

```
trackd/
├── cmd/
│   ├── migrations/    # SQL migration files
│   ├── migrate.go     # Database migration command
│   ├── logger.go      # slog setup
│   └── server.go      # HTTP server command
├── config/
│   ├── config.go      # Configuration loading
│   ├── consts.go      # Application constants
│   └── default_config.yaml
├── internal/
│   ├── client/        # Opens PostgreSQL and KeyDB connections
│   ├── domain/        # Entities, pagination and domain errors
│   ├── repository/    # PostgreSQL repos, KeyDB ping queue and bus, member cache
│   ├── server/        # HTTP handlers, middleware and request validation
│   ├── service/       # Business logic and the live ping tracker
│   └── worker/        # Background workers (ping writer)
├── deploy/
│   └── docker/        # Docker Compose files
├── docs/
│   └── adr/           # Architecture Decision Records
├── main.go            # root command, version
├── Dockerfile
├── Makefile
└── go.mod
```

## Styleguide

Run this before you push; it is what CI checks:

```bash
make fmt     # gofumpt + goimports
make check   # go vet, golangci-lint, tests with -race
```

The linters are configured in [`.golangci.yml`](.golangci.yml). Fix findings rather than silencing them. If a `//nolint` is really needed, name the linter and give the reason: `//nolint:gosec // the operator chooses the config path`.

Beyond [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), this project has a few conventions of its own. They are listed in the [Developer Guide](docs/DEVELOPER.md#rules-we-follow), with the reasons in the [ADRs](docs/adr/README.md). In short:

- Declare interfaces where they are used, with only the methods used.
- Pass `ctx` as the first parameter through every layer that does I/O.
- Wrap errors with `%w`; wrap a `domain.Err*` when it should change the HTTP status; log an error once, at the boundary.
- Write table-driven tests with small fakes; inject time and IDs instead of calling `time.Now` directly.

## Testing

Before submitting a pull request, run all tests to make sure your changes don't cause a regression elsewhere.

| Command | Description |
|---------|-------------|
| `make test` | Run all unit tests |
| `make test-race` | Run unit tests with the race detector (CI does this) |
| `make cover` | Run tests with coverage and print the total |
| `make lint` | Run golangci-lint |
| `make vuln` | Scan dependencies for known vulnerabilities |
| `make check` | vet + lint + race tests |

Unit tests do not need Docker: every layer is tested with fakes. New code needs tests in the same style. Integration tests against real TimescaleDB and KeyDB are on the [roadmap](ROADMAP.md); until then, check changes to SQL or KeyDB scripts by hand against `make dev-up` and say how in the PR.

## Code Review

### Pull Request Format

Please try to make your pull request easy to review for us. For that, please read the [*Best Practices for Faster Reviews*](https://github.com/kubernetes/community/blob/261cb0fd089b64002c91e8eddceebf032462ccd6/contributors/guide/pull-requests.md#best-practices-for-faster-reviews) guide.

Key points:

- **Make small pull requests.** The smaller, the faster to review and the more likely it will be merged soon.
- **Don't make changes unrelated to your PR.** Maybe there are typos on some comments, maybe refactoring would be welcome on a function... but if that is not related to your PR, please make *another* PR for that.
- **Split big pull requests into multiple small ones.** An incremental change will be faster to review than a huge PR.
- **Allow edits by maintainers.** This way, the maintainers will take care of merging the PR later on instead of you.

### PR Title and Summary

In the PR title, describe the problem you are fixing, not how you are fixing it. Use the first comment as a summary of your PR. In the PR summary, you can describe exactly how you are fixing this problem.

Keep this summary up-to-date as the PR evolves.

If your PR closes some issues, you must note that in a way that both GitHub understands:

```text
Fixes #<ISSUE_NUMBER>
Closes #<ISSUE_NUMBER>
Resolves #<ISSUE_NUMBER>
```

Each issue that will be closed must stand on a separate line.

### Labels

PRs and issues should be labeled appropriately:

| Label Type | Purpose |
|------------|---------|
| `component/api`, `component/repository`, `component/worker` | Which component is affected |
| `type/bug`, `type/feature`, `type/enhancement` | Type of change |
| `priority/high`, `priority/medium`, `priority/low` | Urgency |
| `breaking` | Contains breaking changes |
| `needs-review` | Ready for review |
| `wip` | Work in progress |

### Breaking PRs

#### What is a Breaking PR?

A PR is breaking if it meets one of the following criteria:

- It changes API output in an incompatible way for existing users
- It removes a setting that an admin could previously set (i.e. via config)
- An admin must do something manually to restore the old behavior
- It changes database schema in a non-backwards-compatible way

#### How to Handle Breaking PRs?

If your PR has a breaking change, you must add two things to the summary of your PR:

1. A reasoning why this breaking change is necessary
2. A `BREAKING` section explaining in simple terms how this PR affects users and how to mitigate these changes:

> **Example:**
>
> ## ⚠️ BREAKING ⚠️
>
> This PR changes the `/api/v1/device` response format.
>
> **Before:**
> ```json
> { "id": "123", "name": "Device" }
> ```
>
> **After:**
> ```json
> { "data": { "id": "123", "name": "Device" } }
> ```
>
> **Migration:** Update clients to access `response.data` instead of `response` directly.

Breaking PRs will not be merged as long as these requirements are not met.

### Maintaining Open PRs

The moment you create a non-draft PR or convert a draft PR to a non-draft PR is the moment code review starts for it.

Once that happens:
- **Do not rebase or squash your branch** as it makes it difficult to review the new changes
- **Merge the base branch into your branch** only when you really need to (i.e., because of conflicting changes)
- This reduces unnecessary CI runs

Don't worry about merge commits messing up your commit history as every PR will be squash merged.

### Getting PRs Merged

Changes to trackd must be reviewed before they are accepted — no matter who makes the change.

We require:
- At least **one approval** from a maintainer for most PRs
- At least **two approvals** for breaking changes or significant features
- All CI checks must pass
- No unresolved conversations

### Commit Messages

Write clear, concise commit messages. We follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <description>

[optional body]

[optional footer(s)]
```

**Types:**
- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation only changes
- `style`: Changes that do not affect the meaning of the code
- `refactor`: A code change that neither fixes a bug nor adds a feature
- `perf`: A code change that improves performance
- `test`: Adding missing tests or correcting existing tests
- `chore`: Changes to the build process or auxiliary tools

**Examples:**
```
feat(ping): add support for batch GPS updates
fix(history): resolve race condition in concurrent queries
docs(readme): update deployment instructions
refactor(id): simplify device validation logic
```

## Documentation

If you add a new feature or change an existing aspect of trackd, the documentation for that feature must be created or updated.

Documentation locations:
- `README.md` - Project overview and quick start
- `docs/` directory for deployment and architecture docs:
  - [DEVELOPER.md](docs/DEVELOPER.md) - Architecture, code patterns, and development guidelines
  - [API.md](docs/API.md) - API endpoint documentation
  - [DEPLOY.md](docs/DEPLOY.md) - Deployment overview
  - [ARCHITECTURE_DOCKER.md](docs/ARCHITECTURE_DOCKER.md) - Docker Compose setup
- `docs/api.http` - API request examples (for REST clients)

## API Guidelines

### When to Use What HTTP Method

| Method | Use Case | Success Status |
|--------|----------|----------------|
| `GET` | Retrieve resource(s) | `200 OK` |
| `POST` | Create new resource | `201 Created` |
| `PUT` | Replace/assign existing resource | `200 OK` or `204 No Content` |
| `PATCH` | Partially update existing resource | `200 OK` |
| `DELETE` | Remove resource | `204 No Content` |

### Requirements for API Routes

All API routes must:

1. **Validate inputs** in `internal/server/request.go`. Invalid input returns `400 Bad Request` with the reason in `error`.
2. **Return errors through `respondError`** in `internal/server/response.go`, so status codes and logging stay consistent (see [ADR 0002](docs/adr/0002-domain-errors-mapped-once.md)).
3. **Paginate lists**: with a `pagination.limit` (bounded) and a cursor for time-ordered data.
4. **Be documented** in [docs/API.md](docs/API.md) and [docs/api.http](docs/api.http) in the same PR.

Successful responses return the resource itself as JSON. Errors use one shape:

```json
{
  "msg": "invalid request",
  "error": "validation error: lat must be between -90 and 90"
}
```

`error` is only present for `400` responses; other errors carry only `msg`, so internal details never reach clients.

## Developer Certificate of Origin (DCO)

We consider the act of contributing to the code by submitting a Pull Request as the "Sign off" or agreement to the certifications and terms of the [DCO](https://developercertificate.org/) and [Apache 2.0 license](LICENSE).

No further action is required. You can also decide to sign off your commits by adding the following line at the end of your commit messages:

```
Signed-off-by: Your Name <your.email@example.com>
```

If you set the `user.name` and `user.email` Git config options, you can add the line to the end of your commits automatically with `git commit -s`.

We assume in good faith that the information you provide is legally binding.

## Maintainers

To make sure every PR is checked, we have maintainers. Every PR **must** be reviewed by at least one maintainer before it can get merged.

A maintainer should be a contributor who has:
- Contributed at least 4 accepted PRs
- Demonstrated understanding of the codebase
- Shown commitment to the project's quality standards

For security reasons, maintainers should:
- Use 2FA for their accounts
- If possible, provide GPG signed commits

## Versions

trackd uses semantic versioning (`MAJOR.MINOR.PATCH`):

- **MAJOR**: Incompatible API changes
- **MINOR**: New functionality in a backwards-compatible manner
- **PATCH**: Backwards-compatible bug fixes

The `main` branch is the development branch. A release is a `vX.Y.Z` tag on `main`; pushing the tag builds and publishes the container image to `ghcr.io/vivasoft-ltd/trackd` and creates a GitHub Release from the matching [CHANGELOG](CHANGELOG.md) section. Add a line under `[Unreleased]` in the CHANGELOG for every user-visible change.

All PRs to every branch must be reviewed and must pass automatic tests before merging.

---

Thank you for contributing to trackd! 🚀

