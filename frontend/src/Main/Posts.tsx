import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Card, CardDescription } from "@/components/ui/card";
import { Pagination, PaginationContent, PaginationEllipsis, PaginationItem, PaginationLink } from "@/components/ui/pagination";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { usePost, type Post as PostData } from "@/hooks/usePost";
import { Ghost } from "lucide-react";
import { useContext, useEffect, useRef, useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router";

interface DisplayPostProp {
  post: PostData;
  switchToEdit(): void;
}

function DisplayPost(prop: DisplayPostProp) {
  const { post, switchToEdit } = prop;
  const { content, user_id, username } = prop.post;
  const auth = useContext(AuthContext);
  const canEdit = auth.user?.id === user_id;

  const [searchParams] = useSearchParams();
  const postId = searchParams.get('postId');
  const postRef = useRef<HTMLDivElement>(null);
  const toFocus = postId !== null && Number(postId) === post.id;

  const navigate = useNavigate();

  useEffect(() => postRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' }), []);

  return (
    <Card className="px-2 py-1 gap-1 w-full max-w-240" ref={(toFocus) ? postRef : undefined}>
      <div className="flex items-center">
        <h4 className='mr-auto'>{username}</h4>
        {canEdit && <Button size='xs' variant='outline' onClick={switchToEdit}>Edit</Button>}
      </div>
      <CardDescription 
        className='cursor-pointer'
        onClick={() => navigate(`/main/comments/${post.id}`)}
      >
        {content}
      </CardDescription>
    </Card>
  )
}

interface EditPostProp {
  post: PostData;
  editPost(post_id: number, content: string): Promise<boolean>;
  switchToDisplay(): void;
}

function EditPost(prop: EditPostProp) {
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
      <h4 className='mr-auto'>{post.username}</h4>
      <Textarea value={content} onChange={e => setContent(e.target.value)} />
      <div className='flex items-center justify-end w-full gap-2'>
        <Button 
          size='sm'
          disabled={loading} 
          onClick={onSubmit}
        >
          {loading && <Spinner />}
          Submit
        </Button>
        <Button 
          size='sm'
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

interface PostProp {
  post: PostData;
  editPost(post_id: number, content: string): Promise<boolean>;
}

export function Post(prop: PostProp) {
  const [editState, setEditState] = useState<boolean>(false);

  switch (editState) {
    case false:
      return <DisplayPost post={prop.post} switchToEdit={() => setEditState(true)} />
    case true:
      return <EditPost 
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
  if (nextPage < lastPage) res.push(lastPage);

  return res;
}

interface PagesProps {
  currPage: number;
  lastPage: number;
  goToPage(p: number): void;
}

export function Pages(props: PagesProps) {
  const { currPage, lastPage, goToPage } = props;
  const elems = getPageItems(currPage, lastPage);

  return (
    <Pagination>
      <PaginationContent>
        {elems.map((elem, idx) => {
          if (elem === 'ellipsis') return <PaginationEllipsis key={'ellipsis' + idx} />
        
          return (
            <PaginationItem key={String(elem) + String(idx)}>
              <PaginationLink 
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
    <div className='h-full w-full flex flex-col pl-12 pt-16 gap-1'>
      <h2>{topic}</h2>
      {noPostsAtAll ? 
        <>
          <Ghost className='self-center opacity-25 mt-36' size={100}/> 
          <div className='self-center opacity-30 text-sm'>no posts yet...</div>
        </>
        :
        <>
          <div className='self-start'>
            <Pages currPage={currPage} lastPage={lastPage} goToPage={goToPage} />
          </div>
          <div className='flex flex-col items-start gap-4'>
            {posts.map((p) => 
              <Post
                key={String(p.id) + p.updated_at}
                post={p}
                editPost={update_post}
              />
              
            )}
          </div>
        </>
      }
    </div>
  )
}

