import { createContext } from "react";
import { useAuth } from "../hooks/useAuth";
import { Outlet } from "react-router";

export const AuthContext = createContext<ReturnType<typeof useAuth>>({
  user: undefined,
  token: '',
  loading: false,
  signup: async () => true,
  login: async () => true,
  update: async () => true,
  logout: async () => {},
});

export function Auth() {
  const authStuff = useAuth();

  return (
    <AuthContext value={authStuff}>
      <Outlet />
    </AuthContext>
  )
}