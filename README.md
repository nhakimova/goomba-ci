# Goomba CI (github, gitlab, drone)

Build Go projects with Goomba across platforms and architectures, including CGO builds, without installing Go.

## Usage

```yaml
name: Build

on:
  push:

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: ./
        with:
          source-dir: .
          platforms: linux,macos,windows
          arch: x64,arm64
          cgo-enabled: true
```

## Inputs

- `source-dir`: Path to the Go module to build. Defaults to `.`.
- `platforms`: Comma-separated list of platforms: `linux`, `macos`, `windows`.
- `arch`: Comma-separated list of architectures: `x64`, `arm64`.
- `cgo-enabled`: Enable CGO support. Defaults to `false`.
- `go-args`: Additional Go build args passed via `--go-args`.

Goomba is always executed with `--no-tui` for CI-friendly output.

## Output

Artifacts are placed under:

```
<source-dir>/dist/<platform>/<arch>/<binary>
```

## GitLab CI (Docker Image)

Build and publish the Docker image first, then use it in GitLab CI. Example:

```yaml
stages:
	- build

build:
	stage: build
	image: ghcr.io/<owner>/goomba-ghaction:latest
	variables:
		GOOMBA_SOURCE_DIR: .
		GOOMBA_PLATFORMS: linux,macos,windows
		GOOMBA_ARCH: x64,arm64
		GOOMBA_CGO_ENABLED: "true"
	script:
		- /entrypoint.sh
```

## Drone CI (Docker Image)

Drone runs steps in Docker containers. Example:

```yaml
kind: pipeline
type: docker
name: build

steps:
	- name: goomba
		image: ghcr.io/Mindgamesnl/goomba-ci:latest
		environment:
			GOOMBA_SOURCE_DIR: .
			GOOMBA_PLATFORMS: linux,macos,windows
			GOOMBA_ARCH: x64,arm64
			GOOMBA_CGO_ENABLED: "true"
		commands:
			- /entrypoint.sh
```

### Docker image inputs

Set these environment variables in GitLab/Drone:

- `GOOMBA_SOURCE_DIR` (default: `.`)
- `GOOMBA_PLATFORMS` (default: `linux,macos,windows`)
- `GOOMBA_ARCH` (default: `x64,arm64`)
- `GOOMBA_CGO_ENABLED` (default: `false`)
- `GOOMBA_GO_ARGS` (default: empty)

The container always runs Goomba with `--no-tui`.

## Docker publishing (GitHub)

This repo includes a workflow that builds and pushes the Docker image to GHCR on every push to `main` and on version tags like `v1.2.3`:

- Workflow: [.github/workflows/docker-publish.yml](.github/workflows/docker-publish.yml)
- Image name: `ghcr.io/Mindgamesnl/goomba-ci`

Make sure the repository visibility and GHCR package permissions allow publishing with `GITHUB_TOKEN`.
