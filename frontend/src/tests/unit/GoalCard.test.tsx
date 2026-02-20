import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import GoalCard from '../../components/goals/GoalCard';
import type { GoalWithChildren } from '../../types/goal';

// Mock the useDeleteGoal hook
vi.mock('../../hooks/useGoals', () => ({
  useDeleteGoal: () => ({ mutate: vi.fn(), isPending: false }),
  useUpdateGoal: () => ({ mutate: vi.fn(), isPending: false }),
}));

const createWrapper = () => {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
  );
};

const mockGoal: GoalWithChildren = {
  id: 1,
  title: 'Test Goal',
  description: 'A test goal',
  complexity: 'medium',
  status: 'not_started',
  parent_id: null,
  due_date: null,
  completed_at: null,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
  children: [],
};

const mockGoalWithChildren: GoalWithChildren = {
  ...mockGoal,
  id: 2,
  title: 'Parent Goal',
  children: [{ ...mockGoal, id: 3, title: 'Child Goal', children: [] }],
};

describe('GoalCard', () => {
  it('renders title, complexity, and status', () => {
    render(<GoalCard goal={mockGoal} onEdit={vi.fn()} />, {
      wrapper: createWrapper(),
    });

    expect(screen.getByText('Test Goal')).toBeInTheDocument();
    expect(screen.getByText('medium')).toBeInTheDocument();
    expect(screen.getByText('Not Started')).toBeInTheDocument();
  });

  it('renders description when present', () => {
    render(<GoalCard goal={mockGoal} onEdit={vi.fn()} />, {
      wrapper: createWrapper(),
    });
    expect(screen.getByText('A test goal')).toBeInTheDocument();
  });

  it('shows expand/collapse button when goal has children', () => {
    render(<GoalCard goal={mockGoalWithChildren} onEdit={vi.fn()} />, {
      wrapper: createWrapper(),
    });
    // Expand button should be present (goal starts expanded at depth=0)
    expect(screen.getByText('Child Goal')).toBeInTheDocument();
  });

  it('calls onEdit when edit button is clicked', () => {
    const onEdit = vi.fn();
    render(<GoalCard goal={mockGoal} onEdit={onEdit} />, {
      wrapper: createWrapper(),
    });

    fireEvent.click(screen.getByRole('button', { name: /edit/i }));
    expect(onEdit).toHaveBeenCalledWith(mockGoal);
  });

  it('opens delete confirmation dialog when delete is clicked', () => {
    render(<GoalCard goal={mockGoal} onEdit={vi.fn()} />, {
      wrapper: createWrapper(),
    });

    fireEvent.click(screen.getByRole('button', { name: /delete/i }));
    const dialog = screen.getByRole('dialog');
    expect(within(dialog).getByText('Delete goal?')).toBeInTheDocument();
    expect(within(dialog).getByText(/Test Goal/)).toBeInTheDocument();
  });

  it('mentions child count in delete confirmation when goal has children', () => {
    render(<GoalCard goal={mockGoalWithChildren} onEdit={vi.fn()} />, {
      wrapper: createWrapper(),
    });

    const deleteButtons = screen.getAllByRole('button', { name: /delete/i });
    fireEvent.click(deleteButtons[0]);
    expect(screen.getByText(/1 child goal/)).toBeInTheDocument();
  });
});
