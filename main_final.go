package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"jbnuu-schedule-bot/config"
	"jbnuu-schedule-bot/database"
	"jbnuu-schedule-bot/models"
	"jbnuu-schedule-bot/services"

	_ "github.com/mattn/go-sqlite3"
	tele "gopkg.in/telebot.v3"
)

// Global variables for handlers to reference each other
var (
	bot                   *tele.Bot
	apiClient             *services.APIClient
	db                    *database.DB
	cfg                   *config.Config
	scheduleCache         *models.ScheduleResponse
	botHasAdminRights     = false   // Will be set to true after successful channel check
	lastAdminNotification time.Time // Track last admin notification time
)

// Check if user is a member of the channel
func isUserChannelMember(c tele.Context) (bool, error) {
	// For admin users, skip channel membership check
	if isAdmin(c) {
		return true, nil
	}

	// Log the attempt to check membership
	log.Printf("Checking channel membership for user ID: %d", c.Sender().ID)

	// Try to get chat member status using channel username
	// Try both with and without the @ symbol
	usernames := []string{"@rttm_jbnuu", "rttm_jbnuu"}

	for _, username := range usernames {
		channelChat := &tele.Chat{Username: username}

		// Log the channel chat object
		log.Printf("Trying channel chat object with username '%s': %+v", username, channelChat)

		chatMember, err := bot.ChatMemberOf(channelChat, c.Sender())
		if err == nil {
			// Successfully got chat member status
			log.Printf("Successfully checked membership for user %d with username '%s'. Role: %s", c.Sender().ID, username, chatMember.Role)
			isMember := chatMember.Role == tele.Member ||
				chatMember.Role == tele.Administrator ||
				chatMember.Role == tele.Creator
			return isMember, nil
		}

		// Log the error for this attempt
		log.Printf("Error checking channel membership for user %d with username '%s': %v", c.Sender().ID, username, err)

		// If we get a "chat not found" error, it means the bot doesn't have proper permissions
		if strings.Contains(err.Error(), "chat not found") {
			// Set botHasAdminRights to false since we confirmed it doesn't have permissions
			botHasAdminRights = false

			// Check if we should notify admin (limit notifications to once per hour)
			now := time.Now()
			if now.Sub(lastAdminNotification) > time.Hour {
				// Bot might not have proper permissions, notify admin user
				adminMsg := fmt.Sprintf("Diqqat! Bot kanal a'zolarini tekshirishda muammo yuzaga keldi. " +
					"Iltimos, botni kanalda administrator sifatida to'liq huquqlar bilan qo'shing.")
				bot.Send(&tele.User{ID: cfg.AdminID}, adminMsg)
				lastAdminNotification = now
			}
		}
	}

	// If we get here, all attempts failed
	log.Printf("All attempts to check channel membership failed for user %d", c.Sender().ID)

	// For all errors, assume user is NOT a member to be safe
	// This ensures they must go through the verification process
	return false, nil
}

// Check if user is authorized to use the bot
func isUserAuthorized(c tele.Context) bool {
	// Get user from database
	user, err := db.GetUserByID(c.Sender().ID)
	if err != nil {
		log.Printf("Error checking user authorization: %v", err)
		return false
	}

	// If user doesn't exist or is not a member, they're not authorized
	if user == nil || !user.IsMember {
		return false
	}

	// For admin users, skip channel membership check
	if isAdmin(c) {
		return true
	}

	// If bot doesn't have admin rights, we can't verify channel membership
	// In this case, we'll allow access to existing members to avoid blocking legitimate users
	if !botHasAdminRights {
		log.Printf("Bot doesn't have admin rights, allowing access for user %d", c.Sender().ID)
		return true
	}

	// For regular members, we still need to verify they're still members
	// to handle cases where they might have left the channel
	isMember, err := isUserChannelMember(c)
	if err != nil {
		log.Printf("Error checking channel membership for user %d: %v", c.Sender().ID, err)
		// If there's an error checking membership, be conservative and deny access
		return false
	}

	return isMember
}

// Check if user is admin
func isAdmin(c tele.Context) bool {
	return c.Sender().ID == cfg.AdminID
}

// Save user to database
func saveUserToDatabase(c tele.Context) error {
	user := &database.User{
		ID:        c.Sender().ID,
		FirstName: c.Sender().FirstName,
		LastName:  c.Sender().LastName,
		Username:  c.Sender().Username,
		ChatID:    c.Chat().ID,
		IsMember:  false, // Initially not a member
	}

	return db.SaveUser(user)
}

// refreshCache manually refreshes the schedule cache
func refreshCache() error {
	log.Println("Manually refreshing schedule cache...")
	schedule, err := apiClient.GetSchedule()
	if err != nil {
		log.Printf("Error refreshing schedule cache: %v", err)
		return err
	}

	// Update the global cache
	scheduleCache = schedule
	log.Println("Schedule cache refreshed successfully")
	return nil
}

// showGroupPage displays groups with pagination
func showGroupPage(c tele.Context, facultyID int, faculty, department string, page int) error {
	const groupsPerPage = 10

	// Calculate offset
	offset := page * groupsPerPage

	// Get groups for this faculty and department from database
	groups, err := db.GetGroupsByDepartment(faculty, department, offset, groupsPerPage+1) // +1 to check if there are more
	if err != nil {
		log.Printf("Error getting groups: %v", err)
		return c.Send("Guruhlar ro'yxatini olishda xatolik yuz berdi.")
	}

	// Check if there are more groups
	hasMore := len(groups) > groupsPerPage
	if hasMore {
		// Remove the extra group
		groups = groups[:groupsPerPage]
	}

	// Check if groups exist
	if len(groups) == 0 {
		// Log this issue for debugging
		log.Printf("No groups found for faculty: %s, department: %s", faculty, department)
		return c.Send(fmt.Sprintf("Bu kafedra uchun guruhlar mavjud emas.\nFakultet: %s\nKafedra: %s", faculty, department))
	}

	// Truncate group names if needed
	for i, group := range groups {
		if len(group) > 30 {
			groups[i] = group[:27] + "..."
		}
	}

	// Create buttons for each group (one button per row, left-aligned)
	var buttons [][]tele.InlineButton
	for _, group := range groups {
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "select_group",
				Text:   group,                                                 // Left-aligned text
				Data:   fmt.Sprintf("%d|%d|%s", facultyID, department, group), // Pass all three
			},
		})
	}

	// Add pagination buttons if needed
	var paginationButtons []tele.InlineButton
	if page > 0 {
		paginationButtons = append(paginationButtons, tele.InlineButton{
			Unique: "group_page",
			Text:   "⬅️ Oldingi",
			Data:   fmt.Sprintf("%d|%s|%s|%d", facultyID, faculty, department, page-1),
		})
	}

	if hasMore {
		paginationButtons = append(paginationButtons, tele.InlineButton{
			Unique: "group_page",
			Text:   "Keyingi ➡️",
			Data:   fmt.Sprintf("%d|%s|%s|%d", facultyID, faculty, department, page+1),
		})
	}

	// Add back button
	paginationButtons = append(paginationButtons, tele.InlineButton{
		Unique: "back_to_department",
		Text:   "Kafedralarga qaytish",
		Data:   fmt.Sprintf("%d", facultyID),
	})

	// Add pagination row if needed
	if len(paginationButtons) > 0 {
		buttons = append(buttons, paginationButtons)
	}

	inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
	return c.Send(fmt.Sprintf("Guruh tanlang (Sahifa %d):", page+1), inlineKeys)
}

// viewScheduleForDay displays schedule for a specific day or type
func viewScheduleForDay(c tele.Context, dayType string) error {
	// Check if user is authorized
	if !isUserAuthorized(c) {
		return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
	}

	// Parse data based on dayType
	var selectedFaculty, selectedDepartment, selectedGroup, selectedDay string
	var err error

	switch dayType {
	case "day":
		// For day selection, we have faculty|department|group|day
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 4 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}
		selectedFaculty = parts[0]
		selectedDepartment = parts[1]
		selectedGroup = parts[2]
		selectedDay = parts[3]
	case "full":
		// For full schedule, we have faculty|department|group|full
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 4 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}
		selectedFaculty = parts[0]
		selectedDepartment = parts[1]
		selectedGroup = parts[2]
	default:
		// For today/tomorrow, we have faculty|department|group
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 3 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}
		selectedFaculty = parts[0]
		selectedDepartment = parts[1]
		selectedGroup = parts[2]
	}

	var scheduleItems []database.ScheduleItem

	// Get schedule based on day type
	switch dayType {
	case "day":
		scheduleItems, err = db.GetScheduleByDay(selectedFaculty, selectedDepartment, selectedGroup, selectedDay)
		if err != nil {
			log.Printf("Error getting schedule for day %s: %v", selectedDay, err)
			return c.Send("Kunlik jadvalni olishda xatolik yuz berdi.")
		}
	case "today":
		scheduleItems, err = db.GetTodayScheduleItems(selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error getting today's schedule: %v", err)
			return c.Send("Bugungi jadvalni olishda xatolik yuz berdi.")
		}
	case "tomorrow":
		// Get tomorrow's day
		tomorrow := time.Now().AddDate(0, 0, 1)
		tomorrowDay := tomorrow.Weekday().String()

		scheduleItems, err = db.GetScheduleByDay(selectedFaculty, selectedDepartment, selectedGroup, tomorrowDay)
		if err != nil {
			log.Printf("Error getting tomorrow's schedule: %v", err)
			return c.Send("Ertangi jadvalni olishda xatolik yuz berdi.")
		}
	case "full":
		scheduleItems, err = db.GetScheduleByGroup(selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error getting full schedule: %v", err)
			return c.Send("To'liq jadvalni olishda xatolik yuz berdi.")
		}
	}

	if len(scheduleItems) == 0 {
		dayText := map[string]string{
			"today":    "Bugun uchun",
			"tomorrow": "Ertaga",
			"full":     "Bu guruh uchun",
			"day":      fmt.Sprintf("%s kuni uchun", selectedDay),
		}[dayType]

		return c.Send(fmt.Sprintf("%s jadval mavjud emas.", dayText))
	}

	// Format schedule message
	var message string

	switch dayType {
	case "today":
		message = "*Bugungi dars jadvali:*\n\n"
	case "tomorrow":
		message = "*Ertangi dars jadvali:*\n\n"
	case "full":
		message = "*To'liq dars jadvali:*\n\n"
	case "day":
		dayNames := map[string]string{
			"Monday":    "Dushanba",
			"Tuesday":   "Seshanba",
			"Wednesday": "Chorshanba",
			"Thursday":  "Payshanba",
			"Friday":    "Juma",
			"Saturday":  "Shanba",
			"Sunday":    "Yakshanba",
		}
		message = fmt.Sprintf("*%s dars jadvali:*\n\n", dayNames[selectedDay])
	}

	// Group by day for full schedule
	if dayType == "full" {
		daySchedule := make(map[string][]database.ScheduleItem)
		// Use a map to track unique schedule items and avoid duplicates
		uniqueItems := make(map[string]bool)

		for _, item := range scheduleItems {
			// Create a unique key for this item
			uniqueKey := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s",
				item.WeekDay, item.StartTime, item.EndTime, item.Subject,
				item.Teacher, item.Auditorium, item.Building, item.TrainingType)

			// Skip if this item already exists
			if uniqueItems[uniqueKey] {
				continue
			}

			// Mark this item as seen
			uniqueItems[uniqueKey] = true
			daySchedule[item.WeekDay] = append(daySchedule[item.WeekDay], item)
		}

		// Format each day
		days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
		dayNames := map[string]string{
			"Monday":    "Dushanba",
			"Tuesday":   "Seshanba",
			"Wednesday": "Chorshanba",
			"Thursday":  "Payshanba",
			"Friday":    "Juma",
			"Saturday":  "Shanba",
			"Sunday":    "Yakshanba",
		}

		for _, day := range days {
			items := daySchedule[day]
			if len(items) > 0 {
				message += fmt.Sprintf("*%s:*\n", dayNames[day])
				for _, item := range items {
					message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
					message += fmt.Sprintf("📚 %s\n", item.Subject)
					message += fmt.Sprintf("👨‍🏫 %s\n", item.Teacher)
					message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
					message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
				}
			}
		}
	} else {
		// Format items for specific day/today/tomorrow
		for _, item := range scheduleItems {
			message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
			message += fmt.Sprintf("📚 %s\n", item.Subject)
			message += fmt.Sprintf("👨‍🏫 %s\n", item.Teacher)
			message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
			message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
		}
	}

	// Add back button
	buttons := [][]tele.InlineButton{
		{
			tele.InlineButton{
				Unique: "back_to_day_selection",
				Text:   "Kunlarga qaytish",
				Data:   fmt.Sprintf("%s|%s|%s", selectedFaculty, selectedDepartment, selectedGroup),
			},
		},
	}
	inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}

	return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
}

// showChannelVerificationInterface shows the channel verification interface
func showChannelVerificationInterface(c tele.Context) error {
	channelButton := tele.InlineButton{
		Text: "Kanalga a'zo bo'lish (@rttm_jbnuu)",
		URL:  "https://t.me/rttm_jbnuu",
	}

	verifyMembershipButton := tele.InlineButton{
		Unique: "verify_membership",
		Text:   "Tasdiqlash",
	}

	buttons := [][]tele.InlineButton{
		{channelButton},
		{verifyMembershipButton},
	}

	inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}

	message := "Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak.\n\n" +
		"Iltimos, avval kanalga a'zo bo'ling, keyin \"Tasdiqlash\" tugmasini bosing."

	return c.Send(message, inlineKeys)
}

// showScheduleInterface shows the schedule interface
func showScheduleInterface(c tele.Context) error {
	// Get faculties with IDs from database
	faculties, err := db.GetFacultiesWithID()
	if err != nil {
		log.Printf("Error getting faculties: %v", err)
		return c.Send("Fakultetlar ro'yxatini olishda xatolik yuz berdi.")
	}

	if len(faculties) == 0 {
		return c.Send("Hozircha fakultetlar mavjud emas. Admin /sync buyrug'i orqali ma'lumotlarni yangilashi kerak.")
	}

	// Limit faculties to avoid button data overflow
	if len(faculties) > 30 {
		faculties = faculties[:30]
	}

	// Create buttons for each faculty (one button per row, left-aligned)
	var buttons [][]tele.InlineButton
	for _, faculty := range faculties {
		// Truncate faculty name to avoid button data overflow
		facultyName := faculty.Name
		if len(facultyName) > 30 {
			facultyName = facultyName[:27] + "..."
		}

		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "select_faculty",
				Text:   facultyName,
				Data:   fmt.Sprintf("%d", faculty.ID), // Use ID instead of full name
			},
		})
	}

	inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
	return c.Send("Fakultet tanlang:", inlineKeys)
}

func main() {
	// Load configuration
	var err error
	cfg, err = config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	db, err = database.NewDB(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Create API client with database
	apiClient = services.NewAPIClient(cfg, db)

	// Initialize bot
	pref := tele.Settings{
		Token:  cfg.TelegramToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err = tele.NewBot(pref)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	// Handle /start command
	bot.Handle("/start", func(c tele.Context) error {
		// Save user to database
		err := saveUserToDatabase(c)
		if err != nil {
			log.Printf("Error saving user to database: %v", err)
		}

		// Always show channel verification interface to new users
		return showChannelVerificationInterface(c)
	})

	// Handle verify membership button
	bot.Handle(&tele.InlineButton{Unique: "verify_membership"}, func(c tele.Context) error {
		// Check if user is a member of the channel
		isMember, err := isUserChannelMember(c)
		if err != nil {
			log.Printf("Error checking channel membership: %v", err)
			// Show verification interface again
			return showChannelVerificationInterface(c)
		}

		if isMember {
			// Update user as member in database
			err = db.SetUserMembership(c.Sender().ID, true)
			if err != nil {
				log.Printf("Error updating user membership: %v", err)
			}

			welcomeMsg := "A'zolik tasdiqlandi! Endi botdan to'liq foydalanishingiz mumkin.\n\n" +
				"/schedule - Dars jadvalini olish\n" +
				"/help - Yordam"
			return c.Send(welcomeMsg)
		} else {
			// User is still not a member, show verification interface again with explanation
			return showChannelVerificationInterface(c)
		}
	})

	// Handle /help command
	bot.Handle("/help", func(c tele.Context) error {
		// Check if user is authorized (channel member)
		if !isUserAuthorized(c) {
			return showChannelVerificationInterface(c)
		}

		helpMsg := "/start - Boshlash\n" +
			"/schedule - Dars jadvalini olish (filtrlash imkoniyati bilan)\n" +
			"/reminders - Eslatma sozlamalarini boshqarish\n" +
			"/help - Yordam"

		// Add admin command if user is admin
		if isAdmin(c) {
			helpMsg += "\n/stat - Foydalanuvchilar statistikasi"
			helpMsg += "\n/refresh - Jadval ma'lumotlarini yangilash (faqat admin)"
			helpMsg += "\n/sync - Ma'lumotlarni API dan sinxronlash (faqat admin)"
			helpMsg += "\n/checkchannel - Kanal ruxsatlarini tekshirish (faqat admin)"
			helpMsg += "\n/dbinfo - Database ma'lumotlarini ko'rish (faqat admin)"
		}

		return c.Send(helpMsg)
	})

	// Handle /stat command (admin only)
	bot.Handle("/stat", func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Get user statistics
		stats, err := db.GetUserStats()
		if err != nil {
			log.Printf("Error getting user stats: %v", err)
			return c.Send("Statistikani olishda xatolik yuz berdi.")
		}

		// Get recent users
		recentUsers, err := db.GetRecentUsers(5)
		if err != nil {
			log.Printf("Error getting recent users: %v", err)
			return c.Send("Statistikani olishda xatolik yuz berdi.")
		}

		// Get reminder statistics
		activeReminders, err := db.GetActiveReminderCount()
		if err != nil {
			log.Printf("Error getting reminder stats: %v", err)
			// Continue anyway
		}

		// Format statistics message
		message := fmt.Sprintf("*Foydalanuvchilar statistikasi:*\n\n")
		message += fmt.Sprintf("Umumiy foydalanuvchilar: %d\n", stats.TotalUsers)
		message += fmt.Sprintf("A'zo foydalanuvchilar: %d\n", stats.MemberUsers)
		message += fmt.Sprintf("A'zo bo'lmagan foydalanuvchilar: %d\n", stats.NonMemberUsers)
		message += fmt.Sprintf("Eslatma yoqgan foydalanuvchilar: %d\n\n", activeReminders)
		message += fmt.Sprintf("Oxirgi 5 ta foydalanuvchi:\n")

		if len(recentUsers) == 0 {
			message += "Hozircha foydalanuvchi yo'q."
		} else {
			for i, user := range recentUsers {
				name := user.FirstName
				if user.LastName != "" {
					name += " " + user.LastName
				}
				if user.Username != "" {
					name += " (@" + user.Username + ")"
				}
				message += fmt.Sprintf("%d. %s - %s\n", i+1, name, user.CreatedAt)
			}
		}

		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown})
	})

	// Handle /refresh command (admin only)
	bot.Handle("/refresh", func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Refresh the cache
		err := refreshCache()
		if err != nil {
			log.Printf("Error refreshing cache: %v", err)
			return c.Send("Keshni yangilashda xatolik yuz berdi.")
		}

		return c.Send("Jadval ma'lumotlari muvaffaqiyatli yangilandi!")
	})

	// Handle /sync command (admin only)
	bot.Handle("/sync", func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Send initial message
		msg, err := c.Bot().Send(c.Chat(), "Ma'lumotlar sinxronlanmoqda... Bu bir necha daqiqa vaqt olishi mumkin.")
		if err != nil {
			log.Printf("Error sending sync message: %v", err)
			return nil
		}

		// Clear existing cache
		err = db.ClearScheduleCache()
		if err != nil {
			log.Printf("Error clearing cache: %v", err)
			// Continue anyway
		}

		// Fetch schedule data from API
		schedule, err := apiClient.GetSchedule()
		if err != nil {
			log.Printf("Error fetching schedule: %v", err)
			c.Bot().Edit(msg, "Ma'lumotlarni sinxronlashda xatolik yuz berdi.")
			return nil
		}

		// Update the global cache
		scheduleCache = schedule

		// Get faculties from database
		faculties, err := db.GetFaculties()
		if err != nil {
			log.Printf("Error getting faculties: %v", err)
			c.Bot().Edit(msg, "Ma'lumotlar sinxronlandi, lekin fakultetlar ro'yxatini olishda xatolik yuz berdi.")
			return nil
		}

		// Send success message
		successMsg := fmt.Sprintf("Ma'lumotlar muvaffaqiyatli sinxronlandi!\n\n"+
			"Jami elementlar: %d\n"+
			"Fakultetlar soni: %d",
			len(schedule.Data.Items),
			len(faculties))

		c.Bot().Edit(msg, successMsg)
		return nil
	})

	// Handle /reminders command
	bot.Handle("/reminders", func(c tele.Context) error {
		// Check if user is authorized (channel member)
		if !isUserAuthorized(c) {
			return showChannelVerificationInterface(c)
		}

		// Get user's reminder settings
		reminder, err := db.GetUserReminder(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user reminder: %v", err)
			return c.Send("Eslatma sozlamalarini olishda xatolik yuz berdi.")
		}

		status := "o'chirilgan"
		if reminder != nil && reminder.IsActive {
			status = "yoqilgan"
		}

		// Create buttons for reminder settings
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "toggle_reminder",
					Text:   fmt.Sprintf("Eslatmalarni %s", map[bool]string{true: "o'chirish", false: "yoqish"}[reminder != nil && reminder.IsActive]),
					Data:   map[bool]string{true: "disable", false: "enable"}[reminder != nil && reminder.IsActive],
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}

		return c.Send(fmt.Sprintf("Eslatmalar hozirgi holatda: %s", status), inlineKeys)
	})

	// Handle /schedule command
	bot.Handle("/schedule", func(c tele.Context) error {
		// Check if user is authorized (channel member)
		if !isUserAuthorized(c) {
			return showChannelVerificationInterface(c)
		}

		return showScheduleInterface(c)
	})

	// Handle select faculty button
	bot.Handle(&tele.InlineButton{Unique: "select_faculty"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID from data
		facultyID, err := strconv.Atoi(c.Data())
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get faculty name by ID
		selectedFaculty, err := db.GetFacultyNameByID(facultyID)
		if err != nil {
			log.Printf("Error getting faculty name: %v", err)
			return c.Send("Fakultet nomini olishda xatolik yuz berdi.")
		}

		// Get departments for this faculty from database
		departments, err := db.GetDepartmentsWithID(selectedFaculty)
		if err != nil {
			log.Printf("Error getting departments: %v", err)
			return c.Send("Kafedralar ro'yxatini olishda xatolik yuz berdi.")
		}

		// Check if departments exist
		if len(departments) == 0 {
			return c.Send("Bu fakultet uchun kafedralar mavjud emas.")
		}

		// Limit departments to avoid button data overflow
		if len(departments) > 50 {
			departments = departments[:50]
		}

		// Create buttons for each department (one button per row, left-aligned)
		var buttons [][]tele.InlineButton
		for _, dept := range departments {
			// Truncate department name only for display, not for data
			displayName := dept.Name
			if len(dept.Name) > 30 {
				displayName = dept.Name[:27] + "..."
			}

			buttons = append(buttons, []tele.InlineButton{
				{
					Unique: "select_department",
					Text:   displayName,
					Data:   fmt.Sprintf("%d|%d", facultyID, dept.ID), // Pass faculty ID and department ID
				},
			})
		}

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_schedule",
				Text:   "Fakultetlarga qaytish",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Kafedra tanlang:", inlineKeys)
	})

	// Handle select department button
	bot.Handle(&tele.InlineButton{Unique: "select_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID and department ID from data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 2 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		facultyID, err := strconv.Atoi(parts[0])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get faculty name by ID
		selectedFaculty, err := db.GetFacultyNameByID(facultyID)
		if err != nil {
			log.Printf("Error getting faculty name: %v", err)
			return c.Send("Fakultet nomini olishda xatolik yuz berdi.")
		}

		departmentID, err := strconv.Atoi(parts[1])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get department name by ID
		selectedDepartment, err := db.GetDepartmentNameByID(selectedFaculty, departmentID)
		if err != nil {
			log.Printf("Error getting department name: %v", err)
			return c.Send("Kafedra nomini olishda xatolik yuz berdi.")
		}

		// Show first page of groups (10 per page)
		return showGroupPage(c, facultyID, selectedFaculty, selectedDepartment, 0)
	})

	// Handle select group button
	bot.Handle(&tele.InlineButton{Unique: "select_group"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID, department ID, and group from data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 3 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		facultyID, err := strconv.Atoi(parts[0])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get faculty name by ID
		selectedFaculty, err := db.GetFacultyNameByID(facultyID)
		if err != nil {
			log.Printf("Error getting faculty name: %v", err)
			return c.Send("Fakultet nomini olishda xatolik yuz berdi.")
		}

		departmentID, err := strconv.Atoi(parts[1])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get department name by ID
		selectedDepartment, err := db.GetDepartmentNameByID(selectedFaculty, departmentID)
		if err != nil {
			log.Printf("Error getting department name: %v", err)
			return c.Send("Kafedra nomini olishda xatolik yuz berdi.")
		}

		selectedGroup := parts[2]

		// Save user's selected group
		err = db.SaveUserGroup(c.Sender().ID, selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error saving user group: %v", err)
			// Continue anyway
		}

		// Get schedule for this group from database to determine which days have classes
		scheduleItems, err := db.GetScheduleByGroup(selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error getting schedule: %v", err)
			return c.Send("Jadvalni olishda xatolik yuz berdi.")
		}

		if len(scheduleItems) == 0 {
			return c.Send("Bu guruh uchun jadval mavjud emas.")
		}

		// Group schedule items by day to determine which days have classes
		daySchedule := make(map[string][]database.ScheduleItem)
		// Use a map to track unique schedule items and avoid duplicates
		uniqueItems := make(map[string]bool)

		for _, item := range scheduleItems {
			// Create a unique key for this item
			uniqueKey := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s",
				item.WeekDay, item.StartTime, item.EndTime, item.Subject,
				item.Teacher, item.Auditorium, item.Building, item.TrainingType)

			// Skip if this item already exists
			if uniqueItems[uniqueKey] {
				continue
			}

			// Mark this item as seen
			uniqueItems[uniqueKey] = true
			daySchedule[item.WeekDay] = append(daySchedule[item.WeekDay], item)
		}

		// Create inline buttons for days that have classes
		days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
		dayNames := map[string]string{
			"Monday":    "Dushanba",
			"Tuesday":   "Seshanba",
			"Wednesday": "Chorshanba",
			"Thursday":  "Payshanba",
			"Friday":    "Juma",
			"Saturday":  "Shanba",
			"Sunday":    "Yakshanba",
		}

		var buttons [][]tele.InlineButton
		// Create buttons only for days that have schedule items
		for _, day := range days {
			if len(daySchedule[day]) > 0 {
				buttons = append(buttons, []tele.InlineButton{
					{
						Unique: "view_day_schedule",
						Text:   dayNames[day],
						Data:   fmt.Sprintf("%s|%s|%s|%s", selectedFaculty, selectedDepartment, selectedGroup, day),
					},
				})
			}
		}

		// Add "Full schedule" button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "view_full_schedule",
				Text:   "To'liq jadval",
				Data:   fmt.Sprintf("%s|%s|%s|full", selectedFaculty, selectedDepartment, selectedGroup),
			},
		})

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_group",
				Text:   "Guruhlarga qaytish",
				Data:   fmt.Sprintf("%d|%d", facultyID, departmentID),
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Qaysi kun dars jadvalini ko'rmoqchisiz?", inlineKeys)
	})

	// Handle group pagination button
	bot.Handle(&tele.InlineButton{Unique: "group_page"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 4 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		facultyID, err := strconv.Atoi(parts[0])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		faculty := parts[1]
		department := parts[2]
		page, err := strconv.Atoi(parts[3])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		return showGroupPage(c, facultyID, faculty, department, page)
	})

	// Handle view today schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_today_schedule"}, func(c tele.Context) error {
		return viewScheduleForDay(c, "today")
	})

	// Handle view tomorrow schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_tomorrow_schedule"}, func(c tele.Context) error {
		return viewScheduleForDay(c, "tomorrow")
	})

	// Handle view full schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_full_schedule"}, func(c tele.Context) error {
		return viewScheduleForDay(c, "full")
	})

	// Handle view day schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_day_schedule"}, func(c tele.Context) error {
		return viewScheduleForDay(c, "day")
	})

	// Handle add reminder button
	bot.Handle(&tele.InlineButton{Unique: "add_reminder"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Enable reminders for this user
		err := db.SaveUserReminder(c.Sender().ID, true)
		if err != nil {
			log.Printf("Error saving user reminder: %v", err)
			return c.Send("Eslatma sozlamasini saqlashda xatolik yuz berdi.")
		}

		return c.Send("Eslatmalar muvaffaqiyatli yoqildi! Endi sizga dars vaqtlari haqida avtomatik xabarlar yuboriladi.\n\nEslatmalarni o'chirish uchun /reminders buyrug'ini bosing.")
	})

	// Handle toggle reminder button
	bot.Handle(&tele.InlineButton{Unique: "toggle_reminder"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		action := c.Data()
		isActive := action == "enable"

		// Update reminder settings
		err := db.SaveUserReminder(c.Sender().ID, isActive)
		if err != nil {
			log.Printf("Error updating user reminder: %v", err)
			return c.Send("Eslatma sozlamasini yangilashda xatolik yuz berdi.")
		}

		status := map[bool]string{true: "yoqildi", false: "o'chirildi"}[isActive]
		return c.Send(fmt.Sprintf("Eslatmalar muvaffaqiyatli %s!", status))
	})

	// Handle back buttons
	bot.Handle(&tele.InlineButton{Unique: "back_to_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_faculty"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID from data
		facultyID, err := strconv.Atoi(c.Data())
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get faculty name by ID
		selectedFaculty, err := db.GetFacultyNameByID(facultyID)
		if err != nil {
			log.Printf("Error getting faculty name: %v", err)
			return c.Send("Fakultet nomini olishda xatolik yuz berdi.")
		}

		// Get departments for this faculty from database
		departments, err := db.GetDepartmentsWithID(selectedFaculty)
		if err != nil {
			log.Printf("Error getting departments: %v", err)
			return c.Send("Kafedralar ro'yxatini olishda xatolik yuz berdi.")
		}

		// Check if departments exist
		if len(departments) == 0 {
			return c.Send("Bu fakultet uchun kafedralar mavjud emas.")
		}

		// Limit departments to avoid button data overflow
		if len(departments) > 50 {
			departments = departments[:50]
		}

		// Create buttons for each department (one button per row, left-aligned)
		var buttons [][]tele.InlineButton
		for _, dept :=