package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	_ "modernc.org/sqlite"
)

type app struct {
	db            *sql.DB
	adminUser     string
	adminHash     string
	uploadDir     string
	web3formsKey  string
	web3formsHTTP *http.Client
	sessions      map[string]time.Time
	sessionsMu    sync.Mutex
	loginAttempts map[string][]time.Time
	loginMu       sync.Mutex
}

type row map[string]any

const schema = `
CREATE TABLE IF NOT EXISTS admins (
 id INTEGER PRIMARY KEY,
 username TEXT NOT NULL UNIQUE,
 password_hash TEXT NOT NULL,
 created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS settings (
 key TEXT PRIMARY KEY,
 value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sections (
 id INTEGER PRIMARY KEY,
 key TEXT NOT NULL UNIQUE,
 title TEXT NOT NULL DEFAULT '',
 section_type TEXT NOT NULL DEFAULT 'text',
 content TEXT NOT NULL DEFAULT '{}',
 sort_order INTEGER NOT NULL DEFAULT 0,
 visible INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS navigation (
 id INTEGER PRIMARY KEY,
 label TEXT NOT NULL,
 url TEXT NOT NULL,
 sort_order INTEGER NOT NULL DEFAULT 0,
 visible INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS projects (
 id INTEGER PRIMARY KEY,
 title TEXT NOT NULL,
 description TEXT NOT NULL DEFAULT '',
 technologies TEXT NOT NULL DEFAULT '',
 image_url TEXT NOT NULL DEFAULT '',
 project_url TEXT NOT NULL DEFAULT '',
 repo_url TEXT NOT NULL DEFAULT '',
 featured INTEGER NOT NULL DEFAULT 0,
 published INTEGER NOT NULL DEFAULT 1,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS skills (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 category TEXT NOT NULL DEFAULT '',
 description TEXT NOT NULL DEFAULT '',
 proficiency TEXT NOT NULL DEFAULT '',
 visible INTEGER NOT NULL DEFAULT 1,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS experience (
 id INTEGER PRIMARY KEY,
 role TEXT NOT NULL,
 company TEXT NOT NULL,
 start_date TEXT NOT NULL DEFAULT '',
 end_date TEXT NOT NULL DEFAULT '',
 current INTEGER NOT NULL DEFAULT 0,
 status TEXT NOT NULL DEFAULT '',
 description TEXT NOT NULL DEFAULT '',
 technologies TEXT NOT NULL DEFAULT '',
 visible INTEGER NOT NULL DEFAULT 1,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS education (
 id INTEGER PRIMARY KEY,
 institution TEXT NOT NULL,
 qualification TEXT NOT NULL DEFAULT '',
 course TEXT NOT NULL DEFAULT '',
 start_date TEXT NOT NULL DEFAULT '',
 end_date TEXT NOT NULL DEFAULT '',
 result TEXT NOT NULL DEFAULT '',
 description TEXT NOT NULL DEFAULT '',
 visible INTEGER NOT NULL DEFAULT 1,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS certifications (
 id INTEGER PRIMARY KEY,
 title TEXT NOT NULL,
 organization TEXT NOT NULL DEFAULT '',
 issue_date TEXT NOT NULL DEFAULT '',
 credential_url TEXT NOT NULL DEFAULT '',
 image_url TEXT NOT NULL DEFAULT '',
 published INTEGER NOT NULL DEFAULT 1,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS messages (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 email TEXT NOT NULL,
 message TEXT NOT NULL,
 read_at DATETIME,
 created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS media (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 file_name TEXT NOT NULL,
 url TEXT NOT NULL,
 mime_type TEXT NOT NULL,
 size INTEGER NOT NULL,
 alt_text TEXT NOT NULL DEFAULT '',
 created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

var seedSettings = map[string]string{
	"site_title":                  "Hariharan M | Software Engineer",
	"social_image":                "",
	"brand_name":                  "Hariharan M",
	"brand_short":                 "HM",
	"description":                 "Portfolio of Hariharan M, computer science student and aspiring software engineer.",
	"hero_heading":                "Hariharan M builds software and security tools.",
	"hero_subtitle":               "Computer Science and Engineering student and intern at Yuga Yatra (OPC) Private Ltd, working towards a career in software and cloud-native engineering.",
	"hero_primary_label":          "View projects",
	"hero_primary_url":            "#projects",
	"hero_secondary_label":        "Contact me",
	"hero_secondary_url":          "#contact",
	"availability":                "Software engineering / cloud & backend",
	"location":                    "Neikkarapatti, Tamil Nadu",
	"profile_image":               "/uploads/profile.png",
	"profile_image_alt":           "Portrait of Hariharan M",
	"profile_image_x":             "50",
	"profile_image_y":             "24",
	"profile_image_zoom":          "1",
	"email":                       "hariharansamy14@gmail.com",
	"phone":                       "",
	"github":                      "",
	"linkedin":                    "",
	"footer_text":                 "Software engineering & cloud systems",
	"copyright_text":              "© 2026 Hariharan M",
	"footer_visibility":           "1",
	"contact_title":               "Let’s start a conversation.",
	"contact_description":         "For opportunities, collaborations, or questions, send a message or reach me by email.",
	"contact_success":             "Message sent. Thank you!",
	"contact_error":               "The message could not be sent. Please try again or contact me by email.",
	"contact_name_label":          "Name",
	"contact_name_placeholder":    "Your name",
	"contact_email_label":         "Email",
	"contact_email_placeholder":   "you@example.com",
	"contact_message_label":       "Message",
	"contact_message_placeholder": "How can I help?",
	"contact_submit_label":        "Send message",
	"resume_visible":              "1",
	"resume_label":                "Download resume",
	"resume_url":                  "",
	"theme":                       `{"primary":"#596b52","secondary":"#a56e4a","text":"#292a26","muted":"#71695e","background":"#f5f0e7","surface":"#fffcf6","font":"DM Sans","headingFont":"Newsreader","contentWidth":"1120","sectionSpacing":"72","radius":"0","dark":"0"}`,
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func ensureColumn(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	return err
}

func (a *app) initDB(path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return err
	}
	a.db = db
	projectColumns := map[string]string{
		"technologies": "TEXT NOT NULL DEFAULT ''",
		"image_url":    "TEXT NOT NULL DEFAULT ''",
		"project_url":  "TEXT NOT NULL DEFAULT ''",
		"repo_url":     "TEXT NOT NULL DEFAULT ''",
		"featured":     "INTEGER NOT NULL DEFAULT 0",
		"published":    "INTEGER NOT NULL DEFAULT 1",
		"sort_order":   "INTEGER NOT NULL DEFAULT 0",
	}
	for column, definition := range projectColumns {
		if err := ensureColumn(db, "projects", column, definition); err != nil {
			db.Close()
			return fmt.Errorf("migrate projects.%s: %w", column, err)
		}
	}
	if err := ensureColumn(db, "messages", "read_at", "DATETIME"); err != nil {
		db.Close()
		return fmt.Errorf("migrate messages.read_at: %w", err)
	}
	if err := ensureColumn(db, "experience", "status", "TEXT NOT NULL DEFAULT ''"); err != nil {
		db.Close()
		return fmt.Errorf("migrate experience.status: %w", err)
	}

	var projectCount int
	db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&projectCount)
	if projectCount == 0 {
		db.Exec(`INSERT INTO projects(title,description,technologies,published,sort_order) VALUES
			('CIS Audit Platform','A cross-platform auditing tool targeting both Windows and Linux.','',1,1),
			('Portfolio website','A responsive full-stack site built with HTML, CSS, JavaScript, Go and SQLite.','HTML, CSS, JavaScript, Go, SQLite',1,2)`)
	}
	var skillCount int
	db.QueryRow("SELECT COUNT(*) FROM skills").Scan(&skillCount)
	if skillCount == 0 {
		db.Exec(`INSERT INTO skills(name,category,description,visible,sort_order) VALUES
			('Python, Java, JavaScript, Go (basics), HTML','Programming','',1,1),
			('MongoDB, Express.js, React, Node.js','Web development','',1,2),
			('Linux, Docker, Kubernetes (basics)','DevOps & cloud','',1,3),
			('Data structures, computer networking','Core fundamentals','',1,4)`)
	}
	var experienceCount int
	db.QueryRow("SELECT COUNT(*) FROM experience").Scan(&experienceCount)
	if experienceCount == 0 {
		db.Exec(`INSERT INTO experience(role,company,start_date,end_date,current,description,technologies,visible,sort_order) VALUES
			('Software Development Intern','Yuga Yatra (OPC) Private Ltd','','',1,'Contributing to software development tasks and technical workflows in a professional environment.','',1,1)`)
	}
	var educationCount int
	db.QueryRow("SELECT COUNT(*) FROM education").Scan(&educationCount)
	if educationCount == 0 {
		db.Exec(`INSERT INTO education(institution,qualification,course,start_date,end_date,result,description,visible,sort_order) VALUES
			('VSB Engineering College','B.E.','Computer Science and Engineering','2025','2029','First-year CGPA 8.51/10','Anna University',1,1),
			('PRG Matriculation Higher Secondary School','Higher Secondary','Class XII','2024','2025','93.17%','',1,2),
			('PRG Matriculation Higher Secondary School','Secondary School','Class X','2022','2023','84.8%','',1,3)`)
	}
	var certificationCount int
	db.QueryRow("SELECT COUNT(*) FROM certifications").Scan(&certificationCount)
	if certificationCount == 0 {
		db.Exec(`INSERT INTO certifications(title,organization,issue_date,published,sort_order) VALUES
			('Programming in Core Java','Infosys','',1,1),
			('AWS for Beginners','Great Learning','',1,2),
			('AI Fluency: AI Capabilities & Limitations','Claude AI','',1,3)`)
	}
	for key, value := range seedSettings {
		db.Exec("INSERT OR IGNORE INTO settings(key,value) VALUES (?,?)", key, value)
	}
	defaultNav := [][]any{{"Skills", "#skills", 1, 1}, {"Projects", "#projects", 2, 1}, {"Education", "#education", 3, 1}, {"Contact", "#contact", 4, 1}, {"Admin", "/admin/login", 5, 1}}
	var navCount int
	db.QueryRow("SELECT COUNT(*) FROM navigation").Scan(&navCount)
	if navCount == 0 {
		for _, n := range defaultNav {
			db.Exec("INSERT INTO navigation(label,url,sort_order,visible) VALUES (?,?,?,?)", n...)
		}
	}
	defaultSections := [][]any{{"skills", "Skills & toolkit", "skills", 1}, {"projects", "Selected projects", "projects", 2}, {"experience", "Experience", "experience", 3}, {"education", "Education & certifications", "education", 4}, {"contact", "Let’s start a conversation.", "contact", 5}}
	var sectionCount int
	db.QueryRow("SELECT COUNT(*) FROM sections").Scan(&sectionCount)
	if sectionCount == 0 {
		for _, s := range defaultSections {
			db.Exec("INSERT INTO sections(key,title,section_type,sort_order,visible) VALUES (?,?,?, ?,1)", s[0], s[1], s[2], s[3])
		}
	}
	if a.adminHash == "" {
		if password := os.Getenv("ADMIN_PASSWORD"); password != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err == nil {
				db.Exec("INSERT OR IGNORE INTO admins(username,password_hash) VALUES (?,?)", a.adminUser, string(hash))
			}
		}
	}
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM admins WHERE username=?", a.adminUser).Scan(&hash); err == nil {
		a.adminHash = hash
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (a *app) getSetting(key string) string {
	var value string
	a.db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&value)
	return value
}

func (a *app) setSetting(key, value string) error {
	_, err := a.db.Exec("INSERT INTO settings(key,value) VALUES (?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value)
	return err
}

func queryRows(db *sql.DB, query string, args ...any) ([]row, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	result := []row{}
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		item := row{}
		for i, col := range cols {
			switch v := values[i].(type) {
			case []byte:
				item[col] = string(v)
			default:
				item[col] = v
			}
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *app) public(w http.ResponseWriter, r *http.Request) {
	settingsRows, err := queryRows(a.db, "SELECT key,value FROM settings")
	if err != nil {
		http.Error(w, "could not load public settings", http.StatusInternalServerError)
		return
	}
	settings := map[string]string{}
	for _, item := range settingsRows {
		settings[item["key"].(string)] = item["value"].(string)
	}
	sections, err := queryRows(a.db, `SELECT id,key,title,section_type,
		CASE WHEN visible=1 THEN content ELSE '{}' END AS content,sort_order,visible
		FROM sections ORDER BY sort_order,id`)
	if err != nil {
		http.Error(w, "could not load public sections", http.StatusInternalServerError)
		return
	}
	navigation, err := queryRows(a.db, "SELECT * FROM navigation WHERE visible=1 ORDER BY sort_order,id")
	if err != nil {
		http.Error(w, "could not load public navigation", http.StatusInternalServerError)
		return
	}
	projects, err := queryRows(a.db, `SELECT projects.*,
		COALESCE((SELECT alt_text FROM media WHERE media.url=projects.image_url LIMIT 1),'') AS image_alt,
		COALESCE((SELECT mime_type FROM media WHERE media.url=projects.image_url LIMIT 1),'') AS image_mime
		FROM projects WHERE published=1 ORDER BY sort_order,id`)
	if err != nil {
		http.Error(w, "could not load public projects", http.StatusInternalServerError)
		return
	}
	skills, err := queryRows(a.db, "SELECT * FROM skills WHERE visible=1 ORDER BY sort_order,id")
	if err != nil {
		http.Error(w, "could not load public skills", http.StatusInternalServerError)
		return
	}
	experience, err := queryRows(a.db, "SELECT * FROM experience WHERE visible=1 ORDER BY sort_order,id")
	if err != nil {
		http.Error(w, "could not load public experience", http.StatusInternalServerError)
		return
	}
	education, err := queryRows(a.db, "SELECT * FROM education WHERE visible=1 ORDER BY sort_order,id")
	if err != nil {
		http.Error(w, "could not load public education", http.StatusInternalServerError)
		return
	}
	certifications, err := queryRows(a.db, `SELECT certifications.*,
		COALESCE((SELECT alt_text FROM media WHERE media.url=certifications.image_url LIMIT 1),'') AS image_alt,
		COALESCE((SELECT mime_type FROM media WHERE media.url=certifications.image_url LIMIT 1),'') AS image_mime
		FROM certifications WHERE published=1 ORDER BY sort_order,id`)
	if err != nil {
		http.Error(w, "could not load public certifications", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"settings": settings, "sections": sections, "navigation": navigation,
		"projects": projects, "skills": skills, "experience": experience,
		"education": education, "certifications": certifications,
	})
}

func (a *app) projects(w http.ResponseWriter, r *http.Request) {
	projects, err := queryRows(a.db, "SELECT id,title,description,technologies,image_url,project_url,repo_url,featured,published,sort_order FROM projects WHERE published=1 ORDER BY sort_order,id")
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

type contactSubmission struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func (a *app) forwardContact(ctx context.Context, message contactSubmission) error {
	payload, err := json.Marshal(map[string]string{
		"access_key": a.web3formsKey,
		"name":       message.Name,
		"email":      message.Email,
		"subject":    "New portfolio contact from " + message.Name,
		"message":    message.Message,
	})
	if err != nil {
		return fmt.Errorf("encode Web3Forms request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.web3forms.com/submit", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create Web3Forms request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	client := a.web3formsHTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("send Web3Forms request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Web3Forms returned HTTP %d", response.StatusCode)
	}
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 16<<10))
	if err != nil {
		return fmt.Errorf("read Web3Forms response: %w", err)
	}
	var result struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return fmt.Errorf("decode Web3Forms response: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("Web3Forms did not accept the contact submission")
	}
	return nil
}

func (a *app) contact(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var m contactSubmission
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	m.Name, m.Email, m.Message = strings.TrimSpace(m.Name), strings.TrimSpace(m.Email), strings.TrimSpace(m.Message)
	if _, err := mail.ParseAddress(m.Email); err != nil || m.Name == "" || m.Message == "" {
		http.Error(w, "name, valid email and message are required", http.StatusBadRequest)
		return
	}
	if _, err := a.db.Exec("INSERT INTO messages(name,email,message) VALUES (?,?,?)", m.Name, m.Email, m.Message); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	if strings.TrimSpace(a.web3formsKey) == "" {
		log.Printf("Web3Forms contact forwarding is not configured")
		http.Error(w, "Your message was saved locally, but email delivery is not configured.", http.StatusServiceUnavailable)
		return
	}
	if err := a.forwardContact(r.Context(), m); err != nil {
		log.Printf("Web3Forms contact forwarding failed: %v", err)
		http.Error(w, "Your message was saved locally, but email delivery failed. Please try again later.", http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": a.getSetting("contact_success")})
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (a *app) loginRateLimited(ip string) bool {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	now := time.Now()
	recent := []time.Time{}
	for _, t := range a.loginAttempts[ip] {
		if now.Sub(t) < 15*time.Minute {
			recent = append(recent, t)
		}
	}
	a.loginAttempts[ip] = recent
	if len(recent) >= 10 {
		return true
	}
	a.loginAttempts[ip] = append(recent, now)
	return false
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if a.loginRateLimited(ip) {
		http.Error(w, "too many login attempts", http.StatusTooManyRequests)
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	if input.Username != a.adminUser || bcrypt.CompareHashAndPassword([]byte(a.adminHash), []byte(input.Password)) != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token, err := randomToken()
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	a.sessionsMu.Lock()
	a.sessions[token] = time.Now().Add(12 * time.Hour)
	a.sessionsMu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name: "admin_session", Value: token, Path: "/", HttpOnly: true,
		Secure:   strings.EqualFold(env("COOKIE_SECURE", "0"), "1"),
		SameSite: http.SameSiteLaxMode, MaxAge: 12 * 60 * 60,
	})
	writeJSON(w, http.StatusOK, map[string]string{"username": a.adminUser})
}

func (a *app) authenticated(r *http.Request) bool {
	cookie, err := r.Cookie("admin_session")
	if err != nil || cookie.Value == "" {
		return false
	}
	a.sessionsMu.Lock()
	defer a.sessionsMu.Unlock()
	expires, ok := a.sessions[cookie.Value]
	if !ok || time.Now().After(expires) {
		delete(a.sessions, cookie.Value)
		return false
	}
	return true
}

func (a *app) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.authenticated(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" {
				host := r.URL.Scheme
				if host == "" {
					host = "http://" + r.Host
				}
				if !strings.HasPrefix(origin, host) {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}
		}
		next(w, r)
	}
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("admin_session"); err == nil {
		a.sessionsMu.Lock()
		delete(a.sessions, cookie.Value)
		a.sessionsMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "admin_session", Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

var allowedCollections = map[string]struct{}{
	"projects": {}, "skills": {}, "experience": {}, "education": {},
	"certifications": {}, "navigation": {}, "sections": {}, "messages": {}, "media": {},
}

var collectionColumns = map[string][]string{
	"projects":       {"title", "description", "technologies", "image_url", "project_url", "repo_url", "featured", "published", "sort_order"},
	"skills":         {"name", "category", "description", "proficiency", "visible", "sort_order"},
	"experience":     {"role", "company", "start_date", "end_date", "status", "description", "technologies", "visible", "sort_order"},
	"education":      {"institution", "qualification", "course", "start_date", "end_date", "result", "description", "visible", "sort_order"},
	"certifications": {"title", "organization", "issue_date", "credential_url", "image_url", "published", "sort_order"},
	"navigation":     {"label", "url", "sort_order", "visible"},
	"sections":       {"key", "title", "section_type", "content", "sort_order", "visible"},
	"media":          {"name", "file_name", "url", "mime_type", "size", "alt_text"},
	"messages":       {},
}

var sectionKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

func validExperienceStatus(input map[string]any) bool {
	value, present := input["status"]
	if !present {
		return true
	}
	status, ok := value.(string)
	return ok && (status == "" || status == "Current" || status == "Completed")
}

func validSectionInput(input map[string]any) bool {
	if value, present := input["key"]; present {
		key, ok := value.(string)
		if !ok || !sectionKeyPattern.MatchString(key) {
			return false
		}
	}
	if value, present := input["section_type"]; present {
		sectionType, ok := value.(string)
		if !ok {
			return false
		}
		switch sectionType {
		case "skills", "projects", "experience", "education", "contact",
			"text", "image_text", "statistics", "project_list", "call_to_action":
		default:
			return false
		}
	}
	if value, present := input["content"]; present {
		content, ok := value.(string)
		if !ok {
			return false
		}
		if strings.TrimSpace(content) == "" {
			input["content"] = "{}"
			return true
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal([]byte(content), &object); err != nil || object == nil {
			return false
		}
	}
	return true
}

func (a *app) adminCollection(w http.ResponseWriter, r *http.Request) {
	resource := strings.TrimPrefix(r.URL.Path, "/api/admin/")
	resource = strings.Trim(resource, "/")
	if _, ok := allowedCollections[resource]; !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		order := "sort_order,id"
		if resource == "messages" {
			order = "created_at DESC,id DESC"
		} else if resource == "media" {
			order = "created_at DESC,id DESC"
		}
		rows, err := queryRows(a.db, "SELECT * FROM "+resource+" ORDER BY "+order)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, rows)
	case http.MethodPost:
		a.createCollection(w, r, resource)
	case http.MethodPut:
		a.updateCollection(w, r, resource)
	case http.MethodDelete:
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if id == 0 {
			http.Error(w, "id is required", http.StatusBadRequest)
			return
		}
		if resource == "messages" {
			a.db.Exec("DELETE FROM messages WHERE id=?", id)
		} else {
			a.db.Exec("DELETE FROM "+resource+" WHERE id=?", id)
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) createCollection(w http.ResponseWriter, r *http.Request, resource string) {
	if resource == "messages" {
		http.Error(w, "messages cannot be created from admin", http.StatusBadRequest)
		return
	}
	var input map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if resource == "experience" && !validExperienceStatus(input) {
		http.Error(w, "status must be empty, Current, or Completed", http.StatusBadRequest)
		return
	}
	if resource == "sections" && !validSectionInput(input) {
		http.Error(w, "section key, type, or content is invalid", http.StatusBadRequest)
		return
	}
	cols := collectionColumns[resource]
	names, placeholders, args := []string{}, []string{}, []any{}
	for _, col := range cols {
		if value, ok := input[col]; ok {
			names = append(names, col)
			placeholders = append(placeholders, "?")
			args = append(args, value)
		}
	}
	if len(names) == 0 {
		http.Error(w, "no editable fields provided", http.StatusBadRequest)
		return
	}
	result, err := a.db.Exec("INSERT INTO "+resource+"("+strings.Join(names, ",")+") VALUES ("+strings.Join(placeholders, ",")+")", args...)
	if err != nil {
		http.Error(w, "invalid value: "+err.Error(), http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (a *app) updateCollection(w http.ResponseWriter, r *http.Request, resource string) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if id == 0 {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	var input map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if resource == "experience" && !validExperienceStatus(input) {
		http.Error(w, "status must be empty, Current, or Completed", http.StatusBadRequest)
		return
	}
	if resource == "sections" && !validSectionInput(input) {
		http.Error(w, "section key, type, or content is invalid", http.StatusBadRequest)
		return
	}
	if resource == "messages" {
		if _, ok := input["read"]; ok {
			readAt := any(nil)
			if read, _ := input["read"].(bool); read {
				readAt = time.Now()
			}
			a.db.Exec("UPDATE messages SET read_at=? WHERE id=?", readAt, id)
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	assignments, args := []string{}, []any{}
	for _, col := range collectionColumns[resource] {
		if value, ok := input[col]; ok {
			assignments = append(assignments, col+"=?")
			args = append(args, value)
		}
	}
	if len(assignments) == 0 {
		http.Error(w, "no editable fields provided", http.StatusBadRequest)
		return
	}
	args = append(args, id)
	if _, err := a.db.Exec("UPDATE "+resource+" SET "+strings.Join(assignments, ",")+" WHERE id=?", args...); err != nil {
		http.Error(w, "invalid value: "+err.Error(), http.StatusBadRequest)
		return
	}
	if resource == "sections" && input["title"] != nil {
		var key string
		if err := a.db.QueryRow("SELECT key FROM sections WHERE id=?", id).Scan(&key); err == nil && key == "contact" {
			if err := a.setSetting("contact_title", fmt.Sprint(input["title"])); err != nil {
				http.Error(w, "section saved but contact title synchronization failed", http.StatusInternalServerError)
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *app) settings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := queryRows(a.db, "SELECT key,value FROM settings")
		if err != nil {
			http.Error(w, "could not load settings", http.StatusInternalServerError)
			return
		}
		values := map[string]string{}
		for _, row := range rows {
			values[row["key"].(string)] = row["value"].(string)
		}
		writeJSON(w, http.StatusOK, values)
	case http.MethodPut:
		var input map[string]string
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		tx, err := a.db.Begin()
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		for key, value := range input {
			if strings.Contains(key, "\x00") {
				tx.Rollback()
				http.Error(w, "invalid setting", http.StatusBadRequest)
				return
			}
			if _, err := tx.Exec("INSERT INTO settings(key,value) VALUES (?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value); err != nil {
				tx.Rollback()
				http.Error(w, "could not save settings", http.StatusInternalServerError)
				return
			}
		}
		if title, ok := input["contact_title"]; ok {
			if _, err := tx.Exec("UPDATE sections SET title=? WHERE key='contact'", title); err != nil {
				tx.Rollback()
				http.Error(w, "could not save contact section title", http.StatusInternalServerError)
				return
			}
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "could not save settings", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) reorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resource := strings.TrimPrefix(r.URL.Path, "/api/admin/reorder/")
	if _, ok := allowedCollections[resource]; !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	var input []struct {
		ID    int64 `json:"id"`
		Order int   `json:"order"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	tx, _ := a.db.Begin()
	for _, item := range input {
		if item.ID > 0 {
			tx.Exec("UPDATE "+resource+" SET sort_order=? WHERE id=?", item.Order, item.ID)
		}
	}
	tx.Commit()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *app) upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		http.Error(w, "file is too large", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > 20<<20 {
		http.Error(w, "file is too large", http.StatusBadRequest)
		return
	}
	allowedTypes := map[string]string{
		"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp",
		"image/gif": ".gif", "application/pdf": ".pdf",
	}
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	mimeType := http.DetectContentType(buf[:n])
	file.Seek(0, io.SeekStart)
	ext, ok := allowedTypes[mimeType]
	if !ok {
		http.Error(w, "unsupported file type", http.StatusBadRequest)
		return
	}
	token, _ := randomToken()
	safeName := token[:16] + ext
	dst, err := os.Create(filepath.Join(a.uploadDir, safeName))
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	size, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	url := "/uploads/" + safeName
	name := filepath.Base(header.Filename)
	result, err := a.db.Exec("INSERT INTO media(name,file_name,url,mime_type,size,alt_text) VALUES (?,?,?,?,?,?)", name, safeName, url, mimeType, size, "")
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	id, _ := result.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": name, "file_name": safeName, "url": url, "mime_type": mimeType, "size": size})
}

func (a *app) serveAdmin(w http.ResponseWriter, r *http.Request) {
	if !a.authenticated(r) {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}
	http.ServeFile(w, r, contentPath("ADMIN_TEMPLATE", "frontend/admin.html", filepath.Join("..", "frontend", "admin.html")))
}

func (a *app) serveLogin(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, contentPath("LOGIN_TEMPLATE", "frontend/admin-login.html", filepath.Join("..", "frontend", "admin-login.html")))
}

func contentPath(envKey string, candidates ...string) string {
	if configured := os.Getenv(envKey); configured != "" {
		return configured
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func main() {
	adminUser := env("ADMIN_USERNAME", "admin")
	uploadDir := env("UPLOAD_DIR", contentPath("UPLOAD_DIR", "uploads", filepath.Join("..", "uploads")))
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal(err)
	}
	a := &app{
		adminUser:     adminUser,
		uploadDir:     uploadDir,
		web3formsKey:  os.Getenv("WEB3FORMS_ACCESS_KEY"),
		web3formsHTTP: &http.Client{Timeout: 10 * time.Second},
		sessions:      make(map[string]time.Time),
		loginAttempts: make(map[string][]time.Time),
	}
	if err := a.initDB(env("DB_PATH", "portfolio.db")); err != nil {
		log.Fatal(err)
	}
	defer a.db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/public", a.public)
	mux.HandleFunc("GET /api/projects", a.projects)
	mux.HandleFunc("POST /api/contact", a.contact)
	mux.HandleFunc("POST /api/admin/login", a.login)
	mux.HandleFunc("POST /api/admin/logout", a.logout)
	mux.HandleFunc("GET /api/admin/me", a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"username": a.adminUser})
	}))
	mux.HandleFunc("GET /api/admin/settings", a.requireAuth(a.settings))
	mux.HandleFunc("PUT /api/admin/settings", a.requireAuth(a.settings))
	mux.HandleFunc("POST /api/admin/upload", a.requireAuth(a.upload))
	mux.HandleFunc("PUT /api/admin/reorder/", a.requireAuth(a.reorder))
	for _, resource := range []string{"projects", "skills", "experience", "education", "certifications", "navigation", "sections", "messages", "media"} {
		resource := resource
		mux.HandleFunc("GET /api/admin/"+resource, a.requireAuth(a.adminCollection))
		mux.HandleFunc("POST /api/admin/"+resource, a.requireAuth(a.adminCollection))
		mux.HandleFunc("PUT /api/admin/"+resource, a.requireAuth(a.adminCollection))
		mux.HandleFunc("DELETE /api/admin/"+resource, a.requireAuth(a.adminCollection))
	}
	mux.HandleFunc("GET /admin/login", a.serveLogin)
	mux.HandleFunc("GET /admin.js", func(w http.ResponseWriter, r *http.Request) {
		adminTemplate := contentPath("ADMIN_TEMPLATE", "frontend/admin.html", filepath.Join("..", "frontend", "admin.html"))
		http.ServeFile(w, r, filepath.Join(filepath.Dir(adminTemplate), "admin.js"))
	})
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
	})
	for _, route := range []string{
		"/admin/dashboard", "/admin/pages", "/admin/sections", "/admin/profile", "/admin/projects",
		"/admin/skills", "/admin/experience", "/admin/education", "/admin/certifications",
		"/admin/resume", "/admin/media", "/admin/navigation", "/admin/theme", "/admin/settings", "/admin/messages",
	} {
		route := route
		mux.HandleFunc("GET "+route, a.serveAdmin)
	}
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(a.uploadDir))))
	mux.Handle("/", http.FileServer(http.Dir(env("FRONTEND_DIR", contentPath("FRONTEND_DIR", "frontend/public", filepath.Join("..", "frontend", "public"))))))

	port := env("PORT", "8080")
	log.Printf("listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
