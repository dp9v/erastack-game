-- Texts become JSON objects by language code, and a set gets a list of languages.
-- The old label was free text: anything but Russian counts as English.
ALTER TABLE versions RENAME COLUMN language TO languages;

UPDATE versions SET languages = CASE
    WHEN trim(languages) LIKE 'ru%' OR trim(languages) IN ('Русский', 'русский') THEN 'ru'
    ELSE 'en'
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
