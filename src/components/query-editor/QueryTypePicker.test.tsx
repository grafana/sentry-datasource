import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryTypePicker } from './QueryTypePicker';
import type { SentryEventsQuery, SentryQuery } from './../../types';

describe('QueryTypePicker', () => {
  it('should render without error', () => {
    const query = {} as SentryQuery;
    const onChange = jest.fn();
    const onRunQuery = jest.fn();
    const result = render(<QueryTypePicker query={query} onChange={onChange} onRunQuery={onRunQuery} />);
    expect(result.container.firstChild).not.toBeNull();
  });
  it('should drop the previous type fields and sort when the query type changes', async () => {
    const query: SentryEventsQuery = {
      refId: 'A',
      queryType: 'events',
      projectIds: ['1'],
      environments: [],
      eventsQuery: 'is:unresolved',
      eventsFields: ['title', 'count()'],
      eventsSort: 'count()',
      eventsSortDirection: 'desc',
    };
    const onChange = jest.fn();
    const onRunQuery = jest.fn();
    render(<QueryTypePicker query={query} onChange={onChange} onRunQuery={onRunQuery} />);
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(screen.getByRole('option', { name: 'Uptime' }));
    expect(onChange).toHaveBeenCalledWith({
      refId: 'A',
      queryType: 'uptime',
      projectIds: ['1'],
      environments: [],
      eventsQuery: 'is:unresolved',
      eventsFields: undefined,
      eventsSort: undefined,
      eventsSortDirection: undefined,
    });
    expect(onRunQuery).toHaveBeenCalled();
  });
});
