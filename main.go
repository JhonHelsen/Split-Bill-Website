package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

// Struct untuk menampung data hasil hitungan
type ResultData struct {
	ShowResult bool
	Subtotal   float64
	Tax        float64
	Service    float64
	Total      float64
	SplitBy2   float64 // Contoh sederhana: dibagi 2 orang
}

func main() {
	// 1. Menentukan rute (saat orang buka link '/')
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		
		data := ResultData{ShowResult: false}

		// 2. Jika tombol "HITUNG" ditekan (Method POST)
		if r.Method == "POST" {
			// Ambil data dari form HTML
			billStr := r.FormValue("bill")
			taxStr := r.FormValue("tax")
			servStr := r.FormValue("service")

			// Konversi text jadi angka
			bill, _ := strconv.ParseFloat(billStr, 64)
			tax, _ := strconv.ParseFloat(taxStr, 64)
			serv, _ := strconv.ParseFloat(servStr, 64)

			// LOGIKA HITUNGAN (Sama seperti sebelumnya)
			taxValue := bill * (tax / 100)
			servValue := bill * (serv / 100)
			total := bill + taxValue + servValue
			
			// Masukkan ke struct data untuk dikirim balik ke HTML
			data.ShowResult = true
			data.Subtotal = bill
			data.Tax = taxValue
			data.Service = servValue
			data.Total = total
			data.SplitBy2 = total / 2 // Contoh simpel dibagi 2
		}

		// 3. Tampilkan file HTML
		tmpl, err := template.ParseFiles("index.html")
		if err != nil {
			fmt.Println(err)
			return
		}
		tmpl.Execute(w, data)
	})

	fmt.Println("Server berjalan di: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
