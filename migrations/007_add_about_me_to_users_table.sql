-- Migration: Add about_me column to users table (PostgreSQL, UTC+7)
ALTER TABLE users
ADD COLUMN IF NOT EXISTS about_me TEXT NOT NULL DEFAULT '';
