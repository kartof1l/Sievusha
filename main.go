package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"sievusha/handlers"

	_ "modernc.org/sqlite"
)

func main() {
	fmt.Println("========================================")
	fmt.Println("   🍯 КАФЕ СИЕВУША - ЗАПУСК 🍯")
	fmt.Println("========================================")

	// Создаем папки
	os.MkdirAll("static/uploads", 0755)
	os.MkdirAll("static/css", 0755)
	os.MkdirAll("static/js", 0755)

	// Подключаем базу данных
	db, err := sql.Open("sqlite", "./sievusha.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)
	if err = db.Ping(); err != nil {
		log.Fatal("БД не отвечает:", err)
	}

	fmt.Println("✅ База данных подключена")

	// Инициализация
	initDB(db)
	handlers.Init(db)

	// Статические файлы
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Публичные маршруты
	http.HandleFunc("/", handlers.Index)
	http.HandleFunc("/product/", handlers.ProductDetail)

	// API для визуального редактора
	http.HandleFunc("/api/editable-content", handlers.GetEditableContent)
	http.HandleFunc("/api/update-content", handlers.UpdateContent)
	http.HandleFunc("/api/check-admin", handlers.CheckAdmin)

	// Админ маршруты
	http.HandleFunc("/admin", handlers.AdminLogin)
	http.HandleFunc("/admin/login", handlers.AdminLogin)
	http.HandleFunc("/admin/logout", handlers.AdminLogout)
	http.HandleFunc("/admin/categories", handlers.AdminCategories)
	http.HandleFunc("/admin/products", handlers.AdminProducts)
	http.HandleFunc("/admin/create-category", handlers.CreateCategory)
	http.HandleFunc("/admin/delete-category/", handlers.DeleteCategory)
	http.HandleFunc("/admin/create-product", handlers.CreateProduct)
	http.HandleFunc("/admin/create-product-page", handlers.CreateProductPage)
	http.HandleFunc("/admin/edit-product/", handlers.EditProduct)
	http.HandleFunc("/admin/delete-product/", handlers.DeleteProduct)
	http.HandleFunc("/admin/edit-category/", handlers.EditCategory)
	http.HandleFunc("/admin/upload-image", handlers.UploadImage)

	// Запуск сервера
	port := ":8081"
	fmt.Printf("✅ Сервер запущен: http://localhost%s\n", port)
	fmt.Printf("🔐 Админка: http://localhost:8081/admin\n")
	fmt.Println("👤 Логин: admin@sievusha.ru | Пароль: admin123")
	fmt.Println("✨ После входа нажмите кнопку 'Режим редактирования'")
	fmt.Println("========================================")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

func initDB(db *sql.DB) {
	// Создаем таблицы
	tables := []string{
		`CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            email TEXT UNIQUE,
            password TEXT,
            is_admin BOOLEAN DEFAULT FALSE,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
		`CREATE TABLE IF NOT EXISTS page_content (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            section TEXT UNIQUE,
            content TEXT,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
		`CREATE TABLE IF NOT EXISTS categories (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT UNIQUE,
            order_num INTEGER DEFAULT 0,
            is_active BOOLEAN DEFAULT TRUE,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
		`CREATE TABLE IF NOT EXISTS products (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT,
            price INTEGER,
            category_id INTEGER,
            description TEXT,
            full_desc TEXT,
            image_url TEXT,
            is_available BOOLEAN DEFAULT TRUE,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(category_id) REFERENCES categories(id)
        )`,
	}

	for _, q := range tables {
		if _, err := db.Exec(q); err != nil {
			log.Printf("Ошибка: %v", err)
		}
	}

	// Создаем админа
	var adminCount int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin=1").Scan(&adminCount)
	if adminCount == 0 {
		db.Exec(`INSERT INTO users (email, password, is_admin) VALUES ('admin@sievusha.ru', 'admin123', TRUE)`)
		fmt.Println("✅ Создан администратор: admin@sievusha.ru / admin123")
	}

	// Контент страницы
	contents := []struct{ section, content string }{
		{"hero_title", "Кафе Сиевуша"},
		{"hero_subtitle", "Восточная кухня и натуральный мед с собственной пасеки"},
		{"phone", "+7 (999) 123-45-67"},
		{"address", "г. Красноярск, ул. Мира, 123"},
		{"work_time", "Ежедневно 10:00 - 22:00"},
		{"instagram", "@sievusha_cafe"},
		{"telegram", "@sievusha_cafe"},
		{"email", "info@sievusha.ru"},
		{"about_text", "Добро пожаловать! Мы готовим для вас самые вкусные блюда восточной кухни."},
	}

	for _, c := range contents {
		db.Exec(`INSERT OR IGNORE INTO page_content (section, content) VALUES (?, ?)`, c.section, c.content)
	}
	fmt.Println("✅ Контент страницы добавлен")

	// Категории
	var catCount int
	db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&catCount)
	if catCount == 0 {
		categories := []string{"Манты", "Плов", "Самса", "Завтраки", "Мед"}
		for i, cat := range categories {
			db.Exec(`INSERT INTO categories (name, order_num) VALUES (?, ?)`, cat, i+1)
		}
		fmt.Println("✅ Категории добавлены")
	}

	// Товары
	var prodCount int
	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&prodCount)
	if prodCount == 0 {
		var mantiID, plovID, samsaID, breakfastID, honeyID int
		db.QueryRow("SELECT id FROM categories WHERE name='Манты'").Scan(&mantiID)
		db.QueryRow("SELECT id FROM categories WHERE name='Плов'").Scan(&plovID)
		db.QueryRow("SELECT id FROM categories WHERE name='Самса'").Scan(&samsaID)
		db.QueryRow("SELECT id FROM categories WHERE name='Завтраки'").Scan(&breakfastID)
		db.QueryRow("SELECT id FROM categories WHERE name='Мед'").Scan(&honeyID)

		products := []struct {
			name, desc, fullDesc string
			price, catID         int
		}{
			{"Манты классические", "Сочные манты с бараниной", "Настоящие узбекские манты с сочной бараниной и специями", 350, mantiID},
			{"Манты с тыквой", "Постные манты с тыквой", "Нежные манты с тыквой и восточными специями", 300, mantiID},
			{"Плов ферганский", "Рассыпчатый плов с бараниной", "Классический ферганский плов с бараниной и зирой", 450, plovID},
			{"Самса", "Хрустящая самса с мясом", "Слоеная самса с сочной начинкой из говядины", 120, samsaID},
			{"Мед горный", "Мед с горных лугов Алтая", "Натуральный мед с горных лугов. Богатый вкус и аромат", 800, honeyID},
			{"Завтрак восточный", "Сытный восточный завтрак", "Яичница с овощами, лепешка, мед, чай", 350, breakfastID},
		}

		for _, p := range products {
			db.Exec(`INSERT INTO products (name, price, category_id, description, full_desc, image_url) 
                VALUES (?, ?, ?, ?, ?, '/static/uploads/default.jpg')`, p.name, p.price, p.catID, p.desc, p.fullDesc)
		}
		fmt.Println("✅ Товары добавлены")
	}

	fmt.Println("✅ Инициализация БД завершена")
}
