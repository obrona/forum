import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Combobox, ComboboxChip, ComboboxChips, ComboboxChipsInput, ComboboxContent, ComboboxEmpty, ComboboxItem, ComboboxList, ComboboxValue, useComboboxAnchor } from "@/components/ui/combobox";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { getTopics, type Topic } from "@/hooks/topicsApi";
import { ArrowDownUp, Search, X } from "lucide-react";
import { useContext, useEffect, useState } from "react";

type Order = 'desc' | 'asc';

const orderItems = [
  { value: 'desc', label: 'Newest first' },
  { value: 'asc', label: 'Oldest first' },
];

export function MyPosts() {
  const auth = useContext(AuthContext);

  const [topics, setTopics] = useState<Topic[]>([]);
  const [selectedTopics, setSelectedTopics] = useState<Topic[]>([]);
  const [search, setSearch] = useState('');
  const [order, setOrder] = useState<Order>('desc');

  const anchor = useComboboxAnchor();

  useEffect(() => {
    getTopics(auth.token).then(setTopics);
  }, []);

  const hasFilters = search !== '' || selectedTopics.length > 0 || order !== 'desc';

  function clearFilters() {
    setSearch('');
    setSelectedTopics([]);
    setOrder('desc');
  }

  return (
    <div className='h-full w-full pt-12 px-4 flex flex-col items-center'>
      <div className='w-full max-w-240 flex flex-col items-start gap-1'>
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

        
        {/* TODO: post list from useMyPosts(search, selectedTopics, order) */}
      </div>
    </div>
  )
}
