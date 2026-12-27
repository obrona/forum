import { useCallback, useContext, useEffect, useRef, useState, type RefCallback } from "react";
import axios from "axios";
import { toast } from "sonner";
import { getTopics, type Topic } from "./topicsApi";
import type { Post } from "./usePost";
import { api, getErrorMessage } from "./api";
import { AuthContext } from "@/Auth/Auth";

export type Order = "desc" | "asc";

export const orderItems: { value: Order; label: string }[] = [
  { value: "desc", label: "Newest first" },
  { value: "asc", label: "Oldest first" },
];

export interface MyPost extends Post {
  topic_id: number;
  topic_content: string;
}

export interface CursorReply {
  posts: MyPost[];
  next_cursor: number | null;
}

async function cursorGetPosts(
  order: Order,
  cursor: number | null,
  token: string,
  signal: AbortSignal
): Promise<CursorReply | null> {
  try {
    const resp = await api.get<CursorReply>("/my-posts/cursor", {
      params: { order, cursor: cursor ?? undefined },
      headers: { Authorization: `Bearer ${token}` },
      signal,
    });
    return resp.data;
  } catch (err) {
    if (axios.isCancel(err)) return null;
    toast(getErrorMessage(err));
    return null;
  }
}

export function useMyPosts() {
  const auth = useContext(AuthContext);

  const [topics, setTopics] = useState<Topic[]>([]);
  const [selectedTopics, setSelectedTopics] = useState<Topic[]>([]);
  const [search, setSearch] = useState("");
  const [order, setOrder] = useState<Order>("desc");

  const [myPosts, setMyPosts] = useState<MyPost[]>([]);
  const [loading, setLoading] = useState(false);
  const [hasMore, setHasMore] = useState(true);
  const [hasError, setHasError] = useState(false);

  const cursorRef = useRef<number | null>(null);
  const hasMoreRef = useRef(true);
  const loadingRef = useRef(false);
  const ctrlRef = useRef<AbortController | null>(null); 

  const hasFilters = search !== "" || selectedTopics.length > 0 || order !== "desc"; 

  const query = search.trim().toLowerCase();
  const selectedTopicIds = new Set(selectedTopics.map(t => t.id));

  const postsToShow = myPosts.filter(p => {
    if (selectedTopicIds.size > 0 && !selectedTopicIds.has(p.topic_id)) return false;
    if (query !== "" && !p.content.toLowerCase().includes(query)) return false;
    return true;
  });

  useEffect(() => {
    getTopics(auth.token).then(data => setTopics(data));
  }, []);

  const loadMore = useCallback(async () => {
    if (loadingRef.current || !hasMoreRef.current) return;
    const ctrl = ctrlRef.current;
    if (!ctrl || ctrl.signal.aborted) return;

    loadingRef.current = true;
    setLoading(true);

    const res = await cursorGetPosts(order, cursorRef.current, auth.token, ctrl.signal);
    if (res === null) {
      loadingRef.current = false;
      setLoading(false);
      setHasError(true);
      return;
    }

    setMyPosts(ps => [...ps, ...res.posts]);
    
    cursorRef.current = res.next_cursor;
    
    hasMoreRef.current = res.next_cursor !== null;
    setHasMore(hasMoreRef.current);
    
    loadingRef.current = false;
    setLoading(false);

    setHasError(false);
  }, [order, auth.token]);

  useEffect(() => {
    const ctrl = new AbortController();
    ctrlRef.current = ctrl;
    setMyPosts([]);
    cursorRef.current = null;
    hasMoreRef.current = true;
    setHasMore(true);
    loadingRef.current = false;
    setLoading(false);
    return () => ctrl.abort();
  }, [loadMore]);

  const sentinelRef = useCallback<RefCallback<Element>>(
    node => {
      if (!node) return;

      const observer = new IntersectionObserver(
        entries => {
          if (entries[0]?.isIntersecting) loadMore();
        },
        { rootMargin: "200px" }
      );
      observer.observe(node);

      return () => observer.disconnect();
    },
    [loadMore]
  );


  function clearFilters() {
    setSearch("");
    setSelectedTopics([]);
    setOrder("desc");
  }

  return {
    topics,
    selectedTopics,
    setSelectedTopics,
    search,
    setSearch,
    order,
    setOrder,
    myPosts,
    postsToShow,
    hasMore,
    loading,
    sentinelRef,
    hasFilters,
    clearFilters,
    hasError,
    setHasError,
  };
}
