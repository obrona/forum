import { useEffect, useState } from "react";
import { api } from "./api";

interface User {
  id: number;
  username: string;
  email: string;
}

interface UserAndToken extends User {
  token: string;
}

export function useAuth() {
  const [loading, setLoading] = useState<boolean>(true);
  const [token, setToken] = useState<string>('');
  const [user, setUser] = useState<User>();

  useEffect(() => {
    const token = localStorage.getItem('forum');
    if (token == null) {
      setLoading(false);
      return;
    }

    setLoading(true);
    setToken(token);
    
    api.get<User>('/refresh-token', {
      headers: {
        Authorization: `Bearer ${token}`
      }
    }).then(resp => {
      setUser(resp.data);
    }).finally(() => setLoading(false));
    
  }, []);

  async function signup(username: string, email: string, password: string) {
    try {
      const resp = await api.post<UserAndToken>('/signup', {
        username,
        email,
        password,
      });
      const { token, ...user } = resp.data;
      setUser(user);
      setToken(token);
      localStorage.setItem('forum', token);
    } catch (err) {
      console.log(err);
    }
  }

  async function login(username: string, password: string) {
    try {
      const resp = await api.post<UserAndToken>('/login', {
        username, 
        password,
      });
      const { token, ...user } = resp.data;
      setUser(user);
      setToken(token);
      localStorage.setItem('forum', token);
    } catch (err) {
      console.log(err);
    }
  }

  return {
    user,
    loading,
    signup,
    login,
  }
}