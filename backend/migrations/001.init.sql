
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