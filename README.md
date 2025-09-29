# JBNUU Schedule Telegram Bot

Ushbu Telegram boti JBNUU (Jizzakh Branch of National University of Uzbekistan) talabalari uchun dars jadvalini olish imkonini beradi.

## Xususiyatlari

- Telegram orqali dars jadvalini olish
- Foydalanuvchilarning kanal a'zosi ekanligini tekshirish
- Fakultet → Kafedra → Guruh bo'yicha filtrlash
- Ma'lumotlar keshlash (24 soatda bir marta yangilanadi)
- Admin statistikasi
- Docker orqali oson deploy qilish

## Talablari

- Go 1.19+
- Telegram bot tokeni
- JBNUU API ma'lumotlari

## O'rnatish

### 1. Kerakli kutubxonalarni o'rnatish

```bash
go mod tidy
```

### 2. Konfiguratsiya

`.env` faylini yarating va quyidagi ma'lumotlarni kiriting:

```env
TELEGRAM_TOKEN=your_telegram_bot_token
API_BASE_URL=https://student.jbnuu.uz/rest/v1/data/schedule-list
API_TOKEN=your_api_token
DATABASE_PATH=./bot.db
ADMIN_ID=your_telegram_user_id
```

### 3. Botni ishga tushirish

```bash
go run main.go
```

## Foydalanish

Botga `/start` buyrug'ini yuboring va @rttm_jbnuu kanaliga a'zo bo'ling.

Mavjud buyruqlar:
- `/start` - Botni boshlash
- `/schedule` - Dars jadvalini olish
- `/help` - Yordam

Admin buyruqlari:
- `/stat` - Foydalanuvchilar statistikasi
- `/refresh` - Jadval ma'lumotlarini yangilash (24 soatdan kamroq vaqtda yangilash uchun)

## Keshlash

Bot dars jadvali ma'lumotlarini 24 soatda bir marta avtomatik ravishda yangilaydi. Agar ma'lumotlarni tezroq yangilash kerak bo'lsa, admin foydalanuvchisi `/refresh` buyrug'ini yuborishi mumkin.

Barcha ma'lumotlar SQLite ma'lumotlar bazasida keshlanadi, bu esa API ga har bir so'rov yuborishdan ko'ra tezroq ishlashini ta'minlaydi.

## Docker

Botni Docker konteynerida ishga tushirish uchun:

```bash
docker-compose up -d
```

## Deploy

### Linux systemd

`deploy.sh` skripti orqali systemd xizmati sifatida deploy qilish:

```bash
chmod +x deploy.sh
sudo ./deploy.sh
```

### Docker

Docker orqali deploy qilish:

```bash
docker build -t jbnuu-schedule-bot .
docker run -d --name jbnuu-schedule-bot --env-file .env jbnuu-schedule-bot
```

## Fayl tuzilmasi

```
.
├── main.go                 # Asosiy bot kodlari
├── config/
│   └── config.go           # Konfiguratsiya
├── database/
│   └── database.go         # Ma'lumotlar bazasi operatsiyalari
├── models/
│   └── schedule.go         # Ma'lumot modellari
├── services/
│   └── api.go              # API mijozi
├── deploy.sh               # Deploy skripti
├── Dockerfile              # Docker konfiguratsiyasi
├── docker-compose.yml      # Docker Compose konfiguratsiyasi
└── README.md               # Hujjat
```