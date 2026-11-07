-- Seed file for test data
-- This creates test users that integration tests can use
-- Run: npx supabase db seed

-- Create test user 1
INSERT INTO auth.users (
  instance_id,
  id,
  aud,
  role,
  email,
  encrypted_password,
  email_confirmed_at,
  recovery_sent_at,
  last_sign_in_at,
  raw_app_meta_data,
  raw_user_meta_data,
  created_at,
  updated_at,
  confirmation_token,
  email_change,
  email_change_token_new,
  recovery_token
) VALUES (
  '00000000-0000-0000-0000-000000000000',
  '11111111-1111-1111-1111-111111111111',
  'authenticated',
  'authenticated',
  'user@example.com',
  '$2a$10$abcdefghijklmnopqrstuvwxyz123456789012345678901234567890',
  NOW(),
  NOW(),
  NOW(),
  '{"provider":"email","providers":["email"]}',
  '{}',
  NOW(),
  NOW(),
  '',
  '',
  '',
  ''
) ON CONFLICT (id) DO NOTHING;

INSERT INTO public.profiles (id, email, username, role, credit_balance, is_enabled)
VALUES (
  '11111111-1111-1111-1111-111111111111',
  'user@example.com',
  'user',
  'user',
  100000,
  true
) ON CONFLICT (id) DO NOTHING;

-- Create test user 2  
INSERT INTO auth.users (
  instance_id,
  id,
  aud,
  role,
  email,
  encrypted_password,
  email_confirmed_at,
  recovery_sent_at,
  last_sign_in_at,
  raw_app_meta_data,
  raw_user_meta_data,
  created_at,
  updated_at,
  confirmation_token,
  email_change,
  email_change_token_new,
  recovery_token
) VALUES (
  '00000000-0000-0000-0000-000000000000',
  '22222222-2222-2222-2222-222222222222',
  'authenticated',
  'authenticated',
  'admin@example.com',
  '$2a$10$abcdefghijklmnopqrstuvwxyz123456789012345678901234567890',
  NOW(),
  NOW(),
  NOW(),
  '{"provider":"email","providers":["email"]}',
  '{}',
  NOW(),
  NOW(),
  '',
  '',
  '',
  ''
) ON CONFLICT (id) DO NOTHING;

INSERT INTO public.profiles (id, email, username, role, credit_balance, is_enabled)
VALUES (
  '22222222-2222-2222-2222-222222222222',
  'admin@example.com',
  'admin',
  'admin',
  100000,
  true
) ON CONFLICT (id) DO NOTHING;

-- Create test user 3  
INSERT INTO auth.users (
  instance_id,
  id,
  aud,
  role,
  email,
  encrypted_password,
  email_confirmed_at,
  recovery_sent_at,
  last_sign_in_at,
  raw_app_meta_data,
  raw_user_meta_data,
  created_at,
  updated_at,
  confirmation_token,
  email_change,
  email_change_token_new,
  recovery_token
) VALUES (
  '00000000-0000-0000-0000-000000000000',
  '33333333-3333-3333-3333-333333333333',
  'authenticated',
  'authenticated',
  'superadmin@example.com',
  '$2a$10$abcdefghijklmnopqrstuvwxyz123456789012345678901234567890',
  NOW(),
  NOW(),
  NOW(),
  '{"provider":"email","providers":["email"]}',
  '{}',
  NOW(),
  NOW(),
  '',
  '',
  '',
  ''
) ON CONFLICT (id) DO NOTHING;

INSERT INTO public.profiles (id, email, username, role, credit_balance, is_enabled)
VALUES (
  '33333333-3333-3333-3333-333333333333',
  'superadmin@example.com',
  'super_admin',
  'super_admin',
  100000,
  true
) ON CONFLICT (id) DO NOTHING;

-- Create sample reservations; the reservation trigger records each change in reservation_history.
INSERT INTO public.reservations (
  id,
  user_id,
  equipment_id,
  start_date,
  end_date,
  status,
  is_free,
  created_at,
  updated_at
)
SELECT
  seed.id,
  seed.user_id,
  (
    SELECT e.id
    FROM public.equipment e
    JOIN public.equipment_types et ON et.id = e.type_id
    WHERE e.internal_id = seed.equipment_internal_id
      AND et.name = seed.equipment_type
  ),
  seed.start_date,
  seed.end_date,
  seed.status::public.reservation_status,
  seed.is_free,
  seed.created_at,
  NULL
FROM (
  VALUES
    ('44444444-4444-4444-4444-444444444441'::uuid, '11111111-1111-1111-1111-111111111111'::uuid, 'B102', 'kayak', DATE '2025-03-08', DATE '2025-03-09', 'RETURNED', false, TIMESTAMPTZ '2025-03-01 10:15:00+00'),
    ('44444444-4444-4444-4444-444444444442'::uuid, '22222222-2222-2222-2222-222222222222'::uuid, 'B18',  'kayak', DATE '2025-04-12', DATE '2025-04-14', 'RETURNED', false, TIMESTAMPTZ '2025-04-02 12:30:00+00'),
    ('44444444-4444-4444-4444-444444444443'::uuid, '11111111-1111-1111-1111-111111111111'::uuid, 'B21',  'kayak', DATE '2025-05-03', DATE '2025-05-04', 'CANCELLED', false, TIMESTAMPTZ '2025-04-28 08:45:00+00'),
    ('44444444-4444-4444-4444-444444444444'::uuid, '33333333-3333-3333-3333-333333333333'::uuid, 'B3',   'kayak', DATE '2025-06-21', DATE '2025-06-22', 'RETURNED', true,  TIMESTAMPTZ '2025-06-10 14:00:00+00'),
    ('44444444-4444-4444-4444-444444444445'::uuid, '22222222-2222-2222-2222-222222222222'::uuid, 'W11',  'paddle', DATE '2025-07-05', DATE '2025-07-06', 'RETURNED', false, TIMESTAMPTZ '2025-06-29 17:20:00+00'),
    ('44444444-4444-4444-4444-444444444446'::uuid, '11111111-1111-1111-1111-111111111111'::uuid, 'W15',  'paddle', DATE '2025-07-19', DATE '2025-07-20', 'CANCELLED', false, TIMESTAMPTZ '2025-07-14 09:10:00+00'),
    ('44444444-4444-4444-4444-444444444447'::uuid, '33333333-3333-3333-3333-333333333333'::uuid, 'NW113', 'paddle', DATE '2025-08-02', DATE '2025-08-03', 'RETURNED', true, TIMESTAMPTZ '2025-07-25 16:40:00+00'),
    ('44444444-4444-4444-4444-444444444448'::uuid, '22222222-2222-2222-2222-222222222222'::uuid, 'NW114', 'paddle', DATE '2025-09-13', DATE '2025-09-14', 'RETURNED', false, TIMESTAMPTZ '2025-09-05 11:05:00+00'),
    ('44444444-4444-4444-4444-444444444449'::uuid, '11111111-1111-1111-1111-111111111111'::uuid, 'NW115', 'paddle', DATE '2025-10-04', DATE '2025-10-05', 'CANCELLED', false, TIMESTAMPTZ '2025-09-28 13:25:00+00'),
    ('44444444-4444-4444-4444-444444444450'::uuid, '33333333-3333-3333-3333-333333333333'::uuid, 'NW116', 'paddle', DATE '2025-11-15', DATE '2025-11-16', 'RETURNED', false, TIMESTAMPTZ '2025-11-07 07:55:00+00')
) AS seed(id, user_id, equipment_internal_id, equipment_type, start_date, end_date, status, is_free, created_at)
ON CONFLICT (id) DO NOTHING;

-- Add 190 more rows for 200 sample reservations total; inserts are recorded by the reservation trigger.
WITH sample_numbers AS (
  SELECT generate_series(1, 190) AS number
),
sample_users AS (
  SELECT id, row_number() OVER (ORDER BY id) AS ordinal, count(*) OVER () AS total
  FROM public.profiles
),
sample_equipment AS (
  SELECT id, row_number() OVER (ORDER BY internal_id, id) AS ordinal, count(*) OVER () AS total
  FROM public.equipment
)
INSERT INTO public.reservations (
  id,
  user_id,
  equipment_id,
  start_date,
  end_date,
  status,
  is_free,
  created_at
)
SELECT
  md5('sample-reservation-' || sample_numbers.number)::uuid,
  sample_users.id,
  sample_equipment.id,
  DATE '2024-01-01' + ((sample_numbers.number * 17) % 950)::integer,
  DATE '2024-01-01' + ((sample_numbers.number * 17) % 950)::integer
    + (sample_numbers.number % 4 + 1)::integer,
  CASE WHEN sample_numbers.number % 5 = 0 THEN 'CANCELLED' ELSE 'RETURNED' END::public.reservation_status,
  sample_numbers.number % 7 = 0,
  (
    DATE '2024-01-01' + ((sample_numbers.number * 17) % 950)::integer
      - (sample_numbers.number % 15 + 1)::integer
  )::timestamp AT TIME ZONE 'UTC'
FROM sample_numbers
JOIN sample_users
  ON sample_users.ordinal = (sample_numbers.number - 1) % sample_users.total + 1
JOIN sample_equipment
  ON sample_equipment.ordinal = (sample_numbers.number - 1) % sample_equipment.total + 1
ON CONFLICT (id) DO NOTHING;
