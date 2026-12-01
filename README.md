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
go run . sell --content "used road bike, size M"
```

How Notion installs

```bash
curl -fsSL https://ntn.dev | bash
```

# Releasing
