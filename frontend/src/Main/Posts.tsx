import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Pagination, PaginationContent, PaginationEllipsis, PaginationItem, PaginationLink } from "@/components/ui/pagination";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { usePost, type Post } from "@/hooks/usePost";
import { Ghost, Pencil } from "lucide-react";
import { useContext, useEffect, useRef, useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router";

interface DisplayPostCardProp {
  post: Post;
  switchToEdit(): void;
  linkToComments: boolean;
}

export function DisplayPostCard(prop: DisplayPostCardProp) {
  const { post, switchToEdit, linkToComments } = prop;
  const { content, user_id, username } = prop.post;
  const auth = useContext(AuthContext);
  const canEdit = auth.user?.id === user_id;

  const [searchParams] = useSearchParams();
  const postId = searchParams.get('postId');
  const postRef = useRef<HTMLDivElement>(null);
  const toFocus = postId !== null && Number(postId) === post.id;

  const navigate = useNavigate();

  useEffect(() => postRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' }), []);

  function goToComments() {
    if (!linkToComments) return;
    navigate(`/main/comments/${post.id}`);
  }

  return (
    <Card className="px-2 py-1 gap-1 w-full max-w-240 group" ref={(toFocus) ? postRef : undefined}>
      <div className="flex items-center justify-between">
        <span className='text-xs'>{username}</span>
        {canEdit && (
          <Button className='opacity-0 group-hover:opacity-100' size='icon-xs' variant='ghost' onClick={switchToEdit}>
            <Pencil />
          </Button>
        )}
      </div>
      <p
        className={linkToComments ? 'text-sm cursor-pointer' : 'text-sm'}
        onClick={goToComments}
      >
        {content}
      </p>
    </Card>
  )
}

interface EditPostCardProp {
  post: Post;
  editPost(post_id: number, content: string): Promise<boolean>;
  switchToDisplay(): void;
}

function EditPostCard(prop: EditPostCardProp) {
  const { post, editPost, switchToDisplay } = prop;
  const [loading, setLoading] = useState<boolean>(false);
  const [content, setContent] = useState<string>(post.content);

  async function onSubmit() {
    setLoading(true);
    const res = await editPost(post.id, content);
    setLoading(false);

    if (res) switchToDisplay();
  }

  return (
    <Card className='px-2 py-1 gap-1 w-full max-w-240'>
      <span className='text-xs font-medium'>{post.username}</span>
      <Textarea value={content} onChange={e => setContent(e.target.value)} />
      <div className='flex items-center justify-end w-full gap-2'>
        <Button 
          size='xs'
          disabled={loading} 
          onClick={onSubmit}
        >
          {loading && <Spinner />}
          Submit
        </Button>
        <Button 
          size='xs'
          variant='outline' 
          onClick={switchToDisplay} 
          disabled={loading}
        >
          Cancel
        </Button>
      </div>
    </Card>
  )
}

interface PostCardProp {
  post: Post;
  editPost(post_id: number, content: string): Promise<boolean>;
  linkToComments: boolean;
}

export function PostCard(prop: PostCardProp) {
  const { post, linkToComments } = prop;
  const [editState, setEditState] = useState<boolean>(false);

  switch (editState) {
    case false:
      return <DisplayPostCard post={post} switchToEdit={() => setEditState(true)} linkToComments={linkToComments} />
    case true:
      return <EditPostCard 
        post={prop.post} 
        switchToDisplay={() => setEditState(false)} 
        editPost={prop.editPost}
      />
  }
}

function getPageItems(currPage: number, lastPage: number): (number | 'ellipsis')[] {
  const res: (number | 'ellipsis')[] = [];
  
  const prevPage = currPage - 1;
  const nextPage = currPage + 1;

  res.push(1);
  if (prevPage > 2) res.push('ellipsis');
  if (prevPage > 1) res.push(prevPage);
  if (currPage > 1) res.push(currPage);
  if (nextPage < lastPage) res.push(nextPage);
  if (nextPage < lastPage - 1) res.push('ellipsis');
  if (currPage < lastPage) res.push(lastPage);

  return res;
}

interface PagesProps {
  currPage: number;
  lastPage: number;
  goToPage(p: number): void;
}

export function Pages(props: PagesProps & { className?: string; small?: boolean }) {
  const { currPage, lastPage, goToPage, small } = props;
  const elems = getPageItems(currPage, lastPage);

  return (
    <Pagination className={props.className}>
      <PaginationContent>
        {elems.map((elem, idx) => {
          if (elem === 'ellipsis') return <PaginationEllipsis key={'ellipsis' + idx} className={small ? 'size-6 [&_svg]:size-3' : undefined} />
        
          return (
            <PaginationItem key={String(elem) + String(idx)}>
              <PaginationLink 
                size={small ? 'icon-xs' : 'icon'}
                className={small ? 'text-xs' : undefined}
                isActive={elem === currPage} 
                onClick={() => goToPage(elem)}
              >
                {elem}
              </PaginationLink>
            </PaginationItem>
          )
        })}
      </PaginationContent>
    </Pagination>
  )
}


export function Posts() {
  const { topicId, topic } = useParams<{ topicId: string, topic: string }>()
  const [searchParams] = useSearchParams();
  const page_init = searchParams.get('page');

  const navigate = useNavigate();

  const topic_id = (Number.isNaN(Number(topicId))) ? 0 : Number(topicId);
  const page = (page_init === null || Number.isNaN(Number(page_init))) ? null : Number(page_init);

  const { posts, currPage, lastPage, update_post } = usePost(topic_id, page);

  const noPostsAtAll = currPage === 1 && posts.length === 0;

  function goToPage(page: number) {
    navigate(`/main/posts/${topicId}/${topic}?page=${page}`);
  }

  return (
    <div className='h-full w-full flex flex-col pl-12 pt-10 gap-1'>
      <h2>{topic}</h2>
      {noPostsAtAll ? 
        <>
          <Ghost className='self-center opacity-25 mt-36' size={100}/> 
          <div className='self-center opacity-30 text-sm'>no posts yet...</div>
        </>
        :
        <>
          <div className='self-start'>
            <Pages small currPage={currPage} lastPage={lastPage} goToPage={goToPage} />
          </div>
          <div className='flex flex-col items-start gap-4'>
            {posts.map((p) => 
              <PostCard
                key={String(p.id) + p.updated_at}
                post={p}
                editPost={update_post}
                linkToComments={true}
              />
              
            )}
          </div>
        </>
      }
    </div>
  )
}

