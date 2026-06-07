-- Migration: initial schema
-- Engine: MySQL 8

CREATE TABLE IF NOT EXISTS users (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name       VARCHAR(120)    NOT NULL,
    email      VARCHAR(160)    NOT NULL,
    password   VARCHAR(255)    NOT NULL,
    role       VARCHAR(20)     NOT NULL DEFAULT 'customer',
    created_at DATETIME        NULL,
    updated_at DATETIME        NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS products (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name        VARCHAR(200)    NOT NULL,
    description TEXT            NULL,
    price       DOUBLE          NOT NULL,
    stock       INT             NOT NULL DEFAULT 0,
    image_url   VARCHAR(500)    NULL,
    category    VARCHAR(100)    NULL,
    created_at  DATETIME        NULL,
    updated_at  DATETIME        NULL,
    PRIMARY KEY (id),
    KEY idx_products_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS orders (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id     BIGINT UNSIGNED NOT NULL,
    total       DOUBLE          NOT NULL,
    status      VARCHAR(20)     NOT NULL DEFAULT 'pending',
    payment_ref VARCHAR(100)    NULL,
    created_at  DATETIME        NULL,
    updated_at  DATETIME        NULL,
    PRIMARY KEY (id),
    KEY idx_orders_user_id (user_id),
    KEY idx_orders_status (status),
    CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS order_items (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    order_id   BIGINT UNSIGNED NOT NULL,
    product_id BIGINT UNSIGNED NOT NULL,
    name       VARCHAR(200)    NOT NULL,
    price      DOUBLE          NOT NULL,
    quantity   INT             NOT NULL,
    subtotal   DOUBLE          NOT NULL,
    PRIMARY KEY (id),
    KEY idx_order_items_order_id (order_id),
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
