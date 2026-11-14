import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { BrowserRouter, Route, Routes } from 'react-router'
import { Auth } from './auth/Auth'
import { ProtectedLayer } from './auth/ProtectedLayer'
import { Login } from './Login/Login'
import { ToastContainer } from 'react-toastify'
 
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={<Auth />}>
          <Route index element={<Login />} />

          <Route element={<ProtectedLayer />}>
            <Route path='/main' element={<div>main</div>} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
    <ToastContainer position="top-right" autoClose={3000} />
  </StrictMode>,
)
