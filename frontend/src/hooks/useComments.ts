import { AuthContext } from "@/Auth/Auth";
import { useContext, useEffect, useRef, useState } from "react";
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
      { headers: { Authorization: `Bearer ${token}` }},
    );

    const data = res.data;
    return data.page;
  } catch (err) {
    toast(getErrorMessage(err));
    return null;
  }
}

// TODO add stream listening for comment page updates.
// Holds one page of comments. Nothing is fetched until goToPage is called:
// the caller decides when to load and which page to show.
export function useComments(post_id: number, parent_comment_id: number | null) {
  // page being shown, as reported by the server
  const [currPage, setCurrPage] = useState<number>(1);
  const [lastPage, setLastPage] = useState<number>(1);
  const [comments, setComments] = useState<Comment[]>([]);

  const auth = useContext(AuthContext);
  const ctrlRef = useRef<AbortController | null>(null);

  // abort an in-flight fetch on unmount
  useEffect(() => () => ctrlRef.current?.abort(), []);

  // Fetch a page and show it; null means the last page.
  // Always fetches, even if that page is already shown, so it also works as a refresh.
  async function goToPage(page: number | null) {
    ctrlRef.current?.abort();
    const ctrl = new AbortController();
    ctrlRef.current = ctrl;

    const data = await getComments(post_id, parent_comment_id, page, auth.token, ctrl.signal);
    if (data === null || ctrl.signal.aborted) return;

    setCurrPage(data.page);
    setLastPage(data.total_pages);
    setComments(data.comments);
  }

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
    goToPage,
    updateComment,
  }
}

export type CommentsState = ReturnType<typeof useComments>;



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