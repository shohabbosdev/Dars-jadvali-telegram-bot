package main

import (
	"fmt"
	"log"

	"jbnuu-schedule-bot/config"
	"jbnuu-schedule-bot/database"
	"jbnuu-schedule-bot/services"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	db, err := database.NewDB(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Clear cache to force fresh data fetch
	fmt.Println("Clearing cache...")
	err = db.ClearScheduleCache()
	if err != nil {
		log.Printf("Warning: Failed to clear cache: %v", err)
	}

	// Create API client with database
	apiClient := services.NewAPIClient(cfg, db)

	// Fetch schedule data
	fmt.Println("Fetching schedule data...")
	schedule, err := apiClient.GetSchedule()
	if err != nil {
		log.Fatal("Error fetching schedule:", err)
	}

	// Print information about the fetched data
	fmt.Printf("Total items: %d\n", len(schedule.Data.Items))

	if len(schedule.Data.Items) > 0 {
		// Count unique faculties
		facultyMap := make(map[string]bool)
		for _, item := range schedule.Data.Items {
			facultyMap[item.Faculty.Name] = true
		}
		fmt.Printf("Unique faculties: %d\n", len(facultyMap))

		// Print first few faculties
		fmt.Println("First 10 faculties:")
		count := 0
		for faculty := range facultyMap {
			if count >= 10 {
				break
			}
			fmt.Printf("- %s\n", faculty)
			count++
		}
	}
}
