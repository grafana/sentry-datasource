# Contributing

## Data source configuration schema

Edit `pkg/schema/dsconfig.json` when a Sentry setting changes. Update its storage key, type, requirement and editor group to match the plugin. Keep the schema URL pinned to the version of `github.com/grafana/dsconfig/dsconfig` in `go.mod`. See the [dsconfig format](https://github.com/grafana/dsconfig/blob/main/dsconfig/schema.md).

The conformance test in `pkg/schema/dsconfig_test.go` embeds `plugin.SentryConfig` from `pkg/plugin/settings.go`, the model that `GetSettings` loads from `jsonData`. Update the test's `settings` struct for SDK-only fields, `SecureKeys` for secrets, and the examples for affected connection modes.

From the repository root, regenerate and test the schema with these commands.

```sh
go generate ./pkg/schema/...
go test ./pkg/schema/...
```

Generation writes `pkg/schema/schema.gen.json`, `pkg/schema/settings.gen.json` and `pkg/schema/settings.examples.gen.json`. The production build (`npm run build`) copies these three files and the handwritten schema into `dist/schema/`.
