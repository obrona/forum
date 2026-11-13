import { Card, CardDescription, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { useState } from "react"
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";

export function LoginPage() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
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
    
          <Label className="mt-4 mb-1">Password</Label>
          <Input 
            type='password'
            value={password}
            onChange={e => setPassword(e.target.value)}
          />

          <Button className='mt-4'>Login</Button>
          <Button className='mt-2' variant='outline'>Sign Up</Button>
        </CardContent>
      </Card>
    </div>
  )
}