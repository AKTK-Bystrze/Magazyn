SELECT * FROM reservations;

SELECT
    MIN(start_date) AS first_order_date,
    MAX(end_date) AS last_order_date
FROM reservations;

SELECT
    (SELECT COUNT(DISTINCT id) FROM profiles) AS total_profiles,
    (SELECT COUNT(*) FROM reservation_history) AS total_historical_reservations,
    (SELECT COUNT(*) FROM reservations) AS total_reservations;

--what is a difference between reservation_history and reservations

SELECT
    et.name, e.type_id,
    COUNT(e.id) AS equipment_count
FROM equipment e
JOIN equipment_types et ON e.type_id = et.id
GROUP BY et.name, e.type_id
ORDER BY equipment_count DESC;