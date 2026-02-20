import { useState } from 'react';
import { Box, Fab, Skeleton, Alert, Typography } from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import { useGoals } from '../hooks/useGoals';
import GoalTree from '../components/goals/GoalTree';
import GoalFilters from '../components/goals/GoalFilters';
import GoalFormDialog from '../components/goals/GoalFormDialog';
import type { GoalWithChildren } from '../types/goal';

export default function GoalsPage() {
  const [status, setStatus] = useState('');
  const [complexity, setComplexity] = useState('');
  const [formOpen, setFormOpen] = useState(false);
  const [editGoal, setEditGoal] = useState<GoalWithChildren | null>(null);

  const { data: goals, isLoading, isError } = useGoals(
    Object.fromEntries(
      Object.entries({ status, complexity }).filter(([, v]) => v !== '')
    )
  );

  const handleEdit = (goal: GoalWithChildren) => {
    setEditGoal(goal);
    setFormOpen(true);
  };

  const handleCloseForm = () => {
    setFormOpen(false);
    setEditGoal(null);
  };

  return (
    <Box sx={{ position: 'relative', minHeight: '100%' }}>
      <Typography variant="h5" fontWeight="bold" gutterBottom>
        Goals
      </Typography>

      <GoalFilters
        status={status}
        complexity={complexity}
        onStatusChange={setStatus}
        onComplexityChange={setComplexity}
      />

      {isLoading && (
        <Box>
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} variant="rounded" height={72} sx={{ mb: 1 }} />
          ))}
        </Box>
      )}

      {isError && (
        <Alert severity="error">Failed to load goals. Please refresh.</Alert>
      )}

      {!isLoading && !isError && (
        <GoalTree goals={goals ?? []} onEdit={handleEdit} />
      )}

      <Fab
        color="primary"
        aria-label="Add goal"
        onClick={() => { setEditGoal(null); setFormOpen(true); }}
        sx={{ position: 'fixed', bottom: 32, right: 32 }}
      >
        <AddIcon />
      </Fab>

      <GoalFormDialog
        open={formOpen}
        onClose={handleCloseForm}
        editGoal={editGoal}
        allGoals={goals ?? []}
      />
    </Box>
  );
}
