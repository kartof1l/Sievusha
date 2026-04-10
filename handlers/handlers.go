package handlers

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sievusha/models"
)

var db *sql.DB
var tmpl *template.Template

func Init(database *sql.DB) {
	db = database

	funcMap := template.FuncMap{
		"getContent": func(section string) string {
			var content string
			db.QueryRow("SELECT content FROM page_content WHERE section = ?", section).Scan(&content)
			return content
		},
	}

	var err error
	tmpl, err = template.New("").Funcs(funcMap).ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Ошибка загрузки шаблонов:", err)
	}
	log.Println("✅ Шаблоны загружены")
}

func isAdmin(r *http.Request) bool {
	cookie, err := r.Cookie("admin_session")
	if err != nil {
		return false
	}
	return cookie.Value == "authenticated"
}
func CreateProductPage(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Redirect(w, r, "/admin", 302)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.ExecuteTemplate(w, "admin_create.html", nil)
}
func Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	catRows, _ := db.Query("SELECT id, name FROM categories WHERE is_active = 1 ORDER BY order_num")
	defer catRows.Close()

	var categories []models.Category
	for catRows.Next() {
		var c models.Category
		catRows.Scan(&c.ID, &c.Name)
		categories = append(categories, c)
	}

	prodRows, _ := db.Query(`SELECT p.id, p.name, p.price, p.description, p.image_url, c.name 
        FROM products p JOIN categories c ON p.category_id = c.id WHERE p.is_available = 1`)
	defer prodRows.Close()

	var products []models.Product
	for prodRows.Next() {
		var p models.Product
		var catName string
		prodRows.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.ImageURL, &catName)
		p.Category = catName
		products = append(products, p)
	}

	data := map[string]interface{}{
		"Categories": categories,
		"Products":   products,
		"IsAdmin":    isAdmin(r),
	}

	tmpl.ExecuteTemplate(w, "index.html", data)
}

func ProductDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	id := strings.TrimPrefix(r.URL.Path, "/product/")
	pid, _ := strconv.Atoi(id)

	var product models.Product
	err := db.QueryRow(`SELECT id, name, price, description, full_desc, image_url 
        FROM products WHERE id = ?`, pid).
		Scan(&product.ID, &product.Name, &product.Price, &product.Description, &product.FullDesc, &product.ImageURL)

	if err != nil {
		http.NotFound(w, r)
		return
	}

	data := map[string]interface{}{
		"Product": product,
		"IsAdmin": isAdmin(r),
	}

	tmpl.ExecuteTemplate(w, "product.html", data)
}

func GetEditableContent(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT section, content FROM page_content")
	defer rows.Close()

	content := make(map[string]string)
	for rows.Next() {
		var section, value string
		rows.Scan(&section, &value)
		content[section] = value
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}

func UpdateContent(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	var req struct {
		Section string `json:"section"`
		Content string `json:"content"`
	}

	json.NewDecoder(r.Body).Decode(&req)
	db.Exec("UPDATE page_content SET content = ? WHERE section = ?", req.Content, req.Section)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func AdminLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if r.Method == "GET" {
		tmpl.ExecuteTemplate(w, "admin_login.html", nil)
		return
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		if email == "adminka@sievusha.lol" && password == "11112222Kaka" {
			http.SetCookie(w, &http.Cookie{
				Name:     "admin_session",
				Value:    "authenticated",
				Path:     "/",
				Expires:  time.Now().Add(24 * time.Hour),
				HttpOnly: true,
			})
			http.Redirect(w, r, "/", 302)
			return
		}

		tmpl.ExecuteTemplate(w, "admin_login.html", map[string]interface{}{
			"Error": "Неверный email или пароль",
		})
	}
}

func AdminLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/admin", 302)
}

func AdminCategories(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	rows, _ := db.Query("SELECT id, name FROM categories ORDER BY order_num")
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		rows.Scan(&c.ID, &c.Name)
		categories = append(categories, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func AdminProducts(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	rows, _ := db.Query(`SELECT p.id, p.name, p.price, p.description, p.image_url, c.name 
        FROM products p JOIN categories c ON p.category_id = c.id`)
	defer rows.Close()

	var products []map[string]interface{}
	for rows.Next() {
		var id, price int
		var name, desc, image, category string
		rows.Scan(&id, &name, &price, &desc, &image, &category)
		products = append(products, map[string]interface{}{
			"id": id, "name": name, "price": price, "description": desc, "image_url": image, "category": category,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		db.Exec("INSERT INTO categories (name) VALUES (?)", name)
		http.Redirect(w, r, "/", 302)
	}
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		price, _ := strconv.Atoi(r.FormValue("price"))
		categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
		description := r.FormValue("description")
		fullDesc := r.FormValue("full_desc")

		imageURL := "/static/uploads/default.jpg"
		file, handler, err := r.FormFile("image")
		if err == nil {
			defer file.Close()
			filename := time.Now().Format("20060102150405") + "_" + handler.Filename
			fpath := filepath.Join("static/uploads", filename)
			dst, _ := os.Create(fpath)
			defer dst.Close()
			io.Copy(dst, file)
			imageURL = "/static/uploads/" + filename
		}

		db.Exec(`INSERT INTO products (name, price, category_id, description, full_desc, image_url) 
            VALUES (?, ?, ?, ?, ?, ?)`, name, price, categoryID, description, fullDesc, imageURL)

		http.Redirect(w, r, "/", 302)
	}
}

func EditProduct(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Redirect(w, r, "/admin", 302)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/admin/edit-product/")
	pid, _ := strconv.Atoi(id)

	if r.Method == "GET" {
		// Устанавливаем Content-Type для HTML
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		var product models.Product
		var categoryID int
		err := db.QueryRow(`SELECT id, name, price, description, full_desc, image_url, category_id 
            FROM products WHERE id = ?`, pid).
			Scan(&product.ID, &product.Name, &product.Price, &product.Description, &product.FullDesc, &product.ImageURL, &categoryID)

		if err != nil {
			http.NotFound(w, r)
			return
		}

		data := map[string]interface{}{
			"Product":    product,
			"CategoryID": categoryID,
			"IsAdmin":    true,
		}

		err = tmpl.ExecuteTemplate(w, "admin_edit.html", data)
		if err != nil {
			log.Printf("Ошибка шаблона: %v", err)
			http.Error(w, err.Error(), 500)
		}
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		price, _ := strconv.Atoi(r.FormValue("price"))
		categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
		description := r.FormValue("description")
		fullDesc := r.FormValue("full_desc")

		file, handler, err := r.FormFile("image")
		if err == nil {
			defer file.Close()
			filename := time.Now().Format("20060102150405") + "_" + handler.Filename
			fpath := filepath.Join("static/uploads", filename)
			dst, _ := os.Create(fpath)
			defer dst.Close()
			io.Copy(dst, file)
			db.Exec(`UPDATE products SET name=?, price=?, category_id=?, description=?, full_desc=?, image_url=? WHERE id=?`,
				name, price, categoryID, description, fullDesc, "/static/uploads/"+filename, pid)
		} else {
			db.Exec(`UPDATE products SET name=?, price=?, category_id=?, description=?, full_desc=? WHERE id=?`,
				name, price, categoryID, description, fullDesc, pid)
		}

		http.Redirect(w, r, "/", 302)
	}
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/admin/delete-product/")
	pid, _ := strconv.Atoi(id)
	db.Exec("DELETE FROM products WHERE id = ?", pid)
	http.Redirect(w, r, "/", 302)
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	defer file.Close()

	filename := time.Now().Format("20060102150405") + "_" + handler.Filename
	fpath := filepath.Join("static/uploads", filename)
	dst, _ := os.Create(fpath)
	defer dst.Close()
	io.Copy(dst, file)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": "/static/uploads/" + filename})
}

func CheckAdmin(w http.ResponseWriter, r *http.Request) {
	isAdmin := isAdmin(r)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"isAdmin": isAdmin})
}

func EditCategory(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	if r.Method == "POST" {
		id := r.FormValue("id")
		name := r.FormValue("name")

		if id == "" || name == "" {
			http.Error(w, "Missing parameters", 400)
			return
		}

		// Обновляем название категории
		_, err := db.Exec("UPDATE categories SET name = ? WHERE id = ?", name, id)
		if err != nil {
			log.Printf("Ошибка обновления категории: %v", err)
			http.Error(w, err.Error(), 500)
			return
		}

		// Обновляем название категории у всех товаров, привязанных к этой категории
		_, err = db.Exec("UPDATE products SET category = ? WHERE category_id = ?", name, id)
		if err != nil {
			log.Printf("Ошибка обновления товаров: %v", err)
		}

		http.Redirect(w, r, "/", 302)
	}
}

func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	// Получаем ID из URL
	id := strings.TrimPrefix(r.URL.Path, "/admin/delete-category/")
	cid, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid category ID", 400)
		return
	}

	// Сначала обновляем товары - убираем привязку к удаляемой категории
	// Устанавливаем category_id = NULL и category = 'Без категории'
	_, err = db.Exec("UPDATE products SET category_id = NULL, category = 'Без категории' WHERE category_id = ?", cid)
	if err != nil {
		log.Printf("Ошибка обновления товаров: %v", err)
	}

	// Удаляем категорию
	_, err = db.Exec("DELETE FROM categories WHERE id = ?", cid)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/", 302)
}
