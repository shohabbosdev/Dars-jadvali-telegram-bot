package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"jbnuu-schedule-bot/config"
	"jbnuu-schedule-bot/database"
	"jbnuu-schedule-bot/models"
)

type APIClient struct {
	config *config.Config
	client *http.Client
	db     *database.DB
}

func NewAPIClient(config *config.Config, db *database.DB) *APIClient {
	return &APIClient{
		config: config,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		db: db,
	}
}

// GetSchedule returns schedule data either from cache or by fetching from API
func (a *APIClient) GetSchedule() (*models.ScheduleResponse, error) {
	// Check if cache exists and is not expired
	isExpired, err := a.db.IsScheduleCacheExpired()
	if err != nil {
		// If there's an error checking cache, log it and continue to fetch from API
		fmt.Printf("Error checking cache expiration: %v\n", err)
	}

	// If cache doesn't exist or is expired, fetch from API
	if isExpired {
		fmt.Println("Cache is expired or doesn't exist, fetching from API...")
		return a.fetchAndCacheSchedule()
	}

	// Try to get from cache
	schedule, err := a.db.GetScheduleCache()
	if err != nil {
		// If there's an error getting from cache, log it and fetch from API
		fmt.Printf("Error getting schedule from cache: %v\n", err)
		return a.fetchAndCacheSchedule()
	}

	// If cache is empty, fetch from API
	if schedule == nil {
		fmt.Println("No cache found, fetching from API...")
		return a.fetchAndCacheSchedule()
	}

	fmt.Println("Returning schedule from cache")
	return schedule, nil
}

// fetchAndCacheSchedule fetches schedule data from API and saves it to cache
func (a *APIClient) fetchAndCacheSchedule() (*models.ScheduleResponse, error) {
	// First, get the first page to determine total page count
	firstPage, err := a.getSchedulePage(1)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch first page: %w", err)
	}

	fmt.Printf("Total pages: %d\n", firstPage.Data.Pagination.PageCount)

	// If there's only one page, return it directly
	if firstPage.Data.Pagination.PageCount <= 1 {
		err = a.db.SaveScheduleCache(firstPage)
		if err != nil {
			fmt.Printf("Error saving schedule to cache: %v\n", err)
		}

		// Also save to schedule_items table
		err = a.db.SaveScheduleItems(firstPage.Data.Items)
		if err != nil {
			fmt.Printf("Error saving schedule items to database: %v\n", err)
		}

		// Remove duplicates
		err = a.db.RemoveDuplicateScheduleItems()
		if err != nil {
			fmt.Printf("Error removing duplicate schedule items: %v\n", err)
		}

		return firstPage, nil
	}

	// For multiple pages, fetch them sequentially (not concurrently)
	var allItems []models.ScheduleItem

	// Fetch pages sequentially
	for page := 1; page <= firstPage.Data.Pagination.PageCount; page++ {
		schedule, err := a.getSchedulePage(page)
		if err != nil {
			fmt.Printf("Error fetching page %d: %v\n", page, err)
			continue
		}

		allItems = append(allItems, schedule.Data.Items...)
		fmt.Printf("Fetched page %d/%d with %d items (total: %d)\n",
			page, firstPage.Data.Pagination.PageCount, len(schedule.Data.Items), len(allItems))
	}

	// Create a response with all items
	response := &models.ScheduleResponse{
		Success: true,
		Error:   nil,
		Data: models.ScheduleData{
			Items: allItems,
			Pagination: models.Pagination{
				TotalCount: len(allItems),
				PageSize:   firstPage.Data.Pagination.PageSize,
				PageCount:  1, // We're combining all pages into one
				Page:       1,
			},
		},
		Code: 200,
	}

	// Save to cache
	err = a.db.SaveScheduleCache(response)
	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Error saving schedule to cache: %v\n", err)
	}

	// Also save to schedule_items table
	err = a.db.SaveScheduleItems(allItems)
	if err != nil {
		fmt.Printf("Error saving schedule items to database: %v\n", err)
	}

	// Remove duplicates
	err = a.db.RemoveDuplicateScheduleItems()
	if err != nil {
		fmt.Printf("Error removing duplicate schedule items: %v\n", err)
	}

	return response, nil
}

// pageResult represents the result of fetching a page
type pageResult struct {
	page     int
	schedule *models.ScheduleResponse
	err      error
}

func (a *APIClient) getSchedulePage(page int) (*models.ScheduleResponse, error) {
	// Parse the base URL
	baseURL, err := url.Parse(a.config.APIBaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	// Add page parameter
	query := baseURL.Query()
	query.Set("page", fmt.Sprintf("%d", page))
	baseURL.RawQuery = query.Encode()

	req, err := http.NewRequest("GET", baseURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.config.APIToken)

	// Make the request
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var scheduleResp models.ScheduleResponse
	if err := json.Unmarshal(body, &scheduleResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &scheduleResp, nil
}

func (a *APIClient) FormatScheduleMessage(schedule *models.ScheduleResponse) string {
	if !schedule.Success || len(schedule.Data.Items) == 0 {
		return "No schedule data available."
	}

	message := "*Schedule List:*\n\n"

	// Limit to first 10 items to avoid message size limits
	limit := len(schedule.Data.Items)
	if limit > 10 {
		limit = 10
	}

	for i := 0; i < limit; i++ {
		item := schedule.Data.Items[i]
		message += fmt.Sprintf("*Subject:* %s (%s)\n", item.Subject.Name, item.Subject.Code)
		message += fmt.Sprintf("*Group:* %s\n", item.Group.Name)
		message += fmt.Sprintf("*Teacher:* %s\n", item.Employee.Name)
		message += fmt.Sprintf("*Time:* %s - %s (%s)\n", item.LessonPair.StartTime, item.LessonPair.EndTime, item.LessonPair.Name)
		message += fmt.Sprintf("*Location:* %s (%s)\n", item.Auditorium.Name, item.Auditorium.Building.Name)
		message += fmt.Sprintf("*Type:* %s\n", item.TrainingType.Name)
		message += "\n"
	}

	if len(schedule.Data.Items) > 10 {
		message += fmt.Sprintf("... and %d more items\n", len(schedule.Data.Items)-10)
	}

	return message
}

// FormatScheduleMessageUzbek formats the schedule message in Uzbek
func (a *APIClient) FormatScheduleMessageUzbek(schedule *models.ScheduleResponse) string {
	if !schedule.Success || len(schedule.Data.Items) == 0 {
		return "Jadval ma'lumotlari mavjud emas."
	}

	message := "*Dars Jadvali:*\n\n"

	// Limit to first 10 items to avoid message size limits
	limit := len(schedule.Data.Items)
	if limit > 10 {
		limit = 10
	}

	for i := 0; i < limit; i++ {
		item := schedule.Data.Items[i]
		message += fmt.Sprintf("*Fan:* %s (%s)\n", item.Subject.Name, item.Subject.Code)
		message += fmt.Sprintf("*Guruh:* %s\n", item.Group.Name)
		message += fmt.Sprintf("*O'qituvchi:* %s\n", item.Employee.Name)
		message += fmt.Sprintf("*Vaqt:* %s - %s (%s)\n", item.LessonPair.StartTime, item.LessonPair.EndTime, item.LessonPair.Name)
		message += fmt.Sprintf("*Joy:* %s (%s)\n", item.Auditorium.Name, item.Auditorium.Building.Name)
		message += fmt.Sprintf("*Tur:* %s\n", item.TrainingType.Name)
		message += "\n"
	}

	if len(schedule.Data.Items) > 10 {
		message += fmt.Sprintf("... va yana %d ta\n", len(schedule.Data.Items)-10)
	}

	return message
}

// GetUniqueFaculties returns a list of unique faculty names
func (a *APIClient) GetUniqueFaculties(schedule *models.ScheduleResponse) []string {
	facultyMap := make(map[string]bool)
	var faculties []string

	for _, item := range schedule.Data.Items {
		if !facultyMap[item.Faculty.Name] {
			facultyMap[item.Faculty.Name] = true
			faculties = append(faculties, item.Faculty.Name)
		}
	}

	return faculties
}

// GetDepartmentsByFaculty returns departments for a specific faculty
func (a *APIClient) GetDepartmentsByFaculty(schedule *models.ScheduleResponse, facultyName string) []string {
	departmentMap := make(map[string]bool)
	var departments []string

	for _, item := range schedule.Data.Items {
		if item.Faculty.Name == facultyName {
			if !departmentMap[item.Department.Name] {
				departmentMap[item.Department.Name] = true
				departments = append(departments, item.Department.Name)
			}
		}
	}

	return departments
}

// GetGroupsByDepartment returns groups for a specific department
func (a *APIClient) GetGroupsByDepartment(schedule *models.ScheduleResponse, facultyName, departmentName string) []string {
	groupMap := make(map[string]bool)
	var groups []string

	for _, item := range schedule.Data.Items {
		if item.Faculty.Name == facultyName && item.Department.Name == departmentName {
			if !groupMap[item.Group.Name] {
				groupMap[item.Group.Name] = true
				groups = append(groups, item.Group.Name)
			}
		}
	}

	return groups
}

// FilterByGroup returns a new ScheduleResponse with items filtered by group name
func (a *APIClient) FilterByGroup(schedule *models.ScheduleResponse, groupName string) *models.ScheduleResponse {
	var filteredItems []models.ScheduleItem

	for _, item := range schedule.Data.Items {
		if item.Group.Name == groupName {
			filteredItems = append(filteredItems, item)
		}
	}

	// Create a new response with filtered items
	filteredResponse := &models.ScheduleResponse{
		Success: schedule.Success,
		Error:   schedule.Error,
		Data: models.ScheduleData{
			Items:      filteredItems,
			Pagination: schedule.Data.Pagination,
		},
		Code: schedule.Code,
	}

	// Update pagination info
	filteredResponse.Data.Pagination.TotalCount = len(filteredItems)
	filteredResponse.Data.Pagination.PageCount = (len(filteredItems) + filteredResponse.Data.Pagination.PageSize - 1) / filteredResponse.Data.Pagination.PageSize

	return filteredResponse
}

// FilterByFacultyDepartmentGroup returns a new ScheduleResponse with items filtered by faculty, department, and group
func (a *APIClient) FilterByFacultyDepartmentGroup(schedule *models.ScheduleResponse, facultyName, departmentName, groupName string) *models.ScheduleResponse {
	var filteredItems []models.ScheduleItem

	for _, item := range schedule.Data.Items {
		if item.Faculty.Name == facultyName && item.Department.Name == departmentName && item.Group.Name == groupName {
			filteredItems = append(filteredItems, item)
		}
	}

	// Create a new response with filtered items
	filteredResponse := &models.ScheduleResponse{
		Success: schedule.Success,
		Error:   schedule.Error,
		Data: models.ScheduleData{
			Items:      filteredItems,
			Pagination: schedule.Data.Pagination,
		},
		Code: schedule.Code,
	}

	// Update pagination info
	filteredResponse.Data.Pagination.TotalCount = len(filteredItems)
	filteredResponse.Data.Pagination.PageCount = (len(filteredItems) + filteredResponse.Data.Pagination.PageSize - 1) / filteredResponse.Data.Pagination.PageSize

	return filteredResponse
}

// GetUniqueLessonPairs returns unique lesson pairs (time slots)
func (a *APIClient) GetUniqueLessonPairs(schedule *models.ScheduleResponse) []string {
	pairMap := make(map[string]bool)
	var pairs []string

	for _, item := range schedule.Data.Items {
		pairInfo := fmt.Sprintf("%s - %s (%s)", item.LessonPair.StartTime, item.LessonPair.EndTime, item.LessonPair.Name)
		if !pairMap[pairInfo] {
			pairMap[pairInfo] = true
			pairs = append(pairs, pairInfo)
		}
	}

	return pairs
}

// FilterByLessonPair returns a new ScheduleResponse with items filtered by lesson pair
func (a *APIClient) FilterByLessonPair(schedule *models.ScheduleResponse, startTime, endTime, pairName string) *models.ScheduleResponse {
	var filteredItems []models.ScheduleItem

	for _, item := range schedule.Data.Items {
		if item.LessonPair.StartTime == startTime && item.LessonPair.EndTime == endTime && item.LessonPair.Name == pairName {
			filteredItems = append(filteredItems, item)
		}
	}

	// Create a new response with filtered items
	filteredResponse := &models.ScheduleResponse{
		Success: schedule.Success,
		Error:   schedule.Error,
		Data: models.ScheduleData{
			Items:      filteredItems,
			Pagination: schedule.Data.Pagination,
		},
		Code: schedule.Code,
	}

	// Update pagination info
	filteredResponse.Data.Pagination.TotalCount = len(filteredItems)
	filteredResponse.Data.Pagination.PageCount = (len(filteredItems) + filteredResponse.Data.Pagination.PageSize - 1) / filteredResponse.Data.Pagination.PageSize

	return filteredResponse
}
