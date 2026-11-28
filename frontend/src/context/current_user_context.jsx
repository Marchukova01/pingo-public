import { createContext, useCallback, useContext, useEffect, useState } from 'react';
import * as authApi from '../api/auth';

const CurrentUserContext = createContext(null);

export function CurrentUserProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  const refreshUser = useCallback(async () => {
    try {
      const current = await authApi.getMe();
      setUser(current);
      return current;
    } catch {
      setUser(null);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { refreshUser(); }, [refreshUser]);

  const logout = useCallback(async () => {
    try { await authApi.logout(); } finally { setUser(null); }
  }, []);
  const updateUser = useCallback((updated) => setUser(updated), []);

  return (
    <CurrentUserContext.Provider value={{ user, loading, logout, updateUser, refreshUser }}>
      {children}
    </CurrentUserContext.Provider>
  );
}

export function useCurrentUser() {
  const ctx = useContext(CurrentUserContext);
  if (!ctx) throw new Error('useCurrentUser ?????? ?????????????? ?????? CurrentUserProvider');
  return ctx;
}
