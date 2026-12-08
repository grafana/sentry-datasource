package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	"github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"github.com/grafana/sentry-datasource/pkg/plugin"
	"k8s.io/kube-openapi/pkg/spec3"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// The plugin loads SentryConfig. The SDK reads the remaining HTTP and proxy options.
type settings struct {
	plugin.SentryConfig
	EnableSecureSocksProxy   bool   `json:"enableSecureSocksProxy"`
	SecureSocksProxyUsername string `json:"secureSocksProxyUsername"`
	Timeout                  int    `json:"timeout"`
	KeepAlive                int    `json:"keepAlive"`
}

//go:generate go test -run TestPlugin -generateArtifacts
func TestPlugin(t *testing.T) {
	const selfHostedURL = "https://sentry.example.com"
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                plugin.PluginID,
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: settings{},
		SecureKeys:        []string{"authToken", "secureSocksProxyPassword"},
		SettingsExamples: &pluginschema.SettingsExamples{Examples: map[string]*spec3.Example{
			"":           example("sentry", "Hosted Sentry", map[string]any{"url": "https://sentry.io"}, ""),
			"selfHosted": example("sentry-self-hosted", "Self-hosted Sentry", map[string]any{"url": selfHostedURL}, ""),
			"skipTLSVerify": example("sentry-skip-tls", "Self-hosted Sentry with TLS verification disabled", map[string]any{
				"url": selfHostedURL, "tlsSkipVerify": true,
			}, ""),
			"privateNetwork": example("sentry-pdc", "Self-hosted Sentry over a Grafana Cloud PDC network", map[string]any{
				"url": selfHostedURL, "enableSecureSocksProxy": true, "secureSocksProxyUsername": "<PDC_NETWORK_ID>",
			}, ""),
			"proxyCredentials": example("sentry-proxy", "Self-hosted Sentry over an authenticated SOCKS proxy", map[string]any{
				"url": selfHostedURL, "enableSecureSocksProxy": true, "secureSocksProxyUsername": "<PROXY_USERNAME>",
			}, "<PROXY_PASSWORD>"),
		}},
	})
}

func example(name, summary string, jsonData map[string]any, proxyPassword string) *spec3.Example {
	jsonData["orgSlug"] = "<ORGANIZATION_SLUG>"
	secure := map[string]map[string]string{"authToken": {"create": "<AUTH_TOKEN>"}}
	if proxyPassword != "" {
		secure["secureSocksProxyPassword"] = map[string]string{"create": proxyPassword}
	}
	return &spec3.Example{ExampleProps: spec3.ExampleProps{
		Summary: summary,
		Value: map[string]any{
			"apiVersion": plugin.PluginID + ".datasource.grafana.app/v0alpha1",
			"kind":       "DataSource",
			"metadata":   map[string]string{"name": name},
			"spec":       map[string]any{"title": "Sentry", "jsonData": jsonData},
			"secure":     secure,
		},
	}}
}
