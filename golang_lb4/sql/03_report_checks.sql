USE bookstore_lab4;
SET time_zone = '+00:00';

-- Походження та стан замовлень.
SELECT source, status, COUNT(*) AS order_count,
       SUM(total_amount) AS total_uah,
       MIN(paid_at) AS first_paid_utc, MAX(paid_at) AS last_paid_utc
FROM orders
GROUP BY source, status
ORDER BY source, status;

-- Узгодженість сум. Очікуване значення inconsistent_orders дорівнює 0.
SELECT COUNT(*) AS inconsistent_orders
FROM orders AS o
LEFT JOIN (
    SELECT order_id, SUM(quantity * unit_price) AS items_total
    FROM order_items
    GROUP BY order_id
) AS i ON i.order_id = o.id
WHERE i.items_total IS NULL OR o.total_amount <> i.items_total;

-- Історія спроб Checkout без персональних даних покупців.
SELECT o.id AS order_id, o.status AS order_status, o.total_amount,
       o.paid_at AS paid_at_utc, p.id AS attempt_id,
       p.provider_payment_id, p.provider_status
FROM orders AS o
LEFT JOIN payments AS p ON p.order_id = o.id
WHERE o.source = 'checkout'
ORDER BY o.id, p.id;
