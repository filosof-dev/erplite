CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    num TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    deliv_adrs TEXT, -- (NULL при самовывозе)
    pay_type TEXT NOT NULL DEFAULT '',
    total_price INTEGER NOT NULL DEFAULT 0,
    prepay INTEGER, -- (NULL если нет предоплаты)
    status TEXT DEFAULT 'Создан'
);