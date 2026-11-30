import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Card, CardDescription, CardFooter } from "@/components/ui/card";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { useComments, useSinglePost, type Comment } from "@/hooks/useComments";
import { type Post } from "@/hooks/usePost";
import { useContext, useState } from "react";
import { Pages } from "./Posts";
import { Ghost } from "lucide-react";
import { useParams } from "react-router";





interface DisplayPostProp {
  post: Post;
  switchToEdit(): void;
}

function DisplayPost(prop: DisplayPostProp) {
  const { post, switchToEdit } = prop;
  const { content, user_id, username } = post;
  const auth = useContext(AuthContext);
  const canEdit = auth.user?.id === user_id;

  return (
    <Card className="px-2 py-1 gap-1 w-full max-w-240">
      <div className="flex items-center">
        <h4 className='mr-auto'>{username}</h4>
        {canEdit && <Button size='sm' variant='outline' onClick={switchToEdit}>Edit</Button>}
      </div>
      <CardDescription>
        {content}
      </CardDescription>
    </Card>
  )
}

interface EditPostProp {
  post: Post;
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
  post: Post;
  editPost(post_id: number, content: string): Promise<boolean>;
}

function Post(prop: PostProp) {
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
          {canEdit && <Button size='xs'>Edit</Button>}
        </div>
        <CardDescription>
          {content}
        </CardDescription>
        <CardFooter>
          <Button size='xs'>reply</Button>
          <Button 
            size='xs'
            onClick={() => setShowComment(t => !t)}
          >
            {showComment ? 'hide' : 'show'} comments
          </Button>
        </CardFooter>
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
      <div className='flex flex-col items-start'>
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
            <Post post={post} editPost={update_single_post} />
            <Comments post_id={post_id} parent_comment_id={null} />
          </>
      }
    </div>
  )

}

