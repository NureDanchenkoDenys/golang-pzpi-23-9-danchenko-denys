USE bookstore_lab4;

SET time_zone = '+00:00';

START TRANSACTION;

-- Категорії
INSERT INTO categories (name)
SELECT data.name
FROM (
    SELECT 'Програмування' AS name
    UNION ALL
    SELECT 'Художня література'
    UNION ALL
    SELECT 'Наука'
) AS data
WHERE NOT EXISTS (
    SELECT 1
    FROM categories AS c
    WHERE c.name = data.name
);

-- Книги
INSERT INTO books (
    category_id,
    title,
    author,
    description,
    price
)
SELECT
    c.id,
    data.title,
    data.author,
    data.description,
    data.price
FROM (
    SELECT
        'Програмування' AS category_name,
        'Основи Go' AS title,
        'Олександр Коваленко' AS author,
        'Типи даних, функції, структури та інтерфейси Go.' AS description,
        450.00 AS price

    UNION ALL
    SELECT
        'Програмування',
        'Веброзробка мовою Go',
        'Ірина Мельник',
        'HTTP-сервер, маршрути, HTML-шаблони та робота з БД.',
        620.00

    UNION ALL
    SELECT
        'Художня література',
        'Місто за обрієм',
        'Марія Бондар',
        'Пригодницька історія про подорож і пошук свого шляху.',
        280.00

    UNION ALL
    SELECT
        'Художня література',
        'Осінні історії',
        'Андрій Савченко',
        'Збірка коротких оповідань.',
        240.00

    UNION ALL
    SELECT
        'Наука',
        'Світ астрономії',
        'Наталія Петренко',
        'Знайомство із Сонячною системою, зорями та галактиками.',
        390.00

    UNION ALL
    SELECT
        'Наука',
        'Математика навколо нас',
        'Олег Ткаченко',
        'Приклади застосування математики в повсякденному житті.',
        350.00
) AS data
JOIN categories AS c
    ON c.name = data.category_name
WHERE NOT EXISTS (
    SELECT 1
    FROM books AS b
    WHERE b.title = data.title
      AND b.author = data.author
);

COMMIT;

-- Перевірка каталогу
SELECT
    b.id,
    b.title AS book_title,
    b.author,
    c.name AS category,
    b.price,
    b.is_active
FROM books AS b
JOIN categories AS c
    ON c.id = b.category_id
ORDER BY b.id;

-- Перевірка створених зовнішніх ключів
SELECT
    TABLE_NAME,
    COLUMN_NAME,
    REFERENCED_TABLE_NAME,
    REFERENCED_COLUMN_NAME
FROM information_schema.KEY_COLUMN_USAGE
WHERE TABLE_SCHEMA = 'bookstore_lab4'
  AND REFERENCED_TABLE_NAME IS NOT NULL
ORDER BY TABLE_NAME, COLUMN_NAME;