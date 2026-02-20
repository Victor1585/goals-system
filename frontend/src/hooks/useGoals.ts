import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  fetchGoals,
  fetchGoalStats,
  createGoal,
  updateGoal,
  deleteGoal,
  type GoalListParams,
} from '../api/goals.api';
import type { UpdateGoalData, CreateGoalData } from '../schemas/goal.schemas';
import type { GoalWithChildren } from '../types/goal';

export const GOALS_KEY = ['goals'] as const;
export const STATS_KEY = ['goals', 'stats'] as const;

export function useGoals(params?: GoalListParams) {
  return useQuery({
    queryKey: [...GOALS_KEY, params],
    queryFn: () => fetchGoals(params),
  });
}

export function useGoalStats() {
  return useQuery({
    queryKey: STATS_KEY,
    queryFn: fetchGoalStats,
  });
}

export function useCreateGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateGoalData) => createGoal(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: GOALS_KEY });
      qc.invalidateQueries({ queryKey: STATS_KEY });
    },
  });
}

export function useUpdateGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateGoalData }) => updateGoal(id, data),
    onMutate: async ({ id, data }) => {
      await qc.cancelQueries({ queryKey: GOALS_KEY });
      const snapshot = qc.getQueryData<GoalWithChildren[]>([...GOALS_KEY]);

      qc.setQueryData([...GOALS_KEY], (old: GoalWithChildren[] | undefined) => {
        if (!old) return old;
        return patchGoalInTree(old, id, data);
      });

      return { snapshot };
    },
    onError: (_err, _vars, context) => {
      if (context?.snapshot) {
        qc.setQueryData([...GOALS_KEY], context.snapshot);
      }
    },
    onSettled: () => {
      qc.invalidateQueries({ queryKey: GOALS_KEY });
      qc.invalidateQueries({ queryKey: STATS_KEY });
    },
  });
}

export function useDeleteGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => deleteGoal(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: GOALS_KEY });
      qc.invalidateQueries({ queryKey: STATS_KEY });
    },
  });
}

function patchGoalInTree(
  goals: GoalWithChildren[],
  id: number,
  patch: UpdateGoalData
): GoalWithChildren[] {
  return goals.map((g) => {
    if (g.id === id) {
      return { ...g, ...patch };
    }
    if (g.children?.length) {
      return { ...g, children: patchGoalInTree(g.children, id, patch) };
    }
    return g;
  });
}
