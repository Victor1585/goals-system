import { api } from '../lib/axios';
import type { GoalWithChildren, GoalStats } from '../types/goal';
import type { CreateGoalData, UpdateGoalData } from '../schemas/goal.schemas';

export interface GoalListParams {
  status?: string;
  complexity?: string;
}

export async function fetchGoals(params?: GoalListParams): Promise<GoalWithChildren[]> {
  const { data } = await api.get<{ data: { goals: GoalWithChildren[] } }>('/goals', { params });
  return data.data.goals;
}

export async function fetchGoal(id: number): Promise<GoalWithChildren> {
  const { data } = await api.get<{ data: { goal: GoalWithChildren } }>(`/goals/${id}`);
  return data.data.goal;
}

function cleanPayload<T extends { due_date?: string | null }>(payload: T): T {
  const cleaned = { ...payload };
  if (!cleaned.due_date) delete cleaned.due_date;
  return cleaned;
}

export async function createGoal(payload: CreateGoalData): Promise<GoalWithChildren> {
  const { data } = await api.post<{ data: { goal: GoalWithChildren } }>('/goals', cleanPayload(payload));
  return data.data.goal;
}

export async function updateGoal(id: number, payload: UpdateGoalData): Promise<GoalWithChildren> {
  const { data } = await api.patch<{ data: { goal: GoalWithChildren } }>(`/goals/${id}`, cleanPayload(payload));
  return data.data.goal;
}

export async function deleteGoal(id: number): Promise<void> {
  await api.delete(`/goals/${id}`);
}

export async function fetchGoalStats(): Promise<GoalStats> {
  const { data } = await api.get<{ data: GoalStats }>('/goals/stats');
  return data.data;
}
