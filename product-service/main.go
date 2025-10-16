package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"github.com/gorilla/mux"
	"gorm.io/driver/sqlite" // SQLite driver (demo). Replace with postgres in prod.
	"gorm.io/gorm"          // GORM ORM
	"github.com/go-playground/validator/v10"
)

type Product struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"description"`
	Stock       int     `json:"stock"`
}

// Global DB variable (demo)
var db *gorm.DB


func initDB() {
	db, err = gorm.Open(sqlite.Open("products.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failes to connect database: %v", err)
	}

	if err := db.AutoMigrate(&Product{}); err != nil {
		log.Fatalf("automigrate failed : %v", err)
	}

	var cnt int64
	db.Model(&Product{}).Count(&cnt)
	if cnt == 0 {
		seedProduct()
	}

}

func seedProduct() {
	products := []Product{
		{Name: "Wireless Mouse", Description: "Ergonomic wireless mouse", Price: 19.99, Stock: 100},
		{Name: "Mechanical Keyboard", Description: "RGB mechanical keyboard", Price: 79.99, Stock: 50},
		{Name: "USB-C Charger", Description: "65W fast charger", Price: 29.99, Stock: 200},
	}
	for _, p := range products {
		db.Create(&p)
	}
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	var products []Product

	if err := db.Find(&products).Error; err != nil {
		http.Error(w, "failed to fetch products", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode((products))
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	var product Product

	vars := mux.Vars(r)
	id := vars["id"]

	id, err := strconv.ParseInt(id, 0, 0)

	if err != nil {
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(product)

}

func createProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	var p Product

	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if p.Name == "" || p.Price < 0 || p.Stock < 0 {
		http.Error(w, "invalid product data", http.StatusBadRequest)
		return
	}

	if err := db.Create(&p).Error; err != nil {
		http.Error(w, "failed to create product", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
	
}

func updateProduct(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Conten-Type":"application/json")
	vars:=mux.Vars(r)

	id,err:=strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w,"invalid Id" ,http.StatusBadRequest)
		return
	}

	var p Product
	if err:=db.First(&p, id).Error; err !=nil{
		http.Error(w,"product not found",http.StatusNotFound)
		return
	}

	var update Product
	if err:=json.NewDecoder(r.Body).Decode(&update); err!nil {
		http.Error(w,"invalid request body",http.StatusBadRequest)
		return
	}

	if update.Name !="" {
		p.Name =update.Name
	}
	if update.Description !=""{
		p.Description=update.Description
	}
	if update.Price!=0 {
		p.Price=update.Price
	}
	if update.Stock !=nil{
		p.Stock=update.Stock
	}

	if err :=db.Save(&p).Error; err!=nil{
		http.Error(w,"Failed to upadte product", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(p)

}

func deleteProduct()  {
	var :=mux.Vars(r)

	idStr=var["id"]
	id,err :=strconv.Atoi(idStr)

	if err!=nil{
		http.Error(w,"Failed to delete product",http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent) //204

}

// ---------------------------
// Handler: Reserve Stock (for Orders)
// ---------------------------
//
// This endpoint is a small transactional-ish operation used by Order service.
// It attempts to reserve (decrement) stock for a given product id and quantity.
// Response codes:
// - 200 OK with product body on success
// - 400 Bad Request for invalid input
// - 404 Not Found if product missing
// - 409 Conflict if insufficient stock
//

func reserveStock
