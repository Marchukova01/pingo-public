ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS sub_category text;

DO $$
DECLARE constraint_name text;
BEGIN
  FOR constraint_name IN
    SELECT conname FROM pg_constraint
    WHERE conrelid = 'subscriptions'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%sub_category%'
  LOOP
    EXECUTE format('ALTER TABLE subscriptions DROP CONSTRAINT %I', constraint_name);
  END LOOP;
END $$;

UPDATE subscriptions
SET sub_category = CASE
  WHEN sub_category IN ('Видео и кино', 'Музыка', 'Игры') THEN 'Развлечения'
  WHEN sub_category IN ('Развлечения', 'Обучение', 'Связь и облако', 'Здоровье и спорт', 'Работа и сервисы') THEN sub_category
  WHEN lower(sub_name) ~ 'netflix|кинопоиск|ivi|okko|kion|premier|youtube|ютуб|spotify|music|музык|soundcloud|xbox|playstation|steam|игр' THEN 'Развлечения'
  WHEN lower(sub_name) ~ 'coursera|stepik|skillbox|duolingo|образован|обучен' THEN 'Обучение'
  WHEN lower(sub_name) ~ 'icloud|google one|dropbox|мтс|билайн|мегафон|tele2|теле2|связь' THEN 'Связь и облако'
  WHEN lower(sub_name) ~ 'fitness|фитнес|спорт|yoga|йога' THEN 'Здоровье и спорт'
  WHEN lower(sub_name) ~ 'chatgpt|github|notion|figma|canva|office|adobe|работ' THEN 'Работа и сервисы'
  ELSE 'Другое'
END;

ALTER TABLE subscriptions ALTER COLUMN sub_category SET DEFAULT 'Другое';
ALTER TABLE subscriptions ALTER COLUMN sub_category SET NOT NULL;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_sub_category_check
  CHECK (sub_category IN ('Развлечения', 'Обучение', 'Связь и облако', 'Здоровье и спорт', 'Работа и сервисы', 'Другое'));
