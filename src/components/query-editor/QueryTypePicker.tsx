import type { QueryEditorProps } from '@grafana/data';
import { EditorField, EditorRow } from '@grafana/plugin-ui';
import { Select } from '@grafana/ui';
import React from 'react';
import { QueryTypeOptions } from '../../constants';
import { SentryDataSource } from './../../datasource';
import { selectors } from './../../selectors';
import type { QueryType, SentryConfig, SentryQuery } from './../../types';

type QueryTypePickerProps = Pick<
  QueryEditorProps<SentryDataSource, SentryQuery, SentryConfig>,
  'query' | 'onChange' | 'onRunQuery'
>;

export const QueryTypePicker = ({ query, onChange, onRunQuery }: QueryTypePickerProps) => {
  const onQueryTypeChange = (queryType?: QueryType) => {
    if (queryType && queryType !== query.queryType) {
      // Each events-like type has its own default fields and sorts, and uptime rejects aggregates such as count().
      onChange({
        ...query,
        queryType,
        eventsFields: undefined,
        eventsSort: undefined,
        eventsSortDirection: undefined,
      } as SentryQuery);
      onRunQuery();
    }
  };
  return (
    <EditorRow>
      <EditorField
        tooltip={selectors.components.QueryEditor.QueryType.tooltip}
        label={selectors.components.QueryEditor.QueryType.label}
      >
        <Select<QueryType>
          options={QueryTypeOptions}
          value={query.queryType}
          onChange={(e) => onQueryTypeChange(e.value)}
          placeholder={selectors.components.QueryEditor.QueryType.placeholder}
          width={30}
        ></Select>
      </EditorField>
    </EditorRow>
  );
};
