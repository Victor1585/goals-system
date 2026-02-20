import { Box, LinearProgress, Typography } from '@mui/material';
import type { GoalWithChildren } from '../../types/goal';

interface ChildProgressProps {
  children: GoalWithChildren[];
}

function countCompleted(goals: GoalWithChildren[]): [number, number] {
  let completed = 0;
  let total = goals.length;
  for (const g of goals) {
    if (g.status === 'completed') completed++;
    if (g.children?.length) {
      const [c, t] = countCompleted(g.children);
      completed += c;
      total += t;
    }
  }
  return [completed, total];
}

export default function ChildProgress({ children }: ChildProgressProps) {
  if (!children?.length) return null;

  const [completed, total] = countCompleted(children);
  const pct = total > 0 ? Math.round((completed / total) * 100) : 0;

  return (
    <Box sx={{ mt: 0.5 }}>
      <Typography variant="caption" color="text.secondary">
        {completed}/{total} children
      </Typography>
      <LinearProgress
        variant="determinate"
        value={pct}
        sx={{ height: 4, borderRadius: 2, mt: 0.25 }}
        color={pct === 100 ? 'success' : 'primary'}
      />
    </Box>
  );
}
