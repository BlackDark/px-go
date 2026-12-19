# Contributing

Requires [mise](https://mise.jdx.dev) (and Docker for local image builds). Repo conventions and CI presets: [agent-presets](https://github.com/BlackDark/agent-presets).

```bash
git clone https://github.com/BlackDark/px-go && cd px-go
mise install
mise run check
```

Extra checks:
- Proxy integration tests after proxy changes: `go test -v ./internal/proxy/ -run TestIntegration`
- Local Docker image build: `mise run docker-build`

## Pull requests

- `mise run check` green before you push.
- Conventional Commits; one topic per PR.
- Agent and codebase conventions: [AGENTS.md](AGENTS.md).
