CREATE DATABASE IF NOT EXISTS bookstore_lab4
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_0900_ai_ci;

USE bookstore_lab4;

SET time_zone = '+00:00';

-- 1. Категорії книг
CREATE TABLE IF NOT EXISTS categories (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,

    CONSTRAINT uq_categories_name UNIQUE (name),
    CONSTRAINT chk_categories_name
        CHECK (CHAR_LENGTH(TRIM(name)) > 0)
) ENGINE = InnoDB;

-- 2. Книги
CREATE TABLE IF NOT EXISTS books (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    category_id BIGINT UNSIGNED NOT NULL,
    title VARCHAR(200) NOT NULL,
    author VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_books_category (category_id),

    CONSTRAINT fk_books_category
        FOREIGN KEY (category_id)
        REFERENCES categories (id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_books_title
        CHECK (CHAR_LENGTH(TRIM(title)) > 0),

    CONSTRAINT chk_books_author
        CHECK (CHAR_LENGTH(TRIM(author)) > 0),

    CONSTRAINT chk_books_price
        CHECK (price > 0),

    CONSTRAINT chk_books_active
        CHECK (is_active IN (0, 1))
) ENGINE = InnoDB;

-- 3. Покупці
CREATE TABLE IF NOT EXISTS customers (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    email VARCHAR(254) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_customers_email UNIQUE (email),

    CONSTRAINT chk_customers_name
        CHECK (CHAR_LENGTH(TRIM(name)) > 0),

    CONSTRAINT chk_customers_email
        CHECK (CHAR_LENGTH(TRIM(email)) > 0)
) ENGINE = InnoDB;

-- 4. Замовлення
CREATE TABLE IF NOT EXISTS orders (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    customer_id BIGINT UNSIGNED NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    total_amount DECIMAL(10,2) NOT NULL,
    source VARCHAR(20) NOT NULL DEFAULT 'checkout',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    paid_at DATETIME NULL,

    INDEX idx_orders_customer (customer_id),
    INDEX idx_orders_status_paid_at (status, paid_at),

    CONSTRAINT fk_orders_customer
        FOREIGN KEY (customer_id)
        REFERENCES customers (id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_orders_status
        CHECK (status IN ('pending', 'paid', 'failed')),

    CONSTRAINT chk_orders_total
        CHECK (total_amount > 0),

    CONSTRAINT chk_orders_source
        CHECK (source IN ('checkout', 'generated')),

    CONSTRAINT chk_orders_payment_date
        CHECK (
            (status = 'paid' AND paid_at IS NOT NULL)
            OR
            (status IN ('pending', 'failed') AND paid_at IS NULL)
        )
) ENGINE = InnoDB;

-- 5. Позиції замовлень
CREATE TABLE IF NOT EXISTS order_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT UNSIGNED NOT NULL,
    book_id BIGINT UNSIGNED NOT NULL,
    book_title VARCHAR(200) NOT NULL,
    quantity INT UNSIGNED NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,

    CONSTRAINT uq_order_items_book
        UNIQUE (order_id, book_id),

    INDEX idx_order_items_book (book_id),

    CONSTRAINT fk_order_items_order
        FOREIGN KEY (order_id)
        REFERENCES orders (id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_order_items_book
        FOREIGN KEY (book_id)
        REFERENCES books (id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_order_items_quantity
        CHECK (quantity > 0),

    CONSTRAINT chk_order_items_price
        CHECK (unit_price > 0),

    CONSTRAINT chk_order_items_title
        CHECK (CHAR_LENGTH(TRIM(book_title)) > 0)
) ENGINE = InnoDB;

-- 6. Спроби оплати
CREATE TABLE IF NOT EXISTS payments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT UNSIGNED NOT NULL,

    provider_order_id VARCHAR(100)
        CHARACTER SET ascii COLLATE ascii_bin NOT NULL,

    provider_payment_id VARCHAR(100)
        CHARACTER SET ascii COLLATE ascii_bin NULL,

    amount DECIMAL(10,2) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'UAH',
    provider_status VARCHAR(50) NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL
        DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT uq_payments_provider_order
        UNIQUE (provider_order_id),

    CONSTRAINT uq_payments_provider_payment
        UNIQUE (provider_payment_id),

    INDEX idx_payments_order (order_id),

    CONSTRAINT fk_payments_order
        FOREIGN KEY (order_id)
        REFERENCES orders (id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_payments_amount
        CHECK (amount > 0),

    CONSTRAINT chk_payments_currency
        CHECK (currency = 'UAH')
) ENGINE = InnoDB;

-- Перевірка списку таблиць
SHOW TABLES;