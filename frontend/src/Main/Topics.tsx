import { AuthContext } from "@/Auth/Auth";
import { getTopics, type Topic } from "@/hooks/topicsApi";
import { ChevronRight } from "lucide-react";
import { useContext, useEffect, useState } from "react";
import { useNavigate } from "react-router";


export function Topics() {
  const { token } = useContext(AuthContext);
  const [topics, setTopics] = useState<Topic[]>([]);
  const navigate = useNavigate();

  useEffect(() => {
    getTopics(token).then(topics => setTopics(topics));
  }, []);

  return (
    <div className='h-full w-full flex flex-col items-center gap-3 pt-16'>
      {topics.map(({id, content}) => {
        return (
          <div 
            key={id} 
            className='flex items-center justify-between w-full max-w-md border rounded-lg bg-card p-2 hover:bg-gray-100 cursor-default'
            onClick={() => navigate(`/main/posts/${id}/${content}`)}
          >
            <h3>{content}</h3>
            <ChevronRight className="size-4"/>
          </div>
        )
      })}
    </div>
  )
}