import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { BrowserRouter, Route, Routes } from 'react-router'
import { Auth } from './auth/Auth'
import { ProtectedLayer } from './auth/ProtectedLayer'
import { Login } from './Login/Login'
import { Toaster } from './components/ui/sonner'
import { Main } from './Main/Main'
 
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={<Auth />}>
          <Route index element={<Login />} />

          <Route element={<ProtectedLayer />}>
            <Route path='main' element={<Main />}>
              <Route index element={<div>Topics</div>} />
              <Route path='posts/:topicId' element={<div>Posts</div>} />
            </Route>
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
    <Toaster position='top-right' />
  </StrictMode>,
)
