export type Complexity = 'easy' | 'medium' | 'hard' | 'epic';
export type GoalStatus = 'not_started' | 'in_progress' | 'completed' | 'archived';

export interface Goal {
  id: number;
  title: string;
  description: string;
  complexity: Complexity;
  status: GoalStatus;
  parent_id: number | null;
  due_date: string | null;
  completed_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface GoalWithChildren extends Goal {
  children: GoalWithChildren[];
}

export interface GoalStats {
  total: number;
  completed: number;
  in_progress: number;
  completion_rate: number;
  by_complexity: Record<Complexity, number>;
  recently_completed: Goal[];
}
