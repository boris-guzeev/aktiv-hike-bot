-- name: ListUserAchievements :many
SELECT a.name, a.description, ua.value
FROM telegram_users_to_achievements ua
JOIN achievements a ON a.id = ua.achievement_id
WHERE ua.telegram_user_id = $1
ORDER BY a.id;

-- name: ListCompletedEvents :many
SELECT h.title_ru, h.starts_at
FROM bookings b
JOIN hikes h ON h.id = b.hike_id
WHERE b.user_id = $1 AND b.status = 'completed'
ORDER BY h.starts_at DESC, h.id DESC;
