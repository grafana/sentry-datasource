package sentry

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func queryParams(t *testing.T, query string) url.Values {
	t.Helper()
	_, rawQuery, found := strings.Cut(query, "?")
	require.True(t, found)
	params, err := url.ParseQuery(rawQuery)
	require.NoError(t, err)
	return params
}

func TestEventsQueriesUseTheErrorsDataset(t *testing.T) {
	events := GetEventsInput{OrganizationSlug: "org", Query: "is:unresolved"}
	require.Equal(t, []string{"errors"}, queryParams(t, events.ToQuery())["dataset"])

	stats := GetEventsStatsInput{OrganizationSlug: "org", YAxis: []string{"count()"}}
	require.Equal(t, []string{"errors"}, queryParams(t, stats.ToQuery())["dataset"])
}
