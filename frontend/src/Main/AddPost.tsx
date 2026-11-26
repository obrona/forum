import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { FieldGroup, FieldLegend, FieldSet, Field, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { getTopics, type Topic } from "@/hooks/topicsApi";
import { addPost } from "@/hooks/useAddPost";
import { useContext, useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";


export function AddPost() {
  const auth = useContext(AuthContext);
  const [topics, setTopics] = useState<Topic[]>([]);
  const [topic, setTopic] = useState<string>('');
  const [content, setContent] = useState<string>('');

  const [loading, setLoading] = useState<boolean>(false);

  const navigate = useNavigate();

  useEffect(() => {
    getTopics(auth.token).then(topics => setTopics(topics));
  }, []);

  async function onSubmit() {
    if (topic === '' || content === '') {
      toast.error('topic and/or content is empty!');
      return;
    }
    
    const chosen_topic = topics.find(t => t.content === topic)!;
    
    setLoading(true);
    const res = await addPost(auth.token, chosen_topic.id || -1,  content);
    setLoading(false);

    if (res === null) return;
    navigate(`/main/posts/${chosen_topic.id}/${chosen_topic.content}?page=${res.page}&postId=${res.post.id}`);
  }

  return (
    <div className='h-full w-full'>
      <form className='pt-16 pl-12 w-full max-w-240'>
        <FieldGroup>
          <FieldSet>
            <FieldLegend>New post</FieldLegend>
            <FieldGroup>
              <Field>
                <FieldLabel>Topic</FieldLabel>
                <Select
                  value={topic}
                  onValueChange={v => setTopic(v ?? '')}
                >
                  <SelectTrigger className='max-w-64'>
                    <SelectValue placeholder='Select a topic'/>
                  </SelectTrigger>
                  <SelectContent alignItemWithTrigger={false}>
                    {topics.map(topic => 
                      <SelectItem key={topic.id} value={topic.content}>{topic.content}</SelectItem>
                    )}
                  </SelectContent>
                </Select>
              </Field>

              <Field>
                <FieldLabel>Content</FieldLabel>
                <Textarea value={content} onChange={e => setContent(e.target.value)} />
              </Field>

              <Field orientation='horizontal' className="justify-end">
                <Button 
                  size='sm' 
                  onClick={onSubmit} 
                  disabled={loading}
                >
                  {loading && <Spinner />} Submit
                </Button>
              </Field>
            </FieldGroup>
          </FieldSet>
        </FieldGroup>
      </form>

    </div>
  )
}