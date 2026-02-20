import { Box, Typography } from '@mui/material';
import TrackChangesIcon from '@mui/icons-material/TrackChanges';
import type { GoalWithChildren } from '../../types/goal';
import GoalCard from './GoalCard';

interface GoalTreeProps {
  goals: GoalWithChildren[];
  onEdit: (goal: GoalWithChildren) => void;
}

export default function GoalTree({ goals, onEdit }: GoalTreeProps) {
  if (!goals.length) {
    return (
      <Box
        sx={{
          textAlign: 'center',
          py: 8,
          color: 'text.secondary',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          gap: 1,
        }}
      >
        <TrackChangesIcon sx={{ fontSize: 48, opacity: 0.3 }} />
        <Typography variant="h6">No goals yet</Typography>
        <Typography variant="body2">Click + to create your first goal</Typography>
      </Box>
    );
  }

  return (
    <Box>
      {goals.map((goal) => (
        <GoalCard key={goal.id} goal={goal} onEdit={onEdit} />
      ))}
    </Box>
  );
}
