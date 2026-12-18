package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
	"github.com/NganjukBersatu/customer-service/backend/internal/config"
	"github.com/NganjukBersatu/customer-service/backend/internal/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gagal:", err)
		os.Exit(1)
	}
}

// run membuat akun penangan, atau mereset kata sandinya bila username sudah ada.
// Kata sandi dibaca dari SET_USER_PASSWORD supaya tidak tercatat di riwayat perintah.
func run() error {
	username := flag.String("username", "", "username akun penangan")
	flag.Parse()

	password := os.Getenv("SET_USER_PASSWORD")
	if *username == "" || password == "" {
		return errors.New("isi flag -username dan variabel lingkungan SET_USER_PASSWORD")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	svc, err := auth.NewService(pool, cfg.SessionIdle, cfg.SessionMax)
	if err != nil {
		return err
	}

	created, err := svc.SetUser(ctx, *username, password)
	switch {
	case errors.Is(err, auth.ErrUsernameLength):
		return errors.New("username harus 1 sampai 50 karakter")
	case errors.Is(err, auth.ErrPasswordLength):
		return fmt.Errorf("password harus %d sampai %d karakter", auth.MinPasswordLen, auth.MaxPasswordLen)
	case errors.Is(err, auth.ErrOtherUserExists):
		return errors.New("sudah ada akun penangan lain; sistem ini hanya memakai satu akun")
	case err != nil:
		return err
	}

	if created {
		fmt.Println("akun penangan dibuat")
	} else {
		fmt.Println("password diganti, semua sesi lama dicabut")
	}
	return nil
}
