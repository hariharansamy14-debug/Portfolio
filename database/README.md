# Database

The current application uses SQLite.

- `migrations/001_initial_schema.up.sql` creates the messages and projects tables.
- `migrations/001_initial_schema.down.sql` removes those tables.
- `migrations/003_experience_status.up.sql` adds an optional public status to experience entries.
- `migrations/003_experience_status.down.sql` removes that status column.
- `seeds/initial_data.sql` inserts the default projects.

Set `DB_PATH` to a persistent location. Docker Compose stores the SQLite database in the
`portfolio-data` volume.
