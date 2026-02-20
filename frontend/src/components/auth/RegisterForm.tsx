import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { TextField, Button, Box, Alert, CircularProgress } from '@mui/material';
import { registerSchema, type RegisterFormData } from '../../schemas/auth.schemas';
import { useRegister } from '../../hooks/useAuth';

export default function RegisterForm() {
  const registerMutation = useRegister();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterFormData>({ resolver: zodResolver(registerSchema) });

  const onSubmit = (data: RegisterFormData) => {
    registerMutation.mutate({
      email: data.email,
      password: data.password,
      name: data.name,
    });
  };

  return (
    <Box component="form" onSubmit={handleSubmit(onSubmit)} sx={{ mt: 1 }}>
      {registerMutation.isError && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {(registerMutation.error as { response?: { data?: { error?: { message?: string } } } })
            ?.response?.data?.error?.message || 'Registration failed'}
        </Alert>
      )}

      <TextField
        label="Name (optional)"
        fullWidth
        margin="normal"
        {...register('name')}
        error={!!errors.name}
        helperText={errors.name?.message}
      />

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

      <TextField
        label="Confirm Password"
        type="password"
        fullWidth
        margin="normal"
        {...register('confirmPassword')}
        error={!!errors.confirmPassword}
        helperText={errors.confirmPassword?.message}
      />

      <Button
        type="submit"
        fullWidth
        variant="contained"
        sx={{ mt: 2 }}
        disabled={registerMutation.isPending}
        startIcon={registerMutation.isPending ? <CircularProgress size={18} /> : undefined}
      >
        {registerMutation.isPending ? 'Creating account...' : 'Create Account'}
      </Button>
    </Box>
  );
}
