INSERT INTO products (id, name, type, price, created_at)
VALUES
    ('e9a9c15a-b2cc-4a29-a5de-319f95596ef3', 'Bayam', 'Sayuran', 8000, NOW() - INTERVAL '4 day'),
    ('4288bdb9-6d6a-4f81-8d7f-3734f4f8e5cb', 'Ayam Fillet', 'Protein', 55000, NOW() - INTERVAL '3 day'),
    ('45f77fb1-9223-4ca7-b00e-44ace5ed1f89', 'Apel Fuji', 'Buah', 25000, NOW() - INTERVAL '2 day'),
    ('16e14591-a153-4f5a-8e5e-b49f6f2f275e', 'Keripik Kentang', 'Snack', 18000, NOW() - INTERVAL '1 day')
ON CONFLICT (id) DO NOTHING;
