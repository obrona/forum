import { Card, CardDescription, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { useContext, useEffect, useState } from "react"
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { AuthContext } from "@/Auth/Auth";
import { toast } from "sonner";
import { Navigate, useNavigate } from "react-router";

interface LoginPageParams {
  handleSubmit(username: string, password: string): Promise<boolean>;
  toggle(state: string): void;
}

function LoginPage({ handleSubmit, toggle }: LoginPageParams) {
  const auth = useContext(AuthContext);
  
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  
  const navigate = useNavigate();

  async function login() {
    if (!username || !password) {
      toast.error('username or password is missing!');
      return;
    }

    const res = await handleSubmit(username, password);
    if (!res) return;
    navigate('/main');
    
  }

  if (auth.user) return <Navigate to='/main' replace />

  return (
    <div className='min-h-screen min-w-screen flex justify-center items-center'>
      <Card className='w-full max-w-sm'>
        <CardHeader>
          <CardTitle>Login to your account</CardTitle>
          <CardDescription>Enter your username and password to login</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col">
          <Label className="mb-1">Username</Label>
          <Input
            type='string' 
            value={username} 
            onChange={e => setUsername(e.target.value)} 
          />

          <div className="mt-4 mb-1 flex items-center">
            <Label>Password</Label>
            <a 
              className='ml-auto hover:underline cursor-pointer'
              onClick={e => {
                e.preventDefault();
                toggle('reset');
              }}
            >
              Forgot password?
            </a>
          </div>
          <Input 
            type='password'
            value={password}
            onChange={e => setPassword(e.target.value)}
          />

          <Button className='mt-4' onClick={login}>Login</Button>
          <Button className='mt-2' variant='outline' onClick={() => toggle('signup')}>Sign Up</Button>
        </CardContent>
      </Card>
    </div>
  )
}


interface SignUpPageParams {
  handleSubmit(username: string, email: string, password: string): Promise<boolean>;
  toggle(state: string): void;
}

function SignUpPage({ handleSubmit, toggle }: SignUpPageParams) {
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const navigate = useNavigate();

  async function signup() {
    if (!username || !email || ! password) {
      toast.error('username or email or password is missing!');
      return;
    }

    const res = await handleSubmit(username, email, password);
    if (!res) return;
    navigate('/main');
  }

  return (
    <div className='min-h-screen min-w-screen flex justify-center items-center'>
      <Card className='w-full max-w-sm'>
        <CardHeader>
          <CardTitle>Create a new account</CardTitle>
          <CardDescription>Enter your username, email and password to create an account</CardDescription>
        </CardHeader>
        <CardContent className='flex flex-col'>
          <Label className='mb-1'>Username</Label>
          <Input
            type='string' 
            value={username} 
            onChange={e => setUsername(e.target.value)} 
          />
    
          <Label className="mt-4 mb-1">Email</Label>
          <Input 
            type='email'
            value={email}
            onChange={e => setEmail(e.target.value)}
          />

          <Label className='mt-4 mb-1'>Password</Label>
          <Input
            type='password'
            value={password}
            onChange={e => setPassword(e.target.value)}
          />

          <Button className='mt-4' onClick={signup}>Sign Up</Button>
          <Button className='mt-2' variant='outline' onClick={() => toggle('login')}>Login</Button>
        </CardContent>
      </Card>
    </div>
  )
}

interface ResetPasswordPageParams {
  toggle(state: string): void;
}

function ResetPasswordPage({ toggle }: ResetPasswordPageParams) {
  const [email, setEmail] = useState('');
  return (
    <div className="min-h-screen min-w-screen flex justify-center items-center">
      <Card className='w-full max-w-sm'>
        <CardHeader>
          <CardTitle>Reset password</CardTitle>
          <CardDescription>Enter your email to reset your password</CardDescription>
        </CardHeader>
        <CardContent className='flex flex-col'>
          <Label className='mb-1'>Email</Label>
          <Input  
            type='email'
            value={email}
            onChange={e => setEmail(e.target.value)}
          />
          <Button className='mt-4' variant='destructive'>Reset</Button>
          <Button className='mt-2' variant='outline' onClick={() => toggle('login')}>Login</Button>
        </CardContent>
      </Card>
    </div>
  )
}


export function Login() {
  const [state, setState] = useState('login');
  const auth = useContext(AuthContext);

  if (state === 'login') {
    return <LoginPage toggle={setState} handleSubmit={auth.login} />
  } else if (state === 'signup') {
    return <SignUpPage toggle={setState} handleSubmit={auth.signup} />
  } else if (state === 'reset') {
    return <ResetPasswordPage toggle={setState} />
  }
}