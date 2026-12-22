# Installation

madock is one file. You put it in a directory of its own, make it reachable as `madock`, and it
unpacks what it needs on the first run.

**Before you start** you need [Docker](https://docs.docker.com/get-docker/) with the Compose plugin,
running. Check both:

```bash
docker info
docker compose version
```

On Linux your user must be allowed to use Docker without `sudo`:
[Docker's own instructions](https://docs.docker.com/engine/install/linux-postinstall/).

## 1. Download

Take the file for your machine from the [Releases page](https://github.com/faradey/madock/releases).

| Machine | File |
|---|---|
| Mac, Apple Silicon (M1 and later) | `madock-darwin-arm64` |
| Mac, Intel | `madock-darwin-amd64` |
| Linux, x86_64 | `madock-linux-amd64` |
| Linux, ARM | `madock-linux-arm64` |
| Windows, inside WSL2 | `madock-linux-amd64` |

<details>
<summary>Check that the file is the one that was published</summary>

Every release carries `SHA256SUMS`. In the directory that holds both files:

```bash
shasum -a 256 --ignore-missing -c SHA256SUMS
```

</details>

## 2. Install

> **The binary needs a directory of its own.** It keeps its data next to itself: `docker/`,
> `scripts/`, `projects/`, `aruntime/`. Put the file into `~/.madock` and only a symlink into the
> system directory. These pages call that directory `<installation>`.

<details open>
<summary><b>macOS</b></summary>

```bash
mkdir -p ~/.madock
mv ~/Downloads/madock-darwin-arm64 ~/.madock/madock      # Intel: madock-darwin-amd64
chmod +x ~/.madock/madock
sudo mkdir -p /usr/local/bin
sudo ln -s ~/.madock/madock /usr/local/bin/madock
```

The binaries are signed and notarised by Apple. macOS checks that online: on a machine with no network
use the `.dmg` for your architecture from the same page. If macOS still blocks the file, allow it in
**System Settings → Privacy & Security → Open Anyway**.

</details>

<details>
<summary><b>Linux</b></summary>

```bash
mkdir -p ~/.madock
mv ~/Downloads/madock-linux-amd64 ~/.madock/madock       # ARM: madock-linux-arm64
chmod +x ~/.madock/madock
sudo ln -s ~/.madock/madock /usr/local/bin/madock
```

</details>

<details>
<summary><b>Windows</b></summary>

madock on Windows runs inside WSL2, as the Linux program it is there.

1. Install [WSL2](https://learn.microsoft.com/windows/wsl/install).
2. Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) with the WSL2 backend.
3. In the WSL2 terminal follow the Linux steps above.

Keep your projects on the Linux side, in `~/projects`, not under `/mnt/c`. Across that boundary files
are slow and change events do not arrive, so watchers do not notice your edits.

A `madock-windows-amd64.exe` is published too, but running madock natively on Windows is not supported
and not tested.

</details>

## 3. Check

Open a new terminal:

```bash
madock version
madock help
```

The first run unpacks `docker/` and `scripts/` into `~/.madock`. If the shell answers
`command not found`, the symlink is not in a directory of your `PATH`; `echo $PATH` lists them.

## Updating

Replace the file and rebuild the projects you work on:

```bash
mv ~/Downloads/madock-darwin-arm64 ~/.madock/madock
chmod +x ~/.madock/madock
madock version
madock rebuild          # in each project
```

Your projects and their settings are in `~/.madock/projects`, and an update keeps them. When a release renames a
setting, madock renames it in your files too, the project's own `.madock/` included, so `git status` may show it. What
changed in each version is in the [changelog](../CHANGELOG.md).

<details>
<summary>Building from source instead</summary>

You need `git` and [Go](https://go.dev/doc/install).

```bash
git clone https://github.com/faradey/madock.git ~/.madock
cd ~/.madock
go build -o madock .
sudo ln -s ~/.madock/madock /usr/local/bin/madock
```

If you are going to change madock itself, turn on the repository's hooks once with
`git config core.hooksPath .githooks`, and read [Testing](testing.md).

</details>

---

**Back:** [How madock works](how_it_works.md) · **Next:** [Your first project](first_project.md)

**Related:** [Bring an existing project](deployment-guide.md) · [Troubleshooting](troubleshooting.md) · [All pages](README.md)
