import { useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  Chip,
  IconButton,
  Collapse,
  Tooltip,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogContentText,
  DialogActions,
  Button,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import ExpandLessIcon from '@mui/icons-material/ExpandLess';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import type { GoalWithChildren, Complexity, GoalStatus } from '../../types/goal';
import CompleteButton from './CompleteButton';
import ChildProgress from './ChildProgress';
import { useDeleteGoal } from '../../hooks/useGoals';

const COMPLEXITY_COLORS: Record<Complexity, 'success' | 'warning' | 'error' | 'secondary'> = {
  easy: 'success',
  medium: 'warning',
  hard: 'error',
  epic: 'secondary',
};

const STATUS_LABELS: Record<GoalStatus, string> = {
  not_started: 'Not Started',
  in_progress: 'In Progress',
  completed: 'Completed',
  archived: 'Archived',
};

interface GoalCardProps {
  goal: GoalWithChildren;
  onEdit: (goal: GoalWithChildren) => void;
  depth?: number;
}

export default function GoalCard({ goal, onEdit, depth = 0 }: GoalCardProps) {
  const [expanded, setExpanded] = useState(depth === 0);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const deleteGoal = useDeleteGoal();

  const hasChildren = goal.children?.length > 0;

  const handleDelete = () => {
    deleteGoal.mutate(goal.id);
    setDeleteOpen(false);
  };

  return (
    <Box sx={{ mb: 1 }}>
      <Card
        variant="outlined"
        sx={{
          opacity: goal.status === 'archived' ? 0.6 : 1,
          borderLeft: goal.status === 'completed' ? '3px solid #4caf50' : undefined,
        }}
      >
        <CardContent sx={{ pb: '12px !important' }}>
          <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1 }}>
            <CompleteButton goalId={goal.id} status={goal.status} />

            <Box sx={{ flexGrow: 1, minWidth: 0 }}>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                <Typography
                  variant="body1"
                  fontWeight={500}
                  sx={{
                    textDecoration: goal.status === 'completed' ? 'line-through' : undefined,
                    color: goal.status === 'archived' ? 'text.disabled' : undefined,
                  }}
                >
                  {goal.title}
                </Typography>
                <Chip
                  label={goal.complexity}
                  size="small"
                  color={COMPLEXITY_COLORS[goal.complexity]}
                  variant="outlined"
                />
                <Chip
                  label={STATUS_LABELS[goal.status]}
                  size="small"
                  variant="filled"
                />
              </Box>

              {goal.description && (
                <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                  {goal.description}
                </Typography>
              )}

              {hasChildren && <ChildProgress children={goal.children} />}
            </Box>

            <Box sx={{ display: 'flex', alignItems: 'center', flexShrink: 0 }}>
              <Tooltip title="Edit">
                <IconButton size="small" onClick={() => onEdit(goal)}>
                  <EditIcon fontSize="small" />
                </IconButton>
              </Tooltip>
              <Tooltip title="Delete">
                <IconButton size="small" onClick={() => setDeleteOpen(true)} color="error">
                  <DeleteIcon fontSize="small" />
                </IconButton>
              </Tooltip>
              {hasChildren && (
                <Tooltip title={expanded ? 'Collapse' : 'Expand'}>
                  <IconButton size="small" onClick={() => setExpanded((v) => !v)}>
                    {expanded ? <ExpandLessIcon fontSize="small" /> : <ExpandMoreIcon fontSize="small" />}
                  </IconButton>
                </Tooltip>
              )}
            </Box>
          </Box>
        </CardContent>
      </Card>

      {/* Nested children */}
      {hasChildren && (
        <Collapse in={expanded}>
          <Box sx={{ ml: 4, mt: 1 }}>
            {goal.children.map((child) => (
              <GoalCard key={child.id} goal={child} onEdit={onEdit} depth={depth + 1} />
            ))}
          </Box>
        </Collapse>
      )}

      {/* Delete confirmation dialog */}
      <Dialog open={deleteOpen} onClose={() => setDeleteOpen(false)}>
        <DialogTitle>Delete goal?</DialogTitle>
        <DialogContent>
          <DialogContentText>
            &ldquo;{goal.title}&rdquo;
            {goal.children?.length > 0 && (
              <> — this will also delete {goal.children.length} child goal(s).</>
            )}
          </DialogContentText>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteOpen(false)}>Cancel</Button>
          <Button onClick={handleDelete} color="error" variant="contained">
            Delete
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
