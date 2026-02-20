import { Checkbox, CircularProgress, Tooltip } from '@mui/material';
import type { GoalStatus } from '../../types/goal';
import { useUpdateGoal } from '../../hooks/useGoals';
import { isValidTransition } from '../../schemas/goal.schemas';

interface CompleteButtonProps {
  goalId: number;
  status: GoalStatus;
}

export default function CompleteButton({ goalId, status }: CompleteButtonProps) {
  const update = useUpdateGoal();
  const isCompleted = status === 'completed';

  const canToggle = isCompleted
    ? isValidTransition('completed', 'in_progress')
    : isValidTransition(status, 'completed') || isValidTransition(status, 'in_progress');

  const handleToggle = () => {
    if (!canToggle) return;

    if (isCompleted) {
      update.mutate({ id: goalId, data: { status: 'in_progress' } });
    } else {
      // Need to go through in_progress first if not_started
      if (status === 'not_started') {
        update.mutate({ id: goalId, data: { status: 'in_progress' } });
      } else {
        update.mutate({ id: goalId, data: { status: 'completed' } });
      }
    }
  };

  if (update.isPending) {
    return <CircularProgress size={20} sx={{ mx: 0.5 }} />;
  }

  return (
    <Tooltip title={isCompleted ? 'Reopen goal' : (status === 'not_started' ? 'Start goal' : 'Mark complete')}>
      <span>
        <Checkbox
          checked={isCompleted}
          onChange={handleToggle}
          disabled={!canToggle || status === 'archived'}
          size="small"
          color="success"
        />
      </span>
    </Tooltip>
  );
}
