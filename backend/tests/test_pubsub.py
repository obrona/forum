import pubsub 
from datetime import datetime
import asyncio

EMPTY_POST = pubsub.Post(0, 'empty', 0, datetime.now(), '')

async def test_simple_pubsub():
    timeout = 60
    num_subs = 5
    num_events = 20
    hub = pubsub.PostsPubSub()
    signal = asyncio.Event()

    cnt = num_subs

    async def subscriber():
        with hub.sub(0, 0) as q:
            nonlocal cnt
            cnt -= 1
            if cnt == 0:
                signal.set()

            for _ in range(num_events):
                post = await q.get()
                assert post.content == 'empty'


    async def publisher():
        await signal.wait()
        for _ in range(num_events):
            hub.pub(0, 0, EMPTY_POST)
            await asyncio.sleep(0)


    await asyncio.gather(publisher(), *(asyncio.wait_for(subscriber(), timeout=timeout) for _ in range(num_subs)))

            

    