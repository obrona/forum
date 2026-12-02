import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { useComments, useSinglePost, type Comment, createComment } from "@/hooks/useComments";
import { useContext, useState } from "react";
import { Pages, PostCard } from "./Posts";
import { Ghost, Pencil } from "lucide-react";
import { useParams } from "react-router";
import { Textarea } from "@/components/ui/textarea";



interface CommentProp {
  post_id: number;
  comment: Comment;
  isLevel0: boolean;
  updateComment(comment_id: number, content: string): Promise<boolean>;
}

function Comment(props: CommentProp) {
  const { post_id, comment, updateComment } = props;
  const { id, content, user_id, username } = comment;

  const [showComment, setShowComment] = useState<boolean>(false);

  const auth = useContext(AuthContext);

  const canEdit = user_id === auth.user?.id;

  const [loading, setLoading] = useState<boolean>(false);
  const [edit, setEdit] = useState<boolean>(false);
  const [editContent, setEditContent] = useState<string>(content);

  const [replyLoading, setReplyLoading] = useState<boolean>(false);
  const [reply, setReply] = useState<boolean>(false);
  const [replyContent, setReplyContent] = useState<string>('');
  const [page, setPage] = useState<number | undefined>(undefined);
  const [reloadReplies, setReloadReplies] = useState<boolean>(false);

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

  async function onReply() {
    setReplyLoading(true);
    const res = await createComment(post_id, id, replyContent, auth.token);
    if (res) {
      setReply(false);
      setReplyContent('');
      setShowComment(true);
      setPage(res);
      setReloadReplies(t => !t);
    }
    setReplyLoading(false);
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
        <Button size='xs' variant='ghost' className='opacity-50 p-0' disabled={replyLoading} onClick={() => setReply(t => !t)}>
          {!reply ? 'reply' : 'cancel'}
        </Button>
        <Button size='xs' variant='ghost' className='opacity-50 p-0' onClick={() => setShowComment(t => !t)}>
          comments
        </Button>
      </div>

      {reply && 
        <>
          <Textarea value={replyContent} onChange={e => setReplyContent(e.target.value)} />
          <Button className='self-end mt-1' size='xs' disabled={replyLoading} onClick={onReply}>submit</Button>
        </>
      }

      {showComment && 
        <Comments 
          post_id={post_id} 
          parent_comment_id={comment.id} 
          page={page} 
          isLevel0={false} 
          reload={reloadReplies} 
        />
      }
    </div>
  )
}


interface CommentsProp{
  post_id: number;
  parent_comment_id: number | null;
  page?: number;
  isLevel0: boolean;
  reload: boolean;
}

export function Comments(props: CommentsProp) {
  const { post_id, parent_comment_id, isLevel0, page, reload } = props
  const { currPage, lastPage, comments, setCurrPage, updateComment } = useComments(post_id, parent_comment_id, page || null, reload);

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
      <Pages small className='mx-0 w-auto justify-start' currPage={currPage} lastPage={lastPage} goToPage={setCurrPage} />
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

  const { post, update_single_post } = useSinglePost(post_id);

  const noPost = post === null;

  const [reloadReplies, setReloadReplies] = useState<boolean>(false);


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
            <Comments post_id={post_id} parent_comment_id={null} isLevel0={true} reload={reloadReplies} />
          </>
      }
    </div>
  )

}

