package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"jbnuu-schedule-bot/models"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	ChatID    int64  `json:"chat_id"`
	IsMember  bool   `json:"is_member"`
	CreatedAt string `json:"created_at"`
}

type UserStats struct {
	TotalUsers     int `json:"total_users"`
	MemberUsers    int `json:"member_users"`
	NonMemberUsers int `json:"non_member_users"`
}

type ScheduleCache struct {
	ID        int64     `json:"id"`
	Data      string    `json:"data"` // JSON string of ScheduleResponse
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ScheduleItem represents a schedule item in the database
type ScheduleItem struct {
	ID           int       `json:"id"`
	Faculty      string    `json:"faculty"`
	Department   string    `json:"department"`
	Group        string    `json:"group"`
	Subject      string    `json:"subject"`
	Teacher      string    `json:"teacher"`
	StartTime    string    `json:"start_time"`
	EndTime      string    `json:"end_time"`
	Building     string    `json:"building"`
	Auditorium   string    `json:"auditorium"`
	TrainingType string    `json:"training_type"`
	WeekDay      string    `json:"week_day"`
	CreatedAt    time.Time `json:"created_at"`
}

type DB struct {
	conn *sql.DB
}

// UserGroup represents a user's selected group
type UserGroup struct {
	UserID     int64     `json:"user_id"`
	Faculty    string    `json:"faculty"`
	Department string    `json:"department"`
	Group      string    `json:"group"`
	CreatedAt  time.Time `json:"created_at"`
}

// UserReminder represents a user's reminder settings
type UserReminder struct {
	UserID    int64      `json:"user_id"`
	IsActive  bool       `json:"is_active"`
	LastSent  *time.Time `json:"last_sent"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// RateLimit represents a user's rate limit information
type RateLimit struct {
	UserID    int64     `json:"user_id"`
	Requests  int       `json:"requests"`
	ResetTime time.Time `json:"reset_time"`
}

// Faculty represents a faculty with ID and name
type Faculty struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Department represents a department with ID and name
type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func NewDB(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create users table if it doesn't exist
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY,
		first_name TEXT,
		last_name TEXT,
		username TEXT,
		chat_id INTEGER,
		is_member BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create users table: %w", err)
	}

	// Create schedule_cache table if it doesn't exist
	createCacheTableQuery := `
	CREATE TABLE IF NOT EXISTS schedule_cache (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		data TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createCacheTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule_cache table: %w", err)
	}

	// Create schedule_items table if it doesn't exist
	createScheduleItemsTableQuery := `
	CREATE TABLE IF NOT EXISTS schedule_items (
		id INTEGER PRIMARY KEY,
		faculty TEXT,
		department TEXT,
		group_name TEXT,
		subject TEXT,
		teacher TEXT,
		start_time TEXT,
		end_time TEXT,
		building TEXT,
		auditorium TEXT,
		training_type TEXT,
		week_day TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createScheduleItemsTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule_items table: %w", err)
	}

	// Create user_groups table if it doesn't exist
	createUserGroupsTableQuery := `
	CREATE TABLE IF NOT EXISTS user_groups (
		user_id INTEGER PRIMARY KEY,
		faculty TEXT,
		department TEXT,
		group_name TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createUserGroupsTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create user_groups table: %w", err)
	}

	// Create user_reminders table if it doesn't exist
	createUserRemindersTableQuery := `
	CREATE TABLE IF NOT EXISTS user_reminders (
		user_id INTEGER PRIMARY KEY,
		is_active BOOLEAN DEFAULT FALSE,
		last_sent DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createUserRemindersTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create user_reminders table: %w", err)
	}

	// Create rate_limits table if it doesn't exist
	createRateLimitsTableQuery := `
	CREATE TABLE IF NOT EXISTS rate_limits (
		user_id INTEGER PRIMARY KEY,
		requests INTEGER DEFAULT 0,
		reset_time DATETIME
	);`

	_, err = db.Exec(createRateLimitsTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to create rate_limits table: %w", err)
	}

	// Create indexes for better performance
	indexQueries := []string{
		"CREATE INDEX IF NOT EXISTS idx_schedule_faculty ON schedule_items(faculty);",
		"CREATE INDEX IF NOT EXISTS idx_schedule_department ON schedule_items(department);",
		"CREATE INDEX IF NOT EXISTS idx_schedule_group ON schedule_items(group_name);",
		"CREATE INDEX IF NOT EXISTS idx_schedule_week_day ON schedule_items(week_day);",
		"CREATE INDEX IF NOT EXISTS idx_schedule_start_time ON schedule_items(start_time);",
	}

	for _, query := range indexQueries {
		_, err = db.Exec(query)
		if err != nil {
			return nil, fmt.Errorf("failed to create index: %w", err)
		}
	}

	return &DB{conn: db}, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) SaveUser(user *User) error {
	query := `
	INSERT OR REPLACE INTO users (id, first_name, last_name, username, chat_id, is_member, created_at)
	VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err := d.conn.Exec(query, user.ID, user.FirstName, user.LastName, user.Username, user.ChatID, user.IsMember)
	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}

	return nil
}

func (d *DB) GetUserByID(userID int64) (*User, error) {
	query := `SELECT id, first_name, last_name, username, chat_id, is_member, created_at FROM users WHERE id = ?`
	row := d.conn.QueryRow(query, userID)

	user := &User{}
	err := row.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Username, &user.ChatID, &user.IsMember, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (d *DB) SetUserMembership(userID int64, isMember bool) error {
	query := `UPDATE users SET is_member = ? WHERE id = ?`
	_, err := d.conn.Exec(query, isMember, userID)
	if err != nil {
		return fmt.Errorf("failed to update user membership: %w", err)
	}

	return nil
}

func (d *DB) GetAllUsers() ([]*User, error) {
	query := `SELECT id, first_name, last_name, username, chat_id, is_member, created_at FROM users`
	rows, err := d.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Username, &user.ChatID, &user.IsMember, &user.CreatedAt)
		if err != nil {
			log.Printf("Error scanning user: %v", err)
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

func (d *DB) GetUserStats() (*UserStats, error) {
	// Get total users
	var totalUsers int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get total users count: %w", err)
	}

	// Get member users
	var memberUsers int
	err = d.conn.QueryRow("SELECT COUNT(*) FROM users WHERE is_member = 1").Scan(&memberUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get member users count: %w", err)
	}

	// Get non-member users
	var nonMemberUsers int
	err = d.conn.QueryRow("SELECT COUNT(*) FROM users WHERE is_member = 0").Scan(&nonMemberUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get non-member users count: %w", err)
	}

	return &UserStats{
		TotalUsers:     totalUsers,
		MemberUsers:    memberUsers,
		NonMemberUsers: nonMemberUsers,
	}, nil
}

func (d *DB) GetRecentUsers(limit int) ([]*User, error) {
	query := `SELECT id, first_name, last_name, username, chat_id, is_member, created_at 
	          FROM users 
	          ORDER BY created_at DESC 
	          LIMIT ?`
	rows, err := d.conn.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Username, &user.ChatID, &user.IsMember, &user.CreatedAt)
		if err != nil {
			log.Printf("Error scanning user: %v", err)
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

// SaveScheduleCache saves the schedule data to the cache
func (d *DB) SaveScheduleCache(schedule *models.ScheduleResponse) error {
	// Convert schedule to JSON
	data, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule data: %w", err)
	}

	// Check if cache already exists
	var count int
	err = d.conn.QueryRow("SELECT COUNT(*) FROM schedule_cache").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check cache existence: %w", err)
	}

	if count > 0 {
		// Update existing cache
		query := `UPDATE schedule_cache SET data = ?, updated_at = CURRENT_TIMESTAMP`
		_, err = d.conn.Exec(query, string(data))
		if err != nil {
			return fmt.Errorf("failed to update schedule cache: %w", err)
		}
	} else {
		// Insert new cache
		query := `INSERT INTO schedule_cache (data, created_at, updated_at) VALUES (?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`
		_, err = d.conn.Exec(query, string(data))
		if err != nil {
			return fmt.Errorf("failed to insert schedule cache: %w", err)
		}
	}

	return nil
}

// GetScheduleCache retrieves the schedule data from the cache
func (d *DB) GetScheduleCache() (*models.ScheduleResponse, error) {
	query := `SELECT data FROM schedule_cache ORDER BY updated_at DESC LIMIT 1`
	row := d.conn.QueryRow(query)

	var data string
	err := row.Scan(&data)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No cache found
		}
		return nil, fmt.Errorf("failed to get schedule cache: %w", err)
	}

	// Convert JSON string back to ScheduleResponse
	var schedule models.ScheduleResponse
	err = json.Unmarshal([]byte(data), &schedule)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedule data: %w", err)
	}

	return &schedule, nil
}

// IsScheduleCacheExpired checks if the cache is older than 24 hours
func (d *DB) IsScheduleCacheExpired() (bool, error) {
	query := `SELECT updated_at FROM schedule_cache ORDER BY updated_at DESC LIMIT 1`
	row := d.conn.QueryRow(query)

	var updatedAt time.Time
	err := row.Scan(&updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return true, nil // No cache found, so it's expired
		}
		return false, fmt.Errorf("failed to get cache update time: %w", err)
	}

	// Check if cache is older than 24 hours
	return time.Since(updatedAt).Hours() > 24, nil
}

// ClearScheduleCache clears the schedule cache
func (d *DB) ClearScheduleCache() error {
	query := `DELETE FROM schedule_cache`
	_, err := d.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to clear schedule cache: %w", err)
	}
	return nil
}

// SaveScheduleItems saves schedule items to the database
func (d *DB) SaveScheduleItems(items []models.ScheduleItem) error {
	// Clear existing items
	_, err := d.conn.Exec("DELETE FROM schedule_items")
	if err != nil {
		return fmt.Errorf("failed to clear existing schedule items: %w", err)
	}

	// Prepare statement for inserting items
	stmt, err := d.conn.Prepare(`
		INSERT INTO schedule_items (
			id, faculty, department, group_name, subject, teacher, 
			start_time, end_time, building, auditorium, training_type, week_day
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert statement: %w", err)
	}
	defer stmt.Close()

	// Use a map to track unique combinations and avoid duplicates during insertion
	uniqueItems := make(map[string]bool)

	// Insert items
	for _, item := range items {
		// Convert Unix timestamp to readable format
		weekDay := time.Unix(item.LessonDate, 0).Weekday().String()

		// Create a unique key for this item
		uniqueKey := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s",
			item.Faculty.Name, item.Department.Name, item.Group.Name,
			item.Subject.Name, item.Employee.Name, item.LessonPair.StartTime,
			item.LessonPair.EndTime, item.Auditorium.Building.Name,
			item.Auditorium.Name, item.TrainingType.Name, weekDay)

		// Skip if this item already exists
		if uniqueItems[uniqueKey] {
			continue
		}

		// Mark this item as seen
		uniqueItems[uniqueKey] = true

		_, err := stmt.Exec(
			item.ID,
			item.Faculty.Name,
			item.Department.Name,
			item.Group.Name,
			item.Subject.Name,
			item.Employee.Name,
			item.LessonPair.StartTime,
			item.LessonPair.EndTime,
			item.Auditorium.Building.Name,
			item.Auditorium.Name,
			item.TrainingType.Name,
			weekDay,
		)
		if err != nil {
			log.Printf("Error inserting schedule item %d: %v", item.ID, err)
			// Continue with other items
		}
	}

	// Remove any remaining duplicates that might have slipped through
	err = d.RemoveDuplicateScheduleItems()
	if err != nil {
		log.Printf("Error removing duplicate schedule items: %v", err)
	}

	return nil
}

// RemoveDuplicateScheduleItems removes duplicate schedule items from the database
func (d *DB) RemoveDuplicateScheduleItems() error {
	// Remove duplicates by keeping only the item with the highest ID for each unique combination
	query := `
		DELETE FROM schedule_items 
		WHERE id NOT IN (
			SELECT MAX(id) 
			FROM schedule_items 
			GROUP BY faculty, department, group_name, subject, teacher, start_time, end_time, building, auditorium, training_type, week_day
		)
	`

	_, err := d.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to remove duplicate schedule items: %w", err)
	}

	return nil
}

// GetFaculties returns a list of unique faculties
func (d *DB) GetFaculties() ([]string, error) {
	rows, err := d.conn.Query("SELECT DISTINCT faculty FROM schedule_items ORDER BY faculty")
	if err != nil {
		return nil, fmt.Errorf("failed to get faculties: %w", err)
	}
	defer rows.Close()

	var faculties []string
	for rows.Next() {
		var faculty string
		err := rows.Scan(&faculty)
		if err != nil {
			return nil, fmt.Errorf("failed to scan faculty: %w", err)
		}
		faculties = append(faculties, faculty)
	}

	return faculties, nil
}

// GetDepartmentsByFaculty returns departments for a specific faculty
func (d *DB) GetDepartmentsByFaculty(faculty string) ([]Department, error) {
	// First, let's log what we're searching for
	log.Printf("Searching for departments in faculty: '%s'", faculty)

	rows, err := d.conn.Query("SELECT DISTINCT department FROM schedule_items WHERE faculty = ? ORDER BY department", faculty)
	if err != nil {
		return nil, fmt.Errorf("failed to get departments: %w", err)
	}
	defer rows.Close()

	var departments []Department
	id := 1
	for rows.Next() {
		var departmentName string
		err := rows.Scan(&departmentName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan department: %w", err)
		}
		departments = append(departments, Department{
			ID:   id,
			Name: departmentName,
		})
		id++
	}

	// Log the results
	log.Printf("Found %d departments for faculty: '%s'", len(departments), faculty)

	// If no departments found, let's check if there are any items with similar names (case insensitive)
	if len(departments) == 0 {
		log.Printf("No exact matches found, checking for case-insensitive matches...")
		rows, err := d.conn.Query("SELECT DISTINCT department FROM schedule_items WHERE LOWER(faculty) = LOWER(?) ORDER BY department", faculty)
		if err != nil {
			return nil, fmt.Errorf("failed to get departments (case insensitive): %w", err)
		}
		defer rows.Close()

		id = 1
		for rows.Next() {
			var departmentName string
			err := rows.Scan(&departmentName)
			if err != nil {
				return nil, fmt.Errorf("failed to scan department (case insensitive): %w", err)
			}
			departments = append(departments, Department{
				ID:   id,
				Name: departmentName,
			})
			id++
		}

		log.Printf("Found %d departments with case-insensitive search", len(departments))
	}

	return departments, nil
}

// GetGroupsByDepartment returns groups for a specific department with pagination
func (d *DB) GetGroupsByDepartment(faculty, department string, offset, limit int) ([]string, error) {
	// First, let's log what we're searching for
	log.Printf("Searching for groups in faculty: '%s', department: '%s'", faculty, department)

	// Get distinct groups
	rows, err := d.conn.Query(`
		SELECT DISTINCT group_name 
		FROM schedule_items 
		WHERE faculty = ? AND department = ? 
		ORDER BY group_name
		LIMIT ? OFFSET ?`, faculty, department, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get groups: %w", err)
	}
	defer rows.Close()

	var groups []string
	for rows.Next() {
		var groupName string
		err := rows.Scan(&groupName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, groupName)
	}

	// Log the results
	log.Printf("Found %d groups for faculty: '%s', department: '%s'", len(groups), faculty, department)

	// If no groups found, let's check if there are any items with similar names (case insensitive)
	if len(groups) == 0 {
		log.Printf("No exact matches found, checking for case-insensitive matches...")
		rows, err := d.conn.Query(`
			SELECT DISTINCT group_name 
			FROM schedule_items 
			WHERE LOWER(faculty) = LOWER(?) AND LOWER(department) = LOWER(?) 
			ORDER BY group_name
			LIMIT ? OFFSET ?`, faculty, department, limit, offset)
		if err != nil {
			return nil, fmt.Errorf("failed to get groups (case insensitive): %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var groupName string
			err := rows.Scan(&groupName)
			if err != nil {
				return nil, fmt.Errorf("failed to scan group (case insensitive): %w", err)
			}
			groups = append(groups, groupName)
		}

		log.Printf("Found %d groups with case-insensitive search", len(groups))
	}

	return groups, nil
}

// GetGroupCount returns the total count of groups for a specific department
func (d *DB) GetGroupCount(faculty, department string) (int, error) {
	var count int
	err := d.conn.QueryRow(`
		SELECT COUNT(DISTINCT group_name) 
		FROM schedule_items 
		WHERE faculty = ? AND department = ?`, faculty, department).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get group count: %w", err)
	}
	return count, nil
}

// GetScheduleByGroup returns schedule items for a specific group
func (d *DB) GetScheduleByGroup(faculty, department, group string) ([]ScheduleItem, error) {
	rows, err := d.conn.Query(`
		SELECT id, faculty, department, group_name, subject, teacher, 
		       start_time, end_time, building, auditorium, training_type, week_day, created_at
		FROM schedule_items 
		WHERE faculty = ? AND department = ? AND group_name = ?
		ORDER BY week_day, start_time
	`, faculty, department, group)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}
	defer rows.Close()

	var items []ScheduleItem
	for rows.Next() {
		var item ScheduleItem
		err := rows.Scan(
			&item.ID, &item.Faculty, &item.Department, &item.Group, &item.Subject, &item.Teacher,
			&item.StartTime, &item.EndTime, &item.Building, &item.Auditorium, &item.TrainingType, &item.WeekDay, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetScheduleByDay gets schedule items for a specific day
func (d *DB) GetScheduleByDay(faculty, department, group, day string) ([]ScheduleItem, error) {
	rows, err := d.conn.Query(`
		SELECT id, faculty, department, group_name, subject, teacher, 
		       start_time, end_time, building, auditorium, training_type, week_day, created_at
		FROM schedule_items 
		WHERE faculty = ? AND department = ? AND group_name = ? AND week_day = ?
		ORDER BY start_time
	`, faculty, department, group, day)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule for day: %w", err)
	}
	defer rows.Close()

	var items []ScheduleItem
	for rows.Next() {
		var item ScheduleItem
		err := rows.Scan(
			&item.ID, &item.Faculty, &item.Department, &item.Group, &item.Subject, &item.Teacher,
			&item.StartTime, &item.EndTime, &item.Building, &item.Auditorium, &item.TrainingType, &item.WeekDay, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// SaveUserGroup saves a user's selected group
func (d *DB) SaveUserGroup(userID int64, faculty, department, group string) error {
	query := `
		INSERT OR REPLACE INTO user_groups (user_id, faculty, department, group_name, created_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err := d.conn.Exec(query, userID, faculty, department, group)
	if err != nil {
		return fmt.Errorf("failed to save user group: %w", err)
	}

	return nil
}

// GetUserGroup retrieves a user's selected group
func (d *DB) GetUserGroup(userID int64) (*UserGroup, error) {
	query := `SELECT user_id, faculty, department, group_name, created_at FROM user_groups WHERE user_id = ?`
	row := d.conn.QueryRow(query, userID)

	userGroup := &UserGroup{}
	err := row.Scan(&userGroup.UserID, &userGroup.Faculty, &userGroup.Department, &userGroup.Group, &userGroup.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User group not found
		}
		return nil, fmt.Errorf("failed to get user group: %w", err)
	}

	return userGroup, nil
}

// SaveUserReminder saves a user's reminder settings
func (d *DB) SaveUserReminder(userID int64, isActive bool) error {
	query := `
		INSERT OR REPLACE INTO user_reminders (user_id, is_active, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`

	_, err := d.conn.Exec(query, userID, isActive)
	if err != nil {
		return fmt.Errorf("failed to save user reminder: %w", err)
	}

	return nil
}

// GetUserReminder retrieves a user's reminder settings
func (d *DB) GetUserReminder(userID int64) (*UserReminder, error) {
	query := `SELECT user_id, is_active, last_sent, created_at, updated_at FROM user_reminders WHERE user_id = ?`
	row := d.conn.QueryRow(query, userID)

	userReminder := &UserReminder{}
	var lastSent sql.NullTime
	err := row.Scan(&userReminder.UserID, &userReminder.IsActive, &lastSent, &userReminder.CreatedAt, &userReminder.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User reminder not found
		}
		return nil, fmt.Errorf("failed to get user reminder: %w", err)
	}

	if lastSent.Valid {
		userReminder.LastSent = &lastSent.Time
	}

	return userReminder, nil
}

// UpdateUserReminderLastSent updates the last sent time for a user's reminder
func (d *DB) UpdateUserReminderLastSent(userID int64) error {
	query := `UPDATE user_reminders SET last_sent = CURRENT_TIMESTAMP WHERE user_id = ?`
	_, err := d.conn.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to update user reminder last sent: %w", err)
	}

	return nil
}

// GetUpcomingScheduleItems gets upcoming schedule items for a group
func (d *DB) GetUpcomingScheduleItems(faculty, department, group string, limit int) ([]ScheduleItem, error) {
	// Get current day and time
	now := time.Now()
	currentDay := now.Weekday().String()
	currentTime := now.Format("15:04")

	// Query for upcoming items
	query := `
		SELECT id, faculty, department, group_name, subject, teacher, 
		       start_time, end_time, building, auditorium, training_type, week_day, created_at
		FROM schedule_items 
		WHERE faculty = ? AND department = ? AND group_name = ? 
		AND (
			(week_day = ? AND start_time > ?) OR
			(week_day = ?) OR
			(week_day = ?)
		)
		ORDER BY 
			CASE week_day 
				WHEN ? THEN 1 
				WHEN ? THEN 2 
				WHEN ? THEN 3 
				WHEN ? THEN 4 
				WHEN ? THEN 5 
				WHEN ? THEN 6 
				WHEN ? THEN 7 
			END,
			start_time
		LIMIT ?
	`

	// Calculate next days
	nextDay1 := getNextDay(now.Weekday())
	nextDay2 := getNextDay(nextDay1)

	rows, err := d.conn.Query(query,
		faculty, department, group,
		currentDay, currentTime,
		nextDay1.String(),
		nextDay2.String(),
		currentDay, nextDay1.String(), nextDay2.String(),
		getNextDay(nextDay2).String(),
		getNextDay(getNextDay(nextDay2)).String(),
		getNextDay(getNextDay(getNextDay(nextDay2))).String(),
		getNextDay(getNextDay(getNextDay(getNextDay(nextDay2)))).String(),
		limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get upcoming schedule items: %w", err)
	}
	defer rows.Close()

	var items []ScheduleItem
	for rows.Next() {
		var item ScheduleItem
		err := rows.Scan(
			&item.ID, &item.Faculty, &item.Department, &item.Group, &item.Subject, &item.Teacher,
			&item.StartTime, &item.EndTime, &item.Building, &item.Auditorium, &item.TrainingType, &item.WeekDay, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetTodayScheduleItems gets today's schedule items for a group
func (d *DB) GetTodayScheduleItems(faculty, department, group string) ([]ScheduleItem, error) {
	// Get current day
	currentDay := time.Now().Weekday().String()

	// Query for today's items
	query := `
		SELECT id, faculty, department, group_name, subject, teacher, 
		       start_time, end_time, building, auditorium, training_type, week_day, created_at
		FROM schedule_items 
		WHERE faculty = ? AND department = ? AND group_name = ? AND week_day = ?
		ORDER BY start_time
	`

	rows, err := d.conn.Query(query, faculty, department, group, currentDay)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's schedule items: %w", err)
	}
	defer rows.Close()

	var items []ScheduleItem
	for rows.Next() {
		var item ScheduleItem
		err := rows.Scan(
			&item.ID, &item.Faculty, &item.Department, &item.Group, &item.Subject, &item.Teacher,
			&item.StartTime, &item.EndTime, &item.Building, &item.Auditorium, &item.TrainingType, &item.WeekDay, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// Helper function to get next day
func getNextDay(day time.Weekday) time.Weekday {
	switch day {
	case time.Sunday:
		return time.Monday
	case time.Monday:
		return time.Tuesday
	case time.Tuesday:
		return time.Wednesday
	case time.Wednesday:
		return time.Thursday
	case time.Thursday:
		return time.Friday
	case time.Friday:
		return time.Saturday
	case time.Saturday:
		return time.Sunday
	default:
		return day
	}
}

// GetFacultiesWithID returns a list of faculties with their IDs
func (d *DB) GetFacultiesWithID() ([]Faculty, error) {
	facultyNames, err := d.GetFaculties()
	if err != nil {
		return nil, fmt.Errorf("failed to get faculties: %w", err)
	}

	var faculties []Faculty
	for i, name := range facultyNames {
		faculties = append(faculties, Faculty{
			ID:   i + 1, // Generate ID starting from 1
			Name: name,
		})
	}

	return faculties, nil
}

// GetFacultyNameByID returns faculty name by ID
func (d *DB) GetFacultyNameByID(id int) (string, error) {
	faculties, err := d.GetFacultiesWithID()
	if err != nil {
		return "", fmt.Errorf("failed to get faculties: %w", err)
	}

	for _, faculty := range faculties {
		if faculty.ID == id {
			return faculty.Name, nil
		}
	}

	return "", fmt.Errorf("faculty with ID %d not found", id)
}

// GetFacultyIDByName returns faculty ID by name
func (d *DB) GetFacultyIDByName(name string) (int, error) {
	faculties, err := d.GetFacultiesWithID()
	if err != nil {
		return 0, fmt.Errorf("failed to get faculties: %w", err)
	}

	for _, faculty := range faculties {
		if faculty.Name == name {
			return faculty.ID, nil
		}
	}

	return 0, fmt.Errorf("faculty with name %s not found", name)
}

// GetDepartmentsWithID returns departments for a specific faculty with their IDs
func (d *DB) GetDepartmentsWithID(faculty string) ([]Department, error) {
	// First, let's log what we're searching for
	log.Printf("Searching for departments in faculty: '%s'", faculty)

	rows, err := d.conn.Query("SELECT DISTINCT department FROM schedule_items WHERE faculty = ? ORDER BY department", faculty)
	if err != nil {
		return nil, fmt.Errorf("failed to get departments: %w", err)
	}
	defer rows.Close()

	var departments []Department
	id := 1
	for rows.Next() {
		var departmentName string
		err := rows.Scan(&departmentName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan department: %w", err)
		}
		departments = append(departments, Department{
			ID:   id,
			Name: departmentName,
		})
		id++
	}

	// Log the results
	log.Printf("Found %d departments for faculty: '%s'", len(departments), faculty)

	// If no departments found, let's check if there are any items with similar names (case insensitive)
	if len(departments) == 0 {
		log.Printf("No exact matches found, checking for case-insensitive matches...")
		rows, err := d.conn.Query("SELECT DISTINCT department FROM schedule_items WHERE LOWER(faculty) = LOWER(?) ORDER BY department", faculty)
		if err != nil {
			return nil, fmt.Errorf("failed to get departments (case insensitive): %w", err)
		}
		defer rows.Close()

		id = 1
		for rows.Next() {
			var departmentName string
			err := rows.Scan(&departmentName)
			if err != nil {
				return nil, fmt.Errorf("failed to scan department (case insensitive): %w", err)
			}
			departments = append(departments, Department{
				ID:   id,
				Name: departmentName,
			})
			id++
		}

		log.Printf("Found %d departments with case-insensitive search", len(departments))
	}

	return departments, nil
}

// GetDepartmentNameByID returns department name by ID for a specific faculty
func (d *DB) GetDepartmentNameByID(faculty string, id int) (string, error) {
	departments, err := d.GetDepartmentsWithID(faculty)
	if err != nil {
		return "", fmt.Errorf("failed to get departments: %w", err)
	}

	for _, dept := range departments {
		if dept.ID == id {
			return dept.Name, nil
		}
	}

	return "", fmt.Errorf("department with ID %d not found for faculty %s", id, faculty)
}

// GetDepartmentIDByName returns department ID by name for a specific faculty
func (d *DB) GetDepartmentIDByName(faculty, name string) (int, error) {
	departments, err := d.GetDepartmentsWithID(faculty)
	if err != nil {
		return 0, fmt.Errorf("failed to get departments: %w", err)
	}

	for _, dept := range departments {
		if dept.Name == name {
			return dept.ID, nil
		}
	}

	return 0, fmt.Errorf("department with name %s not found for faculty %s", name, faculty)
}

// GetActiveReminderCount returns the count of users with active reminders
func (d *DB) GetActiveReminderCount() (int, error) {
	var count int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM user_reminders WHERE is_active = 1").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get active reminder count: %w", err)
	}

	return count, nil
}

// CheckRateLimit checks if a user has exceeded their rate limit
func (d *DB) CheckRateLimit(userID int64) (bool, error) {
	// Define rate limit parameters
	maxRequests := 10 // Max requests per minute
	window := time.Minute

	// Get current rate limit info for user
	var requests int
	var resetTime time.Time
	var resetTimeNull sql.NullTime

	err := d.conn.QueryRow("SELECT requests, reset_time FROM rate_limits WHERE user_id = ?", userID).Scan(&requests, &resetTimeNull)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("failed to get rate limit info: %w", err)
	}

	// If no record exists, create one
	if err == sql.ErrNoRows {
		resetTime = time.Now().Add(window)
		_, err = d.conn.Exec("INSERT INTO rate_limits (user_id, requests, reset_time) VALUES (?, 1, ?)", userID, resetTime)
		return false, err
	}

	// Check if reset time has passed
	if resetTimeNull.Valid {
		resetTime = resetTimeNull.Time
	}

	if time.Now().After(resetTime) {
		// Reset the counter
		resetTime = time.Now().Add(window)
		_, err = d.conn.Exec("UPDATE rate_limits SET requests = 1, reset_time = ? WHERE user_id = ?", resetTime, userID)
		return false, err
	}

	// Check if user has exceeded limit
	if requests >= maxRequests {
		return true, nil // User is rate limited
	}

	// Increment request count
	_, err = d.conn.Exec("UPDATE rate_limits SET requests = requests + 1 WHERE user_id = ?", userID)
	return false, err
}

// ClearRateLimit clears a user's rate limit
func (d *DB) ClearRateLimit(userID int64) error {
	_, err := d.conn.Exec("DELETE FROM rate_limits WHERE user_id = ?", userID)
	return err
}
