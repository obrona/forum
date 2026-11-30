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
}

function DisplayComment(prop: DisplayCommentProp) {
  const { post_id, comment } = prop;
  const { content, user_id, username } = comment;

  const [showComment, setShowComment] = useState<boolean>(false);

  const auth = useContext(AuthContext);

  const canEdit = user_id === auth.user?.id;

  return (
    <div className='m-0 p-0'>
      <Card>
        <div className='flex items-center justify-between'>
          <h4>{username}</h4>
          {canEdit && (
            <Button size='icon-xs' variant='ghost'>
              <Pencil />
            </Button>
          )}
        </div>
        <p className='text-sm'>
          {content}
        </p>
        <div className='flex items-center justify-between'>
          <Button size='xs' variant='ghost' className='opacity-50'>reply</Button>
          <Button size='xs' variant='ghost' className='opacity-50' onClick={() => setShowComment(t => !t)}>comments</Button>
        </div>
      </Card>
      {showComment && <Comments post_id={post_id} parent_comment_id={comment.id} />}
    </div>
  )
}

interface CommentProp {
  post_id: number;
  comment: Comment;
}

function Comment(props: CommentProp) {
  const { post_id, comment } = props;

  const [_, setEdit] = useState<boolean>(false);
  return <DisplayComment post_id={post_id} comment={comment} switchToEdit={() => setEdit(true)} />
}

interface CommentsProp{
  post_id: number;
  parent_comment_id: number | null;
}

export function Comments(props: CommentsProp) {
  const { post_id, parent_comment_id } = props
  const { currPage, lastPage, comments, setCurrPage } = useComments(post_id, parent_comment_id, null);

  const empty = lastPage === 1 && comments.length === 0;

  if (empty) {
    return (
      <div className="flex flex-col items-center">
        <Ghost className='opacity-45' size={40} />
        <div className='opacity-35'>no replies yet...</div>
      </div>
    )
  }

  return (
    <div className='flex gap-4'>
      <div className='self-stretch w-0.5 bg-gray-600'></div>
      <div className='flex flex-col items-start gap-2'>
        <div>
          <Pages currPage={currPage} lastPage={lastPage} goToPage={setCurrPage} />
        </div>

        <div className='flex flex-col items-start gap-2'>
          {
            comments.map(c => <Comment key={c.id} post_id={post_id} comment={c} />)
          }
        </div>
      </div>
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
            <Comments post_id={post_id} parent_comment_id={null} />
          </>
      }
    </div>
  )

}

