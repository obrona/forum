INSERT INTO users (username, email, password_hash)
VALUES
    ('timmy', 'timmy@example.com', '$argon2id$v=19$m=32,t=1,p=1$Zm9ydW0tZml4ZWQtc2FsdA$yA9lOt8E/cBsuvtJ9nqZDzryDm5EloCBEb/cqOoicmw'),
    ('jimmy', 'jimmy@example.com', '$argon2id$v=19$m=32,t=1,p=1$Zm9ydW0tZml4ZWQtc2FsdA$yA9lOt8E/cBsuvtJ9nqZDzryDm5EloCBEb/cqOoicmw')
ON CONFLICT (username) DO NOTHING;

INSERT INTO topics (content)
VALUES
    ('Tech'),
    ('Games'),
    ('Lifestyle'),
    ('Music'),
    ('Automotive'),
    ('Culture'),
    ('Politics'),
    ('Travel'),
    ('Books'),
    ('Off-Topic')
ON CONFLICT (content) DO NOTHING;

INSERT INTO posts (content, topic_id, user_id, created_at, updated_at)
SELECT
    p.content,
    (SELECT id FROM topics WHERE content = 'Tech'),
    (SELECT id FROM users WHERE username = CASE WHEN p.n % 2 = 1 THEN 'timmy' ELSE 'jimmy' END),
    now() - (46 - p.n) * interval '1 hour',
    now() - (46 - p.n) * interval '1 hour'
FROM (VALUES
    (1,  'Anyone else still running Arch on their daily driver? Just did a full system update and nothing broke. Suspicious.'),
    (2,  'Hot take: tabs vs spaces doesn''t matter, just let the formatter decide.'),
    (3,  'Just switched from VS Code to Neovim. Day 3 and I still can''t exit properly.'),
    (4,  'What''s everyone''s go-to mechanical keyboard switch? I''m on browns but thinking about trying linears.'),
    (5,  'Postgres is genuinely the best database for 95% of projects. Change my mind.'),
    (6,  'Rust compile times are getting better but I still have time to make coffee during a clean build.'),
    (7,  'Finally set up a home lab with a used ThinkCentre. Running Proxmox, Jellyfin and Pi-hole.'),
    (8,  'Does anyone actually read the release notes for their dependencies before bumping versions?'),
    (9,  'TypeScript strict mode caught three real bugs in my side project today. Worth the pain.'),
    (10, 'What monitor setup are you all using? Debating between one ultrawide or two 27 inch.'),
    (11, 'Server-Sent Events are underrated. Way simpler than WebSockets when you only need one direction.'),
    (12, 'My laptop fan sounds like a jet engine every time I open Docker Desktop.'),
    (13, 'Learning Go this month. The simplicity is refreshing after years of Java.'),
    (14, 'Is it worth upgrading from a 3-year-old phone? The new ones all look the same to me.'),
    (15, 'PSA: back up your dotfiles. Learned that one the hard way this weekend.'),
    (16, 'Tried writing a small game in Godot. The scene system clicked way faster than I expected.'),
    (17, 'Who else has 40 browser tabs open "just in case"?'),
    (18, 'FastAPI + psycopg3 async has been a really nice combo for small backends.'),
    (19, 'Remember when 16GB of RAM felt like overkill? Now my editor uses half of that.'),
    (20, 'Self-hosting email: brave or foolish? Asking for a friend.'),
    (21, 'Just discovered ripgrep. Can''t believe I was using plain grep for this long.'),
    (22, 'Anyone using a split keyboard? My wrists have been complaining lately.'),
    (23, 'The best debugging tool is still a well-placed print statement.'),
    (24, 'Moved my blog to a static site generator. Page loads went from 2s to basically instant.'),
    (25, 'React Server Components: genuinely confused or am I overthinking it?'),
    (26, 'Bought a Raspberry Pi 5 with no plan. What should I build with it?'),
    (27, 'Code review tip: comment on the code, not the person. Makes a huge difference to team morale.'),
    (28, 'My git history is 80% commits named "fix" and "commit". No regrets.'),
    (29, 'Is anyone else excited about the new CSS features? Container queries changed how I build layouts.'),
    (30, 'Spent four hours debugging a timezone issue. It is always timezones.'),
    (31, 'What''s the best way to learn system design? Books, courses, or just building things?'),
    (32, 'Tailwind took me a while to warm up to, but now I can''t go back.'),
    (33, 'Unpopular opinion: monoliths are fine and most startups don''t need microservices.'),
    (34, 'Just got my first open-source PR merged! Small typo fix but still counts.'),
    (35, 'Any recommendations for a good budget NAS? Mostly for photo backups.'),
    (36, 'Writing tests first actually made me write simpler code. Who knew.'),
    (37, 'Linux on the desktop is finally good. Gaming via Proton works for almost everything I play.'),
    (38, 'How do you all handle secrets in local dev? .env files feel sketchy.'),
    (39, 'Turned off all notifications on my phone for a week. Productivity went way up.'),
    (40, 'SQLite in production is more viable than people think for small apps.'),
    (41, 'Is it just me or are job postings asking for 5 years of experience in 2-year-old frameworks again?'),
    (42, 'Finally understood how JWTs work after building auth from scratch for this forum.'),
    (43, 'Favourite terminal emulator? I''ve been bouncing between Alacritty, Kitty and WezTerm.'),
    (44, 'Shoutout to whoever maintains the docs for shadcn/ui. Super easy to follow.'),
    (45, 'End of the day reminder: commit your work and go touch some grass.')
) AS p(n, content);

-- Comments on the first post (Arch). Nesting: post -> comment -> reply -> reply.
--   C1
--   ├── C1.1
--   │   ├── C1.1.1
--   │   └── C1.1.2
--   └── C1.2
--   C2
--   └── C2.1
--   C3
-- Each level is inserted in its own statement so ids follow display order and
-- parents can be looked up by content.

-- Level 1: top-level comments on the post
INSERT INTO comments (content, post_id, parent_comment_id, user_id, created_at, updated_at)
SELECT
    c.content,
    p.id,
    NULL,
    (SELECT id FROM users WHERE username = c.username),
    p.created_at + c.mins * interval '1 minute',
    p.created_at + c.mins * interval '1 minute'
FROM (SELECT id, created_at FROM posts ORDER BY id LIMIT 1) AS p
CROSS JOIN (VALUES
    ('Give it a week. Arch waits until you have a deadline before it breaks.', 'jimmy', 10),
    ('Been on Arch for 4 years, honestly it has been more stable than Ubuntu for me.', 'timmy', 25),
    ('I use Arch btw.', 'jimmy', 40)
) AS c(content, username, mins);

-- Level 2: replies to top-level comments
INSERT INTO comments (content, post_id, parent_comment_id, user_id, created_at, updated_at)
SELECT
    c.content,
    parent.post_id,
    parent.id,
    (SELECT id FROM users WHERE username = c.username),
    parent.created_at + c.mins * interval '1 minute',
    parent.created_at + c.mins * interval '1 minute'
FROM (VALUES
    ('Give it a week. Arch waits until you have a deadline before it breaks.',
     'Too real. Last time it was a GRUB update the night before a demo.', 'timmy', 5),
    ('Give it a week. Arch waits until you have a deadline before it breaks.',
     'This is why I keep a snapper snapshot before every pacman -Syu.', 'timmy', 30),
    ('Been on Arch for 4 years, honestly it has been more stable than Ubuntu for me.',
     'Same. Rolling release means no scary major-version upgrades.', 'jimmy', 15)
) AS c(parent_content, content, username, mins)
JOIN comments AS parent
    ON parent.content = c.parent_content AND parent.parent_comment_id IS NULL;

-- Level 3: replies to replies
INSERT INTO comments (content, post_id, parent_comment_id, user_id, created_at, updated_at)
SELECT
    c.content,
    parent.post_id,
    parent.id,
    (SELECT id FROM users WHERE username = c.username),
    parent.created_at + c.mins * interval '1 minute',
    parent.created_at + c.mins * interval '1 minute'
FROM (VALUES
    ('Too real. Last time it was a GRUB update the night before a demo.',
     'The GRUB one got me too. Now I always read the Arch news page before updating.', 'jimmy', 8),
    ('Too real. Last time it was a GRUB update the night before a demo.',
     'Switched to systemd-boot after that and never looked back.', 'timmy', 20)
) AS c(parent_content, content, username, mins)
JOIN comments AS parent
    ON parent.content = c.parent_content AND parent.parent_comment_id IS NOT NULL;

-- Bulk comments for testing pagination (COMMENTS_PER_PAGE = 10).
-- With the hand-written comments above, the first branch gets:
--   top-level on the post: 3 + 32 = 35  -> 4 pages
--   replies to C1:         2 + 23 = 25  -> 3 pages
--   replies to C1.1:       2 + 23 = 25  -> 3 pages

-- More top-level comments on the first post
INSERT INTO comments (content, post_id, parent_comment_id, user_id, created_at, updated_at)
SELECT
    format('Top-level comment #%s. %s', n + 3, (ARRAY[
        'Pacman is still the fastest package manager I have used.',
        'The Arch Wiki is useful even if you do not run Arch.',
        'Partial upgrades are the real enemy, not Arch itself.',
        'I moved to EndeavourOS for the easier install, same base.',
        'Mine broke once in 2 years and it was my own fault.'
    ])[1 + n % 5]),
    p.id,
    NULL,
    (SELECT id FROM users WHERE username = CASE WHEN n % 2 = 0 THEN 'timmy' ELSE 'jimmy' END),
    p.created_at + (60 + n * 5) * interval '1 minute',
    p.created_at + (60 + n * 5) * interval '1 minute'
FROM (SELECT id, created_at FROM posts ORDER BY id LIMIT 1) AS p
CROSS JOIN generate_series(1, 32) AS n;

-- More replies to C1 and to C1.1
INSERT INTO comments (content, post_id, parent_comment_id, user_id, created_at, updated_at)
SELECT
    format('%s #%s. %s', t.label, n + 2, (ARRAY[
        'Agreed.',
        'Happened to me last month too.',
        'Just pin the package and move on.',
        'This is why I keep a live USB in my drawer.',
        'Honestly the fix is usually one line in the Arch news.'
    ])[1 + n % 5]),
    parent.post_id,
    parent.id,
    (SELECT id FROM users WHERE username = CASE WHEN n % 2 = 0 THEN 'jimmy' ELSE 'timmy' END),
    parent.created_at + (60 + n * 3) * interval '1 minute',
    parent.created_at + (60 + n * 3) * interval '1 minute'
FROM (VALUES
    ('Give it a week. Arch waits until you have a deadline before it breaks.', 'Reply'),
    ('Too real. Last time it was a GRUB update the night before a demo.', 'Nested reply')
) AS t(parent_content, label)
JOIN comments AS parent ON parent.content = t.parent_content
CROSS JOIN generate_series(1, 23) AS n;

-- 100 posts by timmy, 10 per topic, for testing "My posts" pagination and
-- topic filtering. Spread one hour apart, starting 2 days ago and going back.
INSERT INTO posts (content, topic_id, user_id, created_at, updated_at)
SELECT
    format(tpl.text, t.content),
    t.id,
    (SELECT id FROM users WHERE username = 'timmy'),
    now() - interval '2 days' - ((t.id - 1) * 10 + tpl.n) * interval '1 hour',
    now() - interval '2 days' - ((t.id - 1) * 10 + tpl.n) * interval '1 hour'
FROM topics AS t
CROSS JOIN (VALUES
    (1,  'Weekly %s thread: what has everyone been into lately?'),
    (2,  'Unpopular opinion about %s: the basics matter way more than the latest trends.'),
    (3,  'Looking for %s recommendations. Where should a beginner start?'),
    (4,  'What got you into %s in the first place?'),
    (5,  'Biggest %s mistake you made early on? Mine was not asking for help sooner.'),
    (6,  'Is it just me or has the %s community gotten a lot friendlier recently?'),
    (7,  'Any good podcasts or channels about %s? Need something for my commute.'),
    (8,  'Hot take: %s discussions online are way better than they were five years ago.'),
    (9,  'Share one %s tip you wish you had learned earlier.'),
    (10, 'Thinking of spending more time on %s this year. Any advice on staying consistent?')
) AS tpl(n, text);
