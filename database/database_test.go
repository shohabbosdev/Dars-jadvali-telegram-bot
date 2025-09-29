package database

import (
	"os"
	"testing"

	"jbnuu-schedule-bot/models"
)

func TestScheduleCache(t *testing.T) {
	// Create a temporary database for testing
	dbPath := "./test.db"
	defer os.Remove(dbPath)

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Test checking cache expiration when no cache exists
	isExpired, err := db.IsScheduleCacheExpired()
	if err != nil {
		t.Errorf("Error checking cache expiration: %v", err)
	}
	if !isExpired {
		t.Error("Cache should be expired when no cache exists")
	}

	// Create test schedule data with all required fields
	testSchedule := &models.ScheduleResponse{
		Success: true,
		Data: models.ScheduleData{
			Items: []models.ScheduleItem{
				{
					ID: 1,
					Faculty: models.Faculty{
						ID:   1,
						Name: "Test Faculty",
						Code: "TF",
						StructureType: models.StructureType{
							Code: "ST",
							Name: "Structure Type",
						},
						LocalityType: models.LocalityType{
							Code: "LT",
							Name: "Locality Type",
						},
						Parent: nil,
						Active: true,
					},
					Department: models.Department{
						ID:   1,
						Name: "Test Department",
						Code: "TD",
						StructureType: models.StructureType{
							Code: "ST",
							Name: "Structure Type",
						},
						LocalityType: models.LocalityType{
							Code: "LT",
							Name: "Locality Type",
						},
						Parent: 0,
						Active: true,
					},
					Group: models.Group{
						ID:   1,
						Name: "Test Group",
						EducationLang: models.EducationLang{
							Code: "EL",
							Name: "Education Language",
						},
					},
					Subject: models.Subject{
						ID:   1,
						Name: "Test Subject",
						Code: "TS101",
					},
					Semester: models.Semester{
						ID:   1,
						Code: "S1",
						Name: "Semester 1",
					},
					EducationYear: models.EducationYear{
						Code:    "EY",
						Name:    "Education Year",
						Current: true,
					},
					Auditorium: models.Auditorium{
						Code: 1,
						Name: "Test Auditorium",
						AuditoriumType: models.AuditoriumType{
							Code: "AT",
							Name: "Auditorium Type",
						},
						Building: models.Building{
							ID:   1,
							Name: "Test Building",
						},
						Volume: 100,
					},
					TrainingType: models.TrainingType{
						Code: "TT",
						Name: "Training Type",
					},
					LessonPair: models.LessonPair{
						Code:          "LP",
						Name:          "Lesson Pair",
						StartTime:     "09:00",
						EndTime:       "10:30",
						EducationYear: "EY",
					},
					Employee: models.Employee{
						ID:   1,
						Name: "Test Employee",
					},
					WeekStartTime: 1234567890,
					WeekEndTime:   1234567890,
					LessonDate:    1234567890,
					Week:          1,
				},
			},
		},
		Code: 200,
	}

	// Test saving schedule cache
	err = db.SaveScheduleCache(testSchedule)
	if err != nil {
		t.Errorf("Failed to save schedule cache: %v", err)
	}

	// Test retrieving schedule cache
	retrievedSchedule, err := db.GetScheduleCache()
	if err != nil {
		t.Errorf("Failed to get schedule cache: %v", err)
	}
	if retrievedSchedule == nil {
		t.Error("Retrieved schedule should not be nil")
	}
	if !retrievedSchedule.Success {
		t.Error("Retrieved schedule should be successful")
	}
	if len(retrievedSchedule.Data.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(retrievedSchedule.Data.Items))
	}

	// Test checking cache expiration when cache exists
	isExpired, err = db.IsScheduleCacheExpired()
	if err != nil {
		t.Errorf("Error checking cache expiration: %v", err)
	}
	if isExpired {
		t.Error("Cache should not be expired when recently created")
	}
}
