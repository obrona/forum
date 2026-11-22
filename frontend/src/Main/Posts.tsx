import { Pagination, PaginationContent, PaginationEllipsis, PaginationItem, PaginationLink } from "@/components/ui/pagination";
import { useParams, useSearchParams } from "react-router";



function getPageItems(currPage: number, lastPage: number): (number | 'ellipsis')[] {
  const res: (number | 'ellipsis')[] = [];
  
  const prevPage = currPage - 1;
  const nextPage = currPage + 1;

  res.push(1);
  if (prevPage > 2) res.push('ellipsis');
  if (prevPage > 1) res.push(prevPage);
  res.push(currPage);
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

function Pages(props: PagesProps) {
  const { currPage, lastPage, goToPage } = props;
  const elems = getPageItems(currPage, lastPage);

  return (
    <Pagination>
      <PaginationContent>
        {elems.map((elem, idx) => {
          if (elem === 'ellipsis') return <PaginationEllipsis />
        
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

function Posts() {
  const { topicId } = useParams<{ topicId: string }>()
  const [searchParams] = useSearchParams();
  const page = searchParams.get('pages') // string | null, no default

  return null;
}

