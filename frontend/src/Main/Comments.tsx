import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useComments, useSinglePost, type Comment } from "@/hooks/useComments";
import { useContext, useState } from "react";
import { Pages, PostCard } from "./Posts";
import { Ghost, Pencil } from "lucide-react";
import { useParams } from "react-router";



interface DisplayCommentProp {
  post_id: number;
  comment: Comment;
  switchToEdit(): void;
  isLevel0: boolean;
}

function DisplayComment(prop: DisplayCommentProp) {
  const { post_id, comment } = prop;
  const { content, user_id, username } = comment;

  const [showComment, setShowComment] = useState<boolean>(false);

  const auth = useContext(AuthContext);

  const canEdit = user_id === auth.user?.id;

  return (
    <div className='flex flex-col w-full max-w-200'>
      <div className='group flex items-center gap-1'>
        <div className='text-xs'>{auth.user?.username}</div>
        <Button size='xs' variant='ghost' className='opacity-0 group-hover:opacity-100 focus-visible:opacity-100'>
          <Pencil />
        </Button>
      </div>

      <p className='text-sm'>{comment.content}</p>
      
      <div className='flex items-center gap-2'>
        <Button size='xs' variant='ghost' className='opacity-50 p-0'>
          reply
        </Button>
        <Button size='xs' variant='ghost' className='opacity-50 p-0' onClick={() => setShowComment(t => !t)}>
          comments
        </Button>
      </div>
      {showComment && <Comments post_id={post_id} parent_comment_id={comment.id} isLevel0={false} />}
    </div>
  )
}

interface CommentProp {
  post_id: number;
  comment: Comment;
  isLevel0: boolean;
}

function Comment(props: CommentProp) {
  const { post_id, comment } = props;

  const [_, setEdit] = useState<boolean>(false);
  return <DisplayComment post_id={post_id} comment={comment} switchToEdit={() => setEdit(true)} isLevel0={false} />
}

interface CommentsProp{
  post_id: number;
  parent_comment_id: number | null;
  isLevel0: boolean;
}

export function Comments(props: CommentsProp) {
  const { post_id, parent_comment_id, isLevel0 } = props
  const { currPage, lastPage, comments, setCurrPage } = useComments(post_id, parent_comment_id, null);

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
        comments.map(c => <Comment post_id={post_id} comment={c} isLevel0={false} />)
      }
    </div>
  )
}




export function PostAndComments() {
  const { postId } = useParams<{ postId: string }>();
  const post_id = Number.isNaN(Number(postId)) ? 0 : Number(postId);

  const { post, update_single_post } = useSinglePost(post_id);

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
            <Comments post_id={post_id} parent_comment_id={null} isLevel0={true} />
          </>
      }
    </div>
  )

}

