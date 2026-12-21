CREATE TABLE orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    num TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    deliv_adrs TEXT, -- (NULL при самовывозе)
    pay_type TEXT NOT NULL DEFAULT '',
    total_price BIGINT NOT NULL DEFAULT 0,
    prepay BIGINT, -- (NULL если нет предоплаты)
    status TEXT NOT NULL DEFAULT 'Создан'
);