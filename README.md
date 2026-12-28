# Installation

```bash
curl -fsSL https://deals-api.metalogrom.com/cli | sh
```

```bash
curl -fsSL https://deals-api.metalogrom.com/cli | DEALS_VERSION=v0.1.0 DEALS_INSTALL_DIR=/usr/local/bin sh
```

# Dev

Set a dev server URL once per terminal session

```bash
export DEALS_API_URL=http://localhost:8787
```

Optionally you can unset dev server url if you want to keep using same terminal for working with prod

```bash
unset DEALS_API_URL
```

then run commands like

```bash
go run ./cmd/deals sell --content "used road bike, size M"
```

# Git push

```bash
git status
gofmt -l .     
gofmt -w . # if previous command shows

git add .
git commit -m "message"
git push
```

# Releasing

Check if codebase is healthy

```bash
git status # needs to be empty
gofmt -l .     
gofmt -w . # if previous command shows something  
go vet ./... 
go build -o deals ./cmd/deals
```

Get previous and add new tag

```bash
git describe --tags --abbrev=0

git tag -a v0.1.0 -m "First public release: buy, sell, saved listings"

git push origin v0.1.0
```

Check new tag

```bash
git show v0.1.0
```
