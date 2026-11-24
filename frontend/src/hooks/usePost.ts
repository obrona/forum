import { useContext, useEffect, useState } from "react";
import { api, getErrorMessage } from "./api";
import { toast } from "sonner";
import { AuthContext } from "@/Auth/Auth";
import axios from "axios";
import { fetchEventSource, type EventSourceMessage, EventStreamContentType } from "@microsoft/fetch-event-source";



export interface Post {
  id: number;
  content: string;
  user_id: number;
  updated_at: string;
  username: string;
}

export interface PostReply {
  page: number;
  total_pages: number;
  posts: Post[]
}

export interface UpdatePostReply {
  topic_id: number;
  page: number;
  post: Post;
}

class RetriableError extends Error {}
class FatalError extends Error {}

async function get_posts(token: string, topic_id: number, page: number | null, signal?: AbortSignal): Promise<PostReply | null> {
  try {
    const resp = await api.get<PostReply>(`/posts/${topic_id}`, {
      params: page != null ? { page } : undefined,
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

export function usePost(topic_id: number, page: number | null) {
  const [posts, setPosts] = useState<Post[]>([]);
  const [currPage, setCurrPage] = useState<number>(0);
  const [lastPage, setLastPage] = useState<number>(0);
  const [reload, setReload] = useState<boolean>(false);
  const auth = useContext(AuthContext);

  useEffect(() => {
    const controller = new AbortController();
    get_posts(auth.token, topic_id, page, controller.signal)
      .then(data => {
        if (data === null || controller.signal.aborted) {
          setCurrPage(0);
          setLastPage(0);
          setPosts([]);
          return;
        }

        setCurrPage(data!.page);
        setLastPage(data!.total_pages);
        setPosts(data!.posts);
      });

    return () => controller.abort();
  }, [auth.token, topic_id, page, reload]);
  

  useEffect(() => {
    if (currPage === 0) return;

    const ctrl = new AbortController();
    const url = `${import.meta.env.VITE_BACKEND_URL}/posts/${topic_id}/stream?page=${currPage}`;

    fetchEventSource(url, {
      signal: ctrl.signal,

      headers: {
        Authorization: `Bearer ${auth.token}`
      },

      openWhenHidden: true, 

      async onopen(response: Response) {
        // server sends "text/event-stream; charset=utf-8", so don't compare exactly
        if (response.ok && response.headers.get('content-type')?.startsWith(EventStreamContentType)) {
            return; // everything's good
        } else if (response.status >= 400 && response.status < 500 && response.status !== 429) {
            // client-side errors are usually non-retriable:
            toast('post stream fatal error');
            throw new FatalError();
        } else {
            toast('post stream retriable error');
            throw new RetriableError();
        }
      },

      onmessage(ev: EventSourceMessage) {
        if (ev.event === 'update') {
          const post_to_update: Post = JSON.parse(ev.data);
          // use functional updates: `posts` captured by this closure is stale
          setPosts(prev => {
            const old_post_idx = prev.findIndex(p => p.id === post_to_update.id);
            if (old_post_idx === -1) {
              // new post so add it to the back.
              return [...prev, post_to_update].sort((a: Post, b: Post) => a.id - b.id);
            }
            if (new Date(prev[old_post_idx].updated_at) >= new Date(post_to_update.updated_at)) return prev;
            return [...prev.slice(0, old_post_idx), post_to_update, ...prev.slice(old_post_idx + 1)];
          });
        } 

        else if (ev.event === 'resync') {
          setReload(r => !r);
          return;
        }
      },

      onclose() {
        // if the server closes the connection unexpectedly, retry:
        throw new RetriableError();
      },

      onerror(err) {
        if (err instanceof FatalError) {
          throw err; // rethrow to stop the operation
        } else {
          // do nothing to automatically retry. You can also
          // return a specific retry interval here.
        }
      }
    });

    return () => ctrl.abort();
  }, [auth.token, topic_id, currPage]);

  async function update_post(post_id: number, content: string): Promise<boolean> {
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
      setPosts(posts.map(p => {
        if (p.id !== data.post.id) return p;
        return data.post;
      }));
      return true;
    } catch (err) {
      toast(getErrorMessage(err));
      return false;
    }
  }

  return {
    posts,
    currPage,
    lastPage,
    update_post,
  }
}