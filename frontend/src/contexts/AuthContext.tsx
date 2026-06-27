'use client';

import { createContext, useCallback, useContext, useEffect, useReducer, type ReactNode } from 'react';
import { login as apiLogin, register as apiRegister } from '@/services/api';

interface AuthState {
  token: string | null;
  loading: boolean;
}

type AuthAction =
  | { type: 'LOGIN'; token: string }
  | { type: 'LOGOUT' }
  | { type: 'RESTORE'; token: string };

function authReducer(state: AuthState, action: AuthAction): AuthState {
  switch (action.type) {
    case 'LOGIN':
    case 'RESTORE':
      return { token: action.token, loading: false };
    case 'LOGOUT':
      return { token: null, loading: false };
    default:
      return state;
  }
}

interface AuthContextValue extends AuthState {
  register: (email: string, password: string) => Promise<string | null>;
  login: (email: string, password: string) => Promise<string | null>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(authReducer, { token: null, loading: true });

  // 恢复本地 token
  useEffect(() => {
    const stored = localStorage.getItem('token');
    if (stored) {
      dispatch({ type: 'RESTORE', token: stored });
    } else {
      dispatch({ type: 'LOGOUT' });
    }
  }, []);

  const register = useCallback(async (email: string, password: string): Promise<string | null> => {
    const res = await apiRegister(email, password);
    if (res.code === 200 && res.data?.token) {
      localStorage.setItem('token', res.data.token);
      dispatch({ type: 'LOGIN', token: res.data.token });
      return null;
    }
    return res.msg || '注册失败';
  }, []);

  const login = useCallback(async (email: string, password: string): Promise<string | null> => {
    const res = await apiLogin(email, password);
    if (res.code === 200 && res.data?.token) {
      localStorage.setItem('token', res.data.token);
      dispatch({ type: 'LOGIN', token: res.data.token });
      return null;
    }
    return res.msg || '登录失败';
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem('token');
    dispatch({ type: 'LOGOUT' });
  }, []);

  return (
    <AuthContext.Provider value={{ ...state, register, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth 必须在 AuthProvider 内使用');
  }
  return ctx;
}
