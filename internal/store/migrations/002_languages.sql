-- Texts become JSON objects by language code, and a set gets a list of languages.
-- Old labels were free text; those that are not a known language are kept.
ALTER TABLE versions RENAME COLUMN language TO languages;

UPDATE versions SET languages = CASE
    WHEN lower(trim(languages)) IN ('en', 'english') OR trim(languages) LIKE 'en-%' THEN 'en'
    WHEN lower(trim(languages)) = 'ru' OR trim(languages) IN ('Русский', 'русский', 'РУССКИЙ') OR trim(languages) LIKE 'ru-%' THEN 'ru'
    WHEN trim(languages) = '' THEN 'und'
    ELSE trim(languages)
END;

-- Every expression sees the row as it was before the update.
UPDATE versions SET
    title = json_object(languages, title),
    description = CASE description WHEN '' THEN '{}' ELSE json_object(languages, description) END,
    cards = (
        SELECT json_group_array(json_set(c.value, '$.text', json_object(versions.languages, c.value ->> '$.text')) ORDER BY c.key)
        FROM json_each(versions.cards) c
    ),
    languages = json_array(languages);
