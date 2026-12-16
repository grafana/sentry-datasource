package handlers_test

import (
	"context"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/grafana/sentry-datasource/pkg/framer"
	"github.com/grafana/sentry-datasource/pkg/plugin"
	"github.com/grafana/sentry-datasource/pkg/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentryDatasource_Issues(t *testing.T) {
	t.Run("valid org slug should not throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: "[{},{},{}]"})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "issues"
		}`)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Issues (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 35, len(res.Responses["A"].Frames[0].Fields))
		require.Equal(t, 3, res.Responses["A"].Frames[0].Fields[0].Len())
	})

	t.Run("FirstSeen and LastSeen should use lifetime values when present", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `[{
			"firstSeen": "2026-07-09T00:18:03Z",
			"lastSeen": "2026-07-10T19:35:03Z",
			"lifetime": {
				"count": "23620",
				"userCount": 8,
				"firstSeen": "2025-12-30T13:46:46.300599Z",
				"lastSeen": "2026-07-16T03:24:23Z"
			}
		}]`})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "issues"
		}`)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		frame := res.Responses["A"].Frames[0]
		assert.Equal(t, mustParseTime(t, "2025-12-30T13:46:46.300599Z"), fieldTimeAt(t, frame, "FirstSeen", 0))
		assert.Equal(t, mustParseTime(t, "2026-07-16T03:24:23Z"), fieldTimeAt(t, frame, "LastSeen", 0))
		assert.Equal(t, mustParseTime(t, "2026-07-09T00:18:03Z"), fieldTimeAt(t, frame, "FirstSeenInRange", 0))
		assert.Equal(t, mustParseTime(t, "2026-07-10T19:35:03Z"), fieldTimeAt(t, frame, "LastSeenInRange", 0))
		for _, field := range frame.Fields {
			assert.NotContains(t, field.Name, "Lifetime", "lifetime object should not leak into the frame as columns")
		}
	})

	t.Run("FirstSeen and LastSeen should be kept as-is when lifetime is absent", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `[{
			"firstSeen": "2026-07-09T00:18:03Z",
			"lastSeen": "2026-07-10T19:35:03Z"
		}]`})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "issues"
		}`)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		frame := res.Responses["A"].Frames[0]
		assert.Equal(t, mustParseTime(t, "2026-07-09T00:18:03Z"), fieldTimeAt(t, frame, "FirstSeen", 0))
		assert.Equal(t, mustParseTime(t, "2026-07-10T19:35:03Z"), fieldTimeAt(t, frame, "LastSeen", 0))
	})
}

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	require.NoError(t, err)
	return parsed
}

func fieldTimeAt(t *testing.T, frame *data.Frame, fieldName string, rowIdx int) time.Time {
	t.Helper()
	for _, field := range frame.Fields {
		if field.Name == fieldName {
			value, ok := field.ConcreteAt(rowIdx)
			require.True(t, ok, "field %q has no concrete value at row %d", fieldName, rowIdx)
			parsed, ok := value.(time.Time)
			require.True(t, ok, "field %q is not a time field", fieldName)
			return parsed
		}
	}
	t.Fatalf("field %q not found in frame", fieldName)
	return time.Time{}
}

func TestSentryDatasource_StatsV2(t *testing.T) {
	t.Run("stats query without field should throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: "{}"})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2"
		}`)}}})
		assert.NotNil(t, res.Responses["A"].Error)
		assert.Equal(t, `at least one "field" is required`, res.Responses["A"].Error.Error())
	})

	t.Run("stats query without category should throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: "{}"})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2", 
			"statsFields" : ["foo"]
		}`)}}})
		assert.NotNil(t, res.Responses["A"].Error)
		assert.Equal(t, `at least one "category" is required`, res.Responses["A"].Error.Error())
	})

	t.Run("stats query with field and category should not throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: "{}"})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2", 
			"statsFields" : ["foo"],
			"statsCategory" : ["foo"]
		}`)}}})
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Stats (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 0, len(res.Responses["A"].Frames[0].Fields))
	})

	t.Run("valid stats query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T18:00:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T18:00:00Z"],
			"groups":[
				{ "by": {}, "series": { "sum(quantity)" : [ 11, 22 ]} }
			]
		}`})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2", 
			"statsFields" : ["foo"],
			"statsCategory" : ["foo"]
		}`)}}})
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Stats (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 2, len(res.Responses["A"].Frames[0].Fields))
		require.Equal(t, 2, res.Responses["A"].Frames[0].Fields[0].Len())
		require.Equal(t, "Timestamp", res.Responses["A"].Frames[0].Fields[0].Name)
		require.Equal(t, "Sum (Quantity)", res.Responses["A"].Frames[0].Fields[1].Name)
		require.Equal(t, "", res.Responses["A"].Frames[0].Fields[1].Labels.String())
	})

	t.Run("valid stats query with valid group by should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T18:00:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T18:00:00Z"],
			"groups":[
				{ "by": { "reason":"foo", "category": "foo1" }, "series": { "sum(quantity)" : [ 11, 22 ], "sum(times_seen)" : [ 11, 22 ]} },
				{ "by": { "reason":"bar", "category": "foo2" }, "series": { "sum(quantity)" : [ 11, 22 ], "sum(times_seen)" : [ 11, 22 ]} }
			]
		}`})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2", 
			"statsFields" : ["foo"],
			"statsCategory" : ["foo"]
		}`)}}})
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Stats (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 5, len(res.Responses["A"].Frames[0].Fields))
		require.Equal(t, 2, res.Responses["A"].Frames[0].Fields[0].Len())
		require.Equal(t, "Timestamp", res.Responses["A"].Frames[0].Fields[0].Name)
		require.Equal(t, "Sum (Quantity)", res.Responses["A"].Frames[0].Fields[1].Name)
		require.Equal(t, "Sum (Times Seen)", res.Responses["A"].Frames[0].Fields[2].Name)
		require.Equal(t, "Sum (Quantity)", res.Responses["A"].Frames[0].Fields[3].Name)
		require.Equal(t, "Sum (Times Seen)", res.Responses["A"].Frames[0].Fields[4].Name)
		require.Equal(t, "Category=foo1, Reason=foo", res.Responses["A"].Frames[0].Fields[1].Labels.String())
		require.Equal(t, "Category=foo1, Reason=foo", res.Responses["A"].Frames[0].Fields[2].Labels.String())
		require.Equal(t, "Category=foo2, Reason=bar", res.Responses["A"].Frames[0].Fields[3].Labels.String())
		require.Equal(t, "Category=foo2, Reason=bar", res.Responses["A"].Frames[0].Fields[4].Labels.String())
	})
}

func TestSentryDatasource_Events(t *testing.T) {
	t.Run("valid events query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"data": [
				{
					"id": "event_id_1",
					"title": "event_title_1",
					"message": "event_description",
					"project.name": "project_name_1"
				},
				{
					"id": "event_id_2",
					"title": "event_title_2",
					"message": "event_description",
					"project.name": "project_name_1"
				},
				{
					"id": "event_id_3",
					"title": "event_title_3",
					"message": "event_description",
					"project.name": "project_name_2"
				}
			],
			"meta": {
				"fields": {
					"id": "string",
					"title": "string",
					"message": "string",
					"project.name": "string"
				}
			}
		  }`})

		query := `{
			"queryType" : "events",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsQuery" : "event_query",
			"eventsFields" : ["id","title","message","project.name","release"],
			"eventsSort" : "event_sort",
			"eventsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Events (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 4, len(frame.Fields))
		assert.Equal(t, 3, frame.Fields[0].Len())
		require.Equal(t, "id", frame.Fields[0].Name)
		require.Equal(t, "message", frame.Fields[1].Name)
		require.Contains(t, frame.Meta.ExecutedQueryString, "release")
		require.NotContains(t, frame.Meta.ExecutedQueryString, "dataset=")
	})

	t.Run("events query with dataset should include the dataset param", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"data": [
				{
					"id": "event_id_1",
					"title": "event_title_1"
				}
			]
		}`})

		query := `{
			"queryType" : "events",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsQuery" : "event_query",
			"eventsFields" : ["id","title"],
			"eventsDataset" : "errors",
			"eventsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		require.Contains(t, res.Responses["A"].Frames[0].Meta.ExecutedQueryString, "dataset=errors")
	})

	t.Run("valid events stats query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"meta": { "dataset": "discover", "start": 1000.0, "end": 2000.0 },
			"timeSeries": [
				{
					"yAxis": "event_yaxis",
					"values": [
						{ "timestamp": 1000, "value": 123.0, "incomplete": false },
						{ "timestamp": 2000, "value": 234.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000 }
				}
			]
		}`})

		query := `{
			"queryType" : "eventsStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis"],
			"eventsStatsGroups": [],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "EventsStats (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 2, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		require.Equal(t, "Timestamp", frame.Fields[0].Name)
		require.Equal(t, "", frame.Fields[1].Name)
		require.Contains(t, frame.Meta.ExecutedQueryString, "events-timeseries")
		require.Contains(t, frame.Meta.ExecutedQueryString, "dataset=discover")
	})
}

func TestSentryDatasource_EventsStats(t *testing.T) {
	// Grouped queries go through the legacy events-stats endpoint while the
	// documented events-timeseries endpoint 500s for grouped discover queries.
	// See pkg/sentry/events_stats_legacy.go.
	t.Run("valid grouped events stats query should use the legacy endpoint", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"Group A": {
				"order": 0,
				"data": [
					[1000, [{ "count": 123 }]],
					[2000, [{ "count": 234 }]]
				]
			},
			"Group B": {
				"order": 1,
				"data": [
					[1000, [{ "count": 345 }]],
					[2000, [{ "count": 696 }]]
				]
			}
		}`})

		query := `{
			"queryType" : "eventsStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis"],
			"eventsStatsGroups": ["event_group"],
			"eventsStatsSort" : "-count()",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "EventsStats (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 3, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Contains(t, labels, "Timestamp")
		assert.Contains(t, labels, "Group A")
		assert.Contains(t, labels, "Group B")
		require.Contains(t, frame.Meta.ExecutedQueryString, "/events-stats/")
		require.Contains(t, frame.Meta.ExecutedQueryString, "topEvents=10")
		require.Contains(t, frame.Meta.ExecutedQueryString, "sort=-count%28%29")
		require.NotContains(t, frame.Meta.ExecutedQueryString, "events-timeseries")
	})

	t.Run("valid grouped multiple yAxis events stats query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"Group A": {
				"order": 0,
				"event_yaxis_a": {
					"data": [
						[1000, [{ "count": 885 }]],
						[2000, [{ "count": 951 }]]
					]
				},
				"event_yaxis_b": {
					"data": [
						[1000, [{ "count": 146 }]],
						[2000, [{ "count": 53 }]]
					]
				}
			},
			"Group B": {
				"order": 1,
				"event_yaxis_a": {
					"data": [
						[1000, [{ "count": 697 }]],
						[2000, [{ "count": 696 }]]
					]
				},
				"event_yaxis_b": {
					"data": [
						[1000, [{ "count": 395 }]],
						[2000, [{ "count": 150 }]]
					]
				}
			}
		}`})

		query := `{
			"queryType" : "eventsStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis_a", "event_yaxis_b"],
			"eventsStatsGroups": ["event_group"],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "EventsStats (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 5, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Contains(t, labels, "Timestamp")
		assert.Contains(t, labels, "Group A: event_yaxis_a")
		assert.Contains(t, labels, "Group A: event_yaxis_b")
		assert.Contains(t, labels, "Group B: event_yaxis_a")
		assert.Contains(t, labels, "Group B: event_yaxis_b")
	})

	t.Run("events stats with null values should be handled gracefully", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"meta": { "dataset": "discover", "start": 1000.0, "end": 2000.0 },
			"timeSeries": [
				{
					"yAxis": "event_yaxis",
					"values": [
						{ "timestamp": 1000, "value": null, "incomplete": true },
						{ "timestamp": 2000, "value": 234.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000 }
				}
			]
		}`})

		query := `{
			"queryType" : "eventsStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis"],
			"eventsStatsGroups": [],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		firstValue, _ := frame.Fields[1].NullableFloatAt(0)
		secondValue, _ := frame.Fields[1].NullableFloatAt(1)
		require.Nil(t, firstValue)
		require.NotNil(t, secondValue)
	})

	t.Run("stats query with incorrect interval by should throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T15:30:00Z"],
			"groups":[
				{ "by": {}, "series": { "sum(quantity)" : [ 11, 22 ]} }
			]
		}`})

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2",
			"statsFields" : ["sum(quantity)"],
			"statsCategory" : ["error"],
			"statsInterval": "30mins"
		}`)}}})

		assert.NotNil(t, res.Responses["A"].Error)
		assert.Equal(t, `"interval" should be in the format [number][unit] where unit is one of m/h/d/w`, res.Responses["A"].Error.Error())
	})
	t.Run("valid stats query with valid interval by should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T15:30:00Z"],
			"groups":[
				{ "by": {}, "series": { "sum(quantity)" : [ 11, 22 ]} }
			]
		}`})

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2",
			"statsFields" : ["sum(quantity)"],
			"statsCategory" : ["error"],
			"statsInterval": "30m"
		}`)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Stats (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 2, len(res.Responses["A"].Frames[0].Fields))
		require.Equal(t, 2, res.Responses["A"].Frames[0].Fields[0].Len())
		require.Equal(t, "Timestamp", res.Responses["A"].Frames[0].Fields[0].Name)
		require.Equal(t, "Sum (Quantity)", res.Responses["A"].Frames[0].Fields[1].Name)
		require.Equal(t, "", res.Responses["A"].Frames[0].Fields[1].Labels.String())
	})
}

func TestSentryDatasource_Spans(t *testing.T) {
	t.Run("valid spans query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"data": [
				{
					"id": "event_id_1",
					"title": "event_title_1",
					"message": "event_description",
					"project.name": "project_name_1"
				},
				{
					"id": "event_id_2",
					"title": "event_title_2",
					"message": "event_description",
					"project.name": "project_name_1"
				},
				{
					"id": "event_id_3",
					"title": "event_title_3",
					"message": "event_description",
					"project.name": "project_name_2"
				}
			],
			"meta": {
				"fields": {
					"id": "string",
					"title": "string",
					"message": "string",
					"project.name": "string"
				}
			}
		  }`})

		query := `{
			"queryType" : "spans",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsQuery" : "event_query",
			"eventsFields" : ["id","title","message","project.name","release"],
			"eventsSort" : "event_sort",
			"eventsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Spans (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 4, len(frame.Fields))
		assert.Equal(t, 3, frame.Fields[0].Len())
		require.Equal(t, "id", frame.Fields[0].Name)
		require.Equal(t, "message", frame.Fields[1].Name)
		require.Contains(t, frame.Meta.ExecutedQueryString, "release")
	})

}

func TestSentryDatasource_Uptime(t *testing.T) {
	t.Run("valid uptime query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"data": [
				{
					"uptime_rule": "rule_1",
					"check_status": "success",
					"http_status_code": 200,
					"duration_ms": 123,
					"region": "eu-west",
					"timestamp": "2026-07-17T00:00:00Z"
				},
				{
					"uptime_rule": "rule_1",
					"check_status": "failure",
					"http_status_code": 503,
					"duration_ms": 4567,
					"region": "eu-west",
					"timestamp": "2026-07-17T01:00:00Z"
				}
			],
			"meta": {
				"fields": {
					"uptime_rule": "string",
					"check_status": "string",
					"http_status_code": "integer",
					"duration_ms": "integer",
					"region": "string",
					"timestamp": "date"
				}
			}
		  }`})

		query := `{
			"queryType" : "uptime",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsQuery" : "check_status:failure",
			"eventsFields" : ["uptime_rule","check_status","http_status_code","duration_ms","region","timestamp"],
			"eventsSort" : "timestamp",
			"eventsSortDirection" : "desc",
			"eventsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Uptime (A)", res.Responses["A"].Frames[0].Name)

		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		assert.Equal(t, 2, frame.Fields[0].Len())
		require.Contains(t, frame.Meta.ExecutedQueryString, "dataset=uptime_results")
		require.Contains(t, frame.Meta.ExecutedQueryString, "sort=-timestamp")
	})
}

func TestSentryDatasource_SpansStats(t *testing.T) {
	t.Run("valid grouped spans stats query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"meta": { "dataset": "spans", "start": 1000.0, "end": 2000.0 },
			"timeSeries": [
				{
					"yAxis": "event_yaxis",
					"groupBy": [{ "key": "event_group", "value": "Group A" }],
					"values": [
						{ "timestamp": 1000, "value": 123.0, "incomplete": false },
						{ "timestamp": 2000, "value": 234.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 0 }
				},
				{
					"yAxis": "event_yaxis",
					"groupBy": [{ "key": "event_group", "value": "Group B" }],
					"values": [
						{ "timestamp": 1000, "value": 345.0, "incomplete": false },
						{ "timestamp": 2000, "value": 696.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 1 }
				},
				{
					"yAxis": "event_yaxis",
					"values": [
						{ "timestamp": 1000, "value": 11.0, "incomplete": false },
						{ "timestamp": 2000, "value": 22.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 2, "isOther": true }
				}
			]
		}`})

		query := `{
			"queryType" : "spansStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis"],
			"eventsStatsGroups": ["event_group"],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "SpansStats (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 4, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Contains(t, labels, "Timestamp")
		assert.Contains(t, labels, "Group A")
		assert.Contains(t, labels, "Group B")
		assert.Contains(t, labels, "Other")
		require.Equal(t, data.FrameTypeTimeSeriesWide, frame.Meta.Type)
		require.Contains(t, frame.Meta.ExecutedQueryString, "events-timeseries")
		require.Contains(t, frame.Meta.ExecutedQueryString, "dataset=spans")
	})

	t.Run("valid multiple yAxis spans stats query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"meta": { "dataset": "spans", "start": 1000.0, "end": 2000.0 },
			"timeSeries": [
				{
					"yAxis": "event_yaxis_a",
					"groupBy": [{ "key": "event_group", "value": "Group A" }],
					"values": [
						{ "timestamp": 1000, "value": 885.0, "incomplete": false },
						{ "timestamp": 2000, "value": 951.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 0 }
				},
				{
					"yAxis": "event_yaxis_b",
					"groupBy": [{ "key": "event_group", "value": "Group A" }],
					"values": [
						{ "timestamp": 1000, "value": 146, "incomplete": false },
						{ "timestamp": 2000, "value": 53, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 0 }
				},
				{
					"yAxis": "event_yaxis_a",
					"groupBy": [{ "key": "event_group", "value": "Group B" }],
					"values": [
						{ "timestamp": 1000, "value": 697.0, "incomplete": false },
						{ "timestamp": 2000, "value": 696.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 1 }
				},
				{
					"yAxis": "event_yaxis_b",
					"groupBy": [{ "key": "event_group", "value": "Group B" }],
					"values": [
						{ "timestamp": 1000, "value": 395, "incomplete": false },
						{ "timestamp": 2000, "value": 150, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000, "order": 1 }
				}
			]
		}`})

		query := `{
			"queryType" : "spansStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis_a", "event_yaxis_b"],
			"eventsStatsGroups": ["event_group"],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "SpansStats (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 5, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Contains(t, labels, "Timestamp")
		assert.Contains(t, labels, "Group A: event_yaxis_a")
		assert.Contains(t, labels, "Group A: event_yaxis_b")
		assert.Contains(t, labels, "Group B: event_yaxis_a")
		assert.Contains(t, labels, "Group B: event_yaxis_b")
		require.Contains(t, frame.Meta.ExecutedQueryString, "events-timeseries")
		require.Contains(t, frame.Meta.ExecutedQueryString, "dataset=spans")
	})

	t.Run("spans stats with null values should be handled gracefully", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"meta": { "dataset": "spans", "start": 1000.0, "end": 2000.0 },
			"timeSeries": [
				{
					"yAxis": "event_yaxis",
					"values": [
						{ "timestamp": 1000, "value": null, "incomplete": true },
						{ "timestamp": 2000, "value": 234.0, "incomplete": false }
					],
					"meta": { "valueType": "integer", "valueUnit": null, "interval": 1000 }
				}
			]
		}`})

		query := `{
			"queryType" : "spansStats",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"eventsStatsQuery" : "event_query",
			"eventsStatsYAxis": ["event_yaxis"],
			"eventsStatsGroups": [],
			"eventsStatsSort" : "event_sort",
			"eventsStatsLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		firstValue, _ := frame.Fields[1].NullableFloatAt(0)
		secondValue, _ := frame.Fields[1].NullableFloatAt(1)
		require.Nil(t, firstValue)
		require.NotNil(t, secondValue)
	})

	t.Run("stats query with incorrect interval by should throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T15:30:00Z"],
			"groups":[
				{ "by": {}, "series": { "sum(quantity)" : [ 11, 22 ]} }
			]
		}`})

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2",
			"statsFields" : ["sum(quantity)"],
			"statsCategory" : ["error"],
			"statsInterval": "30mins"
		}`)}}})

		assert.NotNil(t, res.Responses["A"].Error)
		assert.Equal(t, `"interval" should be in the format [number][unit] where unit is one of m/h/d/w`, res.Responses["A"].Error.Error())
	})
	t.Run("valid stats query with valid interval by should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start":"2021-07-15T15:00:00Z",
			"end":"2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z","2021-07-15T15:30:00Z"],
			"groups":[
				{ "by": {}, "series": { "sum(quantity)" : [ 11, 22 ]} }
			]
		}`})

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "statsV2",
			"statsFields" : ["sum(quantity)"],
			"statsCategory" : ["error"],
			"statsInterval": "30m"
		}`)}}})

		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Stats (A)", res.Responses["A"].Frames[0].Name)
		require.Equal(t, 2, len(res.Responses["A"].Frames[0].Fields))
		require.Equal(t, 2, res.Responses["A"].Frames[0].Fields[0].Len())
		require.Equal(t, "Timestamp", res.Responses["A"].Frames[0].Fields[0].Name)
		require.Equal(t, "Sum (Quantity)", res.Responses["A"].Frames[0].Fields[1].Name)
		require.Equal(t, "", res.Responses["A"].Frames[0].Fields[1].Labels.String())
	})
}

func TestSentryDatasource_Metrics(t *testing.T) {
	t.Run("valid metrics query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start": "2021-07-15T15:00:00Z",
			"end": "2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z", "2021-07-15T15:30:00Z"],
			"groups":[{ "by": {}, "series": { "session.crash_rate" : [ 0.0002941324772677614, 0.0002764405454278872 ] } }],
			"meta": [],
			"query": ""
		}`})

		query := `{
			"queryType" : "metrics",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"metricsQuery" : "metrics_query",
			"metricsField" : "metrics_field"
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Metrics (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 2, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		require.Equal(t, "Timestamp", frame.Fields[0].Name)
		require.Equal(t, "session.crash_rate", frame.Fields[1].Name)
		require.Contains(t, frame.Meta.ExecutedQueryString, "/sessions/")
	})

	t.Run("grouped metrics query should handle null values", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `{
			"start": "2021-07-15T15:00:00Z",
			"end": "2021-10-13T15:59:00Z",
			"intervals": ["2021-07-15T15:00:00Z", "2021-07-15T15:30:00Z"],
			"groups":[
				{
					"by": { "release": "version-1.0" },
					"series": { "count_unique(sentry.sessions.user)" : [ 0.0002941324772677614, 0.0002764405454278872 ] }
				},
				{
					"by": { "release": "version-1.1" },
					"series": { "count_unique(sentry.sessions.user)" : [ null, 0.0002764405454278872 ] }
				}
			],
			"meta": [],
			"query": "metrics_query"
		}`})

		query := `{
			"queryType" : "metrics",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"metricsQuery" : "metrics_query",
			"metricsField" : "metrics_field",
			"metricsGroup" : "metrics_group",
			"metricsSort" : "metrics_sort",
			"metricsOrder" : "metrics_order",
			"metricsLimit" : 5
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Metrics (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 3, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Contains(t, labels, "Timestamp")
		assert.Contains(t, labels, "version-1.0")
		assert.Contains(t, labels, "version-1.1")
		require.Contains(t, frame.Meta.ExecutedQueryString, "/sessions/")
	})
}

func TestSentryDatasource_Releases(t *testing.T) {
	t.Run("valid releases query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `[
			{
				"version": "1.0.0",
				"shortVersion": "1.0.0",
				"dateCreated": "2025-12-30T13:46:46.300599Z",
				"dateReleased": null,
				"firstEvent": null,
				"lastEvent": null,
				"commitCount": 0,
				"deployCount": 0,
				"newGroups": 10983,
				"url": null,
				"projects": [{ "slug": "project-a" }]
			},
			{
				"version": "2.0.0",
				"shortVersion": "2.0.0",
				"dateCreated": "2026-01-30T13:46:46Z",
				"dateReleased": "2026-01-31T09:00:00Z",
				"firstEvent": "2026-02-01T00:16:03Z",
				"lastEvent": "2026-02-02T03:27:23Z",
				"commitCount": 3,
				"deployCount": 2,
				"newGroups": 5,
				"url": "https://example.com/releases/2.0.0",
				"projects": [{ "slug": "project-a" }, { "slug": "project-b" }]
			}
		]`})

		query := `{
			"queryType" : "releases",
			"projectIds" : ["project_id"],
			"environments" : ["dev"],
			"releasesQuery" : "webapp",
			"releasesLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()
		timeRange := backend.TimeRange{
			From: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		}

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query), TimeRange: timeRange}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Releases (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 11, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		assert.Equal(t, []string{"Version", "ShortVersion", "DateCreated", "DateReleased", "FirstEvent", "LastEvent", "CommitCount", "DeployCount", "NewGroups", "Projects", "URL"}, labels)
		assert.Equal(t, "1.0.0", frame.Fields[0].At(0))
		assert.Nil(t, frame.Fields[3].At(0))
		assert.Nil(t, frame.Fields[4].At(0))
		assert.Nil(t, frame.Fields[10].At(0))
		assert.NotNil(t, frame.Fields[3].At(1))
		assert.NotNil(t, frame.Fields[10].At(1))
		assert.Equal(t, int64(10983), frame.Fields[8].At(0))
		assert.Equal(t, "project-a", frame.Fields[9].At(0))
		assert.Equal(t, "project-a,project-b", frame.Fields[9].At(1))
		require.Contains(t, frame.Meta.ExecutedQueryString, "/releases/")
		require.Contains(t, frame.Meta.ExecutedQueryString, "per_page=10")
		require.Contains(t, frame.Meta.ExecutedQueryString, "query=webapp")
		require.Contains(t, frame.Meta.ExecutedQueryString, "project=project_id")
		require.Contains(t, frame.Meta.ExecutedQueryString, "environment=dev")
		require.Contains(t, frame.Meta.ExecutedQueryString, "start=2026-01-01T00%3A00%3A00Z")
		require.Contains(t, frame.Meta.ExecutedQueryString, "end=2026-03-01T00%3A00%3A00Z")
	})
}

func TestSentryDatasource_Deploys(t *testing.T) {
	t.Run("deploys query without a release version should throw error", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: "[]"})
		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(`{
			"queryType" : "deploys"
		}`)}}})

		assert.NotNil(t, res.Responses["A"].Error)
		assert.Equal(t, "release version is required", res.Responses["A"].Error.Error())
	})

	t.Run("valid deploys query should produce correct result", func(t *testing.T) {
		sc := util.NewFakeClient(util.FakeDoer{Body: `[
			{
				"id": "1",
				"environment": "prod",
				"dateStarted": null,
				"dateFinished": "2026-02-01T10:00:00Z",
				"name": null,
				"url": null
			},
			{
				"id": "2",
				"environment": "staging",
				"dateStarted": "2026-02-02T09:00:00Z",
				"dateFinished": "2026-02-02T10:00:00Z",
				"name": "deploy-2",
				"url": "https://example.com/deploys/2"
			}
		]`})

		query := `{
			"queryType" : "deploys",
			"deploysReleaseVersion" : "1.0.0",
			"deploysLimit" : 10
		}`

		ds := plugin.NewDatasourceInstance(sc)
		ctx := context.TODO()

		res, _ := ds.QueryData(ctx, &backend.QueryDataRequest{Queries: []backend.DataQuery{{RefID: "A", JSON: []byte(query)}}})

		// Assert that there are no errors and the data frame is correctly formed
		assert.Nil(t, res.Responses["A"].Error)
		require.Equal(t, 1, len(res.Responses["A"].Frames))
		assert.Equal(t, "Deploys (A)", res.Responses["A"].Frames[0].Name)

		// Assert the content of the data frame
		frame := res.Responses["A"].Frames[0]
		require.NotNil(t, frame.Fields)
		require.Equal(t, 6, len(frame.Fields))
		assert.Equal(t, 2, frame.Fields[0].Len())
		labels := framer.GetFrameLabels(frame)
		// DateFinished must come before DateStarted so annotations default to it as the time field
		assert.Equal(t, []string{"ID", "Name", "Environment", "DateFinished", "DateStarted", "URL"}, labels)
		assert.Equal(t, "1", frame.Fields[0].At(0))
		assert.Nil(t, frame.Fields[1].At(0))
		assert.Nil(t, frame.Fields[4].At(0))
		assert.Nil(t, frame.Fields[5].At(0))
		assert.NotNil(t, frame.Fields[1].At(1))
		assert.NotNil(t, frame.Fields[4].At(1))
		assert.Equal(t, "prod", frame.Fields[2].At(0))
		require.Contains(t, frame.Meta.ExecutedQueryString, "/releases/1.0.0/deploys/")
		require.Contains(t, frame.Meta.ExecutedQueryString, "per_page=10")
	})
}
