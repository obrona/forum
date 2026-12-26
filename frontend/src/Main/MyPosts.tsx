import { Button } from "@/components/ui/button";
import { Combobox, ComboboxChip, ComboboxChips, ComboboxChipsInput, ComboboxContent, ComboboxEmpty, ComboboxItem, ComboboxList, ComboboxValue, useComboboxAnchor } from "@/components/ui/combobox";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { type Topic } from "@/hooks/topicsApi";
import { orderItems, useMyPosts, type MyPost, type Order } from "@/hooks/useMyPosts";
import { ArrowDownUp, Search, X } from "lucide-react";
import { Spinner } from "@/components/ui/spinner";
import { Card } from "@/components/ui/card";
import { useNavigate } from "react-router";

function MyPost(props: { post: MyPost}) {
  const { post } = props;
  const navigate = useNavigate();

  return (
    <Card className='gap-1 w-full max-w-240 px-2 py-1'>
      <span className='text-xs'>{post.username} ⋅ {post.topic_content}</span>
      <p className='cursor-pointer' onClick={() => navigate(`/main/comments/${post.id}`)}>
        {post.content}
      </p>
    </Card>
  )
}


export function MyPosts() {
  const anchor = useComboboxAnchor();

  const {
    topics,
    selectedTopics,
    setSelectedTopics,
    search,
    setSearch,
    order,
    setOrder,
    postsToShow,
    hasMore,
    loading,
    sentinelRef,
    hasFilters,
    clearFilters,
    hasError,
    setHasError,
  } = useMyPosts();

  return (
    <div className='h-full w-full pt-12 px-4 flex flex-col items-center'>
      <div className='w-full max-w-240 flex flex-col items-start gap-2'>
        <h1 className='text-xl font-semibold'>My posts</h1>

        <div className='flex flex-wrap items-start gap-2'>
          {/* Search */}
          <InputGroup className='flex-1 min-w-56'>
            <InputGroupAddon>
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              placeholder='Search my posts…'
              value={search}
              onChange={e => setSearch(e.target.value)}
            />
          </InputGroup>

          {/* Topic filter */}
          <Combobox
            multiple
            items={topics}
            value={selectedTopics}
            onValueChange={setSelectedTopics}
          >
            <ComboboxChips ref={anchor} className='w-72'>
              <ComboboxValue>
                {(vals: Topic[]) => (
                  <>
                    {vals.map(v => <ComboboxChip key={v.id}>{v.content}</ComboboxChip>)}
                    <ComboboxChipsInput placeholder={vals.length === 0 ? 'Filter by topic…' : ''} />
                  </>
                )}
              </ComboboxValue>
            </ComboboxChips>

            <ComboboxContent anchor={anchor}>
              <ComboboxEmpty>No topics found</ComboboxEmpty>
              <ComboboxList>
                {(t: Topic) => <ComboboxItem key={t.id} value={t}>{t.content}</ComboboxItem>}
              </ComboboxList>
            </ComboboxContent>
          </Combobox>

          <Select items={orderItems} value={order} onValueChange={v => setOrder(v as Order)}>
            <SelectTrigger>
              <ArrowDownUp />
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {orderItems.map(oi => 
                <SelectItem key={oi.value} value={oi.value}>{oi.label}</SelectItem>)}
            </SelectContent>
          </Select>

          {hasFilters && <Button size='sm' variant='ghost' onClick={clearFilters}><X /></Button>}
        </div>
        
        {postsToShow.map(p => <MyPost key={p.id} post={p} />)}

        {loading && <Spinner />}

        {hasError && (
          <Button 
            className='self-center'
            size='sm' 
            variant='ghost' 
            onClick={() => setHasError(false)}
          >
            Retry
          </Button>
        )}

        {hasMore && !loading && !hasError && <div className='h-1 w-1' ref={sentinelRef} />}
      </div>
    </div>
  )
}
