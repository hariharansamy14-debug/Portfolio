package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func contactTestApp(t *testing.T, key string, client *http.Client) *app {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
		CREATE TABLE messages (id INTEGER PRIMARY KEY, name TEXT NOT NULL, email TEXT NOT NULL, message TEXT NOT NULL, read_at DATETIME, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);
		CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		INSERT INTO settings(key,value) VALUES ('contact_success','Message sent.');
	`); err != nil {
		t.Fatal(err)
	}
	return &app{db: db, web3formsKey: key, web3formsHTTP: client}
}

func TestContactStoresAndForwardsToWeb3Forms(t *testing.T) {
	called := false
	client := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		called = true
		if request.Method != http.MethodPost || request.URL.String() != "https://api.web3forms.com/submit" {
			t.Errorf("unexpected Web3Forms request: %s %s", request.Method, request.URL)
		}
		var payload map[string]string
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Errorf("decode Web3Forms payload: %v", err)
		}
		if payload["access_key"] != "test-access-key" || payload["name"] != "Test sender" ||
			payload["email"] != "sender@example.com" || payload["message"] != "Hello" {
			t.Errorf("unexpected Web3Forms payload: %#v", payload)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
			Header:     make(http.Header),
		}, nil
	})}
	a := contactTestApp(t, "test-access-key", client)
	request := httptest.NewRequest(http.MethodPost, "/api/contact",
		strings.NewReader(`{"name":"Test sender","email":"sender@example.com","message":"Hello"}`))
	response := httptest.NewRecorder()

	a.contact(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.Code, response.Body.String())
	}
	if !called {
		t.Fatal("expected Web3Forms to be called")
	}
	var count int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected message to be stored, got %d", count)
	}
}

func TestContactWithoutWeb3FormsKeyReportsConfigurationError(t *testing.T) {
	a := contactTestApp(t, "", nil)
	request := httptest.NewRequest(http.MethodPost, "/api/contact",
		strings.NewReader(`{"name":"Test sender","email":"sender@example.com","message":"Hello"}`))
	response := httptest.NewRecorder()

	a.contact(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, response.Code)
	}
	var count int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected locally stored message, got %d", count)
	}
}

func TestValidExperienceStatus(t *testing.T) {
	tests := []struct {
		name  string
		value any
		valid bool
	}{
		{name: "hidden", value: "", valid: true},
		{name: "current", value: "Current", valid: true},
		{name: "completed", value: "Completed", valid: true},
		{name: "legacy label", value: "Ongoing", valid: false},
		{name: "unknown label", value: "Paused", valid: false},
		{name: "non-string", value: 1, valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if valid := validExperienceStatus(map[string]any{"status": test.value}); valid != test.valid {
				t.Fatalf("validExperienceStatus(%#v) = %t, want %t", test.value, valid, test.valid)
			}
		})
	}
}

func TestAdminCanCreateAndUpdateExperienceStatus(t *testing.T) {
	a := contactTestApp(t, "", nil)
	if _, err := a.db.Exec(`CREATE TABLE experience (
		id INTEGER PRIMARY KEY,
		role TEXT NOT NULL,
		company TEXT NOT NULL,
		start_date TEXT NOT NULL DEFAULT '',
		end_date TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		technologies TEXT NOT NULL DEFAULT '',
		visible INTEGER NOT NULL DEFAULT 1,
		sort_order INTEGER NOT NULL DEFAULT 0
	)`); err != nil {
		t.Fatal(err)
	}

	createRequest := httptest.NewRequest(http.MethodPost, "/api/admin/experience",
		strings.NewReader(`{"role":"Test role","company":"Test company","status":"Current"}`))
	createResponse := httptest.NewRecorder()
	a.adminCollection(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected create status %d, got %d: %s", http.StatusCreated, createResponse.Code, createResponse.Body.String())
	}
	var status string
	if err := a.db.QueryRow("SELECT status FROM experience WHERE id=1").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "Current" {
		t.Fatalf("expected saved status Current, got %q", status)
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/api/admin/experience?id=1",
		strings.NewReader(`{"status":"Completed"}`))
	updateResponse := httptest.NewRecorder()
	a.adminCollection(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("expected update status %d, got %d: %s", http.StatusOK, updateResponse.Code, updateResponse.Body.String())
	}
	if err := a.db.QueryRow("SELECT status FROM experience WHERE id=1").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "Completed" {
		t.Fatalf("expected saved status Completed, got %q", status)
	}

	invalidRequest := httptest.NewRequest(http.MethodPut, "/api/admin/experience?id=1",
		strings.NewReader(`{"status":"Ongoing"}`))
	invalidResponse := httptest.NewRecorder()
	a.adminCollection(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid status %d, got %d", http.StatusBadRequest, invalidResponse.Code)
	}
}

func TestPublicReturnsRecordDetailsAndMediaMetadata(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`
		CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE sections (id INTEGER PRIMARY KEY, key TEXT, title TEXT, section_type TEXT, content TEXT, sort_order INTEGER, visible INTEGER);
		CREATE TABLE navigation (id INTEGER PRIMARY KEY, label TEXT, url TEXT, sort_order INTEGER, visible INTEGER);
		CREATE TABLE projects (id INTEGER PRIMARY KEY, title TEXT, description TEXT, technologies TEXT, image_url TEXT, project_url TEXT, repo_url TEXT, featured INTEGER, published INTEGER, sort_order INTEGER);
		CREATE TABLE skills (id INTEGER PRIMARY KEY, name TEXT, category TEXT, description TEXT, proficiency TEXT, visible INTEGER, sort_order INTEGER);
		CREATE TABLE experience (id INTEGER PRIMARY KEY, role TEXT, company TEXT, start_date TEXT, end_date TEXT, current INTEGER, status TEXT, description TEXT, technologies TEXT, visible INTEGER, sort_order INTEGER);
		CREATE TABLE education (id INTEGER PRIMARY KEY, institution TEXT, qualification TEXT, course TEXT, start_date TEXT, end_date TEXT, result TEXT, description TEXT, visible INTEGER, sort_order INTEGER);
		CREATE TABLE certifications (id INTEGER PRIMARY KEY, title TEXT, organization TEXT, issue_date TEXT, credential_url TEXT, image_url TEXT, published INTEGER, sort_order INTEGER);
		CREATE TABLE media (id INTEGER PRIMARY KEY, url TEXT, mime_type TEXT, alt_text TEXT);
		INSERT INTO settings(key,value) VALUES ('site_title','Test portfolio');
		INSERT INTO sections(key,title,section_type,content,sort_order,visible) VALUES
			('visible-section','Visible','text','{"body":"public"}',1,1),
			('hidden-section','Hidden','text','{"body":"private"}',2,0);
		INSERT INTO media(url,mime_type,alt_text) VALUES ('/uploads/project.png','image/png','Project alt text');
		INSERT INTO projects(title,description,technologies,image_url,published,sort_order) VALUES
			('Visible project','Description','Go, SQLite','/uploads/project.png',1,1);
		INSERT INTO skills(name,category,description,proficiency,visible,sort_order) VALUES ('Go','Programming','','',1,1);
		INSERT INTO experience(role,company,start_date,end_date,current,status,description,technologies,visible,sort_order) VALUES ('Engineer','Example','','',0,'Completed','','Go',1,1);
		INSERT INTO education(institution,qualification,course,start_date,end_date,result,description,visible,sort_order) VALUES ('School','','','','','','',1,1);
		INSERT INTO certifications(title,organization,issue_date,credential_url,image_url,published,sort_order) VALUES
			('Certificate','Example','','','/uploads/project.png',1,1);
	`)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{db: db}
	response := httptest.NewRecorder()
	a.public(response, httptest.NewRequest(http.MethodGet, "/api/public", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	projects, ok := body["projects"].([]any)
	if !ok || len(projects) != 1 {
		t.Fatalf("expected one public project, got %#v", body["projects"])
	}
	project, ok := projects[0].(map[string]any)
	if !ok {
		t.Fatalf("public project has unexpected shape: %#v", projects[0])
	}
	if project["technologies"] != "Go, SQLite" || project["image_alt"] != "Project alt text" || project["image_mime"] != "image/png" {
		t.Fatalf("public project fields or image metadata missing: %#v", project)
	}
	certifications, ok := body["certifications"].([]any)
	if !ok || len(certifications) != 1 {
		t.Fatalf("expected one public certification, got %#v", body["certifications"])
	}
	certification, ok := certifications[0].(map[string]any)
	if !ok {
		t.Fatalf("public certification has unexpected shape: %#v", certifications[0])
	}
	if certification["image_alt"] != "Project alt text" || certification["image_mime"] != "image/png" {
		t.Fatalf("public certification image metadata missing: %#v", certification)
	}
	sections, ok := body["sections"].([]any)
	if !ok || len(sections) != 2 {
		t.Fatalf("expected two section records, got %#v", body["sections"])
	}
	hidden, ok := sections[1].(map[string]any)
	if !ok {
		t.Fatalf("hidden section has unexpected shape: %#v", sections[1])
	}
	if hidden["content"] != "{}" {
		t.Fatalf("hidden section content was exposed: %#v", hidden["content"])
	}
}
