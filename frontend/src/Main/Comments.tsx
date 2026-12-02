import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useComments, useSinglePost, type Comment, type CommentsState, createComment } from "@/hooks/useComments";
import { useContext, useEffect, useState } from "react";
import { Pages, PostCard } from "./Posts";
import { Ghost, Pencil } from "lucide-react";
import { useParams } from "react-router";
import { Textarea } from "@/components/ui/textarea";



interface ReplyBoxProp {
  // returns true on success; the box then clears itself
  onSubmit(content: string): Promise<boolean>;
}

function ReplyBox(props: ReplyBoxProp) {
  const [content, setContent] = useState<string>('');
  const [loading, setLoading] = useState<boolean>(false);

  async function submit() {
    setLoading(true);
    const ok = await props.onSubmit(content);
    setLoading(false);
    if (ok) setContent('');
  }

  return (
    <>
      <Textarea value={content} onChange={e => setContent(e.target.value)} />
      <Button className='self-end mt-1' size='xs' disabled={loading || content.trim() === ''} onClick={submit}>
        {loading && <Spinner />}
        submit
      </Button>
    </>
  )
}


interface CommentProp {
  post_id: number;
  comment: Comment;
  isLevel0: boolean;
  updateComment(comment_id: number, content: string): Promise<boolean>;
}

function Comment(props: CommentProp) {
  const { post_id, comment, updateComment } = props;
  const { id, content, user_id, username } = comment;

  const auth = useContext(AuthContext);
  const canEdit = user_id === auth.user?.id;

  const [loading, setLoading] = useState<boolean>(false);
  const [edit, setEdit] = useState<boolean>(false);
  const [editContent, setEditContent] = useState<string>(content);

  const [reply, setReply] = useState<boolean>(false);

  // this comment owns the list of its replies
  const replies = useComments(post_id, id);
  const [showReplies, setShowReplies] = useState<boolean>(false);

  async function onUpdateComment() {
    setLoading(true);
    const res = await updateComment(id, editContent);
    if (res) setEdit(false);
    setLoading(false);
  }

  function startEdit() {
    setEditContent(content);
    setEdit(true);
  }

  function toggleReplies() {
    replies.goToPage(null);
    setShowReplies(t => !t);
  }

  async function onReply(replyContent: string): Promise<boolean> {
    const page = await createComment(post_id, id, replyContent, auth.token);
    if (page === null) return false;

    setReply(false);
    setShowReplies(true);
    replies.goToPage(page);   // show the page the new reply is on
    return true;
  }


  return (
    <div className='flex flex-col w-full max-w-200'>
      <div className='group flex items-center gap-1'>
        <div className='text-xs'>{username}</div>
        {canEdit &&
          <Button
            size='xs'
            variant='ghost'
            className='opacity-0 group-hover:opacity-100 focus-visible:opacity-100'
            onClick={() => edit ? setEdit(false) : startEdit()}
          >
            <Pencil />
          </Button>
        }
      </div>

      {!edit ?
        <p className='text-sm'>{content}</p>
        :
        <>
          <Textarea value={editContent} onChange={e => setEditContent(e.target.value)} />
          <div className='self-end flex items-center gap-1 mt-1'>
            <Button size='xs' disabled={loading} onClick={onUpdateComment}>submit</Button>
            <Button size='xs' variant='outline' disabled={loading} onClick={() => setEdit(false)}>cancel</Button>
          </div>
        </>
      }

      <div className='flex items-center gap-2'>
        <Button size='xs' variant='ghost' className='opacity-50 p-0' onClick={() => setReply(t => !t)}>
          {!reply ? 'reply' : 'cancel'}
        </Button>
        <Button size='xs' variant='ghost' className='opacity-50 p-0' onClick={toggleReplies}>
          comments
        </Button>
      </div>

      {reply && <ReplyBox onSubmit={onReply} />}

      {showReplies && <CommentList post_id={post_id} isLevel0={false} {...replies} />}
    </div>
  )
}


// Only renders; the parent owns the data (via useComments) and passes it in.
interface CommentListProp extends CommentsState {
  post_id: number;
  isLevel0: boolean;
}

function CommentList(props: CommentListProp) {
  const { post_id, isLevel0, currPage, lastPage, comments, goToPage, updateComment } = props;

  const empty = lastPage === 1 && comments.length === 0;

  const border = !isLevel0 ? 'border-gray-400 border-l ml-2 pl-6 ' : '';

  if (empty) {
    return (
      <div className={border + 'text-xs'}>
        <div className='opacity-40'>no replies yet...</div>
      </div>
    )
  }

  return (
    <div className={border + 'flex flex-col gap-1'}>
      <Pages small className='mx-0 w-auto justify-start' currPage={currPage} lastPage={lastPage} goToPage={goToPage} />
      {
        comments.map(c =>
          <Comment
            key={c.id}
            post_id={post_id}
            comment={c}
            isLevel0={false}
            updateComment={updateComment}
          />
        )
      }
    </div>
  )
}




export function PostAndComments() {
  const { postId } = useParams<{ postId: string }>();
  const post_id = Number.isNaN(Number(postId)) ? 0 : Number(postId);

  const auth = useContext(AuthContext);
  const { post, update_single_post } = useSinglePost(post_id);

  // top-level comments on the post
  const topLevel = useComments(post_id, null);
  const [reply, setReply] = useState<boolean>(false);

  useEffect(() => { topLevel.goToPage(null); }, [post_id]);

  async function onReply(content: string): Promise<boolean> {
    const page = await createComment(post_id, null, content, auth.token);
    if (page === null) return false;

    setReply(false);
    topLevel.goToPage(page);
    return true;
  }

  const noPost = post === null;

  return (
    <div className='h-full w-full flex flex-col pl-12 pt-16 gap-1'>
      {
        noPost ?
          <>
            <Ghost size={100} className='opacity-50' />
            <div className='opacity-35'>post does not exist...</div>
          </>
          :
          <>
            <PostCard post={post} editPost={update_single_post} linkToComments={false} />
            <Button className='self-start opacity-50' size='xs' variant='ghost' onClick={() => setReply(t => !t)}>
              {!reply ? 'reply' : 'cancel'}
            </Button>
            {reply && <div className='flex flex-col w-full max-w-240'><ReplyBox onSubmit={onReply} /></div>}
            <CommentList post_id={post_id} isLevel0={true} {...topLevel} />
          </>
      }
    </div>
  )

}
