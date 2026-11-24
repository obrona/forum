import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { FieldGroup, FieldLegend, FieldSet, Field, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { getTopics, type Topic } from "@/hooks/topicsApi";
import { useContext, useEffect, useState } from "react";


export function AddPost() {
  const auth = useContext(AuthContext);
  const [topics, setTopics] = useState<Topic[]>([]);
  const [topic, setTopic] = useState<string | null>();
  const [content, setContent] = useState<string>('');

  useEffect(() => {
    getTopics(auth.token).then(topics => setTopics(topics));
  }, []);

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
                  onValueChange={v => setTopic(v)}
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
                <Button size='sm'>Submit</Button>
              </Field>
            </FieldGroup>
          </FieldSet>
        </FieldGroup>
      </form>

    </div>
  )
}