package models

// Subject represents a subject in the schedule
type Subject struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// Semester represents a semester
type Semester struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// EducationYear represents an education year
type EducationYear struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Current bool   `json:"current"`
}

// EducationLang represents an education language
type EducationLang struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Group represents a student group
type Group struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	EducationLang EducationLang `json:"educationLang"`
}

// StructureType represents a structure type
type StructureType struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// LocalityType represents a locality type
type LocalityType struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Faculty represents a faculty
type Faculty struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	Code          string        `json:"code"`
	StructureType StructureType `json:"structureType"`
	LocalityType  LocalityType  `json:"localityType"`
	Parent        interface{}   `json:"parent"`
	Active        bool          `json:"active"`
}

// Department represents a department
type Department struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	Code          string        `json:"code"`
	StructureType StructureType `json:"structureType"`
	LocalityType  LocalityType  `json:"localityType"`
	Parent        int           `json:"parent"`
	Active        bool          `json:"active"`
}

// AuditoriumType represents an auditorium type
type AuditoriumType struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Building represents a building
type Building struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Auditorium represents an auditorium
type Auditorium struct {
	Code           int            `json:"code"`
	Name           string         `json:"name"`
	AuditoriumType AuditoriumType `json:"auditoriumType"`
	Building       Building       `json:"building"`
	Volume         int            `json:"volume"`
}

// TrainingType represents a training type
type TrainingType struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// LessonPair represents a lesson pair
type LessonPair struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	EducationYear string `json:"_education_year"`
}

// Employee represents an employee
type Employee struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ScheduleItem represents a single schedule item
type ScheduleItem struct {
	ID            int           `json:"id"`
	Subject       Subject       `json:"subject"`
	Semester      Semester      `json:"semester"`
	EducationYear EducationYear `json:"educationYear"`
	Group         Group         `json:"group"`
	Faculty       Faculty       `json:"faculty"`
	Department    Department    `json:"department"`
	Auditorium    Auditorium    `json:"auditorium"`
	TrainingType  TrainingType  `json:"trainingType"`
	LessonPair    LessonPair    `json:"lessonPair"`
	Employee      Employee      `json:"employee"`
	WeekStartTime int64         `json:"weekStartTime"`
	WeekEndTime   int64         `json:"weekEndTime"`
	LessonDate    int64         `json:"lesson_date"`
	Week          int           `json:"_week"`
}

// Pagination represents pagination information
type Pagination struct {
	TotalCount int `json:"totalCount"`
	PageSize   int `json:"pageSize"`
	PageCount  int `json:"pageCount"`
	Page       int `json:"page"`
}

// ScheduleResponse represents the API response
type ScheduleResponse struct {
	Success bool         `json:"success"`
	Error   interface{}  `json:"error"`
	Data    ScheduleData `json:"data"`
	Code    int          `json:"code"`
}

// ScheduleData represents the data part of the schedule response
type ScheduleData struct {
	Items      []ScheduleItem `json:"items"`
	Pagination Pagination     `json:"pagination"`
}
