// Clarizen clone — login → dashboard → timesheet (Go + PostgreSQL)
// Clean-room reimplementation dari analisa behavior, bukan copy source.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	db       *sql.DB
	appSecret string
	adminUser string
	tplLogin  *template.Template
	pageTpl   = map[string]*template.Template{}
)

func loadEnv() (string, string) {
	// baca .env sederhana
	env := map[string]string{}
	b, err := os.ReadFile(".env")
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			kv := strings.SplitN(line, "=", 2)
			if len(kv) == 2 {
				env[kv[0]] = kv[1]
			}
		}
	}
	dbPass := env["DB_PASSWORD"]
	if dbPass == "" {
		dbPass = os.Getenv("DB_PASSWORD")
	}
	secret := env["APP_SECRET"]
	if secret == "" {
		secret = os.Getenv("APP_SECRET")
	}
	if secret == "" {
		secret = "clarizen-dev-secret"
	}
	return dbPass, secret
}

func initTemplates() {
	base := "cmd/templates"
	// login page (layout + login)
	loginFiles := []string{base + "/layout.html", base + "/login.html"}
	tplLogin = template.Must(template.ParseFiles(loginFiles...))
	// halaman app: layout + konten per halaman
	for name, content := range map[string]string{
		"dashboard": "dashboard.html",
		"timesheet": "timesheet.html",
	} {
		files := []string{base + "/app.html", base + "/" + content}
		pageTpl[name] = template.Must(template.ParseFiles(files...))
	}
}

// ---- session: HMAC-signed cookie ----
func sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func makeToken(username string) string {
	return username + "." + sign(username)
}

func verifyToken(token string) (string, bool) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return "", false
	}
	expected := sign(parts[0])
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return "", false
	}
	return parts[0], true
}

func currentUser(r *http.Request) (string, bool) {
	c, err := r.Cookie("session")
	if err != nil {
		return "", false
	}
	return verifyToken(c.Value)
}

func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r.WithContext(r.Context()))
		_ = u
	}
}

// ---- handlers ----
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")

		var hash string
		err := db.QueryRow("SELECT password_hash FROM users WHERE username=$1", username).Scan(&hash)
		if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
			tplLogin.ExecuteTemplate(w, "layout", map[string]any{"Error": "Username atau password salah"})
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: "session", Value: makeToken(username), Path: "/",
			HttpOnly: true, SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	tplLogin.ExecuteTemplate(w, "layout", nil)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

type dashData struct {
	Username  string
	Initial   string
	Active    string
	Now       string
	Overdue   int
	DueWeek   int
	Planned   int
	AtRisk    int
	TsLogged  string
	TsTarget  string
	WeekRange string
	Workload  string
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)

	var overdue, dueWeek, planned, atRisk int
	db.QueryRow("SELECT COUNT(*) FROM work_items WHERE due_date IS NOT NULL AND due_date < CURRENT_DATE").Scan(&overdue)
	db.QueryRow("SELECT COUNT(*) FROM work_items WHERE due_date IS NOT NULL AND due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '7 days'").Scan(&dueWeek)
	db.QueryRow("SELECT COUNT(*) FROM work_items").Scan(&planned)
	db.QueryRow("SELECT COUNT(*) FROM work_items WHERE due_date IS NOT NULL AND due_date < CURRENT_DATE + INTERVAL '3 days' AND due_date >= CURRENT_DATE").Scan(&atRisk)

	var spentHrs, capHrs int
	db.QueryRow("SELECT COALESCE(SUM(minutes)/60,0) FROM timesheet_entries WHERE entry_date BETWEEN CURRENT_DATE - INTERVAL '6 days' AND CURRENT_DATE").Scan(&spentHrs)
	capHrs = 32

	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()-1))
	weekEnd := weekStart.AddDate(0, 0, 6)

	workload := ""
	if capHrs > 0 {
		workload = strconv.Itoa(spentHrs * 100 / capHrs) + "%"
	}

	data := dashData{
		Username:  u, Initial: strings.ToUpper(u[:1]), Active: "dashboard",
		Now:       now.Format("Monday, 02 Jan 2006"),
		Overdue:   overdue,
		DueWeek:   dueWeek,
		Planned:   planned,
		AtRisk:    atRisk,
		TsLogged:  fmt.Sprintf("%d", spentHrs),
		TsTarget:  fmt.Sprintf("%d", capHrs),
		WeekRange: weekStart.Format("02/01/06") + " - " + weekEnd.Format("02/01/06"),
		Workload:  workload,
	}
	pageTpl["dashboard"].ExecuteTemplate(w, "app", data)
}

type wiRow struct {
	ID           int
	ProjectName  string
	Customer     string
	Name         string
	DueDate      string
	Mon, Tue, Wed, Thu, Fri, Sat, Sun string
	Total        string
}

type dayCell struct {
	Short string
	Num   int
}

type tsData struct {
	Username  string
	Initial   string
	Active    string
	WeekRange string
	Days      []dayCell
	WorkItems []wiRow
}

func handleTimesheet(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()-1))
	weekEnd := weekStart.AddDate(0, 0, 6)

	rows, err := db.Query(`
		SELECT wi.id, p.name, p.customer, wi.name, COALESCE(wi.due_date::text,''),
		       wi.mon_mins, wi.tue_mins, wi.wed_mins, wi.thu_mins, wi.fri_mins, wi.sat_mins, wi.sun_mins
		FROM work_items wi LEFT JOIN projects p ON p.id = wi.project_id
		ORDER BY wi.id`)
	if err != nil {
		log.Printf("timesheet query: %v", err)
		http.Error(w, "db error", 500)
		return
	}
	defer rows.Close()
	log.Printf("timesheet rows fetched")

	days := []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	var items []wiRow
	for rows.Next() {
		var w wiRow
		var mins [7]int
		err := rows.Scan(&w.ID, &w.ProjectName, &w.Customer, &w.Name, &w.DueDate,
			&mins[0], &mins[1], &mins[2], &mins[3], &mins[4], &mins[5], &mins[6])
		if err != nil {
			log.Printf("scan row %d: %v", w.ID, err)
			continue
		}
		vals := []*string{&w.Mon, &w.Tue, &w.Wed, &w.Thu, &w.Fri, &w.Sat, &w.Sun}
		total := 0
		for i, d := range days {
			_ = d
			if mins[i] > 0 {
				*vals[i] = fmt.Sprintf("%d h", mins[i]/60)
				total += mins[i] / 60
			} else {
				*vals[i] = "0 h"
			}
		}
		w.Total = fmt.Sprintf("%d h", total)
		items = append(items, w)
	}
	log.Printf("timesheet items: %d", len(items))

	names := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	var dayCells []dayCell
	for i, n := range names {
		dayCells = append(dayCells, dayCell{Short: n, Num: weekStart.AddDate(0, 0, i).Day()})
	}

	data := tsData{
		Username:  u, Initial: strings.ToUpper(u[:1]), Active: "timesheet",
		WeekRange: weekStart.Format("02/01/06") + " - " + weekEnd.Format("02/01/06"),
		Days:      dayCells,
		WorkItems: items,
	}
	if err := pageTpl["timesheet"].ExecuteTemplate(w, "app", data); err != nil {
		log.Printf("timesheet template: %v", err)
	}
}

func main() {
	dbPass, secret := loadEnv()
	appSecret = secret

	dsn := fmt.Sprintf("host=127.0.0.1 port=5432 dbname=clarizen_db user=clarizen_app password=%s sslmode=disable", dbPass)
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("db open:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("db ping:", err)
	}

	// set admin password dari env (atau default)
	adminPass := os.Getenv("ADMIN_PASS")
	if adminPass == "" {
		adminPass = "P@ssw0rdB1Admin"
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	db.Exec("UPDATE users SET password_hash=$1 WHERE username='admin'", string(hash))

	initTemplates()

	mux := http.NewServeMux()
	mux.HandleFunc("/login", handleLogin)
	mux.HandleFunc("/logout", handleLogout)
	mux.Handle("/dashboard", requireAuth(handleDashboard))
	mux.Handle("/timesheet", requireAuth(handleTimesheet))
	mux.Handle("/", requireAuth(handleDashboard))

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8084"
	}
	log.Printf("clarizen listening on :%s", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}
