CREATE TABLE products (
    product_id             STRING(36)  NOT NULL,
    name                   STRING(255) NOT NULL,
    description            STRING(MAX),
    category               STRING(100) NOT NULL,
    base_price             NUMERIC     NOT NULL,
    discount_percent       NUMERIC,
    discount_start_date    TIMESTAMP,
    discount_end_date      TIMESTAMP,
    status                 STRING(20)  NOT NULL,
    created_at             TIMESTAMP   NOT NULL,
    updated_at             TIMESTAMP   NOT NULL,
    archived_at            TIMESTAMP,
) PRIMARY KEY (product_id)
