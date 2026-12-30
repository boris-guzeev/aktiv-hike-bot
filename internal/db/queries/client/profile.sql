-- name: ListUserAchievements :many
SELECT a.name, a.description, ua.value
FROM telegram_users_to_achievements ua
JOIN achievements a ON a.id = ua.achievement_id
WHERE ua.telegram_user_id = $1
ORDER BY a.id;
