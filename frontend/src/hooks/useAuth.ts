import { useEffect, useState } from "react";
import { toast } from "sonner";
import { api, getErrorMessage } from "./api";
import { useNavigate } from "react-router";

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
  const [user, setUser] = useState<User | undefined>();
  const navigate = useNavigate();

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
      navigate('/main');
    }).catch(
      err => toast.error(getErrorMessage(err))
    ).finally(
      () => setLoading(false)
    );
    
  }, []);

  async function signup(username: string, email: string, password: string): Promise<boolean> {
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
      return true;
    } catch (err) {
      toast.error(getErrorMessage(err));
      return false;
    }
  }

  async function login(username: string, password: string): Promise<boolean> {
    try {
      const resp = await api.post<UserAndToken>('/login', {
        username, 
        password,
      });
      const { token, ...user } = resp.data;
      setUser(user);
      setToken(token);
      localStorage.setItem('forum', token);
      return true;
    } catch (err) {
      toast.error(getErrorMessage(err));
      return false;
    }
  }

  async function update(username: string | null, email: string | null, password: string | null): Promise<boolean> {
    try {
      const resp = await api.patch<UserAndToken>('/update-login-info', {
        username,
        email,
        password
      }, {
        headers: {
          Authorization: `Bearer ${token}`,
        }
      });
      const { token: newToken, ...user } = resp.data;
      setUser(user);
      setToken(newToken);
      localStorage.setItem('forum', newToken);
      return true;
    } catch (err) {
      toast.error(getErrorMessage(err));
      return false;
    }
  }

  function logout() {
    localStorage.removeItem('forum');
    setToken('');
    setUser(undefined);
    navigate('/');
  }

  return {
    user,
    token,
    loading,
    signup,
    login,
    update,
    logout
  }
}