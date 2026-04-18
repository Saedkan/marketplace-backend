CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL CHECK (price >= 0),
    stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_price ON products(price);

INSERT INTO products (name, description, price, stock, category_id) VALUES 
    ('iPhone 15 Pro Max', 'Новый iPhone с большим экраном', 1299.99, 8, 1),
    ('Samsung TV', '4K телевизор', 599.99, 5, 1),
    ('Футболка', 'Хлопковая футболка', 29.99, 100, 2),
    ('Go-программирование', 'Книга по Go', 49.99, 20, 3);