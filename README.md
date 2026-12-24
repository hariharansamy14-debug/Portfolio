# Portfolio: Hariharan M

A lightweight full-stack portfolio using HTML, CSS, JavaScript, Go, and SQLite.

## Structure

- `frontend/public/`: public HTML, CSS, and JavaScript
- `frontend/admin.html` and `frontend/admin.js`: admin CMS interface
- `backend/`: Go server and module
- `database/migrations/`: SQLite schema migrations
- `database/seeds/`: initial seed data
- `uploads/`: persistent uploads and the default profile portrait

## Run locally

Go 1.22+ is required.

Windows PowerShell:

```powershell
$env:ADMIN_USERNAME='admin'
$env:ADMIN_PASSWORD='replace-with-a-strong-local-password'
$env:WEB3FORMS_ACCESS_KEY='replace-with-your-web3forms-access-key'
$env:PORT='8080'
$root = (Resolve-Path '.').Path
if (-not (Test-Path "$root\backend\go.mod")) { throw 'Run these commands from the portfolio project root.' }
$env:DB_PATH="$root\portfolio.db"
$env:FRONTEND_DIR="$root\frontend\public"
$env:ADMIN_TEMPLATE="$root\frontend\admin.html"
$env:LOGIN_TEMPLATE="$root\frontend\admin-login.html"
$env:UPLOAD_DIR="$root\uploads"
Set-Location "$root\backend"
go run .
```

Replace the password placeholder with a strong local password before running. The initial
administrator is created on the first startup; the configured username and password must
match that first initialization.

Site: http://localhost:8080  
Admin login: http://localhost:8080/admin/login

## API

- `GET /api/projects`: list projects
- `GET /api/public`: list published portfolio content and settings
- `POST /api/contact`: submit a contact message

## CMS

After configuring `ADMIN_USERNAME` and `ADMIN_PASSWORD`, open `http://localhost:8080/admin/login`.
The CMS provides protected editors for projects, skills, experience, education, certifications,
navigation, sections, theme, profile, resume, media, settings, and contact messages. Contact
form submissions are saved in SQLite and forwarded to Web3Forms when `WEB3FORMS_ACCESS_KEY`
is configured; the key stays on the Go server and is not included in frontend code.
New projects are published by default; uncheck **Published** to keep one as a draft. Existing
drafts must be marked **Published** before they appear on the homepage. The public header always
includes an **Admin** link to the login page, even if the navigation list is customized.
Experience status is optional and can be set to Current or Completed, or hidden from the public page.
The Profile editor uploads a replacement portrait and lets you adjust horizontal/vertical
crop position and zoom before saving; the public homepage uses the saved crop settings.

Uploads are stored in `UPLOAD_DIR` (the Docker deployment uses `/srv/uploads`) and remain
available across restarts when the directory or `./uploads` volume is retained.

## Docker Compose

Set the deployment values in PowerShell, then run:

```powershell
$env:ADMIN_USERNAME='admin'
$env:ADMIN_PASSWORD='replace-with-a-strong-password'
$env:WEB3FORMS_ACCESS_KEY='replace-with-your-web3forms-access-key'
$env:PORT='8080'
docker compose up --build
```
