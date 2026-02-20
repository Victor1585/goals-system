import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';
import { loginRequest, registerRequest, logoutRequest } from '../api/auth.api';

export function useLogin() {
  const { setAuth } = useAuthStore();
  const navigate = useNavigate();

  return useMutation({
    mutationFn: loginRequest,
    onSuccess: ({ access_token, user }) => {
      setAuth(access_token, user);
      navigate('/goals');
    },
  });
}

export function useRegister() {
  const navigate = useNavigate();

  return useMutation({
    mutationFn: registerRequest,
    onSuccess: () => {
      navigate('/login');
    },
  });
}

export function useLogout() {
  const { clearAuth } = useAuthStore();
  const navigate = useNavigate();

  return useMutation({
    mutationFn: logoutRequest,
    onSuccess: () => {
      clearAuth();
      navigate('/login');
    },
    onError: () => {
      // Clear auth even if API call fails
      clearAuth();
      navigate('/login');
    },
  });
}
