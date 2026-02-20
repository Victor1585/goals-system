import { Box, FormControl, InputLabel, Select, MenuItem } from '@mui/material';

interface GoalFiltersProps {
  status: string;
  complexity: string;
  onStatusChange: (v: string) => void;
  onComplexityChange: (v: string) => void;
}

export default function GoalFilters({
  status,
  complexity,
  onStatusChange,
  onComplexityChange,
}: GoalFiltersProps) {
  return (
    <Box sx={{ display: 'flex', gap: 2, mb: 2 }}>
      <FormControl size="small" sx={{ minWidth: 140 }}>
        <InputLabel>Status</InputLabel>
        <Select value={status} label="Status" onChange={(e) => onStatusChange(e.target.value)}>
          <MenuItem value="">All</MenuItem>
          <MenuItem value="not_started">Not Started</MenuItem>
          <MenuItem value="in_progress">In Progress</MenuItem>
          <MenuItem value="completed">Completed</MenuItem>
          <MenuItem value="archived">Archived</MenuItem>
        </Select>
      </FormControl>

      <FormControl size="small" sx={{ minWidth: 140 }}>
        <InputLabel>Complexity</InputLabel>
        <Select value={complexity} label="Complexity" onChange={(e) => onComplexityChange(e.target.value)}>
          <MenuItem value="">All</MenuItem>
          <MenuItem value="easy">Easy</MenuItem>
          <MenuItem value="medium">Medium</MenuItem>
          <MenuItem value="hard">Hard</MenuItem>
          <MenuItem value="epic">Epic</MenuItem>
        </Select>
      </FormControl>
    </Box>
  );
}
