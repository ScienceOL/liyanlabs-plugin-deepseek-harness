# LiyanLabs DeepSeek Harness Plugin (`com.liyanlabs.deepseek-harness`)

Standalone local-first LiyanLabs plugin for **DeepSeek Harness** (`dsh`). It connects directly on the explicitly selected online Desktop or Runner device to local `$DSH_HOME` session stores (`session.v4.jsonl.zstd` and `storages/workspace.json`) and a lazily managed local `dsh web` Typert HTTP + `/api/remote.mux` WebSocket bridge.

## Architecture

- **Local-first provider (`bin/liyanlabs-plugin-deepseek-harness`)**: Pure Go (`CGO_ENABLED=0`) MCP stdio provider supporting `darwin/arm64`, `darwin/amd64`, `linux/amd64`, and `windows/amd64`.
- **Offline reader**: Streams concatenated Zstd frames from `$DSH_HOME/sessions/.../session.v4.jsonl.zstd` (plus legacy formats) and `$DSH_HOME/storages/workspace.json` without touching writer locks, and computes disjoint 14-day local token statistics.
- **Live bridge**: Spawns an idle-reaped `dsh web --no-open --host 127.0.0.1 --port 0` per `(dshBin, dshHome)`, exchanges launch tokens for authenticated cookies without leaking credentials, calls unary Typert HTTP RPCs, and multiplexes `$events`, `workspace/follow`, and `session/follow` over `/api/remote.mux`.
- **Client modules (`client/web`, `client/native`)**: Single-column minimalist Hub and Focused Thread workspace plus Settings page, supporting approvals, structured user questions, steering, cancellation, permission presets, model/effort selection, and DeepSeek account sign-in and wallet display.

## Verification

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
npm ci
npm run typecheck
npm test
npm run build:client
npm run verify:bundle
python -m unittest discover -s scripts -p "test_*.py" -v
node build.mjs --all --skip-pack
```

## License

MIT License. See [LICENSE](LICENSE) and [assets/SOURCE.md](assets/SOURCE.md).
