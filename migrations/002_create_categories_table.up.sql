CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL
);

INSERT INTO categories (name) VALUES 
    ('Электроника'),
    ('Одежда'),
    ('Книги'),
    ('Дом и сад'),
    ('Спорт')
ON CONFLICT (name) DO NOTHING;