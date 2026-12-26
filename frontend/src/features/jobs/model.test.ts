import { describe, expect, it } from 'vitest';

import {
  isActiveJob,
  isTerminalJob,
  jobActivityLabel,
  jobCancellationMessage,
} from './model';

describe('job model', () => {
  it('handles partial and cancelled jobs as terminal and running as active', () => {
    expect(isActiveJob({ status: 'running' })).toBe(true);
    expect(isTerminalJob({ status: 'partially_completed' })).toBe(true);
    expect(isTerminalJob({ status: 'cancelled' })).toBe(true);
  });

  it('warns that cancelling apply does not roll back changes', () => {
    expect(jobCancellationMessage({ workflow: 'apply_planned' })).toContain(
      'will not be rolled back',
    );
    expect(jobCancellationMessage({ workflow: 'do_import' })).toContain(
      'will not be rolled back',
    );
  });

  it('warns that cancelling provider sync keeps finished provider types', () => {
    expect(jobCancellationMessage({ workflow: 'provider_sync' })).toContain(
      'already synced keep their changes',
    );
  });

  it('uses workflow-specific active labels', () => {
    expect(
      jobActivityLabel({ status: 'running', workflow: 'apply_planned' }),
    ).toBe('Applying…');
    expect(
      jobActivityLabel({ status: 'running', workflow: 'calc_import' }),
    ).toBe('Discovering import resources…');
    expect(jobActivityLabel({ status: 'running', workflow: 'do_import' })).toBe(
      'Importing resources…',
    );
    expect(
      jobActivityLabel({
        status: 'running',
        workflow: 'provider_type_schema_sync',
      }),
    ).toBe('Syncing schema…');
    expect(
      jobActivityLabel({ status: 'running', workflow: 'provider_sync' }),
    ).toBe('Syncing providers…');
  });
});
