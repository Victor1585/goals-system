import { Link } from 'react-router-dom';
import { Container, Box, Typography, Paper } from '@mui/material';
import LoginForm from '../components/auth/LoginForm';

export default function LoginPage() {
  return (
    <Container maxWidth="xs">
      <Box sx={{ mt: 8, display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
        <Paper sx={{ p: 4, width: '100%' }}>
          <Typography variant="h5" fontWeight="bold" gutterBottom>
            Goals System
          </Typography>
          <Typography variant="body2" color="text.secondary" gutterBottom>
            Sign in to your account
          </Typography>
          <LoginForm />
          <Box sx={{ mt: 2, textAlign: 'center' }}>
            <Typography variant="body2">
              Don&apos;t have an account?{' '}
              <Link to="/register" style={{ textDecoration: 'none' }}>
                Register
              </Link>
            </Typography>
          </Box>
        </Paper>
      </Box>
    </Container>
  );
}
