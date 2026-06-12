-- +goose Up
INSERT INTO categories (name, is_active) VALUES
    ('Mains', TRUE),
    ('Drinks', TRUE),
    ('Desserts', TRUE);

INSERT INTO items (category_id, name, description, price, is_available) VALUES
    (1, 'Nasi Lemak',       'Coconut rice with sambal, egg, and anchovies', 1200, TRUE),
    (1, 'Chicken Rice',     'Hainanese chicken rice with soup',              1100, TRUE),
    (1, 'Mee Goreng',       'Fried noodles with egg and vegetables',          950, TRUE),
    (2, 'Teh Tarik',        'Pulled milk tea',                                350, TRUE),
    (2, 'Milo Ais',         'Iced Milo',                                      400, TRUE),
    (2, 'Sirap Bandung',    'Rose syrup with milk',                           350, TRUE),
    (3, 'Cendol',           'Shaved ice with coconut milk and palm sugar',    550, TRUE),
    (3, 'Kuih Lapis',       'Layered steamed cake',                           250, TRUE);

-- +goose Down
DELETE FROM items;
DELETE FROM categories;
