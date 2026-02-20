import { describe, it, expect } from 'vitest';
import { isValidTransition, VALID_TRANSITIONS } from '../../schemas/goal.schemas';

describe('isValidTransition', () => {
  it('allows valid transitions', () => {
    expect(isValidTransition('not_started', 'in_progress')).toBe(true);
    expect(isValidTransition('not_started', 'archived')).toBe(true);
    expect(isValidTransition('in_progress', 'completed')).toBe(true);
    expect(isValidTransition('in_progress', 'not_started')).toBe(true);
    expect(isValidTransition('in_progress', 'archived')).toBe(true);
    expect(isValidTransition('completed', 'in_progress')).toBe(true); // reopen
  });

  it('rejects invalid transitions', () => {
    expect(isValidTransition('archived', 'not_started')).toBe(false);
    expect(isValidTransition('archived', 'in_progress')).toBe(false);
    expect(isValidTransition('archived', 'completed')).toBe(false);
    expect(isValidTransition('archived', 'archived')).toBe(false);
    expect(isValidTransition('completed', 'not_started')).toBe(false);
    expect(isValidTransition('completed', 'archived')).toBe(false);
    expect(isValidTransition('not_started', 'completed')).toBe(false);
  });

  it('rejects same-state transitions', () => {
    expect(isValidTransition('not_started', 'not_started')).toBe(false);
    expect(isValidTransition('in_progress', 'in_progress')).toBe(false);
    expect(isValidTransition('completed', 'completed')).toBe(false);
  });

  it('rejects unknown statuses', () => {
    expect(isValidTransition('unknown', 'in_progress')).toBe(false);
    expect(isValidTransition('not_started', 'unknown')).toBe(false);
  });

  it('ARCHIVED has no valid transitions', () => {
    expect(VALID_TRANSITIONS['archived']).toEqual([]);
  });
});
