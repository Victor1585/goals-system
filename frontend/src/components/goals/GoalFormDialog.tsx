import { useEffect } from 'react';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  CircularProgress,
  Alert,
  Box,
} from '@mui/material';
import { createGoalSchema, type CreateGoalData } from '../../schemas/goal.schemas';
import { useCreateGoal, useUpdateGoal } from '../../hooks/useGoals';
import type { GoalWithChildren } from '../../types/goal';

interface GoalFormDialogProps {
  open: boolean;
  onClose: () => void;
  editGoal?: GoalWithChildren | null;
  parentId?: number | null;
  allGoals?: GoalWithChildren[];
}

export default function GoalFormDialog({
  open,
  onClose,
  editGoal,
  parentId,
  allGoals = [],
}: GoalFormDialogProps) {
  const createMutation = useCreateGoal();
  const updateMutation = useUpdateGoal();
  const isEdit = !!editGoal;

  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { errors },
  } = useForm<CreateGoalData>({
    resolver: zodResolver(createGoalSchema),
    defaultValues: {
      title: '',
      description: '',
      complexity: 'medium',
      status: 'not_started',
      parent_id: parentId ?? null,
    },
  });

  useEffect(() => {
    if (editGoal) {
      reset({
        title: editGoal.title,
        description: editGoal.description,
        complexity: editGoal.complexity,
        status: editGoal.status,
        parent_id: editGoal.parent_id,
        due_date: editGoal.due_date ?? undefined,
      });
    } else {
      reset({
        title: '',
        description: '',
        complexity: 'medium',
        status: 'not_started',
        parent_id: parentId ?? null,
      });
    }
  }, [editGoal, parentId, reset, open]);

  const mutation = isEdit ? updateMutation : createMutation;
  const isPending = mutation.isPending;
  const isError = mutation.isError;

  const onSubmit = (data: CreateGoalData) => {
    if (isEdit && editGoal) {
      updateMutation.mutate(
        { id: editGoal.id, data },
        { onSuccess: onClose }
      );
    } else {
      createMutation.mutate(data, { onSuccess: onClose });
    }
  };

  // Flatten goals for parent selector
  const flatGoals: GoalWithChildren[] = [];
  const flatten = (goals: GoalWithChildren[]) => {
    for (const g of goals) {
      if (!editGoal || g.id !== editGoal.id) {
        flatGoals.push(g);
        if (g.children) flatten(g.children);
      }
    }
  };
  flatten(allGoals);

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>{isEdit ? 'Edit Goal' : 'New Goal'}</DialogTitle>
      <DialogContent>
        <Box component="form" id="goal-form" onSubmit={handleSubmit(onSubmit)} sx={{ pt: 1 }}>
          {isError && (
            <Alert severity="error" sx={{ mb: 2 }}>
              Something went wrong. Please try again.
            </Alert>
          )}

          <TextField
            label="Title"
            fullWidth
            margin="normal"
            {...register('title')}
            error={!!errors.title}
            helperText={errors.title?.message}
          />

          <TextField
            label="Description (optional)"
            fullWidth
            margin="normal"
            multiline
            rows={3}
            {...register('description')}
            error={!!errors.description}
            helperText={errors.description?.message}
          />

          <Box sx={{ display: 'flex', gap: 2, mt: 1 }}>
            <Controller
              name="complexity"
              control={control}
              render={({ field }) => (
                <FormControl fullWidth size="small">
                  <InputLabel>Complexity</InputLabel>
                  <Select {...field} label="Complexity">
                    <MenuItem value="easy">Easy</MenuItem>
                    <MenuItem value="medium">Medium</MenuItem>
                    <MenuItem value="hard">Hard</MenuItem>
                    <MenuItem value="epic">Epic</MenuItem>
                  </Select>
                </FormControl>
              )}
            />

            <Controller
              name="status"
              control={control}
              render={({ field }) => (
                <FormControl fullWidth size="small">
                  <InputLabel>Status</InputLabel>
                  <Select {...field} label="Status">
                    <MenuItem value="not_started">Not Started</MenuItem>
                    <MenuItem value="in_progress">In Progress</MenuItem>
                    <MenuItem value="completed">Completed</MenuItem>
                    <MenuItem value="archived">Archived</MenuItem>
                  </Select>
                </FormControl>
              )}
            />
          </Box>

          <Controller
            name="parent_id"
            control={control}
            render={({ field }) => (
              <FormControl fullWidth size="small" sx={{ mt: 2 }}>
                <InputLabel>Parent Goal (optional)</InputLabel>
                <Select
                  {...field}
                  value={field.value ?? ''}
                  onChange={(e) => field.onChange(e.target.value === '' ? null : Number(e.target.value))}
                  label="Parent Goal (optional)"
                >
                  <MenuItem value="">None (top-level)</MenuItem>
                  {flatGoals.map((g) => (
                    <MenuItem key={g.id} value={g.id}>
                      {g.title}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
            )}
          />

          <TextField
            label="Due Date (optional)"
            type="date"
            fullWidth
            margin="normal"
            InputLabelProps={{ shrink: true }}
            {...register('due_date')}
            error={!!errors.due_date}
            helperText={errors.due_date?.message}
          />
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={isPending}>
          Cancel
        </Button>
        <Button
          type="submit"
          form="goal-form"
          variant="contained"
          disabled={isPending}
          startIcon={isPending ? <CircularProgress size={16} /> : undefined}
        >
          {isPending ? 'Saving...' : isEdit ? 'Save Changes' : 'Create Goal'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
