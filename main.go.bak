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

// sendDailyReminders sends daily schedule reminders to users
func sendDailyReminders() {
	for {
		// Wait until 7:00 AM
		now := time.Now()
		nextRun := time.Date(now.Year(), now.Month(), now.Day(), 7, 0, 0, 0, now.Location())

		// If it's already past 7:00 AM, schedule for tomorrow
		if now.After(nextRun) {
			nextRun = nextRun.Add(24 * time.Hour)
		}

		// Sleep until next run
		time.Sleep(nextRun.Sub(now))

		// Send reminders to all users with active reminders
		users, err := db.GetAllUsers()
		if err != nil {
			log.Printf("Error getting users for reminders: %v", err)
			continue
		}

		for _, user := range users {
			// Check if user has active reminders
			reminder, err := db.GetUserReminder(user.ID)
			if err != nil {
				log.Printf("Error getting user reminder for %d: %v", user.ID, err)
				continue
			}

			if reminder == nil || !reminder.IsActive {
				continue
			}

			// Get user's selected group
			userGroup, err := db.GetUserGroup(user.ID)
			if err != nil {
				log.Printf("Error getting user group for %d: %v", user.ID, err)
				continue
			}

			if userGroup == nil {
				continue
			}

			// Get today's schedule
			scheduleItems, err := db.GetTodayScheduleItems(userGroup.Faculty, userGroup.Department, userGroup.Group)
			if err != nil {
				log.Printf("Error getting today's schedule for user %d: %v", user.ID, err)
				continue
			}

			if len(scheduleItems) == 0 {
				continue
			}

			// Format message
			message := "*Bugungi dars jadvali:*\n\n"

			for _, item := range scheduleItems {
				message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
				message += fmt.Sprintf("📚 %s\n", item.Subject)
				message += fmt.Sprintf("👨‍🏫 %s\n", item.Teacher)
				message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
				message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
			}

			// Send message to user
			_, err = bot.Send(&tele.User{ID: user.ID}, message, &tele.SendOptions{ParseMode: tele.ModeMarkdown})
			if err != nil {
				log.Printf("Error sending reminder to user %d: %v", user.ID, err)
			}

			// Update last sent time
			err = db.UpdateUserReminderLastSent(user.ID)
			if err != nil {
				log.Printf("Error updating reminder last sent for user %d: %v", user.ID, err)
			}
		}
	}
}

// sendUpcomingClassReminders sends reminders for upcoming classes
func sendUpcomingClassReminders() {
	for {
		// Check every 10 minutes
		time.Sleep(10 * time.Minute)

		// Get current time
		now := time.Now()

		// Send reminders to all users with active reminders
		users, err := db.GetAllUsers()
		if err != nil {
			log.Printf("Error getting users for class reminders: %v", err)
			continue
		}

		for _, user := range users {
			// Check if user has active reminders
			reminder, err := db.GetUserReminder(user.ID)
			if err != nil {
				log.Printf("Error getting user reminder for %d: %v", user.ID, err)
				continue
			}

			if reminder == nil || !reminder.IsActive {
				continue
			}

			// Get user's selected group
			userGroup, err := db.GetUserGroup(user.ID)
			if err != nil {
				log.Printf("Error getting user group for %d: %v", user.ID, err)
				continue
			}

			if userGroup == nil {
				continue
			}

			// Get upcoming classes (within next hour)
			upcomingItems, err := db.GetUpcomingScheduleItems(userGroup.Faculty, userGroup.Department, userGroup.Group, 1)
			if err != nil {
				log.Printf("Error getting upcoming schedule for user %d: %v", user.ID, err)
				continue
			}

			for _, item := range upcomingItems {
				// Check if class is within next hour
				classTime, err := time.Parse("15:04", item.StartTime)
				if err != nil {
					continue
				}

				// Convert to today's date for comparison
				classDateTime := time.Date(now.Year(), now.Month(), now.Day(), classTime.Hour(), classTime.Minute(), 0, 0, now.Location())

				// Check if class is within 1 hour and after current time
				if classDateTime.After(now) && classDateTime.Sub(now) <= time.Hour {
					// Format message
					message := fmt.Sprintf("*Eslatma!* 1 soatdan keyin dars boshlanadi:\n\n")
					message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
					message += fmt.Sprintf("📚 %s\n", item.Subject)
					message += fmt.Sprintf("👨‍🏫 %s\n", item.Teacher)
					message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
					message += fmt.Sprintf("📝 %s\n", item.TrainingType)

					// Send message to user
					_, err = bot.Send(&tele.User{ID: user.ID}, message, &tele.SendOptions{ParseMode: tele.ModeMarkdown})
					if err != nil {
						log.Printf("Error sending class reminder to user %d: %v", user.ID, err)
					}
				}
			}
		}
	}
}

// checkRateLimit checks if a user is rate limited
func checkRateLimit(c tele.Context) bool {
	// Skip rate limiting for admin users
	if isAdmin(c) {
		return false
	}

	// Check rate limit
	isLimited, err := db.CheckRateLimit(c.Sender().ID)
	if err != nil {
		log.Printf("Error checking rate limit for user %d: %v", c.Sender().ID, err)
		// In case of error, don't block the user
		return false
	}

	if isLimited {
		// User is rate limited, send a message
		c.Send("Siz juda ko'p so'rov yubordingiz. Birozdan so'ng qayta urinib ko'ring.")
		return true
	}

	return false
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

	// Check if bot has proper permissions in the channel
	checkBotChannelPermissions()

	// Handle /start command
	bot.Handle("/start", func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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

			message := "Siz hali @rttm_jbnuu kanaliga a'zo bo'lmaganga o'xshaysiz.\n\n" +
				"Iltimos, avval kanalga a'zo bo'ling, keyin \"Tasdiqlash\" tugmasini bosing.\n\n" +
				"Agar allaqachon a'zo bo'lgan bo'lsangiz, biroz kuting va qayta urinib ko'ring."

			return c.Send(message, inlineKeys)
		}
	})

	// Handle /help command
	bot.Handle("/help", func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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

	// Handle /checkchannel command (admin only) - for debugging channel permissions
	bot.Handle("/checkchannel", func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Try to check channel membership for the admin user
		channelChat := &tele.Chat{Username: "rttm_jbnuu"}
		chatMember, err := bot.ChatMemberOf(channelChat, c.Sender())
		if err != nil {
			errorMsg := fmt.Sprintf("Kanal a'zolarini tekshirishda xatolik yuz berdi:\n%v", err)
			return c.Send(errorMsg)
		}

		// Format response with membership info
		role := chatMember.Role
		statusMsg := fmt.Sprintf("Bot kanaldagi a'zolik holati:\n"+
			"Role: %s\n"+
			"Status: %v", role, chatMember)

		return c.Send(statusMsg)
	})

	// Handle /refresh command (admin only)
	bot.Handle("/refresh", func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized (channel member)
		if !isUserAuthorized(c) {
			return showChannelVerificationInterface(c)
		}

		// Get faculties directly from database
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
	})

	// Handle /dbinfo command (admin only) - for viewing database information
	bot.Handle("/dbinfo", func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Create inline buttons for different database info options
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "db_users",
					Text:   "Foydalanuvchilar",
				},
			},
			{
				tele.InlineButton{
					Unique: "db_faculties",
					Text:   "Fakultetlar",
				},
			},
			{
				tele.InlineButton{
					Unique: "db_stats",
					Text:   "Statistika",
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Ma'lumot turini tanlang:", inlineKeys)
	})

	// Handle hierarchy filter button
	bot.Handle(&tele.InlineButton{Unique: "filter_hierarchy"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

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

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_schedule",
				Text:   "Orqaga",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Fakultet tanlang:", inlineKeys)
	})

	// Handle select faculty button
	bot.Handle(&tele.InlineButton{Unique: "select_faculty"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
				Unique: "back_to_faculty",
				Text:   "Fakultetlarga qaytish",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Kafedra tanlang:", inlineKeys)
	})

	// Handle select department button
	bot.Handle(&tele.InlineButton{Unique: "select_department"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID, department ID, and page number from data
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

		page, err := strconv.Atoi(parts[2])
		if err != nil {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		// Get groups for this department from database
		groups, err := db.GetGroupsByDepartment(selectedFaculty, selectedDepartment)
		if err != nil {
			log.Printf("Error getting groups: %v", err)
			return c.Send("Guruhlar ro'yxatini olishda xatolik yuz berdi.")
		}

		// Check if groups exist
		if len(groups) == 0 {
			return c.Send("Bu kafedrada guruhlar mavjud emas.")
		}

		// Limit groups to avoid button data overflow
		if len(groups) > 100 {
			groups = groups[:100]
		}

		// Calculate total pages
		totalPages := (len(groups) + 9) / 10

		// Create buttons for each group (10 per row, left-aligned)
		var buttons [][]tele.InlineButton
		for i := page * 10; i < (page+1)*10 && i < len(groups); i++ {
			displayName := groups[i]
			if len(groups[i]) > 30 {
				displayName = groups[i][:27] + "..."
			}

			buttons = append(buttons, []tele.InlineButton{
				{
					Unique: "select_group",
					Text:   displayName,
					Data:   fmt.Sprintf("%d|%d|%s", facultyID, departmentID, groups[i]),
				},
			})
		}

		// Create pagination buttons
		var paginationButtons [][]tele.InlineButton
		if page > 0 {
			paginationButtons = append(paginationButtons, []tele.InlineButton{
				{
					Unique: "group_page",
					Text:   "Orqaga",
					Data:   fmt.Sprintf("%d|%d|%d", facultyID, departmentID, page-1),
				},
			})
		}

		if page < totalPages-1 {
			paginationButtons = append(paginationButtons, []tele.InlineButton{
				{
					Unique: "group_page",
					Text:   "Oldinga",
					Data:   fmt.Sprintf("%d|%d|%d", facultyID, departmentID, page+1),
				},
			})
		}

		// Add back button
		paginationButtons = append(paginationButtons, []tele.InlineButton{
			{
				Unique: "back_to_department",
				Text:   "Kafedralarga qaytish",
				Data:   fmt.Sprintf("%d", facultyID),
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: append(buttons, paginationButtons...)}
		return c.Send("Guruh tanlang:", inlineKeys)
	})

	// Handle view day schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_day_schedule"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty, department, group, and day from data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 4 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		selectedFaculty := parts[0]
		selectedDepartment := parts[1]
		selectedGroup := parts[2]
		selectedDay := parts[3]

		// Get schedule for this group on the selected day from database
		scheduleItems, err := db.GetScheduleByGroupAndDay(selectedFaculty, selectedDepartment, selectedGroup, selectedDay)
		if err != nil {
			log.Printf("Error getting schedule: %v", err)
			return c.Send("Jadvalni olishda xatolik yuz berdi.")
		}

		if len(scheduleItems) == 0 {
			return c.Send("Bugungi kun uchun darslar yo'q.")
		}

		// Format schedule message
		message := fmt.Sprintf("*%s:*\n\n", selectedDay)

		for _, item := range scheduleItems {
			message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
			message += fmt.Sprintf("📚 %s\n", item.Subject)
			message += fmt.Sprintf("👨‍🏫 %s\n", item.Teacher)
			message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
			message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
		}

		// Add back button
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "back_to_group",
					Text:   "Guruhlarga qaytish",
					Data:   fmt.Sprintf("%s|%s|%s", selectedFaculty, selectedDepartment, selectedGroup),
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
	})

	// Handle view full schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_full_schedule"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty, department, and group from data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 3 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		selectedFaculty := parts[0]
		selectedDepartment := parts[1]
		selectedGroup := parts[2]

		// Get schedule for this group from database
		scheduleItems, err := db.GetScheduleByGroup(selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error getting schedule: %v", err)
			return c.Send("Jadvalni olishda xatolik yuz berdi.")
		}

		if len(scheduleItems) == 0 {
			return c.Send("Bu guruh uchun jadval mavjud emas.")
		}

		// Format schedule message
		message := "*Dars Jadvali:*\n\n"

		// Group by day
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
					message += fmt.Sprintf("👨‍.ISupportInitialize %s\n", item.Teacher)
					message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
					message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
				}
			}
		}

		// Add reminder button
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "add_reminder",
					Text:   "Eslatma qo'shish",
					Data:   fmt.Sprintf("%d|%s|%s", facultyID, selectedDepartment, selectedGroup),
				},
			},
			{
				tele.InlineButton{
					Unique: "back_to_group",
					Text:   "Guruhlarga qaytish",
					Data:   fmt.Sprintf("%d|%s", facultyID, selectedDepartment),
				},
			},
		}
		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}

		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
	})

	// Handle back to schedule button
	bot.Handle(&tele.InlineButton{Unique: "back_to_schedule"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	// Handle back to faculty button
	bot.Handle(&tele.InlineButton{Unique: "back_to_faculty"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	// Handle back to department button
	bot.Handle(&tele.InlineButton{Unique: "back_to_department"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	// Handle back to group button
	bot.Handle(&tele.InlineButton{Unique: "back_to_group"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return showScheduleInterface(c)
	})

	// Handle toggle reminder button
	bot.Handle(&tele.InlineButton{Unique: "toggle_reminder"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse action from data
		action := c.Data()

		// Get user's reminder settings
		reminder, err := db.GetUserReminder(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user reminder: %v", err)
			return c.Send("Eslatma sozlamalarini olishda xatolik yuz berdi.")
		}

		if action == "enable" {
			// Enable reminders
			if reminder == nil {
				// Create new reminder
				reminder = &database.Reminder{
					UserID:      c.Sender().ID,
					IsActive:    true,
					LastSent:    time.Now().Add(-24 * time.Hour), // Set to yesterday to send immediately
					LastUpdated: time.Now(),
				}
			} else {
				// Update existing reminder
				reminder.IsActive = true
				reminder.LastUpdated = time.Now()
			}

			err = db.SaveReminder(reminder)
			if err != nil {
				log.Printf("Error saving reminder: %v", err)
				return c.Send("Eslatmaning holatini yangilashda xatolik yuz berdi.")
			}

			return c.Send("Eslatmalarni yoqildi!")
		} else if action == "disable" {
			// Disable reminders
			if reminder != nil {
				reminder.IsActive = false
				reminder.LastUpdated = time.Now()

				err = db.SaveReminder(reminder)
				if err != nil {
					log.Printf("Error saving reminder: %v", err)
					return c.Send("Eslatmaning holatini yangilashda xatolik yuz berdi.")
				}
			}

			return c.Send("Eslatmalarni o'chirildi!")
		}

		return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
	})

	// Handle add reminder button
	bot.Handle(&tele.InlineButton{Unique: "add_reminder"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID, department, and group from data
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

		selectedDepartment := parts[1]
		selectedGroup := parts[2]

		// Save user's selected group
		err = db.SaveUserGroup(c.Sender().ID, selectedFaculty, selectedDepartment, selectedGroup)
		if err != nil {
			log.Printf("Error saving user group: %v", err)
			// Continue anyway
		}

		// Enable reminders
		reminder := &database.Reminder{
			UserID:      c.Sender().ID,
			IsActive:    true,
			LastSent:    time.Now().Add(-24 * time.Hour), // Set to yesterday to send immediately
			LastUpdated: time.Now(),
		}

		err = db.SaveReminder(reminder)
		if err != nil {
			log.Printf("Error saving reminder: %v", err)
			return c.Send("Eslatmaning holatini yangilashda xatolik yuz berdi.")
		}

		return c.Send("Eslatmalarni yoqildi!")
	})
		}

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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		return c.Send("Eslatmalar muvaffaqiyatli yangilandi!")
	})

	// Handle view reminders button
	bot.Handle(&tele.InlineButton{Unique: "view_reminders"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		return viewUserReminders(c)
	})

	// Handle view schedule button
	bot.Handle(&tele.InlineButton{Unique: "view_schedule"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get user's faculty and department
		facultyID, faculty, department, err := db.GetUserFacultyAndDepartment(c.Sender().ID)
		if err != nil {
			log.Printf("Error getting user faculty and department: %v", err)
			return c.Send("Botdan foydalanish uchun fakultet va kafedrani tanlang!")
		}

		return showGroupPage(c, facultyID, faculty, department, 1)
	})

	// Handle view schedule button for specific faculty and department
	bot.Handle(&tele.InlineButton{Unique: "view_schedule_faculty_department"}, func(c tele.Context) error {
		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Get faculty and department from button data
		parts := strings.Split(c.Data(), ":")
		if len(parts) != 4 {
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

		// Recreate the faculty selection
		if scheduleCache == nil {
			return c.Send("Jadval ma'lumotlari mavjud emas. Iltimos, /schedule buyrug'ini bosing.")
		}

		// Get unique faculties
		faculties := apiClient.GetUniqueFaculties(scheduleCache)

		// Create buttons for each faculty
		var buttons [][]tele.InlineButton
		for i, faculty := range faculties {
			if i%2 == 0 {
				// Start a new row
				buttons = append(buttons, []tele.InlineButton{
					{
						Unique: "select_faculty",
						Text:   faculty,
						Data:   faculty,
					},
				})
			} else {
				// Add to the last row
				lastRow := len(buttons) - 1
				buttons[lastRow] = append(buttons[lastRow], tele.InlineButton{
					Unique: "select_faculty",
					Text:   faculty,
					Data:   faculty,
				})
			}
		}

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_schedule",
				Text:   "Orqaga",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Fakultet tanlang:", inlineKeys)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_faculty"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Show faculty selection again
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

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_schedule",
				Text:   "Orqaga",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Fakultet tanlang:", inlineKeys)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_department"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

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
				Unique: "back_to_faculty",
				Text:   "Fakultetlarga qaytish",
				Data:   "back",
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Kafedra tanlang:", inlineKeys)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_group"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty ID and department from data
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

		selectedDepartment := parts[1]

		// Get groups for this faculty and department from database
		groups, err := db.GetGroupsByDepartment(selectedFaculty, selectedDepartment, 0, 50) // Get first 50 groups
		if err != nil {
			log.Printf("Error getting groups: %v", err)
			return c.Send("Guruhlar ro'yxatini olishda xatolik yuz berdi.")
		}

		// Limit groups to avoid button data overflow
		if len(groups) > 50 {
			groups = groups[:50]
		}

		// Truncate group names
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
					Text:   group,
					Data:   fmt.Sprintf("%d|%s|%s", facultyID, selectedDepartment, group), // Pass all three
				},
			})
		}

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_department",
				Text:   "Kafedralarga qaytish",
				Data:   fmt.Sprintf("%d", facultyID),
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Guruh tanlang:", inlineKeys)
	})

	bot.Handle(&tele.InlineButton{Unique: "back_to_group_selection"}, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Check if user is authorized
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// Parse faculty and department from data
		parts := strings.Split(c.Data(), "|")
		if len(parts) != 2 {
			return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
		}

		selectedFaculty := parts[0]
		selectedDepartment := parts[1]

		// Get groups for this faculty and department
		groups := apiClient.GetGroupsByDepartment(scheduleCache, selectedFaculty, selectedDepartment)

		// Create buttons for each group
		var buttons [][]tele.InlineButton
		for i, group := range groups {
			if i%2 == 0 {
				// Start a new row
				buttons = append(buttons, []tele.InlineButton{
					{
						Unique: "select_group",
						Text:   group,
						Data:   selectedFaculty + "|" + selectedDepartment + "|" + group,
					},
				})
			} else {
				// Add to the last row
				lastRow := len(buttons) - 1
				buttons[lastRow] = append(buttons[lastRow], tele.InlineButton{
					Unique: "select_group",
					Text:   group,
					Data:   selectedFaculty + "|" + selectedDepartment + "|" + group,
				})
			}
		}

		// Add back button
		buttons = append(buttons, []tele.InlineButton{
			{
				Unique: "back_to_department",
				Text:   "Kafedralarga qaytish",
				Data:   selectedFaculty,
			},
		})

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Guruh tanlang:", inlineKeys)
	})

	// Handle all other messages to prevent spam
	bot.Handle(tele.OnText, func(c tele.Context) error {
		// Check rate limit
		if checkRateLimit(c) {
			return nil
		}

		// Ignore messages from unauthorized users
		if !isUserAuthorized(c) {
			return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
		}

		// For any other text message, show help
		return c.Send("Noto'g'ri buyruq. Yordam uchun /help buyrug'ini bosing.")
	})

	// Handle media messages to prevent spam
	bot.Handle(tele.OnPhoto, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga rasm yuborish mumkin emas.")
	})

	bot.Handle(tele.OnAudio, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga audio yuborish mumkin emas.")
	})

	bot.Handle(tele.OnDocument, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga hujjat yuborish mumkin emas.")
	})

	bot.Handle(tele.OnSticker, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga stiker yuborish mumkin emas.")
	})

	bot.Handle(tele.OnVideo, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga video yuborish mumkin emas.")
	})

	bot.Handle(tele.OnVoice, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga ovozli xabar yuborish mumkin emas.")
	})

	bot.Handle(tele.OnLocation, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga joylashuv yuborish mumkin emas.")
	})

	bot.Handle(tele.OnContact, func(c tele.Context) error {
		return c.Send("Kechirasiz, botga kontakt yuborish mumkin emas.")
	})

	// Handle db_users inline button
	bot.Handle(&tele.InlineButton{Unique: "db_users"}, func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Get all users from database
		users, err := db.GetAllUsers()
		if err != nil {
			return c.Send("Foydalanuvchilarni olishda xatolik yuz berdi.")
		}

		// Create message with user info
		message := fmt.Sprintf("*Foydalanuvchilar (Jami: %d)*\n\n", len(users))

		// Limit to first 20 users to avoid message size limits
		limit := len(users)
		if limit > 20 {
			limit = 20
		}

		for i := 0; i < limit; i++ {
			user := users[i]
			name := user.FirstName
			if user.LastName != "" {
				name += " " + user.LastName
			}
			if user.Username != "" {
				name += " (@" + user.Username + ")"
			}

			status := "A'zo"
			if !user.IsMember {
				status = "A'zo emas"
			}

			message += fmt.Sprintf("%d. %s - %s\n", i+1, name, status)
		}

		if len(users) > 20 {
			message += fmt.Sprintf("\n... va yana %d ta foydalanuvchi", len(users)-20)
		}

		// Add back button
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "dbinfo_main",
					Text:   "Orqaga",
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
	})

	// Handle db_faculties inline button
	bot.Handle(&tele.InlineButton{Unique: "db_faculties"}, func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Get faculties from database
		faculties, err := db.GetFaculties()
		if err != nil {
			return c.Send("Fakultetlarni olishda xatolik yuz berdi.")
		}

		// Create message with faculty info
		message := fmt.Sprintf("*Fakultetlar (Jami: %d)*\n\n", len(faculties))

		// Limit to first 20 faculties to avoid message size limits
		limit := len(faculties)
		if limit > 20 {
			limit = 20
		}

		for i := 0; i < limit; i++ {
			message += fmt.Sprintf("%d. %s\n", i+1, faculties[i])
		}

		if len(faculties) > 20 {
			message += fmt.Sprintf("\n... va yana %d ta fakultet", len(faculties)-20)
		}

		// Add back button
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "dbinfo_main",
					Text:   "Orqaga",
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
	})

	// Handle db_stats inline button
	bot.Handle(&tele.InlineButton{Unique: "db_stats"}, func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Get user stats from database
		stats, err := db.GetUserStats()
		if err != nil {
			return c.Send("Statistikani olishda xatolik yuz berdi.")
		}

		// Get active reminder count
		activeReminders, err := db.GetActiveReminderCount()
		if err != nil {
			log.Printf("Error getting reminder stats: %v", err)
			activeReminders = 0
		}

		// Create message with stats
		message := "*Database statistikasi*\n\n"
		message += fmt.Sprintf("Umumiy foydalanuvchilar: %d\n", stats.TotalUsers)
		message += fmt.Sprintf("A'zo foydalanuvchilar: %d\n", stats.MemberUsers)
		message += fmt.Sprintf("A'zo bo'lmagan foydalanuvchilar: %d\n", stats.NonMemberUsers)
		message += fmt.Sprintf("Eslatma yoqgan foydalanuvchilar: %d\n", activeReminders)

		// Add back button
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "dbinfo_main",
					Text:   "Orqaga",
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
	})

	// Handle dbinfo_main inline button (back to main dbinfo menu)
	bot.Handle(&tele.InlineButton{Unique: "dbinfo_main"}, func(c tele.Context) error {
		// Check if user is admin
		if !isAdmin(c) {
			return c.Send("Bu buyruq faqat adminlar uchun!")
		}

		// Create inline buttons for different database info options
		buttons := [][]tele.InlineButton{
			{
				tele.InlineButton{
					Unique: "db_users",
					Text:   "Foydalanuvchilar",
				},
			},
			{
				tele.InlineButton{
					Unique: "db_faculties",
					Text:   "Fakultetlar",
				},
			},
			{
				tele.InlineButton{
					Unique: "db_stats",
					Text:   "Statistika",
				},
			},
		}

		inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}
		return c.Send("Ma'lumot turini tanlang:", inlineKeys)
	})

	// Start a goroutine to automatically refresh cache every 24 hours
	go func() {
		for {
			// Wait for 24 hours
			time.Sleep(24 * time.Hour)

			// Refresh the cache
			err := refreshCache()
			if err != nil {
				log.Printf("Error automatically refreshing cache: %v", err)
			}
		}
	}()

	// Start goroutines for sending reminders
	go sendDailyReminders()
	go sendUpcomingClassReminders()

	// Start the bot
	log.Println("Bot ishga tushdi...")
	bot.Start()
}

// showChannelVerificationInterface displays the channel verification interface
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

	message := "Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!\n\n" +
		"1. Avval kanalga a'zo bo'ling\n" +
		"2. Keyin \"Tasdiqlash\" tugmasini bosing\n\n" +
		"Eslatma: Bot to'liq ishlashi uchun administrator tomonidan kanalga qo'shilgan bo'lishi kerak. " +
		"Agar tugma ishlamasa, biroz kuting va qayta urinib ko'ring."

	return c.Send(message, inlineKeys)
}

// showGroupPage displays a page of groups with pagination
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
				Data:   fmt.Sprintf("%d|%s|%s", facultyID, department, group), // Pass all three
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

// viewScheduleForDay displays schedule for a specific day
func viewScheduleForDay(c tele.Context, dayType string) error {
	// Check if user is authorized
	if !isUserAuthorized(c) {
		return c.Send("Botdan foydalanish uchun @rttm_jbnuu kanaliga a'zo bo'lishingiz kerak!")
	}

	// Parse faculty, department, and group from data
	parts := strings.Split(c.Data(), "|")
	if len(parts) != 3 {
		return c.Send("Xatolik yuz berdi. Iltimos, qaytadan urinib ko'ring.")
	}

	selectedFaculty := parts[0]
	selectedDepartment := parts[1]
	selectedGroup := parts[2]

	var scheduleItems []database.ScheduleItem
	var err error

	// Get schedule based on day type
	switch dayType {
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
	}

	// Group by day for full schedule
	if dayType == "full" {
		daySchedule := make(map[string][]database.ScheduleItem)
		for _, item := range scheduleItems {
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
					message += fmt.Sprintf("👨‍.ISupportInitialize %s\n", item.Teacher)
					message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
					message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
				}
			}
		}
	} else {
		// Format items for today/tomorrow
		for _, item := range scheduleItems {
			message += fmt.Sprintf("⏰ %s - %s\n", item.StartTime, item.EndTime)
			message += fmt.Sprintf("📚 %s\n", item.Subject)
			message += fmt.Sprintf("👨‍.ColumnStyle %s\n", item.Teacher)
			message += fmt.Sprintf("📍 %s (%s)\n", item.Auditorium, item.Building)
			message += fmt.Sprintf("📝 %s\n\n", item.TrainingType)
		}
	}

	// Add back button
	buttons := [][]tele.InlineButton{
		{
			tele.InlineButton{
				Unique: "back_to_group_selection",
				Text:   "Guruh tanloviga qaytish",
				Data:   fmt.Sprintf("%s|%s", selectedFaculty, selectedDepartment),
			},
		},
	}
	inlineKeys := &tele.ReplyMarkup{InlineKeyboard: buttons}

	return c.Send(message, &tele.SendOptions{ParseMode: tele.ModeMarkdown}, inlineKeys)
}

// checkBotChannelPermissions checks if the bot has proper permissions in the channel
func checkBotChannelPermissions() {
	// Create a test user (the admin) to check permissions
	adminUser := &tele.User{ID: cfg.AdminID}

	// Try to check channel membership for the admin user
	channelChat := &tele.Chat{Username: "rttm_jbnuu"}
	_, err := bot.ChatMemberOf(channelChat, adminUser)
	if err != nil {
		// Check if it's a "chat not found" error which indicates permission issues
		if strings.Contains(err.Error(), "chat not found") {
			log.Printf("Warning: Bot does not have proper permissions in the channel: %v", err)
			log.Println("Please ensure the bot is added as an administrator in the @rttm_jbnuu channel")
			botHasAdminRights = false
		} else {
			// For other errors, we'll assume the bot might have permissions
			log.Printf("Bot channel permissions check completed with error: %v", err)
			log.Println("This might be a temporary issue. Proceeding with bot startup.")
			botHasAdminRights = true
		}
		return
	}

	// If we successfully got chat member info, bot likely has permissions
	log.Println("Bot channel permissions check successful.")
	botHasAdminRights = true
}
