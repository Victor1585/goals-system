import { z } from 'zod';

const complexityEnum = z.enum(['easy', 'medium', 'hard', 'epic']);
const statusEnum = z.enum(['not_started', 'in_progress', 'completed', 'archived']);

export const createGoalSchema = z.object({
  title: z
    .string()
    .min(1, 'Title is required')
    .max(200, 'Title must be 200 characters or less'),
  description: z.string().max(2000).optional().default(''),
  complexity: complexityEnum.default('medium'),
  status: statusEnum.default('not_started'),
  parent_id: z.number().nullable().optional(),
  due_date: z
    .string()
    .optional()
    .refine(
      (val) => !val || new Date(val) > new Date(),
      'Due date must be in the future'
    ),
});

export const updateGoalSchema = createGoalSchema.partial();

export type CreateGoalData = z.infer<typeof createGoalSchema>;
export type UpdateGoalData = z.infer<typeof updateGoalSchema>;

// Valid status transitions (mirrors backend status_machine.go)
export const VALID_TRANSITIONS: Record<string, string[]> = {
  not_started: ['in_progress', 'archived'],
  in_progress: ['completed', 'not_started', 'archived'],
  completed: ['in_progress'],
  archived: [],
};

export function isValidTransition(from: string, to: string): boolean {
  return VALID_TRANSITIONS[from]?.includes(to) ?? false;
}
