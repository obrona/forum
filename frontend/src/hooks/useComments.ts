import { AuthContext } from "@/Auth/Auth";
import { useContext, useEffect, useState } from "react";
import { api, getErrorMessage } from "./api";
import { toast } from "sonner";
import { type Post, type UpdatePostReply } from "./usePost";
import axios from "axios";

export interface Comment {
  id: number;
  post_id: number;
  parent_comment_id: number | null;
  content: string;
  user_id: number;
  username: string;
  updated_at: string;
}

interface GetCommentReply {
  page: number;
  total_pages: number;
  comments: Comment[];
}

interface UpdateCommentReply {
  post_id: number;
  parent_comment_id: number | null;
  page: number;
  comment: Comment;
}

type CreateCommentReply = UpdateCommentReply;

async function getComments(
  post_id: number, 
  parent_comment_id: number | null, 
  page: number | null, 
  token: string,
  signal: AbortSignal
): Promise<GetCommentReply | null> 
{
  try {
    const res = await api.get<GetCommentReply>(
      `/comments/${post_id}`,
      {
        params: {
          parent_comment_id,
          page,
        },
        headers: {
          Authorization: `Bearer ${token}`
        },
        signal,
      }
    )
    return res.data;
  } catch (err) {
    if (axios.isCancel(err)) return null;
    toast(getErrorMessage(err));
    return null;
  }
}

export async function createComment(post_id: number, parent_comment_id: number | null, content: string, token: string) {
  try {
    const res = await api.post<CreateCommentReply>(
      '/comments',
      { post_id, parent_comment_id, content },
      { headers: { Authorization: `Bearer ${token} `}},
    );

    const data = res.data;
    return data.page;
  } catch (err) {
    toast(getErrorMessage(err));
    return null;
  }
}

// TODO add stream listening for comment page updates.
export function useComments(post_id: number, parent_comment_id: number | null, page: number | null, reload: boolean) {
  const [currPage, setCurrPage] = useState<number>(1);
  const [lastPage, setLastPage] = useState<number>(1);
  // page to request from the backend; null means the last page
  const [requestedPage, setRequestedPage] = useState<number | null>(page);
  const [comments, setComments] = useState<Comment[]>([]);
  
  const auth = useContext(AuthContext);

  useEffect(() => {
    const ctrl = new AbortController();
    getComments(post_id, parent_comment_id, requestedPage, auth.token, ctrl.signal)
      .then(data => {
        if (data === null) return;

        setCurrPage(data.page);
        setLastPage(data.total_pages);
        setComments(data.comments);
      });
    
    return () => ctrl.abort();
  }, [post_id, parent_comment_id, requestedPage, reload]);

  useEffect(() => setRequestedPage(page), [page]);

  async function updateComment(comment_id: number, content: string): Promise<boolean> {
    try {
      const resp = await api.patch<UpdateCommentReply>(
        '/comments',
        { comment_id, content },
        { headers: { Authorization: `Bearer ${auth.token}` } }
      );
      const updated = resp.data.comment;
      setComments(prev => prev.map(c => c.id === updated.id ? updated : c));
      return true;
    } catch (err) {
      toast(getErrorMessage(err));
      return false;
    }
  }

  return {
    currPage,
    lastPage,
    comments,
    setCurrPage: setRequestedPage,
    updateComment,
  }
}



export async function get_post(token: string, post_id: number, signal?: AbortSignal): Promise<Post | null> {
  try {
    const resp = await api.get<Post>(`/post/${post_id}`, {
      headers: { Authorization: `Bearer ${token}` },
      signal
    });
    return resp.data;
  } catch (err) {
    if (axios.isCancel(err)) return null;
    toast(getErrorMessage(err));
    return null;
  }
}


// TODO
// backend create update stream for a single post
// then subscribe to that stream. 
export function useSinglePost(post_id: number) {
  const [post, setPost] = useState<Post | null>(null);
  const auth = useContext(AuthContext);

  useEffect(() => {
    const ctrl = new AbortController();
    get_post(auth.token, post_id, ctrl.signal)
      .then(data => {
        if (data === null) return;
        setPost(data);
      })
    
    return () => ctrl.abort();
  }, [post_id]);

  async function update_single_post(post_id: number, content: string): Promise<boolean> {
    try {
      const resp = await api.patch<UpdatePostReply>(
          '/posts', 
        {
          post_id,
          content,
        }, 
        {
          headers: { Authorization: `Bearer ${auth.token}` }
        }
      );

      const data = resp.data;
      setPost(data.post);
      return true;
    } catch (err) {
      toast(getErrorMessage(err));
      return false;
    }
  }

  return {
    post,
    update_single_post,
  }
}