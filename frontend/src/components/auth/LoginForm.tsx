import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { TextField, Button, Box, Alert, CircularProgress } from '@mui/material';
import { loginSchema, type LoginFormData } from '../../schemas/auth.schemas';
import { useLogin } from '../../hooks/useAuth';

export default function LoginForm() {
  const login = useLogin();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormData>({ resolver: zodResolver(loginSchema) });

  const onSubmit = (data: LoginFormData) => {
    login.mutate(data);
  };

  return (
    <Box component="form" onSubmit={handleSubmit(onSubmit)} sx={{ mt: 1 }}>
      {login.isError && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {(login.error as { response?: { data?: { error?: { message?: string } } } })?.response?.data?.error?.message ||
            'Invalid email or password'}
        </Alert>
      )}

      <TextField
        label="Email"
        type="email"
        fullWidth
        margin="normal"
        {...register('email')}
        error={!!errors.email}
        helperText={errors.email?.message}
      />

      <TextField
        label="Password"
        type="password"
        fullWidth
        margin="normal"
        {...register('password')}
        error={!!errors.password}
        helperText={errors.password?.message}
      />

      <Button
        type="submit"
        fullWidth
        variant="contained"
        sx={{ mt: 2 }}
        disabled={login.isPending}
        startIcon={login.isPending ? <CircularProgress size={18} /> : undefined}
      >
        {login.isPending ? 'Signing in...' : 'Sign In'}
      </Button>
    </Box>
  );
}
