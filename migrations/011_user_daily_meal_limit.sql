ALTER TABLE users
    ADD COLUMN IF NOT EXISTS daily_meal_limit integer CHECK (daily_meal_limit >= 0);
