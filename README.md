# Financial BI Backend

![coverage](https://gitlab.ecoex.ir/phinix/finance/backend/badges/main/coverage.svg)

- [Development Guide Lines](#development-guide-lines)
    - [Architecture Layers of the Project](#architecture-layers-of-the-project)
    - [Layer Directory Mapping](#layer-directory-mapping)
        - [Project Folder Structure](#project-folder-structure)
    - [Code Architecture](#code-architecture)
    - [Code Style](#code-style)
    - [Versioning](#versioning)
    - [Contributing](#contributing)
    - [Tests](#tests)
    - [Error Handling](#error-handling)
    - [Containers](#containers)
    - [Documentation](#documentation)
        - [Swagger](#swagger)
    - [Migration](#migration)
    - [Gorm Gen](#gorm-gen)
- [Packages](#layer-directory-mapping)
    - [Entrypoint](cmd/README.md)
    - [Dependency Injection](pkg/bootstrap/README.md)
    - [Web Server](pkg/api/README.md)
    - [Router](pkg/api/route/README.md)
    - [Middleware](pkg/api/middleware/README.md)
    - [Controller](pkg/api/controller/README.md)
    - [Logic](pkg/logic/README.md)
    - [Store](pkg/store/README.md)
    - [Model](pkg/model/README.md)

## Development Guide Lines

### Architecture Layers of the Project

![Go Backend Clean Architecture Diagram](https://github.com/amitshekhariitbhu/go-backend-clean-architecture/blob/main/assets/go-backend-arch-diagram.png?raw=true)

### Layer Directory Mapping

- [cmd/server](cmd/README.md) -> Entrypoint
- [pkg/bootstrap](pkg/bootstrap/README.md) -> Dependency Injection
- [pkg/api/server](pkg/api/README.md) -> Web Server
- [pkg/api/route](pkg/api/route/README.md) -> Router
- [pkg/api/middlerware](pkg/api/middlerware/README.md) -> Middleware
- [pkg/api/controller](pkg/api/controller/README.md) -> Controller
- [pkg/logic](pkg/logic/README.md) -> Logic
- [pkg/store](pkg/store/README.md) -> Store
- [pkg/model](pkg/model/README.md) -> Model

#### Project Folder Structure

```bash
.
├── .dockerignore
├── .gitignore
├── README.md
├── assets
│   └──
├── cmd
│   └── server
│       └── main.go
├── configs
│   ├── auth.conf
│   └── config.yaml
├── docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal
│   └──
├── migrations
│   └──
├── pkg
│   ├── api
│   │   ├── controller
│   │   │   ├── user.go
│   │   │   ├── user_test.go
│   │   │   .
│   │   │   .
│   │   │   .
│   │   │
│   │   ├── middleware
│   │   │   ├── middleware.go
│   │   │   └── skipper.go
│   │   ├── route
│   │   │   ├── route.go
│   │   │   .
│   │   │   .
│   │   │   .
│   │   │
│   │   └── server
│   │       └── server.go
│   ├── bootstrap
│   │   ├── bootstrap.go
│   │   ├── database.go
│   │   ├── log.go
│   │   └── log_test.go
│   ├── logic
│   │   ├── user.go
│   │   ├── user_test.go
│   │   .
│   │   .
│   │   .
│   │
│   ├── model
│   │   ├── README.md
│   │   ├── env.go
│   │   ├── error.go
│   │   ├── user.go
│   │   ├── user_test.go
│   │   .
│   │   .
│   │   .
│   │
│   └── store
│   │   ├── user.go
│   │   ├── user_test.go
│   │   .
│   │   .
│   │   .
│   │
├── go.mod
└── go.sum
```

### Code Architecture

Inspired by [Go Backend Clean Architecture](https://github.com/amitshekhariitbhu/go-backend-clean-architecture) with a few changes:

- Following changes are made to adaptability with the popular [Standard Go Project Layout](https://github.com/golang-standards/project-layout) repository.
    - Following directories are moved to the pkg directory: api, bootstrap, domain, repository, usecase.
    - Following directories are renamed:
        - domain -> model
        - repository -> store
        - usecase -> logic
- Configuration files are moved to the configs directory.
- Directories not specified by [Go Backend Clean Architecture](https://github.com/amitshekhariitbhu/go-backend-clean-architecture) are created according to [Standard Go Project Layout](https://github.com/golang-standards/project-layout).

### Code Style

Code is read much more often than it is written and therefore it is essential to be readable.

> _Note_: It can be advisable to break a rule when applying the rule would make the code less readable!

Code style is based on [Effective Go](https://go.dev/doc/effective_go).

Code style should be considered in all code reviews as essential and if possible be checked automatically.

The automatic code format tool used should be [gofmt](https://pkg.go.dev/cmd/gofmt).

### Versioning

The project versioning is based on [Semantic Versioning](https://semver.org/).

Each version is of form `MAJOR.MINOR.PATCH`

- _MAJOR_ version changes only when there are **backward incompatible** changes
- _MINOR_ version changes indicate added functionality which is **backward compatible**
- _PATCH_ version indicates bug fixes or other improvements with **complete backward compatibility**

Test versions are in form of `MAJOR.MINOR.PATCH-IDENTIFIER.NUM`, these versions **SHOULD NOT** be used in production.

- _IDENTIFIER_ is one of `alpha`, `beta`, `debug`, `rc` and indicates stage of test
- _NUM_ is a number (can also be separated by dot) and can be omitted if not needed

Examples of standard versions:

- `1.2.3`
- `2.0.0`
- `1.12.42`

Examples of test versions:

- `1.2.3-alpha`
- `2.0.0-rc.7`
- `1.12.42-debug.10.7`

All versions should be git tags.
Standard versions should only be tags on _master_ branch and should never be removed or changed.
Test versions can be on any branch, it is advised not to remove or change them but they can be removed or changed if needed.

### Contributing

All contributions to source should use [GitLab Flow](https://docs.gitlab.com/ee/topics/gitlab_flow.html) and they should all be through merge-requests (even small bug fixes) and all merge-requests should be reviewed and merged by someone else.

In summery:

- For each feature or bug fix, a separate branch should be created (and removed when merge-request is merged)
- If there is a big feature change (which takes a lot time) a separate branch should be created (and rebase regularly with master branch) and finally merged with master
- Each version is released from master branch (by tags), if any hot-fix is needed, a separate branch should be created from tag and the fix should be applied on master then cherry-picked in version branch

Git commit messages should reflect what they do in imperative mood as described
[How to Write a Git Commit Message](https://chris.beams.io/posts/git-commit/),
[Commit Guidelines](https://www.git-scm.com/book/en/v2/Distributed-Git-Contributing-to-a-Project#_commit_guidelines) or
[Writing good commit messages](https://github.com/erlang/otp/wiki/writing-good-commit-messages)

### Tests

Tests are the **most important** part of development and are considered critical for merge requests to be accepted.

Tests are grouped in unit tests, integration tests and scenario tests

- For each feature there should be enough tests to test all possible configurations and outcomes of that feature
- For each bug fix there should be a test which shows the fixed bug (which fails on previous version but passes with fixed code)
- Each test should also include failures too and not just success paths
- Any merge-request which removes or comments some part of test will be rejected, if any behavior changes, the tests should be changed and never removed
- All tests are run in pipeline and if any test fails, the merge-request will be automatically rejected
- All unit tests should contain mocks for dependant parts (and no unit should be skipped in tests because of dependency)

### Error Handling

Whole system should be **[fail-fast](https://www.martinfowler.com/ieeeSoftware/failFast.pdf)** meaning it should crash on init if any misconfiguration happens.
To this end all functions defined for bootstraping should call go panic function.

On the contrast the runtime should be **[fail-safe](http://www.codingthearchitecture.com/2010/03/23/fail_safe.html)** and so all functions which might run into errors should return error as last returning parameter.

### Containers

The whole project should be released as docker containers (defined in `Dockerfile`) and all dependencies should be specified within Dockerfile and it should be self-runnable without any modifications.

Any modifications for running environment should be reflected through files mounted inside docker (default files should exist) and all recommended paths for mounting should be documented.

All integration and system tests should be docker aware so they can be run on production docker the same as they run on test versions.

Docker containers should be as minimal as possible (and all unnecessary files be removed) to make it easily distributed and it is important to keep it small size.

### Documentation

The whole code including (but not limited to) module names, function names, variable names, used logics should be self-documenting to make it unnecessary to document everything ([This](https://kislayverma.com/programming/how-to-write-self-documenting-code/) gives some nice advice)

Any redundant comments should be avoided and comments should say _why_ not _how_. (see [here](https://blog.codinghorror.com/code-tells-you-how-comments-tell-you-why/) for a good advice)

Any code which needs some thinking to be understood should have comments describing it.

#### Swagger

We are using [echo-swagger](https://github.com/swaggo/echo-swagger)

After adding new api you should add comments to that api based on [swag](https://github.com/swaggo/swag#declarative-comments-format)

Then to update the swagger file should run "swag init -g cmd/main.go" (run this command in user directory)

*Note:* We should always make swag comments look like [doc comment](https://tip.golang.org/doc/comment) and use `swag fmt` to ensure consistent formatting between `swag fmt` and `go fmt`

### Migration

Migrations are generated via [Atlas](https://github.com/ariga/atlas-provider-gorm) in standalone mode.

To use the Atlas commands you can follow below instructions. Replace the {name} with the migration file name. Migration file names must use lower snake case characters.

``` bash
# Install atlas
curl -sSf https://atlasgo.sh | sh

# Install atlas SDK in your project
go get ariga.io/atlas-go-sdk

# Generate an empty migration file.
atlas migrate new --env gorm {name}

# Auto generate a migration file from gorm models.
atlas migrate diff --env gorm {name}

# Regenerate the hash.
atlas migrate hash --env gorm
```

To apply migration use [golang-migrate](https://github.com/golang-migrate/migrate/blob/master/cmd/migrate/README.md).

``` bash
# Install golang-migrate
curl -L https://packagecloud.io/golang-migrate/migrate/gpgkey | sudo apt-key add -
sudo sh -c 'echo "deb https://packagecloud.io/golang-migrate/migrate/ubuntu/ $(lsb_release -sc) main" > /etc/apt/sources.list.d/migrate.list'
sudo apt-get update
sudo apt-get install -y migrate

# Apply migrations
migrate -source file://migrations -database "postgres://{username}:{password}@{host}:{port}/{database}?sslmode=disable&x-no-lock" up
```

### Gorm Gen

[Gen Document](https://gorm.io/gen/index.html).

For Generate files please run this command.

``` bash
# Generate query and swagger files
go generate ./...
```

### Generate code with openapi-generator-cli

API code are generated with the followin command using [openapi-generator](https://openapi-generator.tech/docs/installation)

``` bash
# Validate the docs
openapi-generator-cli validate -i openapi.yaml

# Generate Golang codes
openapi-generator-cli generate -i ./assets/openapis/zibal.yaml -g go -p enumClassPrefix=true -p packageName=zibal --git-repo-id=zibal --git-user-id=user -o ../zibal
```
