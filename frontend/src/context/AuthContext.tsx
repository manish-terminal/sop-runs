'use client';

import React, { createContext, useContext, useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { fetchAPI } from '@/lib/api';

interface User {
  id: string;
  email: string;
  name: string;
  role: 'ops-admin' | 'field-worker';
  orgId: string;
}

interface AuthContextType {
  user: User | null;
  token: string | null;
  isLoading: boolean;
  login: (token: string, user: User) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  useEffect(() => {
    async function initAuth() {
      const storedToken = localStorage.getItem('sessionToken');
      if (storedToken) {
        try {
          const userData = await fetchAPI('/auth/me', {
            headers: { 'Authorization': `Bearer ${storedToken}` }
          });
          setToken(storedToken);
          setUser(userData);
        } catch (err) {
          console.error('Auth init failed:', err);
          localStorage.removeItem('sessionToken');
        }
      }
      setIsLoading(false);
    }
    initAuth();
  }, []);

  const login = (newToken: string, newUser: User) => {
    localStorage.setItem('sessionToken', newToken);
    setToken(newToken);
    setUser(newUser);
    if (newUser.role === 'ops-admin') {
      router.push('/dashboard');
    } else {
      router.push('/feed');
    }
  };

  const logout = async () => {
    try {
      await fetchAPI('/auth/logout', { method: 'POST' });
    } catch (err) {
      console.error('Logout API failed:', err);
    } finally {
      localStorage.removeItem('sessionToken');
      setToken(null);
      setUser(null);
      router.push('/login');
    }
  };

  return (
    <AuthContext.Provider value={{ user, token, isLoading, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
