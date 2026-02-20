import {
  Box,
  Grid,
  Card,
  CardContent,
  Typography,
  Skeleton,
  Alert,
  Chip,
  LinearProgress,
  List,
  ListItem,
  ListItemText,
  Divider,
} from '@mui/material';
import { useGoalStats } from '../hooks/useGoals';

export default function DashboardPage() {
  const { data: stats, isLoading, isError } = useGoalStats();

  if (isLoading) {
    return (
      <Grid container spacing={2}>
        {[1, 2, 3, 4].map((i) => (
          <Grid item xs={12} sm={6} md={3} key={i}>
            <Skeleton variant="rounded" height={100} />
          </Grid>
        ))}
      </Grid>
    );
  }

  if (isError || !stats) {
    return <Alert severity="error">Failed to load dashboard data.</Alert>;
  }

  const statCards = [
    { label: 'Total Goals', value: stats.total },
    { label: 'Completed', value: stats.completed },
    { label: 'In Progress', value: stats.in_progress },
    { label: 'Completion Rate', value: `${Math.round(stats.completion_rate)}%` },
  ];

  const complexityColors: Record<string, string> = {
    easy: '#4caf50',
    medium: '#ff9800',
    hard: '#f44336',
    epic: '#9c27b0',
  };

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold" gutterBottom>
        Dashboard
      </Typography>

      {/* Stat cards */}
      <Grid container spacing={2} sx={{ mb: 4 }}>
        {statCards.map((s) => (
          <Grid item xs={12} sm={6} md={3} key={s.label}>
            <Card variant="outlined">
              <CardContent>
                <Typography variant="body2" color="text.secondary">
                  {s.label}
                </Typography>
                <Typography variant="h4" fontWeight="bold">
                  {s.value}
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>

      <Grid container spacing={3}>
        {/* Goals by complexity */}
        <Grid item xs={12} md={6}>
          <Card variant="outlined">
            <CardContent>
              <Typography variant="subtitle1" fontWeight="bold" gutterBottom>
                By Complexity
              </Typography>
              {Object.entries(stats.by_complexity).map(([complexity, count]) => {
                const pct = stats.total > 0 ? (count / stats.total) * 100 : 0;
                return (
                  <Box key={complexity} sx={{ mb: 1.5 }}>
                    <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5 }}>
                      <Chip
                        label={complexity}
                        size="small"
                        sx={{ bgcolor: complexityColors[complexity], color: '#fff' }}
                      />
                      <Typography variant="body2">{count}</Typography>
                    </Box>
                    <LinearProgress
                      variant="determinate"
                      value={pct}
                      sx={{
                        height: 6,
                        borderRadius: 3,
                        bgcolor: 'grey.200',
                        '& .MuiLinearProgress-bar': { bgcolor: complexityColors[complexity] },
                      }}
                    />
                  </Box>
                );
              })}
              {Object.keys(stats.by_complexity).length === 0 && (
                <Typography variant="body2" color="text.secondary">No goals yet</Typography>
              )}
            </CardContent>
          </Card>
        </Grid>

        {/* Recently completed */}
        <Grid item xs={12} md={6}>
          <Card variant="outlined">
            <CardContent>
              <Typography variant="subtitle1" fontWeight="bold" gutterBottom>
                Recently Completed
              </Typography>
              {stats.recently_completed.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  No completed goals yet
                </Typography>
              ) : (
                <List dense disablePadding>
                  {stats.recently_completed.map((g, idx) => (
                    <Box key={g.id}>
                      <ListItem disableGutters>
                        <ListItemText
                          primary={g.title}
                          secondary={
                            g.completed_at
                              ? new Date(g.completed_at).toLocaleDateString()
                              : undefined
                          }
                        />
                        <Chip label={g.complexity} size="small" sx={{ ml: 1 }} />
                      </ListItem>
                      {idx < stats.recently_completed.length - 1 && <Divider />}
                    </Box>
                  ))}
                </List>
              )}
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}
