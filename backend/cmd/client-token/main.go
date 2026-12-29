// Perintah uji lokal: membuat tautan Bantuan untuk satu pengguna,
// sebagai pengganti server produk.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/NganjukBersatu/customer-service/backend/internal/config"
	"github.com/NganjukBersatu/customer-service/backend/internal/database"
	"github.com/NganjukBersatu/customer-service/backend/internal/help"
)

func main() {
	product := flag.String("product", "", "kode produk")
	user := flag.String("user", "", "ID pengguna")
	name := flag.String("name", "", "nama pengguna (opsional)")
	flag.Parse()
	if *product == "" || *user == "" {
		log.Fatal("isi -product dan -user")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	token, err := help.NewStore(pool).IssueTestToken(ctx, *product, *user, *name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://localhost:5180/bantuan/%s#token=%s\n", *product, token)
}
