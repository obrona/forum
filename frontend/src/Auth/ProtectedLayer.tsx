import { useContext } from "react";
import { AuthContext } from "./Auth";
import { Navigate, Outlet } from "react-router";

export function ProtectedLayer() {
  const { user, loading } = useContext(AuthContext);

  if (loading) {
    return <div>Loading...</div>
  }

  if (!user) {
    return <Navigate to='/' replace />
  }

  return <Outlet />
}