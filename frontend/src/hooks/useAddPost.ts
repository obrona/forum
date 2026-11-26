import { toast } from "sonner";
import { api, getErrorMessage } from "./api";
import type { Post } from "./usePost";

interface AddPostReply {
  topic_id: number;
  page: number;
  post: Post;
}

export async function addPost(token: string, topic_id: number, content: string): Promise<AddPostReply | null> {
  try {
     const resp = await api.post('/posts', 
      {
        topic_id,
        content,
      },
      {
        headers: { Authorization: `Bearer ${token}` }
      }
    );

    return resp.data;
  } catch (err) {
    toast.error(getErrorMessage(err));
    return null;
  }
 
}