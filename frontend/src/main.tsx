import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { BrowserRouter, Route, Routes } from 'react-router'
import { Auth } from './Auth/Auth'
import { ProtectedLayer } from './Auth/ProtectedLayer'
import { Login } from './Login/Login'
import { Toaster } from './components/ui/sonner'
import { Main } from './Main/Main'
import { Topics } from './Main/Topics'
import { Posts } from './Main/Posts'
import { AddPost } from './Main/AddPost'
import { PostAndComments } from './Main/Comments'
import { MyPosts } from './Main/MyPosts'
 
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={<Auth />}>
          <Route index element={<Login />} />

          <Route element={<ProtectedLayer />}>
            <Route path='main' element={<Main />}>
              <Route index element={<Topics />} />
              <Route path='posts/:topicId/:topic' element={<Posts />} />
              <Route path='add-post' element={<AddPost />} />
              <Route path='my-posts' element={<MyPosts />} />
              <Route path='comments/:postId' element={<PostAndComments />} />
            </Route>
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
    <Toaster position='top-right' />
  </StrictMode>,
)
