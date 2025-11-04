package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

// product merepresentasikan data yang dibaca dari setiap csv
type Product struct{
	Name string
	Price float64
	Stock int
}

func main() {
	// panggil fungsi utama pemrosesan CSV
	products, err := ProcessCSV("data.csv")
	if err != nil {
		log.Fatalf("Fatal: gagal memproses file CSV: %v", err)	
	}
	fmt.Println("--- Laporan Produk ---")
	totalValue := 0.0

	for _, p := range products {
		value := p.Price * float64(p.Stock)
		totalValue += value
		fmt.Printf("Nama: %-15s | Harga: $%.2f | Stok: %-3d | Nilai Stok: $%.2f\n", p.Name, p.Price, p.Stock, value)
	}
	fmt.Printf("\nTOTAL KESELURUHAN NILAI STOK: $%.2f\n", totalValue)
}

// processCSV membaca, memvalidasi, dan mengonversi data CSV menjadi slice of product
func ProcessCSV(filepath string) ([]Product, error) {
	// 1. Membuka file
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file: %w", err)
	}
	// Penting: pastikan file tertutup setelah selesai
	defer file.Close()

	// 2. membuat pembaca CSV
	reader := csv.NewReader(file)
	_, err = reader.Read()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca header: %w", err)
	}

	var products []Product

	// 3. looping untuk membaca setiap record
	for {
		// record adalah []string
		record, err := reader.Read()
		if err == nil && len(record) == 0 {
			continue // lewati baris kosong
		}

		if err == nil && len(record) != 3 {
			log.Printf("Peringatan: melewati baris dengan jumlah kolom yang salah: %v", record)
			continue
		}

		// deteksi akhir file
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Peringatan: error membaca baris: %v", err)
			continue
		}

		// 4. Konversi tipe data
		price, err := strconv.ParseFloat(record[1], 64)
		if err != nil {
			log.Printf("Peringatan: gagal mengonversi '%s' di baris %v: %v", record[1], record, err)
			continue
		}

		// konversi stok
		stock, err := strconv.Atoi(record[2])
		if err != nil {
			log.Printf("Peringatan: gagal mengonversi stock '%s' di baris %v: %v", record[2], record, err)
			continue
		}

		// 5. buat struct dan tambahkan slice
		product := Product{
			Name: record[0],
			Price: price,
			Stock: stock,
		}
		products = append(products, product)
	}
	return products, nil
}